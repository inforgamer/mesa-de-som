package deej

// MESA DE SOM: vigia. O deej_mesa ja travou sem erro nenhum no log (2026-12-09 16:10 e 17:11).
// Se o envio de musica/hora parar por 60 s com a mesa conectada, grava onde cada goroutine
// estava em logs/travou-*.log e fecha com codigo 3; o manter_deej.bat liga de novo.

import (
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"time"
)

const watchdogLimit = 60 * time.Second

func (sio *SerialIO) beat() { atomic.StoreInt64(&sio.lastBeat, time.Now().UnixNano()) }

func (sio *SerialIO) watchdog() {
	for range time.Tick(10 * time.Second) {
		last := atomic.LoadInt64(&sio.lastBeat)
		if !sio.connected || last == 0 || time.Since(time.Unix(0, last)) < watchdogLimit {
			continue
		}
		buf := make([]byte, 1<<20)
		buf = buf[:runtime.Stack(buf, true)]
		path := filepath.Join(logDirectory, "travou-"+time.Now().Format("2006.01.02-15.04.05")+".log")
		ioutil.WriteFile(path, buf, 0644)
		sio.logger.Errorw("Envio de musica parado, fechando pra religar", "dump", path)
		sio.logger.Sync()
		fmt.Fprintln(os.Stderr, "deej_mesa travou:", path)
		os.Exit(3)
	}
}

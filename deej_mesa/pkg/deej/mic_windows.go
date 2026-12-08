package deej

// MESA DE SOM: le o nivel do microfone (dispositivo de comunicacao padrao do Windows,
// o mesmo que o Discord usa) e manda pra barra da tela: "M:0".."M:13".

import (
	"fmt"
	"io"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	ole "github.com/go-ole/go-ole"
	"github.com/moutend/go-wca"
	"go.uber.org/zap"
)

var iidAudioMeterInformation = ole.NewGUID("{C02216F6-8C67-4B5B-9D00-D008E73E0064}")

// comCall chama o metodo numero index da tabela de um objeto COM (o go-wca nao tem IAudioMeterInformation)
func comCall(obj uintptr, index int, args ...uintptr) uintptr {
	vtbl := *(*uintptr)(unsafe.Pointer(obj))
	fn := *(*uintptr)(unsafe.Pointer(vtbl + uintptr(index)*unsafe.Sizeof(obj)))
	hr, _, _ := syscall.SyscallN(fn, append([]uintptr{obj}, args...)...)
	return hr
}

func openMicMeter() (uintptr, error) {
	var mmde *wca.IMMDeviceEnumerator
	if err := wca.CoCreateInstance(wca.CLSID_MMDeviceEnumerator, 0, wca.CLSCTX_ALL, wca.IID_IMMDeviceEnumerator, &mmde); err != nil {
		return 0, err
	}
	defer mmde.Release()
	var mmd *wca.IMMDevice
	if err := mmde.GetDefaultAudioEndpoint(wca.ECapture, wca.ECommunications, &mmd); err != nil {
		return 0, err
	}
	defer mmd.Release()
	// chamada direta: o Activate do go-wca passa o CLSCTX por ponteiro em vez de valor
	var meter uintptr
	hr, _, _ := syscall.SyscallN(mmd.VTable().Activate, uintptr(unsafe.Pointer(mmd)),
		uintptr(unsafe.Pointer(iidAudioMeterInformation)), uintptr(wca.CLSCTX_ALL), 0, uintptr(unsafe.Pointer(&meter)))
	if hr != 0 {
		return 0, ole.NewError(hr)
	}
	return meter, nil
}

func (sio *SerialIO) sendMic(logger *zap.SugaredLogger, conn io.ReadWriteCloser, done chan struct{}) {
	runtime.LockOSThread() // COM vale por thread
	defer runtime.UnlockOSThread()
	ole.CoInitializeEx(0, ole.COINIT_APARTMENTTHREADED) // S_FALSE (ja iniciado) tambem serve
	defer ole.CoUninitialize()

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	var meter uintptr
	var openedAt time.Time
	release := func() {
		if meter != 0 {
			comCall(meter, 2) // Release
			meter = 0
		}
	}
	defer release()

	last := -1
	for {
		select {
		case <-done:
			return
		case <-ticker.C:
		}
		// reabre a cada 10 s: o microfone padrao pode ter mudado
		if meter == 0 || time.Since(openedAt) > 10*time.Second {
			release()
			var err error
			if meter, err = openMicMeter(); err != nil {
				meter = 0
				logger.Debugw("No mic meter", "error", err)
			}
			openedAt = time.Now()
			if meter == 0 {
				continue
			}
		}
		var peak float32
		if comCall(meter, 3, uintptr(unsafe.Pointer(&peak))) != 0 { // GetPeakValue
			release()
			continue
		}
		n := micBars(peak)
		// falando: manda sempre (a mesa apaga a barra do mic se parar de chegar)
		if n != last || n > 0 {
			sio.send(conn, fmt.Sprintf("M:%d\n", n))
			last = n
		}
	}
}

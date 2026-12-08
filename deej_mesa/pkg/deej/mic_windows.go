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

var (
	iidAudioMeterInformation = ole.NewGUID("{C02216F6-8C67-4B5B-9D00-D008E73E0064}")
	iidAudioClient           = ole.NewGUID("{1CB9AD4C-DBFA-4C32-B178-C2F568A703B2}")
	iidAudioCaptureClient    = ole.NewGUID("{C8ADBD64-E71E-48A0-A4DE-185C395CD317}")
)

// comCall chama o metodo numero index da tabela de um objeto COM (o go-wca nao tem IAudioMeterInformation)
func comCall(obj uintptr, index int, args ...uintptr) uintptr {
	vtbl := *(*uintptr)(unsafe.Pointer(obj))
	fn := *(*uintptr)(unsafe.Pointer(vtbl + uintptr(index)*unsafe.Sizeof(obj)))
	hr, _, _ := syscall.SyscallN(fn, append([]uintptr{obj}, args...)...)
	return hr
}

// micTap: o medidor de nivel do mic + uma captura nossa. O Windows so mede o nivel
// quando algum programa esta gravando; sem a captura a barra so mexia com o Discord aberto.
type micTap struct{ meter, client, capture uintptr }

func (m *micTap) close() {
	if m.client != 0 {
		comCall(m.client, 11) // Stop
	}
	for _, obj := range []uintptr{m.capture, m.client, m.meter} {
		if obj != 0 {
			comCall(obj, 2) // Release
		}
	}
	*m = micTap{}
}

func activate(mmd *wca.IMMDevice, iid *ole.GUID) (uintptr, error) {
	// chamada direta: o Activate do go-wca passa o CLSCTX por ponteiro em vez de valor
	var obj uintptr
	hr, _, _ := syscall.SyscallN(mmd.VTable().Activate, uintptr(unsafe.Pointer(mmd)),
		uintptr(unsafe.Pointer(iid)), uintptr(wca.CLSCTX_ALL), 0, uintptr(unsafe.Pointer(&obj)))
	if hr != 0 {
		return 0, ole.NewError(hr)
	}
	return obj, nil
}

func openMic() (m micTap, err error) {
	var mmde *wca.IMMDeviceEnumerator
	if err = wca.CoCreateInstance(wca.CLSID_MMDeviceEnumerator, 0, wca.CLSCTX_ALL, wca.IID_IMMDeviceEnumerator, &mmde); err != nil {
		return
	}
	defer mmde.Release()
	var mmd *wca.IMMDevice
	if err = mmde.GetDefaultAudioEndpoint(wca.ECapture, wca.ECommunications, &mmd); err != nil {
		return
	}
	defer mmd.Release()
	defer func() {
		if err != nil {
			m.close()
		}
	}()

	if m.meter, err = activate(mmd, iidAudioMeterInformation); err != nil {
		return
	}
	if m.client, err = activate(mmd, iidAudioClient); err != nil {
		return
	}
	var format uintptr
	if hr := comCall(m.client, 8, uintptr(unsafe.Pointer(&format))); hr != 0 { // GetMixFormat
		return m, ole.NewError(hr)
	}
	defer ole.CoTaskMemFree(format)
	// compartilhado, buffer de 200 ms (em unidades de 100 ns)
	if hr := comCall(m.client, 3, 0, 0, 2000000, 0, format, 0); hr != 0 { // Initialize
		return m, ole.NewError(hr)
	}
	if hr := comCall(m.client, 14, uintptr(unsafe.Pointer(iidAudioCaptureClient)), uintptr(unsafe.Pointer(&m.capture))); hr != 0 { // GetService
		return m, ole.NewError(hr)
	}
	if hr := comCall(m.client, 10); hr != 0 { // Start
		return m, ole.NewError(hr)
	}
	return m, nil
}

// drain joga fora o audio capturado (so queremos o medidor ligado)
func (m *micTap) drain() {
	for {
		var packet uint32
		if comCall(m.capture, 5, uintptr(unsafe.Pointer(&packet))) != 0 || packet == 0 { // GetNextPacketSize
			return
		}
		var data uintptr
		var frames, flags uint32
		if comCall(m.capture, 3, uintptr(unsafe.Pointer(&data)), uintptr(unsafe.Pointer(&frames)), uintptr(unsafe.Pointer(&flags)), 0, 0) != 0 { // GetBuffer
			return
		}
		comCall(m.capture, 4, uintptr(frames)) // ReleaseBuffer
	}
}

func (sio *SerialIO) sendMic(logger *zap.SugaredLogger, conn io.ReadWriteCloser, done chan struct{}) {
	runtime.LockOSThread() // COM vale por thread
	defer runtime.UnlockOSThread()
	ole.CoInitializeEx(0, ole.COINIT_APARTMENTTHREADED) // S_FALSE (ja iniciado) tambem serve
	defer ole.CoUninitialize()

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	var mic micTap
	var openedAt time.Time
	defer mic.close()

	last := -1
	for {
		select {
		case <-done:
			return
		case <-ticker.C:
		}
		// reabre a cada 10 s: o microfone padrao pode ter mudado
		if mic.meter == 0 || time.Since(openedAt) > 10*time.Second {
			mic.close()
			var err error
			if mic, err = openMic(); err != nil {
				logger.Debugw("No mic", "error", err)
			}
			openedAt = time.Now()
			if mic.meter == 0 {
				continue
			}
		}
		mic.drain()
		var peak float32
		if comCall(mic.meter, 3, uintptr(unsafe.Pointer(&peak))) != 0 { // GetPeakValue
			mic.close()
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

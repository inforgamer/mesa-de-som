package deej

// MESA DE SOM: segurar o botao do relogio troca a saida (fone <-> caixa) no Voicemeeter:
// troca as saidas A1 e A2 da entrada "Voicemeeter Input" (Strip[3]) e da AUX (Strip[4]).

import (
	"errors"
	"fmt"
	"syscall"
	"unsafe"
)

var (
	vmDLL      = syscall.NewLazyDLL(`C:\Program Files (x86)\VB\Voicemeeter\VoicemeeterRemote64.dll`)
	vmLogin    = vmDLL.NewProc("VBVMR_Login")
	vmDirty    = vmDLL.NewProc("VBVMR_IsParametersDirty")
	vmGetFloat = vmDLL.NewProc("VBVMR_GetParameterFloat")
	vmGetStr   = vmDLL.NewProc("VBVMR_GetParameterStringW")
	vmSet      = vmDLL.NewProc("VBVMR_SetParameters")
	vmLoggedIn bool
)

func vmFloat(name string) int {
	var f float32
	p, _ := syscall.BytePtrFromString(name)
	vmGetFloat.Call(uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&f)))
	if f > 0.5 {
		return 1
	}
	return 0
}

func vmString(name string) string {
	buf := make([]uint16, 512)
	p, _ := syscall.BytePtrFromString(name)
	if r, _, _ := vmGetStr.Call(uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&buf[0]))); r != 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}

// toggleOutput troca A1 <-> A2 e devolve o nome da saida que ficou ligada
func toggleOutput() (string, error) {
	if err := vmDLL.Load(); err != nil {
		return "", fmt.Errorf("voicemeeter dll: %w", err)
	}
	if !vmLoggedIn {
		if r, _, _ := vmLogin.Call(); int32(r) < 0 {
			return "", errors.New("VBVMR_Login falhou")
		}
		vmLoggedIn = true
	}
	vmDirty.Call() // atualiza os valores antes de ler
	a1, a2 := vmFloat("Strip[3].A1"), vmFloat("Strip[3].A2")
	x1, x2 := vmFloat("Strip[4].A1"), vmFloat("Strip[4].A2")
	script := fmt.Sprintf("Strip[3].A1=%d;Strip[3].A2=%d;Strip[4].A1=%d;Strip[4].A2=%d;", a2, a1, x2, x1)
	p, _ := syscall.BytePtrFromString(script)
	if r, _, _ := vmSet.Call(uintptr(unsafe.Pointer(p))); r != 0 {
		return "", fmt.Errorf("VBVMR_SetParameters = %d", int32(r))
	}
	bus, label := 1, "A2"
	if a2 == 1 { // A2 estava ligada: agora e a A1
		bus, label = 0, "A1"
	}
	if name := cleanSongText(vmString(fmt.Sprintf("Bus[%d].device.name", bus))); name != "" {
		return name, nil
	}
	return label, nil
}

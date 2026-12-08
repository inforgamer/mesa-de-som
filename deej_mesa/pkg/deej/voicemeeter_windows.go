package deej

// MESA DE SOM: segurar o botao do relogio troca a saida (fone / caixa) no Voicemeeter.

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

func vmReady() error {
	if err := vmDLL.Load(); err != nil {
		return fmt.Errorf("voicemeeter dll: %w", err)
	}
	if !vmLoggedIn {
		if r, _, _ := vmLogin.Call(); int32(r) < 0 {
			return errors.New("VBVMR_Login falhou")
		}
		vmLoggedIn = true
	}
	vmDirty.Call() // atualiza os valores antes de ler
	return nil
}

// currentOutput devolve o texto da saida ligada agora, sem mudar nada
func currentOutput() (string, error) {
	if err := vmReady(); err != nil {
		return "", err
	}
	return outputLabel(vmFloat("Strip[3].A1"), vmFloat("Strip[3].A2")), nil
}

// toggleOutput gira as saidas da entrada "Voicemeeter Input" (Strip[3]):
// A1+A2 -> so A1 -> so A2 -> A1+A2. Devolve o texto pra tela (ate 8 letras).
func toggleOutput() (string, error) {
	if err := vmReady(); err != nil {
		return "", err
	}
	a1, a2 := nextOutput(vmFloat("Strip[3].A1"), vmFloat("Strip[3].A2"))
	p, _ := syscall.BytePtrFromString(fmt.Sprintf("Strip[3].A1=%d;Strip[3].A2=%d;", a1, a2))
	if r, _, _ := vmSet.Call(uintptr(unsafe.Pointer(p))); r != 0 {
		return "", fmt.Errorf("VBVMR_SetParameters = %d", int32(r))
	}
	return outputLabel(a1, a2), nil
}

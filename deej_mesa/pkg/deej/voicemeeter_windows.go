package deej

// MESA DE SOM: o item SAIDA do menu da mesa troca a saida (fone / caixa) no Voicemeeter.

import (
	"errors"
	"fmt"
	"syscall"
	"time"
	"unsafe"
)

var (
	vmDLL      = syscall.NewLazyDLL(`C:\Program Files (x86)\VB\Voicemeeter\VoicemeeterRemote64.dll`)
	vmLogin    = vmDLL.NewProc("VBVMR_Login")
	vmLogout   = vmDLL.NewProc("VBVMR_Logout")
	vmDirty    = vmDLL.NewProc("VBVMR_IsParametersDirty")
	vmGetFloat = vmDLL.NewProc("VBVMR_GetParameterFloat")
	vmSet      = vmDLL.NewProc("VBVMR_SetParameters")
	vmLoggedIn bool
)

func vmFloat(name string) (int, error) {
	var f float32
	p, _ := syscall.BytePtrFromString(name)
	if r, _, _ := vmGetFloat.Call(uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&f))); r != 0 {
		return 0, fmt.Errorf("VBVMR_GetParameterFloat(%s) = %d", name, int32(r))
	}
	if f > 0.5 {
		return 1, nil
	}
	return 0, nil
}

// vmFail desconecta pra a proxima chamada conectar de novo (Voicemeeter fechado e aberto, conexao ruim)
func vmFail(err error) error {
	if vmLoggedIn {
		vmLogout.Call()
		vmLoggedIn = false
	}
	return err
}

func vmReady() error {
	if err := vmDLL.Load(); err != nil {
		return fmt.Errorf("voicemeeter dll: %w", err)
	}
	if !vmLoggedIn {
		r, _, _ := vmLogin.Call()
		if int32(r) < 0 {
			return errors.New("VBVMR_Login falhou")
		}
		vmLoggedIn = true
		if r == 1 { // 1 = conectou, mas o Voicemeeter nao esta aberto
			return vmFail(errors.New("voicemeeter fechado"))
		}
		// logo depois de conectar o Voicemeeter ainda devolve 0 pra tudo: espera ele mandar os valores
		vmDirty.Call()
		time.Sleep(200 * time.Millisecond)
	}
	vmDirty.Call() // atualiza os valores antes de ler
	return nil
}

// vmOutputs le se as saidas A1 e A2 da entrada "Voicemeeter Input" (Strip[3]) estao ligadas
func vmOutputs() (int, int, error) {
	if err := vmReady(); err != nil {
		return 0, 0, err
	}
	a1, err := vmFloat("Strip[3].A1")
	if err != nil {
		return 0, 0, vmFail(err)
	}
	a2, err := vmFloat("Strip[3].A2")
	if err != nil {
		return 0, 0, vmFail(err)
	}
	return a1, a2, nil
}

// currentOutput devolve o texto da saida ligada agora, sem mudar nada
func currentOutput() (string, error) {
	a1, a2, err := vmOutputs()
	if err != nil {
		return "", err
	}
	return outputLabel(a1, a2), nil
}

// toggleOutput gira as saidas: A1+A2 -> so A1 -> so A2 -> A1+A2. Devolve o texto pra tela (ate 8 letras).
func toggleOutput() (string, error) {
	a1, a2, err := vmOutputs()
	if err != nil {
		return "", err
	}
	a1, a2 = nextOutput(a1, a2)
	p, _ := syscall.BytePtrFromString(fmt.Sprintf("Strip[3].A1=%d;Strip[3].A2=%d;", a1, a2))
	if r, _, _ := vmSet.Call(uintptr(unsafe.Pointer(p))); r != 0 {
		return "", vmFail(fmt.Errorf("VBVMR_SetParameters = %d", int32(r)))
	}
	return outputLabel(a1, a2), nil
}

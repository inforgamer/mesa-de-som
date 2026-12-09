package deej

// MESA DE SOM: le a musica que o Spotify esta tocando pelo titulo da janela dele
// ("Artista - Musica"; pausado o titulo vira "Spotify ..." e nao tem " - ").

import (
	"strings"
	"syscall"
	"unsafe"

	"github.com/lxn/win"
	"github.com/mitchellh/go-ps"
)

var procGetWindowTextW = syscall.NewLazyDLL("user32.dll").NewProc("GetWindowTextW")

// O callback e criado UMA vez: o Go aceita no maximo ~2000 syscall.NewCallback por programa,
// e criar um por chamada (1 por segundo) derrubava o deej_mesa depois de ~33 min.
// So a goroutine sendSongs chama currentSong, entao as variaveis abaixo nao precisam de trava.
var (
	songPids   map[uint32]bool
	songFound  string
	songEnumCb = syscall.NewCallback(func(hwnd uintptr, _ uintptr) uintptr {
		var pid uint32
		win.GetWindowThreadProcessId(win.HWND(hwnd), &pid)
		if !songPids[pid] {
			return 1
		}
		buf := make([]uint16, 256)
		n, _, _ := procGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
		title := syscall.UTF16ToString(buf[:n])
		if strings.Contains(title, " - ") {
			songFound = title
			return 0 // achou: para de procurar
		}
		return 1
	})
)

func currentSong() string {
	// le a lista de processos UMA vez (ps.FindProcess le a lista inteira a cada chamada)
	procs, err := ps.Processes()
	if err != nil {
		return ""
	}
	spotify := map[uint32]bool{}
	for _, p := range procs {
		if strings.EqualFold(p.Executable(), "spotify.exe") {
			spotify[uint32(p.Pid())] = true
		}
	}
	if len(spotify) == 0 {
		return ""
	}

	songPids, songFound = spotify, ""
	// hwnd 0 = todas as janelas do topo (igual EnumWindows)
	win.EnumChildWindows(0, songEnumCb, 0)
	song := songFound
	songPids = nil
	return cleanSongText(song)
}

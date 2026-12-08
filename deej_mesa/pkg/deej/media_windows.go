package deej

// MESA DE SOM: o botao play da mesa manda "K:PLAY" / "K:NEXT" / "K:PREV";
// aqui vira a tecla de midia do Windows (funciona no Spotify, YouTube, qualquer player).

import "syscall"

var procKeybdEvent = syscall.NewLazyDLL("user32.dll").NewProc("keybd_event")

var mediaKeys = map[string]uintptr{
	"PLAY": 0xB3, // VK_MEDIA_PLAY_PAUSE
	"NEXT": 0xB0, // VK_MEDIA_NEXT_TRACK
	"PREV": 0xB1, // VK_MEDIA_PREV_TRACK
}

const keyeventfKeyup = 0x0002

// pressMediaKey devolve false se o nome nao for uma tecla conhecida
func pressMediaKey(name string) bool {
	vk, ok := mediaKeys[name]
	if !ok {
		return false
	}
	procKeybdEvent.Call(vk, 0, 0, 0)
	procKeybdEvent.Call(vk, 0, keyeventfKeyup, 0)
	return true
}

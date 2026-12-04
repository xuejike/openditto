//go:build windows

package paste

import "golang.org/x/sys/windows"

// user32 的 keybd_event 注入按键。MVP 选用它而非 SendInput：
// 无需构造 INPUT 结构体，对 Ctrl+V 这类简单组合足够可靠。
var (
	user32         = windows.NewLazySystemDLL("user32.dll")
	procKeybdEvent = user32.NewProc("keybd_event")
)

const (
	vkControl       = 0x11
	vkV             = 0x56
	keyeventfKeyup  = 0x0002
)

// simulatePaste 按下并释放 Ctrl+V。
func simulatePaste() error {
	if err := procKeybdEvent.Find(); err != nil {
		return err
	}
	key := func(vk uintptr, up bool) {
		var flags uintptr
		if up {
			flags = keyeventfKeyup
		}
		procKeybdEvent.Call(vk, 0, flags, 0)
	}
	key(vkControl, false)
	key(vkV, false)
	key(vkV, true)
	key(vkControl, true)
	return nil
}

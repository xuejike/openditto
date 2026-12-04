//go:build windows

package foreground

import "golang.org/x/sys/windows"

var (
	user32                  = windows.NewLazySystemDLL("user32.dll")
	procGetForegroundWindow = user32.NewProc("GetForegroundWindow")
	procMonitorFromWindow   = user32.NewProc("MonitorFromWindow")
)

// monitorDefaultToNearest：窗口跨屏或越界时取最近的显示器。
const monitorDefaultToNearest = 2

// monitor 先 GetForegroundWindow 取前台窗口，再 MonitorFromWindow 查其显示器。
// 热键触发瞬间前台仍是用户的应用（面板尚未显示），故此刻取值正确。
func monitor() (uintptr, bool) {
	if err := procGetForegroundWindow.Find(); err != nil {
		return 0, false
	}
	hwnd, _, _ := procGetForegroundWindow.Call()
	if hwnd == 0 {
		return 0, false
	}
	if err := procMonitorFromWindow.Find(); err != nil {
		return 0, false
	}
	mon, _, _ := procMonitorFromWindow.Call(hwnd, monitorDefaultToNearest)
	if mon == 0 {
		return 0, false
	}
	return mon, true
}

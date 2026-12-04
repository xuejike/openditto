// Package paste 向前台窗口模拟系统粘贴快捷键（Windows 为 Ctrl+V）。
// 这是需要手写平台实现的能力之一：MyGo 提供剪贴板与热键，
// 但不提供向其他应用注入按键。
package paste

// SimulatePaste 发送粘贴快捷键到当前前台窗口。
// 调用前应确保目标应用已恢复前台（面板隐藏后稍作等待）。
func SimulatePaste() error { return simulatePaste() }

// pasteArgv 返回非 Windows 平台模拟粘贴的外部命令 argv。
// 零 cgo 约束下借助系统自带/常见工具注入按键：
// macOS 用 osascript（System Events），Linux X11 用 xdotool、Wayland 用 wtype。
// lookup 探测工具是否存在（通常为 exec.LookPath）；都不可用返回 false。
func pasteArgv(goos string, lookup func(string) (string, error)) ([]string, bool) {
	switch goos {
	case "darwin":
		if _, err := lookup("osascript"); err == nil {
			return []string{"osascript", "-e",
				`tell application "System Events" to keystroke "v" using command down`}, true
		}
	case "linux":
		if _, err := lookup("xdotool"); err == nil {
			return []string{"xdotool", "key", "--clearmodifiers", "ctrl+v"}, true
		}
		if _, err := lookup("wtype"); err == nil {
			return []string{"wtype", "-M", "ctrl", "-P", "v", "-p", "v", "-m", "ctrl"}, true
		}
	}
	return nil, false
}

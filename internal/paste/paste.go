// Package paste 向前台窗口模拟系统粘贴快捷键（Windows 为 Ctrl+V）。
// 这是 MVP 中唯一需要手写平台实现的能力：MyGo 提供剪贴板与热键，
// 但不提供向其他应用注入按键。
package paste

// SimulatePaste 发送粘贴快捷键到当前前台窗口。
// 调用前应确保目标应用已恢复前台（面板隐藏后稍作等待）。
func SimulatePaste() error { return simulatePaste() }

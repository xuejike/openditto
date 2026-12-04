// Package foreground 报告前台窗口（用户正在工作、光标/焦点所在的窗口）
// 落在哪块显示器上。剪贴板面板据此弹在正确的屏幕，而不是鼠标碰巧在的屏幕。
// 这是继按键注入之后第二个手写平台件：MyGo 只暴露鼠标位置，不暴露系统前台窗口。
package foreground

// Monitor 返回前台窗口所在显示器的句柄，与 mygo.Display.ID 对应。
// 没有前台窗口或平台不支持时 ok 为 false，调用方应退回按鼠标选屏。
func Monitor() (id uintptr, ok bool) { return monitor() }

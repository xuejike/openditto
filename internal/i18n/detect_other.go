//go:build !windows

package i18n

// Detect 其他平台在 M3 实现系统语言探测；当前回退简体中文（与现状一致）。
func Detect() Lang { return ZhCN }

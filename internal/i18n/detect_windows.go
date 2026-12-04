//go:build windows

package i18n

import "golang.org/x/sys/windows"

var (
	kernel32                     = windows.NewLazySystemDLL("kernel32.dll")
	procGetUserDefaultUILanguage = kernel32.NewProc("GetUserDefaultUILanguage")
)

// langChinese 是 LANG_CHINESE 的主语言号（含简体/繁体，统一归到简体中文目录）。
const langChinese = 0x04

// Detect 读取 Windows 用户默认 UI 语言：中文归简体中文，其余归英语。
func Detect() Lang {
	if err := procGetUserDefaultUILanguage.Find(); err != nil {
		return ZhCN
	}
	langid, _, _ := procGetUserDefaultUILanguage.Call()
	if langid&0x3ff == langChinese {
		return ZhCN
	}
	return En
}

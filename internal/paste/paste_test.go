package paste

import (
	"errors"
	"slices"
	"testing"
)

// 假 lookup：只认给定的工具名。
func lookupOnly(names ...string) func(string) (string, error) {
	return func(n string) (string, error) {
		if slices.Contains(names, n) {
			return "/usr/bin/" + n, nil
		}
		return "", errors.New("not found")
	}
}

// macOS 用 osascript 注入 Cmd+V。
func TestPasteArgvDarwin(t *testing.T) {
	argv, ok := pasteArgv("darwin", lookupOnly("osascript"))
	if !ok || argv[0] != "osascript" {
		t.Fatalf("darwin argv=%v ok=%v", argv, ok)
	}
	if !slices.Contains(argv, `tell application "System Events" to keystroke "v" using command down`) {
		t.Fatalf("darwin 应注入 Cmd+V: %v", argv)
	}
	if _, ok := pasteArgv("darwin", lookupOnly()); ok {
		t.Fatal("无 osascript 应返回 false")
	}
}

// Linux 优先 xdotool（X11），退回 wtype（Wayland）。
func TestPasteArgvLinux(t *testing.T) {
	argv, ok := pasteArgv("linux", lookupOnly("xdotool", "wtype"))
	if !ok || argv[0] != "xdotool" {
		t.Fatalf("linux 应优先 xdotool: %v", argv)
	}
	argv, ok = pasteArgv("linux", lookupOnly("wtype"))
	if !ok || argv[0] != "wtype" {
		t.Fatalf("linux 无 xdotool 应退回 wtype: %v", argv)
	}
	if _, ok := pasteArgv("linux", lookupOnly()); ok {
		t.Fatal("无工具应返回 false")
	}
}

// 其他平台无实现。
func TestPasteArgvUnsupported(t *testing.T) {
	if _, ok := pasteArgv("freebsd", lookupOnly("xdotool")); ok {
		t.Fatal("freebsd 不应有实现")
	}
}

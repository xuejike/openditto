//go:build !windows

package paste

import (
	"errors"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
)

// simulatePaste 非 Windows 平台借助系统工具注入粘贴快捷键（零 cgo）：
// macOS osascript、Linux xdotool(X11)/wtype(Wayland)。工具缺失时返回明确错误。
func simulatePaste() error {
	argv, ok := pasteArgv(runtime.GOOS, exec.LookPath)
	if !ok {
		return errors.New("当前平台缺少模拟粘贴工具（macOS 需 osascript；Linux 需 xdotool 或 wtype）")
	}
	cmd := exec.Command(argv[0], argv[1:]...)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("模拟粘贴: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

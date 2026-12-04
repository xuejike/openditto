//go:build !windows

package paste

import "errors"

// simulatePaste 其他平台的按键注入在 M3 里程碑实现
// （macOS CGEvent、Linux XTest）。
func simulatePaste() error {
	return errors.New("当前平台暂不支持模拟粘贴")
}

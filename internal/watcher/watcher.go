// Package watcher 订阅系统剪贴板变化，把多格式内容归一化后交给历史服务。
// 这是核心层与 MyGo 之间的桥：核心层不感知框架。
package watcher

import (
	"context"
	"errors"
	"log"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"

	"openditto/internal/core"
)

// maxFormatBytes 限制单个格式的收录大小，防止超大内容撑爆数据库。
const maxFormatBytes = 32 << 20 // 32 MiB

// keepFormats 是 MVP 收录的格式白名单：文本、HTML、PNG、文件列表、Markdown。
// Windows 的 CF_DIB 位图由 MyGo 自动转为 image/png。
var keepFormats = map[transfer.Format]bool{
	transfer.Text:     true,
	transfer.HTML:     true,
	transfer.PNG:      true,
	transfer.URIList:  true,
	transfer.FileList: true,
	transfer.Markdown: true,
}

// concealedMarkers 是各平台密码管理器使用的"机密内容"标记格式。
// 出现任一标记即整条跳过，不记录密码类内容。
var concealedMarkers = map[string]bool{
	"ExcludeClipboardContentFromMonitorProcessing": true, // Windows
	"org.nspasteboard.ConcealedType":               true, // macOS
	"x-kde-passwordManagerHint":                    true, // Linux/KDE
}

// Watcher 监听剪贴板并把新内容写入历史。
type Watcher struct {
	hist     *core.History
	skipHash atomic.Pointer[string]
	off      func()
}

// Start 开始监听。回调在主线程触发，读取与入库放到 goroutine，
// 保持主线程回调短小（MyGo 约定）。
func Start(hist *core.History) *Watcher {
	w := &Watcher{hist: hist}
	w.off = mygo.Clipboard.OnChanged(func() { go w.capture() })
	return w
}

// Stop 停止监听。
func (w *Watcher) Stop() {
	if w.off != nil {
		w.off()
	}
}

// CaptureNow 立即收录当前剪贴板内容。OnChanged 不报告注册时的初始内容，
// 启动时调用它把用户已复制的内容纳入历史。
func (w *Watcher) CaptureNow() { go w.capture() }

// ExpectWrite 声明接下来一次剪贴板写入是本程序的回贴，
// 监听器按哈希跳过一次，避免自己的写入污染历史。
func (w *Watcher) ExpectWrite(hash string) {
	w.skipHash.Store(&hash)
}

// capture 读取当前剪贴板并收录。内容可能在读取前再次变化，
// 读到什么就记什么；重复内容由历史服务按哈希去重。
func (w *Watcher) capture() {
	// 机密标记检查：不读取内容即可判断。
	for _, f := range mygo.Clipboard.Formats() {
		if concealedMarkers[string(f)] {
			return
		}
	}
	// 只请求收录的格式：无参 Read 会渲染全部格式，
	// 任一格式渲染失败都会导致整体失败（如 .NET 写入的 HTML）。
	want := []transfer.Format{
		transfer.Text, transfer.HTML, transfer.PNG,
		transfer.URIList, transfer.FileList, transfer.Markdown,
	}
	data, err := mygo.Clipboard.Read(want...)
	if err != nil {
		if errors.Is(err, transfer.ErrFormat) {
			return // 无可收录格式（空剪贴板等）
		}
		// 某个格式数据损坏（如非法 CF_HTML）时整体读取会失败，
		// 退化为逐格式读取，保住其余可用格式。
		data = transfer.Data{}
		var reps []transfer.Representation
		for _, f := range want {
			b, err := mygo.Clipboard.ReadFormat(f)
			if err != nil || len(b) == 0 || len(b) > maxFormatBytes {
				continue
			}
			reps = append(reps, transfer.Bytes(f, b))
		}
		if len(reps) == 0 {
			return
		}
		data = transfer.New(transfer.NewItem(reps...))
	}
	var formats []core.Format
	for _, item := range data.Items() {
		for _, f := range item.Formats() {
			if concealedMarkers[string(f)] {
				return
			}
			if !keepFormats[f] {
				continue
			}
			b, err := item.Read(f)
			if err != nil || len(b) == 0 || len(b) > maxFormatBytes {
				continue
			}
			formats = append(formats, core.Format{Name: string(f), Data: b})
		}
	}
	files, _ := data.Files()
	clip, ok := core.FromFormats(formats, files, time.Now())
	if !ok {
		return
	}
	// 跳过本程序回贴产生的写入（只消费一次）。
	if p := w.skipHash.Load(); p != nil && *p == clip.Hash {
		w.skipHash.Store(nil)
		return
	}
	if _, _, err := w.hist.Add(context.Background(), clip); err != nil {
		log.Printf("收录剪辑: %v", err)
	}
}

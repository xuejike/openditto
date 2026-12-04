package main

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"openditto/internal/core"
)

// newPerfApp 构造接近真实使用的列表数据，并走 setClips 预计算路径。
func newPerfApp(n int, preview func(i int) string) *app {
	a := newTestApp()
	now := time.Now()
	clips := make([]core.Clip, n)
	for i := range clips {
		clips[i] = core.Clip{
			ID:         int64(i + 1),
			Kind:       core.KindText,
			Preview:    preview(i),
			Text:       "完整文本",
			LastUsedAt: now.Add(-time.Duration(i) * time.Minute),
			UseCount:   i%5 + 1,
		}
	}
	a.setClips(clips)
	a.pasteFn = func(bool) {}
	a.reloadFn = func() {}
	return a
}

// TestArrowKeyPerf 测量方向键连续移动的帧成本（构建+布局），用于回归对比。
// 背景：每次按键框架固定构建约 3 帧；ScrollIntoView 会围绕目标行上下各建
// 一屏的行，长中文预览每帧重复 DirectWrite 整形。优化后仅在目标超出可见
// 范围时滚动，且预览按显示宽度预截断。
// 阈值与机器相关，这里只记录数据不做硬性断言。
func TestArrowKeyPerf(t *testing.T) {
	long := func(i int) string {
		return fmt.Sprintf("第%d条：实物交割中，交易所作为中央对手方承担履约的组织工作，常见违约有两种，买方客户未付货款的划扣足额货款", i)
	}
	cases := []struct {
		name    string
		n       int
		preview func(i int) string
	}{
		{"中文长预览200条", 200, long},
		{"中文短预览200条", 200, func(i int) string { return fmt.Sprintf("第%d条仓单交割", i) }},
		{"ASCII短预览200条", 200, func(i int) string { return fmt.Sprintf("item %d hello world", i) }},
		{"中文长预览10条", 10, long},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a := newPerfApp(tc.n, tc.preview)
			views := 0
			view := func(c *ui.Context) { views++; a.view(c) }
			tt := ui.NewTester(view, panelWidth, panelHeight)
			tt.Key(0, ui.KeyDown) // 预热：首帧含字体/字形初始化
			const n = 60
			views = 0
			start := time.Now()
			for i := 0; i < n; i++ {
				tt.Key(0, ui.KeyDown)
			}
			total := time.Since(start)
			t.Logf("按键×%d 总 %v；每键 %v（构建 %d 次，单帧 %v）",
				n, total, total/n, views/n, total/time.Duration(max(views, 1)))
		})
	}
}

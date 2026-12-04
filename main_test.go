package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"openditto/internal/core"
)

// newTestApp 构造无窗口测试用的面板状态。
func newTestApp() *app {
	now := time.Now()
	return &app{
		clips: []core.Clip{
			{ID: 1, Kind: core.KindText, Preview: "hello world", Text: "hello world", LastUsedAt: now},
			{ID: 2, Kind: core.KindImage, Preview: "图片 100×100", LastUsedAt: now.Add(-time.Hour)},
			{ID: 3, Kind: core.KindFiles, Preview: "2 个文件：a.txt、b.txt", LastUsedAt: now.Add(-2 * time.Hour), Pinned: true},
		},
		thumbs: map[int64]*ui.Bitmap{},
	}
}

// 视图在无窗口环境下渲染，展示全部历史条目。
func TestPanelViewRenders(t *testing.T) {
	a := newTestApp()
	a.pasteFn = func(bool) {}
	a.reloadFn = func() {}
	tt := ui.NewTester(a.view, panelWidth, panelHeight)
	for _, want := range []string{"hello world", "图片 100×100", "2 个文件：a.txt、b.txt"} {
		if !tt.HasText(want) {
			t.Errorf("缺少文本 %q，现有 %q", want, tt.Texts())
		}
	}
}

// 方向键移动选择，Enter 回贴，Ctrl+Enter 纯文本回贴。
func TestPanelKeyboard(t *testing.T) {
	a := newTestApp()
	var pasted []bool
	a.pasteFn = func(plain bool) { pasted = append(pasted, plain) }
	a.reloadFn = func() {}
	tt := ui.NewTester(a.view, panelWidth, panelHeight)

	tt.Key(0, ui.KeyDown)
	if a.chosen != 1 {
		t.Fatalf("Down 后 chosen=%d, want 1", a.chosen)
	}
	tt.Key(0, ui.KeyUp)
	if a.chosen != 0 {
		t.Fatalf("Up 后 chosen=%d, want 0", a.chosen)
	}
	tt.Key(0, ui.KeyEnter)
	if len(pasted) != 1 || pasted[0] {
		t.Fatalf("Enter 应触发原格式回贴: %v", pasted)
	}
	tt.Key(ui.Cmd, ui.KeyEnter)
	if len(pasted) != 2 || !pasted[1] {
		t.Fatalf("Ctrl+Enter 应触发纯文本回贴: %v", pasted)
	}
}

// 输入搜索词更新 query 并触发刷新；Esc 先清空搜索词。
func TestPanelSearchAndEscape(t *testing.T) {
	a := newTestApp()
	a.pasteFn = func(bool) {}
	reload := 0
	a.reloadFn = func() { reload++ }
	tt := ui.NewTester(a.view, panelWidth, panelHeight)

	if err := tt.Click("搜索剪贴板历史"); err != nil {
		t.Fatal(err)
	}
	tt.Type("hello")
	if a.query != "hello" {
		t.Fatalf("query=%q, want hello", a.query)
	}
	if reload == 0 {
		t.Error("输入应触发刷新")
	}
	tt.Key(0, ui.KeyEscape)
	if a.query != "" {
		t.Errorf("Esc 应清空搜索词, query=%q", a.query)
	}
}

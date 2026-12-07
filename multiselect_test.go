package main

import (
	"runtime"
	"testing"

	"github.com/egoist/mygo/ui"

	"openditto/internal/core"
	"openditto/internal/i18n"
)

// newMultiApp 构造多选测试面板：5 条纯文本，Enter 走真实 pasteClip 分支。
func newMultiApp() *app {
	a := newTestApp()
	a.clips = []core.Clip{
		{ID: 1, Kind: core.KindText, Preview: "one", Text: "one"},
		{ID: 2, Kind: core.KindText, Preview: "two", Text: "two"},
		{ID: 3, Kind: core.KindText, Preview: "three", Text: "three"},
		{ID: 4, Kind: core.KindText, Preview: "four", Text: "four"},
		{ID: 5, Kind: core.KindText, Preview: "five", Text: "five"},
	}
	a.pasteFn = a.pasteClip
	a.reloadFn = func() {}
	return a
}

// Shift+Down 两次选中 0..2，Enter 合并回贴三条（按列表顺序）。
func TestShiftDownSelectsRangeAndMerges(t *testing.T) {
	a := newMultiApp()
	var merged []core.Clip
	a.pasteMergedFn = func(clips []core.Clip) { merged = append(merged, clips...) }
	tt := ui.NewTester(a.view, panelWidth, panelHeight)

	tt.Key(ui.Shift, ui.KeyDown)
	tt.Key(ui.Shift, ui.KeyDown)
	if a.chosen != 2 || !a.selActive {
		t.Fatalf("Shift+Down×2 后 chosen=%d active=%v, want 2/true", a.chosen, a.selActive)
	}
	if lo, hi := a.selRange(); lo != 0 || hi != 2 {
		t.Fatalf("范围=%d..%d, want 0..2", lo, hi)
	}
	tt.Key(0, ui.KeyEnter)
	if len(merged) != 3 {
		t.Fatalf("应合并回贴 3 条, got %d", len(merged))
	}
	for i, want := range []int64{1, 2, 3} {
		if merged[i].ID != want {
			t.Fatalf("第 %d 条 ID=%d, want %d", i, merged[i].ID, want)
		}
	}
	if a.selActive {
		t.Fatal("合并回贴后应退出多选")
	}
}

// 先普通移动到第 3 条，再 Shift+Up 向上扩选：范围 1..2。
func TestShiftUpSelectsUpward(t *testing.T) {
	a := newMultiApp()
	a.pasteMergedFn = func([]core.Clip) {}
	tt := ui.NewTester(a.view, panelWidth, panelHeight)

	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(ui.Shift, ui.KeyUp)
	if a.chosen != 1 || a.selAnchor != 2 {
		t.Fatalf("chosen=%d anchor=%d, want 1/2", a.chosen, a.selAnchor)
	}
	if lo, hi := a.selRange(); lo != 1 || hi != 2 {
		t.Fatalf("范围=%d..%d, want 1..2", lo, hi)
	}
}

// 普通方向键移动应退出多选。
func TestPlainArrowClearsSelection(t *testing.T) {
	a := newMultiApp()
	a.pasteMergedFn = func([]core.Clip) {}
	tt := ui.NewTester(a.view, panelWidth, panelHeight)

	tt.Key(ui.Shift, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	if a.selActive {
		t.Fatal("普通 Down 应退出多选")
	}
	if a.chosen != 2 {
		t.Fatalf("chosen=%d, want 2", a.chosen)
	}
}

// Esc 退出多选（无搜索词时不清空其他状态）。
func TestEscapeClearsSelection(t *testing.T) {
	a := newMultiApp()
	a.pasteMergedFn = func([]core.Clip) {}
	tt := ui.NewTester(a.view, panelWidth, panelHeight)

	tt.Key(ui.Shift, ui.KeyDown)
	tt.Key(0, ui.KeyEscape)
	if a.selActive {
		t.Fatal("Esc 应退出多选")
	}
}

// 多选时底部显示已选条数与合并粘贴提示。
func TestSelectedFooterShowsCount(t *testing.T) {
	a := newMultiApp()
	a.pasteMergedFn = func([]core.Clip) {}
	tt := ui.NewTester(a.view, panelWidth, panelHeight)

	tt.Key(ui.Shift, ui.KeyDown)
	if !tt.HasText(i18n.T("panel.selectedCount", 2)) {
		t.Fatalf("底部应显示已选 2 条提示, 现有 %q", tt.Texts())
	}
}

// 搜索框聚焦时（真实使用状态）Shift+方向键仍应驱动列表多选。
func TestShiftSelectWithInputFocused(t *testing.T) {
	a := newMultiApp()
	a.pasteMergedFn = func([]core.Clip) {}
	tt := ui.NewTester(a.view, panelWidth, panelHeight)

	if err := tt.Click(i18n.T("panel.searchPlaceholder")); err != nil {
		t.Fatal(err)
	}
	tt.Type("o") // 输入字符落到搜索框，证明焦点确在输入框（真实使用状态）
	if a.query != "o" {
		t.Fatalf("搜索框应已聚焦并接收输入, query=%q", a.query)
	}
	tt.Key(ui.Shift, ui.KeyDown)
	if a.chosen != 1 || !a.selActive {
		t.Fatalf("输入框聚焦时 Shift+Down 应多选: chosen=%d active=%v", a.chosen, a.selActive)
	}
}

// 合并文本按平台换行符连接。
func TestMergeClipTexts(t *testing.T) {
	got := mergeClipTexts([]string{"a", "b", "c"})
	want := "a\nb\nc"
	if runtime.GOOS == "windows" {
		want = "a\r\nb\r\nc"
	}
	if got != want {
		t.Fatalf("merge=%q, want %q", got, want)
	}
	if mergeClipTexts(nil) != "" {
		t.Fatal("空列表应返回空串")
	}
}

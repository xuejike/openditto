package main

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

// 序号徽标=快速粘贴热键数字：1–9、第 10 条为 0；超出/停用/搜索时为空。
func TestQuickBadge(t *testing.T) {
	a := newTestApp()
	for i := range a.quick {
		a.quick[i] = "Ctrl+Alt+1" // 全部启用
	}
	cases := []struct {
		i    int
		want string
	}{
		{0, "1"}, {2, "3"}, {9, "0"}, {10, ""}, {quickCount, ""},
	}
	for _, c := range cases {
		if got := a.quickBadge(c.i); got != c.want {
			t.Errorf("quickBadge(%d)=%q, want %q", c.i, got, c.want)
		}
	}
	a.quick[1] = "" // 停用槽位无热键
	if got := a.quickBadge(1); got != "" {
		t.Errorf("停用槽位应无徽标: %q", got)
	}
	a.query = "hello" // 搜索顺序与槽位不一致
	if got := a.quickBadge(0); got != "" {
		t.Errorf("搜索时应无徽标: %q", got)
	}
	a.query = "   " // 纯空白等同无搜索
	if got := a.quickBadge(0); got != "1" {
		t.Errorf("空白搜索词应显示徽标: %q", got)
	}
}

// 面板渲染序号徽标；停用槽位与搜索时隐藏。
func TestPanelShowsQuickBadge(t *testing.T) {
	a := newTestApp()
	a.pasteFn = func(bool) {}
	a.reloadFn = func() {}
	for i := range a.quick {
		a.quick[i] = "Ctrl+Alt+1"
	}
	tt := ui.NewTester(a.view, panelWidth, panelHeight)
	for _, d := range []string{"1", "2", "3"} {
		if !slices.Contains(tt.Texts(), d) {
			t.Errorf("缺少序号徽标 %q，现有 %q", d, tt.Texts())
		}
	}

	a.quick[1] = ""
	tt2 := ui.NewTester(a.view, panelWidth, panelHeight)
	if slices.Contains(tt2.Texts(), "2") {
		t.Errorf("停用槽位不应显示徽标 2，现有 %q", tt2.Texts())
	}

	a.query = "hello"
	tt3 := ui.NewTester(a.view, panelWidth, panelHeight)
	if slices.Contains(tt3.Texts(), "1") {
		t.Errorf("搜索时不应显示徽标，现有 %q", tt3.Texts())
	}
}

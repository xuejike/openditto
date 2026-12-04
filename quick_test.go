package main

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"openditto/internal/core"
	"openditto/internal/i18n"
	"openditto/internal/storage"
)

// newQuickHistory 在临时库写入 n 条文本历史，时间递增（越新越靠前）。
func newQuickHistory(t *testing.T, n int) *core.History {
	t.Helper()
	repo, err := storage.Open(context.Background(), filepath.Join(t.TempDir(), "quick.db"))
	if err != nil {
		t.Skipf("SQLite 原生模块不可用: %v", err)
	}
	t.Cleanup(func() { repo.Close() })
	ctx := context.Background()
	base := time.Now()
	for i := 0; i < n; i++ {
		c, ok := core.FromFormats([]core.Format{
			{Name: core.FormatText, Data: []byte(fmt.Sprintf("clip%d", i))},
		}, nil, base.Add(time.Duration(i)*time.Minute))
		if !ok {
			t.Fatalf("归一化第 %d 条失败", i)
		}
		if err := repo.Insert(ctx, &c); err != nil {
			t.Fatal(err)
		}
	}
	return core.NewHistory(repo, defaultCapacity)
}

// quickPaste(n) 取最近第 n 条回贴；条数不足则不动作。
func TestQuickPaste(t *testing.T) {
	a := &app{hist: newQuickHistory(t, 3)}
	got := make(chan core.Clip, 1)
	a.pasteClipFn = func(c core.Clip, plain bool) {
		if plain {
			t.Error("快速粘贴应为原格式")
		}
		got <- c
	}

	// 时间递增插入：clip2 最新。Recent 顺序 clip2、clip1、clip0。
	a.quickPaste(2)
	select {
	case c := <-got:
		if c.Text != "clip1" {
			t.Fatalf("quickPaste(2)=%q, want clip1", c.Text)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("quickPaste(2) 未触发回贴")
	}

	// 只有 3 条，取第 5 条应忽略。
	a.quickPaste(5)
	select {
	case c := <-got:
		t.Fatalf("条数不足不应回贴，却得到 %q", c.Text)
	case <-time.After(200 * time.Millisecond):
	}
}

// 槽位映射：-1 主热键，0..9 快速粘贴；持久化键 shortcut / quick1..quick10。
func TestSlotHelpers(t *testing.T) {
	a := &app{shortcut: "Alt+Shift+Space"}
	a.quick[0] = "Ctrl+Alt+1"
	if a.slotAcc(-1) != "Alt+Shift+Space" || a.slotAcc(0) != "Ctrl+Alt+1" {
		t.Fatal("slotAcc 映射错误")
	}
	a.setSlotAcc(2, "Ctrl+Alt+3")
	if a.quick[2] != "Ctrl+Alt+3" {
		t.Fatal("setSlotAcc 应写入对应槽位")
	}
	if slotKey(-1) != "shortcut" || slotKey(0) != "quick1" || slotKey(9) != "quick10" {
		t.Fatal("slotKey 映射错误")
	}
}

// 录制快速粘贴槽位：注销旧键、注册新键、持久化 quickN。
func TestQuickSlotRecord(t *testing.T) {
	a := newSettingsApp()
	a.quick = defaultQuick
	f := &fakeShortcuts{}
	f.install(a)
	tt := ui.NewTester(a.settingsView, 420, 900)
	if err := tt.Click(i18n.T("settings.tabKeys")); err != nil {
		t.Fatal(err)
	}

	if err := tt.Click("修改第2条"); err != nil {
		t.Fatal(err)
	}
	if !a.recording || a.recSlot != 1 {
		t.Fatalf("应进入第2条录制: recording=%v recSlot=%d", a.recording, a.recSlot)
	}
	if len(f.unregistered) != 1 || f.unregistered[0] != defaultQuick[1] {
		t.Fatalf("录制开始应注销该槽位旧键: %v", f.unregistered)
	}
	tt.Key(ui.Ctrl|ui.Alt, ui.Key8)
	if a.recording {
		t.Fatal("录制成功后应退出录制状态")
	}
	if a.quick[1] != "Ctrl+Alt+8" {
		t.Fatalf("quick[1]=%q, want Ctrl+Alt+8", a.quick[1])
	}
	if len(f.saved) != 1 || f.saved[0] != [2]string{"quick2", "Ctrl+Alt+8"} {
		t.Fatalf("应持久化 quick2: %v", f.saved)
	}
	// 主热键不受影响。
	if a.shortcut != "Alt+Shift+Space" {
		t.Fatalf("录制快速槽位不应改动主热键: %q", a.shortcut)
	}
}

// 停用快速粘贴槽位：注销热键、清空并持久化哨兵值 "-"。
func TestQuickSlotDisable(t *testing.T) {
	a := newSettingsApp()
	a.quick = defaultQuick
	f := &fakeShortcuts{}
	f.install(a)
	tt := ui.NewTester(a.settingsView, 420, 900)
	if err := tt.Click(i18n.T("settings.tabKeys")); err != nil {
		t.Fatal(err)
	}

	if err := tt.Click("停用第3条"); err != nil {
		t.Fatal(err)
	}
	if a.quick[2] != "" {
		t.Fatalf("停用后应为空: %q", a.quick[2])
	}
	if len(f.unregistered) != 1 || f.unregistered[0] != defaultQuick[2] {
		t.Fatalf("停用应注销该槽位热键: %v", f.unregistered)
	}
	if len(f.saved) != 1 || f.saved[0] != [2]string{"quick3", quickDisabled} {
		t.Fatalf("停用应持久化哨兵值: %v", f.saved)
	}
	if !tt.HasText("未设置") {
		t.Errorf("停用后应显示未设置，现有 %q", tt.Texts())
	}
}

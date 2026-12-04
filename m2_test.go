package main

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"openditto/internal/i18n"
)

// Ctrl+T 进入标签编辑，输入后 Enter 保存并退出编辑态。
func TestTagEditCommit(t *testing.T) {
	a := &app{hist: newQuickHistory(t, 2), thumbs: map[int64]*ui.Bitmap{}}
	a.pasteFn = func(bool) {}
	a.reloadFn = func() {}
	clips, err := a.hist.Recent(context.Background(), 10)
	if err != nil {
		t.Fatal(err)
	}
	a.setClips(clips)
	tt := ui.NewTester(a.view, panelWidth, panelHeight)

	tt.Key(ui.Cmd, ui.KeyT)
	if !a.tagEditing {
		t.Fatal("Ctrl+T 应进入标签编辑态")
	}
	if err := tt.Click(i18n.T("panel.tagPlaceholder")); err != nil {
		t.Fatal(err)
	}
	tt.Type("work, home")
	tt.Key(0, ui.KeyEnter)
	if a.tagEditing {
		t.Fatal("Enter 应退出标签编辑态")
	}
	// SetTags 在 goroutine 中执行，轮询等待落库。
	deadline := time.Now().Add(3 * time.Second)
	for {
		got, err := a.hist.Recent(context.Background(), 10)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) > 0 && slices.Equal(got[0].Tags, []string{"work", "home"}) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("标签未落库: %v", got[0].Tags)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// 设置页忽略规则：添加持久化并生效、删除移除。
func TestIgnoreSettings(t *testing.T) {
	a := newSettingsApp()
	f := &fakeShortcuts{}
	f.install(a)
	a.reloadFn = func() {}
	tt := ui.NewTester(a.settingsView, 420, 1200)
	if err := tt.Click(i18n.T("settings.ignore")); err != nil {
		t.Fatal(err)
	}

	if err := tt.Click(i18n.T("settings.ignorePlaceholder")); err != nil {
		t.Fatal(err)
	}
	tt.Type("secret")
	tt.Click(i18n.T("settings.ignoreAdd"))
	if len(a.ignore) != 1 || a.ignore[0] != "secret" {
		t.Fatalf("忽略规则=%v", a.ignore)
	}
	if a.ignoreDraft != "" {
		t.Errorf("添加后应清空输入: %q", a.ignoreDraft)
	}
	saved := false
	for _, kv := range f.saved {
		if kv[0] == "ignore" && kv[1] == "secret" {
			saved = true
		}
	}
	if !saved {
		t.Fatalf("应持久化 ignore: %v", f.saved)
	}

	tt.Click(i18n.T("settings.ignoreRemoveItem", 1))
	if len(a.ignore) != 0 {
		t.Fatalf("删除后忽略规则=%v", a.ignore)
	}
}

// 设置页"启动时自动检查更新"开关：点击标签切换并持久化。
func TestUpdateAutoToggle(t *testing.T) {
	a := newSettingsApp()
	f := &fakeShortcuts{}
	f.install(a)
	a.reloadFn = func() {}
	tt := ui.NewTester(a.settingsView, 420, 1200)

	tt.Click(i18n.T("settings.updateAuto"))
	if !a.updateAuto || !a.appliedUpdate {
		t.Fatalf("开关应生效: auto=%v applied=%v", a.updateAuto, a.appliedUpdate)
	}
	saved := false
	for _, kv := range f.saved {
		if kv[0] == "updateAuto" && kv[1] == "1" {
			saved = true
		}
	}
	if !saved {
		t.Fatalf("应持久化 updateAuto=1: %v", f.saved)
	}
}

// 设置页"粘贴后恢复剪贴板"开关：点击标签切换并持久化。
func TestRestoreToggle(t *testing.T) {
	a := newSettingsApp()
	f := &fakeShortcuts{}
	f.install(a)
	a.reloadFn = func() {}
	tt := ui.NewTester(a.settingsView, 420, 1200)

	tt.Click(i18n.T("settings.restore"))
	if !a.restoreClip || !a.appliedRestore {
		t.Fatalf("开关应生效: restore=%v applied=%v", a.restoreClip, a.appliedRestore)
	}
	saved := false
	for _, kv := range f.saved {
		if kv[0] == "restore" && kv[1] == "1" {
			saved = true
		}
	}
	if !saved {
		t.Fatalf("应持久化 restore=1: %v", f.saved)
	}
}

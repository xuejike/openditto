package main

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"openditto/internal/i18n"
)

// 设置页切换语言：即时生效、持久化、界面重绘为对应语言。
func TestSettingsLanguageSwitch(t *testing.T) {
	a := newSettingsApp()
	f := &fakeShortcuts{}
	f.install(a)
	a.reloadFn = func() {}
	tt := ui.NewTester(a.settingsView, 420, 900)
	t.Cleanup(func() { i18n.Set(i18n.ZhCN) })

	if err := tt.Click("English"); err != nil {
		t.Fatal(err)
	}
	if i18n.Current() != i18n.En {
		t.Fatalf("切到 English 后当前语言=%q", i18n.Current())
	}
	if a.langIndex != 2 || a.appliedLang != 2 {
		t.Fatalf("语言索引应生效: lang=%d applied=%d", a.langIndex, a.appliedLang)
	}
	saved := false
	for _, kv := range f.saved {
		if kv[0] == "lang" && kv[1] == "en" {
			saved = true
		}
	}
	if !saved {
		t.Fatalf("应持久化 lang=en: %v", f.saved)
	}
	if !tt.HasText("Settings") {
		t.Errorf("设置页应重绘为英文，现有 %q", tt.Texts())
	}

	// 切回简体中文。
	if err := tt.Click("简体中文"); err != nil {
		t.Fatal(err)
	}
	if i18n.Current() != i18n.ZhCN {
		t.Fatalf("切回后当前语言=%q", i18n.Current())
	}
	if !tt.HasText("设置") {
		t.Errorf("设置页应重绘为中文，现有 %q", tt.Texts())
	}
}

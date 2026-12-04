package main

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"openditto/internal/i18n"
)

// 设置页分 tab：各 tab 只显示自己的分区，切换后互不堆叠。
func TestSettingsTabs(t *testing.T) {
	a := newSettingsApp()
	f := &fakeShortcuts{}
	f.install(a)
	a.reloadFn = func() {}
	tt := ui.NewTester(a.settingsView, 420, 560)

	// 默认通用 tab：有语言/容量，无快捷键/忽略分区。
	if !tt.HasText(i18n.T("settings.language")) {
		t.Fatalf("通用 tab 应含语言，现有 %q", tt.Texts())
	}
	if tt.HasText(i18n.T("settings.quick")) || tt.HasText(i18n.T("settings.ignoreHint")) {
		t.Fatalf("通用 tab 不应含快捷键/忽略分区，现有 %q", tt.Texts())
	}

	// 快捷键 tab：有主热键/快速粘贴，无语言。
	tt.Click(i18n.T("settings.tabKeys"))
	if !tt.HasText(i18n.T("settings.quick")) {
		t.Fatalf("快捷键 tab 应含快速粘贴，现有 %q", tt.Texts())
	}
	if tt.HasText(i18n.T("settings.language")) {
		t.Fatalf("快捷键 tab 不应含语言，现有 %q", tt.Texts())
	}

	// 忽略 tab：有忽略提示、填写说明与新增输入。
	tt.Click(i18n.T("settings.ignore"))
	if !tt.HasText(i18n.T("settings.ignoreHint")) {
		t.Fatalf("忽略 tab 应含提示，现有 %q", tt.Texts())
	}
	if !tt.HasText(i18n.T("settings.ignoreHelp1")) || !tt.HasText(i18n.T("settings.ignoreExamples")) {
		t.Fatalf("忽略 tab 应含填写说明与示例，现有 %q", tt.Texts())
	}
	if tt.HasText(i18n.T("settings.quick")) {
		t.Fatalf("忽略 tab 不应含快捷键，现有 %q", tt.Texts())
	}
}

package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// 设置页点击自启开关本体应切换 openAtLogin 并触发应用。
func TestSettingsLoginSwitchClick(t *testing.T) {
	a := newSettingsApp()
	tt := ui.NewTester(a.settingsView, 420, 460)
	if a.openAtLogin {
		t.Fatal("初始应为关闭")
	}
	if err := tt.Click("开机自动启动"); err != nil {
		t.Fatalf("点击开关失败: %v", err)
	}
	if !a.openAtLogin {
		t.Fatalf("点击后 openAtLogin 仍为 false，开关未切换")
	}
	if a.appliedLogin != a.openAtLogin {
		t.Fatalf("applyLogin 未执行: applied=%v open=%v", a.appliedLogin, a.openAtLogin)
	}
}

// 回归：开关右侧的文字标签也可点击切换（开关本体小，用户习惯点标签）。
func TestSettingsLoginLabelClick(t *testing.T) {
	a := newSettingsApp()
	tt := ui.NewTester(a.settingsView, 420, 460)
	r, ok := tt.Find("开机自动启动")
	if !ok {
		t.Fatal("找不到开关")
	}
	// 标签在开关右侧，点其中心偏右处
	tt.ClickAt(r.X+r.W+30, r.Y+r.H/2)
	if !a.openAtLogin {
		t.Fatal("点击文字标签应切换自启开关")
	}
	if a.appliedLogin != a.openAtLogin {
		t.Fatalf("applyLogin 未执行: applied=%v open=%v", a.appliedLogin, a.openAtLogin)
	}
	// 再点一次应切回关闭
	tt.ClickAt(r.X+r.W+30, r.Y+r.H/2)
	if a.openAtLogin {
		t.Fatal("再次点击标签应切回关闭")
	}
}

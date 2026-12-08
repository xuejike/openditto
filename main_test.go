package main

import (
	"errors"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"openditto/internal/core"
	"openditto/internal/i18n"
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

	if err := tt.Click("搜索剪贴板历史（支持拼音）"); err != nil {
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

// newSettingsApp 构造无窗口测试用的设置页状态。
func newSettingsApp() *app {
	a := newTestApp()
	a.shortcut = "Alt+Shift+Space"
	a.capacity, a.appliedCapacity = 500, 500
	return a
}

// fakeShortcuts 记录热键注册/注销/持久化调用，可模拟注册失败。
type fakeShortcuts struct {
	registered   []string
	unregistered []string
	saved        [][2]string
	fail         bool
}

func (f *fakeShortcuts) install(a *app) {
	a.registerFn = func(acc string, fn func()) error {
		if f.fail {
			return errors.New("快捷键被占用")
		}
		f.registered = append(f.registered, acc)
		return nil
	}
	a.unregisterFn = func(acc string) { f.unregistered = append(f.unregistered, acc) }
	a.saveFn = func(k, v string) { f.saved = append(f.saved, [2]string{k, v}) }
}

// 录制新热键：注销旧键、注册新键、持久化并更新显示。
func TestSettingsShortcutRecord(t *testing.T) {
	a := newSettingsApp()
	f := &fakeShortcuts{}
	f.install(a)
	tt := ui.NewTester(a.settingsView, 420, 460)
	if err := tt.Click(i18n.T("settings.tabKeys")); err != nil {
		t.Fatal(err)
	}

	if err := tt.Click("修改"); err != nil {
		t.Fatal(err)
	}
	if !a.recording {
		t.Fatal("点击修改后应进入录制状态")
	}
	if len(f.unregistered) != 1 || f.unregistered[0] != "Alt+Shift+Space" {
		t.Fatalf("录制开始应注销旧热键: %v", f.unregistered)
	}
	tt.Key(ui.Ctrl|ui.Alt, ui.KeyV)
	if a.recording {
		t.Fatal("录制成功后应退出录制状态")
	}
	if a.shortcut != "Ctrl+Alt+V" {
		t.Fatalf("shortcut=%q, want Ctrl+Alt+V", a.shortcut)
	}
	if len(f.registered) != 1 || f.registered[0] != "Ctrl+Alt+V" {
		t.Fatalf("应注册新热键: %v", f.registered)
	}
	if len(f.saved) != 1 || f.saved[0] != [2]string{"shortcut", "Ctrl+Alt+V"} {
		t.Fatalf("应持久化新热键: %v", f.saved)
	}
	if !tt.HasText(keys("Ctrl+Alt+V")) { // macOS 上显示为 ⌃⌥V
		t.Errorf("设置页应显示新热键，现有 %q", tt.Texts())
	}
}

// 注册失败（被占用）：保持录制、提示错误、原热键不变。
func TestSettingsShortcutRecordConflict(t *testing.T) {
	a := newSettingsApp()
	f := &fakeShortcuts{fail: true}
	f.install(a)
	tt := ui.NewTester(a.settingsView, 420, 460)
	if err := tt.Click(i18n.T("settings.tabKeys")); err != nil {
		t.Fatal(err)
	}

	if err := tt.Click("修改"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl|ui.Alt, ui.KeyV)
	if !a.recording {
		t.Fatal("注册失败应留在录制状态供重试")
	}
	if a.shortcut != "Alt+Shift+Space" {
		t.Fatalf("注册失败不应改动热键: %q", a.shortcut)
	}
	if !tt.HasText("该组合不可用（可能被系统或其他程序占用），请换一个") {
		t.Errorf("应显示占用提示，现有 %q", tt.Texts())
	}
}

// Esc 取消录制：恢复原热键。
func TestSettingsShortcutRecordCancel(t *testing.T) {
	a := newSettingsApp()
	f := &fakeShortcuts{}
	f.install(a)
	tt := ui.NewTester(a.settingsView, 420, 460)
	if err := tt.Click(i18n.T("settings.tabKeys")); err != nil {
		t.Fatal(err)
	}

	if err := tt.Click("修改"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEscape)
	if a.recording {
		t.Fatal("Esc 应取消录制")
	}
	if a.shortcut != "Alt+Shift+Space" {
		t.Fatalf("取消不应改动热键: %q", a.shortcut)
	}
	if len(f.registered) != 1 || f.registered[0] != "Alt+Shift+Space" {
		t.Fatalf("取消后应恢复注册原热键: %v", f.registered)
	}
}

// 裸字母不接受；F1-F12 可单独作热键。
func TestSettingsShortcutRecordBareKey(t *testing.T) {
	a := newSettingsApp()
	f := &fakeShortcuts{}
	f.install(a)
	tt := ui.NewTester(a.settingsView, 420, 460)
	if err := tt.Click(i18n.T("settings.tabKeys")); err != nil {
		t.Fatal(err)
	}

	if err := tt.Click("修改"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyV)
	if !a.recording || a.shortcut != "Alt+Shift+Space" {
		t.Fatalf("裸字母不应被接受: recording=%v shortcut=%q", a.recording, a.shortcut)
	}
	tt.Key(0, ui.KeyF5)
	if a.recording || a.shortcut != "F5" {
		t.Fatalf("F5 应可单独作热键: recording=%v shortcut=%q", a.recording, a.shortcut)
	}
}

// 按前台窗口显示器句柄选屏：命中返回该屏，未命中交由调用方退回鼠标选屏。
func TestDisplayByMonitor(t *testing.T) {
	ds := []mygo.Display{
		{ID: 100, WorkArea: mygo.Rectangle{X: 0, Y: 0, Width: 1920, Height: 1080}},
		{ID: 200, WorkArea: mygo.Rectangle{X: 1920, Y: 0, Width: 2560, Height: 1440}},
	}
	d, ok := displayByMonitor(ds, 200)
	if !ok || d.ID != 200 || d.WorkArea.X != 1920 {
		t.Fatalf("应命中句柄 200 的屏幕: ok=%v d=%+v", ok, d)
	}
	if _, ok := displayByMonitor(ds, 999); ok {
		t.Error("无匹配句柄时应返回 false")
	}
	if _, ok := displayByMonitor(nil, 100); ok {
		t.Error("空列表应返回 false")
	}
}

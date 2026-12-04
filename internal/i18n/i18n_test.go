package i18n

import (
	"testing"
	"time"

	"openditto/internal/core"
)

// 目录完整性：各语言键集合一致，避免漏译。
func TestCatalogComplete(t *testing.T) {
	zh, en := catalog[ZhCN], catalog[En]
	for k := range zh {
		if _, ok := en[k]; !ok {
			t.Errorf("en 缺键 %q", k)
		}
	}
	for k := range en {
		if _, ok := zh[k]; !ok {
			t.Errorf("zh 缺键 %q", k)
		}
	}
}

// 未知键返回键名本身，便于发现漏配。
func TestUnknownKey(t *testing.T) {
	if got := T("no.such.key"); got != "no.such.key" {
		t.Fatalf("未知键应返回键名: %q", got)
	}
}

// 预览本地化：图片/文件/空内容模板按语言渲染，用户文本原样保留。
func TestLocalizePreview(t *testing.T) {
	Set(En)
	t.Cleanup(func() { Set(ZhCN) })
	cases := []struct {
		kind core.Kind
		in   string
		want string
	}{
		{core.KindImage, "图片 100×200", "Image 100×200"},
		{core.KindImage, "图片", "Image"},
		{core.KindFiles, "3 个文件：a.txt、b.txt、c.txt", "3 files: a.txt, b.txt, c.txt"},
		{core.KindFiles, "4 个文件：a.txt、b.txt、c.txt…", "4 files: a.txt, b.txt, c.txt…"},
		{core.KindFiles, "文件", "Files"},
		{core.KindHTML, "HTML 内容", "HTML content"},
		{core.KindText, "（空文本）", "(empty text)"},
		{core.KindText, "图片 100×200", "图片 100×200"}, // 用户文本恰似模板，不应误译
		{core.KindText, "hello world", "hello world"},
	}
	for _, c := range cases {
		if got := LocalizePreview(c.kind, c.in); got != c.want {
			t.Errorf("LocalizePreview(%s,%q)=%q, want %q", c.kind, c.in, got, c.want)
		}
	}
}

// 相对时间按语言渲染。
func TestRelativeTime(t *testing.T) {
	now := time.Now()
	Set(En)
	if got := RelativeTime(now.Add(-30*time.Second), now); got != "just now" {
		t.Errorf("en 刚刚=%q", got)
	}
	if got := RelativeTime(now.Add(-5*time.Minute), now); got != "5 min ago" {
		t.Errorf("en 分钟=%q", got)
	}
	Set(ZhCN)
	if got := RelativeTime(now.Add(-5*time.Minute), now); got != "5 分钟前" {
		t.Errorf("zh 分钟=%q", got)
	}
	if got := RelativeTime(now.Add(-2*24*time.Hour), now); got != "2 天前" {
		t.Errorf("zh 天=%q", got)
	}
}

// Resolve：显式标签直取，auto/空跟随系统（返回合法语言）。
func TestResolve(t *testing.T) {
	if Resolve("en") != En || Resolve("zh-CN") != ZhCN {
		t.Fatal("显式标签解析错误")
	}
	if l := Resolve("auto"); l != ZhCN && l != En {
		t.Fatalf("auto 应返回合法语言: %q", l)
	}
}

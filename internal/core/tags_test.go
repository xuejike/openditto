package core

import (
	"slices"
	"testing"
)

// ParseTags：多分隔符、去空白、转小写、去重保序。
func TestParseTags(t *testing.T) {
	got := ParseTags(" Work, home，work ; 中文 x ")
	want := []string{"work", "home", "中文", "x"}
	if !slices.Equal(got, want) {
		t.Fatalf("ParseTags=%v, want %v", got, want)
	}
	if len(ParseTags("  ,， ")) != 0 {
		t.Fatal("空输入应返回空")
	}
}

// JoinTags/SplitTags 往返与哨兵包裹。
func TestJoinSplitTags(t *testing.T) {
	if JoinTags(nil) != "" {
		t.Fatal("空标签应存空串")
	}
	s := JoinTags([]string{"a", "b"})
	if s != ",a,b," {
		t.Fatalf("JoinTags=%q", s)
	}
	if !slices.Equal(SplitTags(s), []string{"a", "b"}) {
		t.Fatalf("SplitTags=%v", SplitTags(s))
	}
	if SplitTags("") != nil {
		t.Fatal("空串应解析为 nil")
	}
}

// SplitTagQuery：#词为标签过滤，其余为文本查询。
func TestSplitTagQuery(t *testing.T) {
	tags, rest := SplitTagQuery("#work nihao #Home")
	if !slices.Equal(tags, []string{"work", "home"}) || rest != "nihao" {
		t.Fatalf("tags=%v rest=%q", tags, rest)
	}
	tags, rest = SplitTagQuery("plain query")
	if len(tags) != 0 || rest != "plain query" {
		t.Fatalf("无标签时 tags=%v rest=%q", tags, rest)
	}
	tags, rest = SplitTagQuery("#only")
	if !slices.Equal(tags, []string{"only"}) || rest != "" {
		t.Fatalf("纯标签 tags=%v rest=%q", tags, rest)
	}
}

// 忽略规则：不区分大小写子串，匹配文本与预览；空规则不命中。
func TestIgnoreRules(t *testing.T) {
	r := ParseIgnore(" secret \n\nToken\n")
	if len(r) != 2 {
		t.Fatalf("ParseIgnore=%v", r)
	}
	if !r.Match(Clip{Text: "my SECRET value"}) {
		t.Error("应不区分大小写命中文本")
	}
	if !r.Match(Clip{Preview: "图片 token 截图"}) {
		t.Error("应命中预览")
	}
	if r.Match(Clip{Text: "hello"}) {
		t.Error("不应误命中")
	}
	if (IgnoreRules(nil)).Match(Clip{Text: "secret"}) {
		t.Error("空规则不应命中")
	}
	if r.String() != "secret\nToken" {
		t.Fatalf("String=%q", r.String())
	}
}

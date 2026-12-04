package core

import (
	"strings"
	"testing"
)

// 全拼与首字母索引的基本规则：小写、去空白、ASCII 原样。
func TestPinyinIndex(t *testing.T) {
	full, initials := PinyinIndex("你好世界")
	if !strings.Contains(full, "nihao") {
		t.Errorf("全拼应含 nihao: %q", full)
	}
	if !strings.Contains(initials, "nhsj") {
		t.Errorf("首字母应含 nhsj: %q", initials)
	}
	// 空白去掉：分词书写也能匹配
	full, _ = PinyinIndex("你 好")
	if full != "nihao" {
		t.Errorf("去空白: %q", full)
	}
	// ASCII 原样保留并小写
	full, initials = PinyinIndex("Hello World")
	if full != "helloworld" || initials != "helloworld" {
		t.Errorf("ASCII: full=%q initials=%q", full, initials)
	}
	// 混合文本
	full, initials = PinyinIndex("你好world")
	if !strings.Contains(full, "nihaoworld") || !strings.Contains(initials, "nhworld") {
		t.Errorf("混合: full=%q initials=%q", full, initials)
	}
}

// 多音字常见词：重庆(chongqing)、银行(yinhang) 的读音组合都要覆盖。
func TestPinyinIndexHeteronym(t *testing.T) {
	full, initials := PinyinIndex("重庆")
	if !strings.Contains(full, "chongqing") {
		t.Errorf("重庆全拼应含 chongqing: %q", full)
	}
	if !strings.Contains(initials, "cq") {
		t.Errorf("重庆首字母应含 cq: %q", initials)
	}
	full, initials = PinyinIndex("银行")
	if !strings.Contains(full, "yinhang") {
		t.Errorf("银行全拼应含 yinhang: %q", full)
	}
	if !strings.Contains(initials, "yh") {
		t.Errorf("银行首字母应含 yh: %q", initials)
	}
}

// 索引只覆盖前 PinyinMaxRunes 个字符，防止超大文本拖慢收录。
func TestPinyinIndexCap(t *testing.T) {
	full, initials := PinyinIndex(strings.Repeat("a", PinyinMaxRunes+1000))
	if len(full) != PinyinMaxRunes || len(initials) != PinyinMaxRunes {
		t.Errorf("索引应截断到 %d 字符: full=%d initials=%d", PinyinMaxRunes, len(full), len(initials))
	}
}

// 查询归一化与索引规则一致。
func TestNormalizePinyin(t *testing.T) {
	if got := NormalizePinyin("Ni Hao"); got != "nihao" {
		t.Errorf("got %q, want nihao", got)
	}
	if got := NormalizePinyin("  "); got != "" {
		t.Errorf("纯空白应归一化为空: %q", got)
	}
}

package core

import (
	"strings"
	"unicode"

	"github.com/mozillazg/go-pinyin"
)

// 拼音搜索索引：把文本转成无声调全拼与首字母串，
// 让 "nihao" 或 "nh" 也能找到“你好”。
// 多音字生成有限读音组合（覆盖“重庆/银行”等常见词），超出上限按首选读音。

const (
	// PinyinMaxRunes 是索引覆盖的最大字符数，超长文本只索引开头部分。
	PinyinMaxRunes = 2000
	// pinyinMaxVariants 是多音字读音组合上限，防止索引膨胀。
	pinyinMaxVariants = 16
)

// pinyinArgs 启用多音字模式；非中文字符（ASCII、数字、标点）原样保留。
var pinyinArgs = func() pinyin.Args {
	a := pinyin.NewArgs()
	a.Heteronym = true
	a.Fallback = func(r rune, _ pinyin.Args) []string { return []string{string(r)} }
	return a
}()

// PinyinIndex 生成文本的全拼与首字母索引：小写、去空白。
// 多音字的多种读音组合以空格分隔；查询会去掉空白，不会跨组合误配。
func PinyinIndex(s string) (full, initials string) {
	fullVars := []string{""}
	initVars := []string{""}
	n := 0
	for _, r := range s {
		if n >= PinyinMaxRunes {
			break
		}
		n++
		if unicode.IsSpace(r) {
			continue
		}
		pys := pinyin.SinglePinyin(r, pinyinArgs)
		if len(pys) == 0 {
			continue
		}
		for i := range pys {
			pys[i] = strings.ToLower(pys[i]) // 非中文 fallback 保留原样，需统一小写
		}
		if len(pys) == 1 || len(fullVars)*len(pys) > pinyinMaxVariants {
			// 单读音，或组合预算用尽：所有组合都追加首选读音。
			py := pys[0]
			fl := firstLetter(py)
			for i := range fullVars {
				fullVars[i] += py
				initVars[i] += fl
			}
			continue
		}
		// 多音字展开：现有组合 × 各读音。
		nf := make([]string, 0, len(fullVars)*len(pys))
		ni := make([]string, 0, len(initVars)*len(pys))
		for i, v := range fullVars {
			for _, py := range pys {
				nf = append(nf, v+py)
				ni = append(ni, initVars[i]+firstLetter(py))
			}
		}
		fullVars, initVars = nf, ni
	}
	return strings.Join(fullVars, " "), strings.Join(initVars, " ")
}

// firstLetter 取读音首字母；非中文读音（如标点）保留整个字符。
func firstLetter(py string) string {
	return string([]rune(py)[0])
}

// NormalizePinyin 归一化拼音查询：小写、去空白，与索引规则一致。
func NormalizePinyin(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if !unicode.IsSpace(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

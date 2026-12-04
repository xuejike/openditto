package core

import "strings"

// JoinTags 以哨兵逗号包裹存储（",a,b,"），便于用 LIKE '%,a,%' 精确匹配单个标签，
// 避免标签 "a" 误配 "ab"。空列表返回空串。
func JoinTags(tags []string) string {
	if len(tags) == 0 {
		return ""
	}
	return "," + strings.Join(tags, ",") + ","
}

// SplitTags 解析 JoinTags 的存储值。
func SplitTags(s string) []string {
	s = strings.Trim(s, ",")
	if s == "" {
		return nil
	}
	return strings.Split(s, ",")
}

// ParseTags 把用户输入归一化为标签列表：按逗号/中文逗号/空白分隔，
// 去空白、转小写、去重（保留首次出现顺序）。
func ParseTags(s string) []string {
	fields := strings.FieldsFunc(s, func(r rune) bool {
		return r == ',' || r == '，' || r == ' ' || r == '\t' || r == '\n' || r == ';' || r == '；'
	})
	seen := make(map[string]bool, len(fields))
	tags := make([]string, 0, len(fields))
	for _, f := range fields {
		f = strings.ToLower(strings.TrimSpace(f))
		if f == "" || seen[f] {
			continue
		}
		seen[f] = true
		tags = append(tags, f)
	}
	return tags
}

// IgnoreRules 是忽略规则列表：不区分大小写的子串匹配。
type IgnoreRules []string

// ParseIgnore 把多行文本解析为忽略规则（逐行去空白、丢弃空行）。
func ParseIgnore(s string) IgnoreRules {
	var r IgnoreRules
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			r = append(r, line)
		}
	}
	return r
}

// String 序列化为多行文本，供持久化。
func (r IgnoreRules) String() string { return strings.Join(r, "\n") }

// Match 报告剪辑是否命中任一规则：匹配完整文本与预览（含文件/图片摘要）。
func (r IgnoreRules) Match(c Clip) bool {
	if len(r) == 0 {
		return false
	}
	hay := strings.ToLower(c.Text + "\n" + c.Preview)
	for _, rule := range r {
		if strings.Contains(hay, strings.ToLower(rule)) {
			return true
		}
	}
	return false
}

// SplitTagQuery 把搜索词拆为 #标签 过滤与其余文本查询。
// 例如 "#work nihao" → tags=["work"], rest="nihao"。
func SplitTagQuery(query string) (tags []string, rest string) {
	var restFields []string
	for _, f := range strings.Fields(query) {
		if strings.HasPrefix(f, "#") && len(f) > 1 {
			tags = append(tags, strings.ToLower(strings.TrimPrefix(f, "#")))
		} else {
			restFields = append(restFields, f)
		}
	}
	return tags, strings.Join(restFields, " ")
}

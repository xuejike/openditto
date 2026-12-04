// Package core 是 openDitto 的平台/框架无关核心：剪辑模型、归一化、
// 哈希去重与历史管理。本包不 import MyGo，便于将来替换 UI 框架。
package core

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"image"
	_ "image/png" // 注册 PNG 解码，用于读取图片尺寸
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Kind 是剪辑的主要类型，决定列表图标与预览方式。
type Kind string

const (
	KindText  Kind = "text"
	KindHTML  Kind = "html"
	KindImage Kind = "image"
	KindFiles Kind = "files"
)

// 常用格式名。与 MyGo transfer 包的 MIME 命名保持一致，
// 但核心层不依赖它，由 watcher 负责转换。
const (
	FormatText     = "text/plain"
	FormatHTML     = "text/html"
	FormatPNG      = "image/png"
	FormatURIList  = "text/uri-list"
	FormatFileList = "application/x-mygo-file-list"
	FormatMarkdown = "text/markdown"
)

// Format 是剪辑的一种表示：格式名 + 原始字节。
type Format struct {
	Name string
	Data []byte
}

// Clip 是一条剪贴板历史记录。元数据（不含 Formats）用于列表展示，
// Formats 仅在回贴时按需加载。
type Clip struct {
	ID         int64
	Hash       string // 全部格式内容的 SHA-256，用于去重
	Kind       Kind
	Preview    string // 单行摘要，列表主文案
	Text       string // 完整纯文本，供搜索；无文本时为空
	Pinyin     string // 全拼索引：小写无空白，多音字组合空格分隔
	Initials   string // 拼音首字母索引，规则同 Pinyin
	Formats    []Format
	CreatedAt  time.Time
	LastUsedAt time.Time
	UseCount   int
	Pinned     bool
}

// ComputeHash 对格式集合计算稳定哈希：按格式名排序后，
// 依次写入 名字、长度、内容，避免拼接歧义。
func ComputeHash(formats []Format) string {
	sorted := slices.Clone(formats)
	slices.SortFunc(sorted, func(a, b Format) int { return strings.Compare(a.Name, b.Name) })
	h := sha256.New()
	var lenBuf [8]byte
	for _, f := range sorted {
		h.Write([]byte(f.Name))
		h.Write([]byte{0})
		binary.BigEndian.PutUint64(lenBuf[:], uint64(len(f.Data)))
		h.Write(lenBuf[:])
		h.Write(f.Data)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// FromFormats 把剪贴板格式归一化为一条剪辑。
// files 是文件列表的路径（由 watcher 从系统剪贴板解析），仅用于生成预览。
// 没有可记录内容时返回 false。
func FromFormats(formats []Format, files []string, now time.Time) (Clip, bool) {
	keep := make([]Format, 0, len(formats))
	for _, f := range formats {
		if len(f.Data) > 0 {
			keep = append(keep, f)
		}
	}
	if len(keep) == 0 && len(files) == 0 {
		return Clip{}, false
	}
	c := Clip{
		Formats:    keep,
		CreatedAt:  now,
		LastUsedAt: now,
		UseCount:   1,
	}
	c.Hash = ComputeHash(keep)

	byName := make(map[string][]byte, len(keep))
	for _, f := range keep {
		byName[f.Name] = f.Data
	}
	c.Text = string(byName[FormatText])

	switch {
	case len(files) > 0 || len(byName[FormatFileList]) > 0 || len(byName[FormatURIList]) > 0:
		c.Kind = KindFiles
		c.Preview = filesPreview(files)
	case len(byName[FormatPNG]) > 0:
		c.Kind = KindImage
		c.Preview = imagePreview(byName[FormatPNG])
	case len(byName[FormatHTML]) > 0:
		c.Kind = KindHTML
		c.Preview = textPreview(c.Text)
		if c.Preview == "" {
			c.Preview = "HTML 内容"
		}
	default:
		c.Kind = KindText
		c.Preview = textPreview(c.Text)
		if c.Preview == "" {
			c.Preview = "（空文本）"
		}
	}
	// 拼音索引：优先完整文本；文件列表用全部路径（预览只显示前 3 个）；
	// 其余（图片等）用预览文案。
	src := c.Text
	if src == "" && len(files) > 0 {
		src = strings.Join(files, "\n")
	}
	if src == "" {
		src = c.Preview
	}
	c.Pinyin, c.Initials = PinyinIndex(src)
	return c, true
}

// textPreview 折叠空白为单行并截断。
func textPreview(s string) string {
	return truncate(strings.Join(strings.Fields(s), " "), 120)
}

// imagePreview 读取 PNG 尺寸生成摘要。
func imagePreview(pngData []byte) string {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(pngData))
	if err != nil {
		return "图片"
	}
	return fmt.Sprintf("图片 %d×%d", cfg.Width, cfg.Height)
}

// filesPreview 生成文件列表摘要。
func filesPreview(files []string) string {
	if len(files) == 0 {
		return "文件"
	}
	names := make([]string, 0, min(len(files), 3))
	for _, p := range files[:min(len(files), 3)] {
		names = append(names, filepath.Base(p))
	}
	s := strings.Join(names, "、")
	if len(files) > 3 {
		s += "…"
	}
	return truncate(fmt.Sprintf("%d 个文件：%s", len(files), s), 120)
}

// truncate 按 rune 截断，超长补省略号。
func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}

// RelativeTime 生成中文相对时间描述，用于列表副文案。
func RelativeTime(t time.Time, now time.Time) string {
	d := now.Sub(t)
	switch {
	case d < time.Minute:
		return "刚刚"
	case d < time.Hour:
		return fmt.Sprintf("%d 分钟前", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%d 小时前", int(d.Hours()))
	case d < 30*24*time.Hour:
		return fmt.Sprintf("%d 天前", int(d.Hours()/24))
	default:
		return t.Format("2006-01-02")
	}
}

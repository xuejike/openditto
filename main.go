// openDitto 是跨平台剪贴板管理器：监听系统剪贴板、保留多格式历史，
// 全局热键呼出无边框面板，搜索后一键回贴到原应用。
// MVP 面向 Windows；核心逻辑在 internal/core，与 UI 框架解耦。
//
//	go tool mygo dev    # 开发运行
//	go tool mygo build  # 打包
package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"github.com/oneo-me/onevra/source/components"
	"github.com/oneo-me/onevra/source/theme"

	"openditto/internal/core"
	"openditto/internal/foreground"
	"openditto/internal/i18n"
	"openditto/internal/logo"
	"openditto/internal/paste"
	"openditto/internal/storage"
	"openditto/internal/update"
	"openditto/internal/watcher"
)

// logoPNG 是品牌 logo（512），用作窗口/任务栏图标。
//
//go:embed resources/logo.png
var logoPNG []byte

// mygoConfigJSON 内嵌打包配置：纯 go build 时 mygo 不注入版本号，
// 检查更新以此处的 version 字段兜底，保证任何构建方式版本都正确。
//
//go:embed mygo.json
var mygoConfigJSON []byte

// appVersion 返回当前应用版本：优先 mygo 打包注入的版本，否则读内嵌 mygo.json。
func appVersion() string {
	if v := mygo.App.Version(); v != "" {
		return v
	}
	return versionFromConfig(mygoConfigJSON)
}

// versionFromConfig 从 mygo.json 内容提取 version 字段；解析失败返回空串。
func versionFromConfig(data []byte) string {
	var cfg struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return ""
	}
	return cfg.Version
}

const (
	panelWidth, panelHeight = 680, 480
	iconSize                = 22 // DIPs
	thumbSize               = 34 // DIPs
	listLimit               = 200
	defaultCapacity         = 500
)

// 快捷键依次尝试：避开 Alt+Space（Raycast/PowerToys 占用）。
var defaultShortcuts = []string{"Alt+Shift+Space", "CmdOrCtrl+Alt+Shift+Space"}

// quickCount 快速粘贴槽位数：不打开面板直接回贴第 1–10 条。
const quickCount = 10

// defaultQuick 快速粘贴默认热键：Ctrl+Alt+1..9，第 10 条用 Ctrl+Alt+0。
var defaultQuick = [quickCount]string{
	"Ctrl+Alt+1", "Ctrl+Alt+2", "Ctrl+Alt+3", "Ctrl+Alt+4", "Ctrl+Alt+5",
	"Ctrl+Alt+6", "Ctrl+Alt+7", "Ctrl+Alt+8", "Ctrl+Alt+9", "Ctrl+Alt+0",
}

// quickDisabled 是持久化里表示"停用该槽位"的哨兵值（区别于未设置的空串）。
const quickDisabled = "-"

// SVG 图标（Lucide 风格，stroke 继承主题色）。
var (
	searchIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/></svg>`))
	textIcon   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><path d="M14 2v6h6"/><path d="M16 13H8"/><path d="M16 17H8"/></svg>`))
	htmlIcon   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m16 18 6-6-6-6"/><path d="m8 6-6 6 6 6"/></svg>`))
	imageIcon  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="3" width="18" height="18" rx="2"/><circle cx="9" cy="9" r="2"/><path d="m21 15-3.1-3.1a2 2 0 0 0-2.8 0L6 21"/></svg>`))
	filesIcon  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20 20a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.9a2 2 0 0 1-1.69-.9L9.6 3.9A2 2 0 0 0 7.93 3H4a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2Z"/></svg>`))
	tagIcon    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20.59 13.41l-7.17 7.17a2 2 0 0 1-2.83 0L2 12V2h10l8.59 8.59a2 2 0 0 1 0 2.82z"/><line x1="7" y1="7" x2="7.01" y2="7"/></svg>`))
)

func kindIcon(k core.Kind) *ui.SVG {
	switch k {
	case core.KindHTML:
		return htmlIcon
	case core.KindImage:
		return imageIcon
	case core.KindFiles:
		return filesIcon
	default:
		return textIcon
	}
}

// app 持有面板展示的状态。视图与回调在主线程读写它；
// 数据库等慢操作在 goroutine 完成后经 Window.Update 发布。
type app struct {
	panel       *mygo.Window
	settingsWin *mygo.Window
	tray        *mygo.Tray
	trayShow    *mygo.MenuItem // 托盘“显示剪贴板”项，热键变更后同步加速器
	shortcut    string
	quick       [quickCount]string // 快速粘贴第 1–10 条的热键（空=停用）
	recording   bool               // 设置页正在录制新热键
	recSlot     int                // 录制目标：-1 主热键，0..9 快速粘贴槽位
	shortcutErr string             // 最近一次录制失败的原因
	recFocus    ui.Handle          // 录制框焦点

	hist  *core.History
	repo  *storage.Repo
	watch *watcher.Watcher

	clips     []core.Clip
	previews  []string // 与 clips 平行：按显示宽度截断的预览，reload 时预计算
	subs      []string // 与 clips 平行的副文案，reload 时预计算，避免每帧格式化
	query     string
	chosen    int
	selActive bool // Shift 多选态：锚点到当前项的连续范围
	selAnchor int  // 多选锚点（首次按 Shift+方向键时的 chosen）
	list      ui.ListState
	input     ui.Handle
	thumbs    map[int64]*ui.Bitmap

	reloadSeq atomic.Int64
	quitting  bool

	// 依赖注入，便于 ui.Tester 无窗口测试。
	pasteFn       func(plain bool)
	pasteClipFn   func(clip core.Clip, plain bool) // 实际回贴一条（默认 pasteClipAsync）
	pasteMergedFn func(clips []core.Clip)          // 实际合并回贴多选（默认 pasteMergedAsync）
	reloadFn      func()
	registerFn    func(acc string, fn func()) error // 试注册全局热键并绑定回调
	unregisterFn  func(acc string)                  // 注销全局热键
	saveFn        func(key, val string)             // 异步持久化设置

	// 设置页状态：applied* 记录已生效值，用于识别用户改动。
	capacity        float64
	appliedCapacity float64
	openAtLogin     bool
	appliedLogin    bool
	langIndex       int // 语言选择：0 跟随系统，1 简体中文，2 英语
	appliedLang     int
	settingsTab     int  // 设置页当前 tab：0 通用，1 快捷键，2 忽略规则
	restoreClip     bool // 粘贴后恢复剪贴板
	appliedRestore  bool
	updateAuto      bool // 启动时自动检查更新
	appliedUpdate   bool
	ignore          core.IgnoreRules // 忽略规则（镜像 watcher，供设置页展示）
	ignoreDraft     string           // 设置页新增忽略规则输入
	ignoreInput     ui.Handle
	tagEditing      bool   // 面板正在编辑所选条目标签
	tagDraft        string // 标签编辑草稿（逗号分隔）
	tagInput        ui.Handle
	panelScale      float64 // 面板当前所在屏缩放；跨缩放屏唤醒时重建面板避免拉伸旧位图
}

// view 构建快捷面板：搜索框 + 虚拟化历史列表 + 底部提示。
func (a *app) view(c *ui.Context) {
	theme.Apply(c)
	t := c.Theme()
	root := c.Root()
	if c.Vibrancy() {
		root.Background(ui.Transparent) // 让毛玻璃材质透出来
	} else {
		root.Background(t.Background)
	}
	// 标签编辑态：Enter 保存、Esc 取消，屏蔽其余列表快捷键避免误粘贴/删除。
	if a.tagEditing {
		if c.Shortcut(0, ui.KeyEscape) {
			a.tagEditing = false
		}
		if c.Shortcut(0, ui.KeyEnter) {
			a.commitTags()
		}
	} else {
		// 多选时 Esc 先退出多选；有搜索词时 Esc 先清空，再按一次关闭面板。
		if a.selActive && c.Shortcut(0, ui.KeyEscape) {
			a.clearSelection()
		}
		if a.query != "" && c.Shortcut(0, ui.KeyEscape) {
			a.query = ""
			a.requestReload()
		}
		// Shift+方向键扩展多选范围；普通方向键移动并退出多选。
		if c.Shortcut(ui.Shift, ui.KeyDown) {
			a.extendSelection(a.chosen + 1)
		}
		if c.Shortcut(ui.Shift, ui.KeyUp) {
			a.extendSelection(a.chosen - 1)
		}
		if c.Shortcut(0, ui.KeyDown) {
			a.clearSelection()
			a.choose(a.chosen + 1)
		}
		if c.Shortcut(0, ui.KeyUp) {
			a.clearSelection()
			a.choose(a.chosen - 1)
		}
		if c.Shortcut(0, ui.KeyEnter) {
			a.pasteFn(false)
		}
		if c.Shortcut(ui.Cmd, ui.KeyEnter) {
			a.pasteFn(true) // 纯文本粘贴
		}
		if c.Shortcut(0, ui.KeyDelete) {
			a.deleteChosen()
		}
		if c.Shortcut(ui.Cmd, ui.KeyP) {
			a.pinChosen()
		}
		if c.Shortcut(ui.Cmd, ui.KeyT) {
			a.startTagEdit()
		}
	}
	c.OnShortcut(ui.Cmd, ui.KeyQ, mygo.App.Quit)

	ui.Column(c).Fill().Children(func() {
		ui.Row(c).Padding(16, 18).Gap(12).AlignItems(ui.Center).Children(func() {
			if a.tagEditing {
				ui.Icon(c, tagIcon).FontSize(20).TextColor(t.TextMuted)
				ti := ui.TextInputBase(c, &a.tagDraft).Bind(&a.tagInput).Grow(1).FontSize(20).
					Placeholder(i18n.T("panel.tagPlaceholder")).Label(i18n.T("panel.tagPlaceholder"))
				if ti.Submitted() {
					a.commitTags()
				}
				ui.Text(c, i18n.T("panel.tagHint")).FontSize(11).TextColor(t.TextMuted)
			} else {
				ui.Icon(c, searchIcon).FontSize(20).TextColor(t.TextMuted)
				input := ui.TextInputBase(c, &a.query).Bind(&a.input).Grow(1).FontSize(20).
					Placeholder(i18n.T("panel.searchPlaceholder")).Label(i18n.T("panel.searchPlaceholder"))
				if input.Changed() {
					a.requestReload()
				}
				// 输入框聚焦时 Enter 优先由它消费。
				if input.Submitted() {
					a.pasteFn(false)
				}
			}
		})
		ui.Divider(c)
		a.list.Selected = &a.chosen
		a.list.KeepAccent = true // 搜索框持有键盘焦点
		a.list.Key = func(i int) any { return a.clips[i].ID }
		a.list.Label = func(i int) string { return a.preview(i) }
		list := ui.List(c, &a.list, len(a.clips), func(i int) { a.row(c, i) }).Grow(1).Padding(6).Children(func() {
			if len(a.clips) == 0 {
				msg := i18n.T("panel.empty")
				if a.query != "" {
					msg = i18n.T("panel.emptySearch")
				}
				ui.Text(c, msg).TextColor(t.TextMuted).Padding(16)
			}
		})
		if list.Submitted() {
			a.pasteFn(false)
		}
		ui.Divider(c)
		ui.Row(c).Padding(8, 16).Gap(16).Children(func() {
			ui.Text(c, i18n.T("panel.footerToggle", keys(a.shortcut))).FontSize(11).TextColor(t.TextMuted).Grow(1)
			if a.multiSelected() {
				lo, hi := a.selRange()
				ui.Text(c, i18n.T("panel.selectedCount", hi-lo+1)).FontSize(11).TextColor(t.TextMuted)
			} else {
				ui.Text(c, i18n.T("panel.footerHints", keys("Cmd"), keys("Cmd"), keys("Cmd"))).
					FontSize(11).TextColor(t.TextMuted)
			}
		})
	})
}

// row 渲染一条历史：类型图标/缩略图 + 预览 + 时间与使用信息。
func (a *app) row(c *ui.Context, i int) {
	clip := a.clips[i]
	t := c.Theme()
	bg := ui.Transparent
	text, muted := t.Text, t.TextMuted
	lo, hi := a.selRange()
	if i == a.chosen {
		bg = t.Accent.Alpha(0.85)
		text, muted = t.AccentText, t.AccentText.Alpha(0.75)
	} else if a.selActive && i >= lo && i <= hi {
		bg = t.Accent.Alpha(0.30) // 多选范围内非光标行：浅色强调
	}
	ui.Row(c).Padding(6, 10).Gap(12).AlignItems(ui.Center).Radius(8).Background(bg).Children(func() {
		// 快速粘贴槽位序号（热键数字），固定宽度保证有无徽标时图标对齐。
		ui.Text(c, a.quickBadge(i)).FontSize(11).TextColor(muted).Width(12)
		if clip.Kind == core.KindImage {
			if b := a.thumbs[clip.ID]; b != nil {
				ui.Image(c, b).Size(thumbSize, thumbSize)
			} else {
				ui.Icon(c, imageIcon).FontSize(iconSize).TextColor(muted)
			}
		} else {
			ui.Icon(c, kindIcon(clip.Kind)).FontSize(iconSize).TextColor(muted)
		}
		ui.Column(c).Grow(1).Gap(1).Children(func() {
			ui.Text(c, a.preview(i)).TextColor(text).SingleLine()
			ui.Text(c, a.subtitle(i)).FontSize(11).TextColor(muted).SingleLine()
		})
	})
}

// quickBadge 返回第 i 条对应的快速粘贴热键数字（1–9，第 10 条为 0），
// 便于按 Ctrl+Alt+数字 时一眼对应。仅无搜索词且该槽位启用时显示：
// 搜索会改变顺序、与热键槽位不一致；停用的槽位没有热键。其余返回空串（仍占位对齐）。
func (a *app) quickBadge(i int) string {
	if strings.TrimSpace(a.query) != "" || i >= quickCount || a.quick[i] == "" {
		return ""
	}
	if i == quickCount-1 {
		return "0"
	}
	return strconv.Itoa(i + 1)
}

// preview 返回条目的显示预览；reload 已预计算，
// 测试等直接赋 clips 的场景退回即时截断。
func (a *app) preview(i int) string {
	if i < len(a.previews) {
		return a.previews[i]
	}
	return displayPreview(i18n.LocalizePreview(a.clips[i].Kind, a.clips[i].Preview))
}

// previewDisplayUnits 是预览显示的宽度预算（半角单位）：
// 面板 680 DIP 扣除列表/行内边距、图标与间距后约 610 DIP，
// 默认字号下每半角单位约 6.5 DIP。框架仍会按实际字形宽度做最终 ellipsis。
const previewDisplayUnits = 94

// displayPreview 按显示宽度截断预览：宽字符（中日韩等）计 2 单位、其他计 1。
// 完整预览有 120 字符，约三倍于可见长度；SingleLine 文本每帧都会对全文
// 做 DirectWrite 整形，截掉不可见部分可大幅降低方向键移动时的帧成本。
func displayPreview(s string) string {
	units := 0
	for i, r := range s {
		w := 1
		if wideRune(r) {
			w = 2
		}
		if units+w > previewDisplayUnits {
			return s[:i] + "…"
		}
		units += w
	}
	return s
}

// wideRune 报告字符是否占两个半角宽度（CJK/全角等）。
func wideRune(r rune) bool {
	switch {
	case r >= 0x1100 && r <= 0x115F, // 韩文字母
		r >= 0x2E80 && r <= 0xA4CF, // CJK 部首、汉字、假名等
		r >= 0xAC00 && r <= 0xD7A3, // 韩文音节
		r >= 0xF900 && r <= 0xFAFF, // CJK 兼容表意
		r >= 0xFE30 && r <= 0xFE4F, // CJK 兼容形式
		r >= 0xFF00 && r <= 0xFF60, // 全角形式
		r >= 0xFFE0 && r <= 0xFFE6,
		r >= 0x20000 && r <= 0x3FFFD: // CJK 扩展
		return true
	}
	return false
}

// subtitle 返回条目副文案（相对时间/使用次数/置顶）。
// reload 已批量预计算；测试等直接赋 clips 的场景退回即时计算。
func (a *app) subtitle(i int) string {
	if i < len(a.subs) {
		return a.subs[i]
	}
	return clipSubtitle(a.clips[i], time.Now())
}

// clipSubtitle 生成单条副文案（当前语言）。
func clipSubtitle(clip core.Clip, now time.Time) string {
	sub := i18n.RelativeTime(clip.LastUsedAt, now)
	if clip.UseCount > 1 {
		sub += " · " + i18n.T("subtitle.used", clip.UseCount)
	}
	if clip.Pinned {
		sub += " · " + i18n.T("subtitle.pinned")
	}
	if len(clip.Tags) > 0 {
		for _, t := range clip.Tags {
			sub += " · #" + t
		}
	}
	return sub
}

// keys 按平台拼写快捷键修饰键。
func keys(s string) string {
	if runtime.GOOS != "darwin" {
		return s
	}
	return strings.NewReplacer("CmdOrCtrl+", "⌘", "Cmd+", "⌘", "Ctrl+", "⌃", "Alt+", "⌥", "Shift+", "⇧").Replace(s)
}

// choose 移动选中项。目标已在可见范围内时不滚动：
// ScrollIntoView 会让列表围绕目标行上下各建一屏的行，
// 每次按键都触发会显著加重帧成本（方向键卡顿的主因之一）。
func (a *app) choose(i int) {
	if len(a.clips) == 0 {
		return
	}
	i = max(0, min(i, len(a.clips)-1))
	a.chosen = i
	a.list.Choose(i)                // 告知列表是应用在选择（清 selKey）；Selected 未绑定时也不影响 chosen
	first, last := a.list.Visible() // last 为含边界；首帧前返回 0,-1
	if i < first || i > last {
		a.list.ScrollIntoView(i)
	}
}

// extendSelection 进入/扩展 Shift 多选：首次按下记录当前项为锚点，再移动光标。
// 选中范围始终为锚点到 chosen 的连续区间。
func (a *app) extendSelection(i int) {
	if len(a.clips) == 0 {
		return
	}
	if !a.selActive {
		a.selActive = true
		a.selAnchor = a.chosen
	}
	a.choose(i)
}

// clearSelection 退出多选态（普通方向键移动、Esc、刷新、粘贴后调用）。
func (a *app) clearSelection() {
	a.selActive = false
}

// selRange 返回多选范围（含端点）；未多选时返回 chosen,chosen。
func (a *app) selRange() (int, int) {
	if !a.selActive || a.selAnchor >= len(a.clips) || a.chosen >= len(a.clips) {
		return a.chosen, a.chosen
	}
	if a.selAnchor <= a.chosen {
		return a.selAnchor, a.chosen
	}
	return a.chosen, a.selAnchor
}

// multiSelected 报告是否选中了多条（范围大于 1）。
func (a *app) multiSelected() bool {
	lo, hi := a.selRange()
	return a.selActive && hi > lo
}

func (a *app) requestReload() {
	if a.reloadFn != nil {
		a.reloadFn()
	}
}

// reload 在 goroutine 查询数据库，结果经 Update 发布回主线程；
// 序列号丢弃过期结果，避免快速输入时旧查询覆盖新查询。
func (a *app) reload() {
	seq := a.reloadSeq.Add(1)
	q := strings.TrimSpace(a.query)
	go func() {
		ctx := context.Background()
		var clips []core.Clip
		var err error
		if q == "" {
			clips, err = a.hist.Recent(ctx, listLimit)
		} else {
			clips, err = a.hist.Search(ctx, q, listLimit)
		}
		if err != nil {
			log.Printf("查询历史: %v", err)
			return
		}
		a.panel.Update(func() {
			if seq != a.reloadSeq.Load() {
				return
			}
			a.setClips(clips)
			a.chosen = 0
			a.clearSelection()
			a.list.Choose(0)
			if len(clips) > 0 {
				a.list.ScrollTo(0, ui.Start) // 新结果从头显示
			}
			a.loadThumbs(clips)
		})
	}()
}

// setClips 更新列表数据，并预计算显示文案：
// 预览按显示宽度截断、副文案批量生成，避免每帧重复整形长文本与格式化时间。
func (a *app) setClips(clips []core.Clip) {
	a.clips = clips
	a.previews = make([]string, len(clips))
	a.subs = make([]string, len(clips))
	now := time.Now()
	for i, c := range clips {
		a.previews[i] = displayPreview(i18n.LocalizePreview(c.Kind, c.Preview))
		a.subs[i] = clipSubtitle(c, now)
	}
}

// loadThumbs 为图片剪辑异步生成缩略图；nil 占位防止重复解码。
func (a *app) loadThumbs(clips []core.Clip) {
	if len(a.thumbs) > 300 {
		a.thumbs = map[int64]*ui.Bitmap{} // 简单淘汰策略
	}
	for _, clip := range clips {
		if clip.Kind != core.KindImage {
			continue
		}
		if _, ok := a.thumbs[clip.ID]; ok {
			continue
		}
		a.thumbs[clip.ID] = nil
		id := clip.ID
		go func() {
			formats, err := a.hist.Formats(context.Background(), id)
			if err != nil {
				return
			}
			var pngData []byte
			for _, f := range formats {
				if f.Name == core.FormatPNG {
					pngData = f.Data
					break
				}
			}
			if len(pngData) == 0 {
				return
			}
			bmp, err := ui.DecodeBitmapScaled(pngData, thumbSize*2)
			if err != nil || bmp == nil {
				return
			}
			a.panel.Update(func() { a.thumbs[id] = bmp })
		}()
	}
}

// deleteChosen 删除选中的历史条目。
func (a *app) deleteChosen() {
	if a.hist == nil || a.chosen >= len(a.clips) {
		return
	}
	id := a.clips[a.chosen].ID
	go func() {
		if err := a.hist.Delete(context.Background(), id); err != nil {
			log.Printf("删除剪辑: %v", err)
		}
	}()
}

// pinChosen 切换选中条目的置顶状态。
func (a *app) pinChosen() {
	if a.hist == nil || a.chosen >= len(a.clips) {
		return
	}
	clip := a.clips[a.chosen]
	go func() {
		if err := a.hist.SetPinned(context.Background(), clip.ID, !clip.Pinned); err != nil {
			log.Printf("置顶剪辑: %v", err)
		}
	}()
}

// pasteClip 回贴选中剪辑：隐藏面板归还焦点 → 写回剪贴板 → 模拟 Ctrl+V。
// plain 为 true 时只写纯文本（Ctrl+Enter）。多选时改为合并回贴。
func (a *app) pasteClip(plain bool) {
	if a.multiSelected() {
		a.pasteSelected()
		return
	}
	if a.chosen >= len(a.clips) {
		return
	}
	clip := a.clips[a.chosen]
	a.panel.Hide()
	a.pasteClipFn(clip, plain)
}

// pasteSelected 合并回贴多选条目：按列表顺序取选中范围，隐藏面板后一次粘贴。
func (a *app) pasteSelected() {
	lo, hi := a.selRange()
	if lo >= len(a.clips) || hi < lo {
		return
	}
	clips := make([]core.Clip, 0, hi-lo+1)
	for i := lo; i <= hi; i++ {
		clips = append(clips, a.clips[i])
	}
	a.clearSelection()
	if a.panel != nil {
		a.panel.Hide()
	}
	a.pasteMergedFn(clips)
}

// quickPaste 不打开面板直接回贴第 n 条（n 从 1 起，与面板无搜索时的顺序一致）。
// 由快速粘贴全局热键触发；条数不足则忽略。
func (a *app) quickPaste(n int) {
	if a.hist == nil || n < 1 {
		return
	}
	if a.panel != nil && a.panel.IsVisible() {
		a.panel.Hide()
	}
	go func() {
		clips, err := a.hist.Recent(context.Background(), n)
		if err != nil || len(clips) < n {
			return
		}
		a.pasteClipFn(clips[n-1], false)
	}()
}

// snapshotPrior 快照当前剪贴板用于粘贴后恢复；restore 关闭或无内容时 ok=false。
func snapshotPrior(restore bool) (data transfer.Data, hash string, ok bool) {
	if !restore {
		return transfer.Data{}, "", false
	}
	d, pf, _, k := watcher.ReadCurrent()
	if !k {
		return transfer.Data{}, "", false
	}
	return d, core.ComputeHash(pf), true
}

// restorePrior 回贴完成后恢复先前剪贴板内容；与本次回贴相同则无需恢复。
func (a *app) restorePrior(priorData transfer.Data, priorHash string, written []core.Format) {
	if priorHash == "" || priorHash == core.ComputeHash(written) {
		return
	}
	time.Sleep(200 * time.Millisecond) // 等目标应用读完剪贴板
	if a.watch != nil {
		a.watch.ExpectWrite(priorHash)
	}
	if err := mygo.Clipboard.Write(priorData); err != nil {
		log.Printf("恢复剪贴板: %v", err)
	}
}

// pasteClipAsync 写回剪贴板并模拟粘贴；慢操作在 goroutine 中执行。
func (a *app) pasteClipAsync(clip core.Clip, plain bool) {
	go func() {
		ctx := context.Background()
		// 粘贴后恢复剪贴板：先快照当前内容，回贴完成后再写回。
		priorData, priorHash, restore := snapshotPrior(a.restoreClip)
		formats, err := a.hist.Formats(ctx, clip.ID)
		if err != nil {
			log.Printf("加载格式: %v", err)
			return
		}
		var data transfer.Data
		var written []core.Format
		if plain {
			text := clip.Text
			if text == "" {
				for _, f := range formats {
					if f.Name == core.FormatText {
						text = string(f.Data)
						break
					}
				}
			}
			if text == "" {
				return
			}
			written = []core.Format{{Name: core.FormatText, Data: []byte(text)}}
			data = transfer.TextData(text)
		} else {
			if len(formats) == 0 {
				return
			}
			written = formats
			reps := make([]transfer.Representation, 0, len(formats))
			for _, f := range formats {
				reps = append(reps, transfer.Bytes(transfer.Format(f.Name), f.Data))
			}
			data = transfer.New(transfer.NewItem(reps...))
		}
		// 声明自身写入，监听器按哈希跳过，避免污染历史。
		a.watch.ExpectWrite(core.ComputeHash(written))
		if err := mygo.Clipboard.Write(data); err != nil {
			log.Printf("写剪贴板: %v", err)
			return
		}
		time.Sleep(80 * time.Millisecond) // 等待前台窗口恢复
		if err := paste.SimulatePaste(); err != nil {
			log.Printf("模拟粘贴: %v", err)
		}
		if err := a.hist.Touch(ctx, clip.ID); err != nil {
			log.Print(err)
		}
		if restore {
			a.restorePrior(priorData, priorHash, written)
		}
	}()
}

// pasteMergedAsync 合并回贴多条剪辑：按列表顺序取各条文本，换行连接后一次粘贴。
// 无文本的条目（纯图片/文件）跳过；全部无文本则不动作。合并结果恒为纯文本。
func (a *app) pasteMergedAsync(clips []core.Clip) {
	go func() {
		ctx := context.Background()
		var texts []string
		var ids []int64
		for _, c := range clips {
			text := c.Text
			if text == "" {
				formats, err := a.hist.Formats(ctx, c.ID)
				if err != nil {
					log.Printf("加载格式: %v", err)
					continue
				}
				for _, f := range formats {
					if f.Name == core.FormatText {
						text = string(f.Data)
						break
					}
				}
			}
			if text == "" {
				continue
			}
			texts = append(texts, text)
			ids = append(ids, c.ID)
		}
		if len(texts) == 0 {
			return
		}
		merged := mergeClipTexts(texts)
		priorData, priorHash, restore := snapshotPrior(a.restoreClip)
		written := []core.Format{{Name: core.FormatText, Data: []byte(merged)}}
		// 声明自身写入，监听器按哈希跳过，避免污染历史。
		a.watch.ExpectWrite(core.ComputeHash(written))
		if err := mygo.Clipboard.Write(transfer.TextData(merged)); err != nil {
			log.Printf("写剪贴板: %v", err)
			return
		}
		time.Sleep(80 * time.Millisecond) // 等待前台窗口恢复
		if err := paste.SimulatePaste(); err != nil {
			log.Printf("模拟粘贴: %v", err)
		}
		for _, id := range ids {
			if err := a.hist.Touch(ctx, id); err != nil {
				log.Print(err)
			}
		}
		if restore {
			a.restorePrior(priorData, priorHash, written)
		}
	}()
}

// mergeClipTexts 按顺序合并各条文本为一次粘贴的内容。
// Windows 用 CRLF 连接（兼容记事本等传统应用），其他平台用 LF。
func mergeClipTexts(texts []string) string {
	sep := "\n"
	if runtime.GOOS == "windows" {
		sep = "\r\n"
	}
	return strings.Join(texts, sep)
}

// slotAcc 返回槽位当前热键；slot=-1 为主热键，0..9 为快速粘贴。
func (a *app) slotAcc(slot int) string {
	if slot < 0 {
		return a.shortcut
	}
	return a.quick[slot]
}

// setSlotAcc 写入槽位热键。
func (a *app) setSlotAcc(slot int, acc string) {
	if slot < 0 {
		a.shortcut = acc
	} else {
		a.quick[slot] = acc
	}
}

// slotFn 返回槽位热键触发的动作。
func (a *app) slotFn(slot int) func() {
	if slot < 0 {
		return a.toggle
	}
	n := slot + 1
	return func() { a.quickPaste(n) }
}

// slotKey 返回槽位设置的持久化键。
func slotKey(slot int) string {
	if slot < 0 {
		return "shortcut"
	}
	return "quick" + strconv.Itoa(slot+1)
}

// show 在目标屏幕居中偏上显示面板，清空搜索并聚焦输入框。
// newPanel 创建剪贴板面板：无边框毛玻璃、置顶工具窗口。
// Esc/Alt-F4 关闭改为隐藏；失去焦点（点了别的窗口）自动隐藏。
func (a *app) newPanel() *mygo.Window {
	return a.newPanelAt(mygo.Screen.Displays()[0])
}

// newPanelAt 在指定屏幕创建面板：创建时即落在该屏 DPI（initialWindowBounds
// 按目标屏换算像素），首帧 cloaked 直到内容画好才揭示，避免跨屏拉伸旧位图。
func (a *app) newPanelAt(d mygo.Display) *mygo.Window {
	a.panelScale = d.ScaleFactor
	w := mygo.NewWindow(mygo.WindowOptions{
		Title:         "openDitto",
		Panel:         true,
		Hidden:        true,
		Frameless:     true,
		Transparent:   true,
		Vibrancy:      mygo.VibrancyGlass,
		CornerRadius:  16,
		X:             d.WorkArea.X + (d.WorkArea.Width-panelWidth)/2,
		Y:             d.WorkArea.Y + (d.WorkArea.Height-panelHeight)/3,
		Width:         panelWidth,
		Height:        panelHeight,
		DisableResize: true,
		Content:       ui.View(a.view),
	})
	if err := w.SetIcon(logoPNG); err != nil {
		log.Printf("设置面板图标: %v", err)
	}
	w.OnClose(func(e *mygo.CloseEvent) {
		if a.quitting {
			return
		}
		e.PreventDefault()
		w.Hide()
	})
	// 失焦自动隐藏：点面板以外的任何窗口即收起，符合剪贴板管理器习惯。
	w.OnBlur(w.Hide)
	return w
}

func (a *app) show() {
	if a.panel == nil {
		return
	}
	d := a.targetDisplay()
	x := d.WorkArea.X + (d.WorkArea.Width-panelWidth)/2
	y := d.WorkArea.Y + (d.WorkArea.Height-panelHeight)/3
	if d.ScaleFactor != a.panelScale {
		// 跨不同缩放的屏幕：移动已揭示的窗口时 DWM 会先把旧 DPI 的位图拉伸到
		// 新尺寸一帧（比例不协调、卡一下才正常）。改为在目标屏直接重建面板，
		// 创建即落在目标屏 DPI，首帧 cloaked 直到画好才揭示，无拉伸帧。
		old := a.panel
		a.panel = a.newPanelAt(d)
		old.Destroy()
	} else {
		// 同缩放屏：一次性 SetBounds 原子地移动+复位尺寸，避免分两步换算。
		a.panel.SetBounds(mygo.Rectangle{X: x, Y: y, Width: panelWidth, Height: panelHeight})
	}
	a.query = ""
	a.clearSelection()
	a.requestReload()
	// 下一主循环回合再显示+抢占前台：让跨屏 DPI 变更与内容重排在隐藏态完成，
	// 用户看到的首帧即正确比例，不再"卡一下"。
	a.panel.Update(func() {
		a.panel.Show()
		// 热键触发时本进程非前台，Show 里的 SetForegroundWindow 可能被前台锁拦截：
		// 强制抢占前台，确保面板真正激活，之后点别处才会失活并自动隐藏。
		foreground.Activate(a.panel.NativeHandle())
		a.input.Focus() // 再聚焦搜索框，保证键盘输入落到输入框
	})
}

// targetDisplay 选面板弹出的屏幕：优先前台窗口（用户正在打字、光标/焦点所在）
// 的显示器，多显示器下不会跳到鼠标碰巧在的屏；无前台窗口时退回鼠标所在屏。
func (a *app) targetDisplay() mygo.Display {
	if mon, ok := foreground.Monitor(); ok {
		if d, found := displayByMonitor(mygo.Screen.Displays(), mon); found {
			return d
		}
	}
	return mygo.Screen.DisplayNearestPoint(mygo.Screen.CursorScreenPoint())
}

// displayByMonitor 按显示器句柄（mygo.Display.ID 即 HMONITOR）找对应屏幕。
func displayByMonitor(displays []mygo.Display, mon uintptr) (mygo.Display, bool) {
	for _, d := range displays {
		if d.ID == int64(mon) {
			return d, true
		}
	}
	return mygo.Display{}, false
}

func (a *app) toggle() {
	if a.panel.IsVisible() {
		a.panel.Hide()
	} else {
		a.show()
	}
}

// openSettings 打开（或前置）设置窗口。
func (a *app) openSettings() {
	if a.settingsWin != nil {
		a.settingsWin.Show()
		return
	}
	a.capacity = float64(a.hist.Limit())
	a.appliedCapacity = a.capacity
	a.openAtLogin = mygo.App.OpenAtLogin()
	a.appliedLogin = a.openAtLogin
	a.settingsWin = mygo.NewWindow(mygo.WindowOptions{
		Title:     "openDitto " + i18n.T("settings.title"),
		Width:     420,
		Height:    560,
		MinWidth:  380,
		MinHeight: 420,
		StateKey:  "settings",
		Content:   ui.View(a.settingsView),
	})
	if err := a.settingsWin.SetIcon(logoPNG); err != nil {
		log.Printf("设置窗口图标: %v", err)
	}
	a.settingsWin.OnClose(func(*mygo.CloseEvent) {
		if a.recording {
			a.cancelRecording()
		}
		a.settingsWin = nil
	})
	// 录制中失去焦点（点了别的窗口）即放弃，恢复原热键。
	a.settingsWin.OnBlur(func() {
		if a.recording {
			a.cancelRecording()
		}
	})
}

// settingsView 设置页：顶部分 tab（通用/快捷键/忽略规则），
// 各 tab 内容独立滚动，避免所有设置堆叠成一长列。
func (a *app) settingsView(c *ui.Context) {
	theme.Apply(c)
	ui.Column(c).Fill().Children(func() {
		ui.Column(c).Padding(16, 24).Gap(12).Children(func() {
			components.Text(c, i18n.T("settings.title")).FontSize(20).Bold()
			components.Tabs(c, &a.settingsTab, components.TabsUnderline,
				i18n.T("settings.tabGeneral"), i18n.T("settings.tabKeys"), i18n.T("settings.ignore"))
		})
		ui.Scroll(c).Grow(1).Children(func() {
			ui.Column(c).Padding(24).Gap(18).Children(func() {
				switch a.settingsTab {
				case 1:
					a.settingsKeys(c)
				case 2:
					a.settingsIgnore(c)
				default:
					a.settingsGeneral(c)
				}
			})
		})
	})
	if a.recording {
		a.captureRecording(c)
	}
}

// settingsGeneral 通用 tab：语言、历史容量、开机自启、恢复剪贴板、清空历史。
func (a *app) settingsGeneral(c *ui.Context) {
	t := c.Theme()
	ui.Column(c).Gap(6).Children(func() {
		components.Text(c, i18n.T("settings.language")).TextColor(t.TextMuted)
		components.Tabs(c, &a.langIndex, components.TabsSegmented,
			i18n.T("settings.langAuto"), i18n.T("settings.langZh"), i18n.T("settings.langEn"))
		if a.langIndex != a.appliedLang {
			a.applyLanguage()
		}
	})
	ui.Column(c).Gap(6).Children(func() {
		components.Text(c, i18n.T("settings.capacity")).TextColor(t.TextMuted)
		ni := components.NumberInput(c, &a.capacity, 100, 5000, 100)
		ni.Width(200)
		if ni.Changed() {
			a.applyCapacity()
		}
	})
	// Switch 自带标签是纯文本不可点击，而开关本体只有 40×20 DIP，
	// 用户习惯点标签。隐藏内置标签，自绘可点击的文字标签（保留无障碍名）。
	ui.Row(c).Gap(t.Space(2)).AlignItems(ui.Center).Children(func() {
		components.Switch(c, &a.openAtLogin, i18n.T("settings.login"), components.SwitchOptions{HideLabel: true})
		if components.Text(c, i18n.T("settings.login")).Cursor(ui.CursorPointer).Clicked() {
			a.openAtLogin = !a.openAtLogin
		}
	})
	if a.openAtLogin != a.appliedLogin {
		a.applyLogin()
	}
	ui.Row(c).Gap(t.Space(2)).AlignItems(ui.Center).Children(func() {
		components.Switch(c, &a.restoreClip, i18n.T("settings.restore"), components.SwitchOptions{HideLabel: true})
		if components.Text(c, i18n.T("settings.restore")).Cursor(ui.CursorPointer).Clicked() {
			a.restoreClip = !a.restoreClip
		}
	})
	if a.restoreClip != a.appliedRestore {
		a.applyRestore()
	}
	// 启动时自动检查更新开关 + 手动检查按钮。
	ui.Row(c).Gap(t.Space(2)).AlignItems(ui.Center).Children(func() {
		components.Switch(c, &a.updateAuto, i18n.T("settings.updateAuto"), components.SwitchOptions{HideLabel: true})
		if components.Text(c, i18n.T("settings.updateAuto")).Cursor(ui.CursorPointer).Clicked() {
			a.updateAuto = !a.updateAuto
		}
	})
	if a.updateAuto != a.appliedUpdate {
		a.applyUpdateAuto()
	}
	if components.Button(c, i18n.T("settings.updateCheck"), components.ButtonOutline).Clicked() {
		go a.checkUpdate(true)
	}
	if components.Button(c, i18n.T("settings.clear"), components.ButtonOutline).Clicked() {
		go a.confirmClear()
	}
}

// settingsKeys 快捷键 tab：主热键 + 快速粘贴 10 槽位。
func (a *app) settingsKeys(c *ui.Context) {
	t := c.Theme()
	ui.Column(c).Gap(6).Children(func() {
		components.Text(c, i18n.T("settings.shortcut")).TextColor(t.TextMuted)
		if a.recording && a.recSlot < 0 {
			a.recorderRow(c)
			ui.Text(c, i18n.T("settings.shortcutHint")).FontSize(11).TextColor(t.TextMuted)
			if a.shortcutErr != "" {
				components.Text(c, a.shortcutErr).FontSize(12).TextColor(t.Danger)
			}
		} else {
			ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
				components.Text(c, keys(a.shortcut)).Bold()
				if components.Button(c, i18n.T("settings.change"), components.ButtonOutline).Clicked() {
					a.startRecording(-1)
				}
			})
		}
	})
	ui.Column(c).Gap(6).Children(func() {
		components.Text(c, i18n.T("settings.quick")).TextColor(t.TextMuted)
		ui.Text(c, i18n.T("settings.quickHint")).FontSize(11).TextColor(t.TextMuted)
		for i := 0; i < quickCount; i++ {
			a.quickRow(c, i)
		}
	})
}

// settingsIgnore 忽略规则 tab：填写说明 + 规则列表 + 新增输入。
func (a *app) settingsIgnore(c *ui.Context) {
	t := c.Theme()
	ui.Text(c, i18n.T("settings.ignoreHint")).FontSize(11).TextColor(t.TextMuted)
	// 填写说明：规则是子串片段、不区分大小写、一次一条，附示例降低理解成本。
	ui.Column(c).Padding(10).Gap(4).Radius(8).Background(t.Surface).Children(func() {
		ui.Text(c, i18n.T("settings.ignoreHelp1")).FontSize(11).TextColor(t.TextMuted)
		ui.Text(c, i18n.T("settings.ignoreHelp2")).FontSize(11).TextColor(t.TextMuted)
		ui.Text(c, i18n.T("settings.ignoreExamples")).FontSize(11).TextColor(t.TextMuted)
	})
	for i, rule := range a.ignore {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			components.Text(c, rule).Grow(1).SingleLine()
			if components.Button(c, i18n.T("settings.ignoreRemove"), components.ButtonOutline).
				Label(i18n.T("settings.ignoreRemoveItem", i+1)).Clicked() {
				a.removeIgnore(i)
			}
		})
	}
	ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
		ui.TextInputBase(c, &a.ignoreDraft).Bind(&a.ignoreInput).Grow(1).
			Placeholder(i18n.T("settings.ignorePlaceholder")).Label(i18n.T("settings.ignorePlaceholder"))
		if components.Button(c, i18n.T("settings.ignoreAdd"), components.ButtonOutline).Clicked() {
			a.addIgnore()
		}
	})
}

// quickRow 绘制第 i+1 条快速粘贴的热键行：序号 + 当前组合/录制框 + 修改/停用。
func (a *app) quickRow(c *ui.Context, i int) {
	t := c.Theme()
	ui.Column(c).Gap(4).Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			components.Text(c, i18n.T("settings.quickItem", i+1)).Width(52)
			if a.recording && a.recSlot == i {
				a.recorderRow(c)
			} else {
				if acc := a.quick[i]; acc == "" {
					components.Text(c, i18n.T("settings.unset")).TextColor(t.TextMuted).Grow(1)
				} else {
					components.Text(c, keys(acc)).Bold().Grow(1)
				}
				if components.Button(c, i18n.T("settings.change"), components.ButtonOutline).
					Label(i18n.T("settings.changeItem", i+1)).Clicked() {
					a.startRecording(i)
				}
				if a.quick[i] != "" {
					if components.Button(c, i18n.T("settings.disable"), components.ButtonOutline).
						Label(i18n.T("settings.disableItem", i+1)).Clicked() {
						a.disableQuick(i)
					}
				}
			}
		})
		if a.recording && a.recSlot == i && a.shortcutErr != "" {
			components.Text(c, a.shortcutErr).FontSize(12).TextColor(t.Danger)
		}
	})
}

// recorderRow 绘制聚焦的录制框，实时显示按下的组合。主热键与快速粘贴共用。
func (a *app) recorderRow(c *ui.Context) {
	t := c.Theme()
	mods := c.Modifiers()
	held := c.KeysDown()
	hint := i18n.T("recorder.hint")
	if len(held) > 0 {
		if name := accKeyName(held[len(held)-1]); name != "" {
			hint = accString(mods, name)
		}
	} else if mods != 0 {
		hint = modsString(mods) + "+…"
	}
	ui.Row(c).Padding(6, 10).Gap(8).AlignItems(ui.Center).Radius(8).
		Border(1, t.Accent).Background(t.Surface).Focusable().Bind(&a.recFocus).Grow(1).Children(func() {
		ui.Text(c, hint).Grow(1).SingleLine()
		ui.Text(c, i18n.T("recorder.cancel")).FontSize(11).TextColor(t.TextMuted)
	})
}

// captureRecording 读取按住的键并试注册到当前录制槽位（recSlot）：
// 成功则生效并持久化；Esc 取消。视图每帧调用，键变化自动重绘。
func (a *app) captureRecording(c *ui.Context) {
	mods := c.Modifiers()
	held := c.KeysDown()
	if mods == 0 && slices.Contains(held, ui.KeyEscape) {
		a.cancelRecording()
		return
	}
	if len(held) == 0 || a.registerFn == nil {
		return
	}
	key := held[len(held)-1]
	name := accKeyName(key)
	if name == "" {
		return
	}
	if mods == 0 && !(key >= ui.KeyF1 && key <= ui.KeyF12) {
		return // 裸字母/数字等不接受，避免影响正常输入
	}
	acc := accString(mods, name)
	slot := a.recSlot
	if err := a.registerFn(acc, a.slotFn(slot)); err != nil {
		log.Printf("注册快捷键 %s: %v", acc, err)
		a.shortcutErr = i18n.T("recorder.conflict")
		return
	}
	old := a.slotAcc(slot)
	a.setSlotAcc(slot, acc)
	a.shortcutErr = ""
	a.recording = false
	if old != "" && old != acc && a.unregisterFn != nil {
		a.unregisterFn(old)
	}
	if slot < 0 && a.trayShow != nil {
		a.trayShow.SetAccelerator(acc)
	}
	if a.saveFn != nil {
		a.saveFn(slotKey(slot), acc)
	}
	if a.settingsWin != nil {
		a.settingsWin.Update(func() {}) // 录制框已撤下，请求重绘
	}
}

// startRecording 进入槽位热键录制：先注销当前热键，让用户能重录同一组合；
// 取消或关闭窗口时恢复。slot=-1 主热键，0..9 快速粘贴。
func (a *app) startRecording(slot int) {
	if acc := a.slotAcc(slot); acc != "" && a.unregisterFn != nil {
		a.unregisterFn(acc)
	}
	a.recSlot = slot
	a.shortcutErr = ""
	a.recording = true
	a.recFocus.Focus() // 先请求焦点，录制框构建后生效
}

// cancelRecording 放弃录制，恢复原热键。
func (a *app) cancelRecording() {
	slot := a.recSlot
	a.recording = false
	a.shortcutErr = ""
	if acc := a.slotAcc(slot); acc != "" && a.registerFn != nil {
		if err := a.registerFn(acc, a.slotFn(slot)); err != nil {
			log.Printf("恢复快捷键 %s: %v", acc, err)
		}
	}
	if a.settingsWin != nil {
		a.settingsWin.Update(func() {})
	}
}

// disableQuick 停用某个快速粘贴槽位：注销热键并持久化哨兵值。
func (a *app) disableQuick(slot int) {
	if acc := a.quick[slot]; acc != "" && a.unregisterFn != nil {
		a.unregisterFn(acc)
	}
	a.quick[slot] = ""
	if a.saveFn != nil {
		a.saveFn(slotKey(slot), quickDisabled)
	}
	if a.settingsWin != nil {
		a.settingsWin.Update(func() {})
	}
}

// accKeyName 把按键写成加速器名称；不能作热键的键返回空串。
func accKeyName(k ui.Key) string {
	switch {
	case k >= ui.KeyA && k <= ui.KeyZ:
		return string(rune('A' + k - ui.KeyA))
	case k >= ui.Key0 && k <= ui.Key9:
		return string(rune('0' + k - ui.Key0))
	case k >= ui.KeyF1 && k <= ui.KeyF12:
		return "F" + strconv.Itoa(int(k-ui.KeyF1)+1)
	}
	switch k {
	case ui.KeyEnter:
		return "Enter"
	case ui.KeyTab:
		return "Tab"
	case ui.KeySpace:
		return "Space"
	case ui.KeyBackspace:
		return "Backspace"
	case ui.KeyDelete:
		return "Delete"
	case ui.KeyInsert:
		return "Insert"
	case ui.KeyHome:
		return "Home"
	case ui.KeyEnd:
		return "End"
	case ui.KeyPageUp:
		return "PageUp"
	case ui.KeyPageDown:
		return "PageDown"
	case ui.KeyLeft:
		return "Left"
	case ui.KeyRight:
		return "Right"
	case ui.KeyUp:
		return "Up"
	case ui.KeyDown:
		return "Down"
	case ui.KeyMinus:
		return "-"
	case ui.KeyEqual:
		return "="
	case ui.KeyComma:
		return ","
	case ui.KeyPeriod:
		return "."
	case ui.KeySlash:
		return "/"
	case ui.KeySemicolon:
		return ";"
	case ui.KeyQuote:
		return "'"
	case ui.KeyBracketLeft:
		return "["
	case ui.KeyBracketRight:
		return "]"
	case ui.KeyBackslash:
		return "\\"
	case ui.KeyBackquote:
		return "`"
	}
	return ""
}

// modsString 按 Ctrl+Alt+Shift+Win 顺序拼写修饰键。
func modsString(m ui.Modifiers) string {
	var parts []string
	if m&ui.Ctrl != 0 {
		parts = append(parts, "Ctrl")
	}
	if m&ui.Alt != 0 {
		parts = append(parts, "Alt")
	}
	if m&ui.Shift != 0 {
		parts = append(parts, "Shift")
	}
	if m&ui.Super != 0 {
		if runtime.GOOS == "darwin" {
			parts = append(parts, "Cmd")
		} else {
			parts = append(parts, "Win")
		}
	}
	return strings.Join(parts, "+")
}

// accString 把修饰键与键名拼成加速器字符串。
func accString(m ui.Modifiers, name string) string {
	if m == 0 {
		return name
	}
	return modsString(m) + "+" + name
}

// applyCapacity 应用容量改动并持久化。
func (a *app) applyCapacity() {
	if a.capacity == a.appliedCapacity {
		return
	}
	a.appliedCapacity = a.capacity
	n := int(a.capacity)
	go func() {
		ctx := context.Background()
		if err := a.hist.SetLimit(ctx, n); err != nil {
			log.Printf("设置容量: %v", err)
			return
		}
		if err := a.hist.SaveSetting(ctx, "capacity", strconv.Itoa(n)); err != nil {
			log.Print(err)
		}
	}()
}

// applyLogin 应用开机自启改动。
func (a *app) applyLogin() {
	a.appliedLogin = a.openAtLogin
	want := a.openAtLogin
	go func() {
		if err := mygo.App.SetOpenAtLogin(want); err != nil {
			log.Printf("设置开机自启: %v", err)
		}
	}()
}

// langSettings 是语言选择索引对应的持久化值。
var langSettings = [3]string{"auto", string(i18n.ZhCN), string(i18n.En)}

// langIndexFor 把持久化值映射为选择索引；未知值归到跟随系统。
func langIndexFor(setting string) int {
	for i, s := range langSettings {
		if s == setting {
			return i
		}
	}
	return 0
}

// applyLanguage 应用语言改动：切换目录、持久化、刷新面板/设置页/托盘菜单。
func (a *app) applyLanguage() {
	a.appliedLang = a.langIndex
	setting := langSettings[a.langIndex]
	i18n.Set(i18n.Resolve(setting))
	if a.saveFn != nil {
		a.saveFn("lang", setting)
	}
	if a.panel != nil {
		a.requestReload()         // 重算本地化预览/副文案
		a.panel.Update(func() {}) // 重绘占位符/底部提示等
	}
	if a.settingsWin != nil {
		a.settingsWin.SetTitle("openDitto " + i18n.T("settings.title"))
		a.settingsWin.Update(func() {})
	}
	if a.tray != nil {
		a.tray.SetMenu(a.buildTrayMenu())
	}
}

// applyRestore 应用"粘贴后恢复剪贴板"开关并持久化。
func (a *app) applyRestore() {
	a.appliedRestore = a.restoreClip
	if a.saveFn != nil {
		v := "0"
		if a.restoreClip {
			v = "1"
		}
		a.saveFn("restore", v)
	}
}

// applyUpdateAuto 应用"启动时自动检查更新"开关并持久化。
func (a *app) applyUpdateAuto() {
	a.appliedUpdate = a.updateAuto
	if a.saveFn != nil {
		v := "0"
		if a.updateAuto {
			v = "1"
		}
		a.saveFn("updateAuto", v)
	}
}

// checkUpdate 查询 GitHub 最新 Release；manual 为真时即使无更新/出错也提示。
// 发现新版本弹原生对话框，用户确认后打开 Release 页（不静默下载/替换运行中二进制）。
func (a *app) checkUpdate(manual bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	r, err := update.Check(ctx, nil, update.DefaultRepo, appVersion())
	if err != nil {
		log.Printf("检查更新: %v", err)
		if manual {
			_, _ = mygo.Dialog.Message(mygo.MessageOptions{
				Type: mygo.MessageWarning, Title: i18n.T("dialog.updateTitle"),
				Message: i18n.T("dialog.updateErr"), Buttons: []string{i18n.T("dialog.ok")},
			})
		}
		return
	}
	if r == nil {
		if manual {
			_, _ = mygo.Dialog.Message(mygo.MessageOptions{
				Type: mygo.MessageInfo, Title: i18n.T("dialog.updateTitle"),
				Message: i18n.T("dialog.updateLatest"), Buttons: []string{i18n.T("dialog.ok")},
			})
		}
		return
	}
	res, err := mygo.Dialog.Message(mygo.MessageOptions{
		Type: mygo.MessageInfo, Title: i18n.T("dialog.updateTitle"),
		Message:       i18n.T("dialog.updateMsg", r.Version),
		Buttons:       []string{i18n.T("dialog.later"), i18n.T("dialog.openPage")},
		DefaultButton: 1, CancelButton: 0,
	})
	if err != nil || res.Button != 1 {
		return
	}
	if err := mygo.Shell.OpenPath(r.PageURL); err != nil {
		log.Printf("打开更新页: %v", err)
	}
}

// saveIgnore 同步忽略规则到 watcher 并持久化。
func (a *app) saveIgnore() {
	if a.watch != nil {
		a.watch.SetIgnore(a.ignore)
	}
	if a.saveFn != nil {
		a.saveFn("ignore", a.ignore.String())
	}
}

// addIgnore 把输入框内容加入忽略规则（去空白、忽略大小写去重）。
func (a *app) addIgnore() {
	rule := strings.TrimSpace(a.ignoreDraft)
	if rule == "" {
		return
	}
	for _, r := range a.ignore {
		if strings.EqualFold(r, rule) {
			a.ignoreDraft = ""
			return
		}
	}
	a.ignore = append(a.ignore, rule)
	a.ignoreDraft = ""
	a.saveIgnore()
}

// removeIgnore 删除第 i 条忽略规则。
func (a *app) removeIgnore(i int) {
	if i < 0 || i >= len(a.ignore) {
		return
	}
	a.ignore = append(a.ignore[:i], a.ignore[i+1:]...)
	a.saveIgnore()
}

// startTagEdit 进入所选条目的标签编辑态，预填现有标签。
func (a *app) startTagEdit() {
	if len(a.clips) == 0 || a.chosen < 0 || a.chosen >= len(a.clips) {
		return
	}
	a.tagDraft = strings.Join(a.clips[a.chosen].Tags, ", ")
	a.tagEditing = true
	a.tagInput.Focus()
}

// commitTags 保存标签草稿到所选条目并退出编辑态。
func (a *app) commitTags() {
	if !a.tagEditing {
		return
	}
	a.tagEditing = false
	if len(a.clips) == 0 || a.chosen < 0 || a.chosen >= len(a.clips) {
		return
	}
	id := a.clips[a.chosen].ID
	tags := core.ParseTags(a.tagDraft)
	go func() {
		if err := a.hist.SetTags(context.Background(), id, tags); err != nil {
			log.Print(err)
			return
		}
		a.requestReload()
	}()
}

// confirmClear 弹出原生确认对话框后清空历史。
func (a *app) confirmClear() {
	res, err := mygo.Dialog.Message(mygo.MessageOptions{
		Parent:             a.settingsWin,
		Type:               mygo.MessageWarning,
		Title:              i18n.T("dialog.clearTitle"),
		Message:            i18n.T("dialog.clearMsg"),
		Buttons:            []string{i18n.T("dialog.cancel"), i18n.T("dialog.clear")},
		DefaultButton:      0,
		CancelButton:       0,
		DestructiveButtons: []int{1},
	})
	if err != nil || res.Button != 1 {
		return
	}
	if err := a.hist.Clear(context.Background()); err != nil {
		log.Printf("清空历史: %v", err)
	}
}

// ready 在应用就绪后初始化存储、监听、面板、热键与托盘。
func (a *app) ready() {
	ctx := context.Background()
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		log.Fatal(err)
	}
	repo, err := storage.Open(ctx, filepath.Join(dir, "openditto.db"))
	if err != nil {
		log.Fatal(err)
	}
	a.repo = repo
	limit := defaultCapacity
	if s, err := repo.GetSetting(ctx, "capacity"); err == nil {
		if v, err := strconv.Atoi(s); err == nil && v > 0 {
			limit = v
		}
	}
	a.hist = core.NewHistory(repo, limit)
	// 语言：持久化设置优先，"auto" 跟随系统；须在构建面板/托盘前生效。
	langSetting := a.hist.Setting(ctx, "lang", "auto")
	a.langIndex = langIndexFor(langSetting)
	a.appliedLang = a.langIndex
	i18n.Set(i18n.Resolve(langSetting))
	a.thumbs = map[int64]*ui.Bitmap{}
	a.pasteFn = a.pasteClip
	a.pasteClipFn = a.pasteClipAsync
	a.pasteMergedFn = a.pasteMergedAsync
	a.reloadFn = a.reload
	a.registerFn = func(acc string, fn func()) error { return mygo.GlobalShortcut.Register(acc, fn) }
	a.unregisterFn = mygo.GlobalShortcut.Unregister
	a.saveFn = func(key, val string) {
		go func() {
			if err := a.hist.SaveSetting(context.Background(), key, val); err != nil {
				log.Print(err)
			}
		}()
	}

	a.panel = a.newPanel()

	a.hist.SetOnChange(func() { a.panel.Update(a.reload) })
	a.watch = watcher.Start(a.hist)
	// 忽略规则与"粘贴后恢复剪贴板"开关：持久化设置加载后生效。
	a.ignore = core.ParseIgnore(a.hist.Setting(ctx, "ignore", ""))
	a.watch.SetIgnore(a.ignore)
	a.restoreClip = a.hist.Setting(ctx, "restore", "1") != "0"
	a.appliedRestore = a.restoreClip
	a.updateAuto = a.hist.Setting(ctx, "updateAuto", "1") != "0"
	a.appliedUpdate = a.updateAuto
	a.watch.CaptureNow() // 启动时收录当前剪贴板内容
	if a.updateAuto {
		go a.checkUpdate(false) // 启动后台检查更新，有新版本才提示
	}

	// 热键：优先用户保存的设置，其次依次尝试默认值。
	candidates := append([]string{a.hist.Setting(ctx, "shortcut", "")}, defaultShortcuts...)
	for _, s := range candidates {
		if s == "" {
			continue
		}
		if err := a.registerFn(s, a.toggle); err == nil {
			a.shortcut = s
			break
		} else {
			log.Printf("快捷键 %s: %v", s, err)
		}
	}
	// 快速粘贴热键：已保存的优先；"-" 表示用户停用；未设置用默认值。
	// 注册失败（被占用）只记日志，槽位显示为未设置，用户可在设置页重录。
	for i := 0; i < quickCount; i++ {
		acc := a.hist.Setting(ctx, slotKey(i), defaultQuick[i])
		if acc == quickDisabled || acc == "" {
			continue
		}
		if err := a.registerFn(acc, a.slotFn(i)); err != nil {
			log.Printf("快速粘贴快捷键 %s: %v", acc, err)
			continue
		}
		a.quick[i] = acc
	}
	a.setUpTray()
	if !mygo.App.WasOpenedAtLogin() {
		a.show() // 用户手动启动：展示面板
	}
}

func (a *app) setUpTray() {
	var err error
	a.tray, err = mygo.NewTray(mygo.TrayOptions{Icon: trayIcon(), IconIsTemplate: true, ToolTip: "openDitto"})
	if err != nil {
		log.Print("no tray icon: ", err)
		return
	}
	a.tray.SetMenu(a.buildTrayMenu())
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) { a.tray.Destroy() })
}

// buildTrayMenu 按当前语言构建托盘菜单；语言切换时重建以更新文案。
func (a *app) buildTrayMenu() *mygo.Menu {
	a.trayShow = &mygo.MenuItem{Label: i18n.T("tray.show"), Accelerator: a.shortcut, Click: func(*mygo.MenuItem, *mygo.Window) { a.show() }}
	return mygo.NewMenu([]*mygo.MenuItem{
		a.trayShow,
		{Label: i18n.T("tray.settings"), Click: func(*mygo.MenuItem, *mygo.Window) { a.openSettings() }},
		{Label: i18n.T("tray.update"), Click: func(*mygo.MenuItem, *mygo.Window) { go a.checkUpdate(true) }},
		mygo.Separator(),
		{Label: i18n.T("tray.login"), Type: mygo.MenuItemCheckbox, ID: "login", Checked: mygo.App.OpenAtLogin(),
			Click: func(it *mygo.MenuItem, _ *mygo.Window) {
				if err := mygo.App.SetOpenAtLogin(it.Checked); err != nil {
					log.Print(err)
				}
			}},
		mygo.Separator(),
		{Role: mygo.RoleQuit},
	})
}

// trayIcon 返回品牌托盘图标（小尺寸简化版）；macOS 用单色模板供系统着色。
func trayIcon() []byte {
	return logo.TrayPNG(32, runtime.GOOS == "darwin")
}

func main() {
	// --quit：请求运行中的实例优雅退出（托盘图标随之干净移除）。
	// 无运行实例时直接退出，不做任何事。供脚本/重启流程使用，避免强杀留残影。
	quit := slices.Contains(os.Args, "--quit")
	if !mygo.App.RequestSingleInstanceLock() {
		return // 已有实例运行：--quit 交由它退出，否则由它的 OnSecondInstance 显示面板
	}
	if quit {
		return // 没有别的实例，无需退出
	}
	a := &app{}
	mygo.App.SetName("openDitto")
	// 无 Dock/任务栏图标（macOS 打包时由 LSUIElement 声明）。
	mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	mygo.App.OnWindowAllClosed(func() {}) // 无窗口时保持运行
	mygo.App.OnSecondInstance(func(args []string, _ string) {
		if slices.Contains(args, "--quit") {
			mygo.App.Quit()
			return
		}
		a.show()
	})
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) { a.quitting = true })
	mygo.App.OnQuitCanceled(func() { a.quitting = false })
	mygo.App.OnQuit(func() {
		if a.watch != nil {
			a.watch.Stop()
		}
		if a.repo != nil {
			a.repo.Close()
		}
	})
	mygo.App.WhenReady(a.ready)
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

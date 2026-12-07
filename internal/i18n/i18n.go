// Package i18n 提供 openDitto 的界面多语言：字符串目录、系统语言探测、
// 相对时间与列表预览的本地化。本包不依赖 UI 框架，仅依赖 core 的 Kind 枚举。
// 存储层保留规范中文预览模板，展示时按当前语言渲染，故切换语言对历史数据同样生效。
package i18n

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"openditto/internal/core"
)

// Lang 是支持的语言标签。
type Lang string

const (
	ZhCN Lang = "zh-CN" // 简体中文（默认与回退）
	En   Lang = "en"    // 英语
)

// current 为当前界面语言；未设置时回退简体中文。
var current Lang = ZhCN

// Set 切换当前语言；非法标签忽略。
func Set(l Lang) {
	if l == ZhCN || l == En {
		current = l
	}
}

// Current 返回当前语言。
func Current() Lang { return current }

// Resolve 把持久化设置解析为语言："zh-CN"/"en" 直取，其余（含 "auto"/空）跟随系统。
func Resolve(setting string) Lang {
	switch Lang(setting) {
	case ZhCN:
		return ZhCN
	case En:
		return En
	default:
		return Detect()
	}
}

// T 按当前语言取字符串并格式化；当前语言缺键时回退简体中文，再缺返回键名。
func T(key string, args ...any) string {
	f, ok := catalog[current][key]
	if !ok {
		f, ok = catalog[ZhCN][key]
	}
	if !ok {
		return key
	}
	if len(args) == 0 {
		return f
	}
	return fmt.Sprintf(f, args...)
}

// RelativeTime 生成当前语言的相对时间描述，用于列表副文案。
func RelativeTime(t time.Time, now time.Time) string {
	d := now.Sub(t)
	switch {
	case d < time.Minute:
		return T("rel.now")
	case d < time.Hour:
		return T("rel.minutes", int(d.Minutes()))
	case d < 24*time.Hour:
		return T("rel.hours", int(d.Hours()))
	case d < 30*24*time.Hour:
		return T("rel.days", int(d.Hours()/24))
	default:
		return t.Format("2006-01-02")
	}
}

// LocalizePreview 把存储的规范预览渲染为当前语言。
// 文本/HTML 的预览是用户内容，原样返回（仅替换应用生成的空内容占位）；
// 图片/文件预览是应用生成的中文模板，按模板解析后本地化。
func LocalizePreview(kind core.Kind, s string) string {
	switch kind {
	case core.KindImage:
		if s == "图片" {
			return T("preview.image")
		}
		if rest, ok := strings.CutPrefix(s, "图片 "); ok {
			if ws, hs, ok := strings.Cut(rest, "×"); ok {
				w, e1 := strconv.Atoi(ws)
				h, e2 := strconv.Atoi(hs)
				if e1 == nil && e2 == nil {
					return T("preview.imageDims", w, h)
				}
			}
		}
		return s
	case core.KindFiles:
		if s == "文件" {
			return T("preview.files")
		}
		if i := strings.Index(s, " 个文件："); i > 0 {
			if n, err := strconv.Atoi(s[:i]); err == nil {
				rest := s[i+len(" 个文件："):]
				more := strings.HasSuffix(rest, "…")
				names := strings.Split(strings.TrimSuffix(rest, "…"), "、")
				joined := strings.Join(names, T("preview.filesSep"))
				if more {
					joined += "…"
				}
				return T("preview.filesList", n, joined)
			}
		}
		return s
	case core.KindHTML:
		if s == "HTML 内容" {
			return T("preview.html")
		}
		return s
	default: // KindText
		if s == "（空文本）" {
			return T("preview.emptyText")
		}
		return s
	}
}

// catalog 是各语言的字符串目录；键集合应保持一致（有测试校验）。
var catalog = map[Lang]map[string]string{
	ZhCN: {
		"panel.searchPlaceholder":    "搜索剪贴板历史（支持拼音）",
		"panel.empty":                "暂无剪贴板历史，复制点内容试试",
		"panel.emptySearch":          "没有匹配的内容",
		"panel.tagPlaceholder":       "标签，逗号分隔",
		"panel.tagHint":              "Enter 保存 · Esc 取消",
		"panel.footerToggle":         "%s 显示/隐藏",
		"panel.footerHints":          "↑↓ 选择 · Shift+↑↓ 多选 · ↵ 粘贴 · %s+↵ 纯文本 · Del 删除 · %s+P 置顶 · %s+T 标签",
		"panel.selectedCount":        "已选 %d 条 · Enter 合并粘贴",
		"subtitle.used":              "用过 %d 次",
		"subtitle.pinned":            "已置顶",
		"rel.now":                    "刚刚",
		"rel.minutes":                "%d 分钟前",
		"rel.hours":                  "%d 小时前",
		"rel.days":                   "%d 天前",
		"preview.image":              "图片",
		"preview.imageDims":          "图片 %d×%d",
		"preview.files":              "文件",
		"preview.filesList":          "%d 个文件：%s",
		"preview.filesSep":           "、",
		"preview.html":               "HTML 内容",
		"preview.emptyText":          "（空文本）",
		"settings.title":             "设置",
		"settings.tabGeneral":        "通用",
		"settings.tabKeys":           "快捷键",
		"settings.language":          "语言",
		"settings.langAuto":          "跟随系统",
		"settings.langZh":            "简体中文",
		"settings.langEn":            "English",
		"settings.capacity":          "历史容量（未置顶条数上限）",
		"settings.login":             "开机自动启动",
		"settings.shortcut":          "全局快捷键",
		"settings.shortcutHint":      "需包含 Ctrl/Alt/Shift/Win 修饰键，F1-F12 可单独使用",
		"settings.quick":             "快速粘贴快捷键",
		"settings.quickHint":         "不打开面板，直接粘贴第 1–10 条",
		"settings.quickItem":         "第%d条",
		"settings.unset":             "未设置",
		"settings.change":            "修改",
		"settings.disable":           "停用",
		"settings.changeItem":        "修改第%d条",
		"settings.disableItem":       "停用第%d条",
		"settings.clear":             "清空剪贴板历史",
		"settings.restore":           "粘贴后恢复剪贴板",
		"settings.updateAuto":        "启动时自动检查更新",
		"settings.updateCheck":       "检查更新",
		"settings.ignore":            "忽略规则",
		"settings.ignoreHint":        "命中任一规则的内容不记录（不区分大小写子串）",
		"settings.ignoreHelp1":       "规则是一段文本片段：复制的内容（文本、文件名或图片摘要）只要包含它，就不写入历史。",
		"settings.ignoreHelp2":       "不区分大小写；输入框一次添加一条，可加多条，命中任意一条即忽略。",
		"settings.ignoreExamples":    "示例：password ／ 验证码 ／ token ／ 机密文件夹名",
		"settings.ignoreAdd":         "添加",
		"settings.ignorePlaceholder": "输入要忽略的内容片段",
		"settings.ignoreRemove":      "删除",
		"settings.ignoreRemoveItem":  "删除规则%d",
		"recorder.hint":              "按下新的快捷键组合",
		"recorder.cancel":            "Esc 取消",
		"recorder.conflict":          "该组合不可用（可能被系统或其他程序占用），请换一个",
		"dialog.clearTitle":          "清空剪贴板历史",
		"dialog.clearMsg":            "删除全部历史记录（含置顶）？此操作不可撤销。",
		"dialog.cancel":              "取消",
		"dialog.clear":               "清空",
		"dialog.ok":                  "好",
		"dialog.later":               "稍后",
		"dialog.openPage":            "打开下载页",
		"dialog.updateTitle":         "检查更新",
		"dialog.updateMsg":           "发现新版本 %s。是否打开 Release 页下载？",
		"dialog.updateLatest":        "已是最新版本。",
		"dialog.updateErr":           "检查更新失败（网络或 GitHub 不可达）。",
		"tray.show":                  "显示剪贴板",
		"tray.settings":              "设置…",
		"tray.update":                "检查更新…",
		"tray.login":                 "开机自动启动",
	},
	En: {
		"panel.searchPlaceholder":    "Search clipboard history (pinyin supported)",
		"panel.empty":                "No clipboard history yet — copy something to try",
		"panel.emptySearch":          "No matching content",
		"panel.tagPlaceholder":       "Tags, comma separated",
		"panel.tagHint":              "Enter to save · Esc to cancel",
		"panel.footerToggle":         "%s show/hide",
		"panel.footerHints":          "↑↓ select · Shift+↑↓ multi-select · ↵ paste · %s+↵ plain · Del delete · %s+P pin · %s+T tag",
		"panel.selectedCount":        "%d selected · Enter pastes merged",
		"subtitle.used":              "used %d times",
		"subtitle.pinned":            "pinned",
		"rel.now":                    "just now",
		"rel.minutes":                "%d min ago",
		"rel.hours":                  "%d hr ago",
		"rel.days":                   "%d days ago",
		"preview.image":              "Image",
		"preview.imageDims":          "Image %d×%d",
		"preview.files":              "Files",
		"preview.filesList":          "%d files: %s",
		"preview.filesSep":           ", ",
		"preview.html":               "HTML content",
		"preview.emptyText":          "(empty text)",
		"settings.title":             "Settings",
		"settings.tabGeneral":        "General",
		"settings.tabKeys":           "Shortcuts",
		"settings.language":          "Language",
		"settings.langAuto":          "System",
		"settings.langZh":            "简体中文",
		"settings.langEn":            "English",
		"settings.capacity":          "History capacity (max unpinned items)",
		"settings.login":             "Launch at login",
		"settings.shortcut":          "Global shortcut",
		"settings.shortcutHint":      "Must include Ctrl/Alt/Shift/Win; F1-F12 can be used alone",
		"settings.quick":             "Quick paste shortcuts",
		"settings.quickHint":         "Paste items 1–10 without opening the panel",
		"settings.quickItem":         "Item %d",
		"settings.unset":             "Not set",
		"settings.change":            "Change",
		"settings.disable":           "Disable",
		"settings.changeItem":        "Change item %d",
		"settings.disableItem":       "Disable item %d",
		"settings.clear":             "Clear clipboard history",
		"settings.restore":           "Restore clipboard after paste",
		"settings.updateAuto":        "Check for updates at startup",
		"settings.updateCheck":       "Check for updates",
		"settings.ignore":            "Ignore rules",
		"settings.ignoreHint":        "Content matching any rule is not recorded (case-insensitive substring)",
		"settings.ignoreHelp1":       "A rule is a text fragment: copied content (text, file name or image summary) containing it is not saved to history.",
		"settings.ignoreHelp2":       "Case-insensitive; add one rule at a time, multiple rules allowed, matching any one ignores the content.",
		"settings.ignoreExamples":    "Examples: password ／ verification code ／ token ／ secret folder name",
		"settings.ignoreAdd":         "Add",
		"settings.ignorePlaceholder": "Text fragment to ignore",
		"settings.ignoreRemove":      "Remove",
		"settings.ignoreRemoveItem":  "Remove rule %d",
		"recorder.hint":              "Press a new shortcut",
		"recorder.cancel":            "Esc to cancel",
		"recorder.conflict":          "That combination is unavailable (in use by the system or another app); try another",
		"dialog.clearTitle":          "Clear clipboard history",
		"dialog.clearMsg":            "Delete all history (including pinned)? This cannot be undone.",
		"dialog.cancel":              "Cancel",
		"dialog.clear":               "Clear",
		"dialog.ok":                  "OK",
		"dialog.later":               "Later",
		"dialog.openPage":            "Open download page",
		"dialog.updateTitle":         "Check for updates",
		"dialog.updateMsg":           "Version %s is available. Open the Release page to download?",
		"dialog.updateLatest":        "You are on the latest version.",
		"dialog.updateErr":           "Update check failed (network or GitHub unreachable).",
		"tray.show":                  "Show clipboard",
		"tray.settings":              "Settings…",
		"tray.update":                "Check for updates…",
		"tray.login":                 "Launch at login",
	},
}

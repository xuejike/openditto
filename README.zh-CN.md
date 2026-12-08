<div align="center">

<img src="resources/logo.png" alt="openDitto logo" width="120">

# openDitto

**快速、隐私、跨平台的剪贴板管理器 —— 用纯 Go 重生的 Ditto。**

[![Release](https://img.shields.io/github/v/release/xuejike/openditto)](https://github.com/xuejike/openditto/releases)
[![CI](https://github.com/xuejike/openditto/actions/workflows/ci.yml/badge.svg)](https://github.com/xuejike/openditto/actions/workflows/ci.yml)
[![License](https://img.shields.io/github/license/xuejike/openditto)](LICENSE)
[![Go](https://img.shields.io/github/go-mod/go-version/xuejike/openditto)](go.mod)
[![Platform](https://img.shields.io/badge/platform-Windows%20%7C%20macOS%20%7C%20Linux-blue)](#安装)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg)](#参与贡献)

[English](README.md) | 简体中文

</div>

---

openDitto 记住你复制过的一切 —— 文本、富文本、图片、文件列表 —— 并让你用一个按键把任意一条带回来。
全局热键在你正在工作的屏幕上唤起无边框毛玻璃面板；输入即搜索（含拼音），回车即把内容贴回你原来的应用。
历史记录只留在本机，绝不上传。

基于 [MyGo](https://github.com/egoist/mygo) 原生 UI 框架（GPU 渲染、无 WebView）与
[Onevra](https://github.com/oneo-me/onevra) 组件库。**纯 Go、零 cgo、单文件。**

## 功能特性

- **全保真历史** —— 收录文本 / HTML / PNG / 文件列表，保留原始多格式数据，回贴即还原复制时的样子。
- **唤起即贴** —— 全局热键在当前活动窗口所在屏打开面板（多屏、混合缩放友好）；回车回贴、`Ctrl+Enter` 纯文本；`Shift+↑/↓` 多选条目后回车合并一次粘贴；点别处自动收起。
- **快速粘贴** —— `Ctrl+Alt+1`…`9` / `0` 不开面板直贴第 1–10 条；每个槽位可重录/停用，面板显示对应数字徽标。
- **懂中文的搜索** —— 子串、全拼（`nihao`）、首字母（`nh`），以及可与文本组合的 `#标签` 过滤。
- **组织** —— 置顶（`Ctrl+P`）、标签（`Ctrl+T`）、删除（`Del`）、容量上限自动裁剪。
- **忽略规则** —— 不区分大小写子串规则；命中内容（如密码、验证码）绝不记录。
- **恢复剪贴板** —— 可选在回贴后把先前剪贴板内容写回。
- **隐私设计** —— 仅本地 SQLite；密码管理器标记为机密（Concealed）的内容不读取。
- **系统集成** —— 托盘图标、开机自启、单实例、`--quit` 优雅退出。
- **多语言** —— 简体中文 / English / 跟随系统，即时切换；界面、托盘、对话框、相对时间、历史预览全部跟随。
- **检查更新** —— 启动时（可开关）或托盘/设置手动查询 GitHub Releases；提示后打开下载页，不静默替换运行中的二进制。

## 安装

从 [**Releases**](https://github.com/xuejike/openditto/releases) 下载最新构建：

| 资产 | 适用 |
|---|---|
| `openditto-setup-<ver>-amd64.exe` | Windows 安装包（NSIS、 per-user、可选开机自启） |
| `openDitto-<ver>-windows-amd64-portable.zip` | Windows 便携版 —— 解压后运行 `openditto.exe` |
| `openditto-<ver>.dmg` | macOS 通用版（Apple 芯片 + Intel）—— 将 openDitto 拖入"应用程序" |
| `openditto_<ver>_amd64.deb` / `_arm64.deb` | Debian / Ubuntu —— `sudo apt install ./openditto_<ver>_amd64.deb` |
| `openditto-<ver>-1.x86_64.rpm` / `.aarch64.rpm` | Fedora / openSUSE —— `sudo dnf install ./openditto-<ver>-1.x86_64.rpm` |
| `openditto-<ver>-linux-amd64.tar.gz` / `-arm64.tar.gz` + `install.sh` | 任意发行版、无需 root —— 两者放同一目录后运行 `sh install.sh`（装到 `~/.local`） |

> Windows 二进制暂未签名，首次运行 SmartScreen 可能提示；选择"更多信息 → 仍要运行"。
> openDitto 的 Windows 发布版本使用 [SignPath Foundation](https://signpath.org) 进行代码签名（面向开源项目的免费签名服务）。入驻申请进行中；首个签名版本发布前，下载包暂未签名，SmartScreen 可能提示，选择"更多信息 → 仍要运行"。详见 [docs/code-signing.md](docs/code-signing.md)。
> macOS 版为 ad hoc 签名、未经公证，首次启动会被 Gatekeeper 拦截；在"应用程序"中右键 openDitto → 打开，再确认即可。
> 自动粘贴需要辅助功能权限（系统设置 → 隐私与安全性 → 辅助功能）。

> Linux 自动粘贴需要 `xdotool`（X11）或 `wtype`（Wayland）；缺少时条目只写入剪贴板、不自动粘贴。

或从源码构建 —— 见[开发](#开发)。

## 使用

1. 启动 openDitto，常驻系统托盘。
2. 照常复制任何内容。
3. 按 `Alt+Shift+Space`（默认）打开面板，输入过滤，回车回贴。
4. 或按 `Ctrl+Alt+1`…`0` 直贴最近十条之一。

### 快捷键

| 按键 | 作用 |
|---|---|
| `Alt+Shift+Space` | 显示/隐藏面板（默认；设置中可重录） |
| `Ctrl+Alt+1`…`Ctrl+Alt+9` | 不开面板直贴第 1–9 条 |
| `Ctrl+Alt+0` | 不开面板直贴第 10 条 |
| `↑` / `↓` | 选择条目（退出多选） |
| `Shift+↑` / `Shift+↓` | 扩展多选范围 |
| `Enter` | 按原始格式回贴；多选时合并各条文本一次粘贴 |
| `Ctrl+Enter` | 纯文本回贴 |
| `Ctrl+P` | 置顶/取消置顶 |
| `Ctrl+T` | 编辑所选条目标签 |
| `Del` | 删除条目 |
| `Esc` | 退出多选 / 清空搜索 / 关闭面板 |

所有热键（主热键 + 10 个快速槽位）均可在**设置 → 快捷键**重录，带占用检测。

### 设置

设置分三个 tab：

- **通用** —— 语言、历史容量、开机自启、粘贴后恢复剪贴板、启动时检查更新、清空历史。
- **快捷键** —— 主热键与十个快速粘贴槽位（逐槽录制/停用）。
- **忽略规则** —— 子串规则，附填写说明与示例；命中内容不记录。

### 数据与隐私

历史存于本地 SQLite：`%APPDATA%/openDitto/openditto.db`（Windows）。不上传、无遥测。
机密剪贴板内容（密码管理器 Concealed 标记）不读取即跳过。

## 开发

要求：**Go 1.27.4+**。无 C 编译器、无 WebView、零 cgo。

```sh
go tool mygo dev       # 开发模式运行（热重载）
go test ./...          # 无头 UI 测试 + core/storage 测试
go tool mygo build     # 打包：build/windows-amd64/（含 NSIS 安装包）
go tool mygo build -platform darwin/universal  # 在 macOS 上：build/darwin-universal/（.app + .dmg）
go run ./tools/dbdump  # 开发助手：检查历史数据库
go run ./tools/logo    # 再生品牌 logo PNG（-tray 为托盘变体）
```

直接构建可执行文件（Windows 必须带 `-H=windowsgui`，否则启动弹控制台）：

```sh
go build -ldflags "-H=windowsgui -s -w" -o build/openditto.exe .
```

用 `--quit` 优雅重启运行中的实例（强杀会留托盘幽灵图标）：

```sh
./build/openditto.exe --quit
```

### 架构

```
main.go                  # 应用外壳：面板/托盘/设置/回贴/快速槽位编排（MyGo + Onevra）
internal/
├── core/                # 框架无关核心：Clip 模型、哈希去重、历史服务、拼音索引、标签/忽略
├── storage/             # core.Repository 的 SQLite 实现（免 cgo 插件）
├── watcher/             # Clipboard.OnChanged → 多格式归一化 → 入库
├── paste/               # 模拟粘贴（Windows keybd_event；macOS osascript；Linux xdotool/wtype）
├── foreground/          # 前台窗口选屏 + 抢占激活（对抗 Windows 前台锁）
├── i18n/                # 多语言目录、系统语言探测、相对时间/预览本地化
└── logo/                # 品牌图形纯 Go 光栅化（全色 + 托盘/模板变体）
tools/dbdump/            # 数据库只读检查工具
tools/logo/              # 再生 logo PNG 的 CLI
```

核心层不 import MyGo，UI 框架可替换。平台能力（监听/热键/托盘/多格式剪贴板）由 MyGo 提供；
手写平台件为按键注入（`internal/paste`）与前台选屏/抢占（`internal/foreground`）。

## 路线图

- [x] M1 Windows MVP：监听 → 存储 → 搜索 → 回贴
- [x] 快速粘贴热键（1–10、槽位自定义）
- [x] 多语言（zh-CN / en / 跟随系统，即时切换）
- [x] M2 体验完善：标签分组、忽略规则、粘贴后恢复剪贴板
- [x] M3 跨平台：macOS / Linux 可构建 + 系统工具模拟粘贴（真机验证待做）
- [x] M4a 分发：GitHub Actions CI（测试 + 交叉编译）与 tag 触发自动打包发布；应用内检查更新（GitHub Releases）
- [ ] M4b 代码签名（SignPath Foundation 免费开源签名；CI 已集成，待申请审批，见 [docs/code-signing.md](docs/code-signing.md)）+ 静默自动更新安装；远期跨设备加密同步

## 已知限制

- Wayland 下热键/面板依赖合成器支持（XDG portal / layer-shell）。
- macOS 模拟粘贴需 osascript 与辅助功能权限；Linux 需 xdotool（X11）或 wtype（Wayland）。缺工具时仅写入剪贴板、不自动贴。
- 搜索为 LIKE 包含匹配（数百条量级足够）；FTS5 留待历史量增大后启用。
- 拼音索引覆盖每条前 2000 字符；多音字读音组合上限 16 种。
- 图片/文件预览以规范中文模板存储、显示期本地化；其搜索索引仍基于中文。

## 参与贡献

欢迎 Issue 与 Pull Request。请：

1. 非平凡改动先开 Issue 对齐范围。
2. 保持零 cgo / 纯 Go 约束；`internal/core` 保持框架无关。
3. 补/改测试（`go test ./...` 须通过）；UI 改动用无头 `ui.Tester` 测试覆盖。
4. 提交信息与代码注释用中文（项目约定）；面向用户的字符串走 `internal/i18n`（中英双语）。
5. 对改动文件运行 `gofmt`。

## 许可

[MIT](LICENSE) © xuejike 与 openDitto 贡献者。

## 致谢

- [Ditto](https://ditto-cp.sourceforge.io/) —— 启发本项目的 Windows 经典剪贴板管理器。
- [MyGo](https://github.com/egoist/mygo) —— 纯 Go 原生 UI 框架。
- [Onevra](https://github.com/oneo-me/onevra) —— 组件库。
- [go-pinyin](https://github.com/mozillazg/go-pinyin) —— 拼音索引。
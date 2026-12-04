# openDitto

[English](README.md) | **简体中文**

<img src="resources/logo.png" alt="openDitto logo" width="96">

基于 Go 的跨平台剪贴板管理器，对标 Windows 经典工具 Ditto。
**纯 Go、零 cgo**：使用 [MyGo](https://github.com/egoist/mygo) 原生 UI 框架（GPU 自绘，无 WebView）+ [Onevra](https://github.com/oneo-me/onevra) 组件库，单二进制分发。

## 功能（MVP，Windows 先行）

- **剪贴板历史**：自动监听收录文本 / HTML / 图片 / 文件列表，多格式原始数据保留
- **快速回贴**：全局热键呼出无边框毛玻璃面板，输入即搜，回车粘贴回原应用；面板弹在活动窗口所在屏幕（多显示器友好）
- **快速粘贴**：`Ctrl+Alt+1`…`Ctrl+Alt+9`、`Ctrl+Alt+0` 不打开面板直接回贴第 1–10 条；顺序与面板无搜索时一致（置顶优先），每个槽位可在设置页单独录制或停用；面板前 10 条条目显示对应热键数字（1–9、0），一眼可知按哪个键
- **拼音搜索**：`nihao`、`nh` 也能找到“你好”，覆盖多音字常见词（重庆/银行等）
- **纯文本粘贴**：`Ctrl+Enter` 去除格式粘贴
- **组织**：置顶（`Ctrl+P`）、删除（`Del`）、容量上限自动裁剪
- **标签分组**：`Ctrl+T` 编辑所选条目标签；搜索 `#标签` 过滤，可与文本/拼音查询组合
- **忽略规则**：设置页配置不区分大小写子串规则，命中内容不记录
- **恢复剪贴板**：可选在回贴后把先前剪贴板内容写回（设置页开关）
- **隐私**：密码管理器标记的机密内容（Concealed）不记录
- **系统集成**：托盘图标、开机自启、单实例、失焦自动隐藏（点任何别处即收起）
- **多语言**：简体中文 / English / 跟随系统，设置页即时切换；界面、托盘、对话框、相对时间与历史预览（图片/文件摘要）一并本地化，切换对已有历史同样生效
- **可配置热键**：设置页按下即录制新组合，自动校验占用并持久化；主热键与 10 个快速粘贴槽位共用同一套录制器
- **图片缩略图**、本地化相对时间、使用次数统计

## 快捷键

| 按键 | 功能 |
|---|---|
| `Alt+Shift+Space` | 显示/隐藏面板（默认值，可在设置中录制修改；被占用时自动换备选） |
| `Ctrl+Alt+1`…`Ctrl+Alt+9` | 不打开面板直接回贴第 1–9 条（默认值，可逐条录制/停用） |
| `Ctrl+Alt+0` | 不打开面板直接回贴第 10 条（默认值，可录制/停用） |
| `↑` / `↓` | 选择条目 |
| `Enter` | 原格式粘贴 |
| `Ctrl+Enter` | 纯文本粘贴 |
| `Ctrl+P` | 置顶/取消置顶 |
| `Ctrl+T` | 编辑所选条目标签 |
| `Del` | 删除条目 |
| `Esc` | 清空搜索 / 关闭面板 |

## 开发

环境要求：Go 1.27.4+（无需 C 编译器、无需 WebView）。

```sh
go tool mygo dev     # 开发运行（热重载）
go test ./...        # 无窗口 UI 测试 + 核心/存储测试
go tool mygo build   # 打包：build/windows-amd64/（含 NSIS 安装包）
go run ./tools/dbdump  # 开发辅助：查看历史数据库
go run ./tools/logo    # 再生品牌 logo PNG（-tray 托盘简化版）
```

直接构建可执行文件（Windows 必须带 `-H=windowsgui`，否则启动会弹出控制台窗口）：

```sh
go build -ldflags "-H=windowsgui -s -w" -o build/openditto.exe .
```

重启运行中的实例时用 `--quit` 优雅退出，不要强杀进程：强杀来不及移除托盘图标，
会在托盘溢出区留下"幽灵图标"（鼠标划过才消失）。`--quit` 走正常退出流程，图标干净移除：

```sh
./build/openditto.exe --quit   # 通知运行中的实例退出；无实例时直接返回
```

数据文件：`%APPDATA%/openDitto/openditto.db`（SQLite，MyGo 官方免 cgo 插件；搜索走 LIKE + 拼音索引列，FTS5 全文索引留待历史量增大后启用）。

## 架构

```
main.go                  # 应用壳：面板/托盘/设置/回贴/快速粘贴槽位编排（MyGo + Onevra）
internal/
├── core/                # 框架无关核心：Clip 模型、哈希去重、历史服务、拼音索引
├── storage/             # core.Repository 的 SQLite 实现
├── watcher/             # Clipboard.OnChanged → 多格式归一化 → 入库
├── paste/               # 模拟粘贴（Windows keybd_event syscall；macOS osascript；Linux xdotool/wtype）
├── foreground/          # 前台窗口选屏 + 前台抢占激活（GetForegroundWindow/MonitorFromWindow/AttachThreadInput）
├── i18n/                # 多语言目录、系统语言探测、相对时间/预览本地化
└── logo/                # 品牌图形纯 Go 光栅化（全色 + 托盘/模板变体）
tools/dbdump/            # 数据库只读检查工具
tools/logo/              # 再生 logo PNG 的 CLI（复用 internal/logo）
```

核心层不 import MyGo，UI 框架可替换；平台能力（监听/热键/托盘/多格式）由 MyGo 提供，
手写平台件为按键注入（`internal/paste`）与前台窗口选屏/抢占激活（`internal/foreground`）。
前台抢占用于对抗 Windows 前台锁：热键触发时本进程非前台，普通 `SetForegroundWindow`
可能静默失败，面板未真正激活则"点别处失焦隐藏"不触发；`AttachThreadInput` 借前台线程
输入队列确保面板激活。

## 路线图

- [x] M1 Windows MVP：监听 → 存储 → 搜索 → 回贴主链路
- [x] 快速粘贴：第 1–10 条全局热键直贴，槽位可自定义/停用
- [x] 多语言：简体中文 / English / 跟随系统，即时切换
- [x] M2 体验完善：分组/标签、忽略规则、粘贴后恢复剪贴板
- [x] M3 跨平台：macOS / Linux 可构建 + 系统工具模拟粘贴（osascript / xdotool / wtype）；真机验证待做
- [ ] M4 分发：签名、自动更新、CI；远期跨设备加密同步

## 已知限制

- Wayland 下热键/面板依赖合成器支持（XDG portal / layer-shell）
- macOS 模拟粘贴需 osascript 与辅助功能权限；Linux 需 xdotool（X11）或 wtype（Wayland）。缺工具时仅写入剪贴板、不自动粘贴
- 搜索为 LIKE 包含匹配（数百条量级足够），FTS5 全文索引留待历史量增大后启用
- 拼音索引只覆盖每条内容的前 2000 字符；多音字读音组合上限 16 种，超出按首选读音（go-pinyin 纯 Go 实现）
- 历史预览以规范中文模板存储、显示期按当前语言渲染；图片/文件条目的搜索索引仍基于中文模板，英文关键词（如 image）暂不匹配这类条目

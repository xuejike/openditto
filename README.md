# openDitto

基于 Go 的跨平台剪贴板管理器，对标 Windows 经典工具 Ditto。
**纯 Go、零 cgo**：使用 [MyGo](https://github.com/egoist/mygo) 原生 UI 框架（GPU 自绘，无 WebView）+ [Onevra](https://github.com/oneo-me/onevra) 组件库，单二进制分发。

## 功能（MVP，Windows 先行）

- **剪贴板历史**：自动监听收录文本 / HTML / 图片 / 文件列表，多格式原始数据保留
- **快速回贴**：全局热键呼出无边框毛玻璃面板，输入即搜，回车粘贴回原应用；面板弹在活动窗口所在屏幕（多显示器友好）
- **拼音搜索**：`nihao`、`nh` 也能找到“你好”，覆盖多音字常见词（重庆/银行等）
- **纯文本粘贴**：`Ctrl+Enter` 去除格式粘贴
- **组织**：置顶（`Ctrl+P`）、删除（`Del`）、容量上限自动裁剪
- **隐私**：密码管理器标记的机密内容（Concealed）不记录
- **系统集成**：托盘图标、开机自启、单实例、失焦自动隐藏
- **可配置热键**：设置页按下即录制新组合，自动校验占用并持久化
- **图片缩略图**、中文相对时间、使用次数统计

## 快捷键

| 按键 | 功能 |
|---|---|
| `Alt+Shift+Space` | 显示/隐藏面板（默认值，可在设置中录制修改；被占用时自动换备选） |
| `↑` / `↓` | 选择条目 |
| `Enter` | 原格式粘贴 |
| `Ctrl+Enter` | 纯文本粘贴 |
| `Ctrl+P` | 置顶/取消置顶 |
| `Del` | 删除条目 |
| `Esc` | 清空搜索 / 关闭面板 |

## 开发

环境要求：Go 1.27.3+（无需 C 编译器、无需 WebView）。

```sh
go tool mygo dev     # 开发运行（热重载）
go test ./...        # 无窗口 UI 测试 + 核心/存储测试
go tool mygo build   # 打包：build/windows-amd64/（含 NSIS 安装包）
go run ./tools/dbdump  # 开发辅助：查看历史数据库
```

直接构建可执行文件（Windows 必须带 `-H=windowsgui`，否则启动会弹出控制台窗口）：

```sh
go build -ldflags "-H=windowsgui -s -w" -o build/openditto.exe .
```

数据文件：`%APPDATA%/openDitto/openditto.db`（SQLite，MyGo 官方免 cgo 插件，FTS5 已启用）。

## 架构

```
main.go                  # 应用壳：面板/托盘/设置/回贴编排（MyGo + Onevra）
internal/
├── core/                # 框架无关核心：Clip 模型、哈希去重、历史服务、拼音索引
├── storage/             # core.Repository 的 SQLite 实现
├── watcher/             # Clipboard.OnChanged → 多格式归一化 → 入库
├── paste/               # 模拟 Ctrl+V（Windows keybd_event，纯 Go syscall）
└── foreground/          # 前台窗口所在显示器（Windows GetForegroundWindow/MonitorFromWindow）
tools/dbdump/            # 数据库只读检查工具
```

核心层不 import MyGo，UI 框架可替换；平台能力（监听/热键/托盘/多格式）由 MyGo 提供，
手写平台件为按键注入（`internal/paste`）与前台窗口选屏（`internal/foreground`）。

## 路线图

- [x] M1 Windows MVP：监听 → 存储 → 搜索 → 回贴主链路
- [ ] M2 体验完善：分组/标签、忽略规则、粘贴后恢复剪贴板
- [ ] M3 跨平台：macOS（辅助功能权限引导）、Linux（X11 优先，Wayland 降级）
- [ ] M4 分发：签名、自动更新、CI；远期跨设备加密同步

## 已知限制

- Wayland 下热键/面板依赖合成器支持（XDG portal / layer-shell）
- macOS/Linux 的模拟粘贴尚未实现（M3）
- 搜索为 LIKE 包含匹配（数百条量级足够），FTS5 全文索引留待历史量增大后启用
- 拼音索引只覆盖每条内容的前 2000 字符；多音字读音组合上限 16 种，超出按首选读音（go-pinyin 纯 Go 实现）

# cbgo — Windows 剪切板管理器工程设计文档

> cbgo（clipboard using go language）是一个本地优先的 Windows 剪切板管理器，使用 Go、Wails v3、React 和 TypeScript 实现。

文档最后更新：2026-12-23，对应版本 `0.1.0`。

本文档描述当前代码已经实现的结构和行为；尚未实现、只作为后续方向的内容会明确标注「规划中」。规划内容不代表当前版本已承诺或已具备的能力。

---

## 0. 当前实现概览

已实现：

- Windows 剪切板监听：自动记录 Unicode 文本、文件列表、图片（DIB / DIBV5 / BMP / PNG），并对 GIF 动图原样保存以保真动画。
- 图片持久化：按设置保存为 PNG / JPEG / BMP；GIF 不重新编码，直接保存原始字节。
- 本地 SQLite 存储历史元数据，图片文件存放在数据目录的 `images/` 下，路径以相对路径保存。
- 主窗口：概览统计与近 7 天复制活动、分类浏览（全部 / 文本 / 图片 / 文件 / 收藏）、搜索、收藏、删除、按全部或按月份清空、图片预览和记录详情。
- 快速剪切板窗口：通过全局快捷键（默认 `Ctrl+Shift+M`）唤起，键盘选择后写入剪切板，并向唤起前的前台窗口发送 `Ctrl+V` 完成粘贴。
- 桌面集成：系统托盘常驻、单实例、关闭主窗口隐藏到托盘、Mica 半透明窗口、无边框快速剪切板窗口。
- 设置页：全局快捷键录制与冲突回滚、开机自启动开关、数据目录查看 / 切换 / 恢复默认 / 迁移并重启、图片保存格式选择、自动清理上限（条数 / 天数 / 图片空间，收藏项除外）。
- 构建：可生成 `bin/cbgo.exe`，内嵌图标、版本信息与 Windows 清单。

规划中（尚未实现）：

- HTML / RTF 富文本记录、来源应用识别与敏感应用排除。
- 内容哈希去重、`use_count` / `last_seen_at` 等使用信息、FTS5 全文搜索、后端分页。
- 启动恢复扫描、临时文件原子写入。
- 暂停 / 恢复监听、扩展托盘菜单、记住窗口位置与大小、深色主题。
- 安装包（NSIS / MSIX）、WebView2 检测安装、代码签名、ARM64 发布、自动更新。
- 结构化本地日志；当前使用 Go 标准库 `log` 输出到控制台。

---

## 1. 产品目标

### 1.1 产品定位

cbgo 是一个本地优先的 Windows 桌面剪切板增强工具。

核心体验：

> 复制即记录，截图即保存，随时搜索，随处粘贴。

### 1.2 当前版本覆盖

- 自动记录 Unicode 文本。
- 自动记录剪贴板图片，并支持 GIF 动图保真。
- 记录 `CF_HDROP` 文件列表。
- 图片持久化到本地文件，历史元数据保存到 SQLite。
- 查看、搜索、删除、收藏、按月清空历史记录。
- 从快速剪切板重新复制文本、图片和文件，并自动粘贴到之前的活动窗口。
- 图片在 Windows 资源管理器中可通过 `Ctrl + V` 粘贴为真实图片文件。
- 应用重启后历史记录和图片仍然存在。
- 应用退出后不删除用户历史图片。

### 1.3 规划中能力

- 富文本（HTML / RTF）历史。
- 虚拟文件延迟渲染和 `CFSTR_FILEDESCRIPTOR` / `CFSTR_FILECONTENTS`。
- 云同步、多设备同步、本地数据加密。
- OCR、翻译、AI 分类。
- macOS / Linux 支持。

### 1.4 设计原则

1. 本地优先：不依赖云服务，默认不上传剪切板内容。
2. Windows 原生优先：剪切板、窗口焦点、快捷键和托盘等能力由 Go / Win32 处理。
3. 异步处理：剪切板监听线程只负责接收通知，读取、解码、保存和写库在 Worker 中完成。
4. 可恢复：配置损坏或数据目录不可用时回退到默认目录并提示用户。
5. 数据透明：设置页展示当前数据目录，清空操作明确说明影响范围。
6. 不过度抽象：只抽象真实存在的平台差异和业务边界。

---

## 2. 运行与开发环境

### 2.1 最终用户依赖

- Windows 10 / Windows 11。
- WebView2 Runtime（Windows 11 和较新的 Windows 10 已自带）。

最终用户不需要安装 Go、Node.js、npm、SQLite 或 Wails CLI。SQLite 使用纯 Go 驱动，随程序一起编译。

规划中：安装包在安装或首次启动时检测 WebView2，并提供在线安装或离线安装包处理。

### 2.2 开发环境

当前项目使用的主要版本：

```text
Windows 10/11 x64
Go 1.26.x
Wails v3.0.0
Node.js / npm
WebView2 Runtime
```

前端依赖版本记录在 `frontend/package.json`：

- React 18.2
- TypeScript 5.2
- Vite 8.2
- Tailwind CSS 4.3
- `@wailsio/runtime` 3.0.0
- lucide-react

后端依赖版本记录在 `go.mod`：

- `github.com/wailsapp/wails/v3 v3.0.0`
- `modernc.org/sqlite v1.64.0`

### 2.3 构建依赖约束

使用纯 Go SQLite 驱动 `modernc.org/sqlite`，不依赖 CGO，降低 Windows 构建复杂度。当前只支持 Windows，保留 `platform/windows/clipboard_listener_stub.go` 作为非 Windows 构建桩。

---

## 3. 技术选型

| 领域 | 选型 | 当前使用情况 |
|---|---|---|
| 核心语言 | Go | 系统能力、后台监听、存储和业务逻辑 |
| 桌面框架 | Wails v3 | 原生窗口、前后端绑定、托盘、单实例、全局快捷键、目录选择 |
| 前端框架 | React 18 | 主窗口和快速剪切板界面 |
| 前端语言 | TypeScript | 类型约束 |
| 构建工具 | Vite 8 | 开发服务器与生产构建 |
| 样式 | Tailwind CSS 4 | 界面样式，基于 CSS 变量 |
| UI 组件 | 项目内自定义组件 | `frontend/src/components/ui`，采用 shadcn 风格，不依赖远程运行时 |
| 前端状态 | React Hooks | 未引入 Zustand，状态由自定义 Hooks 管理 |
| 数据库 | SQLite | 本地历史元数据 |
| 数据访问 | `database/sql` | 单连接，避免监听 Worker 与前端调用写锁竞争 |
| SQLite 驱动 | `modernc.org/sqlite` | 纯 Go，无 CGO |
| 图片处理 | Go 标准库 + 自实现 BMP 编解码 | 解码 DIB / PNG / JPEG / GIF / BMP，编码 PNG / JPEG / BMP |
| Windows API | Win32 / User32 / Kernel32 / GDI32 | 剪切板监听与读写、窗口前台激活、`CF_HDROP` 文件列表 |
| 图标 | lucide-react | 界面图标；应用图标位于 `build/windows/icon.ico` |
| 日志 | Go 标准库 `log` | 输出运行日志；结构化本地日志为规划中 |
| 安装包 | Wails 模板中的 NSIS / MSIX 配置 | 尚未作为发布流程完成 |

### 3.1 分层边界

- Go 负责核心业务和 Windows 系统能力。
- React 只负责展示、交互和前端界面状态。
- React 不直接监听 Windows 剪切板。
- 剪切板监听不依赖主窗口是否打开。
- Windows 专有逻辑集中在 `platform/windows`。
- 前端不直接访问 SQLite 或本地文件系统，图片通过本地资源路由 `/clipboard-image/<id>` 与 `/clipboard-thumbnail/<id>` 提供。
- 前后端通过 Wails Binding 和事件 `clipboard:item-added` 通信。

---

## 4. 总体架构

```text
┌──────────────────────────────────────────────┐
│ React 前端                                    │
│ MainWindow / QuickClipboard / Settings       │
│ 通过 frontend/bindings 调用 Go 服务与事件      │
└──────────────────────┬───────────────────────┘
                       │ Wails Bindings / Events
┌──────────────────────▼───────────────────────┐
│ Application / Services                        │
│ storage.HistoryService   历史查询与清理        │
│ app.CaptureService       持久化并发布新记录    │
│ app.StorageService       数据目录与图片格式    │
│ app.ShortcutService      全局快捷键            │
│ app.AutostartService     开机自启动            │
│ windows.ClipboardService 写剪切板并自动粘贴    │
└───────┬──────────────────────────┬───────────┘
        │                          │
┌───────▼─────────┐      ┌─────────▼───────────┐
│ storage.Store    │      │ platform/windows    │
│ SQLite / 图片    │      │ 监听 / 读写 / 格式   │
│ 配置 / 缩略图    │      │ Win32 / GDI / COM   │
└─────────────────┘      └─────────────────────┘
        │
┌───────▼──────────────────────────────────────┐
│ 主进程 main.go / desktop.go / assets.go        │
│ 窗口、托盘、单实例、Mica、图片资源中间件         │
└──────────────────────────────────────────────┘
```

### 4.1 模块职责

- `main.go`：初始化存储、Wails 应用、单实例、服务注册、剪切板监听器、托盘、窗口和全局快捷键。
- `desktop.go`：主窗口与快速剪切板窗口的创建和生命周期，托盘菜单，快速窗口定位与焦点处理。
- `assets.go`：嵌入前端构建产物与图标，提供 `/clipboard-image/<id>` 和 `/clipboard-thumbnail/<id>` 路由。
- `win32_foreground.go`：快速窗口置前与焦点强制激活（`AttachThreadInput` 等）。
- `clipboard/`：应用级记录模型与图片格式编解码（PNG / JPEG / BMP / GIF 解码）。
- `platform/windows/`：消息窗口监听、剪切板读取与写入、多格式输出、DIB / BMP 处理。
- `storage/`：数据目录与配置、SQLite 初始化和数据迁移、历史记录读写、活动统计、缩略图和记录清理。
- `app/`：捕获后持久化流程、设置服务（数据目录、图片格式）、全局快捷键服务、开机自启动服务与应用重启。
- `frontend/`：React 界面、业务 API 封装、Hooks、对话框和设置页分组组件。

### 4.2 启动流程

```text
main
 ↓
storage.Open()
  ├─ 尝试迁移旧默认目录与旧数据库
  ├─ 读取 config.json 中的数据目录覆盖项
  ├─ 打开 SQLite（单连接）
  ├─ 创建表和索引，补齐 paths 列
  └─ 迁移历史记录的绝对图片路径
 ↓
创建 Wails 应用（名称 cbgo、单实例、图标、前端资源、图片中间件）
 ↓
注册 HistoryService、StorageService、CleanupService、ThemeService、AutostartService
 ↓
创建 CaptureService 并启动 Windows Clipboard Listener
 ↓
创建主窗口和系统托盘（带 `--autostart` 启动时主窗口初始隐藏）
 ↓
创建快速剪切板控制器（窗口延迟创建）
 ↓
注册 ClipboardService
 ↓
初始化并注册全局快捷键
 ↓
wailsApp.Run()
```

单实例通过 Wails `SingleInstance` 实现，`UniqueID` 为 `com.cbgo.app`。已有实例运行时，第二次启动会触发 `OnSecondInstanceLaunch`，把已有实例的主窗口显示并聚焦，然后当前进程退出。

### 4.3 退出流程

- 主窗口关闭按钮：隐藏主窗口，继续在托盘运行。
- 快速剪切板窗口关闭按钮或 `Esc`：隐藏快速窗口，程序继续运行。
- 托盘菜单「退出 cbgo」：设置 `quitting` 标志后调用 `wailsApp.Quit()`。
- 应用退出时停止剪切板监听并关闭 SQLite 连接。历史图片不会在退出时删除。

---

## 5. Windows 剪切板监听

### 5.1 监听机制

监听器不使用轮询，位于 `platform/windows/clipboard_listener_windows.go`：

- 在独立且锁定 OS 线程的 Goroutine 中注册窗口类并创建 message-only 隐藏窗口。
- 调用 `AddClipboardFormatListener` 监听剪切板变化。
- 收到 `WM_CLIPBOARDUPDATE` 后读取 `GetClipboardSequenceNumber`，把序列号放入带缓冲的通道 `jobs`（容量 16）。
- 通道满时丢弃当前通知并记录日志。
- 监听线程只投递序列号；读取、解码、保存文件与数据库写入由单独的 `captureWorker` Goroutine 执行。

### 5.2 读取流程

`captureWorker` 处理序列号时：

1. 跳过与上一次相同的序列号。
2. 如果处于应用自身写入抑制窗口内，跳过该通知。
3. 调用 `OpenClipboard` 打开剪切板，失败时有限重试：最多 5 次，间隔为 `attempt * 25ms`。
4. 在剪切板打开期间只把原始数据复制到进程内存，然后立即 `CloseClipboard`。
5. 在剪切板关闭之后进行 GIF 校验、图片解码、编码、文件保存和记录发布。

### 5.3 支持的输入格式

| 类型 | 读取格式 | 说明 |
|---|---|---|
| 文本 | `CF_UNICODETEXT` | Unicode 文本 |
| 文件列表 | `CF_HDROP` | UTF-16 或 ANSI 文件列表，解析 `DROPFILES` |
| GIF 动图 | 注册格式 `GIF`，或 `CF_HDROP` 中文件头为 GIF 的文件 | 原样保存，不重新编码 |
| 图片 | `CF_DIBV5`、`CF_DIB`、注册格式 `PNG`、`CF_BITMAP` | 优先 DIBV5 / DIB，其次 PNG，最后通过 `GetDIBits` 转换 `CF_BITMAP` |

当前不读取 HTML / RTF 富文本格式，规划中支持。

### 5.4 捕获优先级

读取完成后按以下顺序决定记录类型：

1. 存在 GIF 数据（剪切板的 `GIF` 格式，或文件列表中的 GIF 文件）：校验 `gif.DecodeAll` 后保存原始 `.gif` 文件，生成图片记录。
2. 没有图片数据且存在文本：生成文本记录。
3. 没有图片和文本且存在文件列表：生成文件记录，预览为第一个文件名或“文件名 等 N 个文件”。
4. 存在图片数据：解码后按设置的格式保存，生成图片记录。

注意：普通图片文件通过资源管理器复制时，剪切板通常只有 `CF_HDROP`，因此记录为文件记录；GIF 文件是例外，会按 GIF 动图保存为图片记录。

### 5.5 自身写入抑制与去重

- `ClipboardListener` 维护 `suppressUntil` 时间窗口，默认 750ms。应用向剪切板写入历史记录或图片回写剪切板前设置该窗口，写入后再延长一次。
- `captureWorker` 同时用 `lastSequence` 跳过重复的序列号通知。
- 当前抑制机制是时间窗口 + 序列号，没有内容哈希和写入 token；规划中改为 generation / token、序列号与内容指纹共同判断，避免超时后误忽略或漏捕获。

### 5.6 频繁复制与大小限制

- 任务通道容量固定为 16，满时丢弃当前任务并写日志。
- 单个剪切板数据块上限 256MB（`maxClipboardBytes`）。
- 图片像素上限 1 亿像素（`maxClipboardPixels`）。
- 文本读取没有额外的字符数上限，当前按剪切板内存大小限制。
- 解码失败只记录日志，不导致监听线程退出。
- 图片保存成功后会把保存好的图片按多格式写回剪切板（用于后续粘贴兼容），写回期间的剪切板通知由抑制窗口忽略，随后发布新记录。

---

## 6. 图片格式、持久化与缩略图

### 6.1 保存格式

- 设置项 `image_format` 决定新捕获图片的保存格式：`png`（默认）、`jpeg`、`bmp`。
- PNG 保留透明通道。
- JPEG 以质量 90 编码，透明区域合成到白色背景。
- BMP 以 24 位未压缩 BMP 编码，透明区域合成到白色背景；解码支持 24/32 位未压缩及 bitfields 格式。
- GIF 始终保存原始字节，保留动画帧，不受 `image_format` 设置影响。
- 修改图片格式只影响之后捕获的图片，已有记录不会被转换。

### 6.2 图片文件路径

- 图片保存在数据目录的 `images/` 子目录。
- 文件名为 `clipboard-<YYYYMMDD-HHMMSS>.<纳秒>.<ext>`，例如 `clipboard-20261223-152301.711852700.png`，不使用剪切板文本命名。
- 数据库保存图片路径时，位于数据目录内的路径转换为相对路径，读取时再解析为绝对路径，因此数据目录可以整体迁移。
- 旧版本数据库中的绝对图片路径会在启动时迁移到当前 `images/` 目录并改为相对路径；旧默认目录 `%LOCALAPPDATA%\Clipboard Manager` 会在新目录不存在时重命名为 `%LOCALAPPDATA%\cbgo`。
- 当前保存流程是直接写入目标文件后写数据库，尚未实现临时文件 + 原子 rename。

### 6.3 缩略图

- 缩略图按需生成，仅保存在进程内存中（`Store.thumbs`），不写入磁盘。
- 通过 `/clipboard-thumbnail/<id>` 请求时生成：解码原图，把最长边缩放到不超过 256 像素，以 PNG 最快压缩级别编码。
- 生成时使用容量为 2 的信号量限制并发，避免列表加载时同时解码多张大图。
- 原图文件不存在或损坏时路由返回 404，前端回退为普通图标。
- 启动后首次访问时重新生成缩略图，进程退出后缓存释放。

### 6.4 支持解码的图片

`clipboard.DecodeImage` 支持：

- PNG、JPEG、GIF（使用 Go 标准库 `image` 包，GIF 取首帧用于缩略图和写剪切板）。
- BMP（自实现解码，支持 24/32 位、未压缩/bitfields、top-down 与 bottom-up）。

---

## 7. 剪切板写入与粘贴

### 7.1 快速剪切板粘贴流程

```text
全局快捷键显示快速剪切板
 ↓
显示前记录当前前台窗口句柄（RememberForegroundWindow）
 ↓
用户选择记录（点击或 Enter）
 ↓
按记录类型写入 Windows 剪切板
 ↓
恢复之前的前台窗口（SetForegroundWindow）
 ↓
等待约 80ms 后发送 Ctrl+V（keybd_event）
 ↓
隐藏快速剪切板窗口
```

如果没有记录到前台窗口（例如尚未通过快捷键唤起），`Paste` 只写入剪切板，不发送 `Ctrl+V`。

### 7.2 多格式输出

一次写入生命周期内只调用一次 `EmptyClipboard`，并在同一打开会话中调用多次 `SetClipboardData`：

| 记录类型 | 写入格式 |
|---|---|
| 文本 | `CF_UNICODETEXT` |
| 图片（PNG / JPEG / BMP） | `CF_DIB`、`CF_DIBV5`、注册格式 `PNG`、`CF_HDROP`（指向保存的图片文件） |
| GIF 动图 | 注册格式 `GIF`（原始字节）、`CF_HDROP`（指向保存的 `.gif` 文件） |
| 文件列表 | `CF_HDROP`（UTF-16 `DROPFILES`） |

说明：

- 非 GIF 图片写回剪切板时，`PNG` 格式使用真实 PNG 数据（原文件是 PNG 则直接复用，否则重新编码），`CF_DIB` 与 `CF_DIBV5` 使用 32 位像素数据。
- 图片写回后，在资源管理器中按 `Ctrl + V` 会通过 `CF_HDROP` 生成真实文件；微信、Word、浏览器等应用可选择 DIB / PNG 格式粘贴。
- 打开剪切板失败时最多重试 10 次，间隔为 `(attempt + 1) * 20ms`。
- 先分配所有 `GlobalAlloc` 内存句柄，再打开剪切板，失败时释放剩余句柄。

### 7.3 文件名与冲突

- `CF_HDROP` 指向数据目录 `images/` 中的实际保存文件，文件名由程序按时间生成。
- 程序不自行处理资源管理器粘贴时的重名；由 Windows 资源管理器按系统规则处理重名。
- 图片文件缺失或无法读取时，快速剪切板显示“写入剪切板失败，请重试”。

### 7.4 规划中

- 虚拟文件（`CFSTR_FILEDESCRIPTOR` / `CFSTR_FILECONTENTS`）和延迟渲染。
- 更细粒度的粘贴错误提示（权限不足、路径过长、文件已删除等）。
- 主窗口直接复制 / 粘贴操作入口。

---

## 8. 数据库与存储结构

### 8.1 数据目录

- 默认数据目录：`%LOCALAPPDATA%\cbgo\`。
- 默认目录中存放 `clipboard.db`、`images/` 和可选的 `config.json`。
- `%LOCALAPPDATA%\cbgo\config.json` 保存自定义数据目录覆盖项：

```json
{
  "dataDir": "D:\\Data\\cpgo_data"
}
```

- 自定义数据目录中存放 `clipboard.db` 与 `images/`；`config.json` 始终位于默认应用目录下。
- 启动时如果配置的数据目录不可访问，会回退到默认目录并在设置页显示警告。
- 数据目录初始化会创建目录并写入探测文件验证可写性；不能直接使用磁盘根目录。

### 8.2 数据库表结构

数据库使用 `modernc.org/sqlite`，`db.SetMaxOpenConns(1)`。当前不设置 WAL / `busy_timeout` 等额外 PRAGMA，版本化迁移脚本为规划中。

`clipboard_items`：

| 字段 | 类型 | 说明 |
|---|---|---|
| id | TEXT PRIMARY KEY | 形如 `text-<sequence>-<纳秒>`、`image-...`、`file-...` |
| type | TEXT | `text` / `image` / `file` |
| preview | TEXT | 文本全文、图片文件名或文件列表预览 |
| path | TEXT | 图片相对路径（或外部绝对路径） |
| paths | TEXT | 文件列表的 JSON 字符串数组 |
| width | INTEGER | 图片宽度，非图片为 0 |
| height | INTEGER | 图片高度，非图片为 0 |
| sequence | INTEGER | Windows 剪切板序列号 |
| captured_at | TEXT | RFC3339Nano 时间戳 |
| is_favorite | INTEGER | 0 / 1 |
| created_at | TEXT | 数据库默认时间 |

索引：

```sql
CREATE INDEX IF NOT EXISTS idx_clipboard_items_captured_at
    ON clipboard_items(captured_at DESC);
```

`app_settings`：

| 字段 | 类型 | 说明 |
|---|---|---|
| key | TEXT PRIMARY KEY | 配置名称 |
| value | TEXT | 配置值 |

当前使用的设置键：

- `quick_clipboard_shortcut`：全局快捷键字符串，默认 `Ctrl+Shift+M`。
- `image_format`：`png` / `jpeg` / `bmp`。
- `auto_cleanup_max_records`：按条数保留上限，`0` 表示不限制。
- `auto_cleanup_max_days`：按保留天数上限，`0` 表示不限制。
- `auto_cleanup_max_image_mb`：图片占用空间上限（MB），`0` 表示不限制。

规划中表结构（`clipboard_texts`、`clipboard_images`、`clipboard_files`、`status`、`content_hash`、`source_app_*`、`last_seen_at`、`use_count` 等）尚未实现；当前所有信息合并存储在 `clipboard_items` 中。

### 8.3 写入与读取

- `Save` 使用 `INSERT ... ON CONFLICT(id) DO UPDATE`，每次捕获生成新 ID，因此当前不做内容去重。
- `List(limit)` 按 `captured_at DESC, rowid DESC` 返回最新记录；`limit <= 0` 或 `> 1000` 时回退为 100。
- `Search(query, filter, limit)` 用 SQL `LIKE` 在全部历史中匹配 `preview`、`type`、`paths`，转义 `%`、`_`、`\`，支持 `all` / `text` / `image` / `file` / `favorites` 筛选，按捕获时间倒序返回；`limit <= 0` 或 `> 1000` 时回退为 200。
- `HistoryService.GetHistory()` 固定加载最新 100 条，前端也限制最多保留 100 条在内存中；`HistoryService.SearchHistory(query, filter)` 搜索全部历史，最多返回最新 200 条匹配。
- `HistoryService.GetHistoryCounts()` 通过 SQL 聚合返回全部历史的 `all` / `text` / `image` / `file` / `favorite` 数量，侧栏、分类 Tab 与概览卡片均使用该全库统计。
- 数据库可通过自动清理按条数、天数或图片占用空间裁剪，收藏记录不会被自动清理；未设置上限时历史可无限增长。
- 界面默认只展示最新 100 条；搜索框非空时防抖 150ms 调用后端搜索接口，按当前分类筛选并显示全库匹配结果，清空搜索后恢复最近 100 条。搜索只影响列表，侧栏统计与概览保持全库数据。
- 图片记录返回给前端前会把相对路径解析为绝对路径。
- 暂未使用 FTS5，也没有分页；匹配超过 200 条时只返回最新 200 条。

### 8.4 活动统计

- `DailyActivity(days)`：按本地时区统计最近 N 天的每日记录数，默认 7 天，最多 90 天，缺失日期补 0；概览页显示近 7 天柱状图。
- `MonthlyActivity()`：按本地月份统计记录数，按月份倒序返回；设置页「按月份清空」使用该列表。

### 8.5 数据目录切换与迁移

流程：

1. 设置页调用 `PickDataDirectory` 打开系统文件夹选择框。
2. `InspectDataDirectory` 规范化路径、创建目录并验证可写；如果目标已有 `clipboard.db`，检查 SQLite 文件头是否有效，并判断是否就是当前目录。
3. 前端弹出确认框说明影响。
4. `ChangeDataDirectory` 调用 `MigrateData(store, target, false)`：
   - 目标已有数据库且 `overwrite=false`：校验后直接使用目标目录已有数据，不改写目标数据库。
   - 目标没有数据库：使用 `VACUUM INTO` 生成数据库快照到临时文件，复制 `images/` 到目标目录，再把临时数据库重命名为 `clipboard.db`；失败时清理临时文件。
5. 写入 `config.json` 保存新的数据目录。
6. 调用 `RestartApplication` 重新启动程序使新目录生效。

恢复默认目录：

- `ResetDataDirectory` 调用 `MigrateData(store, defaultDir, true)`：如果默认目录已有数据库，先把旧数据库重命名为 `clipboard.db.bak`，再写入迁移后的数据库；随后删除 `config.json` 并重启应用。

约束：

- 旧目录中的数据在切换后保留，不会自动删除。
- 迁移失败时恢复原数据库文件并返回错误。
- 已打开的目标数据库由后续启动使用，当前实例不会在运行中切换 SQLite 连接。

---

## 9. 删除、清理与一致性

### 9.1 图片与记录写入顺序

当前捕获流程：

1. 把图片写入数据目录 `images/` 下的最终文件。
2. 调用 `CaptureService.Handle`，由 `Store.Save` 写入 SQLite。
3. 持久化成功后才通过 `clipboard:item-added` 事件通知前端。

如果保存文件失败，不写入记录；如果数据库写入失败，已写入的图片文件当前可能成为孤立文件，启动清理为规划中。

### 9.2 删除单条记录

- 先删除 `clipboard_items` 中的记录。
- 如果记录是图片，且没有其他图片记录引用同一个 `path`，删除受管理的图片文件（仅限数据目录 `images/` 内）。
- 删除前会从缩略图内存缓存中移除对应 ID。
- 文件记录只删除数据库记录，不删除用户磁盘上的真实文件。
- 收藏记录删除前需要经过前端确认，后台没有额外的收藏保护。

### 9.3 清空历史

- `Clear`：读取所有图片路径，删除 `clipboard_items` 全部记录，再删除不再被引用的受管图片文件，并清空缩略图缓存。
- `ClearMonth(year, month)`：在事务中删除 `captured_at` 对应本地月份的所有记录，随后删除不再被引用的图片文件并清理缩略图缓存，返回删除条数。
- 清空范围包括收藏记录，不区分是否收藏。
- 清空只影响本软件的数据，不影响 Windows 系统剪切板历史。

### 9.4 自动清理

- 策略保存在 `app_settings`：按条数上限、按天数上限、图片占用空间上限（MB），`0` 表示不限制；在设置页「自动清理」分组配置并保存。
- 触发时机：应用启动、每次捕获成功后异步触发、设置保存后立即执行、运行期间每小时定时触发。
- 清理范围始终排除收藏记录（`is_favorite = 1`）：
  - 按天数：删除捕获时间早于 `now - N 天` 的未收藏记录。
  - 按条数：总记录数超过上限时，按捕获时间从旧到新删除未收藏记录，直到不超过上限；若收藏记录本身超过上限则只清理未收藏记录。
  - 图片占用空间：统计未删除记录对应的图片文件总大小（含收藏图片），超过上限时按捕获时间从旧到新删除未收藏图片记录，直到不超过上限。
- 删除记录后同步清理不再被引用的受管图片文件和缩略图缓存，并通过 `clipboard:history-cleaned` 事件通知前端移除对应记录。

### 9.5 规划中

- 临时文件 + 原子 rename 写入。
- 启动恢复扫描：清理过期临时文件、孤立图片，重建缺失缩略图。
- 软删除状态机和失败重试队列。
- 版本化数据库迁移脚本。

---

## 10. 隐私与安全

### 10.1 当前行为

- 数据只保存在本机，不进行网络上传。
- 抓取范围仅限剪切板文本、图片和文件路径；不读取文件内容（GIF 动图除外：会根据 `CF_HDROP` 指向的文件头识别 GIF，并读取该 GIF 文件原始字节）。
- 不在文件名中使用剪切板文本。
- 图片与缩略图路径会校验是否位于受管目录内，删除图片时只删除 `images/` 下的文件。
- 解析数据时有大小限制：剪切板原始数据块上限 256MB，图片像素上限 1 亿，BMP / DIB 头会校验尺寸、位深、压缩方式和数据长度。
- 不执行剪切板中的脚本或命令；HTML / RTF 当前不读取。

### 10.2 已知限制

- 监听器当前会把捕获的文本内容完整写入运行日志（`clipboard text ...`），后续需要改为只记录元数据或截断预览。
- 没有敏感应用排除列表，也没有来源进程识别。
- 没有暂停 / 恢复监听功能；侧边栏的“监听器运行中”为静态展示文案，不是实时健康状态。
- 文本没有单独的最大长度限制。
- 数据库和图片文件默认不加密，拥有当前 Windows 用户权限的本地程序理论上可以读取。

### 10.3 规划中

- 来源应用识别与排除列表。
- 暂停监听、隐私设置页。
- 日志脱敏。
- 文本长度、图片尺寸上限可配置。
- 本地数据加密、存储配额。

---

## 11. 前端界面与交互

### 11.1 前端结构

- 技术：React 18 + TypeScript + Vite + Tailwind CSS 4。
- 入口：`frontend/src/App.tsx`，根据 `window.location.hash === "#/quick"` 渲染 `QuickClipboard`，否则渲染 `MainWindow`。
- 路径别名：`@/*` 指向 `frontend/src/*`。
- 数据访问：`features/clipboard/api.ts` 封装 Wails Bindings，监听 `clipboard:item-added` 事件更新列表。
- 状态：React Hooks（`useClipboardHistory`、`useRecordActions`、`useSearchShortcut`、`useVirtualRange`），未使用全局状态库。
- 通用组件：`components/ui`，包含 `Dialog`（Portal、遮罩、Esc 关闭、焦点恢复）、`ConfirmDialog`、`ActionMenu`、`Button`、`Input`、`Badge`、`Card`、`ScrollArea` 等。
- 样式：`style.css` 定义浅色主题 CSS 变量；窗口使用透明背景和 Mica 半透明材质；当前只提供浅色主题。

### 11.2 主窗口

窗口属性：1100×720，最小 860×560，标题 `cbgo`，Mica 半透明浅色主题。

布局：

- 左侧导航栏（窄屏隐藏）：概览、全部记录、文本、图片、文件、收藏、设置，并显示各类记录数量；底部为静态监听状态和版本 `v0.1.0`。
- 顶部栏（设置页隐藏）：当前视图标题、搜索框（`Ctrl+K` 聚焦，设置页按下会切回之前的视图并聚焦搜索）、操作菜单（刷新历史、清空搜索、清空全部历史）。
- 概览页：全部 / 文本 / 图片 / 收藏统计卡片（基于全库统计），近 7 天复制活动柱状图，“查看全部记录”入口，最近 10 条记录列表。
- 列表页：按视图过滤（全部 / 文本 / 图片 / 文件 / 收藏）；搜索框非空时防抖调用后端搜索全部历史并沿用当前分类筛选，清空后恢复最近 100 条；分类 Tab 数量使用全库统计；列表按窗口滚动虚拟化渲染（行高 72px）。
- 记录操作：收藏 / 取消收藏、删除（二次确认）、图片点击缩略图打开原图预览、图片和文件打开详情对话框。当前主窗口没有直接粘贴按钮或文本复制按钮。
- 对话框：`ImagePreviewDialog` 通过 `/clipboard-image/<id>` 加载原图；`RecordDetailDialog` 展示文件路径列表或图片尺寸、文件名、捕获时间。
- 错误与提示：加载失败、操作结果以顶部提示条或操作反馈展示；清空、删除、切换数据目录均有确认对话框。

### 11.3 快速剪切板窗口

窗口属性：450×625，最小 380×480，无边框、置顶、隐藏创建、Mica 半透明、浅色主题、禁用默认上下文菜单；URL 为 `/#/quick`。

界面与交互：

- 顶部可拖拽区域和关闭按钮。
- 搜索框自动聚焦并全选，`Ctrl+K` 聚焦。
- 分类切换：最近记录 / 收藏；搜索框非空时防抖调用后端搜索全部历史，收藏分类下只搜索收藏记录。
- 虚拟化列表（行高 80px），显示缩略图或文件类型图标、文本预览、收藏标记和时间。
- 鼠标点击记录或按 `Enter` 执行粘贴；`↑` / `↓` 移动选中项并自动滚动到可见区域。
- 底部显示操作提示和当前全局快捷键。
- 窗口失焦时自动隐藏（显示后有 400ms 保护窗口，延迟 150ms 检查焦点）。
- 隐藏 30 秒后销毁窗口和 WebView2，下次唤起时再创建，避免空闲时占用渲染进程内存。

### 11.4 设置页

当前包含以下分组：

设置页分为三个紧凑分组，每组为一行小标题加一张卡片，行内只保留图标、标题与必要的副标题，单项设置不再单独占大表头：

1. 通用
   - 开机自启动：开关控制，副标题「登录后在后台启动，常驻托盘」；状态读取当前用户注册表 Run 项，被任务管理器禁用时显示为关闭。
   - 主题模式：浅色 / 深色 / 跟随系统。
   - 唤起快捷键：录制组合键修改唤起快速剪切板的全局快捷键，必须包含 Ctrl / Alt / Shift / Meta 之一；录制时按 `Esc` 取消；保存失败（如被其他应用占用）会显示错误并保留原快捷键。恢复默认 `Ctrl+Shift+M` 按钮位于录制控件左侧，仅在当前值非默认时显示。
2. 存储与清理
   - 数据目录：显示当前路径；「更改目录」与「恢复默认」同在该行，「恢复默认」仅在自定义目录时显示并紧挨数据目录。
   - 图片格式：PNG / JPEG / BMP 下拉选择，仅对之后捕获的图片生效。
   - 自动清理：按条数保留、按天数保留、图片占用空间上限（MB），`0` 或留空表示不限制；保存后立即生效，自动删除最早的未收藏记录，收藏项始终保留。
3. 危险操作
   - 按月份清空：下拉选择月份（显示该月记录数量），确认后删除该月记录。
   - 清空全部历史：确认后删除全部记录和受管图片。

规划中：隐私、关于等设置分组；暂停监听、打开数据目录等入口。

### 11.5 快捷键

| 快捷键 | 范围 | 功能 |
|---|---|---|
| `Ctrl+Shift+M`（默认，可自定义） | 全局 | 打开 / 隐藏快速剪切板 |
| `Ctrl+K` | 窗口内 | 主窗口和快速剪切板聚焦搜索框 |
| `↑` / `↓` | 快速剪切板 | 移动选中记录 |
| `Enter` | 快速剪切板 | 粘贴选中记录 |
| `Esc` | 快速剪切板 / 对话框 / 快捷键录制 | 隐藏窗口、关闭对话框或取消录制 |

规划中：主窗口的 `Delete`、`Enter`、`Ctrl+F` 等快捷键和完整的键盘无障碍方案。

### 11.6 交互原则

- 默认打开快速剪切板时聚焦搜索框。
- 图片列表只加载缩略图，点击后才加载原图。
- 长文本使用截断预览。
- 主窗口和快速剪切板列表均虚拟化。
- 删除和清空提供二次确认。
- 界面保持轻量，不做过度的动画和装饰。

---

## 12. 系统托盘、窗口与全局快捷键

### 12.1 系统托盘

- 托盘图标使用内嵌的应用图标，提示文字为 `cbgo`。
- 单击托盘图标显示并激活主窗口。
- 托盘菜单包含「暂停记录 / 恢复记录」「显示主窗口」与「退出 cbgo」。

规划中：清空历史、设置、打开数据目录等菜单项。

### 12.2 窗口行为

- 主窗口关闭时隐藏窗口并取消关闭事件；只有选择托盘退出后才真正关闭进程。
- 主窗口最小化后再次显示会先还原。
- 快速剪切板窗口首次通过快捷键唤起时才创建，隐藏 30 秒后销毁。
- 快速剪切板显示位置根据鼠标所在显示器计算，居中并在工作区内 clamp；没有鼠标位置时使用前台窗口所在显示器，最后回退到主显示器。
- 快速剪切板显示时通过 `AttachThreadInput`、`SetWindowPos`、`SetForegroundWindow` 等方式尝试激活到前台，最多重试 4 次。
- 快速剪切板失焦自动隐藏；点击关闭按钮只隐藏，不退出程序。

规划中：记住窗口位置和大小、多显示器更细致的 DPI 行为。

### 12.3 全局快捷键

- 由 Wails `GlobalShortcut` 注册原生全局快捷键，不依赖浏览器按键事件。
- 默认快捷键 `Ctrl+Shift+M`，保存在 `app_settings` 的 `quick_clipboard_shortcut` 中。
- 修改快捷键时先注册新组合键，再注销旧组合键；任一步失败都会回滚到旧快捷键并恢复注册状态。
- 启动时如果保存的快捷键注册失败，会回退到默认快捷键、保存默认值并记录错误；异步注册失败由 Wails 错误处理器捕获并执行相同回滚。
- 错误信息通过 `GetShortcutError` 显示在设置页。
- 当前全局快捷键唯一用途是切换快速剪切板窗口，没有单独的主窗口唤起快捷键。

### 12.4 开机自启动

- 由 `app.AutostartService` 提供 `IsAutostartEnabled` 与 `SetAutostartEnabled`，设置页「通用」分组中以开关控制。
- 实现位于 `app/autostart_windows.go`：写入当前用户注册表 `HKCU\Software\Microsoft\Windows\CurrentVersion\Run` 下的 `cbgo` 字符串值，内容为 `"<当前 exe 路径>" --autostart`，无需管理员权限。
- 读取状态时校验注册表命令指向的路径与当前可执行文件一致；exe 被移动或替换后旧条目视为未启用。同时检查 `HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run` 中对应值，若用户在任务管理器启动项中禁用则返回未启用；重新开启会清除该禁用记录。
- 注册表是唯一事实来源，不写入 `app_settings`。
- `main.go` 检测到 `--autostart` 启动参数时，主窗口以 `Hidden: true` 创建，应用静默启动并常驻托盘，不弹出主窗口。

---

## 13. 构建、发布与升级

### 13.1 当前构建方式

- Wails v3 开发：`wails3 dev`（需要 Wails CLI 和 `build/config.yml`）。
- Wails v3 构建：`wails3 task build`，使用 `Taskfile.yml` 和 `build/windows/Taskfile.yml`。
- 手动构建：

```powershell
cd frontend
npm install
npm run build
cd ..
go build -tags production -trimpath -buildvcs=false -ldflags="-w -s -H windowsgui" -o bin/cbgo.exe
```

产物为 `bin/cbgo.exe`，构建配置会把图标、版本信息（当前 `0.1.0`）和 Windows 清单嵌入 exe。应用图标位于 `build/windows/icon.ico`，`build/windows/nsis` 和 `build/windows/msix` 中包含 Wails 模板配置。

### 13.2 规划中

- 提供正式的 NSIS 安装包和 MSIX 安装包。
- 安装时检测 WebView2，支持在线或离线安装。
- 程序和安装包代码签名。
- 升级前备份或校验数据库迁移。
- Windows ARM64 发布。
- 自动更新和便携版 ZIP。

---

## 14. 项目目录结构

```text
clipboard-manager/
├── main.go                             入口，初始化存储、服务、监听器、窗口和快捷键
├── desktop.go                          主窗口、快速剪切板窗口、托盘、窗口定位
├── assets.go                           嵌入前端资源与图标，图片 / 缩略图路由
├── win32_foreground.go                 快速窗口置前与前台激活
├── go.mod / go.sum
├── Taskfile.yml
├── README.md
├── LICENSE
├── docs.md
├── docs/
│   └── screenshots/
├── app/
│   ├── autostart_service.go             开机自启动服务入口
│   ├── autostart_windows.go / autostart_other.go
│   ├── capture.go / capture_test.go
│   ├── cleanup_service.go / cleanup_service_test.go
│   ├── shortcut_service.go / shortcut_service_test.go
│   ├── storage_service.go
│   └── relaunch_windows.go / relaunch_other.go
├── clipboard/
│   ├── model.go                        记录模型 Item
│   └── image.go                        PNG / JPEG / BMP 编解码与 GIF 解码
├── platform/
│   └── windows/
│       ├── clipboard_listener_windows.go
│       ├── clipboard_listener_stub.go
│       ├── clipboard_reader_windows.go
│       ├── clipboard_formats_windows.go
│       ├── clipboard_writer_windows.go
│       └── clipboard_service_windows.go
├── storage/
│   ├── store.go                        数据库打开与 Store
│   ├── paths.go                        数据目录、配置文件、迁移与路径工具
│   ├── migrations.go                   SQLite 初始化、旧数据迁移、备份
│   ├── history_items.go                历史记录与设置读写
│   ├── activity.go                     全库统计、每日 / 每月活动与按月清空
│   ├── cleanup.go / cleanup_test.go    自动清理策略与执行
│   ├── thumbnail.go                    内存缩略图生成与缓存
│   ├── history_service.go              暴露给前端的 HistoryService
│   └── history_test.go
├── frontend/
│   ├── package.json
│   ├── vite.config.ts
│   ├── bindings/                       Wails 生成的绑定
│   └── src/
│       ├── main.tsx
│       ├── App.tsx
│       ├── style.css
│       ├── windows/
│       │   └── MainWindow.tsx
│       ├── assets/
│       ├── lib/
│       ├── components/ui/
│       └── features/clipboard/
│           ├── api.ts
│           ├── constants.ts
│           ├── types.ts
│           ├── utils.ts
│           ├── hooks/
│           │   ├── useClipboardHistory.ts
│           │   ├── useRecordActions.ts
│           │   ├── useSearchShortcut.ts
│           │   └── useVirtualRange.ts
│           └── components/
│               ├── OverviewView.tsx
│               ├── ActivityChart.tsx
│               ├── MetricCard.tsx
│               ├── ClipboardSidebar.tsx
│               ├── NavigationButton.tsx
│               ├── RecordListCard.tsx
│               ├── RecordThumbnail.tsx
│               ├── RecordDetailDialog.tsx
│               ├── ImagePreviewDialog.tsx
│               ├── QuickClipboard.tsx
│               ├── SettingsView.tsx
│               └── settings/
│                   ├── SettingLayout.tsx
│                   ├── ShortcutSection.tsx
│                   ├── StorageSection.tsx
│                   ├── AutoCleanupSection.tsx
│                   └── DangerZoneSection.tsx
├── build/
│   ├── config.yml
│   ├── Taskfile.yml
│   └── windows/
│       ├── Taskfile.yml
│       ├── icon.ico
│       ├── info.json
│       ├── wails.exe.manifest
│       ├── nsis/
│       └── msix/
└── bin/                                构建产物目录
```

---

## 15. 实现状态与后续计划

| 领域 | 已实现 | 规划中 |
|---|---|---|
| 剪切板监听 | message-only 窗口、`AddClipboardFormatListener`、文本 / 图片 / 文件 / GIF 捕获、序列号去重、时间窗口抑制、有限重试 | HTML / RTF、来源应用识别、敏感应用排除、暂停监听、内容哈希去重、token 抑制 |
| 图片处理 | PNG / JPEG / BMP 可选保存、GIF 原样保真、DIB / DIBV5 / BMP 编解码、多格式写回、内存缩略图 | 原子写入、启动恢复、缩略图持久化、更多格式 |
| 存储 | SQLite 单表历史与设置、默认目录、自定义目录切换与迁移、按月清空、自动清理（条数 / 天数 / 图片空间）、后端搜索（全历史 LIKE，最多 200 条）、旧路径和旧目录迁移 | FTS5 / 分页、版本化迁移、日志脱敏 |
| 主窗口 | 概览统计、近 7 天活动、分类 / 收藏 / 搜索、收藏、删除、图片预览、详情、虚拟列表 | 暗色主题、主窗口快捷操作、日期分组、存储空间展示 |
| 快速剪切板 | 全局快捷键、键盘选择、自动粘贴、失焦隐藏、空闲销毁、多显示器定位 | 可自定义窗口尺寸、更多快捷操作、粘贴失败细分提示 |
| 桌面集成 | 托盘常驻、单实例、关闭隐藏、Mica 半透明 | 开机启动、扩展托盘菜单、记住窗口位置、设置 / 隐私 / 关于分组 |
| 发布 | exe 构建、内嵌图标 / 版本 / 清单 | NSIS / MSIX 安装包、WebView2 检测、签名、ARM64、自动更新 |

---

## 16. 测试

### 16.1 现有自动化测试

- `app/capture_test.go`：捕获记录先持久化成功再发布；持久化失败时不发布。
- `app/shortcut_service_test.go`：快捷键替换并保存；保存失败保留旧快捷键；应用内冲突处理。
- `storage/history_test.go`：保存与列出历史记录；全历史搜索、按分类筛选、通配符转义与最新匹配条数限制；全库类型与收藏统计。
- `storage/cleanup_test.go`、`app/cleanup_service_test.go`：自动清理策略保存与按条数 / 天数 / 图片空间清理，收藏项保留。

### 16.2 待补充测试方向

- 内容哈希与去重规则、路径规范化、存储配额计算、设置读取校验。
- 数据库迁移、删除和恢复状态机。
- 捕获文本 / 图片 / 多文件后重启读取；图片丢失恢复；清空历史删除受管图片；单实例启动。
- Windows 手工验证：资源管理器 `Ctrl+V` 生成图片文件；微信、QQ、Word、Excel、PowerPoint、浏览器粘贴图片；剪切板被占用和快速连续复制；睡眠唤醒；关闭窗口后监听继续；托盘退出彻底结束进程；快捷键冲突提示；GIF 动图复制粘贴动画保真。
- 前端交互与端到端测试。

---

## 17. 总结

cbgo 当前版本已经完成从 Windows 剪切板监听到本地 SQLite 持久化、主窗口管理、快速剪切板粘贴、全局快捷键、托盘常驻和数据目录迁移的完整闭环，并对 GIF 动图做了原样保真处理。

后续重点是补齐隐私控制、搜索与数据清理策略、安装包发布流程，以及启动恢复和更完善的测试。

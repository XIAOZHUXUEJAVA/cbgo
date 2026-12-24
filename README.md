# cbgo

cbgo（clipboard using go language）是一个本地优先的 Windows 剪切板管理器，使用 Go、Wails v3、React 和 TypeScript 实现。自动记录复制过的文本、图片和文件列表，提供全局快捷键快速剪切板。

## 亮点：图片可直接粘贴到文件夹

大多数剪切板管理器只能把图片粘贴为图片内容，无法在文件资源管理器中生成文件。cbgo 支持把剪切板里的图片直接粘贴成文件资源管理器中的真实图片文件：

- 在文件资源管理器中打开目标文件夹
- 按 `Ctrl+Shift+M`（默认全局快捷键）唤起快速剪切板，选择图片记录
- 图片会被自动粘贴到当前文件夹，生成 `.png` / `.jpg` / `.bmp` 格式的图片文件
- GIF 动图同样可以作为 `.gif` 文件粘贴，并保留动画

图片在聊天软件、Word、浏览器等应用中仍可正常作为图片内容粘贴。

## 功能

- 监听系统剪切板，自动记录文本、图片和文件列表
- 图片支持 PNG / JPEG / BMP 保存格式，GIF 动图原样保存并保留动画
- 支持缩略图与原图预览
- 历史记录持久化到本地 SQLite，界面默认加载最近 100 条
- 支持全历史搜索（`Ctrl+K`，可搜索超过默认展示 100 条之外的旧记录）、类型筛选、收藏、删除、记录详情查看、按月清空与清空全部历史
- 自动清理：可按条数、保留天数或图片占用空间设置上限，自动删除旧记录（收藏项除外）
- 快速剪切板：全局快捷键（默认 `Ctrl+Shift+M`）唤起，选择记录后自动粘贴到之前的窗口
- 概览统计：全库记录数量、类型分布与近 7 天复制活动
- 外观主题：浅色 / 深色 / 跟随系统
- 开机自启动：登录 Windows 后自动在后台启动并常驻托盘
- 设置页可自定义全局快捷键、开机自启动、数据目录（切换、恢复默认、迁移并重启）、图片保存格式和自动清理上限
- 系统托盘常驻，关闭主窗口时隐藏到托盘；右键菜单可一键暂停/恢复记录；单实例运行

## 技术栈

| 领域 | 使用的技术 |
| --- | --- |
| 桌面框架 | Wails v3.0.0（Go 后端 + WebView2 前端，打包为单个 Windows 可执行文件） |
| 后端 | Go 1.26 |
| 前端 | React 18.2、TypeScript 5.2、Vite 8.2、`@wailsio/runtime` 3.0.0 |
| UI 与样式 | Tailwind CSS 4.3、Radix UI、lucide-react、class-variance-authority、clsx、tailwind-merge |
| 数据库 | SQLite（`modernc.org/sqlite` v1.64.0，纯 Go 实现，无需 CGO） |
| 图片处理 | Go 标准库 `image/png`、`image/jpeg`、`image/gif`，自实现 BMP 编解码 |
| Windows 原生能力 | Win32 API（剪切板读写与监听、全局快捷键、Mica 背景、DWM 深色标题栏、系统托盘） |
| 构建与开发 | Wails v3 CLI、Taskfile、npm、`tsc`、`vite build` |

## 截图

快速剪切板

![快速剪切板](docs/screenshots/quick-clipboard.png)

设置

![设置](docs/screenshots/settings.png)

文本记录

![文本记录](docs/screenshots/text-records.png)

## 运行环境

- Windows 10/11
- WebView2 Runtime（Windows 11 和较新的 Windows 10 已自带）

## 开发

需要 Go 1.26+、Node.js 与 npm、Wails v3.0.0。

```powershell
$env:PATH = "$(go env GOPATH)\bin;$env:PATH"
wails3 dev
```

## 构建

```powershell
$env:PATH = "$(go env GOPATH)\bin;$env:PATH"
wails3 task build
```

产物为 `bin/cbgo.exe`，已嵌入图标、版本信息和 Windows 清单。

如果只执行手动编译（不生成图标资源，exe 在资源管理器中会显示默认图标）：

```powershell
cd frontend
npm install
npm run build
cd ..
go build -tags production -trimpath -buildvcs=false -ldflags="-w -s -H windowsgui" -o bin/cbgo.exe
```

## 数据存储

默认存放在 `%LOCALAPPDATA%\cbgo\`，包含 `clipboard.db`、`images/` 和 `config.json`。可在设置页修改数据目录，切换时会迁移数据库、图片与配置文件并重启应用。

## 许可证

[MIT](LICENSE)

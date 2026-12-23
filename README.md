# cbgo

cbgo（clipboard using go language）是一个本地优先的 Windows 剪切板管理器，使用 Go、Wails v3、React 和 TypeScript 实现。

## 截图

快速剪切板

![快速剪切板](docs/screenshots/quick-clipboard.png)

设置

![设置](docs/screenshots/settings.png)

文本记录

![文本记录](docs/screenshots/text-records.png)

## 功能

- 监听系统剪贴板，自动记录文本、图片和文件列表，GIF 动图原样保存以保留动画
- 捕获的图片按 PNG / JPEG / BMP 保存到本地，运行期间可直接粘贴为文件
- 历史记录持久化到本地 SQLite，界面默认加载最近 100 条
- 支持搜索、收藏、删除、记录详情查看和按月清空
- 快速剪切板窗口可通过全局快捷键（默认 `Ctrl+Shift+M`）唤起，选择记录后自动粘贴到之前的窗口
- 系统托盘常驻、关闭主窗口隐藏到托盘
- 提供概览统计、设置页，可自定义全局快捷键、数据目录和图片保存格式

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

产物为 `bin/cbgo.exe`，会把图标、版本信息和 Windows 清单嵌入 exe。

如果只执行手动编译（不生成图标资源，exe 在资源管理器中会显示默认图标）：

```powershell
cd frontend
npm install
npm run build
cd ..
go build -tags production -trimpath -buildvcs=false -ldflags="-w -s -H windowsgui" -o bin/cbgo.exe
```

## 数据存储

默认存放在 `%LOCALAPPDATA%\cbgo\`，包含 `clipboard.db`、`images/` 和 `config.json`，可在设置页修改数据目录。

## 许可证

[MIT](LICENSE)

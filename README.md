# Clipboard Manager

Windows-only clipboard manager built with Go, Wails v3, React and TypeScript.

## Current status

The Windows clipboard listener and clipboard writer MVP are implemented. The application now creates a hidden message-only window, listens for `WM_CLIPBOARDUPDATE`, captures Unicode text and DIB/DIBV5 images, saves images under `%TEMP%\clipboard-manager-demo\`, and republishes captured images as both image data and `CF_HDROP`. This means an image copied while the app is running can be pasted into an Explorer folder with `Ctrl+V` to create the saved PNG.

The current MVP includes a shadcn-style dashboard, in-memory live updates, and SQLite persistence for the latest 100 clipboard metadata records. Captured image files are still written to `%TEMP%\clipboard-manager-demo\`; tray integration, global hotkeys, favorites, deletion, and re-copy actions are planned next.

## Requirements

- Windows 10/11
- Go 1.26+
- Node.js LTS and npm
- Wails v3.0.0
- Microsoft WebView2 Runtime

## Commands

From the repository root in PowerShell:

```powershell
$env:PATH = "$(go env GOPATH)\bin;$env:PATH"
wails3 doctor
wails3 dev
```

Build the Windows executable:

```powershell
cd frontend
npm install
npm run build
cd ..
go build -tags production -trimpath -buildvcs=false -ldflags="-w -s -H windowsgui" -o bin/clipboard-manager.exe
```

The application is intentionally Windows-only. Non-Windows Wails build targets are not part of this project.

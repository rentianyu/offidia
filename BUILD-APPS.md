# Offidia Fork 打包说明

基于上游 [cr545l/offidia](https://github.com/cr545l/offidia) 的 fork，Release 中提供三个文件：

| 文件 | 来源 | 说明 |
|---|---|---|
| `offidia.apk` | 上游 latest release 直接取用 | 纯托管代码（无 `.so`），原生兼容 arm64-v8a 及所有 Android ABI；由上游作者签名 |
| `offidia.html` | 上游 latest release 直接取用 | 单文件完整版，浏览器打开即用 |
| `offidia-win-x64.exe` | 本仓库 GitHub Actions 构建 | Windows x64 单文件 exe（Wails v3 + WebView2），内嵌同一份最新 HTML |

## 构建触发

- 推送 `main` 或手动 `workflow_dispatch`：只构建 Windows x64 exe，产物挂在 Actions Artifacts。
- 推送 `v*` tag：构建 exe 后，从上游 latest release 拉取 `offidia.apk` 与 `offidia.html`，连同 exe 和 `SHA256SUMS` 一起发布于本仓库 Release。

工作流：`.github/workflows/build-apps.yml`。

## 相对上游的改动

- `desktop/`：Go + Wails v3.0.0 的 Windows 壳，`//go:embed index.html` 内嵌由 `node tools/build.mjs --out desktop/index.html` 生成的单文件应用；仅设置 `OFFIDIA_DEBUG_PORT` 时开启 CDP，用于 CI 启动验收。
- 其余源码、Capacitor Android 工程、Release 的 APK/HTML 均保持上游原样。

## 使用提示

- Windows exe 需要 Win10 1803+ / Win11（系统自带 WebView2 Runtime）；笔记数据保存在 WebView2 用户数据目录，升级 exe 不丢数据。
- Android 与浏览器版完全沿用上游行为。

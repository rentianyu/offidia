# Offidia Fork 打包说明

基于上游 [cr545l/offidia](https://github.com/cr545l/offidia) 的 fork，通过 GitHub Actions 自动产出两个安装包：

| 产物 | 平台 | 技术栈 | 说明 |
|---|---|---|---|
| `offidia-arm64-v8a.apk` | Android arm64-v8a (minSdk 24) | Capacitor 8 + Gradle 8.14.3 + JDK 21 | 仅保留 `arm64-v8a` ABI，体积更小；使用仓库内自签 keystore 签名，同签名可覆盖安装 |
| `offidia-win-x64.exe` | Windows x64 (Win10 1803+ / Win11) | Wails v3.0.0 + Go 1.26 + 系统 WebView2 | 单文件 exe，内嵌完整 `offidia.html`，无需安装运行时 |

## 构建触发

- 推送到 `main` 或手动 `workflow_dispatch`：两个 job 并行构建，产物挂在当次 Actions run 的 Artifacts。
- 推送 `v*` tag：构建完成后自动创建 Release，附加上述两个文件及 `SHA256SUMS`。

工作流：`.github/workflows/build-apps.yml`。

## 相对上游的改动

1. `mobile/android/app/build.gradle`：`defaultConfig` 增加 `ndk { abiFilters 'arm64-v8a' }`。
2. `android-signing/offidia.p12`：固定自签 PKCS12 签名密钥（密码 `offidia123456`，别名 `offidia`），保证每次 Actions 构建签名一致。仅用于自用构建，不用于 Google Play 发布；如需正式签名请把密钥移入 GitHub Secrets。
3. `desktop/`：Go + Wails v3 的 Windows 壳，`//go:embed index.html` 内嵌由 `node tools/build.mjs --out desktop/index.html` 生成的单文件应用。
4. 保留上游全部源码（Capacitor 安卓工程含文件读写、WebDAV、Android Keystore 等原生能力）。

## 使用提示

- Android：与上游官方 APK 签名不同，若已安装官方版需先卸载再装本 fork 版本；之后本 fork 各版本之间可直接覆盖安装。
- Windows：首次运行需要系统已带 WebView2 Runtime（Windows 10 1803+ / 11 默认具备）。笔记数据保存在 WebView2 用户数据目录，升级 exe 不会丢；如需把文档随文件携带，仍可用应用内的 HTML 文件打开/另存功能。
- 两个包都内置上游演示文档，可直接离线使用；AI 面板需自行填密钥或连本机模型。

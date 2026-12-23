// Offidia Desktop — 将上游单文件 HTML 笔记应用封装为 Windows x64 原生 exe（Wails v3 + WebView2）。
// 构建前由 CI 执行 node tools/build.mjs --out desktop/index.html，把完整应用嵌入本二进制。
package main

import (
	"embed"
	"log"
	"os"
	"strconv"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed index.html
var assets embed.FS

// 由 -ldflags "-X main.version=..." 注入
var version = "dev"

func main() {
	winOpts := application.WindowsOptions{}
	// 仅在 CI 验收时显式开启 CDP，正式使用不暴露调试端口
	if port := os.Getenv("OFFIDIA_DEBUG_PORT"); port != "" {
		if n, err := strconv.Atoi(port); err == nil && n > 1024 && n < 65536 {
			winOpts.AdditionalBrowserArgs = []string{
				"--remote-debugging-port=" + port,
				"--remote-allow-origins=*",
			}
			log.Printf("WebView2 CDP enabled on 127.0.0.1:%s", port)
		}
	}

	app := application.New(application.Options{
		Name:        "Offidia",
		Description: "A complete note-taking app in a single HTML file",
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Windows: winOpts,
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "Offidia " + version,
		Width:            1280,
		Height:           860,
		MinWidth:         800,
		MinHeight:        600,
		BackgroundColour: application.NewRGB(255, 255, 255),
		URL:              "/",
	})

	if err := app.Run(); err != nil {
		log.Fatalf("Offidia failed to start: %v", err)
	}
}

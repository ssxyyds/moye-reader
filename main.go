package main

import (
	"context"
	"embed"
	"log"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := &Reader{}
	profile := ""
	if base, err := os.UserCacheDir(); err == nil {
		profile = filepath.Join(base, "MoYe", "WebView2")
	}
	if len(os.Args) > 1 {
		app.initial, _ = filepath.Abs(os.Args[1])
	}
	err := wails.Run(&options.App{
		Title: "墨页 · Markdown 阅读器", Width: 1280, Height: 880, MinWidth: 700, MinHeight: 480,
		BackgroundColour: options.NewRGB(255, 255, 255),
		AssetServer:      &assetserver.Options{Assets: assets},
		OnStartup:        func(ctx context.Context) { app.ctx = ctx }, Bind: []interface{}{app},
		Windows:     &windows.Options{DisablePinchZoom: true, WebviewUserDataPath: profile},
		DragAndDrop: &options.DragAndDrop{EnableFileDrop: true},
	})
	if err != nil {
		log.Fatal(err)
	}
}

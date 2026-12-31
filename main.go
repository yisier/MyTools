package main

import (
	"context"
	"embed"
	"log"
	"sync"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed all:dist
var assets embed.FS

var (
	appCtxMu sync.RWMutex
	appCtx   context.Context
)

func setAppContext(ctx context.Context) {
	appCtxMu.Lock()
	appCtx = ctx
	appCtxMu.Unlock()
}

func getAppContext() context.Context {
	appCtxMu.RLock()
	ctx := appCtx
	appCtxMu.RUnlock()
	return ctx
}

func main() {
	bg := options.NewRGB(255, 255, 255)
	if isWindowsDark() {
		bg = options.NewRGB(0x14, 0x14, 0x14)
	}

	winState := loadWindowState()
	width := defaultWindowWidth
	height := defaultWindowHeight
	if winState != nil {
		width = winState.Width
		height = winState.Height
	}

	var tracker *windowStateTracker

	err := wails.Run(&options.App{
		Title:            "MyTools",
		Width:            width,
		Height:           height,
		MinWidth:         minWindowWidth,
		MinHeight:        minWindowHeight,
		StartHidden:      true,
		BackgroundColour: bg,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId: "com.yisier.mytools",
			OnSecondInstanceLaunch: func(data options.SecondInstanceData) {
				ctx := getAppContext()
				if ctx == nil {
					return
				}
				runtime.WindowUnminimise(ctx)
				runtime.WindowShow(ctx)
			},
		},
		OnStartup: func(ctx context.Context) {
			setAppContext(ctx)

			if winState != nil {
				if winState.Maximised {
					runtime.WindowMaximise(ctx)
				} else {
					runtime.WindowSetPosition(ctx, winState.X, winState.Y)
				}
			} else {
				runtime.WindowCenter(ctx)
			}

			// 恢复上次关闭时的窗口状态（位置/尺寸/最大化）。
			tracker = newWindowStateTracker(ctx, winState)
			tracker.start()
		},
		OnDomReady: func(ctx context.Context) {
			runtime.WindowShow(ctx)
		},
		OnBeforeClose: func(ctx context.Context) bool {
			if tracker != nil {
				tracker.saveNow()
			}
			return false
		},
		OnShutdown: func(ctx context.Context) {
			if tracker != nil {
				tracker.stop()
			}
		},
	})

	if err != nil {
		log.Fatal(err)
	}
}

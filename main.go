package main

import (
	"embed"
	"os"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend
var assets embed.FS

func main() {
	app := NewApp()

	// `griyagit --minimized` (dipakai autostart): app jalan, scheduler aktif,
	// tapi window langsung di-minimize supaya gak ganggu waktu login.
	startState := options.Normal
	for _, arg := range os.Args[1:] {
		if arg == "--minimized" {
			startState = options.Minimised
		}
	}

	err := wails.Run(&options.App{
		Title:            "Griyagit",
		Width:            1200,
		Height:           800,
		WindowStartState: startState,
		// Cuma boleh satu instance: kalau app dibuka lagi (Whisker/terminal) saat
		// sudah jalan di background, window yang ada dimunculkan, bukan bikin
		// proses baru. Mencegah dua scheduler berebut repo yang sama.
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId: "dev.griyagit.app",
			OnSecondInstanceLaunch: func(_ options.SecondInstanceData) {
				app.showWindow()
			},
		},
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 18, G: 18, B: 24, A: 1},
		OnStartup:        app.startup,
		OnShutdown:       app.shutdown,
		// Tombol close (🔴) cuma menyembunyikan window; proses dan scheduler
		// auto-backup tetap jalan. Keluar total lewat ikon system tray (App.Quit).
		OnBeforeClose: app.beforeClose,
		Bind: []interface{}{
			app,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}

//go:build linux

package main

import (
	_ "embed"

	"fyne.io/systray"
)

//go:embed build/appicon.png
var trayIcon []byte

// startTray memasang ikon di system tray (StatusNotifierItem lewat D-Bus,
// tanpa GTK jadi tidak bentrok dengan WebKitGTK milik Wails). Klik kiri
// memunculkan window; klik kanan membuka menu. Mengembalikan fungsi untuk
// mencabut ikon saat app berhenti.
func (a *App) startTray() func() {
	start, end := systray.RunWithExternalLoop(func() {
		systray.SetIcon(trayIcon)
		systray.SetTitle("Griyagit")
		systray.SetTooltip("Griyagit — auto-backup berjalan di background")
		systray.SetOnTapped(a.showWindow)

		show := systray.AddMenuItem("Tampilkan Griyagit", "Buka window")
		systray.AddSeparator()
		quit := systray.AddMenuItem("Keluar (hentikan auto-backup)", "Tutup app dan scheduler")

		go func() {
			for {
				select {
				case <-show.ClickedCh:
					a.showWindow()
				case <-quit.ClickedCh:
					a.Quit()
					return
				}
			}
		}()
	}, func() {})
	start()
	return end
}

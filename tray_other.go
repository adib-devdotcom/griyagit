//go:build !linux

package main

// startTray: tray hanya diimplementasi untuk Linux. Di OS lain tidak ada ikon
// tray, jadi tidak ada yang perlu dicabut saat shutdown.
func (a *App) startTray() func() { return nil }

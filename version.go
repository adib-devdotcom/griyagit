package main

import (
	"os"
	"time"
)

// Diisi lewat -ldflags saat build (lihat build/docker/entrypoint.sh).
// Tanpa ldflags (go run / wails dev) nilainya tetap default di bawah.
var (
	Version   = "dev"
	BuildTime = ""    // RFC3339 UTC, waktu build dijalankan
	Commit    = ""    // git short hash, akhiran "+" kalau ada perubahan belum di-commit
	Channel   = "dev" // "dev" = build lokal (badge tampil), "release" = build rilis (badge sembunyi)
)

// BuildInfo dipakai frontend untuk badge versi/last build.
type BuildInfo struct {
	Version   string `json:"version"`
	BuildTime string `json:"buildTime"`
	Commit    string `json:"commit"`
	Channel   string `json:"channel"`
	ShowBadge bool   `json:"showBadge"`
}

// GetBuildInfo mengembalikan versi dan waktu build binary yang sedang jalan.
// Kalau BuildTime kosong (tidak dibuild lewat script), dipakai waktu modifikasi
// file binary sebagai perkiraan terbaik.
func (a *App) GetBuildInfo() BuildInfo {
	bt := BuildTime
	if bt == "" {
		if exe, err := os.Executable(); err == nil {
			if st, err := os.Stat(exe); err == nil {
				bt = st.ModTime().UTC().Format(time.RFC3339)
			}
		}
	}
	return BuildInfo{
		Version:   Version,
		BuildTime: bt,
		Commit:    Commit,
		Channel:   Channel,
		ShowBadge: Channel != "release",
	}
}

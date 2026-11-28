package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"griyagit/internal/backup"
	"griyagit/internal/config"
	"griyagit/internal/git"
	"griyagit/internal/scanner"
)

// App struct — semua method exported di sini otomatis bisa dipanggil
// dari frontend lewat window.go.main.App.<Nama>(...)
type App struct {
	ctx       context.Context
	cfg       config.Config
	scheduler *backup.Scheduler
}

func NewApp() *App {
	cfg, _ := config.Load()
	return &App{cfg: cfg}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	// Scheduler auto-backup: jalan di background, cek tiap menit repo mana
	// yang "due" (berdasarkan jadwal per-repo), lalu panggil BackupNow asli.
	a.scheduler = backup.New(a.runScheduledBackup, a.listScannedRepoPaths)
	a.scheduler.UpdateConfig(a.cfg)
	a.scheduler.Start()
}

func (a *App) shutdown(ctx context.Context) {
	if a.scheduler != nil {
		a.scheduler.Stop()
	}
}

// listScannedRepoPaths dipanggil scheduler tiap tick untuk tahu repo mana
// saja yang ada (hasil scan ulang scanPaths yang dikonfigurasi).
func (a *App) listScannedRepoPaths() []string {
	paths, err := scanner.Scan(a.cfg.ScanPaths)
	if err != nil {
		return nil
	}
	return paths
}

// runScheduledBackup dipanggil scheduler saat sebuah repo "due" untuk
// auto-backup. Hasilnya di-emit ke frontend lewat event, bukan return value,
// karena ini jalan di goroutine background tanpa caller langsung dari UI.
func (a *App) runScheduledBackup(path string) {
	res, err := a.BackupNow(path)
	if err != nil {
		res.Message = err.Error()
	}
	if a.ctx != nil {
		wailsruntime.EventsEmit(a.ctx, "backup:auto-completed", map[string]interface{}{
			"path":   path,
			"result": res,
		})
	}
}

// ScanRepos scan semua scanPaths yang dikonfigurasi, lalu kembalikan
// status tiap repo yang ditemukan.
func (a *App) ScanRepos() ([]git.Status, error) {
	paths, err := scanner.Scan(a.cfg.ScanPaths)
	if err != nil {
		return nil, err
	}
	statuses := make([]git.Status, 0, len(paths))
	for _, p := range paths {
		statuses = append(statuses, git.GetStatus(p))
	}
	return statuses, nil
}

// GetRepoStatus refresh status satu repo saja (dipakai saat buka Repo Detail window).
func (a *App) GetRepoStatus(path string) git.Status {
	return git.GetStatus(path)
}

// GetRecentCommits balikin N commit terakhir repo (dipakai di Repo Detail window).
func (a *App) GetRecentCommits(path string, limit int) ([]git.CommitInfo, error) {
	return git.ListRecentCommits(path, limit)
}

// GetConfig balikin seluruh config aplikasi (scan paths, defaults, per-repo).
func (a *App) GetConfig() config.Config {
	return a.cfg
}

// SaveConfig simpan config baru ke disk dan ke memory.
func (a *App) SaveConfig(cfg config.Config) error {
	a.cfg = cfg
	if a.scheduler != nil {
		a.scheduler.UpdateConfig(cfg) // jadwal baru langsung dipakai, tanpa perlu restart app
	}
	return config.Save(cfg)
}

// BackupResult dibalikin ke frontend supaya UI bisa tampilkan status/history
// tanpa harus parsing string bebas.
type BackupResult struct {
	OK             bool   `json:"ok"`
	Skipped        bool   `json:"skipped"`
	Conflict       bool   `json:"conflict"`
	ConflictBranch string `json:"conflictBranch,omitempty"`
	Message        string `json:"message"`
	Timestamp      string `json:"timestamp"`
}

// BackupNow jalankan backup manual untuk satu repo: pull -> commit+push,
// fallback ke branch baru kalau push ke branch aktif gagal (conflict).
func (a *App) BackupNow(path string) (BackupResult, error) {
	now := time.Now().Format("2006-01-02 15:04")
	rc, ok := a.cfg.Repos[path]
	bc := a.cfg.Defaults
	if ok {
		bc = rc.Backup
	}

	if out, err := git.Pull(path); err != nil {
		// Pull gagal — biasanya karena merge conflict beneran (baris yang sama
		// diubah di dua sisi), atau working tree lokal menghalangi merge.
		// Jangan coba resolve otomatis: abort merge yang mungkin lagi jalan
		// (no-op kalau memang gak ada merge in progress), commit kerjaan lokal
		// yang ada, lalu push ke branch backup baru biar gak ada yang hilang.
		// User tetap harus merge manual nanti buat nyatuin sama remote.
		git.AbortMerge(path)

		status := git.GetStatus(path)
		msg := formatTemplate(bc.CommitTemplate, status.Branch)
		if _, cerr := git.CommitLocal(path, msg); cerr != nil {
			return BackupResult{OK: false, Message: out + " / commit lokal gagal: " + cerr.Error(), Timestamp: now},
				fmt.Errorf("git pull gagal (conflict) dan commit lokal juga gagal: %w", cerr)
		}

		newBranch := fmt.Sprintf("%s/%s", bc.ConflictPrefix, time.Now().Format("2006-01-02-1504"))
		if _, perr := git.PushToNewBranch(path, bc.Remote, newBranch); perr != nil {
			return BackupResult{OK: false, Message: out + " / push ke branch baru gagal: " + perr.Error(), Timestamp: now},
				fmt.Errorf("git pull gagal (conflict), push ke branch baru juga gagal: %w", perr)
		}

		return BackupResult{
			OK: true, Conflict: true, ConflictBranch: newBranch,
			Message: fmt.Sprintf("Pull conflict → kerjaan lokal diamankan ke branch baru %q (perlu merge manual)", newBranch),
			Timestamp: now,
		}, nil
	}

	status := git.GetStatus(path)
	if bc.SkipIfClean && !status.Dirty {
		return BackupResult{OK: true, Skipped: true, Message: "Clean, skip backup", Timestamp: now}, nil
	}

	msg := formatTemplate(bc.CommitTemplate, status.Branch)
	branch := status.Branch
	if bc.BranchMode == "fixed" && bc.FixedBranch != "" {
		branch = bc.FixedBranch
	}

	out, err := git.CommitAndPush(path, msg, bc.Remote, branch)
	if err != nil {
		// push gagal -> kemungkinan conflict, push ke branch backup baru
		newBranch := fmt.Sprintf("%s/%s", bc.ConflictPrefix, time.Now().Format("2006-01-02-1504"))
		_, err2 := git.PushToNewBranch(path, bc.Remote, newBranch)
		if err2 != nil {
			return BackupResult{OK: false, Message: out + " / " + err2.Error(), Timestamp: now},
				fmt.Errorf("conflict, push ke branch baru juga gagal: %w", err2)
		}
		return BackupResult{
			OK: true, Conflict: true, ConflictBranch: newBranch,
			Message: fmt.Sprintf("Conflict → pushed ke branch baru %q", newBranch), Timestamp: now,
		}, nil
	}

	return BackupResult{OK: true, Message: "Pushed to " + bc.Remote + "/" + branch, Timestamp: now}, nil
}

func formatTemplate(tmpl, branch string) string {
	out := strings.ReplaceAll(tmpl, "{timestamp}", time.Now().Format("2006-01-02 15:04:05"))
	out = strings.ReplaceAll(out, "{branch}", branch)
	return out
}

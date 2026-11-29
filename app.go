package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"griyagit/internal/backup"
	"griyagit/internal/config"
	"griyagit/internal/git"
	"griyagit/internal/github"
	"griyagit/internal/scanner"
)

// App struct — semua method exported di sini otomatis bisa dipanggil
// dari frontend lewat window.go.main.App.<Nama>(...)
type App struct {
	ctx       context.Context
	cfg       config.Config
	scheduler *backup.Scheduler
	history   *backup.History
	quitting  atomic.Bool // true saat user memilih keluar total (bukan sekadar close window)
	trayEnd   func()      // mencabut ikon tray saat shutdown (nil kalau tray tidak aktif)
}

func NewApp() *App {
	cfg, _ := config.Load()
	return &App{cfg: cfg, history: backup.NewHistory(backup.DefaultHistoryPath())}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	// Scheduler auto-backup: jalan di background, cek tiap menit repo mana
	// yang "due" (berdasarkan jadwal per-repo), lalu panggil BackupNow asli.
	a.scheduler = backup.New(a.runScheduledBackup, a.listScannedRepoPaths)
	a.scheduler.UpdateConfig(a.cfg)
	a.scheduler.Start()

	// Ikon tray: satu-satunya cara memunculkan window lagi / keluar total
	// setelah window ditutup (selain membuka app dari launcher).
	a.trayEnd = a.startTray()
}

func (a *App) shutdown(ctx context.Context) {
	if a.trayEnd != nil {
		a.trayEnd()
	}
	if a.scheduler != nil {
		a.scheduler.Stop()
	}
}

// showWindow memunculkan window yang sedang di-minimize/tersembunyi. Dipanggil
// saat user membuka app lagi padahal instance-nya sudah jalan (single instance).
func (a *App) showWindow() {
	if a.ctx == nil {
		return
	}
	wailsruntime.WindowUnminimise(a.ctx)
	wailsruntime.WindowShow(a.ctx)
}

// beforeClose dipanggil Wails saat user menekan tombol close window.
// Return true = batalkan penutupan. Window disembunyikan saja supaya scheduler
// auto-backup tetap jalan; keluar total hanya lewat Quit().
func (a *App) beforeClose(ctx context.Context) (prevent bool) {
	if a.quitting.Load() {
		return false
	}
	wailsruntime.WindowHide(ctx)
	return true
}

// Quit menutup app sepenuhnya (scheduler ikut berhenti). Dipanggil menu tray "Keluar".
func (a *App) Quit() {
	a.quitting.Store(true)
	if a.ctx != nil {
		wailsruntime.Quit(a.ctx)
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
	res, err := a.runBackup(path)
	if err != nil {
		res.Message = err.Error()
	}
	a.recordHistory(path, "auto", res)
	if a.ctx != nil {
		wailsruntime.EventsEmit(a.ctx, "backup:auto-completed", map[string]interface{}{
			"path":   path,
			"result": res,
		})
	}
}

// ScanResult dipakai tree view: repo beserta statusnya, dan folder yang belum
// punya git (bukan repo, tidak ada repo di dalamnya), path absolut.
type ScanResult struct {
	Repos   []git.Status `json:"repos"`
	Folders []string     `json:"folders"`
}

// ScanAll scan semua scanPaths yang dikonfigurasi dalam satu kali penyusuran,
// lalu kembalikan status tiap repo dan daftar folder yang belum punya git.
func (a *App) ScanAll() (ScanResult, error) {
	res, err := scanner.ScanAll(a.cfg.ScanPaths)
	if err != nil {
		return ScanResult{}, err
	}
	statuses := make([]git.Status, 0, len(res.Repos))
	for _, p := range res.Repos {
		statuses = append(statuses, git.GetStatus(p))
	}
	folders := res.Folders
	if folders == nil {
		folders = []string{} // JSON [] bukan null
	}
	return ScanResult{Repos: statuses, Folders: folders}, nil
}

// ScanRepos scan semua scanPaths yang dikonfigurasi, lalu kembalikan
// status tiap repo yang ditemukan.
func (a *App) ScanRepos() ([]git.Status, error) {
	res, err := a.ScanAll()
	if err != nil {
		return nil, err
	}
	return res.Repos, nil
}

// GetNewRepoDefaults: isian awal form "Buat repo" (nilai terakhir yang dipakai,
// atau bawaan kalau belum pernah).
func (a *App) GetNewRepoDefaults() config.NewRepoDefaults {
	return resolveNewRepoDefaults(a.cfg)
}

// SuggestRepoName: nama repo bawaan dari nama folder (spasi dll jadi "-").
func (a *App) SuggestRepoName(folder string) string {
	return github.SanitizeName(folder)
}

// GetGitHubOwners: akun GitHub yang sedang login di `gh` + organisasinya,
// untuk pilihan pemilik repo baru.
func (a *App) GetGitHubOwners() (github.Owners, error) {
	return github.GetOwners()
}

// PreviewNewRepo menghitung isi commit pertama dan menandai file berisiko
// (.env, kunci, node_modules, file >50 MB). Folder tidak diubah sama sekali.
func (a *App) PreviewNewRepo(path string, addGitignore bool) (git.UntrackedPreview, error) {
	path = filepath.Clean(path)
	if !pathUnderAny(path, a.cfg.ScanPaths) {
		return git.UntrackedPreview{}, fmt.Errorf("folder di luar scan paths: %s", path)
	}
	extra := ""
	if addGitignore {
		// Kalau folder sudah punya .gitignore, itu yang dipakai; tidak ditimpa.
		if _, err := os.Lstat(filepath.Join(path, ".gitignore")); err != nil {
			extra = git.StandardGitignore
		}
	}
	return git.PreviewUntracked(path, extra)
}

// CreateRepoFromFolder mengubah folder tanpa git menjadi repo: git init, commit
// pertama, lalu (provider "github") buat repo lewat `gh`, atau (provider
// "remote") pakai URL remote yang sudah ada, pasang remote, lalu push. Kalau
// berhasil, isian form disimpan sebagai default untuk repo berikutnya.
func (a *App) CreateRepoFromFolder(req CreateRepoRequest) (CreateRepoResult, error) {
	req.Path = filepath.Clean(req.Path)
	if !pathUnderAny(req.Path, a.cfg.ScanPaths) {
		return CreateRepoResult{}, fmt.Errorf("folder di luar scan paths: %s", req.Path)
	}
	res, err := createRepoFromFolder(req, githubDeps)
	if err != nil {
		return res, err
	}
	provider := req.Provider
	if provider == "" {
		provider = providerGitHub
	}
	a.cfg.NewRepo = &config.NewRepoDefaults{
		Provider:      provider,
		Owner:         req.Owner,
		Public:        !req.Private,
		Protocol:      req.Protocol,
		Branch:        req.Branch,
		CommitMessage: req.CommitMessage,
		AddGitignore:  req.AddGitignore,
	}
	if err := config.Save(a.cfg); err != nil {
		// Repo sudah jadi; gagal menyimpan default bukan alasan menggagalkan semuanya.
		res.Warning = strings.TrimSpace(res.Warning + " (default form gagal disimpan: " + err.Error() + ")")
	}
	return res, nil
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

// BackupNow jalankan backup manual dari UI dan mencatatnya ke history ("manual").
func (a *App) BackupNow(path string) (BackupResult, error) {
	res, err := a.runBackup(path)
	rec := res
	if err != nil {
		rec.Message = err.Error()
	}
	a.recordHistory(path, "manual", rec)
	return res, err
}

// recordHistory menyimpan hasil backup ke history persisten.
func (a *App) recordHistory(path, source string, res BackupResult) {
	if a.history == nil {
		return
	}
	a.history.Append(backup.HistoryEntry{
		Path:           path,
		Name:           filepath.Base(path),
		Source:         source,
		OK:             res.OK,
		Skipped:        res.Skipped,
		Conflict:       res.Conflict,
		ConflictBranch: res.ConflictBranch,
		Message:        res.Message,
	})
}

// GetBackupHistory: satu halaman history backup, terbaru dulu.
// source: "" (semua) | "auto" | "manual"; repoPath "" = semua repo.
func (a *App) GetBackupHistory(offset, limit int, source, repoPath string) backup.HistoryPage {
	if a.history == nil {
		return backup.HistoryPage{Entries: []backup.HistoryEntry{}}
	}
	return a.history.List(offset, limit, source, repoPath)
}

// NextRunResult dibaca UI untuk teks "Next run" di tab Schedule.
type NextRunResult struct {
	Next    string `json:"next"` // RFC3339; kosong kalau tidak berlaku
	Last    string `json:"last"` // auto-backup terakhir (RFC3339), kosong kalau belum pernah
	Due     bool   `json:"due"`  // sudah jatuh tempo, jalan di pengecekan scheduler berikutnya
	Enabled bool   `json:"enabled"`
}

// GetNextRun menghitung jadwal auto-backup berikutnya dari nilai form
// (boleh belum disimpan), dengan aturan yang sama seperti scheduler.
func (a *App) GetNextRun(path string, enabled bool, schedType string, intervalHours int, fixedTime string) NextRunResult {
	res := NextRunResult{Enabled: enabled}
	if a.scheduler == nil || !enabled {
		return res
	}
	info := a.scheduler.NextRun(path, config.BackupConfig{
		ScheduleType: schedType, IntervalHours: intervalHours, FixedTime: fixedTime,
	}, time.Now())
	res.Next = info.Next.Format(time.RFC3339)
	res.Due = info.Due
	if info.HasLast {
		res.Last = info.Last.Format(time.RFC3339)
	}
	return res
}

// --- Read-only: dipakai tombol Branches / Log / Diff di Repo Detail window ---

func (a *App) GetBranches(path string) ([]git.BranchInfo, error) {
	return git.ListBranches(path)
}

func (a *App) GetCommitPage(path string, skip, limit int) (git.CommitPage, error) {
	return git.ListCommits(path, skip, limit)
}

func (a *App) GetChangedFiles(path string) (git.ChangedFiles, error) {
	return git.ListChangedFiles(path)
}

func (a *App) GetFileDiff(path, file string, staged bool) (git.FileDiff, error) {
	return git.GetFileDiff(path, file, staged)
}

// runBackup: pull -> commit+push, fallback ke branch baru kalau push ke
// branch aktif gagal (conflict). Dipanggil lewat BackupNow / scheduler.
func (a *App) runBackup(path string) (BackupResult, error) {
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

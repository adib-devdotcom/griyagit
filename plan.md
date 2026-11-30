# Griyagit — Project Plan

> *Griyagit = Griya (rumah/tempat tinggal, Jawa) + Git — "rumah" untuk semua repository kamu.*

## Overview
GUI desktop app untuk manage & auto-backup git repositories lokal.
Scan filesystem untuk temukan semua repo, tampilkan statusnya, dan auto backup
(commit + push) ke remote — per repo bisa di-enable/disable dengan jadwal sendiri.

---

## UI Architecture (Wireframe — sudah diimplementasi)

### Layout
- **Desktop area** (atas dock): menampilkan page aktif
- **Dock bawah**: icon-only (🏠 📁 ⚙️), klik ganti page biasa — BUKAN buka window
- **Window layer**: overlay di atas page, hanya muncul saat buka repo/backup settings
- **Tidak ada navbar/menubar** — area atas bersih

### Window System (macOS-style)
- Klik repo → buka **jendela terpisah** per repo (bisa drag, resize, maximize, close)
- Bisa buka **banyak window sekaligus**, tiap repo window sendiri (cascade offset)
- Klik ⚙ Backup di repo window → **ganti view di window yang sama** (bukan window baru)
- Bar backup settings punya tombol **← Back** untuk kembali ke repo detail
- Kalau buka backup dari luar repo window → buka window standalone baru

### Title Bar Window
**Repo Detail window:**
- Tombol traffic light (close/min/max) + nama repo + branch pill + dirty/clean + ahead/behind
- Tombol `▶ Backup` dan `⚙` di kanan bar untuk quick action

**Backup Settings window:**
- Tombol traffic light + `← Back` + nama repo + tab switcher (Config / Schedule / History) + backup status badge

---

## Pages (via Dock)

### 1. Dashboard
- Stat cards: total repos, dirty, ahead of remote, backup on, conflicts
- Conflict quick-cards: warning banner kalau ada repo dengan backup conflict
- Tabel repo: nama, branch, status, ahead/behind, backup status, last commit

### 2. Repositories
- Toolbar: search + filter (All/Dirty/Backup On/Conflicts) + Rescan + **view switcher**
- **3 view mode:**
  - **☰ List** — tabel detail semua kolom (modified, staged, untracked, ahead, backup, last backup)
  - **⊞ Card** — grid kartu per repo; tiap kartu: nama, path, branch/status pills, mini stats grid (modified/staged/untracked/ahead), footer backup status. Hover glow, klik buka window
  - **⌥ Tree** — dikelompokkan per parent directory dengan `└─` connector; status + backup + commit hash per baris

### 3. Repo Detail (Window)
- Info: path, branch, status, modified/staged/untracked, ahead/behind, backup status
- Tombol di body: Branches, Log, Diff
- Tabel recent commits
- Conflict banner kalau backup conflict

### 4. Backup Settings (dalam window Repo Detail — tab-based)
- **Tab Config**: toggle enable, commit message template + preview, stage all, skip if clean, remote, branch mode, conflict prefix
- **Tab Schedule**: type (interval / fixed time), interval jam, preview next run
- **Tab History**: log tiap backup run (✓ / ⚠ / ✗) dengan timestamp dan keterangan

### 5. Settings (Page)
- Scan paths (multiple, bisa tambah/hapus)
- Backup defaults: schedule, commit message, skip if clean, conflict prefix
- Notifications: notify on success / failure
- Backup summary: stats ringkas

---

## Core Features

### Repository Scanner
- Scan direktori yang dikonfigurasi (multiple path)
- Exclude patterns: node_modules, .cache, vendor, dist, dll
- Manual trigger: tombol Rescan
- Scheduled scan: harian (default 09:00)

### Auto Backup (per repo)
**Flow:**
```
1. git pull (wajib)
2. Cek hasil:
   a. Clean / fast-forward → git add -A → git commit → git push ke branch aktif
   b. Conflict → git add -A → git commit → git push ke branch BARU
                 format: {prefix}/YYYY-MM-DD-HHmm  (default prefix: "backup")
                 tandai di UI: ⚠ conflict, needs manual check
```

**Config per repo:**
- Enable / disable
- Jadwal: interval (tiap X jam, 1–24) atau waktu tetap (HH:mm harian)
- Commit message template: `"auto-backup: {timestamp}"` — bisa pakai `{branch}`
- Stage all (`git add -A`) — toggle
- Skip if clean — toggle
- Remote: origin / upstream / custom
- Branch mode: active branch / fixed branch
- Conflict branch prefix: default `"backup"`

**Global defaults** (di-override per repo):
- Schedule: Every 6h
- Commit message: `"auto-backup: {timestamp}"`
- Skip if clean: true
- Conflict prefix: `"backup"`

### Backup Status
| Status | Arti |
|---|---|
| ✅ OK | Berhasil push ke branch aktif |
| ⚠ Conflict | Push ke branch backup baru, perlu cek manual |
| ❌ Failed | Error (network, auth, dll) |
| ⏸ Disabled | Auto backup dimatikan |
| 🕐 Pending | Belum pernah backup / menunggu jadwal |

---

## Tech Stack

### Wireframe (sekarang)
- Alpine.js (CDN) + vanilla CSS — single `index.html`
- Simulasi data statis

### App Sesungguhnya — **Wails v2 + Go** ✅
**Frontend:** HTML + CSS + Alpine.js (CDN) — langsung dari wireframe, hampir zero rework
**Backend:** Go via Wails v2

**Alasan pilih Wails + Go:**
- Build cache (`~/.cache/go/`) ~200–500MB, jauh lebih kecil dari Rust `target/` ~2–5GB
- Compile time cepat — Go terkenal compile speed-nya
- `os/exec` untuk git commands sangat straightforward
- Go toolchain ~500MB vs Rust toolchain ~1.5GB+
- Cross-compile mudah
- Frontend tetap HTML/CSS/Alpine — wireframe langsung bisa dipakai

**Struktur project:**
```
git-gui/
├── frontend/        # HTML/CSS/Alpine.js (dari wireframe)
│   └── index.html
├── main.go          # Wails entry point
├── app.go           # Backend methods (exposed ke frontend)
├── internal/
│   ├── scanner/     # Filesystem scanner, temukan git repos
│   ├── git/         # Git operations (status, pull, commit, push)
│   ├── backup/      # Backup scheduler & logic
│   └── config/      # Baca/tulis config (JSON)
└── wails.json

```

**IPC Frontend → Backend:**
```js
// Alpine.js memanggil Go function langsung
const repos = await window.go.main.App.ScanRepos()
await window.go.main.App.BackupNow(repoId)
```

**Backend perlu bisa:**
- Scan filesystem rekursif, temukan `.git` directories
- Jalankan git commands (`status`, `pull`, `add`, `commit`, `push`)
- Scheduler per-repo (interval / fixed time) via `time.Ticker`
- Baca/tulis config JSON per repo + global
- Desktop notification via `beeep` atau notifikasi OS

---

## Differentiator vs Existing Tools
| Fitur | git-autosync | autosync-git | Obsidian Git | RepoDeck (macOS) | **Griyagit** |
|---|---|---|---|---|---|
| Multi-repo scanner | ✅ | ✅ | ❌ | ✅ | ✅ |
| Per-repo on/off | ⚠️ | ⚠️ | ✅ | ✅ | ✅ |
| Pull sebelum push | ✅ | ✅ | ✅ | ? | ✅ |
| Conflict → branch baru | ❌ | ❌ | ❌ | ❌ | ✅ |
| GUI desktop | ❌ | ❌ | ⚠️ (Obsidian) | ✅ macOS only | ✅ Linux/cross |
| Auto scan filesystem | ❌ | ❌ | ❌ | ✅ | ✅ |
| Multi view (list/card/tree) | ❌ | ❌ | ❌ | ❌ | ✅ |

---

## Status & Roadmap

> Label **[REAL]** = kode produksi, sudah jalan di binary.
> Label **[DUMMY]** = masih simulasi/placeholder, belum terhubung ke hal asli.

### Phase 1 — Konsep & Wireframe ✅ DONE
- [x] 1.1 Diskusi konsep & fitur
- [x] 1.2 Riset tools serupa (git-autosync, autosync-git, RepoDeck, dll)
- [x] 1.3 Wireframe HTML — Alpine.js + vanilla CSS **[DUMMY — data statis]**
- [x] 1.4 UI: dock + page system + window system (draggable/resizable)
- [x] 1.5 UI: compact window title bar (info + quick actions)
- [x] 1.6 UI: backup settings in-window (← Back, tab: Config/Schedule/History)
- [x] 1.7 UI: Repos page — 3 view modes (list / card / tree)
- [x] 1.8 Pilih tech stack — **Wails v2 + Go**
- [x] 1.9 Rename proyek → **Griyagit**

### Phase 2 — Backend Core ✅ DONE (REAL, belum terhubung ke UI)
- [x] 2.1 Scaffold Wails v2 project (go.mod, main.go, app.go, wails.json)
- [x] 2.2 `internal/scanner` — scan filesystem cari folder `.git` **[REAL]**
- [x] 2.3 `internal/git` — status/pull/commit/push via `os/exec` **[REAL]**
- [x] 2.4 `internal/config` — baca/tulis config.json per-OS **[REAL]**
- [x] 2.5 `app.go` — expose `ScanRepos`, `GetRepoStatus`, `GetConfig`, `SaveConfig`, `BackupNow` ke frontend **[REAL]**
- [x] 2.6 `internal/backup` — scheduler jalan di background (interval/fixed time) **[REAL, v1.0.1]**
- [ ] 2.7 Desktop notification (sukses/gagal backup) via `beeep` atau native **[BELUM ADA]**

### Phase 3 — Build & Packaging ✅ DONE (Linux) · Windows/macOS → lihat TODO di README.md
- [x] 3.1 Dockerfile builder (Go + Wails CLI + webkit2gtk-4.1 + mingw-w64 + nsis) **[REAL, teruji]**
- [x] 3.2 docker-compose.yml (`docker compose run builder linux|windows|all`, default = `linux`) **[REAL, teruji]**
- [x] 3.3 Build Linux native + fix tag `webkit2_41` **[REAL — terbukti jalan, app kebuka di desktop]**
- [x] 3.4 Package `.deb` via nfpm **[REAL, terbukti valid: `dpkg-deb -I` sukses]**
- [x] 3.5 Build Windows cross-compile (mingw-w64) + NSIS installer **[REAL, PE32+ terverifikasi — tapi untuk sementara TIDAK di-maintain aktif, fokus Linux dulu]**
- [ ] 3.6 Build macOS — **dipindah ke TODO di README.md.** Tidak bisa cross-compile dari Docker/Linux (butuh macOS SDK asli). Rencana: GitHub Actions `macos-latest` runner.
- [ ] 3.7 GitHub Actions workflow (matrix Linux/Windows/macOS) — **dipindah ke TODO, belum dibuat**
- [ ] 3.8 Package `.rpm` (opsional, nfpm sudah bisa, tinggal tambah target)

### Phase 4 — Wiring Frontend ↔ Backend ✅ DONE (Linux)
- [x] 4.1 Ganti data dummy `ScanRepos()` di Alpine `app()` → panggil `window.go.main.App.ScanRepos()` **[REAL]**
- [x] 4.2 Repo Detail window → commits dari `GetRecentCommits(path)` real, bukan object statis **[REAL]**
- [x] 4.3 Backup Settings tab Config/Schedule → baca/tulis `GetConfig()`/`SaveConfig()` beneran **[REAL]**
- [x] 4.4 Tombol "Backup Now" → panggil `BackupNow(path)` asli, update status/history dari `BackupResult` **[REAL]**
- [x] 4.5 Settings page (tombol +/- scan paths) → memanggil `SaveConfig()` + rescan otomatis **[REAL, v1.0.1]**
- [ ] 4.6 Loading spinner di UI saat scan (state `loading`/`scanError` sudah ada di JS, tapi belum ada elemen UI yang nampilin) **[BELUM]**

### Phase 4.5 — Testing ✅ Integration test pertama (test repo, bukan repo asli)
- [x] 4.7 `app_test.go` — test pakai bare-repo + clone sementara (`t.TempDir()`), **tidak pernah menyentuh repo asli di komputer manapun**
  - Scanner nemu repo test ✅
  - Deteksi dirty (modified/staged/untracked) ✅
  - `ListRecentCommits` ✅
  - `BackupNow` clean push ✅, skip-if-clean ✅
  - Dokumentasi known-gap: pull conflict asli belum fallback ke branch baru (lihat 4.8)
- [x] 4.8 **Bug ditemukan & DIPERBAIKI** lewat testing: `internal/git.run()` pakai `strings.TrimSpace()` ke seluruh output `git status --porcelain`, yang menghapus spasi kolom status di **baris pertama** → file "modified belum di-stage" bisa salah kehitung sebagai "staged" kalau kebetulan jadi baris pertama di output. Fix: trim cuma trailing newline (`strings.TrimRight(out, "\r\n")`). Regression test: `TestGetStatus_DirtyDetection`.
- [x] 4.9 **Known gap (DIPERBAIKI di v1.0.1, fallback pull-conflict ke branch backup):** `BackupNow` cuma fallback ke branch backup baru kalau tahap **push** yang gagal. Kalau `git pull` sendiri gagal karena merge conflict asli (baris sama diubah di kedua sisi), backup langsung gagal total dengan error mentah — belum ada fallback. Perlu: deteksi conflict dari `git pull`, `git merge --abort`, lalu commit+push ke branch backup baru (sama seperti alur push-conflict).

### Phase 5 — Fitur Lanjutan 🚧 SEBAGIAN
- [x] 5.1 Scheduler per-repo jalan otomatis di background (bukan cuma manual klik) **[REAL, v1.0.1]**
- [x] 5.2 History backup tersimpan persisten (`backup_history.jsonl`, maks 5000 entri; dashboard + window log berpaginasi) **[REAL, v1.1.0]** — tab History di Backup Settings masih per sesi
- [ ] 5.3 Finalisasi commit message template syntax (`{branch}`, `{timestamp}` — sudah ada di kode, belum ada validasi/preview real-time dari backend)
- [ ] 5.4 Notifikasi desktop (sukses/gagal)
- [ ] 5.5 Auto-update app (opsional)


### Phase 6 — v1.1.0 ✅ DONE (Linux)
- [x] 6.1 Buat repo dari folder tanpa git — tujuan GitHub (`gh`) atau URL remote sendiri, pratinjau file berisiko, rollback kalau gagal **[REAL]**
- [x] 6.2 Jalan di background: close = hide, system tray (Linux), single instance, flag `--minimized` **[REAL]**
- [x] 6.3 Window detail repo: tab Branches / Log / Diff (read-only) **[REAL]**
- [x] 6.4 Tree view berfolder bersarang + scanner mengenali folder tanpa git dan git worktree/submodule **[REAL]**
- [x] 6.5 Pratinjau jadwal berikutnya di tab Schedule **[REAL]**
- [x] 6.6 Perintah git: timeout 3 menit, tanpa prompt interaktif, SSH batch mode **[REAL]**
- [x] 6.7 Badge versi/waktu build (channel `dev`; disembunyikan di build `release`) **[REAL]**
- [ ] 6.8 Autostart saat login (toggle di Settings → `~/.config/autostart/griyagit.desktop`) — direncanakan, belum dikerjakan
- [ ] 6.9 Notifikasi desktop sukses/gagal backup — flag sudah ada di config, belum ada implementasi

### Ringkasan Singkat
| Bagian | Status |
|---|---|
| UI/Wireframe | ✅ Selesai |
| Backend logic (scan, git, config) | ✅ **Real**, tested (test repo), 1 bug ditemukan+diperbaiki |
| Frontend ↔ Backend wiring | ✅ **Real** (Linux) — sisa: scan-paths settings & loading spinner |
| Build Linux (deb/rpm/Arch/AppImage) | ✅ **Real**, terbukti — v1.0.1 dan v1.1.0 |
| Build Windows (.exe/installer) | ⏸ Pernah berhasil, di-TODO-kan dulu (lihat README) |
| Build macOS | ⏸ TODO di README — perlu CI (GitHub Actions) |
| Scheduler otomatis | ✅ **Real** (v1.0.1) |
| Notifikasi desktop | ❌ Belum ada (hanya flag di config) |

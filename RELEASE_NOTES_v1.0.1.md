## Griyagit v1.0.1 (Linux)

GUI desktop untuk scan, pantau, dan auto-backup git repository lokal kamu — commit + push otomatis ke remote, per-repo bisa dikustom jadwalnya.

### Fitur di rilis ini
- **Scan repo nyata** — filesystem di-scan beneran (bukan data dummy), status tiap repo (dirty/clean, ahead/behind, commit terakhir) diambil langsung dari `git`.
- **Backup Now manual** — pull → commit → push sekali klik per repo.
- **Scheduler auto-backup** — jadwal per repo: interval (tiap N jam) atau waktu tetap (mis. tiap jam 03:00); jalan di background, update status live ke UI.
- **Settings page lengkap** — tambah/hapus folder scan path langsung ke-persist dan trigger rescan.
- **Fallback conflict aman** — kalau push ke branch aktif gagal (konflik), otomatis push ke branch backup baru. Kalau *pull*-nya sendiri yang conflict, merge yang nyangkut di-abort otomatis, kerjaan lokal di-commit, lalu diamankan ke branch backup baru — gak ada kerjaan yang hilang, tinggal merge manual belakangan.

### Known limitation
- Hanya tersedia untuk **Linux** (`.deb`, x86_64). Dukungan macOS dan Windows ada di roadmap — lihat `TODO` di README.

### Instalasi
```bash
sudo dpkg -i griyagit_1.0.1_amd64.deb
```

### Testing
Semua fitur backend diuji lewat test suite terisolasi (`go test ./...`, 12 test) yang selalu jalan di repo sementara (`t.TempDir()`) — tidak pernah menyentuh repo asli manapun.

# Griyagit

> *Griya (rumah/tempat tinggal, Jawa) + Git — "rumah" untuk semua repository kamu.*

GUI desktop untuk manage & auto-backup git repositories lokal. Scan filesystem,
tampilkan status tiap repo, dan auto backup (commit + push) ke remote — per
repo bisa di-enable/disable dengan jadwal sendiri.

Lihat [plan.md](./plan.md) untuk detail fitur, arsitektur, dan roadmap.

## Tech Stack

- **Backend:** Go via [Wails v2](https://wails.io)
- **Frontend:** HTML + CSS + Alpine.js

## Build

**Fokus development saat ini: Linux saja.** Build dilakukan lewat Docker
supaya environment konsisten dan tidak perlu install Go/Wails CLI/webkit2gtk
di host:

```bash
docker compose run --rm builder linux    # .deb — target utama
```

Hasil build ada di `dist/linux/`.

## TODO (belum dikerjakan, menyusul setelah Linux stabil)

- [ ] **Windows build** — cross-compile via mingw dari Docker (`docker compose
      run --rm builder windows`) sudah pernah berhasil di awal proyek, tapi
      untuk sementara tidak di-maintain aktif sampai Linux rilis duluan.
- [ ] **macOS build** — tidak bisa cross-compile dari Docker/Linux (butuh
      macOS SDK asli dari Xcode). Perlu GitHub Actions dengan runner
      `macos-latest`. Lihat plan.md Phase 3.6.

## Status

Lihat bagian **Status & Roadmap** di [plan.md](./plan.md).

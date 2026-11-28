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

Build dilakukan lewat Docker supaya environment konsisten dan tidak perlu
install Go/Wails CLI/webkit2gtk/mingw di host:

```bash
docker compose run --rm builder linux    # .deb
docker compose run --rm builder windows  # .exe + installer
docker compose run --rm builder all      # keduanya
```

Hasil build ada di `dist/`. macOS build belum didukung lewat Docker (lihat
plan.md Phase 3.6) — perlu GitHub Actions dengan runner `macos-latest`.

## Status

Lihat bagian **Status & Roadmap** di [plan.md](./plan.md).

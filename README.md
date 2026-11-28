# Griyagit

> *Griya (rumah/tempat tinggal, Jawa) + Git — "rumah" untuk semua repository kamu.*

GUI desktop untuk manage & auto-backup git repositories lokal. Scan filesystem,
tampilkan status tiap repo, dan auto backup (commit + push) ke remote — per
repo bisa di-enable/disable dengan jadwal sendiri.

Lihat [plan.md](./plan.md) untuk detail arsitektur dan roadmap.

## Fitur

### Fitur utama

- **Scan repository otomatis** — pilih satu atau beberapa folder, Griyagit
  mencari semua git repo di dalamnya dan menampilkannya dalam satu daftar.
- **Status tiap repo, langsung dari `git`** — dirty/clean, ahead/behind
  terhadap remote, dan commit terakhir; bukan data tiruan.
- **Backup Now** — pull → commit → push ke remote sekali klik per repo.
- **Auto-backup terjadwal** — tiap repo punya jadwal sendiri dan bisa
  di-enable/disable terpisah. Pilihannya interval (tiap N jam) atau waktu
  tetap (mis. tiap jam 03:00). Berjalan di background, dan status di UI
  ter-update live begitu backup selesai.
- **Aman saat konflik, kerjaan tidak hilang** — kalau push konflik, kerjaan
  di-push ke branch backup baru (`backup/<tanggal>-...`). Kalau *pull*-nya
  yang konflik, merge yang nyangkut di-abort, kerjaan lokal di-commit, lalu
  diamankan ke branch backup. Kamu tinggal merge manual kapan sempat.

### Fitur pendukung

- **Settings** — tambah/hapus folder scan path dan atur jadwal backup;
  perubahan langsung tersimpan ke config dan memicu rescan.
- **Konfigurasi persisten** — pengaturan tetap ada setelah app ditutup.
- **Paket Linux lengkap** — `.deb`, `.rpm`, Arch (`.pkg.tar.zst`), dan
  AppImage, lengkap dengan desktop entry dan ikon sehingga muncul di app
  launcher.
- **Dibuat dengan test** — 12 test otomatis (`go test ./...`) yang hanya
  berjalan di repo sementara (`t.TempDir()`), tidak pernah menyentuh repo
  aslimu.

## Instalasi (Linux x86_64)

Unduh dari [Releases](https://github.com/adib-devdotcom/griyagit/releases).

| Distro | File | Perintah |
|---|---|---|
| Debian, Ubuntu, Mint | `.deb` | `sudo apt install ./griyagit_<versi>_amd64.deb` |
| Fedora, RHEL, openSUSE | `.rpm` | `sudo dnf install ./griyagit-<versi>-1.x86_64.rpm` |
| Arch, Manjaro | `.pkg.tar.zst` | `sudo pacman -U griyagit-<versi>-1-x86_64.pkg.tar.zst` |
| Distro apa saja | `.AppImage` | `chmod +x griyagit-*.AppImage && ./griyagit-*.AppImage` |

Paket native butuh GTK 3 dan WebKitGTK 4.1 (otomatis diinstall package
manager). AppImage membawa WebKitGTK sendiri; baru diuji di Fedora bersih,
distro lain belum — kalau gagal jalan, tolong buka issue.

Verifikasi unduhan: `sha256sum -c SHA256SUMS.txt`.

## Tech Stack

- **Backend:** Go via [Wails v2](https://wails.io)
- **Frontend:** HTML + CSS + Alpine.js

## Build

**Fokus development saat ini: Linux saja.** Build dilakukan lewat Docker
supaya environment konsisten dan tidak perlu install Go/Wails CLI/webkit2gtk
di host:

```bash
docker compose run --rm builder linux    # deb + rpm + arch + AppImage
```

Hasil build ada di `dist/linux/`. Catatan: Docker membuat file milik root,
jadi setelah build jalankan `chown` ke user kamu.

## TODO

### UI

- [ ] **Redesain UI ala "liquid glass"** — bukan cuma tampilan di dalam
      halaman web, tapi **seluruh window** semi-transparan sehingga isi
      desktop di belakangnya tembus/ter-blur, seperti di macOS. Target:
      Windows dan Linux (macOS menyusul). Catatan teknis yang perlu
      diriset:
  - *Windows:* Wails v2 mendukung backdrop material (Mica/Acrylic) lewat
    opsi window; butuh Windows 11 untuk hasil terbaik.
  - *Linux:* transparansi window butuh opsi translucent di Wails + compositor
    yang aktif. **Blur di belakang window bukan fitur GTK/WebKit**, jadi
    hasilnya tergantung compositor (mis. KDE/KWin bisa blur, GNOME tidak
    tanpa ekstensi). Perlu dirancang fallback: kalau blur tidak tersedia,
    pakai transparansi biasa atau background solid yang tetap enak dilihat.
  - Perlu window frameless/custom title bar supaya efek kaca konsisten.
  - Kontras teks harus tetap terbaca di atas wallpaper terang maupun gelap.
- [ ] **Loading spinner** saat scan repo.

### Platform & distribusi

- [ ] **Build otomatis via GitHub Actions** — bangun semua paket Linux tiap
      tag dan attach otomatis ke Release.
- [ ] **Windows build** — cross-compile via mingw dari Docker (`docker compose
      run --rm builder windows`) sudah pernah berhasil di awal proyek, tapi
      untuk sementara tidak di-maintain aktif.
- [ ] **macOS build** — tidak bisa cross-compile dari Docker/Linux (butuh
      macOS SDK asli dari Xcode). Perlu GitHub Actions dengan runner
      `macos-latest`. Lihat plan.md Phase 3.6.
- [ ] **Uji AppImage & paket native** di lebih banyak distro (Arch, openSUSE,
      Ubuntu LTS).

## Lisensi

[MIT](./LICENSE) © 2026 Muslikhul Adib. Bebas dipakai, diubah, dan
didistribusikan; kontribusi dan issue sangat disambut.

## Status

Lihat bagian **Status & Roadmap** di [plan.md](./plan.md).

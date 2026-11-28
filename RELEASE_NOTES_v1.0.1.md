## Griyagit v1.0.1

A desktop GUI to scan, monitor, and auto-backup your local git repositories: automatic commit + push to your remote, with a configurable schedule per repo.

### Highlights
- **Real repo scanning**: scans your filesystem and reads each repo's status straight from `git` (dirty/clean, ahead/behind, last commit).
- **Manual "Backup Now"**: pull, commit, and push in one click per repo.
- **Auto-backup scheduler**: per-repo schedule, either an interval (every N hours) or a fixed time (e.g. daily at 03:00). Runs in the background and updates the UI live.
- **Settings page**: add or remove scan paths; changes persist to config and trigger a rescan.
- **Safe conflict fallback**: if the push conflicts, your work is pushed to a new `backup/...` branch. If the pull itself conflicts, the stuck merge is aborted, local work is committed, and everything is pushed to a backup branch. Nothing is lost; merge manually when convenient.

### Downloads (Linux x86_64)

| Distro family | File | Install |
|---|---|---|
| Debian, Ubuntu, Mint | `griyagit_1.0.1_amd64.deb` | `sudo apt install ./griyagit_1.0.1_amd64.deb` |
| Fedora, RHEL, openSUSE | `griyagit-1.0.1-1.x86_64.rpm` | `sudo dnf install ./griyagit-1.0.1-1.x86_64.rpm` |
| Arch, Manjaro, EndeavourOS | `griyagit-1.0.1-1-x86_64.pkg.tar.zst` | `sudo pacman -U griyagit-1.0.1-1-x86_64.pkg.tar.zst` |
| Any distro (portable) | `griyagit-1.0.1-x86_64.AppImage` | `chmod +x griyagit-1.0.1-x86_64.AppImage && ./griyagit-1.0.1-x86_64.AppImage` |

The native packages depend on GTK 3 and WebKitGTK 4.1 (installed automatically by your package manager). The AppImage bundles WebKitGTK, so it needs no extra dependencies beyond a standard desktop (GTK stack, fontconfig, X11/Wayland).

Verify downloads with `sha256sum -c SHA256SUMS.txt`.

### Notes
- Linux only for now. macOS and Windows builds are on the roadmap (see the README TODO).
- The `.deb`, `.rpm`, and Arch packages also install a desktop entry and icon, so Griyagit shows up in your app launcher.
- The AppImage was smoke-tested on a clean Fedora environment with no WebKitGTK installed. Other distros are untested, so please open an issue if it fails to launch.

### Testing
Backend features are covered by an isolated test suite (`go test ./...`, 12 tests) that only runs against temporary repositories and never touches real ones.

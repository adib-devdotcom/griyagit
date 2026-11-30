## Griyagit v1.1.0

A desktop GUI to scan, monitor, and auto-backup your local git repositories: automatic commit + push to your remote, with a configurable schedule per repo.

This release adds creating repos straight from the app, keeps backups running in the background, and fills in the repo detail window.

### What's new
- **Create a repo from any folder.** Folders without git now show up in the tree view. Hover one and click **＋ Buat repo**. Pick the destination:
  - **GitHub**: created through the GitHub CLI (`gh`). Choose owner or organization, name, visibility (private by default), and SSH or HTTPS.
  - **Your own remote URL**: works with GitLab, Bitbucket, Gitea, or any git server. Create an empty repo there first, paste the URL, and Griyagit does the rest.
  - Either way it runs `git init`, makes the first commit, adds the remote, and pushes. Your last choices are remembered for the next folder.
- **Safety checks before anything is pushed.** The form shows how many files will be committed and flags `.env` files, keys (`.pem`, `id_rsa`, ...), `node_modules`, and files over 50 MB; you must confirm before continuing. The standard `.gitignore` is optional and never overwrites yours. A custom remote is checked to be reachable and empty before your folder is touched. If init, commit, or repo creation fails, the changes are rolled back. URLs with a password or token inside are rejected.
- **Keeps running in the background.** Closing the window now hides it, so scheduled auto-backups keep going. On Linux there is a system tray icon to show the window or quit. Only one instance runs at a time: opening Griyagit again brings the existing window back. `griyagit --minimized` starts it hidden.
- **Backup history that survives restarts.** The dashboard shows the last 10 auto-backups, and "Lihat semua" opens a paginated log you can filter by Auto, Manual, or All. Stored in `~/.config/griyagit/backup_history.jsonl` (latest 5000 entries).
- **Repo detail window: Branches, Log, and Diff.** Local and remote branches with ahead/behind, full commit log (loads 50 at a time), and staged, unstaged, and untracked changes with per-file diffs. All read-only.
- **Tree view with real folders.** Nested folders with collapse/expand, a repo count per folder, and folders open automatically when you search or filter.
- **Next run preview** on the Schedule tab.
- **Sturdier git calls.** Every git command now has a 3-minute timeout and never waits for a password prompt, so a dropped connection or a missing credential can't freeze the UI. SSH runs in batch mode with a 15-second connect timeout.

### Downloads (Linux x86_64)

| Distro family | File | Install |
|---|---|---|
| Debian, Ubuntu, Mint | `griyagit_1.1.0_amd64.deb` | `sudo apt install ./griyagit_1.1.0_amd64.deb` |
| Fedora, RHEL, openSUSE | `griyagit-1.1.0-1.x86_64.rpm` | `sudo dnf install ./griyagit-1.1.0-1.x86_64.rpm` |
| Arch, Manjaro, EndeavourOS | `griyagit-1.1.0-1-x86_64.pkg.tar.zst` | `sudo pacman -U griyagit-1.1.0-1-x86_64.pkg.tar.zst` |
| Any distro (portable) | `griyagit-1.1.0-x86_64.AppImage` | `chmod +x griyagit-1.1.0-x86_64.AppImage && ./griyagit-1.1.0-x86_64.AppImage` |

The native packages depend on GTK 3 and WebKitGTK 4.1 (installed automatically by your package manager). The AppImage bundles WebKitGTK, so it needs no extra dependencies beyond a standard desktop (GTK stack, fontconfig, X11/Wayland, and the Mesa/GPU libraries every desktop already has).

Verify downloads with `sha256sum -c SHA256SUMS.txt`.

### Upgrading from 1.0.1
Install the new package over the old one. Your existing `config.json` keeps working; the history file is created on first run.

### Notes
- Linux only for now. macOS and Windows builds are on the roadmap (see the README TODO).
- Creating a GitHub repo needs the [GitHub CLI](https://cli.github.com) installed and logged in (`gh auth login`). Griyagit never stores or asks for a token. The custom-remote option needs nothing extra.
- The tray icon needs a panel that supports StatusNotifierItem (KDE Plasma does; GNOME needs the AppIndicator extension). Without a tray, closing the window just hides it: open Griyagit again to bring it back, and quit with `pkill griyagit`.
- Griyagit does not register itself to start at login yet; `--minimized` is there so you can add it to your desktop's autostart yourself.
- The History tab inside a repo's Backup Settings still shows the current session only; the dashboard log is the persistent one.
- The AppImage was smoke-tested for this release in a clean Fedora container with no WebKitGTK installed (headless, under Xvfb): it starts and keeps running. It needs `libGLESv2`, which any desktop with Mesa or GPU drivers already has; without it WebKit aborts at startup. Other distros are untested, so please open an issue if it fails to launch.

### Testing
56 automated tests (`go test ./...`, up from 12) that only run against temporary repositories and never touch real ones. The create-repo and push flows are tested with local bare repositories standing in for GitHub and for custom remotes.

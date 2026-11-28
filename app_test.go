package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"griyagit/internal/config"
	"griyagit/internal/git"
	"griyagit/internal/scanner"
)

// Semua test di file ini SELALU jalan di direktori sementara (t.TempDir()),
// jadi tidak pernah menyentuh repo asli di komputer manapun.

func runGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v gagal di %s: %v\n%s", args, dir, err, out)
	}
	return string(out)
}

// setupTestRepo bikin bare "remote" + 1 clone kerja, dengan 1 initial commit
// yang sudah di-push. Dipakai sebagai pengganti repo asli untuk testing.
func setupTestRepo(t *testing.T) (remote, work string) {
	t.Helper()
	base := t.TempDir()
	remote = filepath.Join(base, "remote.git")
	work = filepath.Join(base, "work")

	runGit(t, base, "init", "--bare", "-b", "main", remote)
	runGit(t, base, "clone", remote, work)
	runGit(t, work, "config", "user.email", "test@griyagit.local")
	runGit(t, work, "config", "user.name", "Griyagit Test")

	if err := os.WriteFile(filepath.Join(work, "README.md"), []byte("# test repo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, work, "add", "-A")
	runGit(t, work, "commit", "-m", "initial commit")
	runGit(t, work, "push", "-u", "origin", "main")

	return remote, work
}

func TestScanner_FindsTestRepoOnly(t *testing.T) {
	_, work := setupTestRepo(t)
	base := filepath.Dir(work)

	paths, err := scanner.Scan([]string{base})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, p := range paths {
		if p == work {
			found = true
		}
	}
	if !found {
		t.Fatalf("scanner tidak menemukan repo test di %s — hasil scan: %v", work, paths)
	}
}

func TestGetStatus_DirtyDetection(t *testing.T) {
	_, work := setupTestRepo(t)

	os.WriteFile(filepath.Join(work, "README.md"), []byte("# test repo\n\nupdated\n"), 0o644)
	os.WriteFile(filepath.Join(work, "untracked.txt"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(work, "staged.txt"), []byte("y"), 0o644)
	runGit(t, work, "add", "staged.txt")

	s := git.GetStatus(work)
	if !s.Dirty {
		t.Fatal("harusnya dirty=true")
	}
	if s.Modified != 1 {
		t.Errorf("modified = %d, mau 1", s.Modified)
	}
	if s.Staged != 1 {
		t.Errorf("staged = %d, mau 1", s.Staged)
	}
	if s.Untracked != 1 {
		t.Errorf("untracked = %d, mau 1", s.Untracked)
	}
	if s.Branch != "main" {
		t.Errorf("branch = %q, mau main", s.Branch)
	}
}

func TestListRecentCommits(t *testing.T) {
	_, work := setupTestRepo(t)
	commits, err := git.ListRecentCommits(work, 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(commits) != 1 || commits[0].Msg != "initial commit" {
		t.Fatalf("commits tidak sesuai: %+v", commits)
	}
}

func TestBackupNow_CleanPush(t *testing.T) {
	_, work := setupTestRepo(t)
	os.WriteFile(filepath.Join(work, "change.txt"), []byte("hello"), 0o644)

	a := &App{cfg: config.Config{
		Defaults: config.BackupConfig{
			CommitTemplate: "auto-backup: {timestamp}",
			Remote:         "origin",
			BranchMode:     "active",
			ConflictPrefix: "backup",
			SkipIfClean:    true,
		},
		Repos: map[string]config.RepoConfig{},
	}}

	res, err := a.BackupNow(work)
	if err != nil {
		t.Fatalf("BackupNow error: %v", err)
	}
	if !res.OK || res.Conflict || res.Skipped {
		t.Fatalf("hasil tidak sesuai: %+v", res)
	}

	log := runGit(t, work, "log", "origin/main", "-1", "--format=%s")
	if !strings.Contains(log, "auto-backup") {
		t.Fatalf("commit tidak sampai ke remote, log: %s", log)
	}
}

func TestBackupNow_SkipIfClean(t *testing.T) {
	_, work := setupTestRepo(t)

	a := &App{cfg: config.Config{
		Defaults: config.BackupConfig{
			CommitTemplate: "auto-backup: {timestamp}",
			Remote:         "origin",
			BranchMode:     "active",
			SkipIfClean:    true,
		},
		Repos: map[string]config.RepoConfig{},
	}}

	res, err := a.BackupNow(work)
	if err != nil {
		t.Fatalf("BackupNow error: %v", err)
	}
	if !res.Skipped {
		t.Fatalf("harusnya skip karena clean, hasil: %+v", res)
	}
}

// TestBackupNow_PullConflict_FallbackBranch mencoba kasus pull conflict
// beneran (baris yang sama diubah di kedua sisi). BackupNow harus abort merge
// yang nyangkut, commit kerjaan lokal, lalu push ke branch backup baru —
// bukan gagal total. Kerjaan lokal harus bisa dipastikan ada di branch baru
// itu di remote.
func TestBackupNow_PullConflict_FallbackBranch(t *testing.T) {
	remote, work := setupTestRepo(t)

	other := filepath.Join(t.TempDir(), "other")
	runGit(t, filepath.Dir(work), "clone", remote, other)
	runGit(t, other, "config", "user.email", "test@griyagit.local")
	runGit(t, other, "config", "user.name", "Griyagit Test")
	os.WriteFile(filepath.Join(other, "README.md"), []byte("# test repo\n\ndiubah dari komputer lain\n"), 0o644)
	runGit(t, other, "commit", "-am", "ubah dari other")
	runGit(t, other, "push", "origin", "main")

	os.WriteFile(filepath.Join(work, "README.md"), []byte("# test repo\n\ndiubah dari work (conflict)\n"), 0o644)
	runGit(t, work, "commit", "-am", "ubah dari work")

	a := &App{cfg: config.Config{
		Defaults: config.BackupConfig{
			CommitTemplate: "auto-backup: {timestamp}",
			Remote:         "origin",
			BranchMode:     "active",
			ConflictPrefix: "backup",
		},
		Repos: map[string]config.RepoConfig{},
	}}

	res, err := a.BackupNow(work)
	if err != nil {
		t.Fatalf("BackupNow harusnya fallback sukses, malah error: %v (res: %+v)", err, res)
	}
	if !res.OK || !res.Conflict || res.ConflictBranch == "" {
		t.Fatalf("hasil harusnya OK + Conflict + ConflictBranch terisi, dapat: %+v", res)
	}

	// repo harus bersih (merge beneran ke-abort, bukan nyangkut setengah jalan)
	status := git.GetStatus(work)
	if status.Dirty {
		t.Fatalf("working tree harusnya bersih setelah fallback, malah dirty: %+v", status)
	}

	// kerjaan lokal harus benar-benar ada di branch baru itu di remote
	verify := filepath.Join(t.TempDir(), "verify")
	runGit(t, filepath.Dir(work), "clone", "--branch", res.ConflictBranch, remote, verify)
	content, err := os.ReadFile(filepath.Join(verify, "README.md"))
	if err != nil {
		t.Fatalf("gagal baca README dari branch backup: %v", err)
	}
	if !strings.Contains(string(content), "diubah dari work (conflict)") {
		t.Fatalf("branch backup gak berisi kerjaan lokal, isi: %s", content)
	}
}


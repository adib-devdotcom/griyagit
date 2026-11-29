package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// isolateGit membuat git di tes tidak membaca ~/.gitconfig asli dan punya
// identitas commit tetap.
func isolateGit(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git tidak tersedia")
	}
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_AUTHOR_NAME", "t")
	t.Setenv("GIT_AUTHOR_EMAIL", "t@t")
	t.Setenv("GIT_COMMITTER_NAME", "t")
	t.Setenv("GIT_COMMITTER_EMAIL", "t@t")
}

func put(t *testing.T, dir, rel, content string) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func reasons(items []RiskItem) map[string]string {
	m := map[string]string{}
	for _, it := range items {
		m[it.Path] = it.Reason
	}
	return m
}

func TestPreviewUntrackedFlagsRisksWithoutTouchingFolder(t *testing.T) {
	isolateGit(t)
	dir := t.TempDir()
	put(t, dir, "main.go", "package main\n")
	put(t, dir, ".env", "SECRET=1\n")
	put(t, dir, ".env.example", "SECRET=\n")
	put(t, dir, "deploy/key.pem", "-----BEGIN-----\n")
	put(t, dir, "web/node_modules/a/index.js", "x")
	put(t, dir, "web/node_modules/b/index.js", "y")
	put(t, dir, "assets/huge.bin", "")
	if err := os.Truncate(filepath.Join(dir, "assets/huge.bin"), 60<<20); err != nil { // sparse, murah
		t.Fatal(err)
	}

	pv, err := PreviewUntracked(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	// 7 file: main.go, .env, .env.example, key.pem, 2x node_modules, huge.bin
	if pv.Files != 7 {
		t.Errorf("Files = %d, mau 7", pv.Files)
	}
	r := reasons(pv.Risky)
	if _, ok := r[".env"]; !ok {
		t.Errorf(".env harus ditandai: %v", r)
	}
	if _, ok := r[".env.example"]; ok {
		t.Errorf(".env.example aman, tidak boleh ditandai")
	}
	if _, ok := r["deploy/key.pem"]; !ok {
		t.Errorf("key.pem harus ditandai: %v", r)
	}
	if reason, ok := r["web/node_modules/"]; !ok || !strings.Contains(reason, "2 file") {
		t.Errorf("node_modules harus diringkas jadi satu item (2 file), dapat %q ok=%v", reason, ok)
	}
	if reason, ok := r["assets/huge.bin"]; !ok || !strings.Contains(reason, "60 MB") {
		t.Errorf("file besar harus ditandai, dapat %q ok=%v", reason, ok)
	}
	if pv.RiskyTotal != 4 {
		t.Errorf("RiskyTotal = %d, mau 4: %v", pv.RiskyTotal, r)
	}
	if pv.HasGitignore {
		t.Errorf("HasGitignore seharusnya false")
	}
	// Pratinjau tidak boleh meninggalkan jejak di folder.
	if _, err := os.Lstat(filepath.Join(dir, ".git")); err == nil {
		t.Fatal("PreviewUntracked membuat .git di folder user")
	}
}

func TestPreviewUntrackedHonorsExtraIgnoreAndExistingGitignore(t *testing.T) {
	isolateGit(t)
	dir := t.TempDir()
	put(t, dir, "main.go", "package main\n")
	put(t, dir, ".env", "SECRET=1\n")
	put(t, dir, "web/node_modules/a/index.js", "x")

	pv, err := PreviewUntracked(dir, StandardGitignore)
	if err != nil {
		t.Fatal(err)
	}
	if pv.Files != 1 || pv.RiskyTotal != 0 {
		t.Errorf("dengan .gitignore standar hanya main.go yang masuk: files=%d risky=%v", pv.Files, pv.Risky)
	}

	put(t, dir, ".gitignore", ".env\n")
	pv, err = PreviewUntracked(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	if !pv.HasGitignore {
		t.Error("HasGitignore harus true")
	}
	if _, ok := reasons(pv.Risky)[".env"]; ok {
		t.Error(".env di-ignore oleh .gitignore folder, tidak boleh ditandai")
	}
}

func TestPreviewUntrackedFlagsNestedRepo(t *testing.T) {
	isolateGit(t)
	dir := t.TempDir()
	put(t, dir, "a.txt", "a")
	inner := filepath.Join(dir, "vendor-copy")
	if err := os.MkdirAll(inner, 0o755); err != nil {
		t.Fatal(err)
	}
	gitT(t, inner, "init", "-q", "-b", "main")
	put(t, inner, "x.txt", "x")
	gitT(t, inner, "add", ".")
	gitT(t, inner, "commit", "-q", "-m", "x")

	pv, err := PreviewUntracked(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	if reason, ok := reasons(pv.Risky)["vendor-copy/"]; !ok || !strings.Contains(reason, "repo git lain") {
		t.Errorf("repo bersarang harus ditandai, dapat %v", pv.Risky)
	}
}

func TestInitStageCommitAndBranch(t *testing.T) {
	isolateGit(t)
	dir := t.TempDir()
	put(t, dir, "a.txt", "a")

	if err := InitRepo(dir, "trunk"); err != nil {
		t.Fatal(err)
	}
	if err := StageAndCommit(dir, "Initial commit"); err != nil {
		t.Fatal(err)
	}
	out, _ := run(dir, "symbolic-ref", "--short", "HEAD")
	if strings.TrimSpace(out) != "trunk" {
		t.Errorf("branch = %q, mau trunk", strings.TrimSpace(out))
	}
	out, _ = run(dir, "log", "--format=%s")
	if strings.TrimSpace(out) != "Initial commit" {
		t.Errorf("pesan commit = %q", strings.TrimSpace(out))
	}
}

func TestStageAndCommitEmptyFolder(t *testing.T) {
	isolateGit(t)
	dir := t.TempDir()
	if err := InitRepo(dir, "main"); err != nil {
		t.Fatal(err)
	}
	if err := StageAndCommit(dir, "Initial commit"); err != nil {
		t.Fatalf("folder kosong harus tetap bisa di-commit: %v", err)
	}
}

func TestRemoteURL(t *testing.T) {
	isolateGit(t)
	dir := t.TempDir()
	if err := InitRepo(dir, "main"); err != nil {
		t.Fatal(err)
	}
	if got := RemoteURL(dir, "origin"); got != "" {
		t.Errorf("tanpa remote harus kosong, dapat %q", got)
	}
	if err := AddRemote(dir, "origin", "git@github.com:me/x.git"); err != nil {
		t.Fatal(err)
	}
	if got := RemoteURL(dir, "origin"); got != "git@github.com:me/x.git" {
		t.Errorf("RemoteURL = %q", got)
	}
}

func TestValidBranch(t *testing.T) {
	isolateGit(t)
	for _, ok := range []string{"main", "master", "feature/x", "v1.0"} {
		if err := ValidBranch(ok); err != nil {
			t.Errorf("%q harus valid: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "-rf", "@", "a b", "a..b", "x.lock", "a~b"} {
		if err := ValidBranch(bad); err == nil {
			t.Errorf("%q harus ditolak", bad)
		}
	}
}

func TestValidRemoteURL(t *testing.T) {
	for _, ok := range []string{
		"https://github.com/me/x.git",
		"https://gitlab.com/group/sub/x.git",
		"http://internal.example.com/x.git",
		"ssh://git@example.com:2222/x.git",
		"git@github.com:me/x.git",
		"git@bitbucket.org:me/x.git",
		"/srv/git/x.git",
	} {
		if err := ValidRemoteURL(ok); err != nil {
			t.Errorf("%q harus valid: %v", ok, err)
		}
	}
	for _, bad := range []string{
		"",
		"  ",
		"ftp://example.com/x.git",
		"ext::sh -c calc",
		"-oProxyCommand=calc",
		"https://",
		"https://host",
		"https://user:secret@github.com/me/x.git",
		"has space.git",
	} {
		if err := ValidRemoteURL(bad); err == nil {
			t.Errorf("%q harus ditolak", bad)
		}
	}
}

func TestCheckRemoteEmpty(t *testing.T) {
	isolateGit(t)
	base := t.TempDir()

	t.Run("remote kosong diterima", func(t *testing.T) {
		bare := filepath.Join(base, "empty.git")
		gitT(t, base, "init", "--bare", "-q", "-b", "main", bare)
		if err := CheckRemoteEmpty(bare); err != nil {
			t.Errorf("remote kosong harus diterima: %v", err)
		}
	})

	t.Run("remote berisi commit ditolak", func(t *testing.T) {
		bare := filepath.Join(base, "full.git")
		gitT(t, base, "init", "--bare", "-q", "-b", "main", bare)
		work := filepath.Join(base, "work")
		put(t, work, "a.txt", "a")
		gitT(t, work, "init", "-q", "-b", "main")
		gitT(t, work, "add", ".")
		gitT(t, work, "commit", "-q", "-m", "x")
		gitT(t, work, "push", bare, "main")
		if err := CheckRemoteEmpty(bare); err == nil {
			t.Error("remote yang sudah ada isinya harus ditolak")
		}
	})

	t.Run("remote tidak bisa diakses", func(t *testing.T) {
		if err := CheckRemoteEmpty(filepath.Join(base, "tidak-ada.git")); err == nil {
			t.Error("remote yang tidak ada harus error")
		}
	})

	t.Run("URL tidak valid ditolak sebelum menyentuh jaringan", func(t *testing.T) {
		if err := CheckRemoteEmpty("ext::sh -c calc"); err == nil {
			t.Error("URL tidak valid harus ditolak")
		}
	})
}

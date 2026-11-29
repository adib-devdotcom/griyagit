package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"griyagit/internal/config"
	"griyagit/internal/git"
)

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

func writeFile(t *testing.T, dir, rel, content string) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func exists(p string) bool { _, err := os.Lstat(p); return err == nil }

// fakeGitHub menggantikan GitHub dengan repo bare di folder sementara.
// Mengembalikan deps dan fungsi untuk mengetahui path repo bare milik owner/name.
func fakeGitHub(t *testing.T) (repoDeps, func(owner, name string) string) {
	t.Helper()
	base := t.TempDir()
	bare := func(owner, name string) string { return filepath.Join(base, owner, name+".git") }
	return repoDeps{
		createRemote: func(owner, name, desc string, private bool) error {
			p := bare(owner, name)
			if exists(p) {
				return errors.New("name already exists on this account")
			}
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				return err
			}
			out, err := exec.Command("git", "init", "--bare", "-q", "-b", "main", p).CombinedOutput()
			if err != nil {
				return errors.New(string(out))
			}
			return nil
		},
		cloneURL:    func(owner, name, protocol string) string { return bare(owner, name) },
		webURL:      func(owner, name string) string { return "https://github.test/" + owner + "/" + name },
		checkRemote: func(url string) error { return errors.New("checkRemote tidak dipakai untuk provider github") },
	}, bare
}

func newReq(dir string) CreateRepoRequest {
	return CreateRepoRequest{
		Path: dir, Provider: providerGitHub, Owner: "me", Name: "proj", Private: true, Protocol: "ssh",
		Branch: "main", CommitMessage: "Initial commit", AddGitignore: true,
	}
}

// fakeBareRemote menyiapkan satu repo bare lokal sebagai pengganti remote milik
// provider mana pun (dipakai untuk provider "remote": checkRemote memakai
// `git ls-remote` beneran, jadi path bare lokal cukup untuk mengetesnya).
func fakeBareRemote(t *testing.T) (repoDeps, string) {
	t.Helper()
	bare := filepath.Join(t.TempDir(), "remote.git")
	if out, err := exec.Command("git", "init", "--bare", "-q", "-b", "main", bare).CombinedOutput(); err != nil {
		t.Fatalf("gagal bikin bare remote: %s", out)
	}
	return repoDeps{checkRemote: git.CheckRemoteEmpty}, bare
}

func newRemoteReq(dir, remoteURL string) CreateRepoRequest {
	return CreateRepoRequest{
		Path: dir, Provider: providerRemote, RemoteURL: remoteURL,
		Branch: "main", CommitMessage: "Initial commit", AddGitignore: true,
	}
}

func TestCreateRepoFromFolder_Success(t *testing.T) {
	isolateGit(t)
	deps, bare := fakeGitHub(t)
	dir := t.TempDir()
	writeFile(t, dir, "main.go", "package main\n")
	writeFile(t, dir, ".env", "SECRET=1\n")

	res, err := createRepoFromFolder(newReq(dir), deps)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Pushed || res.Warning != "" {
		t.Fatalf("harus terpush tanpa warning: %+v", res)
	}
	if res.WebURL != "https://github.test/me/proj" {
		t.Errorf("WebURL = %q", res.WebURL)
	}

	// Commit pertama ada di "GitHub", dan .env (di-ignore .gitignore standar) tidak ikut.
	files := runGit(t, bare("me", "proj"), "ls-tree", "-r", "--name-only", "main")
	if !strings.Contains(files, "main.go") || !strings.Contains(files, ".gitignore") {
		t.Errorf("isi remote kurang: %q", files)
	}
	if strings.Contains(files, ".env") {
		t.Errorf(".env bocor ke remote: %q", files)
	}
	if !exists(filepath.Join(dir, ".env")) {
		t.Error(".env di folder lokal tidak boleh hilang")
	}
	// Upstream sudah disetel, jadi repo langsung bersih dan sinkron.
	if up := strings.TrimSpace(runGit(t, dir, "rev-parse", "--abbrev-ref", "@{u}")); up != "origin/main" {
		t.Errorf("upstream = %q", up)
	}
	if st := strings.TrimSpace(runGit(t, dir, "status", "--porcelain")); st != "" {
		t.Errorf("repo harus bersih setelah dibuat: %q", st)
	}
}

func TestCreateRepoFromFolder_KeepsExistingGitignore(t *testing.T) {
	isolateGit(t)
	deps, bare := fakeGitHub(t)
	dir := t.TempDir()
	writeFile(t, dir, "a.txt", "a")
	writeFile(t, dir, ".gitignore", "custom-only\n")

	if _, err := createRepoFromFolder(newReq(dir), deps); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if string(b) != "custom-only\n" {
		t.Errorf(".gitignore milik user tertimpa: %q", b)
	}
	if got := runGit(t, bare("me", "proj"), "show", "main:.gitignore"); got != "custom-only\n" {
		t.Errorf(".gitignore di remote = %q", got)
	}
}

func TestCreateRepoFromFolder_RemoteFailureRollsBackFolder(t *testing.T) {
	isolateGit(t)
	deps, _ := fakeGitHub(t)
	deps.createRemote = func(owner, name, desc string, private bool) error {
		return errors.New("name already exists on this account")
	}
	dir := t.TempDir()
	writeFile(t, dir, "a.txt", "a")

	_, err := createRepoFromFolder(newReq(dir), deps)
	if err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("error GitHub harus diteruskan, dapat %v", err)
	}
	if exists(filepath.Join(dir, ".git")) {
		t.Error(".git harus dibersihkan setelah gagal")
	}
	if exists(filepath.Join(dir, ".gitignore")) {
		t.Error(".gitignore buatan kita harus ikut dihapus")
	}
	if !exists(filepath.Join(dir, "a.txt")) {
		t.Error("file user tidak boleh hilang")
	}
	// Setelah rollback, mencoba lagi dengan nama lain harus langsung bisa.
	deps2, _ := fakeGitHub(t)
	req := newReq(dir)
	req.Name = "proj-2"
	if res, err := createRepoFromFolder(req, deps2); err != nil || !res.Pushed {
		t.Fatalf("retry gagal: %+v %v", res, err)
	}
}

func TestCreateRepoFromFolder_RollbackKeepsUsersGitignore(t *testing.T) {
	isolateGit(t)
	deps, _ := fakeGitHub(t)
	deps.createRemote = func(owner, name, desc string, private bool) error { return errors.New("boom") }
	dir := t.TempDir()
	writeFile(t, dir, ".gitignore", "mine\n")

	if _, err := createRepoFromFolder(newReq(dir), deps); err == nil {
		t.Fatal("harus error")
	}
	if b, _ := os.ReadFile(filepath.Join(dir, ".gitignore")); string(b) != "mine\n" {
		t.Errorf(".gitignore milik user tidak boleh disentuh saat rollback: %q", b)
	}
}

func TestCreateRepoFromFolder_PushFailureIsWarningNotRollback(t *testing.T) {
	isolateGit(t)
	deps, _ := fakeGitHub(t)
	deps.cloneURL = func(owner, name, protocol string) string { return filepath.Join(t.TempDir(), "tidak-ada.git") }
	dir := t.TempDir()
	writeFile(t, dir, "a.txt", "a")

	res, err := createRepoFromFolder(newReq(dir), deps)
	if err != nil {
		t.Fatalf("push gagal bukan error total: %v", err)
	}
	if res.Pushed || !strings.Contains(res.Warning, "push gagal") {
		t.Errorf("harus Warning push gagal: %+v", res)
	}
	if !exists(filepath.Join(dir, ".git")) {
		t.Error("repo lokal harus tetap ada supaya user bisa push ulang")
	}
}

func TestCreateRepoFromFolder_Validation(t *testing.T) {
	isolateGit(t)
	deps, _ := fakeGitHub(t)
	dir := t.TempDir()
	writeFile(t, dir, "a.txt", "a")

	mutate := map[string]func(*CreateRepoRequest){
		"nama kosong":      func(r *CreateRepoRequest) { r.Name = "" },
		"nama berspasi":    func(r *CreateRepoRequest) { r.Name = "my proj" },
		"nama .git":        func(r *CreateRepoRequest) { r.Name = "x.git" },
		"owner aneh":       func(r *CreateRepoRequest) { r.Owner = "-me/../x" },
		"protokol salah":   func(r *CreateRepoRequest) { r.Protocol = "ftp" },
		"branch berbahaya": func(r *CreateRepoRequest) { r.Branch = "--upload-pack=x" },
		"path relatif":     func(r *CreateRepoRequest) { r.Path = "relatif/folder" },
		"path tak ada":     func(r *CreateRepoRequest) { r.Path = filepath.Join(dir, "nope") },
	}
	for name, m := range mutate {
		req := newReq(dir)
		m(&req)
		if _, err := createRepoFromFolder(req, deps); err == nil {
			t.Errorf("%s: harus ditolak", name)
		}
		if exists(filepath.Join(dir, ".git")) {
			t.Fatalf("%s: validasi gagal tapi folder sudah diubah", name)
		}
	}
}

func TestCreateRepoFromFolder_RejectsExistingGit(t *testing.T) {
	isolateGit(t)
	deps, _ := fakeGitHub(t)
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	if _, err := createRepoFromFolder(newReq(dir), deps); err == nil || !strings.Contains(err.Error(), ".git") {
		t.Fatalf("folder yang sudah punya .git harus ditolak, dapat %v", err)
	}
}

func TestPathUnderAny(t *testing.T) {
	roots := []string{"/home/u/Projects", "/data/work/"}
	cases := map[string]bool{
		"/home/u/Projects/a":        true,
		"/home/u/Projects/a/b/c":    true,
		"/data/work/x":              true,
		"/home/u/Projects":          false, // root itu sendiri bukan kandidat
		"/home/u/Projects-lain/a":   false,
		"/home/u/Projects/../other": false,
		"/etc":                      false,
	}
	for p, want := range cases {
		if got := pathUnderAny(filepath.Clean(p), roots); got != want {
			t.Errorf("pathUnderAny(%q) = %v, mau %v", p, got, want)
		}
	}
}

func TestResolveNewRepoDefaults(t *testing.T) {
	d := resolveNewRepoDefaults(config.Config{})
	if d.Public || d.Protocol != "ssh" || d.Branch != "main" || d.CommitMessage != "Initial commit" || !d.AddGitignore {
		t.Errorf("bawaan salah (harus privat, ssh, main): %+v", d)
	}
	saved := config.Config{NewRepo: &config.NewRepoDefaults{Owner: "org", Public: true, Protocol: "https", Branch: "trunk", CommitMessage: "init", AddGitignore: false}}
	d = resolveNewRepoDefaults(saved)
	if d.Owner != "org" || !d.Public || d.Protocol != "https" || d.Branch != "trunk" || d.CommitMessage != "init" || d.AddGitignore {
		t.Errorf("nilai tersimpan harus dipakai: %+v", d)
	}
	partial := config.Config{NewRepo: &config.NewRepoDefaults{Owner: "me", Protocol: "bogus"}}
	d = resolveNewRepoDefaults(partial)
	if d.Protocol != "ssh" || d.Branch != "main" || d.CommitMessage != "Initial commit" {
		t.Errorf("field kosong/tidak valid harus jatuh ke bawaan: %+v", d)
	}
}


func TestCreateRepoFromFolder_RemoteProvider_Success(t *testing.T) {
	isolateGit(t)
	deps, bare := fakeBareRemote(t)
	dir := t.TempDir()
	writeFile(t, dir, "main.go", "package main\n")
	writeFile(t, dir, ".env", "SECRET=1\n")

	res, err := createRepoFromFolder(newRemoteReq(dir, bare), deps)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Pushed || res.Warning != "" {
		t.Fatalf("harus terpush tanpa warning: %+v", res)
	}
	if res.WebURL != "" {
		t.Errorf("provider remote tidak tahu URL web, WebURL harus kosong, dapat %q", res.WebURL)
	}
	if res.Remote != bare {
		t.Errorf("Remote = %q, mau %q", res.Remote, bare)
	}

	files := runGit(t, bare, "ls-tree", "-r", "--name-only", "main")
	if !strings.Contains(files, "main.go") {
		t.Errorf("isi remote kurang: %q", files)
	}
	if strings.Contains(files, ".env") {
		t.Errorf(".env bocor ke remote: %q", files)
	}
}

func TestCreateRepoFromFolder_RemoteProvider_RejectsNonEmptyRemote(t *testing.T) {
	isolateGit(t)
	deps, bare := fakeBareRemote(t)
	// Isi remote dulu lewat folder lain, supaya remote-nya tidak kosong lagi.
	seed := t.TempDir()
	writeFile(t, seed, "x.txt", "x")
	if _, err := createRepoFromFolder(newRemoteReq(seed, bare), deps); err != nil {
		t.Fatalf("seed gagal: %v", err)
	}

	dir := t.TempDir()
	writeFile(t, dir, "a.txt", "a")
	if _, err := createRepoFromFolder(newRemoteReq(dir, bare), deps); err == nil {
		t.Fatal("remote yang sudah berisi commit harus ditolak")
	}
	if exists(filepath.Join(dir, ".git")) {
		t.Error("validasi gagal tapi folder sudah diubah")
	}
}

func TestCreateRepoFromFolder_RemoteProvider_InvalidURLRejectedBeforeTouchingFolder(t *testing.T) {
	isolateGit(t)
	deps, _ := fakeBareRemote(t)
	dir := t.TempDir()
	writeFile(t, dir, "a.txt", "a")

	req := newRemoteReq(dir, "ext::sh -c calc")
	if _, err := createRepoFromFolder(req, deps); err == nil {
		t.Fatal("URL remote tidak valid harus ditolak")
	}
	if exists(filepath.Join(dir, ".git")) {
		t.Error("validasi gagal tapi folder sudah diubah")
	}
}

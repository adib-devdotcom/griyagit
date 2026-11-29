package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"griyagit/internal/config"
	"griyagit/internal/git"
	"griyagit/internal/github"
)

// Tujuan repo baru.
const (
	providerGitHub = "github" // repo dibuat otomatis lewat `gh`
	providerRemote = "remote" // repo kosong sudah dibuat user di provider mana pun (GitLab, Bitbucket, Gitea, …)
)

// CreateRepoRequest adalah isian form "Buat repo" dari frontend.
// Provider "github" memakai Owner/Name/Description/Private/Protocol;
// provider "remote" hanya memakai RemoteURL (field GitHub diabaikan).
type CreateRepoRequest struct {
	Path          string `json:"path"` // folder absolut yang belum punya git
	Provider      string `json:"provider"`
	RemoteURL     string `json:"remoteUrl"`
	Owner         string `json:"owner"`
	Name          string `json:"name"`
	Description   string `json:"description"`
	Private       bool   `json:"private"`
	Protocol      string `json:"protocol"` // "ssh" | "https"
	Branch        string `json:"branch"`
	CommitMessage string `json:"commitMessage"`
	AddGitignore  bool   `json:"addGitignore"`
}

// CreateRepoResult: Warning terisi kalau repo sudah terbentuk (lokal + GitHub)
// tapi langkah akhir gagal, misalnya push. Itu bukan error total: foldernya
// sudah jadi repo, dan user tinggal push ulang.
type CreateRepoResult struct {
	Path    string `json:"path"`
	WebURL  string `json:"webUrl"` // kosong untuk provider remote (app tidak tahu URL web-nya)
	Remote  string `json:"remote"`
	Pushed  bool   `json:"pushed"`
	Warning string `json:"warning,omitempty"`
}

// repoDeps memisahkan bagian yang bicara ke jaringan, supaya alurnya bisa dites
// tanpa GitHub (tes memakai repo bare lokal sebagai "GitHub"/remote).
type repoDeps struct {
	createRemote func(owner, name, description string, private bool) error
	cloneURL     func(owner, name, protocol string) string
	webURL       func(owner, name string) string
	checkRemote  func(url string) error // provider remote: remote harus ada dan kosong
}

var githubDeps = repoDeps{
	createRemote: github.CreateRepo,
	cloneURL:     github.CloneURL,
	webURL:       github.WebURL,
	checkRemote:  git.CheckRemoteEmpty,
}

const (
	defaultNewRepoBranch  = "main"
	defaultNewRepoMessage = "Initial commit"
)

// resolveNewRepoDefaults mengisi nilai bawaan untuk form: privat, SSH (mayoritas
// remote repo yang sudah ada), branch main, dan .gitignore standar.
func resolveNewRepoDefaults(cfg config.Config) config.NewRepoDefaults {
	d := config.NewRepoDefaults{
		Provider:      providerGitHub,
		Public:        false,
		Protocol:      "ssh",
		Branch:        defaultNewRepoBranch,
		CommitMessage: defaultNewRepoMessage,
		AddGitignore:  true,
	}
	if cfg.NewRepo == nil {
		return d
	}
	saved := *cfg.NewRepo
	d.Owner = saved.Owner
	d.Public = saved.Public
	d.AddGitignore = saved.AddGitignore
	if saved.Provider == providerRemote {
		d.Provider = providerRemote
	}
	if saved.Protocol == "ssh" || saved.Protocol == "https" {
		d.Protocol = saved.Protocol
	}
	if saved.Branch != "" {
		d.Branch = saved.Branch
	}
	if saved.CommitMessage != "" {
		d.CommitMessage = saved.CommitMessage
	}
	return d
}

// pathUnderAny: path harus berada di bawah salah satu folder scan. Frontend
// hanya menampilkan folder dari hasil scan, tapi backend tidak mempercayai
// path kiriman begitu saja sebelum menulis ke disk.
func pathUnderAny(path string, roots []string) bool {
	for _, r := range roots {
		rel, err := filepath.Rel(filepath.Clean(r), path)
		if err != nil || rel == "." {
			continue
		}
		if rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return true
		}
	}
	return false
}

// validateCreateRequest memvalidasi isian form, termasuk (untuk provider
// "remote") memastikan remote-nya bisa diakses dan masih kosong — semua
// sebelum folder user disentuh sama sekali.
func validateCreateRequest(req *CreateRepoRequest, d repoDeps) error {
	req.Path = filepath.Clean(req.Path)
	if !filepath.IsAbs(req.Path) {
		return errors.New("path folder harus absolut")
	}
	fi, err := os.Stat(req.Path)
	if err != nil || !fi.IsDir() {
		return fmt.Errorf("folder tidak ditemukan: %s", req.Path)
	}
	if _, err := os.Lstat(filepath.Join(req.Path, ".git")); err == nil {
		return errors.New("folder ini sudah punya .git")
	}
	if req.Provider == "" {
		req.Provider = providerGitHub
	}
	if req.Branch == "" {
		req.Branch = defaultNewRepoBranch
	}
	if err := git.ValidBranch(req.Branch); err != nil {
		return err
	}
	if strings.TrimSpace(req.CommitMessage) == "" {
		req.CommitMessage = defaultNewRepoMessage
	}
	switch req.Provider {
	case providerRemote:
		if err := d.checkRemote(req.RemoteURL); err != nil {
			return err
		}
	case providerGitHub:
		if err := github.ValidOwner(req.Owner); err != nil {
			return err
		}
		if err := github.ValidName(req.Name); err != nil {
			return err
		}
		if req.Protocol != "ssh" && req.Protocol != "https" {
			return errors.New("protokol harus ssh atau https")
		}
	default:
		return errors.New("provider tidak dikenal")
	}
	return nil
}

// createRepoFromFolder: init → commit pertama → (provider "github": buat repo
// lewat gh; provider "remote": remote-nya sudah divalidasi kosong tadi) →
// pasang remote → push.
//
// Urutan ini disengaja. Sampai titik remote terpasang, semua perubahan di
// folder bisa dibatalkan, jadi kegagalan di langkah awal (git belum punya
// user.name, nama repo sudah dipakai, gh belum login) mengembalikan folder ke
// keadaan semula dan user bisa langsung coba lagi. Setelah itu, yang gagal
// hanya jadi Warning dan tidak ada yang dihapus.
func createRepoFromFolder(req CreateRepoRequest, d repoDeps) (CreateRepoResult, error) {
	res := CreateRepoResult{}
	if err := validateCreateRequest(&req, d); err != nil {
		return res, err
	}
	res.Path = req.Path

	createdIgnore := false
	rollback := func() {
		// Aman dihapus: validateCreateRequest memastikan .git belum ada tadi,
		// jadi ini pasti buatan kita sendiri.
		_ = os.RemoveAll(filepath.Join(req.Path, ".git"))
		if createdIgnore {
			_ = os.Remove(filepath.Join(req.Path, ".gitignore"))
		}
	}

	if req.AddGitignore {
		p := filepath.Join(req.Path, ".gitignore")
		if _, err := os.Lstat(p); errors.Is(err, os.ErrNotExist) {
			if err := os.WriteFile(p, []byte(git.StandardGitignore), 0o644); err != nil {
				return res, fmt.Errorf("gagal menulis .gitignore: %w", err)
			}
			createdIgnore = true
		}
	}

	if err := git.InitRepo(req.Path, req.Branch); err != nil {
		rollback()
		return res, err
	}
	if err := git.StageAndCommit(req.Path, req.CommitMessage); err != nil {
		rollback()
		return res, err
	}
	remoteURL := req.RemoteURL
	if req.Provider == providerGitHub {
		if err := d.createRemote(req.Owner, req.Name, req.Description, req.Private); err != nil {
			rollback()
			return res, fmt.Errorf("gagal membuat repo di GitHub: %w", err)
		}
		res.WebURL = d.webURL(req.Owner, req.Name)
		remoteURL = d.cloneURL(req.Owner, req.Name, req.Protocol)
	}
	res.Remote = remoteURL

	if err := git.AddRemote(req.Path, "origin", remoteURL); err != nil {
		res.Warning = "Repo sudah dibuat, tapi remote origin gagal dipasang: " + err.Error()
		return res, nil
	}
	if err := git.PushUpstream(req.Path, "origin", req.Branch); err != nil {
		res.Warning = "Repo sudah dibuat dan di-commit, tapi push gagal: " + err.Error()
		return res, nil
	}
	res.Pushed = true
	return res, nil
}

// Package github memakai GitHub CLI (`gh`) untuk daftar organisasi dan membuat
// repo. Autentikasi dikelola `gh` sendiri (`gh auth login`), app ini tidak
// menyimpan atau meminta token.
package github

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Owners adalah akun yang boleh jadi pemilik repo baru: akun pribadi + organisasi.
type Owners struct {
	Login     string   `json:"login"`
	Orgs      []string `json:"orgs"`
	OrgsError string   `json:"orgsError,omitempty"` // daftar org gagal diambil, akun pribadi tetap bisa dipakai
}

const ghTimeout = 60 * time.Second

func gh(args ...string) (string, error) {
	path, err := exec.LookPath("gh")
	if err != nil {
		return "", errors.New("GitHub CLI (gh) tidak ditemukan. Pasang dulu dari https://cli.github.com lalu jalankan `gh auth login`")
	}
	ctx, cancel := context.WithTimeout(context.Background(), ghTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, path, args...)
	cmd.WaitDelay = 5 * time.Second
	// App GUI tidak punya terminal: jangan pernah menunggu prompt interaktif.
	cmd.Env = append(os.Environ(), "GH_PROMPT_DISABLED=1", "NO_COLOR=1", "GH_NO_UPDATE_NOTIFIER=1")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err = cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		return "", fmt.Errorf("gh %s timeout setelah %s", args[0], ghTimeout)
	}
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		if strings.Contains(msg, "gh auth login") || strings.Contains(strings.ToLower(msg), "not logged in") {
			msg = "Belum login ke GitHub. Jalankan `gh auth login` di terminal, lalu coba lagi."
		}
		return "", errors.New(msg)
	}
	return strings.TrimSpace(stdout.String()), nil
}

// GetOwners mengambil login akun aktif dan organisasi tempat akun itu jadi anggota.
func GetOwners() (Owners, error) {
	login, err := gh("api", "user", "--jq", ".login")
	if err != nil {
		return Owners{}, err
	}
	o := Owners{Login: login, Orgs: []string{}}
	out, err := gh("api", "user/orgs", "--paginate", "--jq", ".[].login")
	if err != nil {
		o.OrgsError = err.Error()
		return o, nil
	}
	o.Orgs = parseLines(out)
	sort.Slice(o.Orgs, func(i, j int) bool { return strings.ToLower(o.Orgs[i]) < strings.ToLower(o.Orgs[j]) })
	return o, nil
}

// CreateRepo membuat repo kosong di GitHub (tanpa README/gitignore/license,
// supaya push pertama dari lokal tidak bentrok).
func CreateRepo(owner, name, description string, private bool) error {
	vis := "--public"
	if private {
		vis = "--private"
	}
	args := []string{"repo", "create", owner + "/" + name, vis}
	if description != "" {
		args = append(args, "--description", description)
	}
	_, err := gh(args...)
	return err
}

// CloneURL membangun URL remote untuk repo owner/name.
func CloneURL(owner, name, protocol string) string {
	if protocol == "https" {
		return fmt.Sprintf("https://github.com/%s/%s.git", owner, name)
	}
	return fmt.Sprintf("git@github.com:%s/%s.git", owner, name)
}

// WebURL adalah alamat repo di browser.
func WebURL(owner, name string) string {
	return fmt.Sprintf("https://github.com/%s/%s", owner, name)
}

var (
	nameRe   = regexp.MustCompile(`^[A-Za-z0-9._-]{1,100}$`)
	ownerRe  = regexp.MustCompile(`^[A-Za-z0-9](?:[A-Za-z0-9-]{0,38})$`)
	badRunRe = regexp.MustCompile(`[^A-Za-z0-9._-]+`)
	remoteRe = regexp.MustCompile(`(?i)github\.com[:/]+([^/\s]+)/[^/\s]+`)
)

// ValidName memeriksa nama repo menurut aturan GitHub.
func ValidName(name string) error {
	switch {
	case name == "":
		return errors.New("nama repo wajib diisi")
	case name == "." || name == "..":
		return errors.New("nama repo tidak valid")
	case strings.HasSuffix(strings.ToLower(name), ".git"):
		return errors.New("nama repo tidak boleh diakhiri .git")
	case !nameRe.MatchString(name):
		return errors.New("nama repo hanya boleh huruf, angka, titik, minus, dan underscore (maks 100 karakter)")
	}
	return nil
}

// ValidOwner memeriksa login akun/organisasi.
func ValidOwner(owner string) error {
	if !ownerRe.MatchString(owner) {
		return errors.New("pemilik (owner) tidak valid")
	}
	return nil
}

// SanitizeName mengubah nama folder jadi nama repo yang valid:
// karakter tak valid (spasi dll) jadi "-", lalu dirapikan.
func SanitizeName(folder string) string {
	s := badRunRe.ReplaceAllString(folder, "-")
	s = strings.Trim(s, "-.")
	for strings.HasSuffix(strings.ToLower(s), ".git") {
		s = strings.Trim(s[:len(s)-4], "-.")
	}
	if len(s) > 100 {
		s = strings.Trim(s[:100], "-.")
	}
	if s == "" {
		return "repo"
	}
	return s
}

// OwnerFromRemote mengambil owner dari URL remote github.com (ssh maupun https).
func OwnerFromRemote(url string) (string, bool) {
	m := remoteRe.FindStringSubmatch(url)
	if m == nil {
		return "", false
	}
	return m[1], true
}

func parseLines(s string) []string {
	out := []string{}
	for _, l := range strings.Split(s, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	return out
}

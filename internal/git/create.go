package git

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// StandardGitignore dipakai kalau folder belum punya .gitignore dan user minta dibuatkan.
const StandardGitignore = `# dependencies
node_modules/
__pycache__/
*.pyc
.venv/
venv/

# env & kredensial
.env
.env.*
!.env.example
!.env.sample
*.pem
*.key

# hasil build & cache
dist/
build/
.next/
.nuxt/
.output/
.cache/
coverage/
target/

# OS & editor
.DS_Store
Thumbs.db
.idea/
*.log
`

const bigFileBytes = 50 << 20 // GitHub memperingatkan di 50 MB dan menolak di 100 MB

func cmdErr(step, out string, err error) error {
	out = strings.TrimSpace(out)
	if out == "" {
		return fmt.Errorf("git %s gagal: %w", step, err)
	}
	return fmt.Errorf("git %s gagal: %s", step, out)
}

// ValidBranch memeriksa nama branch lewat git sendiri.
func ValidBranch(name string) error {
	if name == "" || strings.HasPrefix(name, "-") || strings.HasPrefix(name, "@") {
		return errors.New("nama branch tidak valid")
	}
	if _, err := run("", "check-ref-format", "--branch", name); err != nil {
		return errors.New("nama branch tidak valid")
	}
	return nil
}

// git@host:grup/proj.git (format scp-like yang dipakai GitHub, GitLab, Bitbucket, dll).
var scpLikeRemote = regexp.MustCompile(`^[A-Za-z0-9._-]+@[A-Za-z0-9.-]+:[^\s]+$`)

// ValidRemoteURL menerima URL remote git dari provider mana pun: ssh://, https://,
// http://, git://, git@host:path, atau path absolut (mis. server di NAS).
// Sengaja menolak skema lain (terutama ext:: yang bisa menjalankan perintah),
// opsi yang menyamar jadi URL (diawali "-"), dan URL berisi password/token.
func ValidRemoteURL(raw string) error {
	switch {
	case raw == "":
		return errors.New("URL remote wajib diisi")
	case strings.ContainsAny(raw, " \t\r\n\x00"):
		return errors.New("URL remote tidak boleh mengandung spasi")
	case strings.HasPrefix(raw, "-"):
		return errors.New("URL remote tidak valid")
	case filepath.IsAbs(raw):
		return nil
	case scpLikeRemote.MatchString(raw):
		return nil
	}
	u, err := url.Parse(raw)
	if err != nil {
		return errors.New("URL remote tidak valid")
	}
	switch u.Scheme {
	case "ssh", "https", "http", "git":
	default:
		return errors.New("URL remote tidak didukung: pakai https://…, ssh://… atau git@host:grup/repo.git")
	}
	if u.Host == "" || strings.Trim(u.Path, "/") == "" {
		return errors.New("URL remote tidak lengkap (host atau path repo kosong)")
	}
	if _, hasPassword := u.User.Password(); hasPassword {
		return errors.New("jangan taruh password/token di URL (akan tersimpan polos di .git/config); pakai SSH atau credential helper")
	}
	return nil
}

// CheckRemoteEmpty memastikan remote bisa diakses dan belum berisi commit,
// sebelum folder user disentuh sama sekali. Remote yang sudah punya riwayat
// akan menolak push karena riwayatnya tidak nyambung.
func CheckRemoteEmpty(remoteURL string) error {
	if err := ValidRemoteURL(remoteURL); err != nil {
		return err
	}
	out, err := runTimeout("", 30*time.Second, "ls-remote", remoteURL)
	if err != nil {
		return fmt.Errorf("remote tidak bisa diakses; pastikan repo sudah dibuat dan akses SSH/token-mu benar: %w", cmdErr("ls-remote", out, err))
	}
	if strings.TrimSpace(out) != "" {
		return errors.New("repo remote itu sudah berisi commit; pakai repo yang masih kosong")
	}
	return nil
}

// InitRepo menjalankan `git init` di dir dan mengarahkan HEAD ke branch awal.
func InitRepo(dir, branch string) error {
	if out, err := run(dir, "init", "-q"); err != nil {
		return cmdErr("init", out, err)
	}
	if out, err := run(dir, "symbolic-ref", "HEAD", "refs/heads/"+branch); err != nil {
		return cmdErr("symbolic-ref", out, err)
	}
	return nil
}

// StageAndCommit men-stage semua file lalu membuat commit pertama.
// --allow-empty supaya folder kosong tetap bisa punya commit awal untuk di-push.
func StageAndCommit(dir, message string) error {
	if out, err := run(dir, "add", "-A"); err != nil {
		return cmdErr("add", out, err)
	}
	if out, err := run(dir, "commit", "--allow-empty", "-q", "-m", message); err != nil {
		return cmdErr("commit", out, err)
	}
	return nil
}

// AddRemote menambahkan remote bernama name dengan alamat url.
func AddRemote(dir, name, url string) error {
	if out, err := run(dir, "remote", "add", name, url); err != nil {
		return cmdErr("remote add", out, err)
	}
	return nil
}

// PushUpstream push branch ke remote dan menyetel upstream-nya.
func PushUpstream(dir, remote, branch string) error {
	if out, err := run(dir, "push", "-u", remote, branch); err != nil {
		return cmdErr("push", out, err)
	}
	return nil
}

// RemoteURL mengembalikan alamat remote, atau string kosong kalau tidak ada.
func RemoteURL(dir, remote string) string {
	out, err := run(dir, "remote", "get-url", remote)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

// RiskItem adalah satu hal di folder yang sebaiknya dicek sebelum di-commit & push.
type RiskItem struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
}

// UntrackedPreview adalah gambaran isi folder yang akan masuk commit pertama.
type UntrackedPreview struct {
	Files        int        `json:"files"`
	Risky        []RiskItem `json:"risky"`      // dibatasi maxRiskShown item
	RiskyTotal   int        `json:"riskyTotal"` // jumlah sebenarnya
	HasGitignore bool       `json:"hasGitignore"`
}

const maxRiskShown = 30

// PreviewUntracked menghitung file yang akan masuk commit pertama (mengikuti
// .gitignore yang ada, ditambah extraIgnore kalau tidak kosong) dan menandai yang
// berisiko. Folder TIDAK disentuh: git dijalankan dengan git-dir sementara di /tmp.
func PreviewUntracked(dir, extraIgnore string) (UntrackedPreview, error) {
	pv := UntrackedPreview{Risky: []RiskItem{}}
	if _, err := os.Lstat(filepath.Join(dir, ".gitignore")); err == nil {
		pv.HasGitignore = true
	}

	tmp, err := os.MkdirTemp("", "griyagit-preview-*")
	if err != nil {
		return pv, err
	}
	defer os.RemoveAll(tmp)
	gd := filepath.Join(tmp, "g")
	if out, err := run(tmp, "init", "-q", gd); err != nil {
		return pv, cmdErr("init", out, err)
	}

	args := []string{}
	if extraIgnore != "" {
		ex := filepath.Join(tmp, "excludes")
		if err := os.WriteFile(ex, []byte(extraIgnore), 0o600); err != nil {
			return pv, err
		}
		args = append(args, "-c", "core.excludesFile="+ex)
	}
	args = append(args, "--git-dir", filepath.Join(gd, ".git"), "--work-tree", dir,
		"ls-files", "--others", "--exclude-standard", "-z")
	out, err := runStdout(dir, args...)
	if err != nil {
		return pv, err
	}

	var paths []string
	for _, p := range strings.Split(out, "\x00") {
		if p != "" {
			paths = append(paths, p)
		}
	}
	pv.Files = len(paths)
	risky := assess(dir, paths)
	pv.RiskyTotal = len(risky)
	if len(risky) > maxRiskShown {
		risky = risky[:maxRiskShown]
	}
	pv.Risky = risky
	return pv, nil
}

// runStdout seperti run, tapi stdout dipisah dari stderr (output ls-files -z
// tidak boleh tercampur peringatan git).
func runStdout(dir string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), cmdTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	cmd.WaitDelay = 5 * time.Second
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		return "", fmt.Errorf("git timeout setelah %s", cmdTimeout)
	}
	if err != nil {
		return "", cmdErr("ls-files", stderr.String(), err)
	}
	return stdout.String(), nil
}

// assess menandai path (relatif terhadap dir) yang berisiko di-commit.
func assess(dir string, paths []string) []RiskItem {
	var risky []RiskItem
	nm := map[string]int{}
	for _, p := range paths {
		if strings.HasSuffix(p, "/") { // ls-files menampilkan repo bersarang sebagai "folder/"
			risky = append(risky, RiskItem{p, "berisi repo git lain (jadi gitlink, isinya tidak ikut ter-commit)"})
			continue
		}
		if prefix, ok := nodeModulesPrefix(p); ok {
			nm[prefix]++
			continue
		}
		base := p
		if i := strings.LastIndex(p, "/"); i >= 0 {
			base = p[i+1:]
		}
		switch {
		case isEnvFile(base):
			risky = append(risky, RiskItem{p, "file env (biasanya berisi rahasia)"})
		case isKeyFile(base):
			risky = append(risky, RiskItem{p, "kunci / kredensial"})
		default:
			if fi, err := os.Lstat(filepath.Join(dir, filepath.FromSlash(p))); err == nil && fi.Size() > bigFileBytes {
				risky = append(risky, RiskItem{p, fmt.Sprintf("file besar (%s), GitHub menolak di atas 100 MB", humanSize(fi.Size()))})
			}
		}
	}
	var dirs []string
	for d := range nm {
		dirs = append(dirs, d)
	}
	sort.Strings(dirs)
	for _, d := range dirs {
		risky = append(risky, RiskItem{d + "/", fmt.Sprintf("%d file di node_modules (belum ada .gitignore?)", nm[d])})
	}
	return risky
}

func nodeModulesPrefix(p string) (string, bool) {
	segs := strings.Split(p, "/")
	for i, s := range segs {
		if s == "node_modules" {
			return strings.Join(segs[:i+1], "/"), true
		}
	}
	return "", false
}

func isEnvFile(base string) bool {
	if base == ".env" {
		return true
	}
	if !strings.HasPrefix(base, ".env.") {
		return false
	}
	for _, safe := range []string{".example", ".sample", ".template", ".dist", ".defaults"} {
		if strings.HasSuffix(base, safe) {
			return false
		}
	}
	return true
}

func isKeyFile(base string) bool {
	switch strings.ToLower(base) {
	case "id_rsa", "id_dsa", "id_ecdsa", "id_ed25519":
		return true
	}
	switch strings.ToLower(filepath.Ext(base)) {
	case ".pem", ".key", ".p12", ".pfx", ".keystore", ".jks":
		return true
	}
	return false
}

func humanSize(n int64) string {
	const mb = 1 << 20
	if n >= 1<<30 {
		return fmt.Sprintf("%.1f GB", float64(n)/(1<<30))
	}
	return fmt.Sprintf("%d MB", n/mb)
}

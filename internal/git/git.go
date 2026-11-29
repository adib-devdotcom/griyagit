// Package git menjalankan git CLI via os/exec dan parse hasilnya.
// Butuh binary `git` tersedia di PATH.
package git

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"time"
	"path/filepath"
	"strconv"
	"strings"
)

type Status struct {
	Path      string `json:"path"`
	Name      string `json:"name"`
	Branch    string `json:"branch"`
	Dirty     bool   `json:"dirty"`
	Modified  int    `json:"modified"`
	Staged    int    `json:"staged"`
	Untracked int    `json:"untracked"`
	Ahead     int    `json:"ahead"`
	Behind    int    `json:"behind"`
	LastCommit string `json:"lastCommit"`
	Error     string `json:"error,omitempty"`
}

// cmdTimeout membatasi lama satu perintah git. Tanpa batas, git yang menggantung
// (jaringan putus, prompt kredensial, dll) bikin UI nunggu selamanya.
const cmdTimeout = 3 * time.Minute

func run(dir string, args ...string) (string, error) {
	return runTimeout(dir, cmdTimeout, args...)
}

// runTimeout sama dengan run, tapi dengan batas waktu sendiri (dipakai untuk
// pengecekan ke jaringan yang tidak boleh membuat UI menggantung lama).
func runTimeout(dir string, timeout time.Duration, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	cmd.WaitDelay = 5 * time.Second // jangan nunggu child (ssh) yang masih pegang pipe
	// App GUI tidak punya terminal interaktif: matikan semua prompt supaya git
	// langsung gagal dengan pesan jelas, bukan diam menunggu input.
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "GIT_EDITOR=true", "GIT_MERGE_AUTOEDIT=no")
	if os.Getenv("GIT_SSH_COMMAND") == "" {
		cmd.Env = append(cmd.Env, "GIT_SSH_COMMAND=ssh -o BatchMode=yes -o ConnectTimeout=15")
	}
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		err = fmt.Errorf("git %s timeout setelah %s", args[0], timeout)
	}
	// PENTING: trim cuma trailing newline, JANGAN strings.TrimSpace() di seluruh blob.
	// TrimSpace akan menghapus spasi di awal BARIS PERTAMA — dan untuk `git status
	// --porcelain`, kolom pertama baris adalah spasi yang berarti (status index vs
	// worktree). Kalau baris pertama kebetulan file "modified, belum di-stage"
	// (format " M file"), TrimSpace menghapus spasi itu dan bikin parser salah
	// hitung file itu sebagai staged, bukan modified.
	return strings.TrimRight(out.String(), "\r\n"), err
}

// GetStatus mengembalikan status repo di path yang diberikan.
func GetStatus(path string) Status {
	s := Status{
		Path: path,
		Name: filepath.Base(path),
	}

	branch, err := run(path, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		s.Error = "bukan repo git yang valid: " + err.Error()
		return s
	}
	s.Branch = branch

	// porcelain v1: XY path — hitung staged/modified/untracked
	porcelain, err := run(path, "status", "--porcelain")
	if err == nil && porcelain != "" {
		for _, line := range strings.Split(porcelain, "\n") {
			if len(line) < 2 {
				continue
			}
			x, y := line[0], line[1]
			switch {
			case x == '?' && y == '?':
				s.Untracked++
			case x != ' ' && x != '?':
				s.Staged++
			case y != ' ':
				s.Modified++
			}
		}
	}
	s.Dirty = s.Modified > 0 || s.Staged > 0 || s.Untracked > 0

	// ahead/behind terhadap upstream (kalau ada)
	aheadBehind, err := run(path, "rev-list", "--left-right", "--count", "HEAD...@{u}")
	if err == nil {
		parts := strings.Fields(aheadBehind)
		if len(parts) == 2 {
			s.Ahead, _ = strconv.Atoi(parts[0])
			s.Behind, _ = strconv.Atoi(parts[1])
		}
	}

	lastCommit, err := run(path, "log", "-1", "--format=%h %s (%cr)")
	if err == nil {
		s.LastCommit = lastCommit
	}

	return s
}

type CommitInfo struct {
	Hash   string `json:"hash"`
	Msg    string `json:"msg"`
	Author string `json:"author"`
	Date   string `json:"date"`
}

// ListRecentCommits balikin N commit terakhir di branch aktif.
func ListRecentCommits(path string, limit int) ([]CommitInfo, error) {
	if limit <= 0 {
		limit = 5
	}
	// format: hash<US>subject<US>author<US>date (pakai unit separator \x1f biar aman dari koma/pipe di message)
	out, err := run(path, "log", fmt.Sprintf("-%d", limit), "--format=%h\x1f%s\x1f%an\x1f%ad", "--date=short")
	if err != nil {
		return nil, err
	}
	if out == "" {
		return []CommitInfo{}, nil
	}
	var commits []CommitInfo
	for _, line := range strings.Split(out, "\n") {
		parts := strings.Split(line, "\x1f")
		if len(parts) != 4 {
			continue
		}
		commits = append(commits, CommitInfo{Hash: parts[0], Msg: parts[1], Author: parts[2], Date: parts[3]})
	}
	return commits, nil
}

// Pull menjalankan `git pull`.
func Pull(path string) (string, error) {
	return run(path, "pull")
}

// CommitAndPush staging semua perubahan, commit dengan message, lalu push.
// Kalau push gagal (kemungkinan conflict), caller bertanggung jawab
// membuat branch backup baru dan push ke sana.
func CommitAndPush(path, message, remote, branch string) (string, error) {
	if out, err := run(path, "add", "-A"); err != nil {
		return out, err
	}
	if out, err := run(path, "commit", "-m", message); err != nil {
		// "nothing to commit" bukan error fatal
		if strings.Contains(out, "nothing to commit") {
			return out, nil
		}
		return out, err
	}
	return run(path, "push", remote, branch)
}

// PushToNewBranch push HEAD saat ini ke branch baru di remote (dipakai saat conflict).
func PushToNewBranch(path, remote, newBranch string) (string, error) {
	return run(path, "push", remote, "HEAD:refs/heads/"+newBranch)
}

// AbortMerge membatalkan merge yang sedang berjalan (dipakai waktu `git pull`
// gagal karena conflict). Kalau memang tidak ada merge in progress, git akan
// balikin error "There is no merge to abort" — caller boleh abaikan error ini,
// karena tujuannya cuma memastikan repo gak nyangkut di state conflict.
func AbortMerge(path string) (string, error) {
	return run(path, "merge", "--abort")
}

// CommitLocal staging semua perubahan dan commit lokal TANPA push. Dipakai
// saat pull gagal, supaya kerjaan user yang belum ter-commit gak ikut hilang
// waktu merge di-abort. "nothing to commit" dianggap bukan error.
func CommitLocal(path, message string) (string, error) {
	if out, err := run(path, "add", "-A"); err != nil {
		return out, err
	}
	out, err := run(path, "commit", "-m", message)
	if err != nil && strings.Contains(out, "nothing to commit") {
		return out, nil
	}
	return out, err
}

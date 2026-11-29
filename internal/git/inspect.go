package git

// Fungsi baca-saja (read-only) untuk window detail repo: daftar branch,
// log commit berpaginasi, dan diff working tree. Tidak ada yang mengubah repo.

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

// ---------- Branches ----------

type BranchInfo struct {
	Name      string `json:"name"`
	IsCurrent bool   `json:"isCurrent"`
	IsRemote  bool   `json:"isRemote"`
	Upstream  string `json:"upstream,omitempty"`
	Track     string `json:"track,omitempty"` // mis. "ahead 1, behind 2" | "gone"
	Hash      string `json:"hash"`
	Subject   string `json:"subject"`
	Date      string `json:"date"`
}

// ListBranches balikin branch lokal (yang aktif paling atas) lalu branch remote.
func ListBranches(path string) ([]BranchInfo, error) {
	const sep = "\x1f"
	format := strings.Join([]string{
		"%(HEAD)", "%(refname)", "%(refname:short)", "%(upstream:short)",
		"%(upstream:track,nobracket)", "%(objectname:short)",
		"%(contents:subject)", "%(committerdate:relative)",
	}, sep)
	out, err := run(path, "for-each-ref", "--sort=-committerdate", "--format="+format, "refs/heads", "refs/remotes")
	if err != nil {
		return nil, fmt.Errorf("git for-each-ref gagal: %s", out)
	}
	branches := []BranchInfo{}
	if out == "" {
		return branches, nil
	}
	for _, line := range strings.Split(out, "\n") {
		p := strings.Split(line, sep)
		if len(p) != 8 {
			continue
		}
		if strings.HasSuffix(p[1], "/HEAD") { // origin/HEAD cuma alias, bukan branch sungguhan
			continue
		}
		branches = append(branches, BranchInfo{
			IsCurrent: strings.TrimSpace(p[0]) == "*",
			IsRemote:  strings.HasPrefix(p[1], "refs/remotes/"),
			Name:      p[2],
			Upstream:  p[3],
			Track:     p[4],
			Hash:      p[5],
			Subject:   p[6],
			Date:      p[7],
		})
	}
	// lokal dulu (aktif paling atas), baru remote; urutan terbaru dipertahankan
	sort.SliceStable(branches, func(i, j int) bool {
		a, b := branches[i], branches[j]
		if a.IsRemote != b.IsRemote {
			return !a.IsRemote
		}
		return a.IsCurrent && !b.IsCurrent
	})
	return branches, nil
}

// ---------- Log ----------

type CommitPage struct {
	Commits []CommitInfo `json:"commits"`
	HasMore bool         `json:"hasMore"`
}

// ListCommits balikin satu halaman riwayat commit dari HEAD (skip/limit).
func ListCommits(path string, skip, limit int) (CommitPage, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if skip < 0 {
		skip = 0
	}
	page := CommitPage{Commits: []CommitInfo{}}
	// ambil limit+1 supaya tahu masih ada halaman berikutnya atau tidak
	out, err := run(path, "log", fmt.Sprintf("--skip=%d", skip), fmt.Sprintf("-%d", limit+1),
		"--format=%h\x1f%s\x1f%an\x1f%ad", "--date=format:%Y-%m-%d %H:%M")
	if err != nil {
		if strings.Contains(out, "does not have any commits") {
			return page, nil // repo baru, belum ada commit
		}
		return page, fmt.Errorf("git log gagal: %s", out)
	}
	if out == "" {
		return page, nil
	}
	for _, line := range strings.Split(out, "\n") {
		p := strings.Split(line, "\x1f")
		if len(p) != 4 {
			continue
		}
		page.Commits = append(page.Commits, CommitInfo{Hash: p[0], Msg: p[1], Author: p[2], Date: p[3]})
	}
	if len(page.Commits) > limit {
		page.Commits = page.Commits[:limit]
		page.HasMore = true
	}
	return page, nil
}

// ---------- Diff ----------

type ChangedFile struct {
	Path      string `json:"path"`
	OrigPath  string `json:"origPath,omitempty"` // asal file kalau rename
	Status    string `json:"status"`             // M A D R C U ?
	Staged    bool   `json:"staged"`
	Unstaged  bool   `json:"unstaged"`
	Untracked bool   `json:"untracked"`
}

type ChangedFiles struct {
	Files     []ChangedFile `json:"files"`
	Truncated bool          `json:"truncated"`
}

const maxChangedFiles = 1000

// ListChangedFiles daftar file yang berubah di working tree (staged, unstaged, untracked).
func ListChangedFiles(path string) (ChangedFiles, error) {
	res := ChangedFiles{Files: []ChangedFile{}}
	// -z: nama file mentah dipisah NUL (aman untuk spasi/karakter aneh); -uall: tiap file untracked terdaftar sendiri
	out, err := run(path, "status", "--porcelain=v1", "-z", "--untracked-files=all")
	if err != nil {
		return res, fmt.Errorf("git status gagal: %s", out)
	}
	parts := strings.Split(out, "\x00")
	for i := 0; i < len(parts); i++ {
		e := parts[i]
		if len(e) < 4 {
			continue
		}
		x, y, name := e[0], e[1], e[3:]
		f := ChangedFile{Path: name}
		if x == 'R' || x == 'C' || y == 'R' || y == 'C' {
			// entri rename/copy diikuti satu field berisi path asal
			if i+1 < len(parts) {
				f.OrigPath = parts[i+1]
				i++
			}
		}
		switch {
		case x == '?' && y == '?':
			f.Untracked, f.Status = true, "?"
		case x == 'U' || y == 'U' || (x == 'A' && y == 'A') || (x == 'D' && y == 'D'):
			f.Staged, f.Unstaged, f.Status = true, true, "U"
		default:
			f.Staged = x != ' ' && x != '?'
			f.Unstaged = y != ' ' && y != '?'
			s := y
			if s == ' ' {
				s = x
			}
			if x == 'R' || y == 'R' {
				s = 'R'
			}
			f.Status = string(s)
		}
		if len(res.Files) >= maxChangedFiles {
			res.Truncated = true
			break
		}
		res.Files = append(res.Files, f)
	}
	return res, nil
}

type FileDiff struct {
	Path      string `json:"path"`
	Staged    bool   `json:"staged"`
	Text      string `json:"text"`
	Truncated bool   `json:"truncated"`
	Binary    bool   `json:"binary"`
}

const maxDiffBytes = 200 * 1024

// GetFileDiff balikin diff satu file. staged=true -> diff index vs HEAD,
// staged=false -> diff working tree vs index (atau isi penuh kalau untracked).
func GetFileDiff(path, file string, staged bool) (FileDiff, error) {
	clean := filepath.ToSlash(filepath.Clean(file))
	if file == "" || filepath.IsAbs(file) || clean == ".." || strings.HasPrefix(clean, "../") {
		return FileDiff{}, fmt.Errorf("path file tidak valid: %q", file)
	}
	fd := FileDiff{Path: clean, Staged: staged}

	var out string
	if staged {
		out, _ = run(path, "diff", "--cached", "--no-color", "--", clean)
	} else {
		// untracked: diff biasa kosong, jadi bandingkan dengan /dev/null.
		// Divalidasi lewat ls-files supaya --no-index tidak bisa dipakai baca file sembarang.
		others, _ := run(path, "ls-files", "-z", "--others", "--exclude-standard", "--", clean)
		if strings.TrimRight(others, "\x00") == clean {
			out, _ = run(path, "diff", "--no-index", "--no-color", "--", "/dev/null", clean) // exit 1 = ada beda, normal
		} else {
			out, _ = run(path, "diff", "--no-color", "--", clean)
		}
	}

	if strings.Contains(out, "Binary files") && !strings.Contains(out, "\n@@") {
		fd.Binary = true
	}
	if len(out) > maxDiffBytes {
		out = strings.ToValidUTF8(out[:maxDiffBytes], "")
		fd.Truncated = true
	}
	fd.Text = out
	return fd, nil
}

package scanner

import (
	"os"
	"path/filepath"
	"strings"
)

// defaultExcludes adalah nama folder yang selalu dilewati saat scan.
var defaultExcludes = map[string]bool{
	"node_modules": true,
	".cache":       true,
	"vendor":       true,
	"dist":         true,
	"build":        true,
	".venv":        true,
}

// Result adalah hasil satu kali scan.
type Result struct {
	// Repos: path absolut direktori yang berisi folder `.git`.
	Repos []string
	// Folders: folder biasa yang belum punya git, yaitu tidak ada `.git` di
	// dalamnya (di level mana pun). Git worktree/submodule (`.git` berupa file)
	// dianggap sudah punya git, jadi tidak masuk sini. Hanya folder paling atas
	// dari tiap cabang yang dicatat, isi di bawahnya tidak. Folder tersembunyi
	// (diawali ".") tidak dicatat.
	Folders []string
}

// Scan menyusuri setiap path di roots, dan mengembalikan daftar path
// absolut dari direktori yang berisi folder `.git`.
func Scan(roots []string) ([]string, error) {
	res, err := ScanAll(roots)
	return res.Repos, err
}

// ScanAll seperti Scan, tapi sekaligus mengumpulkan folder yang belum punya git
// dalam satu kali penyusuran.
func ScanAll(roots []string) (Result, error) {
	var res Result
	for _, root := range roots {
		root = expandHome(root)
		info, err := os.Stat(root)
		if err != nil || !info.IsDir() {
			continue
		}
		walk(root, &res)
	}
	// root yang saling tumpang tindih bisa menghasilkan path yang sama dua kali
	res.Repos = dedupe(res.Repos)
	res.Folders = dedupe(res.Folders)
	return res, nil
}

// walk menyusuri dir secara rekursif dan melaporkan apakah dir itu sudah
// "ada git-nya", yaitu repo, git worktree/submodule, atau punya repo di dalamnya.
func walk(dir string, res *Result) (hasGit bool) {
	if isGitRepo(dir) {
		res.Repos = append(res.Repos, dir)
		return true // jangan masuk ke submodule/nested repo
	}
	if hasGitFile(dir) {
		// git worktree / submodule: `.git` berupa file penunjuk. Bukan repo yang
		// dilacak (perilaku lama), tapi juga bukan folder tanpa git.
		return true
	}
	entries, err := os.ReadDir(dir) // hasilnya terurut per nama
	if err != nil {
		return false // skip dir yang error (permission dll), lanjut scan
	}
	for _, e := range entries {
		if !e.IsDir() || defaultExcludes[e.Name()] {
			continue
		}
		child := filepath.Join(dir, e.Name())
		mark := len(res.Folders)
		if walk(child, res) {
			hasGit = true
			continue
		}
		// child tidak ada git-nya: yang dicatat cukup child-nya sendiri, bukan
		// anak-anaknya yang tadi ikut terkumpul.
		res.Folders = res.Folders[:mark]
		if !strings.HasPrefix(e.Name(), ".") {
			res.Folders = append(res.Folders, child)
		}
	}
	return hasGit
}

func isGitRepo(dir string) bool {
	fi, err := os.Stat(filepath.Join(dir, ".git"))
	return err == nil && fi.IsDir()
}

func hasGitFile(dir string) bool {
	fi, err := os.Stat(filepath.Join(dir, ".git"))
	return err == nil && fi.Mode().IsRegular()
}

func dedupe(in []string) []string {
	seen := make(map[string]bool, len(in))
	var out []string
	for _, p := range in {
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	return out
}

func expandHome(path string) string {
	if len(path) >= 2 && path[:2] == "~/" {
		home, err := os.UserHomeDir()
		if err == nil {
			return filepath.Join(home, path[2:])
		}
	}
	return path
}

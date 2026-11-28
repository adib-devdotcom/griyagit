package scanner

import (
	"os"
	"path/filepath"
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

// Scan menyusuri setiap path di roots, dan mengembalikan daftar path
// absolut dari direktori yang berisi folder `.git`.
func Scan(roots []string) ([]string, error) {
	var repos []string
	seen := map[string]bool{}

	for _, root := range roots {
		root = expandHome(root)
		info, err := os.Stat(root)
		if err != nil || !info.IsDir() {
			continue
		}

		err = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return nil // skip dir yang error (permission dll), lanjut scan
			}
			if !d.IsDir() {
				return nil
			}
			name := d.Name()
			if name != root && defaultExcludes[name] {
				return filepath.SkipDir
			}
			gitDir := filepath.Join(path, ".git")
			if fi, err := os.Stat(gitDir); err == nil && fi.IsDir() {
				if !seen[path] {
					seen[path] = true
					repos = append(repos, path)
				}
				return filepath.SkipDir // jangan masuk ke submodule/nested repo
			}
			return nil
		})
		if err != nil {
			return repos, err
		}
	}

	return repos, nil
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

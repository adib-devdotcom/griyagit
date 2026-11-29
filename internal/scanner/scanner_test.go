package scanner

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func mk(t *testing.T, base string, dirs ...string) {
	t.Helper()
	for _, d := range dirs {
		if err := os.MkdirAll(filepath.Join(base, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
}

// rel mengubah path absolut jadi relatif terhadap base supaya mudah dibandingkan.
func rel(t *testing.T, base string, paths []string) []string {
	t.Helper()
	var out []string
	for _, p := range paths {
		r, err := filepath.Rel(base, p)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, r)
	}
	return out
}

func TestScanAll(t *testing.T) {
	base := t.TempDir()
	mk(t, base,
		"a-repo/.git",
		"group/repo2/.git",
		"group/docs/deep/deeper", // folder biasa: hanya "docs" yang dicatat
		"group/.hidden",          // tersembunyi: tidak dicatat
		"group/node_modules/x",   // di-exclude
		"plain-b",
		"plain-c/sub",
		".dotdir",
		"zeta/inner/repo3/.git", // zeta dan inner punya repo di bawahnya: bukan folder biasa
	)
	// file biasa tidak boleh dianggap folder
	if err := os.WriteFile(filepath.Join(base, "readme.txt"), nil, 0o644); err != nil {
		t.Fatal(err)
	}

	res, err := ScanAll([]string{base})
	if err != nil {
		t.Fatal(err)
	}

	wantRepos := []string{"a-repo", "group/repo2", "zeta/inner/repo3"}
	if got := rel(t, base, res.Repos); !reflect.DeepEqual(got, wantRepos) {
		t.Fatalf("repos = %v, mau %v", got, wantRepos)
	}
	wantFolders := []string{"group/docs", "plain-b", "plain-c"}
	if got := rel(t, base, res.Folders); !reflect.DeepEqual(got, wantFolders) {
		t.Fatalf("folders = %v, mau %v", got, wantFolders)
	}
}

func TestScanAllOverlappingRootsNoDuplicates(t *testing.T) {
	base := t.TempDir()
	mk(t, base, "p/r1/.git", "p/plain")

	res, _ := ScanAll([]string{base, filepath.Join(base, "p")})
	if got := rel(t, base, res.Repos); !reflect.DeepEqual(got, []string{"p/r1"}) {
		t.Fatalf("repos = %v", got)
	}
	if got := rel(t, base, res.Folders); !reflect.DeepEqual(got, []string{"p/plain"}) {
		t.Fatalf("folders = %v", got)
	}
}

func TestScanRootWithoutRepos(t *testing.T) {
	base := t.TempDir()
	mk(t, base, "x", "y/z")

	res, _ := ScanAll([]string{base, "/path/yang/tidak/ada"})
	if len(res.Repos) != 0 {
		t.Fatalf("repos harus kosong: %v", res.Repos)
	}
	if got := rel(t, base, res.Folders); !reflect.DeepEqual(got, []string{"x", "y"}) {
		t.Fatalf("folders = %v", got)
	}
}

func TestScanAllWorktreeIsNotPlainFolder(t *testing.T) {
	base := t.TempDir()
	mk(t, base, "main-repo/.git", "wt-x", "docs", "only-wt/wt-y")
	// git worktree: `.git` berupa file penunjuk, bukan folder
	for _, d := range []string{"wt-x", "only-wt/wt-y"} {
		if err := os.WriteFile(filepath.Join(base, d, ".git"), []byte("gitdir: /somewhere/.git/worktrees/x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	res, _ := ScanAll([]string{base})
	// worktree tetap tidak dilacak sebagai repo (perilaku lama)
	if got := rel(t, base, res.Repos); !reflect.DeepEqual(got, []string{"main-repo"}) {
		t.Fatalf("repos = %v", got)
	}
	// dan tidak boleh muncul sebagai "belum ada git", termasuk folder yang isinya hanya worktree
	if got := rel(t, base, res.Folders); !reflect.DeepEqual(got, []string{"docs"}) {
		t.Fatalf("folders = %v, mau [docs]", got)
	}
}

func TestScanMatchesScanAllRepos(t *testing.T) {
	base := t.TempDir()
	mk(t, base, "a/.git", "b/c/.git", "d")

	repos, err := Scan([]string{base})
	if err != nil {
		t.Fatal(err)
	}
	res, _ := ScanAll([]string{base})
	if !reflect.DeepEqual(repos, res.Repos) {
		t.Fatalf("Scan %v != ScanAll.Repos %v", repos, res.Repos)
	}
}

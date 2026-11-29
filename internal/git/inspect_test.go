package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func gitT(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.email=t@t", "-c", "user.name=t", "-c", "commit.gpgsign=false"}, args...)...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func newRepo(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git tidak tersedia")
	}
	dir := t.TempDir()
	gitT(t, dir, "init", "-q", "-b", "main")
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("satu\ndua\n"), 0o644)
	gitT(t, dir, "add", ".")
	gitT(t, dir, "commit", "-q", "-m", "first")
	os.WriteFile(filepath.Join(dir, "b.txt"), []byte("kedua\n"), 0o644)
	gitT(t, dir, "add", ".")
	gitT(t, dir, "commit", "-q", "-m", "second")
	return dir
}

func TestListBranchesAndCommits(t *testing.T) {
	dir := newRepo(t)
	gitT(t, dir, "branch", "fitur")

	bs, err := ListBranches(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(bs) != 2 || bs[0].Name != "main" || !bs[0].IsCurrent {
		t.Fatalf("branch aktif harus paling atas: %+v", bs)
	}

	p1, err := ListCommits(dir, 0, 1)
	if err != nil || len(p1.Commits) != 1 || !p1.HasMore || p1.Commits[0].Msg != "second" {
		t.Fatalf("halaman 1 salah: %+v err=%v", p1, err)
	}
	p2, _ := ListCommits(dir, 1, 1)
	if len(p2.Commits) != 1 || p2.HasMore || p2.Commits[0].Msg != "first" {
		t.Fatalf("halaman 2 salah: %+v", p2)
	}
}

func TestListCommitsEmptyRepo(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git tidak tersedia")
	}
	dir := t.TempDir()
	gitT(t, dir, "init", "-q")
	page, err := ListCommits(dir, 0, 10)
	if err != nil || len(page.Commits) != 0 {
		t.Fatalf("repo kosong harus mengembalikan daftar kosong tanpa error: %+v err=%v", page, err)
	}
}

func TestChangedFilesAndDiff(t *testing.T) {
	dir := newRepo(t)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("satu\nDUA\n"), 0o644)     // unstaged modify
	os.WriteFile(filepath.Join(dir, "spasi nama.txt"), []byte("baru\n"), 0o644) // untracked, ada spasi
	os.WriteFile(filepath.Join(dir, "c.txt"), []byte("staged\n"), 0o644)
	gitT(t, dir, "add", "c.txt") // staged add

	res, err := ListChangedFiles(dir)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]ChangedFile{}
	for _, f := range res.Files {
		got[f.Path] = f
	}
	if f := got["a.txt"]; !f.Unstaged || f.Staged || f.Status != "M" {
		t.Errorf("a.txt salah: %+v", f)
	}
	if f := got["spasi nama.txt"]; !f.Untracked || f.Status != "?" {
		t.Errorf("file untracked dengan spasi salah: %+v", f)
	}
	if f := got["c.txt"]; !f.Staged || f.Status != "A" {
		t.Errorf("c.txt salah: %+v", f)
	}

	d, err := GetFileDiff(dir, "a.txt", false)
	if err != nil || !strings.Contains(d.Text, "-dua") || !strings.Contains(d.Text, "+DUA") {
		t.Errorf("diff unstaged salah: %q err=%v", d.Text, err)
	}
	d, _ = GetFileDiff(dir, "c.txt", true)
	if !strings.Contains(d.Text, "+staged") {
		t.Errorf("diff staged salah: %q", d.Text)
	}
	d, _ = GetFileDiff(dir, "spasi nama.txt", false)
	if !strings.Contains(d.Text, "+baru") {
		t.Errorf("diff untracked harus menampilkan isi file: %q", d.Text)
	}
}

func TestGetFileDiffRejectsEscapingPaths(t *testing.T) {
	dir := newRepo(t)
	for _, bad := range []string{"", "../x", "/etc/passwd", "a/../../x", ".."} {
		if _, err := GetFileDiff(dir, bad, false); err == nil {
			t.Errorf("path %q seharusnya ditolak", bad)
		}
	}
}

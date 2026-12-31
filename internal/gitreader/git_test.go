package gitreader

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func repo(t *testing.T) (string, func(...string) string) {
	t.Helper()
	dir := t.TempDir()
	run := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%v: %s: %v", args, out, err)
		}
		return strings.TrimSpace(string(out))
	}
	run("init", "-b", "main")
	run("config", "user.email", "test@example.com")
	run("config", "user.name", "Test")
	return dir, run
}

func write(t *testing.T, dir, name, value string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(value), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestHistory(t *testing.T) {
	dir, run := repo(t)
	r := Reader{}
	page, err := r.History(dir, 0)
	if err != nil || page.Branch != "main" || len(page.Commits) != 0 {
		t.Fatal(page, err)
	}
	write(t, dir, "旧 名.txt", "one\n")
	run("add", ".")
	run("commit", "-m", "initial")
	run("mv", "旧 名.txt", "new name.txt")
	run("commit", "-m", "rename")
	write(t, dir, "new name.txt", "two\n")
	run("commit", "-am", "edit")
	run("rm", "new name.txt")
	run("commit", "-m", "delete")
	page, err = r.History(dir, 0)
	if err != nil || len(page.Commits) != 4 || page.More {
		t.Fatal(page, err)
	}
	for i, want := range []struct{ status, before, after string }{
		{"D", "two\n", ""}, {"M", "one\n", "two\n"}, {"R", "one\n", "one\n"}, {"A", "", "one\n"},
	} {
		files, err := r.Changes(dir, page.Commits[i].Hash)
		if err != nil || len(files) != 1 || files[0].Status != want.status {
			t.Fatal(files, err)
		}
		if i == 2 && (files[0].OldPath != "旧 名.txt" || files[0].Path != "new name.txt") {
			t.Fatal(files)
		}
		diff, err := r.Compare(dir, files[0])
		if err != nil || diff.Original != want.before || diff.Modified != want.after {
			t.Fatal(diff, err)
		}
	}
	page, err = r.History(dir, 3)
	if err != nil || len(page.Commits) != 1 || page.Commits[0].Subject != "initial" {
		t.Fatal(page, err)
	}
	if _, err := r.Changes(dir, "--help"); err == nil {
		t.Fatal("accepted invalid hash")
	}
}

func TestMerge(t *testing.T) {
	dir, run := repo(t)
	run("commit", "--allow-empty", "-m", "base")
	run("checkout", "-b", "topic")
	write(t, dir, "file", "a\x00b")
	write(t, dir, "large", strings.Repeat("x", maxBlob+1))
	run("add", ".")
	run("commit", "-m", "topic")
	run("checkout", "main")
	run("merge", "--no-ff", "topic", "-m", "merge")
	r := Reader{}
	files, err := r.Changes(dir, run("rev-parse", "HEAD"))
	if err != nil || len(files) != 2 {
		t.Fatal(files, err)
	}
	for _, file := range files {
		if _, err := r.Compare(dir, file); err == nil || !strings.Contains(err.Error(), "跳过预览") {
			t.Fatal(file, err)
		}
	}
}

func TestWorktreeAndTree(t *testing.T) {
	dir, run := repo(t)
	r := Reader{}
	write(t, dir, "tracked.txt", "base\n")
	write(t, dir, "gone.txt", "remove me\n")
	write(t, dir, ".gitignore", "ignored.txt\n")
	write(t, dir, "ignored.txt", "ignored\n")
	run("add", "tracked.txt", "gone.txt", ".gitignore")
	run("commit", "-m", "base")
	write(t, dir, "tracked.txt", "staged\n")
	run("add", "tracked.txt")
	write(t, dir, "tracked.txt", "final\n")
	write(t, dir, "new file.txt", "untracked\n")
	write(t, dir, ".hidden", "hidden\n")
	write(t, dir, "ignored.txt", "ignored\n")
	if err := os.Remove(filepath.Join(dir, "gone.txt")); err != nil {
		t.Fatal(err)
	}

	changes, err := r.WorktreeChanges(dir)
	if err != nil || len(changes) != 4 {
		t.Fatal(changes, err)
	}
	byPath := map[string]Change{}
	for _, change := range changes {
		byPath[change.Path] = change
	}
	tracked, ok := byPath["tracked.txt"]
	if !ok || tracked.Status != "M" {
		t.Fatal(changes)
	}
	diff, err := r.CompareWorktree(dir, tracked)
	if err != nil || diff.Original != "base\n" || diff.Modified != "final\n" {
		t.Fatal(diff, err)
	}
	current, err := r.ReadFile(dir, tracked.Path)
	if err != nil || current.Modified != "final\n" || current.Original != "" || current.Notice != "" {
		t.Fatal(current, err)
	}
	missing, err := r.ReadFile(dir, "gone.txt")
	if err != nil || missing.Notice == "" || missing.Modified != "" {
		t.Fatal(missing, err)
	}
	if byPath["new file.txt"].Status != "?" {
		t.Fatal(changes)
	}
	if deleted, ok := byPath["gone.txt"]; !ok || deleted.Status != "D" {
		t.Fatal(changes)
	} else if diff, err := r.CompareWorktree(dir, deleted); err != nil || diff.Original != "remove me\n" || diff.Modified != "" {
		t.Fatal(diff, err)
	}
	if _, ok := byPath["ignored.txt"]; ok {
		t.Fatal("included ignored file", changes)
	}

	entries, err := r.Tree(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]bool{}
	for _, entry := range entries {
		found[entry.Name] = true
	}
	if !found[".hidden"] || !found["ignored.txt"] || found[".git"] {
		t.Fatal(entries)
	}

	content, err := r.ReadFile(dir, "new file.txt")
	if err != nil || content.Modified != "untracked\n" {
		t.Fatal(content, err)
	}
	if _, err := r.Tree(dir, "../"); err == nil {
		t.Fatal("accepted directory outside repository")
	}
	if _, err := r.ReadFile(dir, "../outside.txt"); err == nil {
		t.Fatal("accepted file outside repository")
	}
}

func TestFileForOpen(t *testing.T) {
	dir := t.TempDir()
	name := "文件 #1.bin"
	write(t, dir, name, strings.Repeat("\x00", maxBlob+1))
	root, err := Root(dir)
	if err != nil {
		t.Fatal(err)
	}
	if path, err := FileForOpen(dir, name); err != nil || path != filepath.Join(root, name) {
		t.Fatalf("large local file: %q, %v", path, err)
	}
	if err := os.Mkdir(filepath.Join(dir, "folder"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{"", "folder", "deleted.txt", "../outside.txt", filepath.Join(dir, name)} {
		if path, err := FileForOpen(dir, rel); err == nil || path != "" {
			t.Errorf("unexpected open target for %q: %q, %v", rel, path, err)
		}
	}
}

func TestFileForOpenSymlinks(t *testing.T) {
	dir, outside := t.TempDir(), t.TempDir()
	write(t, dir, "local.txt", "current")
	write(t, outside, "other.txt", "outside")
	if err := os.Symlink("local.txt", filepath.Join(dir, "link")); err != nil {
		t.Skipf("cannot create symlinks: %v", err)
	}
	if path, err := FileForOpen(dir, "link"); err != nil || filepath.Base(path) != "local.txt" {
		t.Fatalf("local link: %q, %v", path, err)
	}
	if content, err := (&Reader{}).ReadFile(dir, "link"); err != nil || content.Modified != "local.txt" {
		t.Fatalf("link preview: %+v, %v", content, err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "external")); err != nil {
		t.Fatal(err)
	}
	if path, err := FileForOpen(dir, "external/other.txt"); err == nil || path != "" {
		t.Fatalf("external link: %q, %v", path, err)
	}
}

func TestPlainFolder(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "notes.txt", "local")
	t.Setenv("PATH", t.TempDir())
	r := Reader{}
	if ok, err := r.IsRepository(dir); err != nil || ok {
		t.Fatal(ok, err)
	}
	if entries, err := r.Tree(dir, ""); err != nil || len(entries) != 1 || entries[0].Path != "notes.txt" {
		t.Fatal(entries, err)
	}
	if content, err := r.ReadFile(dir, "notes.txt"); err != nil || content.Modified != "local" {
		t.Fatal(content, err)
	}
}

func TestFolderInsideRepository(t *testing.T) {
	parent, run := repo(t)
	write(t, parent, "file.txt", "parent")
	run("add", ".")
	run("commit", "-m", "parent")
	dir, err := os.MkdirTemp(parent, "child")
	if err != nil {
		t.Fatal(err)
	}
	write(t, dir, "file.txt", "child")
	r := Reader{}
	if ok, err := r.IsRepository(dir); err != nil || ok {
		t.Fatal(ok, err)
	}
	if entries, err := r.Tree(dir, ""); err != nil || len(entries) != 1 || entries[0].Path != "file.txt" {
		t.Fatal(entries, err)
	}
	if content, err := r.ReadFile(dir, "file.txt"); err != nil || content.Modified != "child" {
		t.Fatal(content, err)
	}
	if _, err := r.History(dir, 0); err == nil {
		t.Fatal("read parent history")
	}
	if _, err := r.WorktreeStatus(dir); err == nil {
		t.Fatal("read parent changes")
	}
	if _, err := r.RepoStatus(dir); err == nil {
		t.Fatal("read parent tab status")
	}
	if _, err := r.PushStatus(dir); err == nil {
		t.Fatal("read parent push status")
	}
	if _, err := r.PullStatus(dir); err == nil {
		t.Fatal("read parent pull status")
	}
}

func TestLinkedWorktree(t *testing.T) {
	parent, run := repo(t)
	run("commit", "--allow-empty", "-m", "base")
	dir := filepath.Join(t.TempDir(), "linked")
	run("worktree", "add", "-b", "topic", dir)
	r := Reader{}
	for _, path := range []string{parent, dir} {
		if ok, err := r.IsRepository(path); err != nil || !ok {
			t.Fatal(path, ok, err)
		}
	}
	if page, err := r.History(dir, 0); err != nil || page.Branch != "topic" || len(page.Commits) != 1 {
		t.Fatal(page, err)
	}
}

func TestUnbornWorktree(t *testing.T) {
	dir, run := repo(t)
	r := Reader{}
	write(t, dir, "staged.txt", "staged\n")
	run("add", "staged.txt")
	write(t, dir, "loose.txt", "loose\n")
	changes, err := r.WorktreeChanges(dir)
	if err != nil || len(changes) != 2 {
		t.Fatal(changes, err)
	}
	byPath := map[string]Change{}
	for _, change := range changes {
		byPath[change.Path] = change
	}
	if byPath["staged.txt"].Status != "A" || byPath["loose.txt"].Status != "?" {
		t.Fatal(changes)
	}
	diff, err := r.CompareWorktree(dir, byPath["staged.txt"])
	if err != nil || diff.Original != "" || diff.Modified != "staged\n" {
		t.Fatal(diff, err)
	}
}

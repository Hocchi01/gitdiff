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

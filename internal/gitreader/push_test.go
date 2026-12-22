package gitreader

import (
	"os"
	"strings"
	"testing"
)

func pushRepo(t *testing.T) (string, func(...string) string, string) {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	dir, run := repo(t)
	remote := t.TempDir()
	run("init", "--bare", remote)
	run("commit", "--allow-empty", "-m", "base")
	run("remote", "add", "origin", remote)
	run("push", "-u", "origin", "main:release")
	return dir, run, remote
}

func status(t *testing.T, dir string) PushInfo {
	t.Helper()
	info, err := (&Reader{}).PushStatus(dir)
	if err != nil {
		t.Fatal(err)
	}
	return info
}

func TestPushUpstream(t *testing.T) {
	dir, run, remote := pushRepo(t)
	r := Reader{}
	if start := status(t, dir); start.Ahead != 0 || start.Reason != "" || r.Push(dir, start, "") == nil {
		t.Fatal(start)
	}
	run("config", "remote.origin.push", "refs/heads/main:refs/heads/unwanted")
	for range 3 {
		run("commit", "--allow-empty", "-m", "change")
	}
	want := status(t, dir)
	if want.Ahead != 3 || want.Target != "refs/heads/release" || want.Remote != "origin" {
		t.Fatal(want)
	}
	if err := r.Push(dir, want, ""); err != nil {
		t.Fatal(err)
	}
	if got := run("--git-dir", remote, "show-ref"); got != want.Head+" refs/heads/release" {
		t.Fatal(got)
	}
	if end := status(t, dir); end.Ahead != 0 || end.Reason != "" || r.Push(dir, want, "") == nil {
		t.Fatal(end)
	}
}

func TestPushUnavailable(t *testing.T) {
	dir, run := repo(t)
	check := func() {
		t.Helper()
		s := status(t, dir)
		if s.Reason == "" || (&Reader{}).Push(dir, s, "") == nil {
			t.Fatal(s)
		}
	}
	check()
	run("commit", "--allow-empty", "-m", "base")
	check()
	run("checkout", "--detach")
	check()
}

func TestPushChangedTarget(t *testing.T) {
	dir, run, remote := pushRepo(t)
	base := run("rev-parse", "HEAD")
	run("commit", "--allow-empty", "-m", "one")
	initial := status(t, dir)
	check := func() {
		t.Helper()
		if err := (&Reader{}).Push(dir, initial, ""); err == nil || !strings.Contains(err.Error(), "已变化") {
			t.Fatal(err)
		}
	}
	run("checkout", "-b", "topic", "--track", "origin/release")
	run("merge", "--ff-only", "main")
	check()
	run("checkout", "main")
	run("remote", "set-url", "--push", "origin", t.TempDir())
	check()
	run("remote", "set-url", "--push", "origin", remote)
	run("config", "branch.main.merge", "refs/heads/missing")
	check()
	run("config", "branch.main.merge", "refs/heads/release")
	run("commit", "--allow-empty", "-m", "two")
	check()
	if got := run("--git-dir", remote, "rev-parse", "release"); got != base {
		t.Fatal(got)
	}
}

func TestPushRejected(t *testing.T) {
	dir, run, remote := pushRepo(t)
	run("commit", "--allow-empty", "-m", "one")
	run("commit", "--amend", "--allow-empty", "-m", "two")
	other := run("commit-tree", "HEAD^{tree}", "-p", "HEAD^", "-m", "remote")
	run("push", "origin", other+":refs/heads/release")
	s := status(t, dir)
	if s.Ahead != 1 || s.Reason != "" {
		t.Fatal(s)
	}
	if err := (&Reader{}).Push(dir, s, ""); err == nil {
		t.Fatal("expected non-fast-forward rejection")
	}
	if got := run("--git-dir", remote, "rev-parse", "release"); got != other {
		t.Fatal(got)
	}
}

package gitreader

import "testing"

func TestRepoStatus(t *testing.T) {
	dir, run, _ := pushRepo(t)
	r := Reader{}
	check := func(dirty bool, ahead int, unknown bool) {
		t.Helper()
		got, err := r.RepoStatus(dir)
		if err != nil || got.Dirty != dirty || got.Ahead != ahead || (got.Reason != "") != unknown {
			t.Fatalf("tab: %+v, %v", got, err)
		}
		active, err := r.WorktreeStatus(dir)
		if err != nil || active.Dirty != dirty {
			t.Fatalf("worktree: %+v, %v", active, err)
		}
		if push := status(t, dir); push.Ahead != ahead || push.AheadKnown == unknown {
			t.Fatalf("push: %+v", push)
		}
	}
	write(t, dir, ".git/info/exclude", "ignored\n")
	write(t, dir, "ignored", "ignore me")
	check(false, 0, false)
	write(t, dir, "file", "base")
	check(true, 0, false)
	run("add", "file")
	check(true, 0, false)
	run("commit", "-m", "add file")
	check(false, 1, false)
	write(t, dir, "file", "next")
	check(true, 1, false)
	run("add", "file")
	write(t, dir, "file", "base")
	check(true, 1, false)
	run("restore", "--staged", "file")
	run("push", "origin", "HEAD:release")
	check(false, 0, false)
	run("update-ref", "-d", "refs/remotes/origin/release")
	check(false, 0, true)
	run("branch", "--unset-upstream")
	write(t, dir, "another", "untracked")
	check(true, 0, true)
	run("checkout", "--detach")
	check(true, 0, true)
}

func TestRepoStatusBeforeFirstCommit(t *testing.T) {
	dir, _ := repo(t)
	r := Reader{}
	write(t, dir, "new", "pending")
	if got, err := r.RepoStatus(dir); err != nil || got != (TabStatus{Dirty: true}) {
		t.Fatal(got, err)
	}
	if _, err := r.RepoStatus(t.TempDir()); err == nil {
		t.Fatal("expected error for non-repository")
	}
}

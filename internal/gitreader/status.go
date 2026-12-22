package gitreader

type TabStatus struct {
	Dirty  bool
	Ahead  int
	Reason string
}

func hasChanges(dir string) (bool, error) {
	out, err := git(dir, "status", "--porcelain=v1", "-z", "--untracked-files=normal", "--no-renames")
	return len(out) != 0, err
}

// RepoStatus skips history, file details and push configuration for inactive tabs.
func (*Reader) RepoStatus(dir string) (TabStatus, error) {
	dirty, err := hasChanges(dir)
	if err != nil {
		return TabStatus{}, err
	}
	status := TabStatus{Dirty: dirty}
	info, err := upstreamStatus(dir)
	if err != nil {
		status.Reason = "无法读取上游状态"
	} else if !info.AheadKnown {
		status.Reason = info.Reason
	} else {
		status.Ahead = info.Ahead
	}
	return status, nil
}

type WorktreeInfo struct {
	Changes []Change
	Dirty   bool
}

func (r *Reader) WorktreeStatus(dir string) (WorktreeInfo, error) {
	changes, err := r.WorktreeChanges(dir)
	if err != nil {
		return WorktreeInfo{}, err
	}
	dirty := len(changes) > 0
	if !dirty {
		// Staged edits can be undone on disk and disappear from the HEAD diff.
		dirty, err = hasChanges(dir)
	}
	return WorktreeInfo{Changes: changes, Dirty: dirty}, err
}

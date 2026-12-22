package gitreader

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type PushInfo struct {
	Branch        string
	Head          string
	Remote        string
	Target        string
	DestinationID string
	Ahead         int
	AheadKnown    bool
	Behind        int
	BehindKnown   bool
	Reason        string
}

type PullInfo struct {
	Branch        string
	Head          string
	Remote        string
	Target        string
	DestinationID string
	Behind        int
	BehindKnown   bool
	Reason        string
}

// upstreamStatus compares local refs without looking up a push destination.
func upstreamStatus(dir string) (PushInfo, error) {
	var info PushInfo
	ref, err := git(dir, "symbolic-ref", "--quiet", "HEAD")
	if err != nil {
		head, headErr := git(dir, "rev-parse", "--verify", "HEAD")
		if headErr != nil {
			return info, headErr
		}
		info.Branch, info.Head = "HEAD", strings.TrimSpace(string(head))
		info.Reason = "当前处于分离 HEAD 状态"
		return info, nil
	}
	name := strings.TrimSpace(string(ref))
	info.Branch = strings.TrimPrefix(name, "refs/heads/")
	const format = "%(refname)%00%(objectname)%00%(upstream:remotename)%00%(upstream:remoteref)"
	data, err := git(dir, "for-each-ref", "--count=1", "--format="+format, name)
	if err != nil {
		return info, err
	}
	fields := strings.Split(strings.TrimSuffix(string(data), "\n"), "\x00")
	if len(fields) != 4 || fields[0] != name {
		info.AheadKnown = true
		info.Reason = "当前分支还没有提交"
		return info, nil
	}
	info.Head, info.Remote, info.Target = fields[1], fields[2], fields[3]
	if info.Remote == "" || info.Remote == "." || !strings.HasPrefix(info.Target, "refs/heads/") {
		info.Reason = "当前分支未配置远程上游分支"
		return info, nil
	}
	count, err := git(dir, "rev-list", "--count", "@{upstream}..HEAD", "--")
	if err != nil {
		info.Reason = "无法读取本地上游记录，请检查上游分支或执行 git fetch"
		return info, nil
	}
	info.Ahead, err = strconv.Atoi(strings.TrimSpace(string(count)))
	info.AheadKnown = err == nil
	if err != nil {
		return info, err
	}
	count, err = git(dir, "rev-list", "--count", "HEAD..@{upstream}", "--")
	if err != nil {
		info.Reason = "无法读取本地上游记录，请检查上游分支或执行 git fetch"
		return info, nil
	}
	info.Behind, err = strconv.Atoi(strings.TrimSpace(string(count)))
	info.BehindKnown = err == nil
	return info, err
}

// PullStatus uses only local refs and the fetch URL identity.
func (*Reader) PullStatus(dir string) (PullInfo, error) {
	status, err := upstreamStatus(dir)
	info := PullInfo{Branch: status.Branch, Head: status.Head, Remote: status.Remote, Target: status.Target,
		Behind: status.Behind, BehindKnown: status.BehindKnown, Reason: status.Reason}
	if err != nil || info.Reason != "" {
		return info, err
	}
	urls, err := git(dir, "remote", "get-url", "--all", "--", info.Remote)
	if err != nil {
		return info, err
	}
	if strings.Contains(strings.TrimSuffix(string(urls), "\n"), "\n") {
		info.Reason = "远程仓库配置了多个拉取地址，请在终端确认目标"
		return info, nil
	}
	info.DestinationID = fmt.Sprintf("%x", sha256.Sum256(urls))
	return info, nil
}

func (r *Reader) Pull(dir string, expected PullInfo, proxy string) error {
	current, err := r.PullStatus(dir)
	if err != nil {
		return err
	}
	if current != expected {
		return errors.New("分支、提交或上游已变化，请刷新后重新拉取")
	}
	if current.Reason != "" {
		return errors.New(current.Reason)
	}
	urls, err := git(dir, "remote", "get-url", "--all", "--", current.Remote)
	if err != nil {
		return err
	}
	if fmt.Sprintf("%x", sha256.Sum256(urls)) != current.DestinationID {
		return errors.New("拉取地址已变化，请刷新后重新拉取")
	}
	env, args, err := proxyOptions(strings.TrimSpace(string(urls)), current.Remote, proxy)
	if err != nil {
		return err
	}
	target := strings.TrimPrefix(current.Target, "refs/heads/")
	args = append(args, "pull", "--ff-only", "--no-rebase", "--no-autostash", "--", current.Remote, target)
	_, err = runGit(dir, 2*time.Minute, env, args...)
	return err
}

// PushStatus uses only local refs. Never send the potentially credentialed URL to the UI.
func (*Reader) PushStatus(dir string) (PushInfo, error) {
	info, err := upstreamStatus(dir)
	if err != nil || info.Reason != "" {
		return info, err
	}
	urls, err := git(dir, "remote", "get-url", "--push", "--all", "--", info.Remote)
	if err != nil {
		return info, err
	}
	if strings.Contains(strings.TrimSuffix(string(urls), "\n"), "\n") {
		info.Reason = "远程仓库配置了多个推送地址，请在终端确认目标"
		return info, nil
	}
	info.DestinationID = fmt.Sprintf("%x", sha256.Sum256(urls))
	return info, nil
}

func (r *Reader) Push(dir string, expected PushInfo, proxy string) error {
	current, err := r.PushStatus(dir)
	if err != nil {
		return err
	}
	if current != expected {
		return errors.New("分支、提交或上游已变化，请刷新后重新推送")
	}
	if current.Reason != "" {
		return errors.New(current.Reason)
	}
	if current.Ahead == 0 {
		return errors.New("没有待推送的提交")
	}
	urls, err := git(dir, "remote", "get-url", "--push", "--all", "--", current.Remote)
	if err != nil {
		return err
	}
	if fmt.Sprintf("%x", sha256.Sum256(urls)) != current.DestinationID {
		return errors.New("推送地址已变化，请刷新后重新推送")
	}
	env, args, err := proxyOptions(strings.TrimSpace(string(urls)), current.Remote, proxy)
	if err != nil {
		return err
	}
	// Pin the source even if another Git client switches branches during push.
	args = append(args, "-c", "remote."+current.Remote+".mirror=false",
		"push", "--no-follow-tags", "--recurse-submodules=no", "--", current.Remote,
		current.Head+":"+current.Target)
	_, err = runGit(dir, 2*time.Minute, env, args...)
	return err
}

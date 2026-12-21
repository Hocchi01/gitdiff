// Package gitreader reads local Git objects without checking out files.
package gitreader

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

type Reader struct{}

type Commit struct {
	Hash    string
	Subject string
	Author  string
	Date    string
}

type Page struct {
	Branch  string
	Commits []Commit
	More    bool
}

type Change struct {
	Path    string
	OldPath string
	Status  string
	Before  string
	After   string
	OldMode string
	Mode    string
}

type Content struct {
	Original string
	Modified string
	Notice   string
}

const pageSize = 60
const maxBlob = 2 << 20

var objectID = regexp.MustCompile("^(?:[a-f0-9]{40}|[a-f0-9]{64})$")

func git(dir string, args ...string) ([]byte, error) {
	if !filepath.IsAbs(dir) {
		return nil, errors.New("请选择本地仓库目录")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", append([]string{"--no-pager", "-c", "color.ui=false", "-c", "log.showSignature=false"}, args...)...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_OPTIONAL_LOCKS=0", "GIT_TERMINAL_PROMPT=0", "GIT_NO_LAZY_FETCH=1")
	configure(cmd)
	data, err := cmd.Output()
	if ctx.Err() != nil {
		return nil, errors.New("Git 查询超时，请重试")
	}
	if errors.Is(err, exec.ErrNotFound) {
		return nil, errors.New("未找到 Git，请安装 Git 并加入 PATH")
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) && len(exit.Stderr) > 0 {
		return nil, errors.New(strings.TrimSpace(string(exit.Stderr)))
	}
	return data, err
}

func Root(dir string) (string, error) {
	out, err := git(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", err
	}
	return filepath.FromSlash(strings.TrimSuffix(string(out), "\n")), nil
}

func (*Reader) History(dir string, skip int) (Page, error) {
	page := Page{Commits: []Commit{}}
	if skip < 0 {
		return page, errors.New("无效的分页位置")
	}
	branch, err := git(dir, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		// An unborn branch has a symbolic name but no commit yet.
		name, nameErr := git(dir, "symbolic-ref", "--short", "HEAD")
		if nameErr != nil {
			return page, err
		}
		page.Branch = strings.TrimSpace(string(name))
		return page, nil
	}
	page.Branch = strings.TrimSpace(string(branch))
	data, err := git(dir, "log", "-z", "--format=%H%x00%s%x00%an%x00%aI", "--skip="+strconv.Itoa(skip), "-n", strconv.Itoa(pageSize+1), "HEAD", "--")
	if err != nil {
		return page, err
	}
	fields := bytes.Split(bytes.TrimSuffix(data, []byte{0}), []byte{0})
	for len(fields) >= 4 {
		if len(page.Commits) == pageSize {
			page.More = true
			break
		}
		page.Commits = append(page.Commits, Commit{string(fields[0]), string(fields[1]), string(fields[2]), string(fields[3])})
		fields = fields[4:]
	}
	return page, nil
}

func (*Reader) Changes(dir, hash string) ([]Change, error) {
	if !objectID.MatchString(hash) {
		return nil, errors.New("无效的提交 ID")
	}
	rev, err := git(dir, "rev-list", "--parents", "-n", "1", hash, "--")
	if err != nil {
		return nil, err
	}
	ids := strings.Fields(string(rev))
	args := []string{"diff-tree", "--no-commit-id", "--raw", "--no-abbrev", "-r", "-z", "-M", "--root"}
	if len(ids) > 1 {
		args = append(args, ids[1])
	} // Compare merges with their first parent.
	data, err := git(dir, append(args, hash, "--")...)
	if err != nil {
		return nil, err
	}
	return parseChanges(data)
}

func parseChanges(data []byte) ([]Change, error) {
	changes := []Change{}
	fields := bytes.Split(data, []byte{0})
	for len(fields) > 1 {
		meta := strings.Fields(string(fields[0]))
		if len(meta) != 5 || len(fields) < 3 {
			return nil, errors.New("无法解析 Git 变更")
		}
		c := Change{OldMode: strings.TrimPrefix(meta[0], ":"), Mode: meta[1], Before: meta[2], After: meta[3], Status: meta[4][:1], Path: string(fields[1])}
		fields = fields[2:]
		if c.Status == "R" || c.Status == "C" {
			if len(fields) < 2 {
				return nil, errors.New("无法解析重命名路径")
			}
			c.OldPath, c.Path = c.Path, string(fields[0])
			fields = fields[1:]
		}
		changes = append(changes, c)
	}
	return changes, nil
}

func blob(dir, id string) (string, error) {
	if !objectID.MatchString(id) {
		return "", errors.New("无效的文件对象 ID")
	}
	if strings.Trim(id, "0") == "" {
		return "", nil
	}
	size, err := git(dir, "cat-file", "-s", id)
	if err != nil {
		return "", err
	}
	n, err := strconv.ParseInt(strings.TrimSpace(string(size)), 10, 64)
	if err != nil {
		return "", err
	}
	if n > maxBlob {
		return "", fmt.Errorf("文件超过 %d MiB，已跳过预览", maxBlob>>20)
	}
	data, err := git(dir, "cat-file", "blob", id)
	if err != nil {
		return "", err
	}
	if bytes.IndexByte(data, 0) >= 0 || !utf8.Valid(data) {
		return "", errors.New("二进制或非 UTF-8 文件，已跳过预览")
	}
	return string(data), nil
}

func (*Reader) Compare(dir string, file Change) (Content, error) {
	if file.Mode == "160000" || file.OldMode == "160000" {
		return Content{Notice: "子模块提交发生变更"}, nil
	}
	before, err := blob(dir, file.Before)
	if err != nil {
		return Content{}, err
	}
	after, err := blob(dir, file.After)
	if err != nil {
		return Content{}, err
	}
	result := Content{Original: before, Modified: after}
	if before == after {
		result.Notice = "文件内容没有差异"
	}
	return result, nil
}

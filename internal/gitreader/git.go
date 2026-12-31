// Package gitreader reads local Git objects without checking out files.
package gitreader

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"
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
	Original      string
	Modified      string
	Notice        string
	ImageData     string
	OriginalImage string
	ModifiedImage string
}

type Entry struct {
	Path   string
	Name   string
	IsDir  bool
	IsLink bool
}

const pageSize = 60
const maxBlob = 2 << 20

var objectID = regexp.MustCompile("^(?:[a-f0-9]{40}|[a-f0-9]{64})$")

func git(dir string, args ...string) ([]byte, error) {
	return runGit(dir, 20*time.Second, nil, args...)
}

func runGit(dir string, timeout time.Duration, env []string, args ...string) ([]byte, error) {
	if !filepath.IsAbs(dir) {
		return nil, errors.New("请选择本地仓库目录")
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	// Pin every operation to this directory, even if .git disappears between refreshes.
	cmd := exec.CommandContext(ctx, "git", append([]string{"--git-dir=.git", "--work-tree=.", "--no-pager", "-c", "color.ui=false", "-c", "log.showSignature=false"}, args...)...)
	cmd.Dir = dir
	cmd.WaitDelay = 2 * time.Second
	cmd.Env = append(os.Environ(), "GIT_OPTIONAL_LOCKS=0", "GIT_TERMINAL_PROMPT=0", "GIT_NO_LAZY_FETCH=1")
	cmd.Env = append(cmd.Env, env...)
	configure(cmd)
	data, err := cmd.Output()
	if ctx.Err() != nil {
		return nil, fmt.Errorf("Git 操作超时，请刷新后检查状态：%w", ctx.Err())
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

// Root resolves the selected folder without searching its ancestors for Git.
func Root(dir string) (string, error) {
	if !filepath.IsAbs(dir) {
		return "", errors.New("请选择本地目录")
	}
	root, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(root)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", errors.New("目标不是目录")
	}
	return root, nil
}

func (*Reader) IsRepository(dir string) (bool, error) {
	root, err := Root(dir)
	if err != nil {
		return false, err
	}
	// Linked worktrees and submodules use a .git file.
	info, err := os.Stat(filepath.Join(root, ".git"))
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return info.IsDir() || info.Mode().IsRegular(), nil
}

// Tree returns one directory level relative to the selected folder.
func (*Reader) Tree(dir, rel string) ([]Entry, error) {
	root, err := Root(dir)
	if err != nil {
		return nil, err
	}
	clean := filepath.Clean(filepath.FromSlash(rel))
	if clean == "." {
		clean = ""
	}
	if filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return nil, errors.New("无效的目录路径")
	}
	dirPath := filepath.Join(root, clean)
	realPath, err := filepath.EvalSymlinks(dirPath)
	if err != nil {
		return nil, err
	}
	relReal, err := filepath.Rel(root, realPath)
	if err != nil || relReal == ".." || strings.HasPrefix(relReal, ".."+string(filepath.Separator)) {
		return nil, errors.New("目录位于所选目录之外")
	}
	info, err := os.Stat(realPath)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, errors.New("目标不是目录")
	}
	items, err := os.ReadDir(realPath)
	if err != nil {
		return nil, err
	}
	entries := make([]Entry, 0, len(items))
	for _, item := range items {
		if item.Name() == ".git" {
			continue
		}
		itemInfo, err := item.Info()
		if err != nil {
			continue
		}
		path := filepath.ToSlash(filepath.Join(clean, item.Name()))
		entries = append(entries, Entry{Path: path, Name: item.Name(), IsDir: item.IsDir(), IsLink: itemInfo.Mode()&os.ModeSymlink != 0})
	}
	sort.SliceStable(entries, func(i, j int) bool {
		if entries[i].IsDir != entries[j].IsDir {
			return entries[i].IsDir
		}
		return strings.ToLower(entries[i].Name) < strings.ToLower(entries[j].Name)
	})
	return entries, nil
}

func resolveFile(dir, rel string, followLink bool) (string, os.FileInfo, error) {
	root, err := Root(dir)
	if err != nil {
		return "", nil, err
	}
	clean := filepath.Clean(filepath.FromSlash(rel))
	if clean == "." || !filepath.IsLocal(clean) {
		return "", nil, errors.New("无效的文件路径")
	}
	path := filepath.Join(root, clean)
	if !followLink {
		info, err := os.Lstat(path)
		if err != nil || info.Mode()&os.ModeSymlink != 0 {
			return path, info, err
		}
	}
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", nil, err
	}
	relReal, err := filepath.Rel(root, real)
	if err != nil || !filepath.IsLocal(relReal) {
		return "", nil, errors.New("文件位于所选目录之外")
	}
	info, err := os.Stat(real)
	return real, info, err
}

// FileForOpen resolves a local file without applying preview size or format limits.
func FileForOpen(dir, rel string) (string, error) {
	path, info, err := resolveFile(dir, rel, true)
	if errors.Is(err, os.ErrNotExist) {
		return "", errors.New("找不到本地文件，可能已删除或重命名")
	}
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", errors.New("只能打开普通文件")
	}
	return path, nil
}

// ReadFile returns the current on-disk contents of a file in the selected folder.
func (*Reader) ReadFile(dir, rel string) (Content, error) {
	path, info, err := resolveFile(dir, rel, false)
	if errors.Is(err, os.ErrNotExist) {
		return Content{Notice: "找不到此文件，可能已删除或重命名"}, nil
	}
	if err != nil {
		return Content{}, err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		target, err := os.Readlink(path)
		if err != nil {
			return Content{}, err
		}
		if !utf8.ValidString(target) {
			return Content{Notice: "符号链接目标不是 UTF-8 文本，已跳过预览"}, nil
		}
		return Content{Modified: target}, nil
	}
	if !info.Mode().IsRegular() {
		return Content{Notice: "此文件类型不支持预览"}, nil
	}
	if info.Size() > maxBlob {
		return Content{}, fmt.Errorf("文件超过 %d MiB，已跳过预览", maxBlob>>20)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Content{}, err
	}
	if len(data) > maxBlob {
		return Content{}, fmt.Errorf("文件超过 %d MiB，已跳过预览", maxBlob>>20)
	}
	return preview(data)
}

// preview displays raster images directly and retains the existing safe text path.
func preview(data []byte) (Content, error) {
	if bytes.IndexByte(data, 0) < 0 && utf8.Valid(data) {
		return Content{Modified: string(data)}, nil
	}
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width <= 0 || config.Height <= 0 || int64(config.Width)*int64(config.Height) > 40_000_000 {
		return Content{Notice: "图片格式无效或尺寸过大，已跳过预览"}, nil
	}
	mediaType := map[string]string{
		"png": "image/png", "jpeg": "image/jpeg", "gif": "image/gif",
		"webp": "image/webp", "bmp": "image/bmp", "tiff": "image/tiff",
	}[format]
	if mediaType == "" {
		return Content{Notice: "不支持此图片格式的预览"}, nil
	}
	return Content{ImageData: "data:" + mediaType + ";base64," + base64.StdEncoding.EncodeToString(data)}, nil
}

// WorktreeChanges compares HEAD with the final on-disk state, including staged
// and unstaged changes, then adds untracked non-ignored files.
func (*Reader) WorktreeChanges(dir string) ([]Change, error) {
	root, err := Root(dir)
	if err != nil {
		return nil, err
	}
	if _, err := git(root, "rev-parse", "--verify", "HEAD"); err != nil {
		if _, branchErr := git(root, "symbolic-ref", "--short", "HEAD"); branchErr != nil {
			return nil, err
		}
		return unbornChanges(root)
	}
	data, err := git(root, "diff", "--no-ext-diff", "--raw", "--no-abbrev", "-z", "-M", "HEAD", "--")
	if err != nil {
		return nil, err
	}
	changes, err := parseChanges(data)
	if err != nil {
		return nil, err
	}
	for i := range changes {
		c := &changes[i]
		if c.Status != "D" {
			c.After = "worktree"
		}
	}
	untracked, err := untrackedChanges(root)
	if err != nil {
		return nil, err
	}
	return append(changes, untracked...), nil
}

func untrackedChanges(dir string) ([]Change, error) {
	data, err := git(dir, "ls-files", "--others", "--exclude-standard", "-z")
	if err != nil {
		return nil, err
	}
	changes := []Change{}
	for _, path := range bytes.Split(bytes.TrimSuffix(data, []byte{0}), []byte{0}) {
		if len(path) == 0 {
			continue
		}
		changes = append(changes, Change{Path: string(path), Status: "?", After: "worktree"})
	}
	return changes, nil
}

func unbornChanges(dir string) ([]Change, error) {
	data, err := git(dir, "ls-files", "-z")
	if err != nil {
		return nil, err
	}
	changes := []Change{}
	for _, path := range bytes.Split(bytes.TrimSuffix(data, []byte{0}), []byte{0}) {
		if len(path) == 0 {
			continue
		}
		change := Change{Path: string(path), Status: "A", After: "worktree"}
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(change.Path))); errors.Is(err, os.ErrNotExist) {
			change.Status = "D"
		}
		changes = append(changes, change)
	}
	untracked, err := untrackedChanges(dir)
	if err != nil {
		return nil, err
	}
	return append(changes, untracked...), nil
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

func previewBlob(data []byte) (Content, error) {
	content, err := preview(data)
	if err != nil {
		return Content{}, err
	}
	if content.Notice != "" {
		return Content{}, errors.New(content.Notice)
	}
	return content, nil
}

func blobBytes(dir, id string) ([]byte, error) {
	if !objectID.MatchString(id) {
		return nil, errors.New("无效的文件对象 ID")
	}
	if strings.Trim(id, "0") == "" {
		return nil, nil
	}
	size, err := git(dir, "cat-file", "-s", id)
	if err != nil {
		return nil, err
	}
	n, err := strconv.ParseInt(strings.TrimSpace(string(size)), 10, 64)
	if err != nil {
		return nil, err
	}
	if n > maxBlob {
		return nil, fmt.Errorf("文件超过 %d MiB，已跳过预览", maxBlob>>20)
	}
	data, err := git(dir, "cat-file", "blob", id)
	if err != nil {
		return nil, err
	}
	if len(data) > maxBlob {
		return nil, fmt.Errorf("文件超过 %d MiB，已跳过预览", maxBlob>>20)
	}
	return data, nil
}

func (*Reader) Compare(dir string, file Change) (Content, error) {
	if file.Mode == "160000" || file.OldMode == "160000" {
		return Content{Notice: "子模块提交发生变更"}, nil
	}
	before, err := blobBytes(dir, file.Before)
	if err != nil {
		return Content{}, err
	}
	after, err := blobBytes(dir, file.After)
	if err != nil {
		return Content{}, err
	}
	old, err := previewBlob(before)
	if err != nil {
		return Content{}, err
	}
	current, err := previewBlob(after)
	if err != nil {
		return Content{}, err
	}
	result := Content{Original: old.Modified, Modified: current.Modified, OriginalImage: old.ImageData, ModifiedImage: current.ImageData}
	if bytes.Equal(before, after) {
		result.Notice = "文件内容没有差异"
	}
	return result, nil
}

func (*Reader) CompareWorktree(dir string, file Change) (Content, error) {
	if file.Mode == "160000" || file.OldMode == "160000" {
		return Content{Notice: "子模块提交发生变更"}, nil
	}
	before := ""
	beforeImage := ""
	if file.Before != "" {
		data, err := blobBytes(dir, file.Before)
		if err != nil {
			return Content{}, err
		}
		old, err := preview(data)
		if err != nil {
			return Content{}, err
		}
		if old.Notice != "" {
			return old, nil
		}
		before = old.Modified
		beforeImage = old.ImageData
	}
	if file.Status != "D" {
		current, err := (&Reader{}).ReadFile(dir, file.Path)
		if err != nil {
			return Content{}, err
		}
		if current.Notice != "" {
			return current, nil
		}
		result := Content{Original: before, Modified: current.Modified, OriginalImage: beforeImage, ModifiedImage: current.ImageData}
		if before == current.Modified && beforeImage == current.ImageData {
			result.Notice = "文件内容没有差异"
		}
		return result, nil
	}
	return Content{Original: before, OriginalImage: beforeImage}, nil
}

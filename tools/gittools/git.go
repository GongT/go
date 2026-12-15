package gittools

import (
	"bytes"
	"encoding/hex"
	stderrors "errors"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"github.com/gongt/go/internal/errors"
	"github.com/gongt/go/x/system/fpath"
	"github.com/gongt/go/x/system/fsys"
)

type gitCommander struct {
	GitBin     string // Git 可执行文件路径，默认 git
	Submodules bool   // 是否同步子模块，默认 true
	Depth      int    // 获取深度，默认 5，设为 0 表示完整历史

	info GitInfo
	dest *fpath.IPath
}

type GitInfo struct {
	Branch  string // 分支、标签或完整提交哈希，为空时使用远程默认分支
	RepoUrl string // 仓库 URL 或 GitHub 用户名/仓库名
}

func isUserRepo(repoURL string) bool {
	parts := strings.Split(repoURL, "/")
	if len(parts) != 2 {
		return false
	}
	for _, part := range parts {
		if part == "" || part == "." || part == ".." {
			return false
		}
		for _, c := range part {
			if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_' || c == '.') {
				return false
			}
		}
	}
	return true
}

// NewGit 创建仓库下载器。
func NewGit(info GitInfo, dest *fpath.IPath) *gitCommander {
	if isUserRepo(info.RepoUrl) {
		info.RepoUrl = "https://github.com/" + info.RepoUrl
	}

	return &gitCommander{
		GitBin:     "git",
		Submodules: true,
		Depth:      5,

		info: info,
		dest: dest,
	}
}

func IsCommitId(id string) bool {
	if len(id) != 40 && len(id) != 64 {
		return false
	}
	_, err := hex.DecodeString(id)
	return err == nil
}

func (g *gitCommander) git(args ...string) (string, error) {
	output, err := g.gitRaw(args...)
	return strings.TrimSpace(string(output)), err
}

func (g *gitCommander) gitRaw(args ...string) ([]byte, error) {
	cmd := exec.Command(g.GitBin, args...)
	cmd.Dir = g.dest.Raw()
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		switch key {
		case "GIT_DIR", "GIT_WORK_TREE", "GIT_COMMON_DIR", "GIT_INDEX_FILE", "GIT_OBJECT_DIRECTORY", "GIT_ALTERNATE_OBJECT_DIRECTORIES", "GIT_NAMESPACE":
			continue
		}
		cmd.Env = append(cmd.Env, entry)
	}
	output, err := cmd.Output()
	if err != nil {
		return nil, errors.Extend(err, "执行 git %s 失败：%s", args[0], strings.TrimSpace(stderr.String()))
	}
	return output, nil
}

func gitExitCode(err error, code int) bool {
	var exitErr *exec.ExitError
	return stderrors.As(err, &exitErr) && exitErr.ExitCode() == code
}

func (g *gitCommander) prepare() (bool, error) {
	if g.dest == nil || g.info.RepoUrl == "" || g.GitBin == "" || g.Depth < 0 {
		return false, errors.NewAnonymous("仓库地址、目标路径或 Git 参数无效")
	}
	if _, err := exec.LookPath(g.GitBin); err != nil {
		return false, errors.Extend(err, "查找 Git 可执行文件失败")
	}
	if err := fsys.EnsureDirExists(g.dest); err != nil {
		return false, err
	}
	destInfo, err := os.Stat(g.dest.Raw())
	if err != nil {
		return false, errors.Extend(err, "检查目标目录失败，路径=%s", g.dest.Raw())
	}
	_, err = os.Lstat(g.dest.Join(".git").Raw())
	if err != nil && !os.IsNotExist(err) {
		return false, errors.Extend(err, "检查 Git 元数据失败，路径=%s", g.dest.Raw())
	}
	if err == nil {
		root, rootErr := g.git("rev-parse", "--show-toplevel")
		if rootErr == nil {
			rootInfo, statErr := os.Stat(root)
			if statErr != nil {
				return false, errors.Extend(statErr, "检查 Git 工作区根目录失败，路径=%s", root)
			}
			if os.SameFile(destInfo, rootInfo) {
				remote, remoteErr := g.git("config", "--local", "--get-all", "remote.origin.url")
				if remoteErr == nil && remote == g.info.RepoUrl {
					return true, nil
				}
				if remoteErr != nil && !gitExitCode(remoteErr, 1) {
					return false, errors.Extend(remoteErr, "读取 origin 地址失败")
				}
			}
		} else if !gitExitCode(rootErr, 128) {
			return false, errors.Extend(rootErr, "检查 Git 工作区失败")
		}
	}
	if err := fsys.EnsureEmptyDir(g.dest); err != nil {
		return false, errors.Extend(err, "清空目标目录失败，路径=%s", g.dest.Raw())
	}
	args := []string{"clone", "--no-checkout", "--no-single-branch"}
	if g.Depth > 0 {
		args = append(args, "--depth", strconv.Itoa(g.Depth))
	}
	args = append(args, "--", g.info.RepoUrl, ".")
	if _, err := g.git(args...); err != nil {
		return false, errors.Extend(err, "克隆仓库失败，路径=%s", g.dest.Raw())
	}
	return false, nil
}

func (g *gitCommander) hasRef(ref string) (bool, error) {
	_, err := g.git("show-ref", "--verify", "--quiet", ref)
	if err == nil {
		return true, nil
	}
	if gitExitCode(err, 1) {
		return false, nil
	}
	return false, err
}

func (g *gitCommander) fetchArgs() ([]string, error) {
	args := []string{"fetch", "--force", "--prune", "--no-recurse-submodules"}
	if g.Depth > 0 {
		args = append(args, "--depth", strconv.Itoa(g.Depth))
	} else {
		shallow, err := g.git("rev-parse", "--is-shallow-repository")
		if err != nil {
			return nil, err
		}
		if shallow == "true" {
			args = append(args, "--unshallow")
		}
	}
	return args, nil
}

// Download 使目标目录与远程版本一致。无效仓库或 origin 不匹配时会清空目标目录，
// 有效仓库会丢弃本地修改并删除未跟踪及忽略的文件，但不会删除目标目录本身。
// 同名分支优先于标签；分支重置到远程位置，标签和提交以 detached HEAD 检出。
func (g *gitCommander) Download() error {
	existing, err := g.prepare()
	if err != nil {
		return err
	}
	if existing {
		for _, args := range [][]string{
			{"submodule", "foreach", "--recursive", "git reset --hard"},
			{"submodule", "foreach", "--recursive", "git clean -ffdx"},
			{"reset", "--hard"},
			{"clean", "-ffdx"},
		} {
			if _, err := g.git(args...); err != nil {
				return errors.Extend(err, "清理工作区失败，路径=%s", g.dest.Raw())
			}
		}
	}

	args, err := g.fetchArgs()
	if err != nil {
		return err
	}
	args = append(args, "--", "origin", "+refs/heads/*:refs/remotes/origin/*", "+refs/tags/*:refs/tags/*")
	if _, err := g.git(args...); err != nil {
		return errors.Extend(err, "获取远程分支和标签失败")
	}

	ref := g.info.Branch
	if ref == "" {
		output, err := g.git("ls-remote", "--symref", "origin", "HEAD")
		if err != nil {
			return errors.Extend(err, "读取远程默认分支失败")
		}
		for _, line := range strings.Split(output, "\n") {
			if name, ok := strings.CutPrefix(line, "ref: refs/heads/"); ok {
				if branch, found := strings.CutSuffix(name, "\tHEAD"); found {
					ref = branch
					break
				}
			}
		}
		if ref == "" {
			return errors.NewAnonymous("远程仓库没有默认分支")
		}
	}

	branchRef := "refs/remotes/origin/" + ref
	branch, err := g.hasRef(branchRef)
	if err != nil {
		return err
	}
	if branch {
		_, err = g.git("checkout", "--force", "-B", ref, branchRef, "--")
	} else {
		tagRef := "refs/tags/" + ref
		tag, refErr := g.hasRef(tagRef)
		if refErr != nil {
			return refErr
		}
		if !tag {
			if !IsCommitId(ref) {
				return errors.NewAnonymous("远程分支、标签或提交不存在：%s", ref)
			}
			commitArgs := []string{"fetch", "--no-recurse-submodules"}
			if g.Depth > 0 {
				commitArgs = append(commitArgs, "--depth", strconv.Itoa(g.Depth))
			}
			commitArgs = append(commitArgs, "--", "origin", ref)
			if _, err := g.git(commitArgs...); err != nil {
				return errors.Extend(err, "获取指定提交失败，提交=%s", ref)
			}
			tagRef = "FETCH_HEAD"
		}
		_, err = g.git("checkout", "--force", "--detach", tagRef, "--")
	}
	if err != nil {
		return errors.Extend(err, "检出指定版本失败，版本=%s", ref)
	}
	if _, err := g.git("clean", "-ffdx"); err != nil {
		return errors.Extend(err, "清理检出后遗留的文件失败")
	}
	if g.Submodules {
		if _, err := g.git("submodule", "sync", "--recursive"); err != nil {
			return errors.Extend(err, "同步子模块地址失败")
		}
		args := []string{"submodule", "update", "--init", "--recursive", "--checkout", "--force"}
		if g.Depth > 0 {
			args = append(args, "--depth", strconv.Itoa(g.Depth))
		}
		if _, err := g.git(args...); err != nil {
			return errors.Extend(err, "更新子模块失败")
		}
	}
	return nil
}

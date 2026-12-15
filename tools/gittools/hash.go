package gittools

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"os"

	"github.com/gongt/go/internal/errors"
	"github.com/gongt/go/x/system/fpath"
)

func appendHashField(dst, field []byte) []byte {
	dst = binary.BigEndian.AppendUint64(dst, uint64(len(field)))
	return append(dst, field...)
}

func (g *gitCommander) Hash() (string, error) {
	if g.dest == nil || g.GitBin == "" {
		return "", errors.NewAnonymous("目标路径或 Git 参数无效")
	}
	root, err := g.git("rev-parse", "--show-toplevel")
	if err != nil {
		return "", errors.Extend(err, "读取 Git 工作区根目录失败")
	}
	rootInfo, err := os.Stat(root)
	if err != nil {
		return "", errors.Extend(err, "检查 Git 工作区根目录失败，路径=%s", root)
	}
	destInfo, err := os.Stat(g.dest.Raw())
	if err != nil {
		return "", errors.Extend(err, "检查目标目录失败，路径=%s", g.dest.Raw())
	}
	if !os.SameFile(rootInfo, destInfo) {
		return "", errors.NewAnonymous("目标目录不是 Git 工作区根目录，路径=%s", g.dest.Raw())
	}
	remote, err := g.git("config", "--local", "--get-all", "remote.origin.url")
	if err != nil {
		return "", errors.Extend(err, "读取 origin 地址失败")
	}
	if remote == "" {
		return "", errors.NewAnonymous("origin 地址为空")
	}
	commit, err := g.git("rev-parse", "--verify", "HEAD^{commit}")
	if err != nil {
		return "", errors.Extend(err, "读取当前提交失败")
	}
	data := appendHashField(nil, []byte(remote))
	data = appendHashField(data, []byte(commit))
	data, err = g.appendWorktreeState(data)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

func (g *gitCommander) appendWorktreeState(data []byte) ([]byte, error) {
	status, err := g.gitRaw("status", "--porcelain=v1", "-z", "--untracked-files=all", "--ignore-submodules=none", "--no-renames")
	if err != nil {
		return nil, errors.Extend(err, "读取工作区状态失败，路径=%s", g.dest.Raw())
	}
	if len(status) == 0 {
		return data, nil
	}
	index, err := g.gitRaw("ls-files", "--stage", "-z")
	if err != nil {
		return nil, errors.Extend(err, "读取暂存区失败，路径=%s", g.dest.Raw())
	}
	data = appendHashField(data, status)
	data = appendHashField(data, index)
	for _, entry := range bytes.Split(status, []byte{0}) {
		if len(entry) == 0 {
			continue
		}
		if len(entry) < 4 || entry[2] != ' ' {
			return nil, errors.NewAnonymous("Git 工作区状态格式无效，路径=%s", g.dest.Raw())
		}
		path := g.dest.Join(string(entry[3:]))
		data, err = g.appendPathState(data, path)
		if err != nil {
			return nil, err
		}
	}
	return data, nil
}

func (g *gitCommander) appendPathState(data []byte, path *fpath.IPath) ([]byte, error) {
	info, err := os.Lstat(path.Raw())
	if os.IsNotExist(err) {
		return appendHashField(data, []byte("missing")), nil
	}
	if err != nil {
		return nil, errors.Extend(err, "检查变更文件失败，路径=%s", path.Raw())
	}
	if info.Mode()&os.ModeSymlink != 0 {
		target, err := os.Readlink(path.Raw())
		if err != nil {
			return nil, errors.Extend(err, "读取变更的符号链接失败，路径=%s", path.Raw())
		}
		data = appendHashField(data, []byte("symlink"))
		return appendHashField(data, []byte(target)), nil
	}
	if info.IsDir() {
		data = appendHashField(data, []byte("directory"))
		_, err := os.Lstat(path.Join(".git").Raw())
		if os.IsNotExist(err) {
			return data, nil
		}
		if err != nil {
			return nil, errors.Extend(err, "检查嵌套仓库失败，路径=%s", path.Raw())
		}
		child := &gitCommander{GitBin: g.GitBin, dest: path}
		commit, err := child.git("rev-parse", "--verify", "HEAD^{commit}")
		if err != nil {
			return nil, errors.Extend(err, "读取嵌套仓库的提交失败，路径=%s", path.Raw())
		}
		data = appendHashField(data, []byte(commit))
		data, err = child.appendWorktreeState(data)
		return data, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.NewAnonymous("不支持变更文件的类型，路径=%s", path.Raw())
	}
	content, err := os.ReadFile(path.Raw())
	if err != nil {
		return nil, errors.Extend(err, "读取变更文件失败，路径=%s", path.Raw())
	}
	if info.Mode().Perm()&0111 != 0 {
		data = appendHashField(data, []byte("executable"))
	} else {
		data = appendHashField(data, []byte("file"))
	}
	sum := sha256.Sum256(content)
	return appendHashField(data, sum[:]), nil
}

package gittools

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"os"
	"testing"

	"github.com/gongt/go/internal/myenv/mytest"
	"github.com/gongt/go/x/system/fpath"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testHash(t *testing.T, g *gitCommander) string {
	t.Helper()
	value, err := g.Hash()
	require.NoError(t, err)
	return value
}

func TestHashRepositoryState(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 干净仓库的哈希只包含实际 origin 和当前提交，并且与检出目录无关。
	source, _, _, _ := testRepo(t)
	testWrite(t, source, ".gitignore", "ignored\n")
	testGit(t, source, "add", ".gitignore")
	testGit(t, source, "commit", "-m", "ignore")
	remote := testURL(source)
	dest := fpath.INew(t.TempDir()).Join("repo")
	g := NewGit(GitInfo{RepoUrl: remote}, dest)
	require.NoError(t, g.Download())
	clean := testHash(t, g)
	commit := testGit(t, dest.Raw(), "rev-parse", "HEAD")
	expected := binary.BigEndian.AppendUint64(nil, uint64(len(remote)))
	expected = append(expected, remote...)
	expected = binary.BigEndian.AppendUint64(expected, uint64(len(commit)))
	expected = append(expected, commit...)
	digest := sha256.Sum256(expected)
	assert.Equal(t, hex.EncodeToString(digest[:]), clean)
	other := NewGit(GitInfo{RepoUrl: remote}, fpath.INew(t.TempDir()).Join("repo"))
	require.NoError(t, other.Download())
	assert.Equal(t, clean, testHash(t, other))
	testGit(t, dest.Raw(), "checkout", "--detach", "HEAD")
	assert.Equal(t, clean, testHash(t, g))

	// 修改实际远程地址或提交都会改变哈希；被忽略的文件不影响干净状态。
	testWrite(t, dest.Raw(), "ignored", "ignored")
	assert.Equal(t, clean, testHash(t, g))
	testGit(t, dest.Raw(), "remote", "set-url", "origin", testURL(t.TempDir()))
	assert.NotEqual(t, clean, testHash(t, g))
	testGit(t, dest.Raw(), "remote", "set-url", "origin", remote)
	testGit(t, dest.Raw(), "checkout", "HEAD^")
	assert.NotEqual(t, clean, testHash(t, g))
	testGit(t, dest.Raw(), "checkout", commit)
	assert.Equal(t, clean, testHash(t, g))

	// 暂存和未暂存的内容分别参与计算，即使工作区内容与提交相同。
	testWrite(t, dest.Raw(), "version", "staged")
	testGit(t, dest.Raw(), "add", "version")
	staged := testHash(t, g)
	assert.NotEqual(t, clean, staged)
	testWrite(t, dest.Raw(), "version", "second")
	mixed := testHash(t, g)
	assert.NotEqual(t, staged, mixed)
	assert.NotEqual(t, clean, mixed)
	testWrite(t, dest.Raw(), "version", "another")
	assert.NotEqual(t, mixed, testHash(t, g))
	testGit(t, dest.Raw(), "reset", "--hard", "HEAD")
	assert.Equal(t, clean, testHash(t, g))

	// 未跟踪文件的名称、二进制内容和符号链接目标均影响哈希。
	untracked := dest.Join(" leading\nname")
	require.NoError(t, os.WriteFile(untracked.Raw(), []byte{0, 1, 2}, 0644))
	first := testHash(t, g)
	assert.NotEqual(t, clean, first)
	require.NoError(t, os.WriteFile(untracked.Raw(), []byte{0, 1, 3}, 0644))
	assert.NotEqual(t, first, testHash(t, g))
	require.NoError(t, os.Remove(untracked.Raw()))
	require.NoError(t, os.Symlink("one", dest.Join("link").Raw()))
	first = testHash(t, g)
	require.NoError(t, os.Remove(dest.Join("link").Raw()))
	require.NoError(t, os.Symlink("two", dest.Join("link").Raw()))
	assert.NotEqual(t, first, testHash(t, g))
	require.NoError(t, os.Remove(dest.Join("link").Raw()))
	assert.Equal(t, clean, testHash(t, g))

	// 文件删除、可执行权限变化和暂存后的删除均反映在哈希中。
	require.NoError(t, os.Remove(dest.Join("version").Raw()))
	deleted := testHash(t, g)
	assert.NotEqual(t, clean, deleted)
	testGit(t, dest.Raw(), "reset", "--hard", "HEAD")
	require.NoError(t, os.Chmod(dest.Join("version").Raw(), 0755))
	assert.NotEqual(t, clean, testHash(t, g))
	testGit(t, dest.Raw(), "reset", "--hard", "HEAD")
	testWrite(t, dest.Raw(), "new", "staged")
	testGit(t, dest.Raw(), "add", "new")
	first = testHash(t, g)
	require.NoError(t, os.Remove(dest.Join("new").Raw()))
	assert.NotEqual(t, first, testHash(t, g))
}

func TestHashSubmodules(t *testing.T) {
	defer mytest.StartTesting(t)()
	t.Setenv("GIT_ALLOW_PROTOCOL", "file")

	// 子模块初始化状态不改变干净仓库的哈希。
	sub, _, _, _ := testRepo(t)
	source, _, _, _ := testRepo(t)
	testGit(t, source, "submodule", "add", testURL(sub), "child")
	testGit(t, source, "commit", "-am", "submodule")
	dest := fpath.INew(t.TempDir()).Join("repo")
	g := NewGit(GitInfo{RepoUrl: testURL(source)}, dest)
	require.NoError(t, g.Download())
	clean := testHash(t, g)
	other := NewGit(GitInfo{RepoUrl: testURL(source)}, fpath.INew(t.TempDir()).Join("repo"))
	other.Submodules = false
	require.NoError(t, other.Download())
	assert.Equal(t, clean, testHash(t, other))

	// 子模块的未提交内容和未跟踪文件均影响父仓库哈希。
	child := dest.Join("child")
	testWrite(t, child.Raw(), "version", "modified one")
	first := testHash(t, g)
	assert.NotEqual(t, clean, first)
	testWrite(t, child.Raw(), "version", "modified two")
	assert.NotEqual(t, first, testHash(t, g))
	testGit(t, child.Raw(), "reset", "--hard")
	assert.Equal(t, clean, testHash(t, g))
	testWrite(t, child.Raw(), "untracked", "one")
	first = testHash(t, g)
	testWrite(t, child.Raw(), "untracked", "two")
	assert.NotEqual(t, first, testHash(t, g))
	require.NoError(t, os.Remove(child.Join("untracked").Raw()))
	assert.Equal(t, clean, testHash(t, g))

	// 子模块切换到另一个提交也会影响父仓库哈希。
	testGit(t, child.Raw(), "fetch", "--depth", "1", "origin", "feature")
	testGit(t, child.Raw(), "checkout", "FETCH_HEAD")
	assert.NotEqual(t, clean, testHash(t, g))
}

func TestHashErrors(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 缺少工作区、origin 或提交时返回错误。
	g := NewGit(GitInfo{}, nil)
	_, err := g.Hash()
	require.Error(t, err)
	dir := fpath.INew(t.TempDir())
	g = NewGit(GitInfo{}, dir)
	_, err = g.Hash()
	require.Error(t, err)
	testGit(t, dir.Raw(), "init", "--initial-branch=main")
	_, err = g.Hash()
	require.Error(t, err)
	testGit(t, dir.Raw(), "remote", "add", "origin", testURL(t.TempDir()))
	_, err = g.Hash()
	require.Error(t, err)

	// 目标目录是另一个仓库的子目录时，不应误用父仓库。
	source, _, _, _ := testRepo(t)
	dest := fpath.INew(t.TempDir()).Join("repo")
	g = NewGit(GitInfo{RepoUrl: testURL(source)}, dest)
	require.NoError(t, g.Download())
	require.NoError(t, os.Mkdir(dest.Join("nested").Raw(), 0755))
	g.dest = dest.Join("nested")
	_, err = g.Hash()
	require.Error(t, err)
}

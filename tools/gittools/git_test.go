package gittools

import (
	"net/url"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/gongt/go/internal/myenv/mytest"
	"github.com/gongt/go/x/system/fpath"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, "执行 Git 失败，输出=%s", output)
	return strings.TrimSpace(string(output))
}

func testWrite(t *testing.T, dir, name, content string) {
	t.Helper()
	require.NoError(t, os.WriteFile(fpath.INew(dir).Join(name).Raw(), []byte(content), 0644))
}

func testRepo(t *testing.T) (string, string, string, string) {
	t.Helper()
	// 构造带有标注标签、默认分支和另一分支的远程仓库。
	dir := t.TempDir()
	testGit(t, dir, "init", "--initial-branch=main")
	testGit(t, dir, "config", "user.name", "test")
	testGit(t, dir, "config", "user.email", "test@example.invalid")
	testGit(t, dir, "config", "commit.gpgsign", "false")
	testWrite(t, dir, "version", "first")
	testGit(t, dir, "add", ".")
	testGit(t, dir, "commit", "-m", "first")
	first := testGit(t, dir, "rev-parse", "HEAD")
	testGit(t, dir, "tag", "-a", "v1", "-m", "version")
	testWrite(t, dir, "version", "second")
	testGit(t, dir, "commit", "-am", "second")
	second := testGit(t, dir, "rev-parse", "HEAD")
	testGit(t, dir, "checkout", "-b", "feature")
	testWrite(t, dir, "version", "feature")
	testGit(t, dir, "commit", "-am", "feature")
	feature := testGit(t, dir, "rev-parse", "HEAD")
	testGit(t, dir, "checkout", "main")
	return dir, first, second, feature
}

func testURL(dir string) string {
	return (&url.URL{Scheme: "file", Path: dir}).String()
}

func TestDownloadVersions(t *testing.T) {
	defer mytest.StartTesting(t)()

	source, first, second, feature := testRepo(t)
	dest := fpath.INew(t.TempDir()).Join("nested").Join("repo")
	g := NewGit(GitInfo{RepoUrl: testURL(source)}, dest)
	g.Depth = 1

	// 不指定版本时，浅克隆远程默认分支。
	require.NoError(t, g.Download())
	assert.Equal(t, "main", testGit(t, dest.Raw(), "branch", "--show-current"))
	assert.Equal(t, second, testGit(t, dest.Raw(), "rev-parse", "HEAD"))
	assert.Equal(t, "true", testGit(t, dest.Raw(), "rev-parse", "--is-shallow-repository"))

	// 从默认分支切换到另一个远程分支。
	g.info.Branch = "feature"
	require.NoError(t, g.Download())
	assert.Equal(t, "feature", testGit(t, dest.Raw(), "branch", "--show-current"))
	assert.Equal(t, feature, testGit(t, dest.Raw(), "rev-parse", "HEAD"))

	// 标签检出到对应提交，并进入分离 HEAD 状态。
	g.info.Branch = "v1"
	require.NoError(t, g.Download())
	assert.Equal(t, "HEAD", testGit(t, dest.Raw(), "rev-parse", "--abbrev-ref", "HEAD"))
	assert.Equal(t, first, testGit(t, dest.Raw(), "rev-parse", "HEAD"))

	// 分离 HEAD 状态下切换到指定提交。
	g.info.Branch = second
	require.NoError(t, g.Download())
	assert.Equal(t, "HEAD", testGit(t, dest.Raw(), "rev-parse", "--abbrev-ref", "HEAD"))
	assert.Equal(t, second, testGit(t, dest.Raw(), "rev-parse", "HEAD"))

	// 切回默认分支并获取完整历史；重复下载保持成功。
	g.info.Branch = ""
	g.Depth = 0
	require.NoError(t, g.Download())
	assert.Equal(t, "main", testGit(t, dest.Raw(), "branch", "--show-current"))
	assert.Equal(t, second, testGit(t, dest.Raw(), "rev-parse", "HEAD"))
	assert.Equal(t, "false", testGit(t, dest.Raw(), "rev-parse", "--is-shallow-repository"))
	require.NoError(t, g.Download())
}

func TestDownloadReplacesConflictsAndCleans(t *testing.T) {
	defer mytest.StartTesting(t)()

	source, _, _, _ := testRepo(t)
	other, _, _, _ := testRepo(t)
	dest := fpath.INew(t.TempDir()).Join("repo")
	require.NoError(t, os.Mkdir(dest.Raw(), 0755))
	original, err := os.Stat(dest.Raw())
	require.NoError(t, err)
	testWrite(t, dest.Raw(), "unrelated", "data")

	// 非空普通目录会被清空并重新克隆。
	g := NewGit(GitInfo{RepoUrl: testURL(source), Branch: "main"}, dest)
	require.NoError(t, g.Download())
	_, err = os.Stat(dest.Join("unrelated").Raw())
	assert.True(t, os.IsNotExist(err))

	// 重置已暂存修改、清理未跟踪及忽略的文件，并同步远程更新。
	testWrite(t, dest.Raw(), "version", "modified")
	testGit(t, dest.Raw(), "add", "version")
	testWrite(t, dest.Raw(), "untracked", "data")
	testWrite(t, dest.Raw(), ".gitignore", "ignored\n")
	testWrite(t, dest.Raw(), "ignored", "data")
	testWrite(t, source, "version", "remote update")
	testGit(t, source, "commit", "-am", "update")
	expected := testGit(t, source, "rev-parse", "HEAD")
	require.NoError(t, g.Download())
	assert.Equal(t, expected, testGit(t, dest.Raw(), "rev-parse", "HEAD"))
	for _, file := range []string{"untracked", ".gitignore", "ignored"} {
		_, err := os.Stat(dest.Join(file).Raw())
		assert.True(t, os.IsNotExist(err), "文件应当被清理：%s", file)
	}

	// 远程地址不匹配时重新克隆，但保留目标目录本身。
	g.info.RepoUrl = testURL(other)
	require.NoError(t, g.Download())
	assert.Equal(t, testURL(other), testGit(t, dest.Raw(), "config", "--get", "remote.origin.url"))
	current, err := os.Stat(dest.Raw())
	require.NoError(t, err)
	assert.True(t, os.SameFile(original, current))

	// Git 元数据缺失时也重新克隆，且不删除目标目录。
	require.NoError(t, os.RemoveAll(dest.Join(".git").Raw()))
	testWrite(t, dest.Raw(), "unrelated", "data")
	require.NoError(t, g.Download())
	_, err = os.Stat(dest.Join("unrelated").Raw())
	assert.True(t, os.IsNotExist(err))
	current, err = os.Stat(dest.Raw())
	require.NoError(t, err)
	assert.True(t, os.SameFile(original, current))
}

func TestDownloadErrorsAndReferences(t *testing.T) {
	defer mytest.StartTesting(t)()

	source, _, _, _ := testRepo(t)
	dest := fpath.INew(t.TempDir()).Join("repo")
	// 不存在的版本报错，随后可恢复下载有效分支。
	g := NewGit(GitInfo{RepoUrl: testURL(source), Branch: "missing"}, dest)
	require.Error(t, g.Download())
	g.info.Branch = "main"
	require.NoError(t, g.Download())
	// 无效哈希、不存在的提交及负深度均报错。
	g.info.Branch = strings.Repeat("z", 40)
	require.Error(t, g.Download())
	g.info.Branch = strings.Repeat("a", 40)
	require.Error(t, g.Download())
	g.Depth = -1
	require.Error(t, g.Download())

	// 仅将用户名/仓库名格式转换为 GitHub 地址。
	assert.True(t, isUserRepo("owner/repo"))
	assert.False(t, isUserRepo(testURL(source)))
	assert.False(t, isUserRepo("/tmp"))
	assert.Equal(t, "https://github.com/owner/repo", NewGit(GitInfo{RepoUrl: "owner/repo"}, dest).info.RepoUrl)
}

func TestDownloadRemoteChanges(t *testing.T) {
	defer mytest.StartTesting(t)()

	source, _, second, feature := testRepo(t)
	// 浅克隆仍可获取不在当前浅历史中的指定提交。
	testWrite(t, source, "version", "third")
	testGit(t, source, "commit", "-am", "third")
	testGit(t, source, "tag", "feature")
	dest := fpath.INew(t.TempDir()).Join("repo")
	g := NewGit(GitInfo{RepoUrl: testURL(source), Branch: second}, dest)
	g.Depth = 1
	require.NoError(t, g.Download())
	assert.Equal(t, second, testGit(t, dest.Raw(), "rev-parse", "HEAD"))
	assert.Equal(t, "HEAD", testGit(t, dest.Raw(), "rev-parse", "--abbrev-ref", "HEAD"))

	// 分支与标签同名时优先选择分支。
	g.info.Branch = "feature"
	require.NoError(t, g.Download())
	assert.Equal(t, feature, testGit(t, dest.Raw(), "rev-parse", "HEAD"))
	assert.Equal(t, "feature", testGit(t, dest.Raw(), "branch", "--show-current"))

	// 远程默认分支变化后，丢弃本地提交并跟随新的默认分支。
	testGit(t, source, "checkout", "feature")
	testWrite(t, source, "version", "updated feature")
	testGit(t, source, "commit", "-am", "updated feature")
	newFeature := testGit(t, source, "rev-parse", "HEAD")
	testGit(t, dest.Raw(), "config", "user.name", "test")
	testGit(t, dest.Raw(), "config", "user.email", "test@example.invalid")
	testGit(t, dest.Raw(), "config", "commit.gpgsign", "false")
	testWrite(t, dest.Raw(), "version", "local commit")
	testGit(t, dest.Raw(), "commit", "-am", "local commit")
	g.info.Branch = ""
	require.NoError(t, g.Download())
	assert.Equal(t, "feature", testGit(t, dest.Raw(), "branch", "--show-current"))
	assert.Equal(t, newFeature, testGit(t, dest.Raw(), "rev-parse", "HEAD"))
}

func TestDownloadInvalidRepository(t *testing.T) {
	defer mytest.StartTesting(t)()

	source, _, _, _ := testRepo(t)
	dest := fpath.INew(t.TempDir()).Join("repo")
	// 损坏的 Git 元数据会触发重新克隆，并保留目标目录。
	require.NoError(t, os.MkdirAll(dest.Join(".git").Raw(), 0755))
	testWrite(t, dest.Raw(), "old", "data")
	original, err := os.Stat(dest.Raw())
	require.NoError(t, err)
	g := NewGit(GitInfo{RepoUrl: testURL(source)}, dest)
	require.NoError(t, g.Download())
	_, err = os.Stat(dest.Join("old").Raw())
	assert.True(t, os.IsNotExist(err))
	current, err := os.Stat(dest.Raw())
	require.NoError(t, err)
	assert.True(t, os.SameFile(original, current))

	// 缺少 origin 时重新克隆，并保留目标目录。
	testGit(t, dest.Raw(), "remote", "remove", "origin")
	require.NoError(t, g.Download())
	assert.Equal(t, testURL(source), testGit(t, dest.Raw(), "config", "--get", "remote.origin.url"))
	current, err = os.Stat(dest.Raw())
	require.NoError(t, err)
	assert.True(t, os.SameFile(original, current))
}

func TestDownloadSubmodules(t *testing.T) {
	defer mytest.StartTesting(t)()
	t.Setenv("GIT_ALLOW_PROTOCOL", "file")

	sub, _, _, _ := testRepo(t)
	source, _, _, _ := testRepo(t)
	// 默认初始化子模块并检出父仓库指定的版本。
	testGit(t, source, "submodule", "add", testURL(sub), "child")
	testGit(t, source, "commit", "-am", "submodule")
	dest := fpath.INew(t.TempDir()).Join("repo")
	g := NewGit(GitInfo{RepoUrl: testURL(source), Branch: "main"}, dest)
	require.NoError(t, g.Download())
	child := dest.Join("child")
	assert.Equal(t, "second", strings.TrimSpace(string(readTestFile(t, child.Join("version").Raw()))))

	// 清理子模块的本地修改和未跟踪文件，并更新到新的提交。
	testWrite(t, child.Raw(), "version", "modified")
	testWrite(t, child.Raw(), "untracked", "data")
	testWrite(t, sub, "version", "updated")
	testGit(t, sub, "commit", "-am", "update")
	testGit(t, source, "-C", "child", "fetch", "origin")
	testGit(t, source, "-C", "child", "checkout", "origin/main")
	testGit(t, source, "add", "child")
	testGit(t, source, "commit", "-m", "update submodule")
	require.NoError(t, g.Download())
	assert.Equal(t, "updated", strings.TrimSpace(string(readTestFile(t, child.Join("version").Raw()))))
	_, err := os.Stat(child.Join("untracked").Raw())
	assert.True(t, os.IsNotExist(err))

	// 切换到不包含子模块的分支时清理目录，切回时重新检出。
	g.info.Branch = "feature"
	require.NoError(t, g.Download())
	assert.Equal(t, "feature", testGit(t, dest.Raw(), "branch", "--show-current"))
	_, err = os.Stat(child.Raw())
	assert.True(t, os.IsNotExist(err))
	g.info.Branch = "main"
	require.NoError(t, g.Download())
	assert.Equal(t, "updated", strings.TrimSpace(string(readTestFile(t, child.Join("version").Raw()))))

	// 禁用子模块时不初始化子模块工作区。
	withoutSubmodules := fpath.INew(t.TempDir()).Join("repo")
	g = NewGit(GitInfo{RepoUrl: testURL(source)}, withoutSubmodules)
	g.Submodules = false
	require.NoError(t, g.Download())
	_, err = os.Stat(withoutSubmodules.Join("child").Join("version").Raw())
	assert.True(t, os.IsNotExist(err))
}

func readTestFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	return data
}

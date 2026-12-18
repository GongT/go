package fpath

import (
	"os"
	"testing"

	"github.com/gongt/go/internal/myenv/mytest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_IsLocal(t *testing.T) {
	defer mytest.StartTesting(t)()

	assert.True(t, IsLocal("/a/b/c/d", "/a/b"))
	assert.True(t, IsLocal("c/d", "/a/b"))
	assert.False(t, IsLocal("../c/d", "/a/b"))
	assert.False(t, IsLocal("c/../../d", "/a/b"))
}

func TestPathRelations(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 包含关系必须按目录边界判断，并支持相同路径和相对路径。
	require.True(t, IsLocal("/a/b", "/a/b"))
	require.True(t, IsLocal("/a/b/c/../d", "/a/b"))
	assert.True(t, IsLocal("/a/b", "/"))
	require.False(t, IsLocal("/a/b-other", "/a/b"))
	require.False(t, IsLocal("../outside", "/a/b"))
	require.Panics(t, func() { IsLocal("child", "relative") })
	require.Panics(t, func() { MustRelative("child", "relative") })

	// 相对路径和规范化后的绝对路径使用相同的工作目录。
	cwd, err := os.Getwd()
	require.NoError(t, err)
	absolute := New(cwd).Join("dir", "file").Raw()
	require.Equal(t, "./dir/file", MustCwdRelative(absolute))
	require.Equal(t, "./dir/file", MustRelative("dir/file", cwd))
	assert.Equal(t, "./.env", MustRelative("/a/b/.env", "/a/b"))
	require.Equal(t, "./..hidden", MustRelative("/a/b/..hidden", "/a/b"))
	require.Equal(t, "../.env", MustRelative("/a/.env", "/a/b"))
	require.True(t, IsEquals("dir/./file", absolute))
	require.False(t, IsEquals("dir/file", New(cwd).Join("dir", "other").Raw()))
}

func TestIsSameEntity(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 符号链接应指向同一实体，不同文件不能被视为同一实体。
	dir := t.TempDir()
	target := New(dir).Join("target").Raw()
	other := New(dir).Join("other").Raw()
	link := New(dir).Join("link").Raw()
	require.NoError(t, os.WriteFile(target, []byte("内容"), 0o600))
	require.NoError(t, os.WriteFile(other, []byte("内容"), 0o600))
	require.NoError(t, os.Symlink("target", link))
	require.True(t, IsSameEntity(link, target))
	require.False(t, IsSameEntity(link, other))

	// 缺失目标也应在解析目录链接后比较规范路径。
	subdir := New(dir).Join("subdir").Raw()
	dirLink := New(dir).Join("dir-link").Raw()
	require.NoError(t, os.Mkdir(subdir, 0o755))
	require.NoError(t, os.Symlink("subdir", dirLink))
	require.True(t, IsSameEntity(New(dirLink).Join("missing").Raw(), New(subdir).Join("missing").Raw()))
}

func Test_ToRelative(t *testing.T) {
	defer mytest.StartTesting(t)()

	assert.Equal(t, "./c/d", MustRelative("/a/b/c/d", "/a/b"))
	assert.Equal(t, "../..", MustRelative("/a/b", "/a/b/c/d"))
	assert.Equal(t, ".", MustRelative("/a/b", "/a/b"))
	assert.Equal(t, "../../a/b/c/d", MustRelative("/a/b/c/d", "/x/y"))
}

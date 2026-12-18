package fpath

import (
	"os"
	"testing"

	"github.com/gongt/go/internal/myenv/mytest"
	"github.com/stretchr/testify/require"
)

func TestImmutablePathOperations(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 规范化和派生路径不应修改原路径，复制出的可变路径也应独立。
	original := INew("/base/./file.txt")
	require.True(t, original.NeedsNormalize())
	normalized := original.Normalize()
	require.Equal(t, "/base/file.txt", normalized.Raw())
	require.Equal(t, "/base/./file.txt", original.Raw())
	require.Same(t, normalized, normalized.Normalize())
	require.Same(t, original, original.Clone())
	mutable := original.Mutate()
	mutable.Join("child")
	require.Equal(t, "/base/./file.txt", original.Raw())

	// 对每种路径修改操作分别验证结果和原对象的隔离。
	base := INew("/base/file.txt")
	cases := []struct {
		name     string
		result   *IPath
		expected string
	}{
		{"拼接", base.Join("child"), "/base/file.txt/child"},
		{"相对解析", base.Resolve("../other"), "/base/other"},
		{"绝对解析", base.Resolve("/other", "item"), "/other/item"},
		{"路径对象解析", base.ResolveWith(INew("/other")), "/other"},
		{"目录", base.Dir(), "/base"},
		{"上级", base.Parent(), "/base"},
		{"替换目录", base.SetDir("/other"), "/other/file.txt"},
		{"替换文件名", base.SetBase(NewFile("new.txt")), "/base/new.txt"},
		{"添加前缀", base.SetBasePrefix("pre-"), "/base/pre-file.txt"},
		{"添加后缀", base.SetBasePostfix(".bak"), "/base/file.txt.bak"},
		{"包围文件名", base.SetBaseSurround("pre-", ".bak"), "/base/pre-file.txt.bak"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.expected, tc.result.String())
			require.Equal(t, "/base/file.txt", base.Raw())
		})
	}
}

func TestImmutableRealpath(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 为三种模式提供有效链接和损坏链接，检查解析前后的对象隔离。
	dir := t.TempDir()
	target := New(dir).Join("target").Raw()
	link := New(dir).Join("link").Raw()
	broken := New(dir).Join("broken").Raw()
	missing := New(dir).Join("missing").Raw()
	require.NoError(t, os.WriteFile(target, []byte("内容"), 0o600))
	require.NoError(t, os.Symlink("target", link))
	require.NoError(t, os.Symlink("missing", broken))

	modes := []struct {
		name          string
		resolve       func(*IPath) (*IPath, error)
		must          func(*IPath) *IPath
		brokenAllowed bool
	}{
		{"普通模式", (*IPath).Realpath, (*IPath).MustRealpath, true},
		{"必须存在", (*IPath).RealpathExisting, (*IPath).MustRealpathExisting, false},
		{"允许缺失", (*IPath).RealpathMissing, (*IPath).MustRealpathMissing, true},
	}
	for _, mode := range modes {
		t.Run(mode.name, func(t *testing.T) {
			source := INew(link)
			resolved, err := mode.resolve(source)
			require.NoError(t, err)
			require.Equal(t, target, resolved.Raw())
			require.Equal(t, target, mode.must(source).Raw())
			require.Equal(t, link, source.Raw())

			// 损坏链接按模式返回目标路径或错误，源对象保持不变。
			source = INew(broken)
			resolved, err = mode.resolve(source)
			if mode.brokenAllowed {
				require.NoError(t, err)
				require.Equal(t, missing, resolved.Raw())
			} else {
				require.Error(t, err)
				require.Nil(t, resolved)
				require.Panics(t, func() { mode.must(source) })
			}
			require.Equal(t, broken, source.Raw())
		})
	}
}

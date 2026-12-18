package fpath

import (
	"os"
	"testing"

	"github.com/gongt/go/internal/myenv/mytest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPath(t *testing.T) {
	defer mytest.StartTesting(t)()

	t.Run("相对路径", func(t *testing.T) {
		p := New("a/.b/c")

		assert.Equal(t, false, p.IsAbs())
		assert.Equal(t, false, p.IsRoot())

		assert.Equal(t, "a/.b/c", p.String())

		p.Resolve("../d")
		assert.Equal(t, "a/.b/d", p.String())

		p.Join("x", "...", "z.test.txt")
		assert.Equal(t, "a/.b/d/x/.../z.test.txt", p.String())

		assert.Equal(t, "z.test.txt", p.Base().Name())
		assert.Equal(t, "z.test", p.Base().Stem())
		assert.Equal(t, ".txt", p.Base().Ext())

		p = New("a/..")
		assert.Equal(t, false, p.IsRoot())
		assert.Equal(t, ".", p.String())
		p.Join("../..")
		assert.Equal(t, "../..", p.String())
	})

	t.Run("绝对路径", func(t *testing.T) {
		pp := New("a/.b/!d/x/.../z.test.txt")
		p := New("/root")

		assert.Equal(t, true, p.IsAbs())

		p.ResolveWith(pp)
		assert.Equal(t, "/root/a/.b/!d/x/.../z.test.txt", p.String())

		p.Resolve("/")
		assert.Equal(t, "/", p.String()) // TODO: windows?

		p.Resolve("..")
		assert.Equal(t, "/", p.String())

		p.Resolve("a/b/c")
		assert.Equal(t, "/a/b/c", p.String())

		p.SetBase("new.txt")
		assert.Equal(t, "/a/b/new.txt", p.String())

		r := New("/")
		assert.Equal(t, true, r.IsRoot())
		r.Parent()
		assert.Equal(t, "/", r.String())
	})

	t.Run("其他测试", func(t *testing.T) {
		p := New("/a/../../..")
		assert.Equal(t, true, p.IsRoot())

		assert.True(t, New("/a/b/./c").NeedsNormalize())
		assert.False(t, New("/a/b/c").NeedsNormalize())

		p = New("../../a")
		p.SetBase("b")
		assert.Equal(t, "../../b", p.String())
		p.SetDir("/x/y")

		assert.Equal(t, "/x/y/b", p.String())
	})

	t.Run("读写测试", func(t *testing.T) {
		tmp := t.TempDir()
		p := New(tmp)
		p.Join("a", "..", "b", "..", "c.txt")
		assert.Equal(t, tmp+"/a/../b/../c.txt", p.Raw())

		os.WriteFile(p.Raw(), []byte("aaaaaaa"), 0644)
	})
}

func TestPathCacheAndCloning(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 克隆后的路径和规范化缓存不应随原对象的修改而改变。
	p := New("/a/./b")
	require.Equal(t, "/a/b", p.String())
	clone := p.Clone()
	immutable := p.Immutable()
	p.Join("c")
	require.Equal(t, "/a/b/c", p.String())
	require.Equal(t, "/a/./b", clone.Raw())
	require.Equal(t, "/a/./b", immutable.Raw())

	// 已缓存的路径在替换目录和文件名后重新计算。
	p.SetDir("/other")
	require.Equal(t, "/other/c", p.String())
	p.SetBase("new.txt")
	require.Equal(t, "/other/new.txt", p.String())
	clone.Normalize()
	require.Equal(t, "/a/b", clone.Raw())
	require.Equal(t, "/a/./b", immutable.Raw())

	// 绝对路径解析应以最后一个绝对片段为起点。
	p.Resolve("ignored", "/first", "ignored", "/last", "child")
	require.Equal(t, "/last/child", p.Raw())
}

func TestPathAbsoluteCache(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 相对路径已经生成规范化缓存时，转为绝对路径必须同步更新结果。
	cwd, err := os.Getwd()
	require.NoError(t, err)
	p := New("dir/./file")
	require.Equal(t, "dir/file", p.String())
	p.ToAbs()
	require.Equal(t, New(cwd).Join("dir", "file").String(), p.String())
	require.True(t, p.IsAbs())
}

func TestPathBaseAffixes(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 前后缀作用于原文件名，既适用于单独文件名也适用于嵌套路径。
	for _, tc := range []struct {
		name     string
		path     string
		change   func(*Path)
		expected string
	}{
		{"前缀", "/dir/file.txt", func(p *Path) { p.SetBasePrefix("pre-") }, "/dir/pre-file.txt"},
		{"后缀", "file.txt", func(p *Path) { p.SetBasePostfix(".bak") }, "file.txt.bak"},
		{"前后缀", "/file.txt", func(p *Path) { p.SetBaseSurround("pre-", ".bak") }, "/pre-file.txt.bak"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := New(tc.path)
			tc.change(p)
			require.Equal(t, tc.expected, p.String())
		})
	}
}

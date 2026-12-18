package fio

import (
	stderrors "errors"
	"os"
	"testing"

	"github.com/gongt/go/internal/myenv/mytest"
	"github.com/gongt/go/x/system/fsys"
	fpath "github.com/gongt/go/x/system/path"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFileWrappers(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 使用不同路径类型读写文件，成功时不应产生错误。
	dir := fpath.INew(t.TempDir())
	path := dir.Join("file")
	require.NoError(t, WriteFile(path, []byte("内容"), 0600))
	data, err := ReadFile(path.Raw())
	require.NoError(t, err)
	assert.Equal(t, "内容", string(data))

	// 单路径及双路径错误都保留文件系统标识和标准库错误链。
	_, err = ReadFile(dir.Join("missing"))
	require.ErrorIs(t, err, fsys.ErrFileSystem)
	require.ErrorIs(t, err, os.ErrNotExist)
	var pathErr *os.PathError
	require.ErrorAs(t, err, &pathErr)

	missing := dir.Join("missing")
	err = Rename(missing, dir.Join("other").Raw())
	require.ErrorIs(t, err, fsys.ErrFileSystem)
	require.ErrorIs(t, err, os.ErrNotExist)
	var linkErr *os.LinkError
	require.ErrorAs(t, err, &linkErr)
	details, ok := err.(interface{ Details() map[string]any })
	require.True(t, ok)
	assert.Equal(t, missing, details.Details()["path"])

	// 没有路径参数的错误也应包装，且 nil 仍保持 nil。
	cause := stderrors.New("测试错误")
	assert.NoError(t, NewSyscallError("测试", nil))
	err = NewSyscallError("测试", cause)
	require.ErrorIs(t, err, fsys.ErrFileSystem)
	require.ErrorIs(t, err, cause)
}

func TestMkdirTemp(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 临时目录参数可使用路径对象，模式仍为普通字符串。
	dir, err := MkdirTemp(fpath.INew(t.TempDir()), "fio-test-")
	require.NoError(t, err)
	assert.DirExists(t, dir.Raw())
}

func TestReadlinkPath(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 返回的路径保留符号链接目标的原始字符串。
	link := fpath.INew(t.TempDir()).Join("link")
	require.NoError(t, os.Symlink("../target", link.Raw()))
	target, err := Readlink(link)
	require.NoError(t, err)
	assert.Equal(t, "../target", target.Raw())

	// 操作失败时保留空的路径值和原始错误。
	target, err = Readlink(link.Dir().Join("missing"))
	require.ErrorIs(t, err, os.ErrNotExist)
	assert.Equal(t, fpath.Make(""), target)
}

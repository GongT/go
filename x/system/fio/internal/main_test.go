package main

import (
	"testing"

	"github.com/gongt/go/internal/myenv/mytest"
	"github.com/gongt/go/x/sourcecode"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerate(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 只读取 os 自身，并保留路径参数和错误返回值的不同组合。
	bs := sourcecode.NewGoFileBuffer()
	bs.SetPackageName("fio")
	require.NoError(t, generate(bs))
	require.NoError(t, bs.CheckSyntax())
	code := bs.String()
	assert.Contains(t, code, "func Rename[T1 fpath.PathLike, T2 fpath.PathLike]")
	assert.Contains(t, code, "func CreateTemp[T1 fpath.PathLike](arg1 T1, arg2 string)")
	assert.Contains(t, code, "func DirFS[T1 fpath.PathLike]")
	assert.Contains(t, code, "func NewSyscallError(arg1 string, arg2 error) errors.Error")
	assert.Contains(t, code, "func Getwd() (fpath.Path, errors.Error)")
	assert.Contains(t, code, "func Readlink[T1 fpath.PathLike](arg1 T1) (fpath.Path, errors.Error)")
	assert.Contains(t, code, "wrapped2 := fsys.WrapFileSystemError(result2, arg1)")
	assert.Contains(t, code, "return fpath.Make(result1), wrapped2")
	assert.Contains(t, code, "os.Rename(fpath.ToString(arg1), fpath.ToString(arg2))")
	assert.Contains(t, code, "fsys.WrapFileSystemError(result1, arg1)")
	assert.NotContains(t, code, "pathString(")
	assert.NotContains(t, code, "if result1 != nil")
	assert.NotContains(t, code, "func Environ(")
	assert.NotContains(t, code, "func NewFile(")
	assert.NotContains(t, code, `"os/exec"`)
}

package fpath

import (
	"testing"

	"github.com/gongt/go/internal/myenv/mytest"
	"github.com/stretchr/testify/require"
)

func TestPathConversions(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 各种输入类型都保留未规范化的原始值。
	path := New("dir/../file.txt")
	immutable := INew("dir/../file.txt")
	file := NewFile("file.txt")
	require.Equal(t, "dir/../file.txt", ToString(path))
	require.Equal(t, "dir/../file.txt", ToString(*path))
	require.Equal(t, "dir/../file.txt", ToString(immutable))
	require.Equal(t, "dir/../file.txt", ToString(*immutable))
	require.Equal(t, "file.txt", ToString(file))
	require.Equal(t, "file.txt", ToString("file.txt"))

	// 同类型指针转换保留身份，跨可变和不可变类型的转换互相隔离。
	require.Same(t, path, ToPath(path))
	require.Same(t, immutable, ToImmutable(immutable))
	fromImmutable := ToPath(immutable)
	fromImmutable.Join("child")
	require.Equal(t, "dir/../file.txt", immutable.Raw())
	fromPath := ToImmutable(path)
	path.Join("child")
	require.Equal(t, "dir/../file.txt", fromPath.Raw())

	// 值类型、文件名和字符串均能转换成预期路径。
	require.Equal(t, "dir/../file.txt", ToPath(*immutable).Raw())
	require.Equal(t, "dir/../file.txt/child", ToPath(*path).Raw())
	require.Equal(t, "dir/../file.txt/child", ToImmutable(*path).Raw())
	require.Equal(t, "dir/../file.txt", ToImmutable(*immutable).Raw())
	require.Equal(t, "file.txt", ToPath(file).Raw())
	require.Equal(t, "file.txt", ToPath("file.txt").Raw())
	require.Equal(t, "file.txt", ToImmutable(file).Raw())
	require.Equal(t, "file.txt", ToImmutable("file.txt").Raw())
	require.Equal(t, "file.txt", ToFile("file.txt").Name())
}

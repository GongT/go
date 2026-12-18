package fpath

import (
	"testing"

	"github.com/gongt/go/internal/myenv/mytest"
	"github.com/stretchr/testify/require"
)

func TestFileExtensions(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 文件名按最后一个点拆分，包括隐藏文件和末尾点。
	cases := []struct {
		name string
		stem string
		ext  string
	}{
		{"archive.tar.gz", "archive.tar", ".gz"},
		{"README", "README", ""},
		{".env", "", ".env"},
		{"name.", "name", "."},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			file := NewFile(tc.name)
			stem, ext := file.SplitExt()
			require.Equal(t, tc.stem, stem)
			require.Equal(t, tc.ext, ext)
			require.Equal(t, tc.stem, file.Stem())
			require.Equal(t, tc.ext, file.Ext())
		})
	}

	// 替换主干和扩展名返回新对象，不改变原文件名。
	file := NewFile("archive.tar.gz")
	require.Equal(t, "backup.gz", file.WithStem("backup").Name())
	require.Equal(t, "archive.tar.zip", file.WithExt("zip").Name())
	require.Equal(t, "archive.tar.zip", file.WithExt(".zip").Name())
	require.Equal(t, "archive.tar.gz", file.Name())
}

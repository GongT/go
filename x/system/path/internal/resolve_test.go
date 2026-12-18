package internal

import (
	"testing"

	"github.com/gongt/go/internal/myenv"
	"github.com/gongt/go/internal/myenv/mytest"
	"github.com/stretchr/testify/require"
)

func TestShrinkArguments(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 保留最后一个绝对路径及其后的片段，相对路径则全部保留。
	cases := []struct {
		name     string
		input    []string
		expected []string
		rooted   bool
	}{
		{"空路径", nil, nil, false},
		{"相对路径", []string{"a", "b"}, []string{"a", "b"}, false},
		{"单个绝对路径", []string{"a", "/b", "c"}, []string{"/b", "c"}, true},
		{"多个绝对路径", []string{"/a", "b", "/c", "d"}, []string{"/c", "d"}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			segments, rooted := ShrinkArguments(tc.input)
			require.Equal(t, tc.expected, segments)
			require.Equal(t, tc.rooted, rooted)
		})
	}
}

func TestPathValidation(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 路径清理处理多余分隔符和点号，合法片段可通过批量验证。
	require.Equal(t, "a/c", Clean("a//b/../c"))
	require.NoError(t, CheckValidPaths([]string{"a", "b/c"}))
	require.NotPanics(t, func() { AssertValidPaths([]string{"a", "b/c"}) })

	// 调试构建拒绝空路径和反斜杠，发布构建不执行额外验证。
	for _, invalid := range []string{"", `a\b`} {
		if myenv.IsDebug {
			require.Error(t, CheckValidPath(invalid))
			require.Error(t, CheckValidPaths([]string{"valid", invalid}))
			require.Panics(t, func() { AssertValidPath(invalid) })
		} else {
			require.NoError(t, CheckValidPath(invalid))
			require.NotPanics(t, func() { AssertValidPath(invalid) })
		}
	}
}

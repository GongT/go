package writers

import (
	"testing"

	"github.com/gongt/go/internal/myenv/mytest"
	"github.com/gongt/go/x/errors/internal/readers"
	"github.com/stretchr/testify/require"
)

type test struct {
	ErrorImpl
}

func TestImplements(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 写入器应满足公开读接口，但基础实现本身不负责错误链解包。
	var ptr LimitedUsageError = &test{}

	_, ok := ptr.(readers.Detailer)
	require.True(t, ok)

	_, ok = ptr.(readers.Unwrapable)
	require.False(t, ok)
}

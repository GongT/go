package creation

import (
	"testing"

	"github.com/gongt/go/internal/myenv/mytest"
	"github.com/stretchr/testify/require"
)

func TestNewAnonymous(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 匿名错误应保留原始消息并支持格式化参数。
	e1 := NewAnonymousSkip(0, "test message")
	require.Equal(t, "test message", e1.Error())

	e2 := NewAnonymousSkip(0, "test %d", 123)
	require.Equal(t, "test 123", e2.Error())

	// 新建错误应捕获调用栈。
	require.NotNil(t, e2.StackTrace())
}

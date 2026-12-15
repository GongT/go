package creation

import (
	stderrors "errors"
	"testing"

	"github.com/gongt/go/internal/myenv/mytest"
	"github.com/stretchr/testify/assert"
)

func TestExtendSkip(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 过滤nil
	assert.Nil(t, ExtendSkip(0, nil, "无输入"))

	// 扩展应添加上下文而不丢失原始错误关系。
	cause := stderrors.New("底层错误")
	extended := ExtendSkip(0, cause, "执行失败")

	assert.Equal(t, "执行失败: 底层错误", extended.Error())
	assert.ErrorIs(t, extended, cause)
	assert.Same(t, cause, stderrors.Unwrap(extended))
	assert.Nil(t, ExtendSkip(0, nil, "无输入"))
}

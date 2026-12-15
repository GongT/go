package creation

import (
	"errors"
	"testing"

	"github.com/gongt/go/internal/myenv/mytest"
	"github.com/stretchr/testify/assert"
)

const multiShouldBe = `发生多个错误:
  - error object 1
  - error object 2
  - error object 3`

func TestJoin_New(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 合并时忽略nil，并在仅剩一个本库错误时原样返回。
	err1 := ConvertSkip(0, errors.New("error object 1"))
	err2 := NewAnonymousSkip(0, "error object 2")
	err3 := NewAnonymousSkip(0, "error object 3")
	err4 := errors.New("error object 4")

	assert.Nil(t, JoinSkip(0, []error{nil, nil, nil}), "全nil输入应返回nil")
	assert.Same(t, err1, JoinSkip(0, []error{nil, err1, nil}), "单个本库错误应原样返回")

	// 单个标准错误需包装
	single := JoinSkip(0, []error{nil, err4, nil})
	assert.NotSame(t, err4, single, "单个标准错误应包装为本库错误")
	assert.ErrorIs(t, single, err4)

	// 多错误合并后应保留所有子错误。
	joined := JoinSkip(0, []error{err1, err2, err3})
	assert.Equal(t, multiShouldBe, joined.Error(), "合并错误消息应符合预期")
	assert.ErrorIs(t, joined, err1)
	assert.ErrorIs(t, joined, err2)
	assert.ErrorIs(t, joined, err3)
}

func TestJoinMessageSkip_ForceMessage(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 强制消息应在单个输入错误外增加一层上下文。
	cause := errors.New("底层错误")
	joined := JoinMessageSkip(0, "附加上下文", []error{cause}, true)

	assert.Equal(t, "附加上下文: 底层错误", joined.Error())
	assert.ErrorIs(t, joined, cause)
}

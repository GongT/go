package writers

import (
	"encoding/json"
	stderrors "errors"
	"testing"

	"github.com/gongt/go/internal/myenv/mytest"
	"github.com/gongt/go/internal/std/stacktrace"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestErrorImplDetailsAndCode(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 细节写入方法应支持合并、删除和设置错误码。
	err := &ErrorImpl{ErrorSlot: stderrors.New("原始错误")}
	assert.Empty(t, err.Details())
	err.SetDetail("one", 1).SetDetails(map[string]any{"two": 2}).WithDetails("three", 3)
	err.DeleteDetail("two")
	assert.Equal(t, map[string]any{"one": 1, "three": 3}, err.Details())

	assert.Equal(t, 0, err.SetCode(17))
	code, ok := err.GetCode()
	assert.True(t, ok)
	assert.Equal(t, 17, code)
	assert.Equal(t, 17, err.SetCode(18))
	code, ok = err.GetCode()
	assert.True(t, ok)
	assert.Equal(t, 18, code)
}

func TestErrorImplMessageReasonStackAndTypes(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 错误实现应可覆盖消息、关联原因、替换栈并匹配附加类型。
	target := stderrors.New("目标")
	reason := stderrors.New("原因")
	err := &ErrorImpl{TypeName: "测试错误", ErrorSlot: stderrors.New("原始错误")}
	assert.Equal(t, "原始错误", err.Error())
	assert.Equal(t, "原始错误", err.OriginalError())

	err.OverrideMessage("新消息").WithReason(reason).AlsoBe(target)
	assert.Equal(t, "新消息", err.Error())
	assert.Same(t, reason, err.Reason())
	assert.True(t, stderrors.Is(err, target))
	assert.Equal(t, "测试错误", err.Type())

	stack := stacktrace.StackTraceArray{1, 2}
	err.ReplaceStackTrace(stack)
	assert.Equal(t, stack, err.StackTrace())
}

func TestErrorImplMarshalJSON(t *testing.T) {
	defer mytest.StartTesting(t)()

	// JSON表示应包含类型、消息、细节及存在时的错误码。
	err := &ErrorImpl{TypeName: "测试错误", ErrorSlot: stderrors.New("原始错误")}
	err.SetDetail("field", "value")
	err.SetCode(9)

	data, marshalErr := json.Marshal(err)
	require.NoError(t, marshalErr)
	var value map[string]any
	require.NoError(t, json.Unmarshal(data, &value))
	assert.Equal(t, "测试错误", value["kind"])
	assert.Equal(t, "原始错误", value["message"])
	assert.Equal(t, float64(9), value["code"])
	assert.Equal(t, "value", value["field"])
}

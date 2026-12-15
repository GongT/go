package errors

import (
	stderrors "errors"
	"testing"

	"github.com/gongt/go/internal/myenv/mytest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateConvertAndExtend(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 构造函数应格式化消息，并将标准错误转换为本库错误。
	raw := stderrors.New("原始错误")
	converted := Convert(raw)
	require.NotNil(t, converted)
	assert.Equal(t, "原始错误", converted.Error())
	assert.ErrorIs(t, converted, raw)
	assert.Same(t, converted, Convert(converted))
	assert.Nil(t, Convert(nil))

	anonymous := NewAnonymous("参数=%d", 7)
	assert.Equal(t, "参数=7", anonymous.Error())

	// 扩展错误应保留原因，并在nil输入时返回nil。
	extended := ExtendTrace(raw, "操作失败 %d", 3)
	require.NotNil(t, extended)
	assert.Equal(t, "操作失败 3: 原始错误", extended.Error())
	assert.ErrorIs(t, extended, raw)
	assert.Nil(t, ExtendTrace(nil, "无错误"))
}

func TestTemplatesAndJoin(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 两种模板构造入口生成的错误都应匹配对应模板。
	template := NewTemplate("读取 %s 失败")
	instance := template.New("配置")
	assert.Equal(t, "读取 配置 失败", instance.Error())
	assert.ErrorIs(t, instance, template)
	assert.Equal(t, template.Error(), NewT(template.Error()).Error())

	// Join与Concat应分别支持多错误合并和附加格式化消息。
	first := stderrors.New("第一个错误")
	second := stderrors.New("第二个错误")
	joined := Join(first, second)
	require.NotNil(t, joined)
	assert.ErrorIs(t, joined, first)
	assert.ErrorIs(t, joined, second)
	assert.Nil(t, Join(nil, nil))

	joinedWithMessage := JoinExt("批处理失败", first, second)
	assert.Contains(t, joinedWithMessage.Error(), "批处理失败")
	concatenated := Concat([]error{first, second}, "任务 %s 失败", "导入")
	assert.Contains(t, concatenated.Error(), "任务 导入 失败")
}

func TestErrorHelpers(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 错误辅助方法应读取主干、错误树、附加数据和原因链。
	cause := stderrors.New("根因")
	root := ErrAssertionFailed.New("断言失败").WithDetails("code", "42").WithReason(cause)
	with := With(root)

	code, found := with.GetCode()
	assert.True(t, found)
	assert.Equal(t, 42, code)
	reason, found := with.GetReason()
	assert.True(t, found)
	assert.Same(t, cause, reason)
	rootReason, found := with.RootReason()
	assert.True(t, found)
	assert.Same(t, cause, rootReason)
	assert.True(t, with.FindStackTrace() != nil)
	assert.False(t, With(nil).FindStackTrace() != nil)
	assert.False(t, With(root).IsSeparatable())
	assert.Nil(t, With(root).Separate())
	type stackError interface {
		error
		StackTrace() []uintptr
	}
	assert.True(t, with.IsType[stackError](nil))
	stacked, found := with.AsType[stackError](nil)
	assert.True(t, found)
	assert.Same(t, root, stacked)

	var asError error
	assert.True(t, with.As(&asError))
	assert.Same(t, root, asError)

	var details []map[string]any
	for detail := range with.IterEveryDetail() {
		details = append(details, detail)
	}
	assert.Len(t, details, 1)
	assert.Equal(t, "42", details[0]["code"])

	var reasons []error
	for each := range with.IterReasonChain() {
		reasons = append(reasons, each)
	}
	assert.Equal(t, []error{cause}, reasons)

	// 列表格式化应对空列表返回空字符串，并为非空列表添加标题。
	assert.Empty(t, PlainFormatErrorList("错误", nil))
	assert.Equal(t, "错误:\n  -  1. 根因\n", PlainFormatErrorList("错误", []error{cause}))
}

func TestStandardErrorExports(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 重新导出的标准库函数应保持其错误链语义。
	target := stderrors.New("目标")
	wrapped := stderrors.Join(target, ErrUnsupported)
	assert.True(t, Is(wrapped, target))
	type joinedError interface {
		error
		Unwrap() []error
	}
	assert.True(t, IsType[joinedError](wrapped))

	unwrapped := Unwrap(NewStd("标准错误"))
	assert.Nil(t, unwrapped)
	assert.True(t, Is(ErrUnsupported, ErrUnsupported))
	assert.Equal(t, "标准错误", NewStd("标准错误").Error())

	joined, ok := AsType[joinedError](wrapped)
	require.True(t, ok)
	assert.Same(t, wrapped, joined)
	assert.True(t, As(wrapped, new(joinedError)))
}

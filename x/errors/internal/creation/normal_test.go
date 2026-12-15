package creation

import (
	stderrors "errors"
	"testing"

	"github.com/gongt/go/internal/myenv/mytest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConvertSkip(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 转换应保留原始消息和错误链，并对已有本库错误保持对象身份。
	raw := stderrors.New("原始错误")
	converted := ConvertSkip(0, raw)
	require.NotNil(t, converted)
	assert.Equal(t, raw.Error(), converted.Error())
	assert.ErrorIs(t, converted, raw)
	assert.NotNil(t, converted.StackTrace())
	assert.Same(t, converted, ConvertSkip(0, converted))
	assert.Nil(t, ConvertSkip(0, nil))
}

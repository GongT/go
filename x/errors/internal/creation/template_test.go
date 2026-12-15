package creation

import (
	"errors"
	"testing"

	"github.com/gongt/go/internal/myenv/mytest"
	"github.com/stretchr/testify/assert"
)

var template = CreateTemplate("hello %s")

type testError1 struct{}

func (e *testError1) Error() string {
	return "test"
}

func TestErrorTemplate_New(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 模板实例应包含格式化后的消息，并可通过模板匹配。
	var eTmpl error = template
	err1 := template.New("world")

	assert.Equal(t, "hello world", err1.Error(), "模板应生成正确的错误信息")
	assert.True(t, errors.Is(err1, eTmpl), "errors.Is 应识别模板")

	raw := &testError1{}
	err2 := template.Extend(raw, "instance")
	assert.Equal(t, "hello instance: test", err2.Error(), "模板应生成正确的扩展错误信息")
	assert.True(t, errors.Is(err2, eTmpl), "errors.Is 应识别扩展后的错误")

	_, as := errors.AsType[*testError1](err2)
	assert.True(t, as, "errors.AsType 应识别扩展后的错误")
}

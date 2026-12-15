package helpers

import (
	stderrors "errors"
	"fmt"
	"testing"

	"github.com/gongt/go/internal/myenv/mytest"
	"github.com/gongt/go/internal/std/stacktrace"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type testNode struct {
	message  string
	children []error
	details  map[string]any
	reason   error
	stack    stacktrace.StackTraceArray
	code     int
	hasCode  bool
}

func (n *testNode) Error() string {
	return n.message
}

func (n *testNode) Unwrap() []error {
	return n.children
}

func (n *testNode) Details() map[string]any {
	return n.details
}

func (n *testNode) Reason() error {
	return n.reason
}

func (n *testNode) StackTrace() stacktrace.StackTraceArray {
	return n.stack
}

func (n *testNode) GetCode() (int, bool) {
	return n.code, n.hasCode
}

func TestErrorTreeTraversal(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 遍历树时应按深度优先顺序记录错误及其分支层级。
	leaf := &testNode{message: "叶子"}
	branch := &testNode{message: "分支", children: []error{leaf}}
	last := &testNode{message: "末支"}
	root := &testNode{message: "根", children: []error{branch, last}}

	var tree []string
	for err, level := range IterTree(root) {
		tree = append(tree, fmt.Sprintf("%s:%d", err.Error(), level))
	}
	assert.Equal(t, []string{"根:0", "分支:1", "叶子:2", "末支:1"}, tree)

	var trunk []string
	for err := range IterTrunk(root) {
		trunk = append(trunk, err.Error())
	}
	assert.Equal(t, []string{"根", "分支", "叶子"}, trunk)
	assert.Empty(t, collectTrunk(nil))
	assert.False(t, IsSeparatable(nil))
	assert.Nil(t, Separate(stderrors.New("普通错误")))
	assert.Equal(t, []error{branch, last}, Separate(root))

	// 遍历回调停止时不应继续访问后续节点。
	var stopped []string
	for err := range IterTrunk(root) {
		stopped = append(stopped, err.Error())
		break
	}
	assert.Equal(t, []string{"根"}, stopped)
}

func TestDetailsReasonsAndStack(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 细节、错误码和原因查询应遵循树的先序遍历。
	reasonRoot := stderrors.New("根原因")
	reasonLeaf := stderrors.New("叶原因")
	leaf := &testNode{message: "叶", reason: reasonLeaf, details: map[string]any{"code": "12", "leaf": true}}
	child := &testNode{message: "子", reason: reasonRoot, details: map[string]any{"child": true}, code: 23, hasCode: true}
	root := &testNode{message: "根", children: []error{child, leaf}, details: map[string]any{"root": true}, stack: stacktrace.StackTraceArray{1}}

	code, ok := GetCode(root)
	require.True(t, ok)
	assert.Equal(t, 23, code)

	var everyDetails []map[string]any
	for details := range IterEveryDetail(root) {
		everyDetails = append(everyDetails, details)
	}
	assert.Equal(t, []map[string]any{root.details, child.details, leaf.details}, everyDetails)

	var trunkDetails []map[string]any
	for details := range IterTrunkDetail(root) {
		trunkDetails = append(trunkDetails, details)
	}
	assert.Equal(t, []map[string]any{root.details, child.details}, trunkDetails)

	reason, ok := GetReason(root)
	require.True(t, ok)
	assert.Same(t, reasonRoot, reason)
	rootReason, ok := RootReason(root)
	require.True(t, ok)
	assert.Same(t, reasonLeaf, rootReason)
	assert.Same(t, root, FindStackTrace(root))
	assert.Nil(t, FindStackTrace(nil))

	// 不含可识别错误码或原因的输入应明确报告未找到。
	_, ok = GetCode(stderrors.New("无错误码"))
	assert.False(t, ok)
	_, ok = GetReason(stderrors.New("无原因"))
	assert.False(t, ok)
	_, ok = RootReason(nil)
	assert.False(t, ok)
}

func TestPlainFormatErrorList(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 错误列表应使用默认标题，并在十项及以上压缩缩进。
	assert.Empty(t, PlainFormatErrorList("", nil))
	assert.Equal(t, "多个错误:\n  -  1. 错误\n", PlainFormatErrorList("", []error{stderrors.New("错误")}))

	errs := make([]error, 10)
	for i := range errs {
		errs[i] = stderrors.New("错误")
	}
	assert.Contains(t, PlainFormatErrorList("标题", errs), "  - 1. 错误\n")
}

func collectTrunk(err error) []string {
	var values []string
	for each := range IterTrunk(err) {
		values = append(values, each.Error())
	}
	return values
}

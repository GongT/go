package errors

import (
	"iter"

	stacktrace "github.com/gongt/go/internal/std/stacktrace"
	"github.com/gongt/go/x/errors/internal/helpers"
)

func PlainFormatErrorList(title string, errs []error) string {
	return helpers.PlainFormatErrorList(title, errs)
}

type errorHelper struct {
	handle error
}

func With(e error) errorHelper {
	return errorHelper{e}
}

// Is [stderrors.Is]
func (e errorHelper) Is(target error) bool {
	return Is(e.handle, target)
}

// As [stderrors.As]
func (e errorHelper) As(target any) bool {
	return As(e.handle, target)
}

func (e errorHelper) IsType[E error](err error) bool {
	return IsType[E](e.handle)
}
func (e errorHelper) AsType[E error](err error) (E, bool) {
	return AsType[E](e.handle)
}

/* chain */

// IsSeparatable 判断错误对象是否实现了 [Separatable] 接口，并且不是nil
func (e errorHelper) IsSeparatable() bool {
	return helpers.IsSeparatable(e.handle)
}

// Separate 返回错误对象的所有子错误，如果不是 [Separatable] 则返回nil
func (e errorHelper) Separate() []error {
	return helpers.Separate(e.handle)
}

// IterTrunk 循环遍历 [Unwrapable] 链
//   - 遇到 [Separatable] 时: 继续递归它的第一个错误
//   - err 可以为 nil
func (e errorHelper) IterTrunk() iter.Seq[error] {
	return helpers.IterTrunk(e.handle)
}

// IterTree 同时循环遍历 [Unwrapable] 和 [Separatable] 链
//   - 第二个yield值为 [Unwrapable] 层级
//   - err 可以为 nil
func (e errorHelper) IterTree() iter.Seq2[error, int] {
	return helpers.IterTree(e.handle)
}

/* detail */

// GetCode 从错误树中获取第一个存在的错误码，优先使用 CodeStore 接口，其次使用 Detailer 中的 "code" 字段
func (e errorHelper) GetCode() (int, bool) {
	return helpers.GetCode(e.handle)
}

// IterEveryDetail 遍历错误树上的每个错误对象，并在发现附加数据时yield
func (e errorHelper) IterEveryDetail() iter.Seq[map[string]any] {
	return helpers.IterEveryDetail(e.handle)
}

// IterTrunkDetail 遍历错误树主干上的每个错误对象，并在发现附加数据时yield
func (e errorHelper) IterTrunkDetail() iter.Seq[map[string]any] {
	return helpers.IterTrunkDetail(e.handle)
}

/* reason */

// IterReasonChain 遍历错误对象的 reason 链，依次 yield 每个错误对象
func (e errorHelper) IterReasonChain() iter.Seq[error] {
	return helpers.IterReasonChain(e.handle)
}

// GetReason 从错误对象中提取 Reason()
func (e errorHelper) GetReason() (reason error, found bool) {
	return helpers.GetReason(e.handle)
}

// RootReason 从错误对象中提取最根本的 Reason()
func (e errorHelper) RootReason() (reason error, found bool) {
	return helpers.RootReason(e.handle)
}

/* stack */

// FindStackTrace 从错误中查找调用栈，如果没有找到则返回 nil
//   - err 可以为 nil
func (e errorHelper) FindStackTrace() stacktrace.StackTrace {
	return helpers.FindStackTrace(e.handle)
}

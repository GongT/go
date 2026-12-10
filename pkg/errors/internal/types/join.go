package types

import (
	"errors"
	"strings"

	"github.com/gongt/go/internal/myenv"
	"github.com/gongt/go/pkg/errors/internal"
	"github.com/gongt/go/pkg/errors/stacktrace"
)

var _ internal.EE = (*ErrorObjectJoined)(nil)
var _ internal.UnJoin = (*ErrorObjectJoined)(nil)

type ErrorObjectJoined struct {
	self ErrorObjectBase

	errs []error
}

func (e *ErrorObjectJoined) Unwrap() []error {
	return e.errs
}

func (e *ErrorObjectJoined) Error() string {
	sb := strings.Builder{}
	sb.WriteString(e.self.Error())
	sb.WriteByte(':')
	for _, err := range e.errs {
		sb.WriteString("\n  - ")
		sb.WriteString(err.Error())
	}
	return sb.String()
}

func (e *ErrorObjectJoined) OverrideMessage(message string) internal.EE {
	e.self.OverrideMessage(message)
	return e
}
func (e *ErrorObjectJoined) StackTrace() stacktrace.StackTraceArray {
	return e.self.StackTrace()
}
func (e *ErrorObjectJoined) Details() map[string]any {
	return e.self.Details()
}
func (e *ErrorObjectJoined) DetailsCreate() map[string]any {
	return e.self.DetailsCreate()
}
func (e *ErrorObjectJoined) WithDetails(detail_pairs ...any) internal.EE {
	e.self.WithDetails(detail_pairs...)
	return e
}
func (e *ErrorObjectJoined) SetDetails(details map[string]any) internal.EE {
	e.self.SetDetails(details)
	return e
}
func (e *ErrorObjectJoined) SetDetail(key string, value any) internal.EE {
	e.self.SetDetail(key, value)
	return e
}

func (e *ErrorObjectJoined) Is(target error) bool {
	return e.self.Is(target)
}

func (e *ErrorObjectJoined) AlsoBe(t error) internal.EE {
	e.self.AlsoBe(t)
	return e
}

// Join 无自定义信息的 [JoinMessage] 版本
//
// 消息固定为"发生多个错误"且单错误时不添加
func Join(add int, errs []error, force_message bool) internal.EE {
	return JoinMessage(add+1, "发生多个错误", errs, false)
}

// JoinMessage
//
// errs中的nil会被忽略，如果至少有2个非nil，返回一个ErrorObjectJoined，否则返回errs中唯一的非nil错误，全nil则返回nil
//
// 参数:
//   - add: 用于调整堆栈捕获的层数，必须大于等于0
//   - msg: 自定义的错误信息
//   - errs: 需要合并的错误列表，nil会被忽略
//   - force_message: 如果errs只有一项，设为true时强制包裹一层，否则丢弃msg原样返回该错误
//
// 返回值:
//   - internal.EE: 合并后的错误对象，如果没有非nil错误则返回nil
func JoinMessage(add int, msg string, errs []error, force_message bool) internal.EE {
	myenv.Assert(add >= 0, "JoinMessage: add < 0")

	nonNilErrs := make([]error, 0, len(errs))
	for _, err := range errs {
		if err != nil {
			nonNilErrs = append(nonNilErrs, err)
		}
	}

	if len(nonNilErrs) == 0 {
		return nil
	} else if len(nonNilErrs) == 1 {
		if force_message {
			return Wrap(add+1, nonNilErrs[0], false, msg, nil)
		} else if r, ok := nonNilErrs[0].(internal.EE); ok {
			return r
		} else {
			return Create(nonNilErrs[0], add+1)
		}
	}

	e := &ErrorObjectJoined{
		self: ErrorObjectBase{
			err:   errors.New(msg),
			stack: stacktrace.CaptureStackTrace(add+1, 0),
		},
		errs: nonNilErrs,
	}

	return e
}

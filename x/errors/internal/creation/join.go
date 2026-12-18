package creation

import (
	"fmt"
	"strings"

	"github.com/gongt/go/internal/assertion"
	stacktrace "github.com/gongt/go/internal/std/stacktrace"
	"github.com/gongt/go/x/errors/internal/helpers"
	"github.com/gongt/go/x/ifaces/ifaces_stream"
)

// messageJoiner 用于将多个错误合并为一个错误对象
//
// 构造时保证长度至少为2
type messageJoiner struct {
	title  string
	errors []error
}

func (m *messageJoiner) Error() string {
	sb := strings.Builder{}
	if m.title != "" {
		sb.WriteString(m.title)
	} else {
		sb.WriteString("发生多个错误")
	}
	sb.WriteString(":\n")
	for _, err := range m.errors {
		sb.WriteString("  - ")
		sb.WriteString(err.Error())
		sb.WriteString("\n")
	}
	s := sb.String()
	return s[:len(s)-1]
}

type joinedError struct {
	control
}

// JoinSkip 无自定义信息的 [JoinMessageSkip] 版本
//
// 消息固定为"发生多个错误"且单错误时不添加
func JoinSkip(add int, errs []error) Error {
	return JoinMessageSkip(add+1, "", errs, false)
}

// JoinMessageSkip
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
//   - [JoinedError]: 合并后的错误对象，如果没有非nil错误则返回nil
func JoinMessageSkip(add int, msg string, errs []error, force_message bool) Error {
	assertion.Ok(add >= 0, "JoinMessage: add < 0")

	nonNilErrs := make([]error, 0, len(errs))
	for _, err := range errs {
		if err != nil {
			nonNilErrs = append(nonNilErrs, err)
		}
	}

	if len(nonNilErrs) == 0 {
		return nil
	} else if len(nonNilErrs) == 1 {
		err := nonNilErrs[0]
		if r, ok := err.(Error); ok {
			if force_message {
				return ExtendSkip(add+1, err, msg)
			} else {
				return r
			}
		} else {
			return ExtendSkip(add+1, err, msg)
		}
	}

	st := stacktrace.CaptureStackTrace(add+1, 0)
	e := &joinedError{
		TypeName:   "JoinedError",
		StackArray: st,
		ErrorSlot: &messageJoiner{
			title:  msg,
			errors: nonNilErrs,
		},
	}

	return e
}

func (r *joinedError) Unwrap() []error {
	return r.ErrorSlot.(*messageJoiner).errors
}

func (m *joinedError) Format(s fmt.State, verb rune) {
	w := func(str string) {
		s.Write([]byte(str))
	}
	if verb == 'v' {
		jerr := m.ErrorSlot.(*messageJoiner)
		if s.Flag('+') {
			w(jerr.title)
			w(":\n")
			st := m.StackArray
			stacktrace.FormatStackTraceDefault(ifaces_stream.ModernizeWriter(s), st)
		}

		for _, err := range jerr.errors {
			w("  - ")
			w(err.Error())
			w("\n")

			st := helpers.FindStackTrace(err)
			if st != nil {
				stacktrace.FormatStackTraceDefault(ifaces_stream.ModernizeWriter(s), st.StackTrace())
			} else {
				w("        无栈信息")
			}
		}
	} else {
		w(m.Error())
	}
}

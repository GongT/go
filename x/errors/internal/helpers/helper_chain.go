package helpers

import (
	"iter"
	"strconv"
	"strings"

	"github.com/gongt/go/x/errors/internal/readers"
)

// IsSeparatable 判断错误对象是否实现了 [Separatable] 接口，并且不是nil
func IsSeparatable(err error) (ok bool) {
	_, ok = err.(readers.Separatable)
	return
}

// Separate 返回错误对象的所有子错误，如果不是 [Separatable] 则返回nil
func Separate(err error) []error {
	if e, ok := err.(readers.Separatable); ok {
		return e.Unwrap()
	}
	return nil
}

// IterTrunk 循环遍历 [Unwrapable] 链
//   - 遇到 [Separatable] 时: 继续递归它的第一个错误
//   - err 可以为 nil
func IterTrunk(err error) iter.Seq[error] {
	return func(yield func(error) bool) {
		for err != nil {
			if !yield(err) {
				return
			}

			if unwrapper, ok := err.(readers.Unwrapable); ok {
				err = unwrapper.Unwrap()
			} else if errs := Separate(err); len(errs) > 0 {
				err = errs[0]
			} else {
				break
			}
		}
	}
}

// IterTree 同时循环遍历 [Unwrapable] 和 [Separatable] 链
//   - 第二个yield值为 [Unwrapable] 层级
//   - err 可以为 nil
func IterTree(err error) iter.Seq2[error, int] {
	var inner func(yield func(error, int) bool, err error, level int) bool

	inner = func(yield func(error, int) bool, err error, level int) bool {
		for err != nil {
			if !yield(err, level) {
				return false
			}

			if unwrapper, ok := err.(readers.Unwrapable); ok {
				err = unwrapper.Unwrap()
			} else if errs := Separate(err); len(errs) > 0 {
				for _, each := range errs {
					if !inner(yield, each, level+1) {
						return false
					}
				}
				break
			} else {
				break
			}
		}
		return true
	}

	return func(yield func(error, int) bool) {
		inner(yield, err, 0)
	}
}

func PlainFormatErrorList(title string, err []error) string {
	if len(err) == 0 {
		return ""
	}
	sb := strings.Builder{}
	if title != "" {
		sb.WriteString(title)
	} else {
		sb.WriteString("多个错误")
	}
	sb.WriteString(":\n")
	pad := "  -  "
	if len(err) >= 10 {
		pad = pad[:4]
	}
	for i, e := range err {
		sb.WriteString(pad)
		sb.WriteString(strconv.Itoa(i + 1))
		sb.WriteString(". ")
		sb.WriteString(e.Error())
		sb.WriteString("\n")
	}
	return sb.String()
}

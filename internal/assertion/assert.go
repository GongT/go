package assertion

import (
	"fmt"
	"reflect"
)

type engineType interface {
	// AssertFailed 当断言失败时调用
	AssertFailed(message string) error
	// EqualsFailed 断言相等失败时调用
	EqualsFailed(expected, actual any, message string) error
	// UnequalsFailed 断言不相等失败时调用
	UnequalsFailed(expected, actual any, message string) error
	// NilFailed 断言为 nil 失败时调用
	NilFailed(value any, message string) error
	// NotNilFailed 断言不为 nil 失败时调用
	NotNilFailed(value any, message string) error
	// Error 断言 err 为 nil 失败时调用
	Error(err error, message string) error
}

var engine engineType

func getEngine() engineType {
	if engine == nil {
		engine = &defaultAssertionEngine{}
	}
	return engine
}

func ReplaceEngine(newEngine engineType) {
	engine = newEngine
}

func Ok(condition bool, message string) {
	if !condition {
		panic(getEngine().AssertFailed(message))
	}
}

func Type[Want any](value any, message string) {
	if _, ok := value.(Want); !ok {
		t := reflect.TypeFor[Want]()
		panic(getEngine().AssertFailed(fmt.Sprintf("%s: 类型不匹配: %T != %s", message, value, t.Name())))
	}
}

// Equals 断言 expected 与 actual 相等
func Equals[T comparable](expected, actual T, message string) {
	if expected != actual {
		panic(getEngine().EqualsFailed(expected, actual, message))
	}
}

// NotEquals 断言 expected 与 actual 不相等
func NotEquals[T comparable](expected, actual T, message string) {
	if expected == actual {
		panic(getEngine().UnequalsFailed(expected, actual, message))
	}
}

// Nil 断言 value 为 nil
func Nil(value any, message string) {
	if value != nil {
		panic(getEngine().NilFailed(value, message))
	}
}

// NotNil 断言 value 不为 nil
func NotNil(value any, message string) {
	if value == nil {
		panic(getEngine().NotNilFailed(value, message))
	}
}

// NoError 断言 err 为 nil
func NoError(err error, message string) {
	if err != nil {
		panic(getEngine().Error(err, message))
	}
}

// BunchOfPointers 检查多个指针是否为 nil，如果为 nil 则 panic
//
//	BunchOfPointers("ptr1", ptr1, "另一个指针", nil)
func BunchOfPointers(pairs ...any) {
	if len(pairs)%2 != 0 {
		panic("BunchOfPointers 必须传入偶数个参数")
	}
	for i := 0; i < len(pairs); i += 2 {
		ptr := pairs[i+1]
		if ptr == nil {
			name := pairs[i].(string)
			panic(getEngine().NotNilFailed(ptr, name+": 指针不能为 nil"))
		}
	}
}

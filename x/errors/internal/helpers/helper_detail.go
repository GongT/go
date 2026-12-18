package helpers

import (
	"iter"
	"strconv"

	stacktrace "github.com/gongt/go/internal/std/stacktrace"
	"github.com/gongt/go/x/errors/internal/readers"
)

// GetCode 从错误树中获取第一个存在的错误码，优先使用 CodeStore 接口，其次使用 Detailer 中的 "code" 字段
func GetCode(err error) (int, bool) {
	for err := range IterTree(err) {
		if detailer, ok := err.(readers.CodeStore); ok {
			code, ok := detailer.GetCode()
			if ok {
				return code, ok
			}
		}
		if detailer, ok := err.(readers.Detailer); ok {
			details := detailer.Details()
			if codeValue, ok := details["code"]; ok {
				code, ok := convertErrorCode(codeValue)
				if ok {
					return code, ok
				}
			}
		}
	}
	return -1, false
}

// IterEveryDetail 遍历错误树上的每个错误对象，并在发现附加数据时yield
func IterEveryDetail(err error) iter.Seq[map[string]any] {
	return func(yield func(map[string]any) bool) {
		for err := range IterTree(err) {
			if detailer, ok := err.(readers.Detailer); ok {
				details := detailer.Details()
				if len(details) > 0 {
					if !yield(details) {
						return
					}
				}
			}
		}
	}
}

// IterTrunkDetail 遍历错误树主干上的每个错误对象，并在发现附加数据时yield
func IterTrunkDetail(err error) iter.Seq[map[string]any] {
	return func(yield func(map[string]any) bool) {
		for err := range IterTrunk(err) {
			if detailer, ok := err.(readers.Detailer); ok {
				details := detailer.Details()
				if len(details) > 0 {
					if !yield(details) {
						return
					}
				}
			}
		}
	}
}

// 将所有整数类型转换为int
func int_conv(value any) int {
	switch v := value.(type) {
	case int:
		return v
	case int8:
		return int(v)
	case int16:
		return int(v)
	case int32:
		return int(v)
	case int64:
		return int(v)
	case uint:
		return int(v)
	case uint8:
		return int(v)
	case uint16:
		return int(v)
	case uint32:
		return int(v)
	case uint64:
		return int(v)
	}
	return 0
}

func convertErrorCode(value any) (codeInt int, ok bool) {
	switch code := value.(type) {
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		codeInt = int_conv(code)
		ok = true
	case string:
		// 尝试将字符串转换为整数
		if code == "" {
			return -1, false
		}
		var parsedCode int
		parsedCode, err := strconv.Atoi(code)
		if err == nil {
			codeInt = parsedCode
			ok = true
		} else {
			stacktrace.Trace(`无法将错误码字符串"%s"转换为整数: %v\n`, code, err)
			ok = false
		}
	default:
		stacktrace.Trace("未知的错误码类型: %#v\n", code)
		ok = false
	}
	if ok == false && codeInt == 0 {
		codeInt = -1
	}
	return codeInt, ok
}

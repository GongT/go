package creation

type normalError struct {
	control
}

// ConvertSkip 将一个标准错误包装为本包的错误，保持消息不变
//   - add: 调用栈起始深度，只对新记录生效
//
// 如果输入已经是本包的错误，则直接返回它
func ConvertSkip(add int, input error) Error {
	if input == nil {
		return nil
	}
	if e, ok := input.(Error); ok {
		return e
	}

	r := &normalError{
		TypeName:  "Error",
		ErrorSlot: input,
	}

	cloneStack(&r.control, input, add)

	return r
}

func (r *normalError) Unwrap() error {
	return r.ErrorSlot
}

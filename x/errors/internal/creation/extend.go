package creation

import "github.com/gongt/go/x/errors/internal/readers"

type wrappedMessage struct {
	message string
	err     error
}

func (w *wrappedMessage) Error() string {
	return w.message + ": " + w.err.Error()
}

type wrappedError struct {
	control
}

// ExtendSkip 在input前面加上additionalMessage
//   - add: 调用栈起始深度，只对新记录生效
func ExtendSkip(add int, input error, additionalMessage string) Error {
	if input == nil {
		return nil
	}

	if additionalMessage == "" {
		if r, ok := input.(Error); ok {
			return r
		}
	}

	r := &wrappedError{
		TypeName: "WrappedError",
		ErrorSlot: &wrappedMessage{
			message: additionalMessage,
			err:     input,
		},
	}

	if s, ok := input.(readers.Typed); ok {
		r.TypeName = s.Type()
	}

	cloneStack(&r.control, input, add+1)

	return r
}

func (w *wrappedError) Unwrap() error {
	return w.ErrorSlot.(*wrappedMessage).err
}

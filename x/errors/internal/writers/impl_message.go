package writers

import "github.com/gongt/go/x/errors/internal/readers"

type MessageWriter interface {
	readers.MessageMasked

	// OverrideMessage 修改错误的消息，返回this
	OverrideMessage(msg string) ErrorEditable
}

var _ MessageWriter = (*ErrorImpl)(nil)

// Error implements [error].
func (m *ErrorImpl) Error() string {
	if m.CurrentMessage != "" {
		return m.CurrentMessage
	}
	return m.OriginalError()
}

// OriginalError implements [readers.MessageMasked].
func (m *ErrorImpl) OriginalError() string {
	return m.ErrorSlot.Error()
}

// OverrideMessage implements [MessageWriter].
func (m *ErrorImpl) OverrideMessage(msg string) ErrorEditable {
	m.CurrentMessage = msg
	return m
}

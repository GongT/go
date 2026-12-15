package writers

import "github.com/gongt/go/x/errors/internal/readers"

type ReasonWriter interface {
	readers.WithReason

	// WithReason 设置错误的原因，返回this
	WithReason(reason error) ThisType
}

var _ ReasonWriter = (*ErrorImpl)(nil)

// Reason implements [readers.WithReason].
func (r *ErrorImpl) Reason() error {
	return r.CauseReason
}

// WithReason implements [ReasonWriter].
func (r *ErrorImpl) WithReason(reason error) ThisType {
	r.CauseReason = reason
	r.Details()["reason"] = reason
	return r
}

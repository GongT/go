package readers

// WithReason 表示一个错误对象具有原因（Reason）信息
//
// 通常用于描述处理一个错误时产生的另一个错误
type WithReason interface {
	// 绝大多数情况下不应该调用此方法，应该用 [GetReason]
	Reason() error
}

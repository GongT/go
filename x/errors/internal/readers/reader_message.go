package readers

type MessageMasked interface {
	// Error 标准错误信息，可能被修改
	Error() string

	// OriginalError 返回原始错误信息，不受修改影响
	//
	// 还原原本的错误需要 Unwrap() 方法，而且不一定支持
	OriginalError() string
}

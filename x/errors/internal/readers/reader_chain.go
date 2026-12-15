package readers

// Unwrapable 定义了可以被Unwrapable出错误的类型，此对象本身不一定实现error
//
// 描述了一种关系，表示一个对象与一个错误相关
//
// 大部分时候，当前对象也是一个错误
//
// 最常见的例子是“A引起B”:
//
//	[LoginError] -> Unwrap() -> [HttpError]
//
// 不过值得注意的是，我的代码中使用更高层的“reason”机制代实现“引起”语义，避免与标准库用法混淆
// 因此在实际使用中，通常不直接使用Unwrap()来获取原因错误，而是通过Get/SetReason()等辅助函数
type Unwrapable interface {
	// Unwrap 可以获取关联的错误
	Unwrap() error
}

// Separatable 定义了多个错误合并出来的类型，此对象本身不一定实现error
//
// 描述了一种关系，表示一个对象由多个错误合并而成
//
// 最常见的例子是“N个错误引发一个错误”
//
//	[RetryFailed] -> Unwrap() -> [Error(1), Error(2), Error(3)]
//
// 可以看到，这个例子中任何一次尝试成功，则所有错误都不会被触发
type Separatable interface {
	// Unwrap 可以获取被合并的所有错误
	Unwrap() []error
}

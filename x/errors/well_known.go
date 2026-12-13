package errors

type WellKnownError struct{}

var ErrBrokenPipe = NewTemplate("管道损坏")
var ErrEntityTooLarge = NewTemplate("实体过大")
var ErrDuplicateCall = NewTemplate("重复调用")
var ErrDataCorrupted = NewTemplate("数据损坏")
var ErrNotImplemented = NewTemplate("过程未实现")
var ErrUrlSchema = NewTemplate("协议错误")

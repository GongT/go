package errors

import "github.com/gongt/go/x/errors/internal/creation"

type WellKnownError struct{}

var ErrBrokenPipe = creation.CreateTemplate("管道损坏")
var ErrEntityTooLarge = creation.CreateTemplate("实体过大")
var ErrDuplicateCall = creation.CreateTemplate("重复调用")
var ErrDataCorrupted = creation.CreateTemplate("数据损坏")
var ErrNotImplemented = creation.CreateTemplate("过程未实现")
var ErrUrlSchema = creation.CreateTemplate("协议错误")
var ErrAssertionFailed = creation.CreateTemplate("断言失败: %s")
var ErrUncleanClose = creation.CreateTemplate("非正常关闭")

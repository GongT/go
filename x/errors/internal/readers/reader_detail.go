package readers

type Detailer interface {
	// 返回当前错误附带的动态数据
	//
	// 可能是nil，这个接口比较底层，通常不应该用到
	//
	// 返回的map可以修改
	Details() map[string]any
}

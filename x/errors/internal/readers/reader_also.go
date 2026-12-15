package readers

type Is interface {
	// Is 标准库接口，返回true时，errors.Is也返回true
	//
	// 绝大多数情况下不应该调用此方法，应该用 [errors.Is]
	Is(error) bool
}

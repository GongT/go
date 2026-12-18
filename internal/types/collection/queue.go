package collection

// SlicePop 从切片中弹出最后一个元素，并返回更新后的切片和弹出的元素
//
//   - 如果切片为空，会导致运行时错误
func SlicePop[T any](s []T) ([]T, T) {
	last := s[len(s)-1]
	s = s[:len(s)-1]
	return s, last
}

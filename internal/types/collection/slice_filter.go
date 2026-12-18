// @exported
package collection

func remove_normal[T comparable](input []T, output []T, removes []T, unique bool) []T {
	shouldDelete := MapOf(removes, true)
	for _, item := range input {
		if !shouldDelete[item] {
			output = append(output, item)
			if unique {
				shouldDelete[item] = true
			}
		}
	}
	return output
}

func remove[T comparable](input []T, removes []T, edit, unique bool) []T {
	result := InPlaceSlice(input, edit)
	if unique {
		result = remove_normal(input, result, removes, unique)
	} else if inSize := len(removes); inSize != 0 {
		if inSize == 1 {
			// 只有一个元素直接比较
			ele := removes[0]
			for _, item := range input {
				if item != ele {
					result = append(result, item)
				}
			}
		} else {
			result = remove_normal(input, result, removes, unique)
		}
	}
	if edit && len(result) != len(input) {
		// 原地修改模式，清理原切片中被移除的元素，避免内存泄漏
		clear(input[len(result):len(input)])
	}
	return result
}

// InPlaceSlice 根据 enable 决定返回原切片或新切片
//
//   - 如果 enable 为 true，则返回原切片，长度为 0
//   - 如果 enable 为 false，则返回一个新的切片，容量与原切片相同，长度为 0
func InPlaceSlice[T any](input []T, enable bool) []T {
	if enable {
		return input[:0]
	}
	return make([]T, 0, len(input))
}

// IntersectInplace 将a中不存在于b的元素移除，即a和b的交集
//
// 同时还会移除重复元素
func IntersectInplace[T comparable](input []T, removes ...T) []T {
	return remove(input, removes, true, true)
}

// Intersect 将a中不存在于b的元素移除，即a和b的交集
//
// 同时还会移除重复元素
func Intersect[T comparable](input []T, removes ...T) []T {
	return remove(input, removes, false, true)
}

// RemoveElementsInplace 从切片中移除指定元素
func RemoveElementsInplace[T comparable](input []T, removes ...T) []T {
	return remove(input, removes, true, false)
}

// RemoveElements 从切片中移除指定元素
func RemoveElements[T comparable](input []T, removes ...T) []T {
	return remove(input, removes, false, false)
}

func filter[T any](input []T, fn func(T) bool, edit bool) []T {
	result := InPlaceSlice(input, edit)
	for _, item := range input {
		if fn(item) {
			result = append(result, item)
		}
	}

	if edit && len(result) != len(input) {
		// 原地修改模式，清理原切片中被移除的元素，避免内存泄漏
		clear(input[len(result):len(input)])
	}
	return result
}

// FilterFunc 根据提供的过滤函数过滤切片中的元素
func FilterFunc[T any](input []T, fn func(T) bool) []T {
	return filter(input, fn, false)
}

// FilterFuncInplace 根据提供的过滤函数过滤切片中的元素
//
// # 修改原切片
func FilterFuncInplace[T any](input []T, fn func(T) bool) []T {
	return filter(input, fn, true)
}

package collection

// MapOf 生成一个map，键为keys中的元素，所有值都为value
func MapOf[K comparable, V any](keys []K, value V) map[K]V {
	m := make(map[K]V, len(keys))
	for _, key := range keys {
		m[key] = value
	}
	return m
}

// 使用两个切片形成一个Map
func ZipToMap[K comparable, V any](keys []K, values []V) map[K]V {
	if len(values) > len(keys) {
		panic("values length cannot be greater than keys length")
	}
	m := make(map[K]V, len(keys))
	for i, key := range keys {
		if i < len(values) {
			m[key] = values[i]
		} else {
			m[key] = *new(V) // 使用V类型的零值填充缺失的值
		}
	}
	return m
}

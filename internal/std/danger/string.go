package danger

import "unsafe"

// String 将字节切片转换为字符串，避免了内存拷贝，但需要确保字节切片在字符串使用期间不会被修改。
func String(b []byte) string {
	return StringW(b, len(b))
}

// StringW 将字节切片转换为指定长度的字符串，避免了内存拷贝，但需要确保字节切片在字符串使用期间不会被修改。
func StringW(b []byte, size int) string {
	return unsafe.String(unsafe.SliceData(b), size)
}

// Deprecated: 直接使用 []byte(s)
func Bytes(s string) []byte {
	return []byte(s)
}

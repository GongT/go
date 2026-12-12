package myenv

import "strconv"

// IsTruthy 如果给定的字符串表示一个布尔值，则返回其值；如果无法解析为布尔值，则空字符串视为假，其他值视为真
func IsTruthy(value string) bool {
	b, err := strconv.ParseBool(value)
	if err != nil {
		return value != ""
	}
	return b
}

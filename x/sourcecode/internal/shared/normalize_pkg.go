package shared

import (
	"regexp"
	"strings"
)

// NormalizePackageName 将包名标准化为仅包含字母、数字和下划线的字符串。
func NormalizePackageName(name string) string {
	re := regexp.MustCompile(`[a-zA-Z0-9_]+`)
	return strings.Join(re.FindAllString(name, -1), "")
}

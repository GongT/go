package shared

import (
	"regexp"
	"strings"
)

func NormalizePackageName(name string) string {
	re := regexp.MustCompile(`[a-zA-Z0-9_]+`)
	return strings.Join(re.FindAllString(name, -1), "")
}

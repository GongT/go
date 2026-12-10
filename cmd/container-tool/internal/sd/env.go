package sd

import (
	"os"
	"strconv"
)

/* 字符串 */
func popEnv(key string) (string, bool) {
	v, ok := os.LookupEnv(key)
	os.Unsetenv(key)
	return v, ok
}

/* 普通数字 */
func getEnvNum(key string) int {
	n, _ := lookupEnvNum(key)
	return n
}

func lookupEnvNum(key string) (int, bool) {
	v, ok := os.LookupEnv(key)
	if !ok {
		return 0, false
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, false
	}
	return n, true
}

/* 大数字 */
func getEnvNum64(key string) uint64 {
	n, _ := lookupEnvNum64(key)
	return n
}

func lookupEnvNum64(key string) (uint64, bool) {
	v, ok := os.LookupEnv(key)
	if !ok {
		return 0, false
	}
	n, err := strconv.ParseUint(v, 10, 64)
	if err != nil {
		return 0, false
	}
	return n, true
}

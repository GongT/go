package strtools

import (
	"bytes"
)

// PadBoth 在字符串两边填充指定的字符，使其达到指定长度
func PadBoth(s string, length int, pad byte) string {
	if len(s) >= length {
		return s
	}
	padLen := length - len(s)
	leftPad := padLen / 2
	rightPad := padLen - leftPad

	if leftPad == rightPad {
		padStr := string(bytes.Repeat([]byte{pad}, leftPad))
		return padStr + s + padStr
	} else {
		// 由于除以2，只可能差1
		padStr := string(bytes.Repeat([]byte{pad}, max(leftPad, rightPad)))
		return padStr[1:] + s + padStr
	}
}

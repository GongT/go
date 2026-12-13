package strtools

import (
	"hash/fnv"
	"io"

	"github.com/gongt/go/pkg/interfaces"
)

// TinyHash 计算给定字节序列的短哈希值(64-bit FNV-1a)
//
// 将数值使用[Base52Encode]编码为字符串
func TinyHash[T interfaces.ByteSeq](content T) string {
	h := fnv.New64a()
	h.Write([]byte(content))
	return Base52Encode(h.Sum64())
}

// TinyHashStream 读取给定的io.Reader并计算其短哈希值(64-bit FNV-1a)
func TinyHashStream(r io.Reader) (string, error) {
	h := fnv.New64a()
	_, err := io.Copy(h, r)
	if err != nil {
		return "", err
	}
	return Base52Encode(h.Sum64()), nil
}

// Base52Encode 将给定的无符号整数编码为52进制字符串，使用 a-zA-Z 作为字符集
func Base52Encode(num uint64) string {
	const base = 52
	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	if num == 0 {
		return string(chars[0])
	}
	result := ""
	for num > 0 {
		remainder := num % base
		result = string(chars[remainder]) + result
		num /= base
	}
	return result
}

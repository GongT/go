package ftools

import (
	"os"

	"github.com/gongt/go/internal/myenv"
)

// GetPathEnv 返回 PATH 环境变量
func GetPathEnv() string {
	if myenv.IsWindows {
		return os.Getenv("Path")
	} else {
		return os.Getenv("PATH")
	}
}

// GetPathEnv 返回 PATH 环境变量
func GetPathEnvArray() PathArray {
	return NewPathArray(GetPathEnv())
}

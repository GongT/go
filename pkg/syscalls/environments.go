package syscalls

import (
	"os"
	"os/exec"
	"slices"
	"strings"

	"github.com/gongt/go/internal/myenv"
)

type envInput interface {
	~[]string | ~map[string]string
}

// EnvironFilter 返回一个环境变量副本，删除了满足指定函数条件的环境变量
//
//   - f 的参数是环境变量的名称，不包含等号及其后的值
//   - f 返回 true 表示删除该环境变量
func EnvironFilter(input []string, fn func(string) bool) []string {
	return slices.DeleteFunc(input, func(s string) bool {
		key, _, ok := strings.Cut(s, "=")
		if !ok {
			return true // 如果环境变量不包含等号，说明存在异常情况
		}
		return fn(key)
	})
}

// EnvironUnset 从环境变量数组删除指定key
func EnvironUnset(input []string, blacklist ...string) []string {
	return slices.DeleteFunc(input, func(s string) bool {
		key, _, ok := strings.Cut(s, "=")
		if !ok {
			return true // 如果环境变量不包含等号，说明存在异常情况
		}
		return slices.Contains(blacklist, key)
	})
}

// EnvironMerge 修改环境变量数组，应用了指定的修改
func EnvironMerge[T envInput](input []string, news T) []string {
	switch v := any(news).(type) {
	case map[string]string:
		if v == nil {
			return input
		}
		return merge(input, v)
	case []string:
		if v == nil {
			return input
		}
		return concat(input, v)

	}
	panic("unsupported type")
}

func merge(input []string, news map[string]string) []string {
	args := make([]string, 0, len(news)*2)
	for k, v := range news {
		args = append(args, k, v)
	}
	return EnvironSet(input, args...)
}

func concat(input []string, news []string) []string {
	for _, kv := range news {
		k, v, ok := strings.Cut(kv, "=")
		if !ok {
			panic("环境变量数组中存在不合法的元素: " + kv)
		}
		input = EnvironSet(input, k, v)
	}
	return input
}

// EnvironSet 修改环境变量数组，应用了指定的修改
func EnvironSet(input []string, news ...string) []string {
	l := len(news)
	if l == 0 {
		return input
	}
	if l%2 != 0 {
		panic("EnvironSet: 参数数量必须为偶数")
	}

	for i := 0; i < l; i += 2 {
		k := news[i]
		v := news[i+1]
		idx := EnvironIndex(input, k)
		if idx >= 0 {
			input[idx] = k + "=" + v
		} else {
			input = append(input, k+"="+v)
		}
	}
	return input
}

// EnvironIndex 返回环境变量数组中指定环境变量的索引，如果不存在则返回 -1
func EnvironIndex(env []string, key string) int {
	if strings.Contains(key, "=") {
		panic("环境变量key不能包含等号")
	}
	return slices.IndexFunc(env, func(s string) bool {
		before, _, _ := strings.Cut(s, "=")
		return before == key
	})
}

// EnvironPath 返回当前环境变量中的 PATH=XXXX 值，可用于启动子进程
func EnvironPath() string {
	if myenv.IsWindows {
		return "Path=" + os.Getenv("Path")
	} else {
		return "PATH=" + os.Getenv("PATH")
	}
}

// CommandSetCwd 设置命令的工作目录，并更新 PWD 环境变量
func CommandSetCwd(cmd *exec.Cmd, cwd string) {
	cmd.Dir = cwd
	cmd.Env = append(cmd.Env, "PWD="+cwd)
}

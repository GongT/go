package stacktrace

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	CSI "github.com/gongt/go/internal/string/csi"
	"github.com/gongt/go/internal/string/sbuild"
	"github.com/gongt/go/internal/string/strtools"
)

func FormatStackColor(sb sbuild.ColorBuilder, stack StackTraceArray) {
	size := uint(len(stack))
	num_w := len(fmt.Sprintf("%d", size-1))

	frames_str := make([]string, size)
	for frame, index := range IterateStack(stack) {
		frames_str[index] = fmt.Sprintf("%x", frame.PC)
	}
	max_length := max_len(frames_str)

	for frame, index := range IterateStack(stack) {
		is_stl := false
		/* 栈帧编号 */
		sb.Write(" %*d: ", num_w, size-index-1)

		/* PC寄存器 */
		sb.WriteWrap(CSI.Dim, fmt.Sprintf("[0x%-*s] ", max_length, frames_str[index]))

		/* 包名+函数名 */
		if frame.Function == "" {
			sb.WriteWrapF(CSI.Italic|CSI.Dim, "<未知函数 +%x>", frame.PC)
		} else {
			var funcName, anon string

			parts := slices.Collect(strtools.SplitSingle(frame.Function, '.')) // Split返回不可能为空，至少有一个元素
			last, parts, _ := pop(parts)

			if matched, _ := regexp.MatchString(`^func\d+$`, *last); matched { // 匿名函数
				anon = *last
				last, parts, _ = pop(parts)
				if last == nil {
					sb.WriteWrap(CSI.Fg(CSI.Red), frame.Function)
					return // 无法解析匿名函数的上一级函数，直接返回
				} else {
					funcName = *last
				}
			} else {
				funcName = *last
			}

			pkg := strings.Join(parts, ".")
			is_stl = is_standard_library(pkg)
			if is_stl {
				if pkg == "runtime" && strings.Compare(*last, "gopanic") == 0 {
					sb.WriteWrap(CSI.DarkYellow|CSI.Back|CSI.Italic, frame.Function)
				} else {
					sb.WriteWrap(CSI.Dim|CSI.Italic, frame.Function)
				}
			} else {
				sb.WriteWrap(CSI.Dim, pkg+".")
				sb.WriteWrap(CSI.Green|CSI.Fore|CSI.Bold, funcName)
				if anon != "" {
					sb.WriteRaw(".")
					sb.WriteWrap(CSI.Dim|CSI.Italic, anon)
				}
			}
		}

		sb.NewLine()

		if frame.File != "" {
			if is_stl {
				sb.WriteWrapF(CSI.Dim, "        %s:%d\n", frame.File, frame.Line)
			} else {
				sb.WriteLine("        %s", sb.Filelink(frame.File, frame.Line))
			}
		}
	}
}

func pop[T any](s []T) (*T, []T, bool) {
	if len(s) == 0 {
		return nil, nil, false
	}
	return &s[len(s)-1], s[:len(s)-1], true
}

func is_standard_library(pkg string) bool {
	// 普通包由于必须包含域名，所以一定有点
	// 标准库包名目测是不包含点号的，但不100%确定
	if !strings.Contains(pkg, ".") {
		if pkg == "main" { // 用户的main包也没有点
			return false
		}

		return true
	}
	return false
}

func max_len(arr []string) int {
	max := 0
	for _, s := range arr {
		if len(s) > max {
			max = len(s)
		}
	}
	return max
}

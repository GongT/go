package ftools

import (
	"iter"
	"slices"
	"strings"
)

var _ PathArray = (*pathArrayWin)(nil)

type pathArrayWin struct {
	lowers []string // 路径数组，全部为小写
	inputs []string // 同步数组，保存原始输入路径
}

// Len implements [PathArray].
func (p *pathArrayWin) Len() int {
	return len(p.lowers)
}

// Add implements [PathArray].
func (p *pathArrayWin) Add(paths string) bool {
	anyChange := false
	for _, input := range p.Split(paths) {
		lowerPath := strings.ToLower(input)
		if idx := slices.Index(p.lowers, lowerPath); idx >= 0 {
			p.inputs[idx] = input // 更新原始输入路径的大小写
		} else {
			p.lowers = append(p.lowers, lowerPath)
			p.inputs = append(p.inputs, input)
			anyChange = true
		}
	}
	return anyChange
}

// AddForce implements [PathArray].
func (p *pathArrayWin) AddForce(paths string) bool {
	anyChange := false
	for _, input := range p.Split(paths) {
		l := len(p.lowers)
		lowerPath := strings.ToLower(input)
		if idx := slices.Index(p.lowers, lowerPath); idx >= 0 && idx == l-1 {
			p.inputs[idx] = input // 刚好是最后一个
		} else if idx >= 0 {
			// 把后n个元素分别向前移动一位，覆盖掉原来的位置，使新元素成为最后一个
			copy(p.lowers[idx:l-1], p.lowers[idx+1:])
			p.lowers[l-1] = lowerPath
			copy(p.inputs[idx:l-1], p.inputs[idx+1:])
			p.inputs[l-1] = input
		} else {
			p.lowers = append(p.lowers, lowerPath)
			p.inputs = append(p.inputs, input)
			anyChange = true
		}
	}
	return anyChange
}

// AddBefore implements [PathArray].
func (p *pathArrayWin) AddBefore(paths string) bool {
	anyChange := false
	for _, input := range slices.Backward(p.Split(paths)) {
		lowerPath := strings.ToLower(input)
		if idx := slices.Index(p.lowers, lowerPath); idx >= 0 {
			p.inputs[idx] = input // 更新原始输入路径的大小写
		} else {
			p.lowers = slices.Insert(p.lowers, 0, lowerPath)
			p.inputs = slices.Insert(p.inputs, 0, input)
			anyChange = true
		}
	}
	return anyChange

}

// AddBeforeForce implements [PathArray].
func (p *pathArrayWin) AddBeforeForce(paths string) bool {
	anyChange := false
	for _, input := range slices.Backward(p.Split(paths)) {
		lowerPath := strings.ToLower(input)
		if idx := slices.Index(p.lowers, lowerPath); idx == 0 {
			p.inputs[idx] = input // 刚好是第一个
		} else if idx > 0 {
			// 把前n个元素分别向后移动一位，覆盖掉原来的位置，使新元素成为第一个
			copy(p.lowers[1:idx+1], p.lowers[0:idx])
			p.lowers[0] = lowerPath
			copy(p.inputs[1:idx+1], p.inputs[0:idx])
			p.inputs[0] = input
		} else {
			p.lowers = slices.Insert(p.lowers, 0, lowerPath)
			p.inputs = slices.Insert(p.inputs, 0, input)
			anyChange = true
		}
	}
	return anyChange
}

// Contains implements [PathArray].
func (p *pathArrayWin) Contains(path string) bool {
	return slices.Contains(p.lowers, strings.ToLower(path))
}

// Delete implements [PathArray].
func (p *pathArrayWin) Delete(paths string) bool {
	anyChange := false
	for _, input := range p.Split(paths) {
		lowerPath := strings.ToLower(input)
		if idx := slices.Index(p.lowers, lowerPath); idx >= 0 {
			p.lowers = slices.Delete(p.lowers, idx, idx+1)
			p.inputs = slices.Delete(p.inputs, idx, idx+1)
			anyChange = true
		}
	}
	return anyChange
}

// Items implements [PathArray].
func (p *pathArrayWin) Items() []string {
	return p.inputs
}

// Iterate implements [PathArray].
func (p *pathArrayWin) Iterate() iter.Seq[string] {
	return func(yield func(string) bool) {
		for _, path := range p.inputs {
			if !yield(path) {
				return
			}
		}
	}
}

// Split implements [PathArray].
func (p *pathArrayWin) Split(path string) (r []string) {
	if path == "" {
		return r
	}
	for part := range strings.SplitSeq(path, ";") {
		r = append(r, p.Normalize(part))
	}
	return r
}

// String implements [PathArray].
func (p *pathArrayWin) String() string {
	return strings.Join(p.inputs, ";")
}

// Normalize 将路径标准化为 Windows 风格，使用 \ 作为分隔符，并将相对路径转换为以 .\ 开头的形式。
func (p *pathArrayWin) Normalize(path string) string {
	path = strings.ReplaceAll(path, "/", "\\")
	path = strings.TrimRight(path, "\\")
	if path[0] != '.' {
		if !fastCheckWin32Abs(path) {
			path = ".\\" + path
		}
	}
	return path
}

// fastCheckWin32Abs 快速检查路径是否为 Windows 绝对路径，输入分隔符必须是 \
func fastCheckWin32Abs(path string) bool {
	if len(path) < 3 {
		return false
	}
	// 检查驱动器字母路径，例如 "C:\"
	if path[1] == ':' && path[2] == '\\' {
		return true
	}
	// 检查以\\开头的路径，例如 "\\server\share"、"\\?\C:\path"
	// 实际\\开头不一定是合法路径，但只要合法一定是绝对路径
	if path[0] == '\\' && path[1] == '\\' {
		return true
	}
	return false
}

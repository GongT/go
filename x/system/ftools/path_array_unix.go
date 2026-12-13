package ftools

import (
	"iter"
	"slices"
	"strings"
)

var _ PathArray = (*pathArrayPosix)(nil)

type pathArrayPosix struct {
	paths []string
}

// Add implements [PathArray].
func (p *pathArrayPosix) Add(paths string) bool {
	anyChange := false
	for _, input := range p.Split(paths) {
		if !p.Contains(input) {
			p.paths = append(p.paths, input)
			anyChange = true
		}
	}
	return anyChange
}

// AddForce implements [PathArray].
func (p *pathArrayPosix) AddForce(paths string) bool {
	anyChange := false
	for _, input := range p.Split(paths) {
		l := len(p.paths)
		if idx := slices.Index(p.paths, input); idx >= 0 && idx == l-1 {
			p.paths[idx] = input // 刚好是最后一个
		} else if idx >= 0 {
			// 把后n个元素分别向前移动一位，覆盖掉原来的位置，使新元素成为最后一个
			copy(p.paths[idx:l-1], p.paths[idx+1:])
			p.paths[l-1] = input
		} else {
			p.paths = append(p.paths, input)
			anyChange = true
		}
	}
	return anyChange
}

// AddBefore implements [PathArray].
func (p *pathArrayPosix) AddBefore(paths string) bool {
	anyChange := false
	for _, input := range slices.Backward(p.Split(paths)) {
		if !p.Contains(input) {
			p.paths = slices.Insert(p.paths, 0, input)
			anyChange = true
		}
	}
	return anyChange
}

// AddBeforeForce implements [PathArray].
func (p *pathArrayPosix) AddBeforeForce(paths string) bool {
	anyChange := false
	for _, input := range slices.Backward(p.Split(paths)) {
		if idx := slices.Index(p.paths, input); idx == 0 {
			p.paths[idx] = input // 刚好是第一个
		} else if idx > 0 {
			// 把前n个元素分别向后移动一位，覆盖掉原来的位置，使新元素成为第一个
			copy(p.paths[1:idx+1], p.paths[0:idx])
			p.paths[0] = input
		} else {
			p.paths = slices.Insert(p.paths, 0, input)
			anyChange = true
		}
	}
	return anyChange
}

// Contains implements [PathArray].
func (p *pathArrayPosix) Contains(path string) bool {
	return slices.Contains(p.paths, path)
}

// Delete implements [PathArray].
func (p *pathArrayPosix) Delete(paths string) bool {
	anyChange := false
	for _, input := range p.Split(paths) {
		idx := slices.Index(p.paths, input)
		if idx != -1 {
			p.paths = slices.Delete(p.paths, idx, idx+1)
			anyChange = true
		}
	}
	return anyChange
}

// Items implements [PathArray].
func (p *pathArrayPosix) Items() []string {
	return p.paths
}

// Iterate implements [PathArray].
func (p *pathArrayPosix) Iterate() iter.Seq[string] {
	return slices.Values(p.paths)
}

// Len implements [PathArray].
func (p *pathArrayPosix) Len() int {
	return len(p.paths)
}

// Normalize implements [PathArray].
func (p *pathArrayPosix) Normalize(path string) string {
	path = strings.TrimRight(path, "/")
	if path[0] != '.' && path[0] != '/' {
		path = "./" + path
	}
	return path
}

// Split implements [PathArray].
func (p *pathArrayPosix) Split(path string) []string {
	if path == "" {
		return nil
	}
	parts := strings.Split(path, ":")
	for i, part := range parts {
		parts[i] = p.Normalize(part)
	}
	return parts
}

// String implements [PathArray].
func (p *pathArrayPosix) String() string {
	return strings.Join(p.paths, ":")
}

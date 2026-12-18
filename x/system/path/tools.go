package fpath

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/gongt/go/internal/myenv"
)

func Clean[T PathLike](p T) *Path {
	return New(filepath.ToSlash(filepath.Clean(ToString(p))))
}

// 判断what是否在container目录下
//   - 虽然what支持相对路径，但最好不要这样，因为基于container而非cwd，后续的路径操作可能会产生意外结果
//   - container必须是绝对路径
//   - 相同路径也会返回true
func IsLocal[T1 PathLike, T2 PathLike](what T1, container T2) bool {
	p_container := toStringAssertAbs(container)
	p_what := toStringMustAbs(what, p_container)

	if !filepath.IsAbs(p_what) {
		p_what = filepath.Join(p_container, p_what)
	} else {
		p_what = filepath.Clean(p_what)
	}

	if myenv.IsWindows {
		p_what = strings.ToLower(p_what)
		p_container = strings.ToLower(p_container)
	}

	rel, err := filepath.Rel(p_container, p_what)
	if err != nil {
		// 绝对路径位于不同卷时不存在包含关系。
		return false
	}
	return filepath.IsLocal(rel)
}

// 将what相对于container的路径返回
//
//   - 虽然what支持相对路径，但最好不要这样，因为基于container而非cwd，后续的路径操作可能会产生意外结果
//
//   - container必须是绝对路径
//
//     ToRelative("/a/b/c/d", "/a/b") => "./c/d"
//     ToRelative("/a/b", "/a/b/c/d") => "../.."
//     ToRelative("/a/b", "/a/b") => "."
//     ToRelative("/a/b/c/d", "/x/y") => "../../a/b/c/d"
func ToRelative[T1 PathLike, T2 PathLike](what_a T1, container_a T2) (string, error) {
	container := toStringAssertAbs(container_a)
	what := toStringMustAbs(what_a, container)

	rel, err := filepath.Rel(container, what)
	if err != nil {
		return "", PathErr.Extend(err).WithDetails("what", what, "container", container)
	}

	if rel != "." && filepath.IsLocal(rel) {
		rel = New(".", rel).Raw()
	}

	return rel, nil
}

// [ToRelative]的Must版本，失败时直接panic
func MustRelative[T1 PathLike, T2 PathLike](what T1, container T2) string {
	if s, err := ToRelative(what, container); err != nil {
		panic(PathErr.Extend(err).WithDetails("what", what, "container", container))
	} else {
		return s
	}
}

// ToCwdRelative 将what相对于当前工作目录的路径返回
//
// 如果无法获取当前工作目录，则原样返回输入路径
func ToCwdRelative[T PathLike](p T) (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return ToString(p), PathErr.Extend(err)
	}
	return ToRelative(p, cwd)
}

func MustCwdRelative[T PathLike](p T) string {
	if s, err := ToCwdRelative(p); err != nil {
		panic(PathErr.Extend(err).WithDetails("path", p))
	} else {
		return s
	}
}

// 判断两个路径是否逻辑相等
//
// 自动基于cwd转换为绝对路径
func IsEquals[T1 PathLike, T2 PathLike](a_ T1, b_ T2) bool {
	a, b := toStringAbsCwd2(a_, b_)

	if a.value == b.value {
		return true
	}

	if myenv.IsWindows {
		a.value = strings.ToLower(a.value)
		b.value = strings.ToLower(b.value)
	}

	return a.Normalize().Raw() == b.Normalize().Raw()
}

// 判断两个路径是否实际相同
//
// 自动基于cwd转换为绝对路径
func IsSameEntity[T1 PathLike, T2 PathLike](a_ T1, b_ T2) bool {
	a, b := toStringAbsCwd2(a_, b_)

	if a.value == b.value {
		return true
	}

	a.RealpathMissing()
	b.RealpathMissing()

	return a.Raw() == b.Raw()
}

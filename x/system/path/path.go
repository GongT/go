package fpath

import (
	"path/filepath"
	"strings"

	"github.com/gongt/go/internal/myenv"
	"github.com/gongt/go/x/system/path/internal"
)

var PathErr = internal.PathErr

type rawer interface {
	Raw() string
}

// 路径对象，所有写操作都会修改原对象
type Path struct {
	value string

	// 规范化缓存
	canonicalizeCache string
}

func Make(path string) Path {
	return Path{
		value: path,
	}
}

// 创建一个新的路径对象
func New(ps ...string) *Path {
	p := strings.Join(ps, "/")

	if p == "" {
		p = "."
	}

	return &Path{
		value:             p,
		canonicalizeCache: "",
	}
}

func (p *Path) push(s string) {
	internal.AssertValidPath(s)
	p.value += "/" + s
	p.canonicalizeCache = ""
}
func (p *Path) replace(s string) {
	internal.AssertValidPath(s)
	p.value = s
	p.canonicalizeCache = ""
}

// 返回路径字符串
//
// Deprecated: 应使用Raw()，
// 绝大多数情况下用户程序不需要规范化路径，
// 反而会破坏符号链接
func (p *Path) String() string {
	p.NeedsNormalize()
	return p.canonicalizeCache
}

func (p *Path) Raw() string {
	if myenv.IsDebug {
		if p.value == "" {
			panic(PathErr.New("Raw: 路径为空"))
		}
	}
	return p.value
}

func (p *Path) Immutable() *IPath {
	return &IPath{value: p.Clone()}
}

// 规范化路径
//   - 将路径中的分隔符统一为正斜杠
//   - 并去除多余的分隔符、点号之类的东西
func (p *Path) Normalize() *Path {
	if p.NeedsNormalize() {
		p.value = p.canonicalizeCache
	}
	return p
}

// NeedsNormalize 判断路径是否需要规范化（同时会更新规范化缓存）
func (p *Path) NeedsNormalize() bool {
	if p.canonicalizeCache == "" {
		p.canonicalizeCache = internal.Clean(p.value)
	}
	return p.canonicalizeCache != p.value
}

// 复制
func (p *Path) Clone() *Path {
	n := &Path{
		value:             p.value,
		canonicalizeCache: p.canonicalizeCache,
	}
	return n
}

// 判断路径是否为绝对路径
func (p *Path) IsAbs() bool {
	return filepath.IsAbs(p.value)
}

// 判断路径是否为根目录（且绝对）
func (p *Path) IsRoot() bool {
	if !p.IsAbs() {
		return false
	}
	p.NeedsNormalize()

	if myenv.IsWindows {
		return filepath.VolumeName(p.canonicalizeCache) == p.canonicalizeCache
	} else {
		return p.canonicalizeCache == "/"
	}
}

// 推入路径片段
func (p *Path) Join[T pathOrFileLike](others ...T) *Path {
	for _, other := range others {
		p.push(ToString(other))
	}
	return p
}

// [Path.Join] 时判断是否为绝对路径，如果是，则直接替换
func (p *Path) Resolve(segments ...string) *Path {
	segments, rooted := internal.ShrinkArguments(segments)
	if rooted {
		p.replace(segments[0])
		segments = segments[1:]
	}
	for _, s := range segments {
		p.push(s)
	}
	return p
}

// Contains 判断当前路径是否包含指定的子路径
func (parent *Path) Contains[T PathLike](children T) bool {
	child := ToPath(children)
	child.NeedsNormalize()

	if !child.IsAbs() {
		panic(PathErr.New("Contains: 判断目标不是绝对路径"))
	}

	parent.NeedsNormalize()
	lp := len(parent.canonicalizeCache)
	lc := len(child.canonicalizeCache)

	if lc < lp {
		// 如果子路径比当前路径短，肯定不包含
		return false
	}
	if parent.canonicalizeCache == child.canonicalizeCache {
		return true
	}
	if !strings.HasPrefix(child.canonicalizeCache, parent.canonicalizeCache) {
		// 如果当前路径不是子路径的前缀，肯定不包含
		return false
	}
	// >= 且 不全等 且 前缀相同 = 字符串一定更长 = 安全访问
	return child.canonicalizeCache[lp] == '/'
}

// [Path.Join] 时判断是否为绝对路径，如果是，则直接替换
func (p *Path) ResolveWith(target rawer) *Path {
	return p.Resolve(target.Raw())
}

// Parent 推入逻辑上一级目录 = Join("..")
//
// 当路径是文件时，这个操作不一定合理，Dir() 会更好
//
// 要保证绝对正确性，则应该先执行 Realpath 系列函数，随后 Dir 和 Parent 完全等价，此时优先使用 Dir()
func (p *Path) Parent() *Path {
	p.push("..")
	return p
}

// Dir 逻辑上级目录 [path.Dir]
//
// 在路径中有符号链接的时候，有些非常特殊的情况会产生错误路径
//
// 如果路径不是目录，用 Parent() 更好
//
// 特殊情况下必须考虑路径中的符号链接，则应该先执行 Realpath 系列函数，随后 Dir 和 Parent 完全等价，此时优先使用 Dir()
func (p *Path) Dir() *Path {
	pos := strings.LastIndexByte(p.value, '/')
	if pos > 0 {
		p.replace(p.value[:pos])
	} else if pos == 0 {
		p.replace("/")
	} else {
		p.replace(".")
	}
	return p
}

// SetDir 修改目录，保留文件名
func (p *Path) SetDir[T PathLike](dir T) *Path {
	d := ToString(dir)
	internal.AssertValidPath(d)
	p.replace(d + "/" + filepath.Base(p.value))
	return p
}

// Base 获取文件名
//
// 修改返回的对象不会影响当前路径对象
func (p *Path) Base() File {
	return NewFile(filepath.Base(p.value))
}

// SetBase 替换文件名
func (p *Path) SetBase[T FileLike](suffix T) *Path {
	return p.Dir().Join(ToFile(suffix))
}

// SetBasePostfix 在文件名后添加字符串，目录不变
func (p *Path) SetBasePostfix(suffix string) *Path {
	return p.SetBase(p.Base().Name() + suffix)
}

// SetBasePrefix 在文件名前添加字符串，目录不变
func (p *Path) SetBasePrefix(prefix string) *Path {
	return p.SetBase(prefix + p.Base().Name())
}

// SetBaseSurround 在文件名前后添加字符串，目录不变
func (p *Path) SetBaseSurround(prefix, suffix string) *Path {
	return p.SetBase(prefix + p.Base().Name() + suffix)
}

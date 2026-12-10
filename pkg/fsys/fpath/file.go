package fpath

import (
	"strings"

	"github.com/gongt/go/internal/myenv"
)

// File 表示一个文件名（不包括任何路径），它是一个不可变对象，不要修改Name字段的值
type File struct {
	Name string // 文件全名，不要修改
}

func NewFile(name string) *File {
	if myenv.IsDebug {
		if strings.Contains(name, "/") || strings.Contains(name, "\\") {
			panic(PathErr.New("文件名不能包含路径分隔符"))
		}
	}
	return &File{
		Name: name,
	}
}

func (f *File) String() string {
	return f.Name
}

// 将文件名拆分为主干和扩展名
//
// 其中扩展名包含点号
func (f *File) SplitExt() (string, string) {
	i := strings.LastIndexByte(f.Name, '.')
	if i == -1 { // 没有扩展名
		return f.Name, ""
	}
	return f.Name[:i], f.Name[i:]
}

// Ext 返回文件名的扩展名部分，包含点
func (f *File) Ext() string {
	i := strings.LastIndexByte(f.Name, '.')
	if i == -1 { // 没有扩展名
		return ""
	}
	return f.Name[i:]
}

// Stem 返回文件名的主干部分，即去掉扩展名的部分
func (f *File) Stem() string {
	i := strings.LastIndexByte(f.Name, '.')
	if i == -1 { // 没有扩展名
		return f.Name
	}
	return f.Name[:i]
}

// WithStem 返回一个新的 File 对象，修改文件名的主干部分，保留原有的扩展名
func (f *File) WithStem(stem string) *File {
	ext := f.Ext()
	return NewFile(stem + ext)
}

// WithExt 返回一个新的 File 对象，修改文件名的扩展名部分，保留原有的主干
func (f *File) WithExt(ext string) *File {
	stem := f.Stem()
	if !strings.HasPrefix(ext, ".") {
		ext = "." + ext
	}
	return NewFile(stem + ext)
}

package sd

import (
	"strings"

	"github.com/coreos/go-systemd/v22/unit"
	fpath "github.com/gongt/go/x/system/path"
)

type unitName struct {
	Unit string // UNIT - unit名称
}

// Type 返回 unit 的类型，即文件扩展名，例如 service、socket 等
func (u *unitName) Type() string {
	t := fpath.NewFile(u.Unit).Ext()
	if t == "" {
		return ""
	}
	return t[1:]
}

// Path 将unit的名称转换为文件路径，只在 path 类型时有效，但此函数不做检查
func (u *unitName) UnescapePath() string {
	return unit.UnitNamePathUnescape(u.Unit)
}

// IsTemplateInstance 判断 unit 是否为模板实例，即名称中是否包含 '@'
func (u *unitName) IsTemplateInstance() bool {
	return strings.Contains(u.Unit, "@")
}

// TemplateName 返回模板单元的名称，例如 foo@xxx.service 中的 foo，不是模板或实例则返回空字符串
func (u *unitName) TemplateName() string {
	parts := strings.SplitN(u.Unit, "@", 2)
	if len(parts) < 2 {
		return ""
	}
	return parts[0]
}

// InstanceName 返回模板实例的实例名称，例如 foo@xxx.service 中的 xxx，不是实例则返回空字符串
func (u *unitName) InstanceName() string {
	parts := strings.SplitN(u.Unit, "@", 2)
	if len(parts) < 2 {
		return ""
	}
	return fpath.NewFile(parts[1]).Stem()
}

// UnescapedInstanceName 返回模板实例的实例名称的未转义形式，例如 foo@xxx-yyy.service 中的 xxx/yyy，不是实例则返回空字符串
func (u *unitName) UnescapedInstanceName() string {
	return unit.UnitNameUnescape(u.InstanceName())
}

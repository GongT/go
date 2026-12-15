package ftools

import (
	"slices"
	"testing"

	"github.com/gongt/go/internal/myenv/mytest"
	"github.com/gongt/go/x/logger"
	"github.com/stretchr/testify/assert"
)

func TestPathArrayPosix(t *testing.T) {
	defer mytest.StartTesting(t)()

	p := NewPathArrayPosix("")

	// 验证 POSIX 路径标准化和分隔符拆分。
	assert.Equal(t, "./bin/tools", p.Normalize("bin/tools/"))
	assert.Equal(t, "/usr/bin", p.Normalize("/usr/bin/"))
	assert.Equal(t, []string{"./bin", "/usr/bin", "./tools"}, p.Split("bin:/usr/bin:tools"))
	assert.Equal(t, []string(nil), p.Split(""))

	// 验证添加、去重、查询以及移动路径的顺序。
	assert.True(t, p.Add("bin:/usr/bin:bin"))
	assert.Equal(t, []string{"./bin", "/usr/bin"}, p.Items())
	assert.False(t, p.Add("bin:/usr/bin"))
	assert.True(t, p.Contains("./bin"))
	assert.False(t, p.Contains("./missing"))
	assert.Equal(t, 2, p.Len())

	assert.False(t, p.AddForce("bin:/usr/bin"))
	assert.Equal(t, []string{"./bin", "/usr/bin"}, p.Items())

	assert.True(t, p.AddBefore("tools:bin"))
	assert.Equal(t, []string{"./tools", "./bin", "/usr/bin"}, p.Items())
	assert.False(t, p.AddBeforeForce("tools"))
	assert.Equal(t, []string{"./tools", "./bin", "/usr/bin"}, p.Items())
	assert.False(t, p.AddBeforeForce("bin"))
	assert.Equal(t, []string{"./bin", "./tools", "/usr/bin"}, p.Items())

	// 验证删除、序列化和迭代结果。
	assert.True(t, p.Delete("tools:/usr/bin"))
	assert.Equal(t, []string{"./bin"}, p.Items())
	assert.False(t, p.Delete("missing"))
	assert.Equal(t, "./bin", p.String())
	assert.Equal(t, []string{"./bin"}, slices.Collect(p.Iterate()))
	assert.Equal(t, 1, p.Len())

	// 验证最终字符串
	assert.Equal(t, "./bin", p.String())
}

func TestPathArrayPosixAddForceDuplicates(t *testing.T) {
	defer mytest.StartTesting(t)()

	p := NewPathArrayPosix("")
	// 重复输入应保持唯一，并将强制添加的路径移动到末尾。
	assert.True(t, p.AddForce("bin:bin:tools:bin"))
	assert.Equal(t, []string{"./tools", "./bin"}, p.Items())
}

func TestPathArrayWindows(t *testing.T) {
	defer mytest.StartTesting(t)()

	p := NewPathArrayWindows("")

	// 验证 Windows 分隔符、相对路径格式和绝对路径识别。
	assert.Equal(t, `.\bin\tools`, p.Normalize("bin/tools/"))
	assert.Equal(t, `C:\Program Files`, p.Normalize(`C:\Program Files\`))
	assert.Equal(t, []string{`.\bin`, `C:\Program Files`, `\\server\share`}, p.Split(`bin;C:\Program Files;\\server\share`))
	assert.Equal(t, []string(nil), p.Split(""))

	// 验证路径按大小写不敏感去重，同时保留最新输入的大小写。
	assert.True(t, p.Add(`Bin;C:\Tools;bin`))
	assert.Equal(t, []string{`.\bin`, `C:\Tools`}, p.Items())
	assert.False(t, p.Add(`BIN;c:\tools`))
	assert.Equal(t, []string{`.\BIN`, `c:\tools`}, p.Items())
	assert.True(t, p.Contains(`.\bin`))
	assert.False(t, p.Contains(`missing`))
	assert.Equal(t, 2, p.Len())

	assert.False(t, p.AddForce(`BIN;c:\tools`))
	assert.Equal(t, []string{`.\BIN`, `c:\tools`}, p.Items())

	assert.True(t, p.AddBefore(`new;bin`))
	assert.Equal(t, []string{`.\new`, `.\bin`, `c:\tools`}, p.Items())
	assert.False(t, p.AddBeforeForce(`bin`))
	assert.Equal(t, []string{`.\bin`, `.\new`, `c:\tools`}, p.Items())

	// 验证删除、序列化和迭代结果。
	assert.True(t, p.Delete(`NEW;C:\TOOLS`))
	assert.Equal(t, []string{`.\bin`}, p.Items())
	assert.False(t, p.Delete(`missing`))
	assert.Equal(t, `.\bin`, p.String())
	assert.Equal(t, []string{`.\bin`}, slices.Collect(p.Iterate()))
	assert.Equal(t, 1, p.Len())

	// 验证最终字符串
	assert.Equal(t, `.\bin`, p.String())
}

func TestPathArrayWindowsAddForceDuplicates(t *testing.T) {
	defer mytest.StartTesting(t)()

	p := NewPathArrayWindows("")
	// 大小写不同的重复项仍应保持唯一，并移动到末尾。
	assert.True(t, p.AddForce("bin;BIN;tools;bin"))
	assert.Equal(t, []string{`.\tools`, `.\bin`}, p.Items())
}

func TestEnv(t *testing.T) {
	defer mytest.StartTesting(t)()

	r := GetPathEnvArray()
	assert.NotNil(t, r)
	assert.True(t, r.Len() >= 0)

	logger.Info(r.String())
}

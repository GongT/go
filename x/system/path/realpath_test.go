package fpath

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/gongt/go/internal/myenv"
	"github.com/gongt/go/internal/myenv/mytest"
	"github.com/stretchr/testify/require"
)

func panicif(err error) {
	if err != nil {
		panic(err)
	}
}

func test_content(path string, expected string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if string(data) != expected {
		return fmt.Errorf("content mismatch: expected %q, got %q", expected, string(data))
	}
	return nil
}

type Files struct {
	TextFile1    string
	MissingFile1 string
	TextFile2    string

	LinkSimple    string
	LinkSimpleBrk string

	LinkToLink string

	LinkUpper string
	LinkDown  string

	LinkDir        string
	LinkMissingDir string
	LinkDirBrk     string
	ExpectedDir    string

	SelfLink string

	FindThroughLink       string
	FindThroughLink2      string
	FindThroughDirUpper   string
	LinkThroughDirRecurse string
}

func createTestFiles(dir string) Files {
	var r Files

	r.TextFile1 = filepath.Join(dir, "a/b/c/d/e/f/g/file1.txt")
	panicif(os.MkdirAll(filepath.Dir(r.TextFile1), 0o755))
	panicif(os.WriteFile(r.TextFile1, []byte("content1"), 0o600))

	r.TextFile2 = filepath.Join(dir, "a/b/c/file2.txt")
	panicif(os.WriteFile(r.TextFile2, []byte("content2"), 0o600))

	r.LinkSimple = filepath.Join(dir, "a/b/c/d/e/f/g/link-simple")
	panicif(os.Symlink("./file1.txt", r.LinkSimple))

	r.LinkSimpleBrk = filepath.Join(dir, "a/b/c/d/e/f/g/broken-simple")
	panicif(os.Symlink("./missing-file", r.LinkSimpleBrk))
	r.MissingFile1 = filepath.Join(dir, "a/b/c/d/e/f/g/missing-file")

	r.LinkUpper = filepath.Join(dir, "a/b/c/d/e/f/g/link-upper")
	panicif(os.Symlink("../../../../file2.txt", r.LinkUpper))

	r.LinkToLink = filepath.Join(dir, "a/b/c/d/e/f/g/link-to-link")
	panicif(os.Symlink("./link-upper", r.LinkToLink))

	r.LinkDown = filepath.Join(dir, "link-down")
	panicif(os.Symlink("a/b/c/d/e/f/g/file1.txt", r.LinkDown))

	r.LinkDir = filepath.Join(dir, "dir/link-e")
	panicif(os.MkdirAll(filepath.Dir(r.LinkDir), 0o755))
	panicif(os.Symlink("../a/b/c/d/e", r.LinkDir))
	panicif(os.Symlink("./link-e", filepath.Join(dir, "dir/r1")))
	panicif(os.Symlink("./r1", filepath.Join(dir, "dir/r2")))

	r.LinkDirBrk = filepath.Join(dir, "dir/link-broken")
	r.LinkMissingDir = filepath.Join(dir, "dir/ptr_to_missing")
	r.ExpectedDir = filepath.Join(dir, "dir/no-such-dir")
	panicif(os.Symlink("./ptr_to_missing", r.LinkDirBrk))
	panicif(os.Symlink("no-such-dir", r.LinkMissingDir))

	r.SelfLink = filepath.Join(dir, "self-link")
	panicif(os.Symlink("self-link", r.SelfLink))

	r.FindThroughLink = dir + "/dir/link-e/f/g/file1.txt"
	r.FindThroughLink2 = dir + "/dir/link-e/f/g/link-simple"
	r.FindThroughDirUpper = dir + "/dir/link-e/../../d/e/f/g/link-upper"
	r.LinkThroughDirRecurse = filepath.Join(dir, "dir/r2/f/g/link-simple")

	panicif(test_content(r.LinkSimple, "content1"))
	panicif(test_content(r.LinkUpper, "content2"))

	return r
}

func TestRealpath(t *testing.T) {
	defer mytest.StartTesting(t)()

	tempDir := t.TempDir()
	files := createTestFiles(tempDir)

	file, _ := myenv.CurrentFileLine()
	_, base := filepath.Split(file)
	p := New(base)
	p.MustRealpath()
	require.Equal(t, file, p.String())

	t.Run("Optional", func(t *testing.T) {
		allCases(t, files, execOptional, 0)
	})

	t.Run("Existing", func(t *testing.T) {
		allCases(t, files, execExisting, 1)
	})

	t.Run("Missing", func(t *testing.T) {
		allCases(t, files, execMissing, 2)
	})
}

func allCases(t *testing.T, files Files, exec func(*Path) error, mode int) {
	var p *Path

	p = New(files.LinkSimple)
	require.NoError(t, exec(p))
	require.Equal(t, files.TextFile1, p.String())

	p = New(files.LinkSimpleBrk)
	if mode == 1 { // Existing模式必须存在
		require.Error(t, exec(p))
		require.Equal(t, files.LinkSimpleBrk, p.String(), "出错时不能修改对象")
	} else {
		require.NoError(t, exec(p))
		require.Equal(t, files.MissingFile1, p.String())
	}

	p = New(files.LinkUpper)
	require.NoError(t, exec(p))
	require.Equal(t, files.TextFile2, p.String())

	p = New(files.LinkToLink)
	require.NoError(t, exec(p))
	require.Equal(t, files.TextFile2, p.String())

	p = New(files.LinkDown)
	require.NoError(t, exec(p))
	require.Equal(t, files.TextFile1, p.String())

	p = New(files.FindThroughLink)
	require.NoError(t, exec(p))
	require.Equal(t, files.TextFile1, p.String())

	p = New(files.FindThroughLink2)
	require.NoError(t, exec(p))
	require.Equal(t, files.TextFile1, p.String())

	p = New(files.FindThroughDirUpper)
	require.NoError(t, exec(p))
	require.Equal(t, files.TextFile2, p.String())

	p = New(files.LinkThroughDirRecurse)
	require.NoError(t, exec(p))
	require.Equal(t, files.TextFile1, p.String())

	f := filepath.Join(files.LinkDirBrk, "file1.txt")
	p = New(f)
	if mode == 2 { // Missing模式允许不存在的路径
		require.NoError(t, exec(p))
		require.Equal(t, filepath.Join(files.ExpectedDir, "file1.txt"), p.String())
	} else {
		require.Error(t, exec(p))
		require.Equal(t, f, p.String(), "出错时不能修改对象")
	}

	p = New(files.SelfLink)
	require.Error(t, exec(p))
	require.Equal(t, files.SelfLink, p.String(), "出错时不能修改对象")
}

func execOptional(p *Path) error {
	return p.Realpath()
}
func execExisting(p *Path) error {
	return p.RealpathExisting()
}
func execMissing(p *Path) error {
	return p.RealpathMissing()
}

func TestRealpathBoundary(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 准备绝对链接、双向循环以及普通文件下的无效路径。
	dir := t.TempDir()
	target := New(dir).Join("target").Raw()
	absoluteLink := New(dir).Join("absolute-link").Raw()
	loopA := New(dir).Join("loop-a").Raw()
	loopB := New(dir).Join("loop-b").Raw()
	missing := New(dir).Join("missing").Raw()
	missingChild := New(dir).Join("missing", "child").Raw()
	broken := New(dir).Join("broken").Raw()
	brokenChild := New(dir).Join("broken", "child").Raw()
	fileChild := New(dir).Join("target", "child").Raw()
	require.NoError(t, os.WriteFile(target, []byte("内容"), 0o600))
	require.NoError(t, os.Symlink(target, absoluteLink))
	require.NoError(t, os.Symlink("loop-b", loopA))
	require.NoError(t, os.Symlink("loop-a", loopB))
	require.NoError(t, os.Symlink("missing", broken))

	// 构造 51 层链接，分别从第 1 层和第 2 层验证深度边界。
	for i := range 51 {
		name := fmt.Sprintf("chain-%02d", i)
		next := fmt.Sprintf("chain-%02d", i+1)
		if i == 50 {
			next = "target"
		}
		require.NoError(t, os.Symlink(next, New(dir).Join(name).Raw()))
	}

	modes := []struct {
		name string
		exec func(*Path) error
	}{
		{"普通模式", (*Path).Realpath},
		{"必须存在", (*Path).RealpathExisting},
		{"允许缺失", (*Path).RealpathMissing},
	}
	cases := []struct {
		name     string
		path     string
		expected [3]string
		fails    [3]bool
	}{
		{"普通文件", target, [3]string{target, target, target}, [3]bool{}},
		{"绝对链接", absoluteLink, [3]string{target, target, target}, [3]bool{}},
		{"缺失末项", missing, [3]string{"", "", missing}, [3]bool{true, true, false}},
		{"缺失中间目录", missingChild, [3]string{"", "", missingChild}, [3]bool{true, true, false}},
		{"损坏的末项链接", broken, [3]string{missing, "", missing}, [3]bool{false, true, false}},
		{"损坏链接后的路径", brokenChild, [3]string{"", "", missingChild}, [3]bool{true, true, false}},
		{"链接循环", loopA, [3]string{}, [3]bool{true, true, true}},
	}

	// 各模式分别验证结果、循环错误，以及失败时绝对路径对象不变。
	for modeIndex, mode := range modes {
		t.Run(mode.name, func(t *testing.T) {
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					p := New(tc.path)
					p.String()
					err := mode.exec(p)
					if tc.fails[modeIndex] {
						require.Error(t, err)
						if tc.path == loopA {
							require.ErrorContains(t, err, ErrLoop.Error())
						}
						require.Equal(t, tc.path, p.Raw(), "解析失败时路径不能改变")
						require.Equal(t, tc.path, p.String(), "解析失败时缓存不能改变")
						return
					}
					require.NoError(t, err)
					require.Equal(t, tc.expected[modeIndex], p.Raw())
					require.Equal(t, tc.expected[modeIndex], p.String(), "解析成功后缓存应更新")
					require.False(t, p.NeedsNormalize())
				})
			}

			// 普通文件不能作为目录，即使允许路径缺失也应报错。
			p := New(fileChild)
			require.Error(t, mode.exec(p))
			require.Equal(t, fileChild, p.Raw(), "解析失败时路径不能改变")

			// 50 层链接可以解析，51 层链接超过限制。
			p = New(dir).Join("chain-01")
			require.NoError(t, mode.exec(p))
			require.Equal(t, target, p.Raw())
			p = New(dir).Join("chain-00")
			err := mode.exec(p)
			require.ErrorContains(t, err, ErrLoop.Error())
			require.Equal(t, New(dir).Join("chain-00").Raw(), p.Raw(), "解析失败时路径不能改变")
		})
	}
}

func TestRealpathRelativeAndMust(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 相对路径以当前工作目录解析，Must 方法成功时更新路径。
	cwd, err := os.Getwd()
	require.NoError(t, err)
	modes := []struct {
		name string
		must func(*Path)
	}{
		{"普通模式", (*Path).MustRealpath},
		{"必须存在", (*Path).MustRealpathExisting},
		{"允许缺失", (*Path).MustRealpathMissing},
	}
	for _, mode := range modes {
		t.Run(mode.name, func(t *testing.T) {
			p := New(".")
			mode.must(p)
			require.Equal(t, New(cwd).String(), p.Raw())

			// 循环链接在所有模式下都必须触发 panic。
			dir := t.TempDir()
			loop := New(dir).Join("loop").Raw()
			require.NoError(t, os.Symlink("loop", loop))
			p = New(loop)
			require.Panics(t, func() { mode.must(p) })
			require.Equal(t, loop, p.Raw(), "解析失败时路径不能改变")
		})
	}
}

package cache

import "github.com/gongt/go/pkg/fsys/fpath"

type GitInfo struct {
	Branch  string // 分支名称、标签、提交哈希
	RepoUrl string // 仓库完整URL 或者 用户名/仓库名
}

func NewGitRepoCache() (*StoreMetadata[GitInfo], error) {
	return NewCommonStore("git-repo", gitSync)
}

func gitSync(path *fpath.IPath, input GitInfo, prev string) (string, error) {
	// 这里实现 Git 仓库缓存的同步逻辑
	return "", nil
}

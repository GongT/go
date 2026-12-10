# Container Tool 构建工具

用于在构建阶段提供各种辅助功能。通过调用buildah、skopeo等工具实现容器镜像的构建、管理和推送。

主要思想:

`一些文件` + `一段脚本` + `上一层镜像` = `新镜像`

在主机中准备好需要的文件、脚本，尽可能减少容器内的网络操作，提高可复现性。    
通过`RUN --mount`而非普遍的`COPY && RUN`，使得脚本不进镜像。    
内置各种工具的缓存，例如`dnf`、`apt`、`apk`、`ccache`、`pip`、`pnpm`。

主要功能:

- 文件准备阶段
	- git 克隆或者拉取代码
	- github release api调用
	- 下载、解压缩文件
- 执行阶段
	- 生成Dockerfile并调用buildah构建镜像
	- 添加--cache-from等参数
	- 管理镜像的标签和元数据
	- 推送镜像到远程仓库
- 生成github actions workflow文件
	- 多步骤构建分step
	- CI操作命令
- 将各种信息记录到元数据中，供启动时监管程序读取并提供额外功能
	- 健康检查信息（oci不支持此功能）
	- 网络要求、非随机端口映射
	- 额外挂载信息、公共socket文件管理、dbus信息

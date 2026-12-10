# Container Tool 守护程序

运行在容器中，作为entrypoint启动，必须与外部程序（supervisor）配合使用

功能:

- 与外部程序进行通信
	- 接收指令并执行相应systemd操作
	- 处理外部传入的systemd notify socket（例如通知当前状态）
- 根据参数决定操作: 启动systemd、进入shell
- 管理容器内的服务
	- 操作启动、停止等
	- 监控各种服务状态并通知外部程序
	- 负责作为自定义服务的启动器，提供加载机密变量、等待服务就绪等（例如给老服务添加systemd-notify支持）功能
- 初始化脚本调用
	- 在systemd启动前调用 /entrypoint/prestart.d 目录中的脚本或程序
	- 外部程序要求reload时调用 /entrypoint/reload.d 目录中的脚本或程序
	- 配置（全局）环境变量等
- 构建期间功能
	- 提供各种systemd unit操作的辅助功能

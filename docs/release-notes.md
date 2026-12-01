内阁 Linux 1.1.1：Linux 常驻服务端与安卓客户端正式发行。

- 移除 Windows 桌面、托盘、Fyne 和 EXE 发布链；Linux 默认单线程、128MB Hash、每步一秒。
- 新增空闲休眠：无任务时不加载引擎，空闲两分钟释放模型和 Hash，新局面自动唤醒。
- 预编译包带 Docker Compose 与 systemd 示例；首次启动可直接从网页安装官方引擎配套。
- 安卓修复首页 GitHub/诊断按钮无响应、详情卡片无法拖动；保留紧凑悬浮窗与完整识别模型。
- 手机、后台同步实际参数和资源限制；项目主页、自建说明和部署入口统一指向本仓库。
- 正式 APK 使用固定签名；缺少密钥会阻止发布，不再静默使用临时 debug 签名。

下载 `cabinet-linux-arm64.apk` 与 `cabinet-server-linux-amd64.tar.gz`，部署方法见仓库 docs/linux-server.md。
旧 Linux 测试包签名不同，首次换正式版需卸载 Linux 测试包再安装并重新扫码；上游原版可保留。
服务端更新前备份完整数据目录，升级保持原挂载，避免配对凭据变化。

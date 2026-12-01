<p align="center"><img src="内阁.png" width="100" alt="内阁 Linux"/></p>

# 内阁 Linux · Cabinet Linux

**可自建的轻量象棋分析服务：Linux 后台常驻，安卓识别棋盘，悬浮窗查看分析。**

[下载正式版](https://github.com/huanfeng123/cabinet-linux/releases/latest) · [部署教程](docs/linux-server.md) · [功能说明](docs/用户说明书.md) · [问题反馈](https://github.com/huanfeng123/cabinet-linux/issues)

本项目由 [huanfeng123](https://github.com/huanfeng123) 维护，基于 [Silva6c/cabinet](https://github.com/Silva6c/cabinet) 改造。
发布目标为 **Linux 无桌面服务端 + Android 客户端**；已移除 Windows 托盘、Fyne 图形界面和 EXE 发布链。

## 能做什么

- **安卓识别与悬浮窗**：录屏识别象棋画面，紧凑棋盘、走法建议、分值和详情；卡片可拖动。
- **Linux 分析后台**：皮卡鱼引擎、NNUE、OBK 开局库及历史建议复用，通过 WSS 返回分析结果。
- **扫码连接**：网页后台生成二维码，手机一次导入服务器地址、令牌和证书指纹。
- **资源保护**：识别宿主机/容器内存与 CPU 配额，限制 Hash 和线程；网页、手机同步实际生效参数。
- **网页管理**：设备连接、引擎状态、资源使用、算力调参、开局库导入/启停、官方引擎配套更新与回退。
- **诊断排障**：后台保留有界诊断；手机支持查看/分享最近日志，隐藏配对凭据。
- **空闲休眠**：默认无任务 2 分钟后退出引擎，释放模型和 Hash，新局面自动唤醒。
- **轻量部署**：服务不依赖桌面、CGO、Go 或 Android SDK；预编译包支持 Docker 常驻和自动重启。

手机只负责识别与显示，分析在你的服务器完成。软件不自动走子，不包含点击注入或无障碍代操作。
适用于个人学习、离线复盘或已获授权的环境；详见 [设计边界](DESIGN_BOUNDARIES.md)。

## 快速部署

推荐 Linux x86_64 / amd64，至少为容器保留 **512MB 内存、1 CPU**；宿主机还需系统自身的余量。
Android 8.0+、ARM64 手机安装 `cabinet-linux-arm64.apk`。固定包名 `com.cabinet.linux`，可与上游原版并存。

1. 从 [Releases](https://github.com/huanfeng123/cabinet-linux/releases/latest) 下载 Linux 包和安卓 APK。
2. 解压 Linux 包，在解压目录运行：

```sh
tar -xzf cabinet-server-linux-amd64.tar.gz
CABINET_PUBLIC_URL=wss://你的服务器IP:9527/ws docker compose up -d --build
cat data/admin-password
```

3. 放行 **TCP 9527、9528**，访问 `https://你的服务器IP:9528/`，用户名 `admin`。
4. 初次部署在后台点击“检查官方更新”→“安装更新”，自动获取配套引擎和 NNUE；需要服务器能访问 GitHub。
5. 安卓扫码连接，授权悬浮窗和录屏，再打开要分析的棋盘画面。

首次访问使用自签证书，核对后信任；证书、令牌、密码和数据库持久保存在 `data/`，升级不要删除。
当前仓库如果为私有，下载和查看教程需登录有权限的 GitHub 账号；以仓库实际可见性为准。

## 轻量与运行边界

- 新部署：**1 线程、128MB Hash、单路线、每步最多 1 秒**；已有用户配置不会被默认值覆盖。
- 初次启动按需加载引擎；空闲 2 分钟释放子进程，休眠后的首步需等待模型加载。
- 诊断内存有界；容器日志轮转；后台页面隐藏时停止状态请求，不进行自动更新轮询。
- Go 服务按内存预算设置软内存限制；这不包含独立皮卡鱼进程，也不代表总内存硬上限。
- 512MB / 1 CPU / 128MB Hash 的既有实测总占用约 265–270MB，实际随模型、库和分析变化。
- 256MB 容器的完整引擎初始化测试未通过，不宣称支持 256MB 分析部署。不要把 Hash 数值当成总内存。

## 部署、更新和开发

- [完整部署教程](docs/linux-server.md)：Docker / 无 Docker、端口、首次安装、升级、备份和排障。
- [功能说明](docs/用户说明书.md)：手机、后台和开局库管理。
- [维护与升级](docs/小白更新手册.md)：保留凭据升级、回退、签名与手机安装。
- [通信协议](docs/protocol-v1.md) · [技术结构](docs/technical-overview.md)。

Linux 源码开发使用 `go.mod` 指定的工具链：

```sh
make test
make vet
make package
```

安卓测试与正式 APK 由 GitHub Actions 构建。本机无需安装 Java/Android SDK。
正式发布使用 `linux-v<VERSION>` 标签，通过测试后交付服务端包、固定签名 APK、校验和与签名证书摘要。
仓库维护者需预先配置 `CABINET_KEYSTORE_B64`、`CABINET_STORE_PWD`、`CABINET_KEY_PWD` Secrets；缺少签名会阻止正式发布。

## 许可与致谢

项目使用 [GPL-3.0](LICENSE)。分发修改版本时应提供对应源码并保留原作者和第三方声明。
引擎、模型和自备开局库分别遵循各自许可证，服务端包不捆绑开局库或引擎。

感谢上游 [Silva6c/cabinet](https://github.com/Silva6c/cabinet)、[Pikafish](https://github.com/official-pikafish/Pikafish)、DroidFish、VinXiangQi、棋盘识别模型和象棋鱼等项目。
完整依赖许可与来源见 [THIRD-PARTY-NOTICES.md](THIRD-PARTY-NOTICES.md)。

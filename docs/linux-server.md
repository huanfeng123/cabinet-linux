# 🚀 Linux 服务端部署教程

[← 返回项目首页](../README.md) · [下载正式版](https://github.com/huanfeng123/cabinet-linux/releases/latest) · [查看功能说明](用户说明书.md)

> **完整流程：准备 Docker → 下载服务端 → 启动 → 获取后台密码 → 安装引擎 → 手机扫码。**
>
> 不需要在服务器编译程序，也不需要安装 Go、Java 或 Android SDK。

## 1. 部署前准备

| 项目 | 要求 |
| --- | --- |
| 服务器系统 | Linux x86_64 / amd64，`uname -m` 应显示 `x86_64` |
| 运行资源 | 容器至少预留 **512MB 内存、1 CPU**；主机另留系统余量，建议 1 核 1GB 起 |
| 容器工具 | Docker Engine + Docker Compose 插件，使用 `docker compose` 命令 |
| 网络 | 服务器能下载 GitHub Release、容器基础镜像和系统依赖 |
| 手机 | Android 8.0+、ARM64，安装本仓库正式 APK |
| 操作账号 | 以下按 root 或具备安装目录、Docker 权限的账号编写 |

先检查 Docker 是否可用：

```bash
docker info
docker compose version
```

如果没有安装，按自己的发行版使用 [Docker 官方安装教程](https://docs.docker.com/engine/install/)；[Ubuntu 安装教程](https://docs.docker.com/engine/install/ubuntu/) 和 [Compose 插件安装教程](https://docs.docker.com/compose/install/linux/) 可直接参考。安装后重新执行上面的检查。

还需 `curl` 和 `tar`。Ubuntu / Debian 缺少下载工具时可安装：

```bash
apt-get update
apt-get install -y curl ca-certificates
```

### 放行端口

在**云服务器安全组**与**系统防火墙**中允许入站：

| 协议 / 端口 | 用途 |
| --- | --- |
| TCP **9528** | HTTPS 网页管理后台 |
| TCP **9527** | 安卓 WSS 分析连接 |

只放行一个端口不够。SSH 端口按自己的运维配置保留，不需要为本项目新增其他端口。

## 2. 下载并解压服务端

推荐固定安装到 `/opt/cabinet`，后面的密码和数据路径都以此为例。

```bash
mkdir -p /opt/cabinet
cd /opt/cabinet
curl -fL --retry 3 -o cabinet-server-linux-amd64.tar.gz \
  https://github.com/huanfeng123/cabinet-linux/releases/latest/download/cabinet-server-linux-amd64.tar.gz
tar -xzf cabinet-server-linux-amd64.tar.gz
```

解压后应包含 `cabinet-server`、`compose.yaml`、`Dockerfile` 和 `README.md`。

**也可以手动下载：** 打开 [正式版下载页](https://github.com/huanfeng123/cabinet-linux/releases/latest)，展开 **Assets**，下载 `cabinet-server-linux-amd64.tar.gz`，上传到服务器后解压。不要选 **Source code**，那是源码，不是可直接运行的服务端包。

## 3. 填公网地址，启动后台

**把下面的 `你的公网IPv4或域名` 改成手机能访问的真实地址，再执行。**

```bash
cd /opt/cabinet
CABINET_HOST="你的公网IPv4或域名"
printf 'CABINET_PUBLIC_URL=wss://%s:9527/ws\n' "$CABINET_HOST" > .env
docker compose up -d --build
```

例如公网 IP 为 `203.0.113.10` 时，`.env` 内容应是 `CABINET_PUBLIC_URL=wss://203.0.113.10:9527/ws`。这个 IP 仅供演示，请使用自己的真实公网地址。

首次构建会下载基础镜像和运行依赖，不会在服务器编译 Go。等待命令完成，再检查状态：

```bash
cd /opt/cabinet
docker compose ps
docker compose logs --tail=50
```

正常时服务显示运行中，日志会提示 HTTPS 后台和密码文件位置。**日志不会直接打印管理密码。**

`-d` 表示后台运行，关闭 SSH 窗口不会停止服务。容器使用 `unless-stopped` 重启策略；Docker 随系统启动时自动恢复，手动停止的容器需自行启动。

## 4. 获取密码，登录网页

启动后等待几秒，在服务器上执行：

```bash
cat /opt/cabinet/data/admin-password
```

| 项目 | 内容 |
| --- | --- |
| 浏览器地址 | **`https://你的公网IPv4或域名:9528/`** |
| 用户名 | **`admin`** |
| 密码 | 上面命令输出的完整随机字符串 |
| 密码保存位置 | **`/opt/cabinet/data/admin-password`** |

> [!IMPORTANT]
> **没有通用默认密码，每套首次部署都会随机生成。** 请复制完整字符串，不要填写服务器 root 密码，也不要填写手机配对令牌。正常重启和保留数据升级后，密码不变。

浏览器第一次可能提示“连接不安全 / 证书不受信任”，因为默认使用自签证书。确认访问的是自己的服务器，核对证书后，在浏览器“高级”中继续访问。

> [!NOTE]
> `https://` 不能省略或改成 `http://`。首次登录成功后没有引擎分析是正常的，下一步安装皮卡鱼配套。

<p align="center"><img src="images/web-dashboard.png" width="1000" alt="网页后台：运行概览、算力设置与手机配对" /></p>

### 忘记密码、密码文件找不到怎么办？

- 忘记密码：再次执行上面的 `cat` 命令即可查看，不需要重新部署。
- 文件不存在：先等待几秒；仍没有则执行 `docker compose ps` 和 `docker compose logs --tail=100`，排查启动失败。
- 自定义安装目录：在自己的安装目录执行 `cat data/admin-password`，不要照搬 `/opt/cabinet`。
- 手动修改密码：先停止服务，编辑 `data/admin-password`，填写**至少 16 个字符**的新密码，再启动。不要删除整个 `data/` 来重置密码。

## 5. 在网页安装皮卡鱼引擎

登录后找到 **“引擎与开局库”**：

1. 点击 **“检查官方更新”**，等待出现可用版本。
2. 点击 **“安装更新”**，确认后等待下载、解压和验证。
3. 安装成功会自动重启，刷新页面即可。

服务端会配套安装官方 Linux universal 引擎和匹配的 NNUE，不需要手工寻找两份文件。下载期间服务器需要能访问 GitHub；如果失败，查看“近期诊断”和引擎更新提示。

**“空闲休眠”不是报错：** 默认收到分析任务才加载引擎，空闲 2 分钟后退出引擎释放内存，新局面会自动唤醒。

**开局库可以暂时不装。** 有需要时再导入自行获取的 `.obk` 文件，网页单文件最多 64MB；软件不附送开局库。

<details>
<summary>无法在线下载时：手动安装引擎与 NNUE</summary>

从 [Pikafish 官方发布页](https://github.com/official-pikafish/Pikafish/releases) 获取与 CPU 匹配的 Linux 引擎及同一配套 NNUE，分别放到：

- `/opt/cabinet/data/library/engine/pikafish`
- `/opt/cabinet/data/library/nnue/pikafish.nnue`

引擎需可执行，然后重启：

```bash
cd /opt/cabinet
chmod 755 data/library/engine/pikafish
docker compose restart
```

</details>

## 6. 安装安卓软件，扫码连接

1. 从 [正式版 Assets](https://github.com/huanfeng123/cabinet-linux/releases/latest) 下载 **`cabinet-linux-arm64.apk`** 并安装。
2. 打开 **“内阁 Linux” → “扫一扫”**，扫描网页后台“手机配对”的二维码。
3. 地址、配对令牌和证书指纹会自动填入，先测试连接。
4. 按提示授予悬浮窗、通知和录屏权限，再打开棋盘画面。

<p align="center"><img src="images/android-overlay.jpg" width="280" alt="手机端小棋盘、走法提示和可拖动分析详情卡片" /></p>

手机不必和服务器连接同一 Wi-Fi，只要能访问服务器公网地址即可。Android 14+ 每次新的录屏会话需要重新授权。

二维码包含手机连接凭据，不是后台登录密码，请勿公开。截图中的二维码已遮挡，不能拿示例图片扫码连接。

旧 Linux 测试包与正式版签名不同，首次迁移需卸载 **“内阁 Linux”测试包** 再安装并重新扫码；上游原版可保留，但不要同时运行两个悬浮窗。

## 7. 后台运行、重启与查看日志

以下命令都先进入安装目录：

```bash
cd /opt/cabinet
```

| 操作 | 命令 |
| --- | --- |
| 查看运行状态 | `docker compose ps` |
| 查看最近日志 | `docker compose logs --tail=100` |
| 持续查看日志 | `docker compose logs -f --tail=100`（Ctrl+C 仅退出查看） |
| 查看资源占用 | `docker stats --no-stream` |
| 重启 | `docker compose restart` |
| 停止但保留数据 | `docker compose stop` |
| 再次启动 | `docker compose up -d` |
| 再次查看后台密码 | `cat data/admin-password` |

默认资源上限为 512MB / 1 CPU，容器日志轮转最多 3×10MB。
默认分析参数为 1 线程、128MB Hash、1 秒思考时间；网页与手机设置均受服务器预算保护。
实测休眠后 Docker 工作内存约 9–10MiB，包含文件缓存的统计约 52–57MiB；分析期间分别约 266–267MiB、310–314MiB。实际占用随模型、开局库和设置变化，Hash 不是总内存。

## 8. 升级与备份

所有长期数据保存在 **`/opt/cabinet/data/`**：配置、证书、后台密码、数据库、引擎和自备开局库。

先停服务并备份，再保留旧包或镜像，下载新版包到原目录解压，执行 `docker compose up -d --build`。

```bash
cd /opt/cabinet
docker compose stop
tar -czf "cabinet-data-backup-$(date +%Y%m%d-%H%M%S).tar.gz" data
docker compose up -d
```

**升级不要删除 `data/`，不要换成空数据卷。** 保留它才能保留后台密码、令牌和证书，手机通常无需重新配对。网页的“安装更新”只更新引擎与 NNUE，不会升级主程序。

<details>
<summary>进阶：不用 Docker，改用 systemd</summary>

在 `/opt/cabinet` 解压预编译包，安装 `ca-certificates`、`libatomic1`、`p7zip-full`（Debian/Ubuntu 包名）。修改 `cabinet-linux.service.example` 中的 `SERVER_IP` 为实际公网地址，然后执行：

```bash
cp /opt/cabinet/cabinet-linux.service.example /etc/systemd/system/cabinet-linux.service
systemctl daemon-reload
systemctl enable --now cabinet-linux
journalctl -u cabinet-linux -n 100 --no-pager
cat /opt/cabinet/data/admin-password
```

默认 512MB 内存、单核 CPU 配额，退出后自动重启。临时前台运行也可用 `sh start.sh -public-url wss://服务器IP:9527/ws`，正式挂机请用 Docker 或 systemd。

</details>

## ❓ 部署不成功时，先看这里

| 现象 | 排查方法 |
| --- | --- |
| `docker: command not found` | 先安装 Docker Engine 和 Compose 插件，见第 1 步 |
| 提示未填写 `CABINET_PUBLIC_URL` | 确认安装目录有 `.env`，内容为真实的 `wss://公网地址:9527/ws` |
| 下载超时 / 基础镜像拉取失败 | 检查服务器访问 GitHub、镜像仓库的网络；可手动上传 Release 包，基础镜像仍需可下载 |
| 网页打不开 | 使用 `https://公网地址:9528/`；检查容器状态、安全组、防火墙和端口占用 |
| 登录失败 | 用户名是 `admin`，密码用 `cat data/admin-password` 查看；检查是否复制完整 |
| 显示空闲休眠 | 正常，收到新分析任务后自动唤醒，首次需要加载模型 |
| 手机连接超时 | TCP 9527 也要放行；`.env` 必须填手机可访问的公网地址 |
| 手机证书指纹不匹配 | 若服务证书有变更，重新扫自己后台二维码；不要随意删除 `data/cert/` |
| 服务未安装引擎 | 按第 5 步安装；未安装时能进后台，但不能进行引擎分析 |
| 内存不足 / 设置超限 | 降低 Hash 和线程，查看资源预算；完整引擎不承诺支持 256MB 预算 |

默认直接使用服务端 TLS。若自行用反向代理终止 TLS，手机看到的证书必须与配对二维码指纹一致，不能直接沿用旧二维码。

还有问题？在 [Issues](https://github.com/huanfeng123/cabinet-linux/issues) 附上版本、复现步骤和脱敏日志，请勿公开管理密码、配对令牌或二维码。

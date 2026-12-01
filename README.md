<p align="center">
  <img src="内阁.png" width="88" alt="内阁 Linux 标志" />
</p>

<h1 align="center">内阁 Linux · Cabinet Linux</h1>

<p align="center"><b>手机识别棋盘，服务器分析局面，悬浮窗查看建议。</b><br />支持自建 Linux 后台，无需一直开着电脑。</p>

<p align="center">
  <a href="https://github.com/huanfeng123/cabinet-linux/releases/latest"><img src="https://img.shields.io/github/v/release/huanfeng123/cabinet-linux?label=正式版" alt="最新正式版" /></a>
  <img src="https://img.shields.io/badge/平台-Linux%20%2B%20Android-28785a" alt="Linux 与 Android" />
  <a href="LICENSE"><img src="https://img.shields.io/badge/许可证-GPL--3.0-blue" alt="GPL-3.0" /></a>
</p>

<p align="center">
  <a href="https://github.com/huanfeng123/cabinet-linux/releases/latest">📦 下载正式版</a> ·
  <a href="docs/linux-server.md">🚀 完整部署教程</a> ·
  <a href="docs/用户说明书.md">📖 功能说明</a> ·
  <a href="https://github.com/huanfeng123/cabinet-linux/issues">💬 问题反馈</a>
</p>

---

## ✨ 这是什么？

一个可以部署在自己服务器上的象棋分析工具：**安卓端负责识别和显示，Linux 服务端负责计算。**

| 你需要的功能 | 项目提供的能力 |
| --- | --- |
| 手机看分析 | 识别棋盘、紧凑悬浮窗、小棋盘、走法建议、胜率与可拖动详情卡片 |
| 自己搭服务器 | 无桌面 Linux 服务，Docker 后台常驻，关闭 SSH 窗口仍可运行 |
| 连接简单 | 网页生成二维码，安卓扫码导入地址、令牌和证书指纹 |
| 后台好管理 | 查看设备、内存和引擎状态；调整线程、Hash、深度和思考时间 |
| 引擎与开局库 | 皮卡鱼配套安装/更新/回退，导入与启停自备 OBK 开局库 |
| 低占用挂机 | 无任务时按需启动，空闲 2 分钟释放引擎；新局面自动唤醒 |
| 出问题可排查 | 手机查看/分享脱敏日志，后台查看近期诊断 |

> 默认使用 **1 线程、128MB Hash、每步 1 秒**。服务器会按内存和 CPU 预算限制设置，手机与后台同步实际生效值。

## 📸 实际效果

### 安卓端 · 悬浮窗与分析详情

<p align="center">
  <img src="docs/images/android-overlay.jpg" width="300" alt="安卓客户端实机截图：紧凑悬浮窗、小棋盘、走法建议和下方分析详情卡片" />
</p>

### 服务端 · 网页管理后台

<p align="center">
  <img src="docs/images/web-dashboard.png" width="1000" alt="Linux 网页后台截图：运行概览、资源预算、算力设置和安卓扫码配对" />
</p>

截图为实际使用界面；后台配对二维码和连接信息已遮挡。

## 🚀 快速部署：下载 → 启动 → 登录 → 扫码

**准备：** Linux x86_64（amd64）、Docker Engine 和 Compose 插件。容器默认 **512MB 内存 / 1 CPU**，主机还需给系统留出余量。手机需要 Android 8.0+、ARM64。

> [!TIP]
> 没装 Docker，或不熟悉服务器操作？直接看 [从准备到手机连接的完整教程](docs/linux-server.md)。服务器不用安装 Go、Java 或 Android SDK。

### 1. 下载并启动服务端

在服务器终端执行（使用 root 或具有对应目录与 Docker 权限的账号）。**先把第二段里的 `你的公网IPv4或域名` 改成自己的地址。**

```bash
mkdir -p /opt/cabinet
cd /opt/cabinet
curl -fL --retry 3 -o cabinet-server-linux-amd64.tar.gz \
  https://github.com/huanfeng123/cabinet-linux/releases/latest/download/cabinet-server-linux-amd64.tar.gz
tar -xzf cabinet-server-linux-amd64.tar.gz
```

```bash
CABINET_HOST="你的公网IPv4或域名"
printf 'CABINET_PUBLIC_URL=wss://%s:9527/ws\n' "$CABINET_HOST" > .env
docker compose up -d --build
```

首次启动需要下载容器基础镜像和运行依赖，请等待命令执行完成。之后在**云服务器安全组和系统防火墙**放行 TCP **9527、9528**。

### 2. 登录网页后台

等待几秒，在服务器终端查看后台密码：

```bash
cat /opt/cabinet/data/admin-password
```

| 登录信息 | 填什么 |
| --- | --- |
| 后台网址 | `https://你的公网IPv4或域名:9528/`，注意是 **https** |
| 用户名 | **`admin`** |
| 密码 | 上面命令输出的**完整随机字符串** |
| 密码文件 | `/opt/cabinet/data/admin-password` |

> [!IMPORTANT]
> **没有统一默认密码。** 每套新部署会随机生成一个后台密码，重启后不变。它不是服务器 root 密码，也不是手机配对令牌。首次浏览器提示自签证书时，请核对地址和证书后继续访问。

### 3. 安装引擎，再用手机扫码

1. 后台进入 **“引擎与开局库” → “检查官方更新” → “安装更新”**，等待配套引擎、NNUE 安装完成并自动重启。
2. 从 [正式版下载页](https://github.com/huanfeng123/cabinet-linux/releases/latest) 的 **Assets** 下载 **`cabinet-linux-arm64.apk`** 并安装。
3. 打开“内阁 Linux” → **“扫一扫”**，扫描后台 **“手机配对”** 二维码。
4. 授予悬浮窗和录屏权限，打开需要分析的棋盘画面。

**开局库不是必需品**，可以之后再导入。首次没装引擎时能进入后台，但不能进行引擎分析；“空闲休眠”则是正常省内存状态。

## 🪶 挂机占用与部署说明

实测条件：512MiB 容器、1 CPU、128MB Hash，两轮真实引擎分析与休眠。

| 状态 | Docker 工作内存 | 包含文件缓存的后台统计 |
| --- | --- | --- |
| 首次启动、未分析 | 约 8MiB | 约 8MiB |
| 分析结束并休眠 | 约 9–10MiB | 约 52–57MiB |
| 引擎分析中 | 约 266–267MiB | 约 310–314MiB |

数据供参考，随模型、库、设置和运行环境变化。**Hash 不是总内存；不承诺 256MB 服务器可运行完整引擎。** 休眠后的首步需要等待模型重新加载。

## ❓ 常见问题

| 问题 | 怎么处理 |
| --- | --- |
| 不知道后台密码 | 执行 `cat /opt/cabinet/data/admin-password`；用户名是 `admin` |
| 密码文件不存在 | 先等待几秒；仍没有则进入安装目录执行 `docker compose logs --tail=100` |
| 网页打不开 / 手机连接超时 | 检查公网地址、安全组、防火墙，以及 TCP 9527、9528；后台必须使用 `https://` |
| 扫码后一直没有引擎建议 | 首次先在网页安装引擎；查看后台引擎状态和诊断记录 |
| 显示“空闲休眠” | 正常，无任务时释放内存，收到新局面自动唤醒 |
| 安卓提示签名冲突 | 旧 Linux 测试包需先卸载再装正式版，然后重新扫码；可保留上游原版 |
| 想升级、备份或不用 Docker | 查看 [完整部署教程](docs/linux-server.md) |

## 📚 更多说明

- [功能说明](docs/用户说明书.md) · [升级与备份](docs/小白更新手册.md)
- [技术结构](docs/technical-overview.md) · [通信协议](docs/protocol-v1.md)
- 开发与固定签名发布流程：[贡献指南](CONTRIBUTING.md)、[维护者说明](docs/小白更新手册.md#维护者发布)

## 🤝 许可与致谢

由 [huanfeng123](https://github.com/huanfeng123) 维护，基于 [Silva6c/cabinet](https://github.com/Silva6c/cabinet) 改造，遵循 [GPL-3.0](LICENSE)。感谢 Pikafish、DroidFish、VinXiangQi、棋盘识别模型和象棋鱼等上游项目；完整声明见 [THIRD-PARTY-NOTICES.md](THIRD-PARTY-NOTICES.md)。

软件只识别画面、展示建议，不自动走子；适用于个人学习、离线复盘或已获授权的环境，详见 [设计边界](DESIGN_BOUNDARIES.md)。

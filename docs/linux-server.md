# Linux 部署教程

项目主页：https://github.com/huanfeng123/cabinet-linux
正式下载：https://github.com/huanfeng123/cabinet-linux/releases/latest

## 准备

- Linux x86_64 / amd64；完整分析至少给容器 512MB 内存、1 CPU，宿主机另留系统余量。
- 推荐 Docker Engine + Docker Compose v2；服务器无需 Go、Java 或 Android SDK。
- 放行 TCP 9527（手机 WSS）、9528（HTTPS 管理）；SSH 端口按自己的运维需求保留。
- 服务器需能访问 GitHub 下载官方引擎和 NNUE。开局库为可选项，自行准备 OBK。
- 本仓库如果仍为私有，请先登录有权限的 GitHub 账号下载；不要把访问令牌写进公开命令。

## 推荐：预编译包 + Docker

从 Releases 下载 `cabinet-server-linux-amd64.tar.gz`，上传到服务器。以下在新建的安装目录执行：

```sh
mkdir -p /opt/cabinet
cd /opt/cabinet
tar -xzf /你的下载目录/cabinet-server-linux-amd64.tar.gz
# 把“你的服务器IP”换为手机能访问的公网 IP 或域名。
CABINET_PUBLIC_URL=wss://你的服务器IP:9527/ws docker compose up -d --build
cat data/admin-password
```

第一次构建只安装运行依赖，不在服务器编译 Go。以后 `docker compose up -d` 继续使用已有镜像。
为避免每次填写地址，可在解压目录创建 `.env`（不是系统全局环境变量）：

```dotenv
CABINET_PUBLIC_URL=wss://你的服务器IP:9527/ws
```

访问 `https://你的服务器IP:9528/`，用户名 **admin**，密码是上面文件内容。
默认自签证书，首次浏览器提示需核对并信任；后台和 WSS 共用持久化证书。
不安装引擎也能进入后台，但不能给出引擎分析。

## 首次安装引擎与手机配对

1. 后台“引擎与开局库”→“检查官方更新”→“安装更新”。
2. 服务端串行流式下载、解压官方 Linux universal 引擎和匹配 NNUE，验证通过后安装并自动重启。
3. 安装 `cabinet-linux-arm64.apk`，打开“内阁 Linux”→“扫一扫”，扫描后台二维码。
4. 授权悬浮窗和 MediaProjection 录屏，打开棋盘。Android 14+ 每次新录屏会话需要重新授权。
5. 不要同时运行原版与新版的悬浮窗，避免互相遮挡；Linux 客户端可与原版并存。

二维码含地址、令牌、证书 SHA-256 指纹，切勿公开。
直接 TLS 连接默认开箱可用；如果反向代理终止 TLS，手机看到的证书必须与二维码指纹一致，不能直接照搬旧二维码。

不能从 GitHub 下载时，可手动放入匹配的官方 Linux 文件后重启：

- `data/library/engine/pikafish`（可执行，`chmod 755`）。
- `data/library/nnue/pikafish.nnue`（与引擎同一配套版本）。
- `data/library/books/*.obk`（可选，自备）。

## 常用运维

```sh
cd /opt/cabinet
docker compose ps
docker compose logs --tail=100
docker compose restart
docker stats --no-stream
# 停止服务但保留 data 数据：
docker compose stop
```

容器 `unless-stopped` 后台常驻，Docker 随系统启动时自动恢复；启动过后不需要保持 SSH 窗口。
容器默认 512MB / 1 CPU，日志最多 3×10MB。正式程序不依赖桌面和托盘。

## 算力和内存

新部署默认 Hash 128MB、1 线程、MultiPV 1、思考上限 1000ms。
网页和手机设置受宿主机/cgroup 配额校验；例如 512MB 容器最多 256MB Hash。
超限拒绝，Linux 手机客户端会同步实际值；旧客户端可能需重连才回填。

Go 服务软内存预算与引擎 Hash 分开计算，容器硬限额覆盖所有进程；NNUE、线程、开局库和页缓存也占内存。
完整引擎既有实测：512MB 容器 / 1 CPU / 128MB Hash，总占用约 265–270MB；256MB 初始化测试未通过。
提高 Hash 会增加分析期间的内存。默认采用按需启动：初次没有任务时不加载引擎，分析结束后空闲 2 分钟退出引擎进程，释放 Hash 和 NNUE；新局面自动唤醒，首步会有重新加载延迟。
启动参数 `-engine-idle-timeout 30s` 可调整等待时间，`-engine-idle-timeout 0` 可禁用休眠。引擎休眠时网页仍可登录、扫码和保存算力设置。
如只需最低占用，可降低 Hash 到 32/64MB，棋力与搜索效率会相应变化；实际显示和限制以后台为准。

## 升级与备份

1. 备份完整 `data/`，尤其 `cert/`、`configs/`、`admin-password`、数据库和自备库。
2. 保存上一版安装包或镜像，在原目录解压新版程序包，**不要删除 data，也不要创建新数据卷**。
3. 执行 `docker compose up -d --build`，然后检查状态、二维码地址、手机连接和一次实际分析。
4. 失败时用上一版包重新构建并启动；数据和配置如有变化，按备份恢复。

示例备份（数据一致性要求高时先停止服务）：

```sh
docker compose stop
tar -czf cabinet-data-backup.tar.gz data
docker compose up -d
```

引擎更新与程序升级不同：网页只更新官方引擎+NNUE，保留上一套可回退，不会自动更新主程序。

## 无 Docker：systemd 后台运行

在 `/opt/cabinet` 解压程序包，安装运行依赖 `ca-certificates`、`libatomic1`、`p7zip-full`（Debian/Ubuntu 名称）。
将包内 `cabinet-linux.service.example` 的 `SERVER_IP` 替换成实际地址，再安装为 systemd 服务：

```sh
sudo cp cabinet-linux.service.example /etc/systemd/system/cabinet-linux.service
sudo systemctl daemon-reload
sudo systemctl enable --now cabinet-linux
sudo journalctl -u cabinet-linux -n 100 --no-pager
sudo cat /opt/cabinet/data/admin-password
```

默认 512MB 内存、100% 单核 CPU 配额，退出后自动重启，包含维护更新的正常退出。
裸进程 `sh start.sh -public-url wss://服务器IP:9527/ws` 适合临时运行；正式常驻请使用 Docker 或 systemd。

## 排障

- 连接超时：检查安全组和系统防火墙、9527/9528、公网地址；不要求手机和服务器同一 Wi-Fi。
- 自签证书提示：核对服务证书；不要随意删除 `data/cert/`，删除会要求所有手机重新扫码。
- 引擎尚未启动：先在后台安装；检查版本与 NNUE 是否配套，诊断中是否有内存或下载错误。
- 超出预算：先降低 Hash/线程；设置的 Hash 不是进程总内存。
- GitHub 链接 404：私有仓库无权访问，需有权限账号；项目是否开源取决于仓库可见性设置。
- APK 不能覆盖旧测试版：旧包是临时测试签名，首次换正式签名需卸载 Linux 测试包再安装、重新扫码；上游原版不受影响。

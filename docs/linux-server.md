# Linux 服务端

保留原 Windows 入口 `cmd/cabinet`，新增无桌面的 `cmd/cabinet-server`。
安卓端无需修改协议：原客户端继续录屏识别、悬浮窗展示和调参。
二维码沿用 `cabinet://connect?u=...&k=...&f=...`，包含 WSS 地址、配对令牌和证书 SHA-256 指纹。

## 构建与启动

需要项目 go.mod 指定的 Go 工具链。无需桌面环境、MinGW、OpenGL 或 CGO。

```sh
CGO_ENABLED=0 go build -o dist/cabinet-server ./cmd/cabinet-server
./dist/cabinet-server -data-dir ./appdata -public-url wss://服务器IP:9527/ws
```

首次启动生成配置与凭据；启用引擎但未安装时明确报错。安装与 CPU 架构匹配的 Linux Pikafish 及配套 NNUE：

- `appdata/library/engine/pikafish`：需要可执行权限。
- `appdata/library/nnue/pikafish.nnue`：版本必须匹配引擎。
- `appdata/library/books/`：可选开局库。

引擎从 https://github.com/official-pikafish/Pikafish/releases 获取，许可由上游说明为准。
首次生成的 `appdata/configs/cabinet.toml` 可配置线程数、Hash、时间上限；修改后重启。
小内存服务器建议从 1 线程、128MB Hash、1000ms 上限开始，根据实际监控调整。
配置 `engine.enable=false` 可测试连接，但不会提供引擎分析。

## 网页配对

1. 访问 `https://服务器IP:9528/`。默认自签证书，浏览器首次访问会提示；核对证书后继续。
2. 用户名 `admin`，密码保存在数据目录的 `admin-password` 文件中。
3. 原安卓客户端打开“扫一扫”，扫描后台二维码；同机访问可复制页面上的配对链接在客户端导入。
4. 安卓端授权录屏与悬浮窗后开始使用。

只需要放行 TCP 9527、9528。后台与 WSS 使用同一持久化证书。
反向代理终止 TLS 时会改变安卓看到的证书，不能直接沿用该二维码；默认直接连接服务端 TLS。
二维码和密码不要公开；证书、配置、密码与数据库均保存在数据目录，不应提交 Git。
网页提供实时状态、安全调参和维护功能；原安卓悬浮窗调参同样有效，修改自动保存。

## Docker 后台运行

```sh
cd deploy
# 先将 Linux 引擎与 NNUE 放到 data/library 下，与上面的目录结构一致。
CABINET_PUBLIC_URL=wss://服务器IP:9527/ws docker compose up -d --build
```

容器默认设置 512MB 内存上限和 1 CPU。服务端会根据该限额计算安全档位，超限设置会被拒绝。
用 `docker compose logs --tail=100` 查看日志；`docker compose restart` 重启。
重启策略 `unless-stopped` 保持后台运行，Docker 随系统启动时自动恢复。
备份整个数据目录，尤其是 `cert/`、配置和管理密码；不要重建证书，否则手机需重新扫码。

## 验证

```sh
go test -timeout 60s ./internal/webadmin ./cmd/cabinet-server
go test -timeout 60s ./internal/server ./internal/engine ./internal/config ./internal/library ./internal/store
go vet ./cmd/cabinet-server ./internal/webadmin
```

软件测试涵盖协议、扫码载荷、管理鉴权、凭据稳定与调参持久化；真机录屏识别仍需安卓手机实测。

## 资源保护与新版后台

服务以宿主机内存和 cgroup v1/v2 内存上限的较小值计算预算，并读取 cgroup v2 CPU 配额。
Hash 至多使用一半预算，同时为模型和服务保留空间；线程也受 CPU 与内存预算约束。
例如 512MB 容器最多选择 256MB Hash、1 CPU 配额最多 1 线程。自动档转换成安全值，不再回落到原桌面端的 2GB Hash。
启动时发现旧配置超过预算会恢复安全档位并保存；手机和网页调参共用同一校验，超限不应用、不落盘。
原安卓客户端会显示中文资源提示，不触发棋盘识别自愈；手机按钮本地显示可能暂时保留选中的档位，后台显示实际生效值，重连会重新同步。

后台提供资源状态、手机连接、调参、OBK 导入启停、官方引擎版本检查与配套更新/回退。
OBK 单文件最多 64MB；校验表结构后安装，同名更新保留一份备份。库需自行合法获取，没有默认捆绑开局库。
官方更新串行、流式下载，下载失败保留旧引擎。先停止旧引擎，再以 32MB Hash 验证新版与 NNUE，验证通过后配套替换；保留上一套，可在后台回退。
自动更新目前支持 Linux x86_64 的官方 universal 配套包，需要 7z/7zz；标准 Docker 镜像已包含解压工具。外网访问 GitHub 不通时会显示失败原因，不修改现有引擎。

## 预编译包快速部署

GitHub Actions 的 `linux-server` 工作流会生成 Linux x86_64 预编译包。下载并解压后无需在服务器编译，也无需 Android SDK。

```sh
# data/library/engine/pikafish 和 data/library/nnue/pikafish.nnue 先按前文放好。
sh start.sh -public-url wss://服务器IP:9527/ws
```

启动器会在维护更新退出后自动重新拉起服务，退出启动器时同步关闭子进程。
也可在解压目录构建预编译容器：

```sh
docker build -t cabinet-linux:prebuilt .
docker run -d --name cabinet-linux --restart unless-stopped --memory 512m --cpus 1 \
  -p 9527:9527 -p 9528:9528 -v "$PWD/data:/data" \
  cabinet-linux:prebuilt -public-url wss://服务器IP:9527/ws
```

后台诊断仅保留最近 50 条警告/错误，频繁逐步分析日志不再写出。更新与开局库导入各自只允许一个任务。

## 已验证的运行边界

本次实测：512MB 容器预算、1 CPU、128MB Hash 可完成安卓协议分析与配套更新回退，正常运行占用约 265MB。
256MB 内存、0.5 CPU 的隔离测试中，当前官方 universal 引擎未能完成初始化；建议为包含本地引擎的部署保留至少 512MB 运行预算。
预编译包约 9MB，体积不包含约 50MB 的配套 NNUE 和自备开局库。

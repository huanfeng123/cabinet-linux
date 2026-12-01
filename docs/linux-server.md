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
网页首版提供二维码及状态查询，算力继续使用原安卓悬浮窗调整，修改自动保存。

## Docker 后台运行

```sh
cd deploy
# 先将 Linux 引擎与 NNUE 放到 data/library 下，与上面的目录结构一致。
CABINET_PUBLIC_URL=wss://服务器IP:9527/ws docker compose up -d --build
```

容器默认设置 512MB 内存上限和 1 CPU。不要在这个限额下选择大 Hash 档位。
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

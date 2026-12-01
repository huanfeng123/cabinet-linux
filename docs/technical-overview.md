# 技术结构

## 数据路径

Android MediaProjection → ONNX/YOLO 棋盘识别 → WSS 协议 v1 → Linux 服务 → OBK/历史建议/皮卡鱼 → Android 悬浮窗。

## 服务端

入口 `cmd/cabinet-server`，HTTPS 管理与 WSS 共用持久化 TLS 证书。
`internal/webadmin` 提供嵌入式静态后台，原生 HTML/CSS/JavaScript，无 Node 前端运行时。
`internal/server` 负责鉴权、会话和分析协议；`internal/engine` 管理独立 UCI 引擎进程。
`internal/library` 管理开局库；SQLite 使用纯 Go 驱动，无 CGO。
`internal/resourcebudget` 识别宿主机/cgroup 配额；`internal/maintenance` 串行更新官方引擎与 NNUE。
桌面入口、托盘、Fyne 和 Windows 自更新已移除；构建无需 X11、OpenGL、MinGW。

## 轻量策略

有界诊断、环形手机日志、SQLite 异步写入、状态页隐藏暂停请求、显式触发引擎更新。
Linux 默认单线程、Hash 128MB、每步一秒、空闲两分钟后释放引擎；新请求自动启动子进程；输入仍受预算校验。
Go 堆软限制与独立引擎进程分开管理，容器的 MemoryMax 才是整体上限。
容器日志轮转，数据持久化，维护更新通过退出+进程管理器重启。

## 客户端

包名 `com.cabinet.linux`，支持与上游并存。GitHub Actions 完成全部安卓编译。
固定密钥签署正式版本，缺失密钥阻止正式发布；每次发布校验 APK 身份、非调试标记和识别模型。
`engine-config-v1` 为可选能力，新增客户端接收服务端实际参数及限制；旧客户端协议保持兼容。
协议详见 [协议 v1](protocol-v1.md)，部署详见 [Linux 教程](linux-server.md)。

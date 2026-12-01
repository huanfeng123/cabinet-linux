# 安全政策

安全政策也是边界政策：本项目的安全模型建立在「只读屏幕、只做提示」的能力
边界之上（见 [DESIGN_BOUNDARIES.md](DESIGN_BOUNDARIES.md)）。发现安全问题，
请按本页渠道私下报告——**不要在公开 Issue / Discussion 披露漏洞细节**。

## 受支持版本

只修最新稳定版，不单独维护旧版：

| 版本 | 支持状态 |
|---|---|
| 最新稳定版（见 [Releases](https://github.com/huanfeng123/cabinet-linux/releases)） | ✅ 接收安全修复 |
| 更早版本 | ❌ 不再单独修复，请升级后再报告 |

## 报告漏洞

通过 **GitHub 私密漏洞报告**提交：打开仓库
[Security 标签页](https://github.com/huanfeng123/cabinet-linux/security) →
「Report a vulnerability」。报告仅维护者可见，不经过公开渠道。

报告请尽量包含：

- 影响的版本与端（Linux 服务端 / 手机端）
- 复现步骤或概念验证（PoC）
- 影响评估（机密性 / 完整性 / 可用性）
- 修复建议（可选）

## 处理方式

维护者确认影响范围后安排修复，并在正式 Release 说明中记录修复；报告时请说明是否希望匿名致谢。

## 披露政策

协调披露：修复正式发布后再公开细节；在修复发布前，请勿公开披露
漏洞内容，给维护者留出修复与用户升级的时间窗。

## 受理范围

**在范围内**：Linux 服务端（Go）、手机端（Android）、WSS 协议与配对流程、
自动更新链、本地数据落盘。

**不在范围内**（报告了也无法处理，请勿提交）：

- 被叠加的第三方象棋 App 自身的漏洞——请向对应运营方报告；
- 本项目用途与合规争议——见 [DESIGN_BOUNDARIES.md](DESIGN_BOUNDARIES.md)，
  意见请走 Issue / Discussion；
- 拒绝服务（DoS/DDoS）、社会工程、物理攻击。

## 安全设计一览

供研究者快速定位攻击面，细节以代码与
[系统技术文档](docs/technical-overview.md)为准：

- **传输与配对**：WSS（自签证书）+ 配对令牌 + 证书指纹锁定（防中间人）；
  配对令牌服务器侧只存哈希，可吊销。
- **更新链**：只从本仓 GitHub Releases 下载带官方 sha256 digest 的更新包，
  校验通过才换入；下载与安装均需用户确认，绝不静默自动。
- **数据与隐私**：全部数据落在程序目录（`appdata/`、`configs/`、`data/`、
  `logs/`），不写注册表、无遥测；识别只采集棋盘局面（FEN）。
- **权限面**：手机端仅 MediaProjection 录屏 + 悬浮窗展示，无无障碍、无 Root、
  无点击注入——权限全表见 [DESIGN_BOUNDARIES.md](DESIGN_BOUNDARIES.md) 第 4 节。
- 服务端数据目录包含证书、配对令牌和管理密码；请使用 Linux 文件权限和隔离部署保护，不要公开备份或提交仓库。

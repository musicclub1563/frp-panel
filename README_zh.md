# FRP-Panel v2（重构版）

在一个 Web 控制台里管理 **frp 内网穿透**、**WireGuard 设备组网**、**边缘 Worker 函数**，以及多用户节点平台。

- GitHub：<https://github.com/musicclub1563/frp-panel>
- CNB 镜像：<https://cnb.cool/musicclub1563/frp-panel>

[安装部署](docs/v2/getting-started/install.md) · [快速开始](docs/v2/getting-started/quickstart.md) · [架构说明](docs/v2/reference/architecture.md) · [CLI 参考](docs/v2/reference/cli.md) · [发布流程](RELEASE.md)

中文 | [English](./README.md)

> 本项目基于 [VaalaCat/frp-panel](https://github.com/VaalaCat/frp-panel) 重构维护，当前版本线为 `v1.0.x`，遵循 AGPLv3 协议。

## 重构内容

- **统一 Master / Agent 架构**：Master 负责控制面、Web 控制台与配置下发；Agent 作为统一节点程序，按需承载 FRPS 网关、FRPC 连接器、WireGuard 和 Worker。
- **多用户平台认证**：网关对已注册用户共享可见/可用，普通用户只能管理自己的资源，管理员可统一管理全部用户与节点。
- **管理员用户管理**：默认关闭公开注册，由管理员在系统设置中创建和管理用户。
- **节点运维能力**：节点在线状态、资源监控、GeoIP 定位、批量加入（支持 Kubernetes sidecar 长期令牌）以及远程日志/终端。
- **新的下载与升级方案**：
  - 下载/更新默认走 `latest`，不固定版本；
  - 支持 GitHub、CNB 或自定义下载链接；
  - 默认走 GitHub，慢或失败时自动切换 CNB；
  - 支持在面板中**一键更新 Master**；
  - 节点升级由面板下发指令，Agent 自行下载并替换二进制，无需手动传文件；
  - 兼容旧版 Agent 的升级下发。
- **双仓库发布**：GitHub 与 CNB 同步发布 `v1.0.x` 版本 Release 和 `latest` Release。

## 核心能力

- **frp 内网穿透**：把内网网站或 TCP/UDP 服务通过隧道发布到公网，在控制台配置和查看隧道状态。
- **WireGuard 设备组网**：把不同网络里的设备连进同一个加密网络，按需配置多跳中继和子网路由。
- **边缘 Worker 函数**：在指定节点运行 JavaScript 函数，按需通过 frp 网关发布为服务。
- **统一节点程序**：各台被管理设备运行 `frp-panel agent`，通过控制台接入并按需启用功能。

## 架构概览

- **Master**：控制面和配置中心，提供 Web 控制台与 HTTP API（默认 `9881`），通过 gRPC（默认 `9882`）向节点下发配置并接收状态。
- **Agent**：运行在每台被管理设备上的统一节点程序，可按需运行网关（FRPS）、连接器（FRPC）、WireGuard 和 Worker。

## 下载与安装

默认下载最新 Release（`latest`）：

```bash
# GitHub（Linux amd64 示例）
curl -fSL -o frp-panel \
  https://github.com/musicclub1563/frp-panel/releases/latest/download/frp-panel-linux-amd64

# CNB（国内网络推荐，GitHub 慢时也可自动回退）
curl -fSL -o frp-panel \
  https://cnb.cool/musicclub1563/frp-panel/-/releases/download/latest/frp-panel-linux-amd64

chmod +x frp-panel
```

也支持指定版本标签，例如将 `latest` 替换为 `v1.0.4`。完整安装、systemd 服务与节点接入步骤见 [安装部署](docs/v2/getting-started/install.md)。

### 从源码构建

需要 Go 1.27.5+、Node 24 和 pnpm 11：

```bash
# 构建前端和全平台二进制到 dist/
bash ./build.sh

# 或只构建当前平台
bash ./build.sh --current
```

## 版本与发布

- 版本号遵循 `v1.0.x`，每次发版最后一位 +1，满 10 进位（如 `v1.0.9 -> v1.1.0`）。
- 可用 `scripts/next-version.sh` 计算下一个版本号。
- 发版会同时更新 GitHub 和 CNB 的版本 Release 与 `latest` Release；详细步骤见 [RELEASE.md](RELEASE.md)。

## 协议与致谢

- 本项目遵循 [AGPLv3](LICENSE) 协议。
- 感谢上游项目 [VaalaCat/frp-panel](https://github.com/VaalaCat/frp-panel) 及 [fatedier/frp](https://github.com/fatedier/frp)。

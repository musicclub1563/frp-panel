# FRP-Panel v2 (Refactored)

Manage **frp tunneling**, **WireGuard mesh networking**, **edge Worker functions**, and a multi-user node platform from one web console.

- GitHub: <https://github.com/musicclub1563/frp-panel>
- CNB mirror: <https://cnb.cool/musicclub1563/frp-panel>

[Installation](docs/en/v2/getting-started/install.md) · [Quickstart](docs/en/v2/getting-started/quickstart.md) · [Architecture](docs/en/v2/reference/architecture.md) · [CLI Reference](docs/en/v2/reference/cli.md) · [Release Process](RELEASE.md)

English | [中文](./README_zh.md)

> This project is a refactor maintained from [VaalaCat/frp-panel](https://github.com/VaalaCat/frp-panel). The current release line is `v1.0.x` under AGPLv3.

## Refactor Highlights

- **Unified Master / Agent architecture**: Master provides the control plane, web console, and configuration dispatch. Agent is the unified node runtime that can host FRPS gateways, FRPC connectors, WireGuard, and Workers as needed.
- **Multi-user platform auth**: Gateways are shared and usable by registered users. Regular users manage only their own resources, while admins can manage all users and nodes.
- **Admin user management**: Public registration is closed by default; admins create and manage users from system settings.
- **Node operations**: Online status, resource metrics, GeoIP location, batch join (including long-lived tokens for Kubernetes sidecars), plus remote logs and terminal.
- **New download and upgrade flow**:
  - Downloads/updates default to `latest`, with no pinned version;
  - Supports GitHub, CNB, or custom download URLs;
  - Uses GitHub by default and automatically falls back to CNB when GitHub is slow or fails;
  - Supports **one-click Master update** from the panel;
  - Node upgrades are dispatched by the panel and downloaded/replaced by the Agent itself, with no manual file transfer;
  - Backward-compatible upgrade dispatch for legacy Agents.
- **Dual-repository releases**: Both GitHub and CNB publish `v1.0.x` version releases and a `latest` release.

## Capabilities

- **frp tunneling**: Publish an internal website or TCP/UDP service over a tunnel. Configure and monitor tunnels in the console.
- **WireGuard mesh networking**: Connect devices on different networks over an encrypted mesh with optional multi-hop relays and subnet routes.
- **Edge Worker functions**: Run JavaScript functions on selected nodes and publish them as services through an frp gateway when needed.
- **Unified node runtime**: Run `frp-panel agent` on each managed device and use the console to enroll it and enable the capabilities it needs.

## Architecture Overview

- **Master**: The control plane and configuration center. It serves the web console and HTTP API on port `9881` by default and uses gRPC on port `9882` by default to push configuration and collect node status.
- **Agent**: The unified runtime on each managed device. It can run a Gateway (FRPS), Connector (FRPC), WireGuard, and Workers as needed.

## Download and Install

Downloads default to the latest release (`latest`):

```bash
# GitHub (Linux amd64 example)
curl -fSL -o frp-panel \
  https://github.com/musicclub1563/frp-panel/releases/latest/download/frp-panel-linux-amd64

# CNB (recommended from mainland China; also used as automatic fallback)
curl -fSL -o frp-panel \
  https://cnb.cool/musicclub1563/frp-panel/-/releases/download/latest/frp-panel-linux-amd64

chmod +x frp-panel
```

You can also pin a version tag by replacing `latest` with a tag such as `v1.0.4`. See [Installation](docs/en/v2/getting-started/install.md) for systemd services and node enrollment.

### Build from Source

Requires Go 1.27.5+, Node 24, and pnpm 11:

```bash
# Build the frontend and all platform binaries into dist/
bash ./build.sh

# Or build only the current platform
bash ./build.sh --current
```

## Versioning and Releases

- Versions follow `v1.0.x`; each release increments the last digit by one and carries at 10 (`v1.0.9 -> v1.1.0`).
- Use `scripts/next-version.sh` to calculate the next version.
- Each release updates both GitHub and CNB with the version release and the `latest` release. See [RELEASE.md](RELEASE.md) for details.

## License and Credits

- Licensed under [AGPLv3](LICENSE).
- Thanks to the upstream project [VaalaCat/frp-panel](https://github.com/VaalaCat/frp-panel) and [fatedier/frp](https://github.com/fatedier/frp).

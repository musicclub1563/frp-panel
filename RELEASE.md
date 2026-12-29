# frp-panel 发布流程（musicclub1563 自有仓库）

仓库：
- GitHub: https://github.com/musicclub1563/frp-panel
- CNB: https://cnb.cool/musicclub1563/frp-panel

版本号：`v1.0.x`，每次发版最后一位 +1，满 10 进 1（v1.0.9 -> v1.1.0）。
默认下载/更新永远走最新 Release（latest），不固定版本。

## 发版步骤

1. 改代码，本地验证（go vet / 前端 build）。
2. 提交并打 tag（版本号见 `~/workspace/frpp-build/VERSION`，发完递增写回）：
   ```bash
   git commit -am "feat: ... (v1.0.x)"
   git tag v1.0.x
   ```
3. 推 GitHub（main + tag）：
   ```bash
   git push fork main v1.0.x
   ```
   GitHub Actions（`.github/workflows/tag.workflow.yml`）自动构建并发布
   该 tag 和 latest 两个 Release（dist/* 附件）。
4. 同步 CNB：在 CNB 云原生开发终端执行
   ```bash
   git clone https://github.com/musicclub1563/frp-panel.git /tmp/frp-panel
   cd /tmp/frp-panel && git push --mirror https://cnb.cool/musicclub1563/frp-panel
   ```
   CNB 流水线（`.cnb.yml`）在 tag_push 时构建 linux amd64/arm64，
   上传附件到该 tag 和 latest 两个 Release。
5. 验证两个下载地址可达：
   - https://github.com/musicclub1563/frp-panel/releases/latest/download/frp-panel-linux-amd64
   - https://cnb.cool/musicclub1563/frp-panel/-/releases/download/latest/frp-panel-linux-amd64
6. 面板下发更新：节点列表 -> 升级，版本填 latest（默认）。
   Agent 先从 GitHub（gh-proxy 镜像）下载，90 秒未下完自动切 CNB。
   安装命令同样：curl 速度低于 100KB/s 持续 15 秒自动切 CNB。

## 注意

- CNB 的 latest 是固定标签 Release，每次发版覆盖附件；不要手动删。
- 二进制约 89MB，国内下载优先 CNB；GitHub 走 gh-proxy.com 镜像。
- 上游：VaalaCat/frp-panel（AGPLv3），remote 名 origin；自有仓库 remote 名 fork。

# frp-panel 发布流程（musicclub1563 自有仓库）

仓库：
- GitHub: https://github.com/musicclub1563/frp-panel
- CNB: https://cnb.cool/musicclub1563/frp-panel

## 版本号

统一 `v1.0.x`，每次发版最后一位 +1，满 10 进位（`v1.0.9 -> v1.1.0`）。
用仓库内脚本计算下一个版本号，不依赖仓库外文件：

```bash
scripts/next-version.sh        # 例如 v1.0.1 -> v1.0.2
```

## 发版步骤

1. 改代码并本地验证（`go test` / 前端 build）。
2. 提交代码并打 tag：
   ```bash
   NEXT_VERSION=$(scripts/next-version.sh)
   git tag "$NEXT_VERSION"
   ```
3. 同时推 GitHub 和 CNB 的 `main` 与 tag：
   ```bash
   git push origin main "$NEXT_VERSION"
   git push cnb main "$NEXT_VERSION"   # 首次需先添加 cnb remote
   ```
4. 两边流水线自动构建并双发 Release：
   - GitHub Actions（`.github/workflows/tag.workflow.yml`）：构建全平台二进制，发布 `$NEXT_VERSION` 和 `latest` 两个 Release。
   - CNB 流水线（`.cnb.yml`）：构建全平台二进制，创建/更新 `$NEXT_VERSION` 和 `latest` 两个 Release 并上传附件。
   - 构建失败时直接查看对应流水线日志，修复配置后重发。
5. 验证下载地址：
   - https://github.com/musicclub1563/frp-panel/releases/latest/download/frp-panel-linux-amd64
   - https://cnb.cool/musicclub1563/frp-panel/-/releases/download/latest/frp-panel-linux-amd64

## 下载与更新策略

- 默认版本 `latest`，不固定版本；用户可在升级弹窗/安装命令中选择 GitHub、CNB 或自定义链接。
- 默认走 GitHub（海外主控/节点直接下载）；GitHub 太慢（90 秒未下完）或失败时自动切 CNB，国内节点无需手动改源。
- 显式选择 CNB 时只走 CNB，不再尝试 GitHub。
- GitHub 代理仅作为可选配置，默认不启用 `ghfast.top`。
- 节点更新由面板下发指令，Agent 自己下载并替换，不需要手动往目标机器上传文件。

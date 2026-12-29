import {
  agentCNBFallbackURL,
  agentConnectionArgs,
  buildAgentDeployCommand,
  quoteAgentShellArg,
  resolveAgentRPCURL,
} from "./agent-deploy"
import type {
  AgentDeploySettings,
  AgentDeployCommandResult,
} from "./agent-deploy"

type AgentInstallInput = {
  agentId: string
  secret: string
  settings: AgentDeploySettings
}

export type AgentReleaseSource = "github" | "cnb"

export function resolveAgentReleaseTag(platformTag?: string, draft?: string) {
  return draft?.trim() || platformTag?.trim() || "latest"
}

export function agentReleaseURL(
  system: AgentDeploySettings["system"],
  architecture: AgentDeploySettings["architecture"],
  version = "latest",
  githubProxy = "",
  source: AgentReleaseSource = "github"
) {
  version = version.trim() || "latest"
  const asset = `frp-panel-${system}-${architecture}${system === "windows" ? ".exe" : ""}`
  if (source === "cnb") {
    return `https://cnb.cool/musicclub1563/frp-panel/-/releases/download/${encodeURIComponent(version)}/${asset}`
  }
  const release =
    version === "latest"
      ? "latest/download"
      : `download/${encodeURIComponent(version)}`
  const url = `https://github.com/musicclub1563/frp-panel/releases/${release}/${asset}`
  return githubProxy ? githubProxy.replace(/\/?$/, "/") + url : url
}

export { agentCNBFallbackURL }

export function buildAgentEnvFile({
  agentId,
  secret,
  settings,
}: AgentInstallInput) {
  const quote = (value: string) =>
    '"' +
    value
      .replaceAll("\\", "\\\\")
      .replaceAll('"', '\\"')
      .replaceAll("$", "\\$")
      .replaceAll("\n", "\\n")
      .replaceAll("\r", "\\r") +
    '"'
  return [
    `AGENT_ID=${quote(agentId)}`,
    `AGENT_SECRET=${quote(secret)}`,
    `AGENT_API_URL=${quote(new URL(settings.apiUrl).href.replace(/\/+$/, ""))}`,
    `AGENT_RPC_URL=${quote(resolveAgentRPCURL(settings.rpcUrl))}`,
    `AGENT_TLS_RPC=${settings.tlsRPC}`,
    `AGENT_TLS_INSECURE_SKIP_VERIFY=${settings.tlsSkipVerify}`,
    "",
  ].join("\n")
}

export function buildAgentInstallCommand(
  input: AgentInstallInput
): AgentDeployCommandResult {
  const { agentId, secret, settings } = input
  const checked = buildAgentDeployCommand({
    ...input,
    settings: { ...settings, method: "binary" },
  })
  if (checked.kind === "invalid") return checked
  const windows = settings.system === "windows"
  const quote = (value: string) => quoteAgentShellArg(value, windows)

  function command(credential: string) {
    const args = [
      "agent",
      "--id",
      quote(agentId),
      "--secret",
      quote(credential),
      ...agentConnectionArgs(settings, quote),
    ].join(" ")

    // 1. Windows 下载成功后停止旧进程，再替换二进制。
    if (windows) {
      const fallback = agentCNBFallbackURL(settings.binaryUrl)
      const download = fallback
        ? `try { Invoke-WebRequest -Uri ${quote(settings.binaryUrl)} -OutFile "$frppBinary.new" -TimeoutSec 90 -ErrorAction Stop } catch { Invoke-WebRequest -Uri ${quote(fallback)} -OutFile "$frppBinary.new" -ErrorAction Stop }`
        : `Invoke-WebRequest -Uri ${quote(settings.binaryUrl)} -OutFile "$frppBinary.new" -ErrorAction Stop`
      return [
        "$frppInstallDir = Join-Path $env:ProgramData 'frpp-agent-v02'",
        "New-Item -ItemType Directory -Force -Path $frppInstallDir -ErrorAction Stop | Out-Null",
        "icacls $frppInstallDir /inheritance:r /grant:r '*S-1-5-18:(OI)(CI)F' '*S-1-5-32-544:(OI)(CI)F' | Out-Null",
        "if ($LASTEXITCODE -ne 0) { throw 'Cannot protect Agent installation' }",
        "$frppBinary = Join-Path $frppInstallDir 'frp-panel.exe'",
        download,
        "if (Test-Path $frppBinary) { try { & $frppBinary stop agent } catch {} }",
        'Move-Item -LiteralPath "$frppBinary.new" -Destination $frppBinary -Force -ErrorAction Stop',
        `& $frppBinary install ${args}`,
        "if ($LASTEXITCODE -ne 0) { throw 'Installation failed' }",
        "& $frppBinary start agent",
        "if ($LASTEXITCODE -ne 0) { throw 'Start failed' }",
      ].join("\n")
    }

    // 2. Unix 安装到固定路径，凭据由 CLI 写入服务配置。
    const fallback = agentCNBFallbackURL(settings.binaryUrl)
    const download = fallback
      ? `(sudo curl -fSL --speed-limit 102400 --speed-time 15 ${quote(settings.binaryUrl)} -o /usr/local/bin/frp-panel.new || sudo curl -fSL ${quote(fallback)} -o /usr/local/bin/frp-panel.new)`
      : `sudo curl -fSL ${quote(settings.binaryUrl)} -o /usr/local/bin/frp-panel.new`
    return [
      "sudo mkdir -p /usr/local/bin",
      download,
      "sudo chmod 755 /usr/local/bin/frp-panel.new",
      "sudo mv -f /usr/local/bin/frp-panel.new /usr/local/bin/frp-panel",
      `sudo /usr/local/bin/frp-panel install ${args}`,
      "sudo /usr/local/bin/frp-panel start agent",
    ].join(" && \\\n")
  }
  return {
    kind: "ready",
    command: command(secret),
    maskedCommand: command("••••••••"),
  }
}

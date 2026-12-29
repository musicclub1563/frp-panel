import {
  GetOverviewTrafficResponse,
  GetPlatformInfoResponse,
  GetPlatformOverviewResponse,
} from "../pb/api_user"
import {
  RuntimeConfigResponse,
  UpdateRuntimeConfigRequest,
} from "../pb/api_runtime_config"
import { CommonRequest, CommonResponse } from "../pb/common"
import type { OverviewRange } from "../platform-overview"
import { request } from "./request"
import type { RequestOptions } from "./request"

export function getPlatformInfo(
  options?: RequestOptions
): Promise<GetPlatformInfoResponse> {
  return request(
    "/api/v2/platform/baseinfo",
    "GET",
    undefined,
    GetPlatformInfoResponse,
    undefined,
    options
  )
}

// getRuntimeConfig 读取 Master 当前运行时配置。
export function getRuntimeConfig(options?: RequestOptions) {
  // 1. 获取已应用的来源 IP 请求头。
  return request(
    "/api/v2/platform/runtime-config",
    "GET",
    undefined,
    RuntimeConfigResponse,
    undefined,
    options
  )
}

// updateRuntimeConfig 保存并应用 Master 运行时配置。
export function updateRuntimeConfig(config: UpdateRuntimeConfigRequest) {
  // 1. 提交请求头优先级和下载标签。
  return request(
    "/api/v2/platform/runtime-config",
    "PUT",
    UpdateRuntimeConfigRequest,
    RuntimeConfigResponse,
    config
  )
}

export type MasterUpdateInfo = {
  currentVersion: string
  latestVersion: string
  hasUpdate: boolean
  source: string
  releaseUrl?: string
  publishedAt?: string
}

// checkMasterUpdate 查询 Master 是否有可用更新。
export async function checkMasterUpdate(
  options?: RequestOptions
): Promise<MasterUpdateInfo> {
  const response = await request(
    "/api/v2/platform/master/upgrade-check",
    "GET",
    undefined,
    CommonResponse,
    undefined,
    options
  )
  try {
    return JSON.parse(response.data || "{}") as MasterUpdateInfo
  } catch {
    throw Error("invalid master update check response")
  }
}

// upgradeMaster 请求 Master 在后台更新到最新版本并重启。
export function upgradeMaster() {
  return request(
    "/api/v2/platform/master/upgrade",
    "POST",
    CommonRequest,
    CommonResponse,
    CommonRequest.create({})
  )
}

// getOverviewTraffic 请求指定日期范围的流量概览。
export function getOverviewTraffic(
  range: OverviewRange,
  options?: RequestOptions
): Promise<GetOverviewTrafficResponse> {
  // 1. 编码日期参数并请求流量概览。
  const query = new URLSearchParams(range)
  return request(
    `/api/v2/platform/overview/traffic?${query}`,
    "GET",
    undefined,
    GetOverviewTrafficResponse,
    undefined,
    options
  )
}

// getPlatformOverview 请求当前运行快照。
export function getPlatformOverview(
  options?: RequestOptions
): Promise<GetPlatformOverviewResponse> {
  // 1. 请求当前账户的运行快照。
  return request(
    "/api/v2/platform/overview",
    "GET",
    undefined,
    GetPlatformOverviewResponse,
    undefined,
    options
  )
}

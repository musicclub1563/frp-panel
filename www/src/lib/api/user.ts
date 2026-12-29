import { request } from "./request"
import type { RequestOptions } from "./request"
import {
  CreateAPITokenRequest,
  CreateAPITokenResponse,
  ListAPITokensRequest,
  ListAPITokensResponse,
  RevokeAPITokenRequest,
  RevokeAPITokenResponse,
  SignTokenRequest,
  SignTokenResponse,
} from "../pb/api_auth"
import {
  GetUserInfoRequest,
  GetUserInfoResponse,
  UpdateUserInfoRequest,
  UpdateUserInfoResponse,
} from "../pb/api_user"

export function getUserInfo(
  options?: RequestOptions
): Promise<GetUserInfoResponse> {
  return request(
    "/api/v2/user/get",
    "POST",
    GetUserInfoRequest,
    GetUserInfoResponse,
    GetUserInfoRequest.create(),
    options
  )
}

export function updateUserInfo(
  req: UpdateUserInfoRequest,
  options?: RequestOptions
): Promise<UpdateUserInfoResponse> {
  return request(
    "/api/v2/user/update",
    "POST",
    UpdateUserInfoRequest,
    UpdateUserInfoResponse,
    req,
    options
  )
}

export function signToken(
  req: SignTokenRequest,
  options?: RequestOptions
): Promise<SignTokenResponse> {
  return request(
    "/api/v2/user/sign-token",
    "POST",
    SignTokenRequest,
    SignTokenResponse,
    req,
    options
  )
}

// createAPIToken 创建一枚长期加入令牌。
export function createAPIToken(
  req: CreateAPITokenRequest,
  options?: RequestOptions
): Promise<CreateAPITokenResponse> {
  // 1. 提交用途并读取令牌明文。
  return request(
    "/api/v2/user/api-token/create",
    "POST",
    CreateAPITokenRequest,
    CreateAPITokenResponse,
    req,
    options
  )
}

// ListAPITokens 读取当前账户的令牌列表。
export function listAPITokens(
  options?: RequestOptions
): Promise<ListAPITokensResponse> {
  // 1. 发送空请求并读取列表。
  return request(
    "/api/v2/user/api-token/list",
    "POST",
    ListAPITokensRequest,
    ListAPITokensResponse,
    ListAPITokensRequest.create(),
    options
  )
}

// RevokeAPIToken 撤销当前账户的一枚令牌。
export function revokeAPIToken(
  req: RevokeAPITokenRequest,
  options?: RequestOptions
): Promise<RevokeAPITokenResponse> {
  // 1. 提交要撤销的令牌 ID。
  return request(
    "/api/v2/user/api-token/revoke",
    "POST",
    RevokeAPITokenRequest,
    RevokeAPITokenResponse,
    req,
    options
  )
}

import { RegisterRequest, RegisterResponse } from "../pb/api_auth"
import { $session } from "./session"

export type AdminUser = {
  userId: number
  username: string
  email: string
  role: string
  status: number
  createdAt: string
}

// adminListUsers 读取全部用户（仅管理员）。
export async function adminListUsers(): Promise<AdminUser[]> {
  const headers = new Headers({ "Content-Type": "application/json" })
  const token = $session.get().token
  if (token) headers.set("Authorization", `Bearer ${token}`)
  const response = await fetch("/api/v2/user/list", {
    method: "POST",
    headers,
    credentials: "include",
    body: "{}",
  })
  const data = (await response.json().catch(() => ({}))) as {
    users?: AdminUser[]
    error?: string
  }
  if (!response.ok) throw new Error(data.error || `HTTP ${response.status}`)
  return data.users ?? []
}

// adminCreateUser 由管理员创建普通用户。
export function adminCreateUser(req: {
  username: string
  email: string
  password: string
}): Promise<RegisterResponse> {
  return request(
    "/api/v2/user/create",
    "POST",
    RegisterRequest,
    RegisterResponse,
    RegisterRequest.create(req)
  )
}

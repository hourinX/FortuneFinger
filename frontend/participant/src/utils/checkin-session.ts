import type { CheckinSessionResp } from '@/api/checkin'

const sessionKeyPrefix = 'participant:checkin:session:'
const checkedInKeyPrefix = 'participant:checkin:'

export interface StoredCheckinSession {
  code: string
  token: string
  expiresAt: number
  session: CheckinSessionResp
}

export interface CheckedInCache {
  code: string
  checkedInAt: number
  expiresAt: number
}

/**
 * 从签到二维码 token 中解析活动 code。
 * 只用于本地会话键名，服务端仍以签名验过的 token 为准。
 */
export function parseCodeFromToken(token: string) {
  const parts = token.split('.')
  return parts.length === 6 && parts[0] === 'v1' ? (parts[1] ?? '') : ''
}

/**
 * 二维码 token 自带的过期时间（第 4 段）。
 * 仅用于避免把注定被拒的请求发到后端，真正判定仍以服务端为准。
 */
export function isCheckinTokenValid(token: string) {
  const parts = token.split('.')
  if (parts.length !== 6 || parts[0] !== 'v1') return false
  const expiresAt = Number(parts[3])
  return Number.isFinite(expiresAt) && Date.now() < expiresAt * 1000
}

export function readCheckinSession(code: string): StoredCheckinSession | null {
  if (!code) return null
  try {
    const raw = sessionStorage.getItem(sessionKeyPrefix + code)
    if (!raw) return null
    const value = JSON.parse(raw) as StoredCheckinSession
    if (!value?.session || !value.token || value.code !== code) return null
    if (!Number.isFinite(value.expiresAt) || Date.now() >= value.expiresAt) {
      sessionStorage.removeItem(sessionKeyPrefix + code)
      return null
    }
    return value
  } catch {
    return null
  }
}

export function saveCheckinSession(
  code: string,
  token: string,
  session: CheckinSessionResp,
) {
  if (!code || !token) return
  const expiresAt = Date.parse(session.expires_at)
  if (!Number.isFinite(expiresAt)) return
  try {
    sessionStorage.setItem(
      sessionKeyPrefix + code,
      JSON.stringify({ code, token, expiresAt, session }),
    )
  } catch {
    // sessionStorage 不可用时仅保留内存态，刷新后重新扫码。
  }
}

export function clearCheckinSession(code: string) {
  if (!code) return
  try {
    sessionStorage.removeItem(sessionKeyPrefix + code)
  } catch {
    // 忽略存储清理失败。
  }
}

export function readCheckedIn(code: string): CheckedInCache | null {
  if (!code) return null
  try {
    const raw = localStorage.getItem(checkedInKeyPrefix + code)
    if (!raw) return null
    const value = JSON.parse(raw) as CheckedInCache
    if (!value || value.code !== code) return null
    if (!Number.isFinite(value.expiresAt) || Date.now() >= value.expiresAt) {
      localStorage.removeItem(checkedInKeyPrefix + code)
      return null
    }
    return value
  } catch {
    return null
  }
}

export function saveCheckedIn(code: string, expiresAt: number) {
  if (!code || !Number.isFinite(expiresAt)) return
  try {
    localStorage.setItem(
      checkedInKeyPrefix + code,
      JSON.stringify({ code, checkedInAt: Date.now(), expiresAt }),
    )
  } catch {
    // localStorage 不可用时仅保留本次会话内的跳转。
  }
}

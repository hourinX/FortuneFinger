import request from '@/utils/request'
import type { CollectedFingerprint } from '@/utils/fingerprint'

export interface CheckinSessionResp {
  session_id: string
  expires_at: string
  activity: {
    code: string
    name: string
    company: string
    description: string
    end_time: string
    ends_in_seconds: number
  }
  config: {
    mode: 1 | 2
    require_name: boolean
    require_company: boolean
    allow_avatar: boolean
    allow_message: boolean
  }
}

export interface SubmitCheckinReq {
  session_id: string
  name: string
  mobile: string
  org_id: string
  avatar_storage_id: string
  fingerprint?: CollectedFingerprint
}

export interface PrecheckCheckinResp {
  checked_in: boolean
}

export function createCheckinSession(token: string, signal?: AbortSignal) {
  return request.post<CheckinSessionResp, { token: string }>(
    '/api/checkin/session',
    { token },
    { signal },
  )
}

export function submitCheckin(data: SubmitCheckinReq) {
  return request.post('/api/checkin/submit', data)
}

export function precheckCheckin(data: {
  session_id: string
  fingerprint?: CollectedFingerprint
}) {
  return request.post<PrecheckCheckinResp>('/api/checkin/precheck', data)
}

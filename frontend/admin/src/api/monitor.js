import request from '@/utils/request'
import { getToken } from '@/utils/auth'

const API_PREFIX = '/api/monitor'

export function getMonitorSnapshot() {
  return request.get(`${API_PREFIX}/snapshot`)
}

export function createMonitorSocket() {
  const baseURL = import.meta.env.VITE_API_BASE_URL || window.location.origin
  const url = new URL('/api/ws', baseURL)
  url.protocol = url.protocol === 'https:' ? 'wss:' : 'ws:'
  url.searchParams.set('key', 'monitor.snapshot')
  return new WebSocket(url, ['fortunefinger-auth', getToken()])
}

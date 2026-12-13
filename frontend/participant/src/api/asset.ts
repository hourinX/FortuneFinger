import request from '@/utils/request'

const API_PREFIX = '/api/asset'

export interface UploadResp {
  storage_id: string
}

export function uploadAvatar(file: File) {
  const data = new FormData()
  data.append('file', file)
  data.append('scene', 'avatar')
  return request.post<UploadResp, FormData>(`${API_PREFIX}/upload`, data)
}

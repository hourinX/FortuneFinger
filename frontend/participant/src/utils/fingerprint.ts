const INSTANCE_KEY = 'participant:device:instance'
const INSTANCE_COOKIE = 'participant_device_instance'
const INSTANCE_MAX_AGE = 365 * 24 * 60 * 60

function randomUUID(): string {
  return 'xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx'.replace(/[xy]/g, (c) => {
    const r = (Math.random() * 16) | 0
    const v = c === 'x' ? r : (r & 0x3) | 0x8
    return v.toString(16)
  })
}

function isUUID(value: string): boolean {
  return /^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i.test(value)
}

function readInstanceCookie(): string {
  try {
    const prefix = `${INSTANCE_COOKIE}=`
    for (const part of (document.cookie || '').split('; ')) {
      if (part.startsWith(prefix)) {
        const value = decodeURIComponent(part.slice(prefix.length))
        return isUUID(value) ? value : ''
      }
    }
  } catch {
    // 忽略 Cookie 读取失败。
  }
  return ''
}

function writeInstanceCookie(value: string) {
  try {
    document.cookie = `${INSTANCE_COOKIE}=${encodeURIComponent(value)}; path=/; max-age=${INSTANCE_MAX_AGE}; SameSite=Lax`
  } catch {
    // 忽略 Cookie 写入失败。
  }
}

function getBrowserInstanceId(): string {
  let instanceId = ''
  try {
    instanceId = localStorage.getItem(INSTANCE_KEY) || ''
  } catch {
    instanceId = ''
  }
  if (!isUUID(instanceId)) instanceId = readInstanceCookie()
  if (!instanceId) instanceId = randomUUID()

  try {
    localStorage.setItem(INSTANCE_KEY, instanceId)
  } catch {
    // localStorage 不可用时仅依赖 Cookie。
  }
  writeInstanceCookie(instanceId)
  return instanceId
}

const HASH_MODE = import.meta.env.VITE_FINGERPRINT_HASH === 'crypto' ? 'crypto' : 'js'

// FNV-1a 32 位摘要，用于非安全上下文（HTTP）下的兜底。正式实现时由后端用 HMAC-SHA256 重新生成 64 位摘要。
function fnv1aHash(text: string): string {
  let hash = 0x811c9dc5
  for (let i = 0; i < text.length; i += 1) {
    hash ^= text.charCodeAt(i)
    hash = Math.imul(hash, 0x01000193)
  }
  return (hash >>> 0).toString(16).padStart(8, '0')
}

async function hashText(text: string): Promise<string> {
  if (HASH_MODE === 'crypto') {
    const data = new TextEncoder().encode(text)
    const digest = await crypto.subtle.digest('SHA-256', data)
    return Array.from(new Uint8Array(digest))
      .map((b) => b.toString(16).padStart(2, '0'))
      .join('')
  }
  return fnv1aHash(text)
}

async function collectCanvasHash(): Promise<string> {
  const canvas = document.createElement('canvas')
  canvas.width = 220
  canvas.height = 60
  const ctx = canvas.getContext('2d')
  if (!ctx) return ''
  ctx.textBaseline = 'alphabetic'
  ctx.fillStyle = '#f60'
  ctx.fillRect(125, 1, 62, 20)
  ctx.fillStyle = '#069'
  ctx.font = '16px Arial'
  ctx.fillText('FortuneFinger 签到', 2, 20)
  ctx.fillStyle = 'rgba(102, 204, 0, 0.7)'
  ctx.font = '14px Arial'
  ctx.fillText('Canvas 指纹', 4, 40)
  return hashText(canvas.toDataURL())
}

function collectWebGL(): { vendor: string; renderer: string } {
  const canvas = document.createElement('canvas')
  const gl = (canvas.getContext('webgl') || canvas.getContext('experimental-webgl')) as WebGLRenderingContext | null
  if (!gl) return { vendor: '', renderer: '' }
  const ext = gl.getExtension('WEBGL_debug_renderer_info')
  const vendor = ext ? String(gl.getParameter(ext.UNMASKED_VENDOR_WEBGL)) : String(gl.getParameter(gl.VENDOR))
  const renderer = ext ? String(gl.getParameter(ext.UNMASKED_RENDERER_WEBGL)) : String(gl.getParameter(gl.RENDERER))
  return { vendor, renderer }
}

async function collectAudioHash(): Promise<string> {
  try {
    const ctx = new OfflineAudioContext(1, 44100, 44100)
    const oscillator = ctx.createOscillator()
    const compressor = ctx.createDynamicsCompressor()
    oscillator.type = 'triangle'
    oscillator.frequency.value = 10000
    compressor.threshold.value = -50
    compressor.knee.value = 40
    compressor.ratio.value = 12
    compressor.attack.value = 0
    compressor.release.value = 0.25
    oscillator.connect(compressor)
    compressor.connect(ctx.destination)
    oscillator.start(0)
    const buffer = await ctx.startRendering()
    const channel = buffer.getChannelData(0)
    let sum = 0
    for (let i = 4500; i < 5000; i += 1) sum += Math.abs(channel[i] ?? 0)
    return hashText(String(sum))
  } catch {
    return ''
  }
}

function detectBrowser(ua: string): string {
  if (ua.includes('MicroMessenger')) return 'WeChat WebView'
  if (ua.includes('Edg/')) return 'Edge'
  if (ua.includes('Chrome/')) return 'Chrome'
  if (ua.includes('Safari/') && !ua.includes('Chrome')) return 'Safari'
  if (ua.includes('Firefox/')) return 'Firefox'
  return 'Unknown'
}

export interface CollectedFingerprint {
  instance_id: string
  user_agent: string
  platform: string
  browser: string
  timezone: string
  languages: readonly string[]
  screen_width: number
  screen_height: number
  avail_width: number
  avail_height: number
  device_pixel_ratio: number
  color_depth: number
  hardware_concurrency: number
  device_memory: number
  max_touch_points: number
  touch_supported: boolean
  canvas_hash: string
  webgl_vendor: string
  webgl_renderer: string
  audio_hash: string
  client_hints: unknown
}

export async function collectFingerprint(): Promise<CollectedFingerprint> {
  const uaData = (navigator as unknown as {
    userAgentData?: { brands?: unknown; mobile?: boolean; platform?: string }
  }).userAgentData
  const webgl = collectWebGL()

  return {
    instance_id: getBrowserInstanceId(),
    user_agent: navigator.userAgent,
    platform: navigator.platform,
    browser: detectBrowser(navigator.userAgent),
    timezone: Intl.DateTimeFormat().resolvedOptions().timeZone,
    languages: navigator.languages,
    screen_width: screen.width,
    screen_height: screen.height,
    avail_width: screen.availWidth,
    avail_height: screen.availHeight,
    device_pixel_ratio: window.devicePixelRatio,
    color_depth: screen.colorDepth,
    hardware_concurrency: navigator.hardwareConcurrency || 0,
    device_memory: (navigator as unknown as { deviceMemory?: number }).deviceMemory || 0,
    max_touch_points: navigator.maxTouchPoints || 0,
    touch_supported: 'ontouchstart' in window,
    canvas_hash: await collectCanvasHash(),
    webgl_vendor: webgl.vendor,
    webgl_renderer: webgl.renderer,
    audio_hash: await collectAudioHash(),
    client_hints: uaData ? { brands: uaData.brands, mobile: uaData.mobile, platform: uaData.platform } : null,
  }
}

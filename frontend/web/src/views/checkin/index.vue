<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import {
  createCheckinStateSocket,
  getCheckinQRCode,
  getCheckinState,
  getCheckinTemplate,
  type CheckinStateMessage,
  type CheckinStateResp,
} from '@/api/checkin'
import ActivityEndedModal from './components/ActivityEndedModal.vue'
import LoadingScreen from './components/LoadingScreen.vue'
import CheckinActivity from './components/checkin-activity/index.vue'
import CheckinBarrage from './components/checkin-barrage/index.vue'
import { defaultTemplateId, resolveTemplate } from './templates'
import { useCheckin, type CheckinContent, type CheckinSource } from './useCheckin'

const loadingCycleDuration = 1600
const requestRetryDelay = 1500
const route = useRoute()
const preview = computed(() => route.query.preview === '1')
const templateParam = computed(() => String(route.query.template || ''))
const source = reactive<CheckinSource>({
  qrCode: '',
  status: 'pending',
  checkedIn: 0,
  total: 0,
  deadline: Date.now(),
  serverTimeOffset: 0,
})
const content: CheckinContent = {
  company: 'FortuneFinger',
  title: '良辰已至，静候君来。',
  description: '致敬每一份努力，珍藏每一个瞬间，共享属于我们的美好时光。',
}
const checkin = useCheckin(source)
const loading = ref(true)
const configuredTemplate = ref(defaultTemplateId)
const activeTemplate = computed(() => resolveTemplate(configuredTemplate.value))
const screenStage = computed(() => source.status === 'ended' ? 'waiting' : 'checkin')
const activityEnded = ref(false)
const activityEndTime = ref(0)
const MAX_ACTIVITY_END_DELAY = 2_147_483_647
let activityEndTimer: number | undefined
let mounted = true
let initialReady = false
let cycleTimer: number | undefined
let retryTimer: number | undefined
let socketRetryTimer: number | undefined
let requestController: AbortController | undefined
let stateSocket: WebSocket | undefined
let qrRetryTimer: number | undefined

function waitBeforeRetry() {
  return new Promise<void>((resolve) => {
    retryTimer = window.setTimeout(resolve, requestRetryDelay)
  })
}

function previewCheckinState(): CheckinStateResp {
  const now = Date.now()
  return {
    status: 'active',
    server_time: new Date(now).toISOString(),
    activity_start_time: new Date(now - 30 * 60_000).toISOString(),
    activity_end_time: new Date(now + 3 * 60 * 60_000).toISOString(),
    checkin_start_time: new Date(now - 15 * 60_000).toISOString(),
    checkin_end_time: new Date(now + 90 * 60_000).toISOString(),
    checked_in: 128,
    total: 200,
  }
}

function applyCheckinState(state: CheckinStateResp) {
  const wasActive = source.status === 'active'
  source.status = state.status
  source.serverTimeOffset = Date.parse(state.server_time) - Date.now()
  source.deadline = Date.parse(state.checkin_end_time)
  checkin.setAttendance(state.checked_in, state.total)
  if (state.status !== 'active') {
    checkin.setQRCode('')
  } else if (!wasActive && initialReady) {
    void refreshQRCode()
  }
  activityEndTime.value = Date.parse(state.activity_end_time)
  syncActivityEnd()
}

function syncActivityEnd() {
  window.clearTimeout(activityEndTimer)
  if (activityEnded.value || activityEndTime.value <= 0 || Number.isNaN(activityEndTime.value)) {
    return
  }
  const remaining = activityEndTime.value - (Date.now() + source.serverTimeOffset)
  if (remaining <= 0) {
    activityEnded.value = true
    return
  }
  activityEndTimer = window.setTimeout(syncActivityEnd, Math.min(remaining, MAX_ACTIVITY_END_DELAY))
}

async function refreshQRCode(signal?: AbortSignal) {
  window.clearTimeout(qrRetryTimer)
  if (preview.value || source.status !== 'active') {
    checkin.setQRCode('')
    return
  }
  try {
    const qr = await getCheckinQRCode(templateParam.value, signal)
    if (!mounted || source.status !== 'active') return
    checkin.setQRCode(qr.qrcode, qr.expires_at)
  } catch {
    if (!mounted || source.status !== 'active') return
    qrRetryTimer = window.setTimeout(() => void refreshQRCode(), 2000)
  }
}

async function loadInitialData() {
  while (mounted && !initialReady) {
    requestController = new AbortController()
    try {
      const [template, state] = await Promise.all([
        preview.value
          ? Promise.resolve({ template: templateParam.value })
          : getCheckinTemplate(templateParam.value, requestController.signal),
        preview.value
          ? Promise.resolve(previewCheckinState())
          : getCheckinState(templateParam.value, requestController.signal),
      ])
      if (!mounted) return
      configuredTemplate.value = template.template
      applyCheckinState(state)
      if (state.status === 'active') {
        await refreshQRCode(requestController.signal)
      }
      if (!mounted) return
      initialReady = true
      if (!preview.value) connectStateSocket()
    } catch {
      if (!mounted) return
      await waitBeforeRetry()
    }
  }
}

async function refreshStateBeforeReconnect() {
  try {
    const state = await getCheckinState(templateParam.value)
    if (mounted) applyCheckinState(state)
  } catch {
    // WebSocket 重连会继续尝试，当前页面保留最后一次有效快照。
  }
}

function scheduleSocketReconnect() {
  window.clearTimeout(socketRetryTimer)
  socketRetryTimer = window.setTimeout(async () => {
    if (!mounted) return
    await refreshStateBeforeReconnect()
    if (mounted) connectStateSocket()
  }, 2000)
}

function connectStateSocket() {
  stateSocket?.close()
  const socket = createCheckinStateSocket(templateParam.value)
  stateSocket = socket
  socket.addEventListener('message', (event) => {
    try {
      const message = JSON.parse(event.data) as CheckinStateMessage
      if (message.key === 'checkin.state' && message.data) {
        applyCheckinState(message.data)
      }
    } catch {
      // 忽略无法识别的非业务消息，保持当前有效状态。
    }
  })
  socket.addEventListener('close', () => {
    if (stateSocket === socket) stateSocket = undefined
    if (mounted) scheduleSocketReconnect()
  })
}

function playLoadingCycle() {
  cycleTimer = window.setTimeout(() => {
    if (!mounted) return
    if (initialReady) {
      loading.value = false
      return
    }
    playLoadingCycle()
  }, loadingCycleDuration)
}

onMounted(() => {
  void loadInitialData()
  playLoadingCycle()
  document.addEventListener('visibilitychange', syncActivityEnd)
  window.addEventListener('focus', syncActivityEnd)
})

watch(
  () => checkin.qr.refreshVersion,
  () => void refreshQRCode(),
)

onBeforeUnmount(() => {
  mounted = false
  requestController?.abort()
  stateSocket?.close()
  window.clearTimeout(cycleTimer)
  window.clearTimeout(retryTimer)
  window.clearTimeout(socketRetryTimer)
  window.clearTimeout(qrRetryTimer)
  window.clearTimeout(activityEndTimer)
  document.removeEventListener('visibilitychange', syncActivityEnd)
  window.removeEventListener('focus', syncActivityEnd)
})
</script>

<template>
  <div class="checkin-entry">
    <Transition name="loading-fade">
      <LoadingScreen
        v-if="loading"
      />
    </Transition>
    <component
      v-if="!loading"
      :is="activeTemplate.component"
      :content="content"
      :qr="checkin.qr"
      :attendance="checkin.attendance"
      :deadline="checkin.deadline"
    />
    <CheckinBarrage
      v-if="!loading"
      :active="screenStage === 'checkin' || screenStage === 'waiting'"
    />
    <CheckinActivity
      v-if="!loading"
      :stage="screenStage"
      side="right"
    />
    <ActivityEndedModal
      v-if="activityEnded"
    />
  </div>
</template>

<style scoped>
.checkin-entry {
  width: 100%;
  height: 100%;
}
.loading-fade-leave-active {
  transition: opacity 0.38s ease;
}
.loading-fade-leave-to {
  opacity: 0;
}
</style>

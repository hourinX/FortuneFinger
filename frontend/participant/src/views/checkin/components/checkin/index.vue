<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { precheckCheckin, submitCheckin } from '@/api/checkin'
import type { CheckinSessionResp } from '@/api/checkin'
import type { OrgCompanyOption } from '@/api/org'
import type { CheckinFormValue } from '@/stores/checkin'
import { collectFingerprint, type CollectedFingerprint } from '@/utils/fingerprint'
import {
  clearCheckinSession,
  parseCodeFromToken,
  saveCheckedIn,
} from '@/utils/checkin-session'
import BrandHeader from '../BrandHeader.vue'
import CheckinForm from '../CheckinForm.vue'

const props = defineProps<{
  session: CheckinSessionResp
  companies: OrgCompanyOption[]
}>()

const router = useRouter()
const route = useRoute()
const fingerprint = ref<CollectedFingerprint>()
const submitting = ref(false)
const submitError = ref('')
const recovering = ref(false)
const recoverSeconds = ref(5)
let recoverTimer: number | undefined

onMounted(async () => {
  try {
    fingerprint.value = await collectFingerprint()
  } catch {
    // 指纹采集失败不阻塞签到，后端按缺少指纹处理。
  }
})

async function goHome() {
  const code = props.session.activity.code || parseCodeFromToken(String(route.query.token || ''))
  const endsInSeconds = Number(props.session.activity.ends_in_seconds)
  const ttlSeconds = Number.isFinite(endsInSeconds) ? Math.max(0, endsInSeconds) : 86_400
  saveCheckedIn(code, Date.now() + (ttlSeconds + 86_400) * 1000)
  clearCheckinSession(code)
  await router.replace({ name: 'participant-home', query: { code } })
}

function startRecoverCountdown() {
  if (recovering.value) return
  recovering.value = true
  recoverSeconds.value = 5
  window.clearInterval(recoverTimer)
  recoverTimer = window.setInterval(() => {
    recoverSeconds.value -= 1
    if (recoverSeconds.value <= 0) {
      window.clearInterval(recoverTimer)
      void goHome()
    }
  }, 1000)
}

async function recoverIfCheckedIn() {
  try {
    const resp = await precheckCheckin({
      session_id: props.session.session_id,
      fingerprint: fingerprint.value,
    })
    if (resp.checked_in) startRecoverCountdown()
  } catch {
    // 预检失败时保留原始签到错误提示。
  }
}

async function enterChat(value: CheckinFormValue) {
  if (submitting.value || recovering.value) return
  submitting.value = true
  submitError.value = ''
  try {
    await submitCheckin({
      session_id: props.session.session_id,
      name: value.name,
      mobile: value.phone,
      org_id: value.companyId || '0',
      avatar_storage_id: value.avatarStorageId || '0',
      fingerprint: fingerprint.value,
    })
    await goHome()
  } catch (reason) {
    submitError.value = reason instanceof Error ? reason.message : '签到失败，请稍后重试'
    void recoverIfCheckedIn()
  } finally {
    submitting.value = false
  }
}

onBeforeUnmount(() => {
  window.clearInterval(recoverTimer)
})
</script>

<template>
  <div class="checkin-content">
    <BrandHeader :company="session.activity.company" />
    <section class="checkin-card">
      <div class="checkin-card__status">
        <p>完成签到后即可参与今晚的抽奖活动</p>
        <span><i>✓</i>现场二维码验证成功</span>
      </div>
      <CheckinForm :session="session" :companies="companies" :submitting="submitting || recovering" @submit="enterChat" />
      <p v-if="submitError" class="checkin-card__error">{{ submitError }}</p>
    </section>
    <footer>© 2026 FortuneFinger · 让每一次相聚都有回应</footer>

    <Transition name="recover-slide">
      <div v-if="recovering" class="checkin-recover" role="dialog" aria-modal="true" aria-label="即将跳转已签到账号">
        <div class="checkin-recover__sheet">
          <span class="checkin-recover__grip"></span>
          <p class="checkin-recover__title">即将跳转已签到账号</p>
          <p class="checkin-recover__desc">
            该设备已完成签到，<strong>{{ recoverSeconds }}</strong> 秒后自动跳转
          </p>
        </div>
      </div>
    </Transition>
  </div>
</template>

<style scoped>
.checkin-content { width: min(100% - 32px, 440px); margin: 0 auto; padding: max(24px, env(safe-area-inset-top)) 0 max(24px, env(safe-area-inset-bottom)); }
.checkin-card { margin-top: 28px; overflow: hidden; background: rgb(255 255 255 / 90%); border: 1px solid rgb(255 255 255 / 75%); border-radius: 22px; box-shadow: 0 24px 70px rgb(81 61 45 / 11%); }
.checkin-card__status { display: flex; min-height: 58px; padding: 0 22px; align-items: center; justify-content: space-between; gap: 14px; background: linear-gradient(155deg, #fff, #fbf7f1); border-bottom: 1px solid #f0ebe4; }
.checkin-card__status p { margin: 0; color: #5e5752; font-size: 11px; line-height: 17px; }
.checkin-card__status span { display: flex; flex: 0 0 auto; align-items: center; gap: 5px; color: #568465; font-size: 9px; white-space: nowrap; }
.checkin-card__status i { display: grid; width: 14px; height: 14px; place-items: center; color: #fff; font-size: 8px; font-style: normal; background: #62a276; border-radius: 50%; }
.checkin-card__error { margin: 0; padding: 0 22px 18px; color: #d5443d; font-size: 11px; line-height: 17px; }
.checkin-content footer { padding: 24px 0 4px; color: #b1a8a0; font-size: 9px; text-align: center; }
.checkin-recover { position: fixed; z-index: 50; inset: 0; display: flex; align-items: flex-end; background: rgb(17 12 10 / 40%); }
.checkin-recover__sheet { width: 100%; padding: 10px 24px calc(26px + env(safe-area-inset-bottom)); background: #fff; border-radius: 20px 20px 0 0; box-shadow: 0 -10px 40px rgb(40 20 12 / 12%); }
.checkin-recover__grip { display: block; width: 36px; height: 4px; margin: 0 auto 18px; background: #e6ded4; border-radius: 999px; }
.checkin-recover__title { margin: 0; color: #332f2c; font-size: 16px; font-weight: 650; letter-spacing: .02em; text-align: center; }
.checkin-recover__desc { margin: 8px 0 0; color: #9b928b; font-size: 13px; text-align: center; }
.checkin-recover__desc strong { color: #d5443d; font-weight: 650; font-variant-numeric: tabular-nums; }
.recover-slide-enter-active,
.recover-slide-leave-active { transition: opacity .24s ease; }
.recover-slide-enter-active .checkin-recover__sheet,
.recover-slide-leave-active .checkin-recover__sheet { transition: transform .28s cubic-bezier(.22, .8, .32, 1); }
.recover-slide-enter-from,
.recover-slide-leave-to { opacity: 0; }
.recover-slide-enter-from .checkin-recover__sheet,
.recover-slide-leave-to .checkin-recover__sheet { transform: translateY(100%); }
</style>

<script setup lang="ts">
import { onBeforeUnmount, ref } from 'vue'

const showFallback = ref(false)
let fallbackTimer: number | undefined

function closePage() {
  window.close()
  window.clearTimeout(fallbackTimer)
  fallbackTimer = window.setTimeout(() => {
    showFallback.value = true
  }, 600)
}

onBeforeUnmount(() => {
  window.clearTimeout(fallbackTimer)
})
</script>

<template>
  <div
    class="activity-ended"
    role="dialog"
    aria-modal="true"
    aria-label="活动已结束"
  >
    <button
      class="activity-ended__close"
      type="button"
      aria-label="关闭页面"
      @click="closePage"
    >
      <svg
        viewBox="0 0 24 24"
        width="20"
        height="20"
        aria-hidden="true"
      >
        <path
          d="M6 6l12 12M18 6L6 18"
          fill="none"
          stroke="currentColor"
          stroke-width="1.6"
          stroke-linecap="round"
        />
      </svg>
    </button>

    <div class="activity-ended__content">
      <div
        class="activity-ended__mark"
        aria-hidden="true"
      ></div>
      <h1 class="activity-ended__title">活动已结束</h1>
      <p class="activity-ended__subtitle">感谢参与，本页面即将关闭。</p>
      <button
        class="activity-ended__action"
        type="button"
        @click="closePage"
      >
        关闭页面
      </button>
      <Transition name="fallback">
        <p
          v-if="showFallback"
          class="activity-ended__fallback"
        >
          若页面未自动关闭，请按 Ctrl+W 或手动关闭标签页
        </p>
      </Transition>
    </div>
  </div>
</template>

<style scoped>
.activity-ended {
  position: fixed;
  z-index: 1300;
  inset: 0;
  display: grid;
  place-items: center;
  overflow: hidden;
  color: #fff;
  background:
    radial-gradient(circle at 50% 40%, rgb(239 63 58 / 10%), transparent 30%),
    radial-gradient(circle at 50% 118%, rgb(0 0 0 / 60%), transparent 62%),
    #0e1013;
}

.activity-ended__close {
  position: absolute;
  top: 28px;
  right: 28px;
  display: grid;
  width: 44px;
  height: 44px;
  place-items: center;
  color: rgb(255 255 255 / 55%);
  background: rgb(255 255 255 / 6%);
  border: 1px solid rgb(255 255 255 / 12%);
  border-radius: 50%;
  cursor: pointer;
  transition: color 0.2s ease, background 0.2s ease, border-color 0.2s ease;
}

.activity-ended__close:hover {
  color: #fff;
  background: rgb(255 255 255 / 12%);
  border-color: rgb(255 255 255 / 22%);
}

.activity-ended__content {
  display: flex;
  align-items: center;
  flex-direction: column;
  text-align: center;
  animation: ended-arrive 0.5s ease both;
}

.activity-ended__mark {
  width: 8px;
  height: 8px;
  margin-bottom: 26px;
  background: #ef3f3a;
  border-radius: 50%;
  box-shadow: 0 0 22px rgb(239 63 58 / 70%);
}

.activity-ended__title {
  margin: 0;
  color: #fff;
  font-size: clamp(34px, 5vw, 64px);
  font-weight: 700;
  letter-spacing: 0.12em;
}

.activity-ended__subtitle {
  margin: 18px 0 0;
  color: rgb(255 255 255 / 55%);
  font-size: clamp(13px, 1.4vw, 16px);
  letter-spacing: 0.28em;
}

.activity-ended__action {
  margin-top: 44px;
  padding: 12px 34px;
  color: #f4635d;
  font: inherit;
  font-size: 14px;
  letter-spacing: 0.16em;
  background: rgb(239 63 58 / 8%);
  border: 1px solid rgb(239 63 58 / 42%);
  border-radius: 999px;
  cursor: pointer;
  transition: color 0.25s ease, background 0.25s ease, border-color 0.25s ease, box-shadow 0.25s ease;
}

.activity-ended__action:hover {
  color: #fff;
  background: rgb(239 63 58 / 18%);
  border-color: rgb(239 63 58 / 78%);
  box-shadow: 0 0 0 5px rgb(239 63 58 / 8%);
}

.activity-ended__fallback {
  margin: 22px 0 0;
  color: rgb(255 255 255 / 42%);
  font-size: 12px;
  letter-spacing: 0.08em;
}

.fallback-enter-active,
.fallback-leave-active {
  transition: opacity 0.3s ease;
}

.fallback-enter-from,
.fallback-leave-to {
  opacity: 0;
}

@keyframes ended-arrive {
  from {
    opacity: 0;
    transform: translateY(14px);
  }

  to {
    opacity: 1;
    transform: translateY(0);
  }
}

@media (max-width: 720px) {
  .activity-ended__close {
    top: 18px;
    right: 18px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .activity-ended__content {
    animation: none;
  }
}
</style>

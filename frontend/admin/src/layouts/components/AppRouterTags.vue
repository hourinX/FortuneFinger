<template>
  <div v-if="app.visitedRouters.length" class="router-tags-shell">
    <button
      v-show="hasOverflow"
      type="button"
      class="router-tags__nav"
      :disabled="!canScrollLeft"
      aria-label="向左查看标签"
      @click="scroll(-1)"
    >
      <left-outlined />
    </button>
    <div
      ref="trackRef"
      class="router-tags"
      :class="{ 'router-tags--scroll': hasOverflow }"
      @scroll="updateScrollState"
      @wheel="handleWheel"
    >
      <template v-for="(item, index) in app.visitedRouters" :key="item.id">
        <div
          class="router-tag"
          role="button"
          tabindex="0"
          :aria-current="route.path === item.route ? 'page' : undefined"
          :class="{
            'router-tag--active': route.path === item.route,
            'router-tag--closing': closingId === item.id,
            'router-tag--enter': enteringId === item.id,
          }"
          @click="open(item.route)"
          @keydown="onTagKeydown($event, item.route)"
        >
          <component :is="resolveIcon(item.icon)" class="router-tag__icon" />
          <span class="router-tag__title">{{ item.title }}</span>
          <button
            type="button"
            class="router-tag__close"
            aria-label="关闭标签"
            @click.stop="close(item, $event)"
            @keydown.stop
          >
            <close-outlined />
          </button>
        </div>
        <span
          v-if="showSeparator(index)"
          class="router-tag-separator"
          aria-hidden="true"
        ></span>
      </template>
    </div>
    <button
      v-show="hasOverflow"
      type="button"
      class="router-tags__nav"
      :disabled="!canScrollRight"
      aria-label="向右查看标签"
      @click="scroll(1)"
    >
      <right-outlined />
    </button>
  </div>
</template>

<script setup>
import { nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import * as AntIcons from '@ant-design/icons-vue'
import { CloseOutlined, LeftOutlined, RightOutlined } from '@ant-design/icons-vue'
import { useRoute, useRouter } from 'vue-router'
import { useAppStore } from '@/store'

const app = useAppStore()
const route = useRoute()
const router = useRouter()
const trackRef = ref()
const hasOverflow = ref(false)
const canScrollLeft = ref(false)
const canScrollRight = ref(false)
const closingId = ref('')
const enteringId = ref('')
let resizeObserver
let revealFrame
let enterTimer
let closeTimer

function prefersReducedMotion() {
  return window.matchMedia?.('(prefers-reduced-motion: reduce)').matches
}

function resolveIcon(code) {
  if (code === 'company') return AntIcons.BankOutlined
  const name = String(code || '')
    .split('-')
    .filter(Boolean)
    .map((part) => part.charAt(0).toUpperCase() + part.slice(1))
    .join('')
  return AntIcons[`${name}Outlined`] || AntIcons.AppstoreOutlined
}

function showSeparator(index) {
  const current = app.visitedRouters[index]
  const next = app.visitedRouters[index + 1]
  if (!next) return false
  if (closingId.value === current.id || closingId.value === next.id) return false
  return route.path !== current.route && route.path !== next.route
}

function open(path) {
  if (path !== route.path) router.push(path)
}

function onTagKeydown(event, path) {
  if (event.target !== event.currentTarget) return
  if (event.key === 'Enter' || event.key === ' ') {
    event.preventDefault()
    open(path)
  }
}

function close(item, event) {
  if (closingId.value) return
  const el = event?.currentTarget?.closest('.router-tag')
  closingId.value = item.id

  if (!el || prefersReducedMotion()) {
    finishClose(item)
    return
  }

  let finished = false
  function finish() {
    if (finished) return
    finished = true
    el.removeEventListener('transitionend', onTransitionEnd)
    window.clearTimeout(closeTimer)
    finishClose(item)
  }
  function onTransitionEnd(ev) {
    if (ev.propertyName === 'width') finish()
  }

  const width = el.offsetWidth
  const easing = 'cubic-bezier(.22, .8, .32, 1)'
  el.style.transition =
    `width 220ms ${easing}, padding 220ms ${easing}, opacity 220ms ease, transform 220ms ${easing}`
  el.style.width = `${width}px`
  el.style.overflow = 'hidden'
  void el.offsetWidth
  el.style.width = '0px'
  el.style.paddingLeft = '0px'
  el.style.paddingRight = '0px'
  el.style.opacity = '0'
  el.style.transform = 'translateY(-4px) scale(0.9)'

  el.addEventListener('transitionend', onTransitionEnd)
  closeTimer = window.setTimeout(finish, 400)
}

function finishClose(item) {
  const index = app.visitedRouters.findIndex((routerItem) => routerItem.id === item.id)
  const isActive = route.path === item.route
  if (index !== -1) app.removeVisitedRouter(item.id)
  closingId.value = ''
  if (isActive && app.visitedRouters.length) {
    const target = app.visitedRouters[Math.max(0, index - 1)]
    if (target) router.push(target.route)
  }
}

function updateScrollState() {
  const track = trackRef.value
  if (!track) return
  hasOverflow.value = track.scrollWidth > track.clientWidth + 1
  canScrollLeft.value = track.scrollLeft > 1
  canScrollRight.value = track.scrollLeft + track.clientWidth < track.scrollWidth - 1
}

function scroll(direction) {
  trackRef.value?.scrollBy({ left: direction * 180, behavior: 'smooth' })
}

function handleWheel(event) {
  if (!hasOverflow.value) return
  event.preventDefault()
  trackRef.value.scrollLeft += event.deltaY || event.deltaX
}

async function revealActiveTag() {
  await nextTick()
  const track = trackRef.value
  const active = track?.querySelector('.router-tag--active')
  if (track && active) {
    const behavior = prefersReducedMotion() ? 'auto' : 'smooth'
    const left = active.offsetLeft
    const right = left + active.offsetWidth
    if (left < track.scrollLeft) track.scrollTo({ left, behavior })
    else if (right > track.scrollLeft + track.clientWidth) {
      track.scrollTo({ left: right - track.clientWidth, behavior })
    }
  }
  updateScrollState()
}

function scheduleRevealActiveTag() {
  cancelAnimationFrame(revealFrame)
  revealFrame = requestAnimationFrame(revealActiveTag)
}

watch([() => route.path, () => app.visitedRouters.length], scheduleRevealActiveTag, {
  flush: 'post',
})

watch(
  () => app.visitedRouters.length,
  (value, oldValue) => {
    if (value <= oldValue) return
    const last = app.visitedRouters[value - 1]
    if (!last) return
    enteringId.value = last.id
    window.clearTimeout(enterTimer)
    enterTimer = window.setTimeout(() => {
      enteringId.value = ''
    }, 260)
  },
)

onMounted(() => {
  resizeObserver = new ResizeObserver(updateScrollState)
  if (trackRef.value) resizeObserver.observe(trackRef.value)
  scheduleRevealActiveTag()
})

onBeforeUnmount(() => {
  cancelAnimationFrame(revealFrame)
  window.clearTimeout(enterTimer)
  window.clearTimeout(closeTimer)
  resizeObserver?.disconnect()
})
</script>

<style scoped>
.router-tags-shell {
  display: flex;
  width: 100%;
  align-items: center;
  gap: 5px;
  min-width: 0;
  min-height: 26px;
  margin: 0;
  padding: 5px 24px 0;
  background: #fff;
  border-bottom: 1px solid #eceef1;
}
.router-tags {
  display: flex;
  flex: 1;
  align-items: center;
  gap: 0;
  min-width: 0;
  padding: 2px 8px 0;
}
.router-tags--scroll {
  overflow-x: auto;
  scrollbar-width: none;
}
.router-tags--scroll::-webkit-scrollbar {
  display: none;
}
.router-tags__nav {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: 0 0 24px;
  width: 24px;
  height: 26px;
  padding: 0;
  color: #737880;
  font-size: 10px;
  background: #fff;
  border: 1px solid #eceef1;
  border-radius: 4px;
  cursor: pointer;
  transition:
    color 120ms ease,
    border-color 120ms ease;
}
.router-tags__nav:hover:not(:disabled) {
  color: var(--color-primary);
  border-color: var(--color-primary-border);
}
.router-tags__nav:disabled {
  color: #c7c9cd;
  cursor: default;
}
.router-tag {
  position: relative;
  display: inline-flex;
  align-items: center;
  gap: 5px;
  flex: 0 0 auto;
  height: 26px;
  padding: 0 14px;
  color: #6f747c;
  font-size: 12px;
  font-weight: 500;
  line-height: 26px;
  background: transparent;
  border: 0;
  border-radius: 8px 8px 0 0;
  cursor: pointer;
  transform-origin: bottom center;
  transition:
    color 120ms ease,
    background-color 120ms ease,
    transform 180ms cubic-bezier(.22, .8, .32, 1);
}
.router-tag::before,
.router-tag::after {
  position: absolute;
  bottom: 0;
  width: 8px;
  height: 8px;
  background: inherit;
  content: '';
  pointer-events: none;
}
.router-tag::before {
  left: -8px;
  -webkit-mask: radial-gradient(circle at top left, transparent 8px, #000 8.5px);
  mask: radial-gradient(circle at top left, transparent 8px, #000 8.5px);
}
.router-tag::after {
  right: -8px;
  -webkit-mask: radial-gradient(circle at top right, transparent 8px, #000 8.5px);
  mask: radial-gradient(circle at top right, transparent 8px, #000 8.5px);
}
.router-tag:hover {
  color: var(--color-primary);
  background: var(--color-primary-light);
}
.router-tag:not(.router-tag--active):hover {
  z-index: 2;
  transform: scale(1.04);
}
.router-tag--closing {
  pointer-events: none;
}
.router-tag--enter {
  animation: router-tag-in 220ms cubic-bezier(.22, .8, .32, 1) both;
}
@keyframes router-tag-in {
  from {
    opacity: 0;
    transform: translateY(4px) scale(.92);
  }

  to {
    opacity: 1;
    transform: translateY(0) scale(1);
  }
}
.router-tag--active {
  color: var(--color-primary);
  font-weight: 600;
  background: var(--color-primary-light);
  box-shadow: 0 1px 0 0 var(--color-primary-light);
}
.router-tag--active:hover {
  color: var(--color-primary);
  background: var(--color-primary-light);
}
.router-tag__icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-size: 13px;
  line-height: 1;
}
.router-tag--active .router-tag__icon {
  color: var(--color-primary);
}
.router-tag__title {
  white-space: nowrap;
}
.router-tag-separator {
  position: relative;
  z-index: 1;
  width: 1px;
  height: 12px;
  flex: 0 0 1px;
  background: #e0e2e5;
  border-radius: 1px;
  transition: opacity 180ms ease;
}
.router-tag:not(.router-tag--active):hover + .router-tag-separator,
.router-tag-separator:has(+ .router-tag:not(.router-tag--active):hover) {
  opacity: 0;
}
.router-tag__close {
  display: inline-flex;
  width: 16px;
  height: 16px;
  padding: 0;
  align-items: center;
  justify-content: center;
  color: #a4a8ae;
  font-size: 9px;
  background: transparent;
  border: 0;
  border-radius: 4px;
  cursor: pointer;
  transition:
    color 120ms ease,
    background-color 120ms ease;
}
.router-tag__close:hover {
  color: var(--color-primary);
  background: rgb(0 0 0 / 4%);
}
.router-tag:focus-visible {
  outline: 2px solid var(--color-primary-border);
  outline-offset: -2px;
}
.router-tag__close:focus-visible {
  outline: 2px solid var(--color-primary-border);
  outline-offset: 1px;
}
@media (prefers-reduced-motion: reduce) {
  .router-tag,
  .router-tag-separator,
  .router-tag__close,
  .router-tags__nav {
    transition: none;
  }

  .router-tag--enter {
    animation: none;
  }

  .router-tag:not(.router-tag--active):hover {
    transform: none;
  }
}
</style>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'

const props = defineProps<{
  active: 'chat' | 'lottery' | 'profile'
}>()

const tabs = [
  { key: 'chat', label: '弹幕', to: { name: 'participant-home' } },
  { key: 'lottery', label: '抽奖', to: { name: 'participant-lottery' } },
  { key: 'profile', label: '我的', to: { name: 'participant-profile' } },
] as const

const open = ref(false)
const side = ref<'left' | 'right'>('right')
const docked = ref(false)
const menuBelow = ref(false)
const dragging = ref(false)
const fabStyle = ref<Record<string, string>>({})
const trigger = ref<HTMLButtonElement>()
let dragMoved = false
let autoDockTimer: number | undefined
let suppressClickUntil = 0
let startX = 0
let startY = 0
let startLeft = 0
let startBottom = 0

function clearAutoDock() {
  window.clearTimeout(autoDockTimer)
}

function scheduleAutoDock() {
  clearAutoDock()
  autoDockTimer = window.setTimeout(() => {
    if (!dragging.value && !open.value) docked.value = true
  }, 2000)
}

function onPointerDown(event: PointerEvent) {
  clearAutoDock()
  const el = event.currentTarget as HTMLElement
  const wrapper = (el.closest('.app-fab') as HTMLElement | null) ?? el
  const rect = wrapper.getBoundingClientRect()
  startX = event.clientX
  startY = event.clientY
  startLeft = rect.left
  startBottom = window.innerHeight - rect.bottom
  dragMoved = false
  dragging.value = true
  docked.value = false
  el.setPointerCapture?.(event.pointerId)
  window.addEventListener('pointermove', onPointerMove)
  window.addEventListener('pointerup', onPointerUp)
  window.addEventListener('pointercancel', onPointerUp)
}

function onPointerMove(event: PointerEvent) {
  const dx = event.clientX - startX
  const dy = event.clientY - startY
  if (!dragMoved && (Math.abs(dx) > 5 || Math.abs(dy) > 5)) {
    dragMoved = true
    open.value = false
  }
  if (!dragMoved) return
  const left = Math.min(Math.max(startLeft + dx, 12), window.innerWidth - 66)
  const bottom = Math.min(Math.max(startBottom - dy, 12), window.innerHeight - 66)
  fabStyle.value = { left: `${left}px`, right: 'auto', bottom: `${bottom}px` }
  side.value = left + 27 < window.innerWidth / 2 ? 'left' : 'right'
}

function onPointerUp() {
  if (!dragging.value) return
  dragging.value = false
  window.removeEventListener('pointermove', onPointerMove)
  window.removeEventListener('pointerup', onPointerUp)
  window.removeEventListener('pointercancel', onPointerUp)
  if (dragMoved) {
    const left = parseFloat(fabStyle.value.left || '0')
    side.value = left + 27 < window.innerWidth / 2 ? 'left' : 'right'
    const bottom = fabStyle.value.bottom
    fabStyle.value = bottom ? { bottom } : {}
    suppressClickUntil = Date.now() + 400
  }
  dragMoved = false
  // 松手后保持展开，静置 2 秒没有任何操作才缩回。
  scheduleAutoDock()
}

function closeMenu() {
  open.value = false
  scheduleAutoDock()
}

function toggle() {
  clearAutoDock()
  if (Date.now() < suppressClickUntil) return
  if (open.value) {
    closeMenu()
    return
  }
  const rect = trigger.value?.getBoundingClientRect()
  menuBelow.value = Boolean(rect && rect.top < 200)
  open.value = true
}

function undock() {
  clearAutoDock()
  if (Date.now() < suppressClickUntil) return
  docked.value = false
}

watch(open, (value) => {
  if (value) {
    clearAutoDock()
  } else {
    scheduleAutoDock()
  }
})

watch(
  () => props.active,
  () => {
    open.value = false
    scheduleAutoDock()
  },
)

onMounted(() => {
  scheduleAutoDock()
  // 首次挂载时把当前高度固化为像素值，后续切页不再受各页默认高度影响。
  const rect = trigger.value?.getBoundingClientRect()
  if (rect) {
    fabStyle.value = {
      ...fabStyle.value,
      bottom: `${Math.max(12, window.innerHeight - rect.bottom)}px`,
    }
  }
})

onBeforeUnmount(() => {
  clearAutoDock()
  window.removeEventListener('pointermove', onPointerMove)
  window.removeEventListener('pointerup', onPointerUp)
  window.removeEventListener('pointercancel', onPointerUp)
})
</script>

<template>
  <div
    class="app-fab"
    :class="[
      `app-fab--${side}`,
      {
        'app-fab--open': open,
        'app-fab--docked': docked,
        'app-fab--dragging': dragging,
      },
    ]"
    :style="fabStyle"
  >
    <button
      class="app-fab__handle"
      type="button"
      aria-label="展开导航"
      @pointerdown.prevent="onPointerDown"
      @click="undock"
    ></button>

    <button
      ref="trigger"
      class="app-fab__trigger"
      type="button"
      :aria-expanded="open"
      aria-label="打开导航"
      @pointerdown.prevent="onPointerDown"
      @click="toggle"
    >
      <span class="app-fab__bars"><i></i><i></i><i></i></span>
    </button>

    <Transition name="fab-menu">
      <nav
        v-if="open"
        class="app-fab__menu"
        :class="{ 'app-fab__menu--below': menuBelow }"
        aria-label="参与者端导航"
      >
        <router-link
          v-for="tab in tabs"
          :key="tab.key"
          :to="tab.to"
          class="app-fab__item"
          :class="{ 'app-fab__item--active': active === tab.key }"
          :aria-current="active === tab.key ? 'page' : undefined"
          @click="closeMenu"
        >
          <span class="app-fab__icon" :class="`app-fab__icon--${tab.key}`">
            <i></i>
          </span>
          <small>{{ tab.label }}</small>
        </router-link>
      </nav>
    </Transition>

    <button
      v-if="open"
      class="app-fab__backdrop"
      type="button"
      aria-label="关闭导航"
      @click="closeMenu"
    ></button>
  </div>
</template>

<style scoped>
.app-fab { position: fixed; z-index: 40; bottom: var(--fab-bottom, calc(20px + env(safe-area-inset-bottom))); width: 54px; height: 54px; transition: right .26s cubic-bezier(.22, .8, .32, 1), left .26s cubic-bezier(.22, .8, .32, 1); }
.app-fab--right { right: 18px; }
.app-fab--left { left: 18px; }
.app-fab--right.app-fab--docked { right: 0; }
.app-fab--left.app-fab--docked { left: 0; }
.app-fab--dragging { transition: none; }
.app-fab--dragging .app-fab__trigger { cursor: grabbing; }
.app-fab__trigger { position: relative; display: grid; width: 54px; height: 54px; padding: 0; place-items: center; color: #fff; background: linear-gradient(135deg, #ec4b44, #d73431); border: 0; border-radius: 50%; box-shadow: 0 14px 30px rgb(214 52 47 / 32%); cursor: grab; touch-action: none; transition: transform .3s cubic-bezier(.22, .8, .32, 1); }
.app-fab--docked .app-fab__trigger { pointer-events: none; }
.app-fab--docked.app-fab--right .app-fab__trigger { transform: translateX(calc(100% + 8px)); }
.app-fab--docked.app-fab--left .app-fab__trigger { transform: translateX(calc(-100% - 8px)); }
.app-fab__handle { position: absolute; top: 50%; width: 10px; height: 40px; padding: 0; opacity: 0; pointer-events: none; background: linear-gradient(180deg, #f05a51, #d73431); border: 0; cursor: pointer; transition: opacity .2s ease, transform .26s cubic-bezier(.22, .8, .32, 1); }
.app-fab__handle::before { position: absolute; top: 50%; left: 50%; width: 2px; height: 14px; background: rgb(255 255 255 / 80%); border-radius: 2px; content: ''; transform: translate(-50%, -50%); }
.app-fab--right .app-fab__handle { right: 0; border-radius: 10px 0 0 10px; transform: translate(10px, -50%); }
.app-fab--left .app-fab__handle { left: 0; border-radius: 0 10px 10px 0; transform: translate(-10px, -50%); }
.app-fab--docked .app-fab__handle { opacity: 1; pointer-events: auto; transform: translate(0, -50%); }
.app-fab__handle::after { position: absolute; top: -8px; bottom: -8px; width: 32px; content: ''; }
.app-fab--right .app-fab__handle::after { left: -32px; }
.app-fab--left .app-fab__handle::after { right: -32px; }
.app-fab__bars { position: relative; width: 20px; height: 14px; }
.app-fab__bars i { position: absolute; left: 0; width: 20px; height: 2px; background: currentColor; border-radius: 2px; transition: transform .28s cubic-bezier(.22, .8, .32, 1), opacity .2s ease, top .28s cubic-bezier(.22, .8, .32, 1); }
.app-fab__bars i:nth-child(1) { top: 0; }
.app-fab__bars i:nth-child(2) { top: 6px; }
.app-fab__bars i:nth-child(3) { top: 12px; }
.app-fab--open .app-fab__bars i:nth-child(1) { top: 6px; transform: rotate(45deg); }
.app-fab--open .app-fab__bars i:nth-child(2) { opacity: 0; }
.app-fab--open .app-fab__bars i:nth-child(3) { top: 6px; transform: rotate(-45deg); }
.app-fab__menu { position: absolute; bottom: calc(100% + 12px); display: flex; flex-direction: column; gap: 6px; padding: 8px; background: rgb(255 255 255 / 97%); border: 1px solid rgb(255 255 255 / 70%); border-radius: 20px; box-shadow: 0 16px 40px rgb(75 54 40 / 16%); }
.app-fab__menu--below { top: calc(100% + 12px); bottom: auto; }
.app-fab--right .app-fab__menu { right: 0; }
.app-fab--left .app-fab__menu { left: 0; }
.app-fab__item { display: flex; min-width: 104px; padding: 8px 14px; box-sizing: border-box; align-items: center; gap: 9px; color: #9a918a; text-decoration: none; border-radius: 13px; transition: color .2s ease, background-color .2s ease; }
.app-fab__item--active { color: #df433c; background: #fdf0ee; }
.app-fab__item:active { transform: scale(.97); }
.app-fab__item small { font-size: 12px; font-weight: 500; }
.app-fab__icon { position: relative; display: block; width: 22px; height: 20px; flex: 0 0 22px; }
.app-fab__icon i, .app-fab__icon::before, .app-fab__icon::after { position: absolute; box-sizing: border-box; content: ''; }
.app-fab__icon--chat::before { top: 2px; left: 2px; width: 18px; height: 14px; border: 1.5px solid currentColor; border-radius: 6px; }
.app-fab__icon--chat::after { bottom: 1px; left: 6px; width: 6px; height: 6px; border-bottom: 1.5px solid currentColor; transform: rotate(-35deg); }
.app-fab__icon--chat i { top: 8px; left: 7px; width: 2px; height: 2px; background: currentColor; border-radius: 50%; box-shadow: 4px 0 currentColor, 8px 0 currentColor; }
.app-fab__icon--lottery::before { inset: 3px 2px 2px; border: 1.5px solid currentColor; border-radius: 4px; }
.app-fab__icon--lottery::after { top: 0; left: 10px; width: 2px; height: 20px; background: currentColor; }
.app-fab__icon--lottery i { top: 5px; left: 5px; width: 5px; height: 5px; border: 1.5px solid currentColor; border-radius: 50%; }
.app-fab__icon--profile::before { top: 1px; left: 7px; width: 8px; height: 8px; border: 1.5px solid currentColor; border-radius: 50%; }
.app-fab__icon--profile::after { right: 3px; bottom: 1px; left: 3px; height: 9px; border: 1.5px solid currentColor; border-radius: 9px 9px 4px 4px; }
.app-fab__backdrop { position: fixed; z-index: -1; inset: 0; padding: 0; background: rgb(20 12 9 / 12%); border: 0; }
.fab-menu-enter-active,
.fab-menu-leave-active { transition: opacity .22s ease, transform .26s cubic-bezier(.22, .8, .32, 1); }
.fab-menu-enter-from,
.fab-menu-leave-to { opacity: 0; transform: translateY(10px) scale(.94); }
</style>

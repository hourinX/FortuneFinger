<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import AppTabBar from '@/components/app-tabbar/index.vue'

const route = useRoute()
const active = computed<'chat' | 'lottery' | 'profile'>(() => {
  if (route.name === 'participant-lottery') return 'lottery'
  if (route.name === 'participant-profile') return 'profile'
  return 'chat'
})
const showTabBar = computed(() => (
  ['participant-home', 'participant-lottery', 'participant-profile'].includes(String(route.name))
))
const fabBottom = computed(() => (
  route.name === 'participant-home'
    ? 'calc(92px + env(safe-area-inset-bottom))'
    : 'calc(20px + env(safe-area-inset-bottom))'
))
</script>

<template>
  <router-view />
  <AppTabBar
    v-if="showTabBar"
    :active="active"
    :style="{ '--fab-bottom': fabBottom }"
  />
</template>

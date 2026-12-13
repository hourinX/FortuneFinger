<template>
  <a-layout class="admin-layout">
    <AppSider />
    <a-layout class="admin-main">
      <div class="admin-topbar">
        <AppHeader />
        <AppRouterTags />
      </div>
      <a-layout-content class="admin-content">
        <router-view v-slot="{ Component, route }">
          <keep-alive>
            <component :is="Component" v-if="route.meta.keepAlive" :key="route.name" />
          </keep-alive>
          <component :is="Component" v-if="!route.meta.keepAlive" :key="route.fullPath" />
        </router-view>
      </a-layout-content>
    </a-layout>
  </a-layout>
</template>

<script setup>
import AppHeader from './components/AppHeader.vue'
import AppRouterTags from './components/AppRouterTags.vue'
import AppSider from './components/AppSider.vue'
</script>

<style scoped>
.admin-layout {
  width: 100%;
  height: 100vh;
  max-width: 100%;
  min-height: 0;
  overflow: hidden;
}
.admin-main {
  width: 0;
  height: 100vh;
  min-width: 0;
  min-height: 0;
  flex: 1 1 0;
  overflow-x: hidden;
  overflow-y: auto;
}
.admin-topbar {
  position: sticky;
  z-index: 30;
  top: 0;
  display: flex;
  flex-direction: column;
  padding-bottom: 8px;
  background: var(--color-bg);
}
.admin-content {
  width: auto;
  max-width: calc(100% - 16px);
  min-width: 0;
  min-height: calc(100vh - 120px);
  flex: 0 0 auto;
  margin: 0 8px 8px;
  padding: 24px;
  overflow: visible;
  background: #fff;
  border-radius: 0;
}
</style>

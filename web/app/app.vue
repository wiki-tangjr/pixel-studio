<template>
  <div>
    <NuxtRouteAnnouncer />
    <NuxtPage />
    <AppFeedback />
    <!-- 落地页的主题切换已放进顶部导航，这里隐藏悬浮按钮避免重复 -->
    <AppThemeToggle v-if="route.path !== '/'" />
  </div>
</template>

<script setup lang="ts">
const route = useRoute()
const { initTheme } = useThemeMode()
const { initSegmentedMotion } = useSegmentedMotion()

onMounted(() => {
  initTheme()
  initSegmentedMotion()
})
</script>

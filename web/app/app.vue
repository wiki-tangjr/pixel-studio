<template>
  <div>
    <NuxtRouteAnnouncer />
    <!-- 路由/数据加载顶部进度条（品牌色，无障碍降级由全局 reduced-motion 接管） -->
    <!-- 加载条用金棕 accent：全站露出频率最高的品牌线（原 fallback #6366f1 靛蓝出离色系） -->
    <NuxtLoadingIndicator :height="3" :throttle="100" :duration="reduceMotion ? 120 : 700" color="var(--ds-accent, #96660F)" />
    <NuxtLayout>
      <NuxtPage />
    </NuxtLayout>
    <AppFeedback />
    <!-- 落地页/市场页的主题切换已放进各自顶栏，这里隐藏悬浮按钮避免重复 -->
    <AppThemeToggle v-if="route.path !== '/' && !route.path.startsWith('/market')" />
  </div>
</template>

<script setup lang="ts">
const route = useRoute()
const { initTheme } = useThemeMode()
const { initSegmentedMotion } = useSegmentedMotion()

const reduceMotion = ref(false)

onMounted(() => {
  reduceMotion.value = window.matchMedia?.('(prefers-reduced-motion: reduce)')?.matches ?? false
  initTheme()
  initSegmentedMotion()
})
</script>

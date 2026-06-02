<template>
  <div>
    <NuxtRouteAnnouncer />
    <NuxtPage />
    <AppFeedback />
    <AppThemeToggle />
  </div>
</template>

<script setup lang="ts">
const { initTheme } = useThemeMode()
const { initSegmentedMotion } = useSegmentedMotion()

onMounted(() => {
  initTheme()
  initSegmentedMotion()
})
</script>

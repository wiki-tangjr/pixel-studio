<template>
  <AppAdminShell :subtitle="shellSubtitle">
    <slot />
  </AppAdminShell>
</template>

<script setup lang="ts">
// 后台常驻框架：侧栏在路由切换间持久存活，仅替换 <slot/> 主体。
const route = useRoute()
const override = useState<string>('shell:subtitle', () => '')
const shellSubtitle = computed(() => (route.meta.subtitle as string) || override.value || '总管理后台')
</script>

<template>
  <AppAgentShell :subtitle="shellSubtitle">
    <slot />
  </AppAgentShell>
</template>

<script setup lang="ts">
// 代理商端常驻框架：侧栏在路由切换间持久存活，仅替换 <slot/> 主体。
const route = useRoute()
const override = useState<string>('shell:subtitle', () => '')
const shellSubtitle = computed(() => (route.meta.subtitle as string) || override.value || '代理商后台')
</script>

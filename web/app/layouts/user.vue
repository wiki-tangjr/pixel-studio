<template>
  <AppUserShell :subtitle="shellSubtitle">
    <slot />
  </AppUserShell>
</template>

<script setup lang="ts">
// 用户端常驻框架：侧栏在路由切换间持久存活，仅替换 <slot/> 主体，避免逐页销毁重建。
// 副标题：优先用页面 definePageMeta({ subtitle }) 的静态值；动态页可用 useState('shell:subtitle') 覆盖。
const route = useRoute()
const override = useState<string>('shell:subtitle', () => '')
const shellSubtitle = computed(() => (route.meta.subtitle as string) || override.value || '用户中心')
</script>

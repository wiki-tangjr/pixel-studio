<script setup lang="ts">
// /market 统一重定向到 /market/[kind]：与品类 tab 共用同一组件实例（复用、无重建闪）。
// 兼容旧链接 /market?kind=tools → /market/tools；无参数则默认 agents。
const route = useRoute()
const KINDS = ['agents', 'models', 'prompts', 'skills', 'templates', 'tools']
const raw = route.query.kind
const kind = typeof raw === 'string' && KINDS.includes(raw) ? raw : 'agents'
await navigateTo(`/market/${kind}`, { redirectCode: 302, replace: true })
</script>

<template>
  <div />
</template>

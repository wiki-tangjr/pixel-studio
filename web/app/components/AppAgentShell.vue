<template>
  <PixelShell
    :logo="logo"
    :nav-items="agentNavItems"
    :note="agentShellNote"
    brand-to="/agent"
    :subtitle="subtitle"
    :title="title"
    variant="agent"
  >
    <slot />
  </PixelShell>
</template>

<script setup lang="ts">
import { agentNavItems, agentShellNote } from '../utils/pixelNav'

withDefaults(defineProps<{
  title?: string
  subtitle?: string
  logo?: string
}>(), {
  title: '像素工坊',
  subtitle: '代理商后台',
  logo: '/brand/pixel-workshop-logo.svg'
})
</script>

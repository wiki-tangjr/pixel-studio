<template>
  <PixelShell
    :logo="logo"
    :nav-items="userNavItems"
    :note="userShellNote"
    brand-to="/workspace"
    :subtitle="subtitle"
    :title="title"
    variant="user"
  >
    <slot />
  </PixelShell>
</template>

<script setup lang="ts">
import { userNavItems, userShellNote } from '../utils/pixelNav'

withDefaults(defineProps<{
  title?: string
  subtitle?: string
  logo?: string
}>(), {
  title: '像素工坊',
  subtitle: '用户中心',
  logo: '/brand/pixel-workshop-logo.svg'
})
</script>

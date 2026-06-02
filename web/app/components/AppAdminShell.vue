<template>
  <PixelShell
    :logo="logo"
    :nav-items="adminNavItems"
    :note="adminShellNote"
    brand-to="/admin"
    :subtitle="subtitle"
    :title="title"
    variant="admin"
  >
    <slot />
  </PixelShell>
</template>

<script setup lang="ts">
import { adminNavItems, adminShellNote } from '../utils/pixelNav'

withDefaults(defineProps<{
  title?: string
  subtitle?: string
  logo?: string
}>(), {
  title: '像素工坊',
  subtitle: '总管理后台',
  logo: '/brand/pixel-workshop-logo.svg'
})
</script>

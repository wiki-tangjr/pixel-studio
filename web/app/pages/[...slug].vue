<template>
  <div class="fx min-h-screen bg-background flex items-center justify-center p-8">
    <div class="text-center max-w-md">
      <div class="w-20 h-20 rounded-2xl bg-muted flex items-center justify-center mx-auto mb-6">
        <Home class="w-10 h-10 text-muted-foreground" />
      </div>
      <div class="text-6xl font-bold text-stone-200 dark:text-stone-800 mb-4 select-none">404</div>
      <h1 class="text-xl font-semibold text-foreground mb-3">页面不存在</h1>
      <p class="text-sm text-muted-foreground leading-relaxed mb-8">你访问的页面已被移除或地址有误，请检查链接是否正确。</p>
      <div class="flex flex-col sm:flex-row gap-3 justify-center">
        <NuxtLink to="/" class="nf-primary flex items-center justify-center gap-2 px-6 py-2.5 rounded-lg font-medium text-sm">
          <Home class="w-4 h-4" />回到首页
        </NuxtLink>
        <NuxtLink to="/workspace" class="flex items-center justify-center gap-2 border border-border text-foreground hover:bg-muted px-6 py-2.5 rounded-lg text-sm transition-colors">
          <WandSparkles class="w-4 h-4" />进入工作台
        </NuxtLink>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { Home, WandSparkles } from 'lucide-vue-next'

setResponseStatus(404)
useHead({ title: '404 · 页面不存在' })
</script>

<style scoped>
.nf-primary {
  background: var(--ds-primary);
  color: var(--ds-primary-text);
  transition: background-color var(--ds-motion) var(--ds-ease);
}
.nf-primary:hover { background: var(--ds-primary-hover); }
</style>

<template>
  <div class="fx min-h-screen bg-background flex items-center justify-center p-8">
    <div class="text-center max-w-md">
      <div class="w-20 h-20 rounded-2xl bg-muted flex items-center justify-center mx-auto mb-6">
        <component :is="cfg.icon" class="w-10 h-10 text-muted-foreground" />
      </div>
      <div class="text-6xl font-bold text-stone-200 dark:text-stone-800 mb-4 select-none">{{ cfg.code }}</div>
      <h1 class="text-xl font-semibold text-foreground mb-3">{{ cfg.title }}</h1>
      <p class="text-sm text-muted-foreground leading-relaxed mb-8">{{ cfg.desc }}</p>
      <div class="flex flex-col sm:flex-row gap-3 justify-center">
        <button
          type="button"
          class="err-primary flex items-center justify-center gap-2 bg-gold-600 hover:bg-gold-500 text-white px-6 py-2.5 rounded-lg font-medium text-sm transition-colors"
          @click="cfg.primary.action"
        >
          <component :is="cfg.primary.icon" class="w-4 h-4" />
          {{ cfg.primary.label }}
        </button>
        <button
          type="button"
          class="flex items-center justify-center gap-2 border border-border text-foreground hover:bg-muted px-6 py-2.5 rounded-lg text-sm transition-colors"
          @click="cfg.secondary.action"
        >
          <ArrowLeft class="w-4 h-4" />
          {{ cfg.secondary.label }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { Home, RefreshCw, ArrowLeft, Lock, Wifi, Server, WandSparkles } from 'lucide-vue-next'

const props = defineProps<{
  error: { statusCode?: number; statusMessage?: string; message?: string }
}>()

const reload = () => { if (process.client) window.location.reload() }
const home = () => clearError({ redirect: '/' })
const workspace = () => clearError({ redirect: '/workspace' })
const back = () => { if (process.client && window.history.length > 1) { window.history.back() } else home() }

const cfg = computed(() => {
  const code = props.error?.statusCode || 500
  if (code === 404) {
    return { code: '404', title: '页面不存在', desc: '你访问的页面已被移除或地址有误，请检查链接是否正确。', icon: Home,
      primary: { label: '回到首页', icon: Home, action: home }, secondary: { label: '返回上一页', action: back } }
  }
  if (code === 403) {
    return { code: '403', title: '无权限访问', desc: '你没有权限访问此页面，请联系管理员获取权限。', icon: Lock,
      primary: { label: '回到工作台', icon: WandSparkles, action: workspace }, secondary: { label: '返回首页', action: home } }
  }
  if (code === 503) {
    return { code: '503', title: '网络连接异常', desc: '无法连接到服务器，请检查你的网络连接后重试。', icon: Wifi,
      primary: { label: '重新连接', icon: RefreshCw, action: reload }, secondary: { label: '返回首页', action: home } }
  }
  return { code: String(code), title: '服务器错误', desc: '服务器出现了一些问题，我们正在紧急修复中，请稍后再试。', icon: Server,
    primary: { label: '刷新页面', icon: RefreshCw, action: reload }, secondary: { label: '返回首页', action: home } }
})

useHead({ title: () => `${cfg.value.code} · ${cfg.value.title}` })
</script>

<style scoped>
.err-primary { transition: transform 0.15s ease, box-shadow 0.15s ease, background-color 0.2s ease; }
.err-primary:hover { transform: scale(1.02); box-shadow: 0 6px 24px rgba(176, 122, 30, 0.35); }
.err-primary:active { transform: scale(0.98); }
</style>

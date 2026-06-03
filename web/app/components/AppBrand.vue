<template>
  <span class="app-brand" :class="rootClass">
    <NuxtLink v-if="to" :to="to" class="app-brand__logo" :aria-label="name">
      <img src="/brand/pixel-workshop-logo.svg" alt="" />
    </NuxtLink>
    <span v-else class="app-brand__logo"><img src="/brand/pixel-workshop-logo.svg" alt="" /></span>
    <span class="app-brand__text">
      <span class="app-brand__name" style="letter-spacing: 1.4px !important">{{ name }}</span>
      <small v-if="subtitle">AI Commercial Creative Studio</small>
    </span>
  </span>
</template>

<script setup lang="ts">
// 全站统一品牌锁版：圆形描边花结 logo + 品牌名 + 英文副标题（同顶部导航）。
// - 品牌名用 <span>（非 <strong>），避开 legacy `strong{...}` 全局规则（字距被重置、深色被强制）。
// - 文字为纯可选中文本；仅 logo 作为可点链接（若传 to），符合「文字可复制、不是按钮」。
const props = withDefaults(
  defineProps<{
    name?: string
    subtitle?: boolean
    dark?: boolean
    to?: string
    size?: 'sm' | 'md'
  }>(),
  { name: '像素工坊', subtitle: true, dark: false, size: 'md' }
)

const rootClass = computed(() => [`app-brand--${props.size}`, { 'app-brand--dark': props.dark }])
</script>

<style scoped>
.app-brand {
  display: inline-flex;
  align-items: center;
  gap: 11px;
}
.app-brand__logo {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: 0 0 auto;
  width: 42px;
  height: 42px;
  border: 1px solid var(--ds-border);
  border-radius: 999px;
  background: color-mix(in srgb, var(--ds-surface) 86%, var(--ds-bg) 14%);
  box-shadow: 0 8px 18px rgba(22, 18, 12, 0.05);
  text-decoration: none;
  transition: border-color 160ms ease, transform 160ms ease;
}
.app-brand__logo img {
  width: 29px;
  height: 29px;
}
a.app-brand__logo:hover {
  border-color: color-mix(in srgb, var(--ds-accent) 34%, var(--ds-border));
  transform: translateY(-1px);
}
.app-brand__text {
  display: flex;
  flex-direction: column;
  min-width: 0;
  cursor: text;
  user-select: text;
}
.app-brand__name {
  color: var(--ds-heading);
  font-size: 16px;
  font-weight: 700;
  letter-spacing: 1.4px;
  line-height: 1;
}
.app-brand__text small {
  margin-top: 3px;
  color: var(--ds-muted);
  font-size: 11px;
  line-height: 1.1;
}

/* 深色面板（登录/注册左栏等硬编码深底）：白字 + 固定浅色 logo 圆底，确保花结可见 */
.app-brand--dark .app-brand__logo {
  background: rgba(255, 255, 255, 0.94);
  border-color: rgba(255, 255, 255, 0.18);
  box-shadow: none;
}
.app-brand--dark .app-brand__name {
  color: #fff;
}
.app-brand--dark .app-brand__text small {
  color: rgba(255, 255, 255, 0.55);
}

/* 紧凑尺寸 */
.app-brand--sm .app-brand__logo {
  width: 34px;
  height: 34px;
}
.app-brand--sm .app-brand__logo img {
  width: 23px;
  height: 23px;
}
.app-brand--sm .app-brand__name {
  font-size: 15px;
}
</style>

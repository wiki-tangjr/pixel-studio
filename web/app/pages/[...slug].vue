<template>
  <main class="not-found-page">
    <section class="not-found-card">
      <span class="not-found-icon" aria-hidden="true">
        <SearchX :size="24" :stroke-width="2" />
      </span>
      <div>
        <p class="px-eyebrow">PAGE NOT FOUND</p>
        <h1>页面走丢了</h1>
        <p>这个地址没有对应页面，回到首页或工作台继续使用。</p>
      </div>
      <div class="not-found-actions">
        <NuxtLink class="px-btn" to="/">
          <Home :size="16" :stroke-width="2" />
          返回首页
        </NuxtLink>
        <NuxtLink class="px-btn-ghost" to="/workspace">
          <WandSparkles :size="16" :stroke-width="2" />
          进入工作台
        </NuxtLink>
      </div>
    </section>
  </main>
</template>

<script setup lang="ts">
import { Home, SearchX, WandSparkles } from 'lucide-vue-next'

setResponseStatus(404)
useHead({
  title: '页面走丢了'
})
</script>

<style scoped>
.not-found-page {
  min-height: 100vh;
  display: grid;
  place-items: center;
  padding: 24px;
  background:
    radial-gradient(circle at 18% 0%, var(--ds-bg-glow), transparent 30%),
    linear-gradient(180deg, var(--ds-bg), var(--ds-bg-soft));
}

.not-found-card {
  width: min(560px, 100%);
  display: grid;
  grid-template-columns: 48px minmax(0, 1fr);
  gap: 16px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-xl);
  padding: 30px;
  background: var(--ds-surface);
  color: var(--ds-text);
  box-shadow: var(--ds-shadow);
}

.not-found-icon {
  width: 48px;
  height: 48px;
  display: inline-grid;
  place-items: center;
  border: 1px solid var(--ds-border);
  border-radius: 14px;
  background: var(--ds-info-soft);
  color: var(--ds-accent);
}

.not-found-card h1 {
  margin: 0;
  color: var(--ds-heading);
  font-size: clamp(34px, 5vw, 52px);
  line-height: 1.08;
}

.not-found-card p:not(.px-eyebrow) {
  margin: 0;
  color: var(--ds-muted);
  line-height: 1.75;
}

.not-found-actions {
  grid-column: 1 / -1;
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}

@media (max-width: 640px) {
  .not-found-card {
    grid-template-columns: 1fr;
  }
}
</style>

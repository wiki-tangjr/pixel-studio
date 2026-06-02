<template>
  <main class="error-shell">
    <section class="error-card">
      <span class="error-icon" aria-hidden="true">
        <component :is="statusCode === 404 ? SearchX : CircleAlert" :size="24" :stroke-width="2" />
      </span>
      <div>
        <p class="px-eyebrow">{{ statusCode === 404 ? 'PAGE NOT FOUND' : 'ERROR' }}</p>
        <h1>{{ statusCode === 404 ? '页面走丢了' : '页面暂时不可用' }}</h1>
        <p class="error-copy">
          {{ statusCode === 404 ? '这个地址没有对应页面，回到首页或工作台继续使用。' : '请稍后重试，或回到首页重新进入。' }}
        </p>
      </div>
      <div class="error-actions">
        <button class="px-btn" type="button" @click="goHome">
          <Home :size="16" :stroke-width="2" />
          返回首页
        </button>
        <button class="px-btn-ghost" type="button" @click="goWorkspace">
          <WandSparkles :size="16" :stroke-width="2" />
          进入工作台
        </button>
      </div>
    </section>
  </main>
</template>

<script setup lang="ts">
import { CircleAlert, Home, SearchX, WandSparkles } from 'lucide-vue-next'

const props = defineProps<{
  error: {
    statusCode?: number
    statusMessage?: string
    message?: string
  }
}>()

const statusCode = computed(() => props.error?.statusCode || 500)

function goHome() {
  clearError({ redirect: '/' })
}

function goWorkspace() {
  clearError({ redirect: '/workspace' })
}
</script>

<style scoped>
.error-shell {
  min-height: 100vh;
  display: grid;
  place-items: center;
  padding: 24px;
  background:
    radial-gradient(circle at 18% 0%, var(--ds-bg-glow), transparent 30%),
    linear-gradient(180deg, var(--ds-bg), var(--ds-bg-soft));
}

.error-card {
  width: min(560px, 100%);
  display: grid;
  grid-template-columns: 48px minmax(0, 1fr);
  gap: 16px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-xl);
  padding: 30px;
  background: var(--ds-surface);
  color: var(--ds-text);
  box-shadow: var(--ds-shadow-lg);
  text-align: left;
}

.error-icon {
  width: 48px;
  height: 48px;
  display: inline-grid;
  place-items: center;
  border: 1px solid var(--ds-border);
  border-radius: 14px;
  background: var(--ds-info-soft);
  color: var(--ds-accent);
}

.error-card h1 {
  margin: 0;
  color: var(--ds-heading);
  font-size: clamp(34px, 8vw, 52px);
  line-height: 1.08;
}

.error-copy {
  margin: 12px 0 0;
  color: var(--ds-muted);
  line-height: 1.75;
}

.error-actions {
  grid-column: 1 / -1;
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}

@media (max-width: 640px) {
  .error-card {
    grid-template-columns: 1fr;
    padding: 24px;
  }

  .error-actions {
    display: grid;
  }
}
</style>

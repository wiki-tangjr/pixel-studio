<template>
  <AppAdminShell>
    <section class="px-page-head">
      <div>
        <p class="px-eyebrow">SETUP WIZARD</p>
        <h1>初始化向导</h1>
        <p>按顺序完成基础运营配置，适合第一次交付测试前检查。</p>
      </div>
      <div class="px-actions">
        <button class="px-btn-ghost" :disabled="loading" @click="loadWizard">{{ loading ? '刷新中' : '刷新' }}</button>
        <NuxtLink class="px-btn-secondary" to="/admin/launch-readiness">上线体检</NuxtLink>
      </div>
    </section>

    <section class="wizard-hero px-dark-card">
      <div>
        <p class="px-eyebrow">PROGRESS</p>
        <h2>{{ wizard.completed || 0 }} / {{ wizard.total || 0 }}</h2>
        <p>完成度 {{ wizard.progress || 0 }}%。草稿必须发布后才会影响前台。</p>
      </div>
      <div class="progress-ring" :style="{ '--progress': `${wizard.progress || 0}%` }">
        <strong>{{ wizard.progress || 0 }}%</strong>
      </div>
    </section>

    <section v-if="loading" class="px-card">
      <p class="px-eyebrow">LOADING</p>
      <h2>正在读取向导</h2>
      <p class="px-muted">请稍候。</p>
    </section>

    <section v-else class="wizard-grid">
      <article v-for="step in wizard.steps" :key="step.key" class="wizard-card" :class="step.status">
        <div class="status-dot">{{ step.status === 'done' ? '✓' : '!' }}</div>
        <div>
          <p class="px-eyebrow">{{ step.required ? 'REQUIRED' : 'OPTIONAL' }}</p>
          <h2>{{ step.title }}</h2>
          <p>{{ step.description }}</p>
        </div>
        <NuxtLink class="px-btn-ghost" :to="step.link">{{ step.status === 'done' ? '查看' : '去配置' }}</NuxtLink>
      </article>
    </section>

    <section class="px-card action-panel">
      <div>
        <p class="px-eyebrow">NEXT</p>
        <h2>{{ nextStep?.title || '基础配置已完成' }}</h2>
        <p class="px-muted">{{ nextStep?.description || '可以进入上线体检，查看真实服务接入前的问题。' }}</p>
      </div>
      <NuxtLink class="px-btn" :to="nextStep?.link || '/admin/launch-readiness'">
        {{ nextStep ? '继续配置' : '开始体检' }}
      </NuxtLink>
    </section>
  </AppAdminShell>
</template>

<script setup lang="ts">
definePageMeta({
  middleware: ['admin']
})

const { apiFetch } = useApiClient()
const wizard = ref<any>({ completed: 0, total: 0, progress: 0, steps: [] })
const loading = ref(true)

const nextStep = computed(() => (wizard.value.steps || []).find((step: any) => step.status !== 'done' && step.required))

onMounted(loadWizard)

async function loadWizard() {
  loading.value = true
  try {
    const response = await apiFetch<any>('/api/admin/onboarding')
    wizard.value = response.data || wizard.value
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.wizard-hero {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 180px;
  gap: 24px;
  align-items: center;
}

.wizard-hero h2 {
  font-size: clamp(44px, 6vw, 82px);
}

.progress-ring {
  width: 164px;
  aspect-ratio: 1;
  border-radius: var(--ds-radius-card);
  display: grid;
  place-items: center;
  background:
    radial-gradient(circle, #1c1a17 58%, transparent 59%),
    conic-gradient(var(--ds-accent) var(--progress), color-mix(in srgb, var(--ds-accent) 18%, transparent) 0);
}

.progress-ring strong {
  color: #f4efe6;
  font-size: 30px;
  font-variant-numeric: tabular-nums;
}

.wizard-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
}

.wizard-card {
  min-height: 176px;
  display: grid;
  grid-template-columns: 42px minmax(0, 1fr) auto;
  gap: 16px;
  align-items: start;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  padding: 22px;
  background: var(--ds-surface);
  box-shadow: var(--ds-shadow);
}

.wizard-card.pending {
  border-color: color-mix(in srgb, var(--ds-accent) 28%, var(--ds-border));
  background: var(--ds-surface);
}

.status-dot {
  width: 38px;
  height: 38px;
  display: grid;
  place-items: center;
  border-radius: var(--ds-radius-control);
  background: var(--ds-surface-2);
  color: var(--ds-heading);
  font-weight: 950;
}

.wizard-card.done .status-dot {
  background: var(--ds-success-soft);
  color: var(--ds-success);
}

.wizard-card.pending .status-dot {
  background: var(--ds-accent-soft);
  color: var(--ds-accent-strong);
}

.wizard-card h2,
.action-panel h2 {
  margin: 0;
  color: var(--ds-heading);
}

.wizard-card p:not(.px-eyebrow) {
  color: var(--ds-muted);
  line-height: 1.7;
}

.action-panel {
  display: flex;
  justify-content: space-between;
  gap: 18px;
  align-items: center;
}

@media (max-width: 980px) {
  .wizard-hero,
  .wizard-grid,
  .wizard-card {
    grid-template-columns: 1fr;
  }

  .progress-ring {
    width: 132px;
  }

  .action-panel {
    display: grid;
  }
}
</style>

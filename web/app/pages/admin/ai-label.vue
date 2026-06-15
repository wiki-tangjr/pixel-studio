<template>
    <AppTopbar
      eyebrow="后台配置"
      title="AI 标识策略"
      subtitle="按游客、免费用户、付费用户分别控制显式标识、隐式标识和下载策略。"
    >
      <NuxtLink class="nav-btn" to="/admin">配置中心</NuxtLink>
      <NuxtLink class="nav-btn" to="/admin/site-settings">站点设置</NuxtLink>
      <button class="save-btn" :disabled="saving" @click="save">
        {{ saving ? '保存中' : '保存策略' }}
      </button>
    </AppTopbar>

    <section class="panel switch-panel">
      <label><input v-model="form.enabled" type="checkbox" /> 启用 AI 标识策略</label>
    </section>

    <section class="rule-grid">
      <article class="panel" v-for="rule in rules" :key="rule.key">
        <p class="panel-title">{{ rule.label }}</p>
        <div class="toggle-stack">
          <label><input v-model="form[rule.key].visible_label_enabled" type="checkbox" /> 显式标识</label>
          <label><input v-model="form[rule.key].metadata_label_enabled" type="checkbox" /> 隐式元数据标识</label>
          <label><input v-model="form[rule.key].download_clean_allowed" type="checkbox" /> 允许无显式标识下载</label>
        </div>
      </article>
    </section>

    <section class="panel status-panel">
      <p class="panel-title">策略状态</p>
      <p class="status-copy">{{ statusText }}</p>
    </section>
</template>

<script setup lang="ts">
definePageMeta({
  layout: 'admin',
  middleware: ['admin'],
  subtitle: '按游客、免费用户、付费用户分别控制显式标识、隐式标识和下载策略。'
})

import { useApiClient } from '../../composables/useApiClient'

const { apiFetch } = useApiClient()
const { notifySuccess } = useAppFeedback()

const rules = [
  { key: 'guest_rule', label: '游客策略' },
  { key: 'free_user_rule', label: '免费用户策略' },
  { key: 'paid_user_rule', label: '付费用户策略' }
]

const form = reactive<any>({
  enabled: true,
  guest_rule: {
    visible_label_enabled: true,
    metadata_label_enabled: true,
    download_clean_allowed: false
  },
  free_user_rule: {
    visible_label_enabled: true,
    metadata_label_enabled: true,
    download_clean_allowed: false
  },
  paid_user_rule: {
    visible_label_enabled: false,
    metadata_label_enabled: true,
    download_clean_allowed: true
  }
})

const statusText = ref('可分别控制游客、免费用户和付费用户的水印、元数据标识和无水印下载权限。')
const saving = ref(false)

onMounted(loadSettings)

async function loadSettings() {
  const response = await apiFetch<any>('/api/admin/settings/ai-label')
  if (!response.data) return
  Object.assign(form, JSON.parse(JSON.stringify(response.data)))
}

async function save() {
  saving.value = true
  try {
    const response = await apiFetch<any>('/api/admin/settings/ai-label', {
      method: 'PUT',
      headers: {
        'Content-Type': 'application/json'
      },
      body: form
    })

    statusText.value = response.data?.enabled ? 'AI 标识策略已保存并启用。' : 'AI 标识策略已保存，当前为关闭状态。'
    notifySuccess('AI 标识策略已保存')
    await loadSettings()
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
.admin-shell {
  min-height: 100vh;
  padding: 24px;
  background: var(--ds-bg);
  display: grid;
  gap: 16px;
}

.panel {
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  background: var(--ds-surface);
  box-shadow: var(--ds-shadow);
  padding: 18px;
}

.switch-panel {
  color: var(--ds-text);
}

.rule-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 14px;
}

.toggle-stack {
  display: grid;
  gap: 10px;
  color: var(--ds-text);
}

.switch-panel label,
.toggle-stack label {
  min-height: 38px;
  display: inline-flex;
  align-items: center;
  gap: 9px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  padding: 0 11px;
  background: var(--ds-surface-2);
  font-size: 13px;
  font-weight: 720;
}

input[type="checkbox"] {
  accent-color: var(--ds-accent);
}

.save-btn,
.nav-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 38px;
  border-radius: var(--ds-radius-control);
  padding: 0 14px;
  border: 1px solid transparent;
  text-decoration: none;
  font-weight: 760;
}

.save-btn {
  background: var(--ds-primary);
  color: var(--ds-primary-text);
  cursor: pointer;
}

.nav-btn {
  border-color: var(--ds-border);
  background: var(--ds-surface-2);
  color: var(--ds-heading);
}

.panel-title {
  margin: 0 0 12px;
  color: var(--ds-heading);
  font-size: 15px;
  font-weight: 820;
}

.status-copy {
  margin: 0;
  color: var(--ds-muted);
  line-height: 1.8;
}

@media (max-width: 1100px) {
  .rule-grid {
    grid-template-columns: 1fr;
  }
}
</style>

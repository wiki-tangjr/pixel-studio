<template>
  <AppAgentShell subtitle="代理设置">
    <section class="px-page-head">
      <div>
        <h1>品牌、域名与定价</h1>
        <p>配置代理品牌、白标域名和零售价策略。敏感权限仍由总后台控制。</p>
      </div>
      <div class="px-actions">
        <NuxtLink class="px-btn-ghost" to="/agent">代理首页</NuxtLink>
        <button class="px-btn" :disabled="saving" @click="saveProfile">
          {{ saving ? '保存中' : '保存设置' }}
        </button>
      </div>
    </section>

    <section class="px-split">
      <article class="px-card">
        <div class="px-section-head">
          <div>
            <p class="px-eyebrow">BRAND PROFILE</p>
            <h2>代理资料</h2>
          </div>
          <span class="px-status" :class="policy.whitelabel_enabled ? 'ok' : 'warn'">白标 {{ policy.whitelabel_enabled ? '允许' : '关闭' }}</span>
        </div>
        <div class="px-form-stack">
          <label class="px-label">品牌名称 <input v-model="form.brand_name" class="px-field" /></label>
          <label class="px-label">子域名 <input v-model="form.subdomain" class="px-field" /></label>
          <label class="px-label">自定义域名 <input v-model="form.custom_domain" class="px-field" placeholder="例如 img.example.com" /></label>
          <label class="px-switch-line"><input v-model="form.whitelabel_enabled" type="checkbox" /> 隐藏主品牌</label>
          <label class="px-label">零售加价比例
            <input v-model.number="form.retail_markup_rate" class="px-field" max="1" min="0" step="0.01" type="number" placeholder="0 - 1，例如 0.2 表示加价 20%" />
            <small class="px-field-hint">取值 0 - 1，当前约 {{ markupPercent }}</small>
          </label>
          <p class="px-muted">{{ statusText }}</p>
        </div>
      </article>

      <article class="px-card">
        <div class="px-section-head">
          <div>
            <p class="px-eyebrow">DOMAIN</p>
            <h2>域名绑定</h2>
          </div>
          <button class="px-btn-secondary" :disabled="submittingDomain" @click="addDomain">
            {{ submittingDomain ? '提交中' : '提交域名' }}
          </button>
        </div>
        <div class="px-form-stack">
          <input v-model="domainForm.domain" class="px-field" placeholder="img.example.com" />
          <select v-model="domainForm.type" class="px-select">
            <option value="custom">自定义域名</option>
            <option value="subdomain">平台子域名</option>
          </select>
        </div>
        <div class="domain-list">
          <article v-for="domain in domains" :key="domain.id" class="px-data-row domain-row">
            <strong>{{ domain.domain }}</strong>
            <span>{{ domain.type }}</span>
            <span class="px-status" :class="domain.status === 'verified' ? 'ok' : 'warn'">{{ domain.status }}</span>
          </article>
        </div>
      </article>
    </section>
  </AppAgentShell>
</template>

<script setup lang="ts">
definePageMeta({ middleware: ['auth'] })

const { apiFetch } = useApiClient()
const { notifySuccess, notifyWarning } = useAppFeedback()
const policy = ref<any>({})
const domains = ref<any[]>([])
const statusText = ref('保存后会同步代理资料。')
const saving = ref(false)
const submittingDomain = ref(false)

const form = reactive({
  brand_name: '',
  subdomain: '',
  custom_domain: '',
  whitelabel_enabled: false,
  retail_markup_rate: 0
})
const domainForm = reactive({ domain: '', type: 'custom' })

const markupPercent = computed(() => {
  const rate = Number(form.retail_markup_rate) || 0
  return `${(rate * 100).toLocaleString('zh-CN', { maximumFractionDigits: 1 })}%`
})

onMounted(load)

async function load() {
  const response = await apiFetch<any>('/api/agent/overview')
  const profile = response.data?.profile || {}
  policy.value = response.data?.policy || {}
  domains.value = response.data?.domains || []
  Object.assign(form, {
    brand_name: profile.brand_name || '',
    subdomain: profile.subdomain || '',
    custom_domain: profile.custom_domain || '',
    whitelabel_enabled: Boolean(profile.whitelabel_enabled),
    retail_markup_rate: profile.retail_markup_rate || 0
  })
}

async function saveProfile() {
  if (!form.brand_name.trim()) {
    notifyWarning('请填写品牌名称')
    return
  }
  if (form.retail_markup_rate < 0 || form.retail_markup_rate > 1) {
    notifyWarning('加价比例需在 0 到 1 之间')
    return
  }

  saving.value = true
  try {
    await apiFetch('/api/agent/profile', {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: form
    })
    statusText.value = '代理设置已保存。'
    notifySuccess('代理设置已保存')
    await load()
  } finally {
    saving.value = false
  }
}

async function addDomain() {
  if (!domainForm.domain.trim()) {
    notifyWarning('请填写域名')
    return
  }

  submittingDomain.value = true
  try {
    await apiFetch('/api/agent/domains', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: domainForm
    })
    domainForm.domain = ''
    statusText.value = '域名已提交，请按后台提示完成解析。'
    notifySuccess('域名已提交')
    await load()
  } finally {
    submittingDomain.value = false
  }
}
</script>

<style scoped>
/* 页头与新版代理页统一：22px 标题、无大卡片底（覆盖全局 px-page-head 旧样式） */
section.px-page-head {
  min-height: auto !important;
  margin: 0 !important;
  padding: 0 !important;
  border: 0 !important;
  border-radius: 0 !important;
  background: transparent !important;
  box-shadow: none !important;
}
section.px-page-head h1 {
  margin: 0 0 4px !important;
  font-size: 22px !important;
  font-weight: 760 !important;
  line-height: 1.1 !important;
  letter-spacing: 0 !important;
}

/* 金色实底次级按钮 → 边框态（金色仅作点缀） */
.px-btn-secondary {
  border: 1px solid var(--ds-border) !important;
  background: transparent !important;
  color: var(--ds-text) !important;
}
.px-btn-secondary:hover {
  border-color: var(--ds-border-strong) !important;
  background: var(--ds-surface-2) !important;
}

.px-field-hint {
  display: block;
  margin-top: 6px;
  color: var(--ds-muted);
  font-size: 12px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}

.domain-list {
  display: grid;
  gap: 10px;
  margin-top: 16px;
}

.domain-row {
  grid-template-columns: minmax(0, 1fr) 120px 100px;
}

@media (max-width: 900px) {
  .domain-row {
    grid-template-columns: 1fr;
  }
}
</style>

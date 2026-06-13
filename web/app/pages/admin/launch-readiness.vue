<template>
  <AppAdminShell>
    <section class="px-page-head">
      <div>
        <p class="px-eyebrow">LAUNCH CHECK</p>
        <h1>上线体检</h1>
        <p>检查预生产交付前的配置、密钥、沙箱、模型、存储、CORS、备份和接口状态。</p>
      </div>
      <div class="px-actions">
        <button class="px-btn-ghost" :disabled="loading" @click="loadReadiness">{{ loading ? '刷新中' : '刷新体检' }}</button>
        <button class="px-btn-ghost" :disabled="checking" @click="runPreflight('支付服务')">支付预检</button>
        <button class="px-btn-ghost" :disabled="checking" @click="runPreflight('模型服务')">模型预检</button>
        <button class="px-btn-secondary" :disabled="checking" @click="runPreflight('对象存储')">存储预检</button>
        <NuxtLink class="px-btn-secondary" to="/admin/external-services">外部联调</NuxtLink>
        <NuxtLink class="px-btn-secondary" to="/admin/uat">UAT验收</NuxtLink>
      </div>
    </section>

    <section class="px-grid-4">
      <article class="px-metric dark">
        <span>环境</span>
        <strong>{{ readiness.environment || '-' }}</strong>
      </article>
      <article class="px-metric">
        <span>就绪</span>
        <strong>{{ summary.ready || 0 }}</strong>
      </article>
      <article class="px-metric">
        <span>需处理</span>
        <strong>{{ (summary.critical || 0) + (summary.warning || 0) }}</strong>
      </article>
      <article class="px-metric">
        <span>配置版本</span>
        <strong>v{{ readiness.config_version || 1 }}</strong>
      </article>
    </section>

    <section v-if="preflight" class="px-card preflight-card" :class="preflight.status">
      <div>
        <p class="px-eyebrow">PREFLIGHT</p>
        <h2>{{ preflight.module }} · {{ preflight.ok ? '通过' : '需检查' }}</h2>
        <p>{{ preflight.message }}</p>
      </div>
      <span>{{ preflight.mode }}</span>
    </section>

    <section class="px-card persistence-card">
      <div class="px-section-head">
        <div>
          <p class="px-eyebrow">DATA HEALTH</p>
          <h2>数据持久化</h2>
          <p class="px-muted">{{ persistenceCopy }}</p>
        </div>
        <button class="px-btn-ghost" :disabled="loadingPersistence" @click="loadPersistence">
          {{ loadingPersistence ? '检查中' : '刷新数据' }}
        </button>
      </div>
      <div class="persistence-summary">
        <span>{{ persistence.environment || '-' }}</span>
        <strong>{{ persistence.storage_driver || '-' }} / {{ persistence.state_store_driver || '-' }}</strong>
        <small>{{ persistence.production_safe ? '可交付验收' : '仍需处理' }}</small>
      </div>
      <div class="persistence-list">
        <article v-for="item in persistenceItems" :key="item.key" class="persistence-row" :class="item.status">
          <span>{{ statusLabel(item.status) }}</span>
          <div>
            <strong>{{ item.title }}</strong>
            <small>{{ item.mode_label || item.mode }} · {{ item.message }}</small>
          </div>
          <b>{{ item.count || 0 }}</b>
        </article>
      </div>
    </section>

    <section class="status-tabs" aria-label="体检状态">
      <button
        v-for="tab in filters"
        :key="tab.key"
        class="status-tab"
        :class="{ active: activeFilter === tab.key }"
        @click="activeFilter = tab.key"
      >
        {{ tab.label }} {{ countByFilter(tab.key) }}
      </button>
    </section>

    <section v-if="loading" class="px-card">
      <p class="px-eyebrow">LOADING</p>
      <h2>正在体检</h2>
      <p class="px-muted">请稍候。</p>
    </section>

    <section v-else class="readiness-list">
      <article v-for="item in filteredItems" :key="item.key" class="readiness-row" :class="item.status">
        <div class="readiness-badge">{{ statusLabel(item.status) }}</div>
        <div>
          <p class="px-eyebrow">{{ item.module }}</p>
          <h2>{{ item.title }}</h2>
          <p>{{ item.description }} · {{ item.action }}</p>
        </div>
        <NuxtLink v-if="item.link" class="px-btn-ghost" :to="item.link">处理</NuxtLink>
      </article>
      <article v-if="filteredItems.length === 0" class="px-card">
        <p class="px-eyebrow">EMPTY</p>
        <h2>没有待处理项</h2>
        <p class="px-muted">当前筛选下没有问题。</p>
      </article>
    </section>

    <section class="px-card deploy-card">
      <div>
        <p class="px-eyebrow">DEPLOY DRILL</p>
        <h2>部署演练命令</h2>
        <p class="px-muted">用于测试/预生产，不会触发真实支付或真实模型调用。</p>
      </div>
      <pre>ENV_FILE=.env.preprod bash deploy/preprod.sh init-env
ENV_FILE=.env.preprod bash deploy/preprod.sh doctor-static
ENV_FILE=.env.preprod bash deploy/preprod.sh up
ENV_FILE=.env.preprod bash deploy/preprod.sh migrate-check
ENV_FILE=.env.preprod ADMIN_TOKEN=&lt;admin-token&gt; USER_TOKEN=&lt;user-token&gt; bash deploy/preprod.sh uat-smoke
bash scripts/ci-local.sh</pre>
    </section>
  </AppAdminShell>
</template>

<script setup lang="ts">
definePageMeta({
  middleware: ['admin']
})

const { apiFetch } = useApiClient()
const { notifySuccess, notifyWarning } = useAppFeedback()
const readiness = ref<any>({ summary: {}, items: [] })
const persistence = ref<any>({ summary: {}, items: [] })
const preflight = ref<any>(null)
const loading = ref(true)
const loadingPersistence = ref(false)
const checking = ref(false)
const activeFilter = ref('all')

const filters = [
  { key: 'all', label: '全部' },
  { key: 'critical', label: '必须处理' },
  { key: 'warning', label: '建议处理' },
  { key: 'ready', label: '已就绪' },
  { key: 'info', label: '稍后' }
]

const summary = computed(() => readiness.value.summary || {})
const filteredItems = computed(() => {
  const items = readiness.value.items || []
  if (activeFilter.value === 'all') return items
  return items.filter((item: any) => item.status === activeFilter.value)
})
const persistenceItems = computed(() => persistence.value.items || [])
const persistenceCopy = computed(() => {
  const critical = persistence.value.summary?.critical || 0
  const warning = persistence.value.summary?.warning || 0
  if (critical > 0) return `有 ${critical} 个阻断项，先处理再交付。`
  if (warning > 0) return `有 ${warning} 个提醒项，测试环境可继续核对。`
  return '运行数据、配置和 UAT 留档状态正常。'
})

onMounted(async () => {
  await Promise.all([loadReadiness(), loadPersistence()])
})

async function loadReadiness() {
  loading.value = true
  try {
    const response = await apiFetch<any>('/api/admin/launch-readiness')
    readiness.value = response.data || readiness.value
  } finally {
    loading.value = false
  }
}

async function runPreflight(module: string) {
  checking.value = true
  try {
    const response = await apiFetch<any>('/api/admin/launch-readiness/preflight', {
      method: 'POST',
      body: { module }
    })
    preflight.value = response.data
    if (preflight.value?.ok) {
      notifySuccess(`${module}预检通过`, preflight.value.message)
    } else {
      notifyWarning(`${module}需检查`, preflight.value?.message)
    }
  } finally {
    checking.value = false
  }
}

async function loadPersistence() {
  loadingPersistence.value = true
  try {
    const response = await apiFetch<any>('/api/admin/persistence-health')
    persistence.value = response.data || persistence.value
  } finally {
    loadingPersistence.value = false
  }
}

function countByFilter(key: string) {
  if (key === 'all') return readiness.value.items?.length || 0
  return (readiness.value.items || []).filter((item: any) => item.status === key).length
}

function statusLabel(status: string) {
  if (status === 'ready') return '就绪'
  if (status === 'critical') return '必修'
  if (status === 'warning') return '建议'
  return '稍后'
}
</script>

<style scoped>
.preflight-card,
.deploy-card,
.persistence-card {
  display: flex;
  justify-content: space-between;
  gap: 18px;
  align-items: center;
}

.preflight-card h2,
.deploy-card h2,
.persistence-card h2,
.readiness-row h2 {
  margin: 0;
  color: var(--ds-heading);
}

.preflight-card p:not(.px-eyebrow),
.readiness-row p:not(.px-eyebrow) {
  color: var(--ds-muted);
  line-height: 1.7;
}

.preflight-card.warning,
.preflight-card.critical {
  border-color: color-mix(in srgb, var(--ds-accent) 38%, var(--ds-border));
}

.preflight-card > span {
  border-radius: var(--ds-radius-control);
  padding: 10px 14px;
  background: var(--ds-surface-2);
  color: var(--ds-heading);
  font-weight: 900;
  white-space: nowrap;
}

.persistence-card {
  display: grid;
  align-items: stretch;
}

.persistence-summary {
  display: grid;
  gap: 6px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  padding: 16px;
  background: var(--ds-surface-2);
  color: var(--ds-heading);
}

.persistence-summary span,
.persistence-summary small {
  color: var(--ds-muted);
  font-weight: 800;
}

.persistence-list {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
}

.persistence-row {
  display: grid;
  grid-template-columns: 56px minmax(0, 1fr) auto;
  gap: 10px;
  align-items: center;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  padding: 12px;
  background: var(--ds-surface-2);
}

.persistence-row > span {
  display: inline-grid;
  place-items: center;
  min-height: 30px;
  border-radius: var(--ds-radius-control);
  background: var(--ds-success-soft);
  color: var(--ds-success);
  font-size: 12px;
  font-weight: 950;
}

.persistence-row.warning > span {
  background: var(--ds-accent-soft);
  color: var(--ds-accent-strong);
}

.persistence-row.critical > span {
  background: var(--ds-danger-soft);
  color: var(--ds-danger);
}

.persistence-row div {
  display: grid;
  gap: 4px;
  min-width: 0;
}

.persistence-row strong,
.persistence-row small {
  overflow-wrap: anywhere;
}

.persistence-row small {
  color: var(--ds-muted);
  line-height: 1.5;
}

.persistence-row b {
  color: var(--ds-heading);
}

.status-tabs {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}

.status-tab {
  min-height: 42px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  padding: 0 15px;
  background: var(--ds-surface-2);
  color: var(--ds-heading);
  font-weight: 900;
  cursor: pointer;
  transition: background 160ms ease, border-color 160ms ease, color 160ms ease;
}

.status-tab.active {
  border-color: var(--ds-primary);
  background: var(--ds-primary);
  color: var(--ds-primary-text);
}

.readiness-list {
  display: grid;
  gap: 12px;
}

.readiness-row {
  display: grid;
  grid-template-columns: 72px minmax(0, 1fr) auto;
  gap: 16px;
  align-items: center;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  padding: 18px;
  background: var(--ds-surface);
  box-shadow: var(--ds-shadow);
}

.readiness-row.critical {
  border-color: color-mix(in srgb, var(--ds-danger) 40%, var(--ds-border));
}

.readiness-row.warning {
  border-color: color-mix(in srgb, var(--ds-accent) 40%, var(--ds-border));
}

.readiness-badge {
  width: 60px;
  min-height: 34px;
  display: grid;
  place-items: center;
  border-radius: var(--ds-radius-control);
  background: var(--ds-success-soft);
  color: var(--ds-success);
  font-weight: 950;
}

.readiness-row.critical .readiness-badge {
  background: var(--ds-danger-soft);
  color: var(--ds-danger);
}

.readiness-row.warning .readiness-badge {
  background: var(--ds-accent-soft);
  color: var(--ds-accent-strong);
}

pre {
  max-width: 100%;
  overflow-x: auto;
  border-radius: var(--ds-radius-control);
  padding: 16px;
  margin: 0;
  background: #1c1a17;
  color: #f4efe6;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 13px;
  line-height: 1.7;
  white-space: pre-wrap;
  word-break: break-word;
}

@media (max-width: 820px) {
  .preflight-card,
  .deploy-card,
  .persistence-card,
  .readiness-row {
    display: grid;
    grid-template-columns: 1fr;
  }

  .persistence-list {
    grid-template-columns: 1fr;
  }
}
</style>

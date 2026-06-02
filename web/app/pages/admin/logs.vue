<template>
  <AppAdminShell subtitle="系统日志">
    <section class="px-page-head">
      <div>
        <p class="px-eyebrow">SYSTEM LOGS</p>
        <h1>系统日志</h1>
        <p>查看后台操作、风控动作和关键系统事件。</p>
      </div>
      <div class="px-actions">
        <NuxtLink class="px-btn-ghost" to="/admin/risk-control"><ShieldAlert :size="16" />日志风控</NuxtLink>
        <button class="px-btn" :disabled="loading" @click="refresh">
          <LoaderCircle v-if="loading" :size="16" class="spin" />
          <RefreshCw v-else :size="16" />
          {{ loading ? '刷新中' : '刷新' }}
        </button>
      </div>
    </section>

    <section class="px-card">
      <div class="px-section-head">
        <div>
          <p class="px-eyebrow">AUDIT LOG</p>
          <h2>操作日志</h2>
          <p class="section-note">默认显示最近 {{ logLimit }} 条，展开后在列表内滚动查看。</p>
        </div>
        <span class="px-tag">{{ logs.length }} 条</span>
      </div>
      <div class="px-data-table log-list" :class="{ 'log-list--scroll': showAllLogs }">
        <article v-for="log in visibleLogs" :key="log.id" class="px-data-row log-row">
          <strong>{{ log.actor || 'system' }}</strong>
          <span>{{ log.module || '-' }}</span>
          <span>{{ log.action || '-' }}</span>
          <span>{{ formatTime(log.created_at) }}</span>
        </article>
        <div v-if="logs.length === 0" class="px-empty">
          <strong>暂无日志</strong>
          <span>后端日志接口已接入，当前没有记录。</span>
        </div>
      </div>
      <button v-if="logs.length > logLimit" class="history-toggle" type="button" @click="showAllLogs = !showAllLogs">
        {{ showAllLogs ? '收起日志' : `查看全部 ${logs.length} 条` }}
      </button>
    </section>
  </AppAdminShell>
</template>

<script setup lang="ts">
import { LoaderCircle, RefreshCw, ShieldAlert } from 'lucide-vue-next'

definePageMeta({ middleware: ['admin'] })

const { apiFetch } = useApiClient()
const { notifySuccess } = useAppFeedback()
const logs = ref<any[]>([])
const loading = ref(false)
const logLimit = 16
const showAllLogs = ref(false)
const visibleLogs = computed(() => showAllLogs.value ? logs.value : logs.value.slice(0, logLimit))

onMounted(load)

async function load() {
  loading.value = true
  try {
    const response = await apiFetch<any>('/api/admin/logs')
    logs.value = response.data || []
    showAllLogs.value = false
  } finally {
    loading.value = false
  }
}

async function refresh() {
  await load()
  notifySuccess('系统日志已刷新')
}

function formatTime(value: string) {
  return value ? new Date(value).toLocaleString('zh-CN') : '-'
}
</script>

<style scoped>
.log-row {
  grid-template-columns: minmax(0, 1fr) 140px minmax(0, 1.2fr) 180px;
}

.log-row strong,
.log-row span {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.section-note {
  margin: 4px 0 0;
  color: var(--ds-muted);
  font-size: 13px;
}

.log-list--scroll {
  max-height: 640px;
  overflow: auto;
  padding-right: 4px;
  overscroll-behavior: contain;
}

.history-toggle {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  margin-top: 14px;
  min-height: 38px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  background: color-mix(in srgb, var(--ds-surface) 84%, transparent);
  color: var(--ds-accent);
  padding: 0 14px;
  font-weight: 760;
  cursor: pointer;
}

.spin {
  animation: spin 800ms linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

@media (max-width: 900px) {
  .log-row {
    grid-template-columns: 1fr;
  }
}
</style>

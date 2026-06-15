<template>
  <AppTopbar eyebrow="安全审计" title="日志与风控" subtitle="查看操作日志、内容审核、人机检测和投诉举报配置。">
      <NuxtLink class="nav-btn" to="/admin">配置中心</NuxtLink>
      <NuxtLink class="nav-btn" to="/admin/operations">合规设置</NuxtLink>
    </AppTopbar>
    <section class="risk-grid">
      <!-- 首屏加载骨架 -->
      <template v-if="!ready">
        <AppSkeleton v-for="n in 4" :key="`sk-metric-${n}`" height="92px" radius="16px" />
      </template>
      <template v-else>
        <article v-for="item in riskItems" :key="item.label" class="panel metric-card">
          <span>{{ item.label }}</span>
          <strong>{{ item.value }}</strong>
        </article>
      </template>
    </section>
    <section class="panel">
      <p class="panel-title">操作日志</p>
      <!-- 首屏加载骨架行 -->
      <template v-if="!ready">
        <AppSkeleton variant="lines" :lines="5" gap="14px" height="18px" />
      </template>
      <template v-else>
        <article v-for="log in logs" :key="log.id" class="row">
          <strong>{{ log.actor }}</strong><span>{{ log.module }}</span><span>{{ log.action }}</span><span>{{ formatTime(log.created_at) }}</span>
        </article>
      </template>
    </section>
</template>

<script setup lang="ts">
definePageMeta({ layout: 'admin', middleware: ['admin'], subtitle: '查看操作日志、内容审核、人机检测和投诉举报配置。' })
const { apiFetch } = useApiClient()
const risk = ref<any>({})
const logs = ref<any[]>([])
const ready = ref(false) // 首屏数据是否就绪（仅首次显示骨架）
const riskItems = computed(() => [
  { label: '内容审核', value: risk.value.content_review_enabled ? '开启' : '关闭' },
  { label: '人机检测', value: risk.value.human_verification_enabled ? '开启' : '关闭' },
  { label: '投诉举报', value: risk.value.report_entry_enabled ? '开启' : '关闭' },
  { label: '日志保留', value: `${risk.value.audit_log_retention_days || 0} 天` }
])
onMounted(async () => {
  try {
    const [riskResponse, logsResponse] = await Promise.all([
      apiFetch<any>('/api/admin/risk-control'),
      apiFetch<any>('/api/admin/logs')
    ])
    risk.value = riskResponse.data || {}
    logs.value = logsResponse.data || []
  } finally {
    ready.value = true
  }
})
function formatTime(value: string) { return value ? new Date(value).toLocaleString('zh-CN') : '-' }
</script>

<style scoped>
.risk-grid { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 12px; }
.panel { border: 1px solid var(--ds-border); border-radius: var(--ds-radius-card); background: var(--ds-surface); box-shadow: var(--ds-shadow); padding: 18px; }
.metric-card span, .panel-title { margin: 0 0 14px; color: var(--ds-accent); font-size: 11px; letter-spacing: .12em; text-transform: uppercase; font-weight: 820; }
.metric-card strong { display: block; color: var(--ds-heading); font-size: 28px; letter-spacing: -0.03em; }
.row { display: grid; grid-template-columns: minmax(130px, .8fr) 112px minmax(0, 1.4fr) 168px; gap: 10px; align-items: center; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control); background: var(--ds-surface-2); padding: 12px; margin-bottom: 8px; }
.row strong { color: var(--ds-heading); font-size: 14px; }
.row span { color: var(--ds-muted); font-size: 13px; font-weight: 680; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.nav-btn { display: inline-flex; align-items: center; justify-content: center; min-height: 38px; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control); padding: 0 12px; background: var(--ds-surface-2); color: var(--ds-heading); text-decoration: none; font-weight: 760; }
@media (max-width: 1100px) { .risk-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); } .row { grid-template-columns: 1fr; } }
</style>

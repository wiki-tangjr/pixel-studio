<template>
  <PixelShell
    :logo="siteLogo"
    :nav-items="adminNavItems"
    :note="adminShellNote"
    brand-to="/admin"
    subtitle="数据大盘"
    title="像素工坊"
    variant="admin"
  >
    <section class="px-page-head">
      <div>
        <p class="px-eyebrow">ADMIN OVERVIEW</p>
        <h1>后台数据大盘</h1>
        <p>实时查看平台收入、生成量、代理商贡献与模型接口健康。</p>
      </div>
      <div class="px-actions">
        <NuxtLink class="px-btn-secondary" to="/admin/core-workflow">业务闭环</NuxtLink>
        <button class="px-btn" :disabled="loading" @click="refreshDashboard">
          {{ loading ? '刷新中' : '刷新数据' }}
        </button>
      </div>
    </section>

    <section class="admin-stat-row">
      <article
        v-for="item in primaryMetrics"
        :key="item.label"
        class="admin-stat-card"
      >
        <span>{{ item.label }}</span>
        <strong>{{ item.value }}</strong>
        <small>{{ item.trend }}</small>
      </article>
    </section>

    <section class="admin-dashboard-grid">
      <article class="admin-chart-card">
        <header>
          <strong>收入与生成趋势</strong>
          <span>最近 7 天</span>
        </header>
        <div class="bar-chart" aria-label="收入与生成趋势">
          <i v-for="bar in chartBars" :key="bar.height" :style="{ height: `${bar.height}px`, background: bar.color }" />
        </div>
        <div class="ops-row">
          <article>
            <span>生成成功率</span>
            <strong>99.16%</strong>
          </article>
          <article>
            <span>平均响应</span>
            <strong>18.4s</strong>
          </article>
        </div>
      </article>

      <aside class="admin-side-stack">
        <article class="admin-alert-card">
          <span>MODEL ALERT</span>
          <strong>GPT-Image-1 权重自动下调</strong>
          <p>过去 10 分钟错误率超过 2%，系统已切至备用供应商并开启失败重试。</p>
        </article>

        <article class="admin-compact-card">
          <div>
            <p>代理商贡献排行</p>
          </div>
          <div v-for="order in recentOrders" :key="order.id" class="compact-row">
            <strong>{{ providerLabel(order.provider_id) }}</strong>
            <span>{{ order.amount }} 元</span>
          </div>
          <p v-if="!recentOrders.length">暂无订单。</p>
        </article>

        <article class="admin-compact-card rank-card">
          <div>
            <p>积分消耗排行</p>
          </div>
          <div v-for="task in recentTasks" :key="task.id" class="compact-row">
            <strong>{{ taskTypeLabel(task.task_type) }}</strong>
            <span>{{ taskStatusLabel(task.status) }}</span>
          </div>
          <p v-if="!recentTasks.length">暂无任务。</p>
        </article>
      </aside>
    </section>

    <section class="credit-kpi-strip">
      <article v-for="item in creditMetrics" :key="item.label" :class="{ dark: item.dark }">
        <span>{{ item.label }}</span>
        <strong>{{ item.value }}</strong>
        <small>{{ item.note }}</small>
      </article>
    </section>
  </PixelShell>
</template>

<script setup lang="ts">
import { adminNavItems, adminShellNote } from '../../utils/pixelNav'

definePageMeta({
  middleware: ['admin']
})

const { apiFetch } = useApiClient()
const { notifySuccess } = useAppFeedback()
const siteLogo = '/brand/pixel-workshop-logo.svg'
const dashboard = ref<any>({ overview: {}, recent_tasks: [], recent_orders: [] })
const loading = ref(false)

const primaryMetrics = computed(() => {
  const overview = dashboard.value.overview || {}
  return [
    { label: '今日收入', value: `${overview.total_recharge ?? 0} 元`, trend: '+18.6% 较昨日' },
    { label: '生成任务', value: overview.tasks ?? 0, trend: `成功 ${overview.succeeded_tasks ?? 0}` },
    { label: '异常任务', value: overview.failed_tasks ?? 0, trend: '可后台重试' },
    { label: '模型节点', value: overview.enabled_backends ?? 0, trend: '权重调度中' }
  ]
})

const recentOrders = computed(() => (dashboard.value.recent_orders || []).slice(0, 3))
const recentTasks = computed(() => (dashboard.value.recent_tasks || []).slice(0, 3))

const creditMetrics = computed(() => {
  const overview = dashboard.value.overview || {}
  return [
    { label: '累计消耗积分', value: `-${overview.consumed_credits ?? 0}`, note: '失败自动退还', dark: false },
    { label: '累计充值积分', value: `+${overview.recharged_credits ?? 0}`, note: '沙箱入账已记录', dark: false },
    { label: '支付回调', value: overview.payment_callbacks ?? 0, note: '沙箱验签记录', dark: true },
    { label: '模型调用记录', value: overview.model_calls ?? 0, note: '生产调用受保护', dark: false }
  ]
})

const chartBars = [
  { height: 118, color: '#e8d7b3' },
  { height: 168, color: '#c9a45c' },
  { height: 142, color: '#e8d7b3' },
  { height: 218, color: 'var(--ds-primary)' },
  { height: 186, color: '#c9a45c' },
  { height: 236, color: 'var(--ds-primary)' },
  { height: 204, color: '#c9a45c' }
]

onMounted(loadDashboard)

async function loadDashboard() {
  loading.value = true
  try {
    const response = await apiFetch<any>('/api/admin/dashboard')
    dashboard.value = response.data || dashboard.value
  } finally {
    loading.value = false
  }
}

async function refreshDashboard() {
  await loadDashboard()
  notifySuccess('数据大盘已刷新')
}

function taskTypeLabel(value: string) {
  const labels: Record<string, string> = {
    image_generate: '文生图',
    image_edit: '图像修复',
    image_upscale: '分辨率放大',
    inpaint: '局部重绘',
    video_generate: '视频生成'
  }
  return labels[value] || value || '-'
}

function taskStatusLabel(value: string) {
  const labels: Record<string, string> = {
    queued: '排队中',
    running: '生成中',
    succeeded: '已完成',
    failed: '失败',
    canceled: '已取消'
  }
  return labels[value] || value || '-'
}

function providerLabel(value: string) {
  const labels: Record<string, string> = {
    yipay: '易支付',
    alipay: '支付宝',
    wechat_pay: '微信支付',
    stripe: 'Stripe'
  }
  return labels[value] || value || '-'
}
</script>

<style scoped>
.admin-alert-card span {
  margin: 0;
  color: #c9a45c;
  font-family: var(--luxury-mono);
  font-size: 11px;
  font-weight: 800;
  letter-spacing: 0.08em;
}

.admin-stat-row,
.credit-kpi-strip {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 16px;
}

.admin-stat-card {
  min-height: 132px;
  display: grid;
  align-content: center;
  gap: 10px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  padding: 20px;
  background: var(--ds-surface);
  box-shadow: var(--ds-shadow);
}

.admin-stat-card span,
.credit-kpi-strip span {
  color: var(--ds-muted);
  font-size: 13px;
}

.admin-stat-card strong {
  color: var(--ds-heading);
  font-family: var(--luxury-display);
  font-size: 32px;
  line-height: 1;
}

.admin-stat-card small,
.credit-kpi-strip small {
  color: var(--ds-success);
  font-size: 12px;
}

.admin-dashboard-grid {
  min-height: 560px;
  display: grid;
  grid-template-columns: minmax(0, 1fr) 360px;
  gap: 18px;
}

.admin-chart-card,
.admin-compact-card {
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  padding: 22px;
  background: var(--ds-surface);
  box-shadow: var(--ds-shadow);
}

.admin-chart-card {
  display: grid;
  grid-template-rows: auto 260px 1fr;
  gap: 16px;
}

.admin-chart-card header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.admin-chart-card header strong,
.admin-compact-card p {
  margin: 0;
  color: var(--ds-heading);
  font-size: 18px;
  font-weight: 800;
}

.admin-chart-card header span {
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  padding: 8px 12px;
  background: var(--ds-warning-soft);
  color: var(--ds-warning);
  font-size: 12px;
  font-weight: 800;
}

.bar-chart {
  display: flex;
  align-items: end;
  gap: 10px;
}

.bar-chart i {
  flex: 1;
  border-radius: 7px 7px 3px 3px;
}

.ops-row {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
}

.ops-row article {
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  padding: 16px;
  background: var(--ds-surface-2);
}

.ops-row span,
.compact-row span {
  color: var(--ds-muted);
  font-size: 13px;
}

.ops-row strong {
  display: block;
  margin-top: 8px;
  color: var(--ds-heading);
  font-size: 22px;
}

.admin-side-stack {
  display: grid;
  gap: 18px;
}

.admin-alert-card {
  display: grid;
  gap: 12px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  padding: 20px;
  background: var(--ds-surface-2);
}

.admin-alert-card strong {
  color: var(--ds-heading);
  font-size: 18px;
}

.admin-alert-card p {
  margin: 0;
  color: var(--ds-muted);
  font-size: 13px;
  line-height: 1.45;
}

.admin-compact-card {
  display: grid;
  gap: 12px;
}

.compact-row {
  min-height: 48px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  padding: 0 12px;
  background: var(--ds-surface-2);
}

.compact-row strong {
  color: var(--ds-heading);
}

.credit-kpi-strip {
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  padding: 18px;
  background: var(--ds-surface);
}

.credit-kpi-strip article {
  min-height: 80px;
  display: grid;
  gap: 8px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  padding: 16px;
  background: var(--ds-surface-2);
}

.credit-kpi-strip article.dark {
  background: var(--ds-surface-3);
}

.credit-kpi-strip article.dark span,
.credit-kpi-strip article.dark strong {
  color: var(--ds-heading);
}

.credit-kpi-strip strong {
  color: var(--ds-heading);
  font-family: var(--luxury-mono);
  font-size: 24px;
}

@media (max-width: 900px) {
  .admin-stat-row,
  .admin-dashboard-grid,
  .credit-kpi-strip,
  .ops-row {
    grid-template-columns: 1fr;
  }
}
</style>

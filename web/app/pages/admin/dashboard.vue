<template>
  <PixelShell
    :logo="siteLogo"
    :nav-items="adminNavItems"
    :note="adminShellNote"
    brand-to="/admin"
    subtitle="数据大盘"
    title="像素群岛"
    variant="admin"
  >
    <div class="ad">
      <div class="ad-head">
        <div>
          <h1>数据大盘</h1>
          <p>平台整体运营数据一览</p>
        </div>
        <button class="ad-ghost" type="button" :disabled="loading" :aria-busy="loading" @click="refreshDashboard">{{ loading ? '刷新中…' : '刷新数据' }}</button>
      </div>

      <!-- 首屏加载骨架 -->
      <template v-if="!ready">
        <div class="ad-kpis">
          <AppSkeleton v-for="n in 4" :key="n" height="120px" radius="16px" />
        </div>
        <div class="ad-charts">
          <AppSkeleton height="248px" radius="16px" />
          <AppSkeleton height="248px" radius="16px" />
        </div>
        <div class="ad-bottom">
          <AppSkeleton height="220px" radius="16px" />
          <AppSkeleton height="220px" radius="16px" />
        </div>
      </template>

      <!-- KPI cards -->
      <div v-if="ready" class="ad-kpis">
        <div v-for="k in kpis" :key="k.label" class="ad-kpi">
          <div class="ad-kpi__top">
            <span class="ad-kpi__icon" :style="{ background: k.bg, color: k.color }"><component :is="k.icon" :size="16" aria-hidden="true" /></span>
            <span class="ad-kpi__chg"><ArrowUpRight :size="13" aria-hidden="true" />{{ k.change }}</span>
          </div>
          <div class="ad-kpi__value">{{ k.value }}</div>
          <div class="ad-kpi__label">{{ k.label }}</div>
          <div class="ad-kpi__sub">{{ k.sub }}</div>
        </div>
      </div>

      <!-- Charts row -->
      <div v-if="ready" class="ad-charts">
        <div class="ad-card ad-trend">
          <div class="ad-card__head">
            <div><strong>7 日趋势</strong><span>任务量 · 成功量</span></div>
            <div class="ad-legend"><i class="b" />任务<i class="g" />成功</div>
          </div>
          <div class="ad-block-empty">
            <TrendingUp :size="22" aria-hidden="true" />
            <strong>暂无趋势数据</strong>
            <span>按日统计接口接入后，这里会展示真实的任务量与成功量曲线。</span>
          </div>
        </div>

        <div class="ad-card">
          <strong class="ad-block-title">模型调用分布</strong>
          <div class="ad-models">
            <div v-for="m in modelDistribution" :key="m.name">
              <div class="ad-model__top"><span>{{ m.name }}</span><span class="ad-muted">权重 {{ m.weight }}</span></div>
              <div class="ad-model__bar"><span :style="{ width: m.rate + '%' }" /></div>
              <div class="ad-model__rate">{{ m.rate }}%</div>
            </div>
            <p v-if="!modelDistribution.length" class="ad-muted">暂无启用的模型节点。</p>
          </div>
          <NuxtLink to="/admin/models" class="ad-link ad-center">查看模型配置<ChevronRight :size="13" aria-hidden="true" /></NuxtLink>
        </div>
      </div>

      <!-- Status + alerts -->
      <div v-if="ready" class="ad-bottom">
        <div class="ad-card">
          <div class="ad-card__head">
            <strong>系统状态</strong>
            <NuxtLink to="/admin/operations" class="ad-link">运维中心<ChevronRight :size="13" aria-hidden="true" /></NuxtLink>
          </div>
          <div class="ad-block-empty">
            <Activity :size="22" aria-hidden="true" />
            <strong>健康检查未接入</strong>
            <span>服务延迟与可用率需接入健康检查接口后展示，不显示估算值。</span>
          </div>
        </div>

        <div class="ad-card">
          <div class="ad-card__head">
            <strong>最近告警</strong>
            <NuxtLink to="/admin/logs" class="ad-link">查看日志<ChevronRight :size="13" aria-hidden="true" /></NuxtLink>
          </div>
          <div class="ad-block-empty">
            <AlertCircle :size="22" aria-hidden="true" />
            <strong>暂无告警数据</strong>
            <span>告警接入后实时显示；当前可在「日志」页查看系统事件。</span>
          </div>
          <div class="ad-quick">
            <NuxtLink v-for="q in quickNav" :key="q.to" :to="q.to">{{ q.label }}</NuxtLink>
          </div>
        </div>
      </div>
    </div>
  </PixelShell>
</template>

<script setup lang="ts">
import { Users, ShoppingBag, Image as ImageIcon, TrendingUp, ArrowUpRight, Activity, AlertCircle, ChevronRight } from 'lucide-vue-next'
import { adminNavItems, adminShellNote } from '../../utils/pixelNav'

definePageMeta({ middleware: ['admin'] })

const { apiFetch } = useApiClient()
const { notifySuccess } = useAppFeedback()
const siteLogo = '/brand/pixel-islands-logo.svg'
const dashboard = ref<any>({ overview: {}, recent_tasks: [], recent_orders: [], model_routing_preview: {} })
const loading = ref(false)
const ready = ref(false) // 首屏数据是否已就绪（仅首次加载显示骨架，刷新时保留内容不闪烁）

const kpis = computed(() => {
  const o = dashboard.value.overview || {}
  return [
    { label: '累计充值', value: `¥${formatNum(o.total_recharge)}`, change: '实时', sub: `订单 ${o.orders ?? o.recent_orders ?? '—'}`, icon: TrendingUp, color: 'var(--ds-success)', bg: 'color-mix(in srgb, var(--ds-success) 12%, transparent)' },
    { label: '生成任务', value: formatNum(o.tasks), change: `成功 ${o.succeeded_tasks ?? 0}`, sub: `失败 ${o.failed_tasks ?? 0}`, icon: ImageIcon, color: 'var(--ds-info)', bg: 'color-mix(in srgb, var(--ds-info) 12%, transparent)' },
    { label: '模型节点', value: formatNum(o.enabled_backends), change: '权重调度', sub: '生产受保护', icon: ShoppingBag, color: 'var(--ds-accent)', bg: 'var(--ds-accent-soft)' },
    { label: '模型调用', value: formatNum(o.model_calls), change: '受保护', sub: `回调 ${o.payment_callbacks ?? 0}`, icon: Users, color: 'var(--ds-accent)', bg: 'color-mix(in srgb, var(--ds-accent) 12%, transparent)' }
  ]
})

const modelDistribution = computed(() => {
  const preview = dashboard.value.model_routing_preview || {}
  const seen = new Map<string, { name: string; weight: number }>()
  for (const cap of Object.keys(preview)) {
    const v = preview[cap]
    if (v && v.backend_id && !v.error && !seen.has(v.backend_id)) seen.set(v.backend_id, { name: v.backend_name || v.backend_id, weight: Number(v.weight) || 0 })
  }
  const arr = [...seen.values()]
  const total = arr.reduce((s, m) => s + m.weight, 0) || 1
  return arr.map((m) => ({ ...m, rate: Math.round((m.weight / total) * 100) }))
})

const quickNav = [
  { label: '用户管理', to: '/admin/users' }, { label: '订单管理', to: '/admin/orders' },
  { label: '任务记录', to: '/admin/tasks' }, { label: '模型配置', to: '/admin/models' }
]

function formatNum(value: number | string) {
  return (Number(value) || 0).toLocaleString('zh-CN', { maximumFractionDigits: 0 })
}

onMounted(loadDashboard)
async function loadDashboard() {
  loading.value = true
  try {
    const response = await apiFetch<any>('/api/admin/dashboard')
    dashboard.value = response.data || dashboard.value
  } finally {
    loading.value = false
    ready.value = true
  }
}
async function refreshDashboard() { await loadDashboard(); notifySuccess('数据大盘已刷新') }
</script>

<style scoped>
.ad { min-width: 0; }
.ad-head { display: flex; align-items: flex-end; justify-content: space-between; gap: 16px; margin-bottom: 22px; }
.ad-head h1 { margin: 0 0 4px; color: var(--ds-heading); font-size: 22px; font-weight: 760; line-height: 1.1; }
.ad-head p { margin: 0; color: var(--ds-muted); font-size: 13px; }
.ad-ghost { min-height: 40px; padding: 0 16px; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control); background: var(--ds-surface); color: var(--ds-text); font-size: 13px; font-weight: 720; cursor: pointer; }
.ad-ghost:hover { background: var(--ds-surface-2); }

.ad-card { border: 1px solid var(--ds-border); border-radius: var(--ds-radius-card); background: var(--ds-surface); padding: 18px; }
.ad-card__head { display: flex; align-items: flex-start; justify-content: space-between; gap: 12px; margin-bottom: 16px; }
.ad-card__head strong { color: var(--ds-heading); font-size: 15px; font-weight: 740; }
.ad-card__head span { display: block; }
.ad-card__head > div span { margin-top: 4px; color: var(--ds-muted); font-size: 12px; }
.ad-link { display: inline-flex; align-items: center; gap: 3px; color: var(--ds-accent); font-size: 12px; font-weight: 700; text-decoration: none; }
.ad-link:hover { text-decoration: underline; }
.ad-center { justify-content: center; margin-top: 14px; }
.ad-muted { color: var(--ds-muted); }

.ad-kpis { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 14px; margin-bottom: 18px; }
.ad-kpi { border: 1px solid var(--ds-border); border-radius: var(--ds-radius-card); background: var(--ds-surface); padding: 18px; }
.ad-kpi__top { display: flex; align-items: center; justify-content: space-between; margin-bottom: 12px; }
.ad-kpi__icon { display: inline-flex; align-items: center; justify-content: center; width: 32px; height: 32px; border-radius: 9px; }
.ad-kpi__chg { display: inline-flex; align-items: center; gap: 2px; color: var(--ds-success); font-size: 12px; }
.ad-kpi__value { color: var(--ds-heading); font-size: 24px; font-weight: 800; margin-bottom: 2px; font-variant-numeric: tabular-nums; }
.ad-kpi__label { color: var(--ds-muted); font-size: 12px; }
.ad-kpi__sub { color: var(--ds-subtle); font-size: 12px; margin-top: 3px; }

.ad-charts { display: grid; grid-template-columns: 2fr 1fr; gap: 16px; margin-bottom: 18px; }
.ad-trend { display: grid; grid-template-rows: auto 1fr auto; }
.ad-legend { display: inline-flex; align-items: center; gap: 5px; color: var(--ds-muted); font-size: 12px; }
.ad-legend i { width: 9px; height: 9px; border-radius: 999px; margin-left: 8px; display: inline-block; }
.ad-legend i.b { background: var(--ds-info); }
.ad-legend i.g { background: var(--ds-accent); }
.ad-line { width: 100%; height: 180px; display: block; }
.ad-line__labels { display: flex; justify-content: space-between; margin-top: 6px; }
.ad-line__labels span { color: var(--ds-subtle); font-size: 11px; }
.ad-block-title { display: block; color: var(--ds-heading); font-size: 15px; font-weight: 740; margin-bottom: 16px; }
.ad-models { display: grid; gap: 14px; }
.ad-model__top { display: flex; justify-content: space-between; font-size: 13px; margin-bottom: 5px; }
.ad-model__top span:first-child { color: var(--ds-heading); font-weight: 600; }
.ad-model__bar { height: 6px; border-radius: 999px; background: var(--ds-surface-2); overflow: hidden; }
.ad-model__bar span { display: block; height: 100%; background: var(--ds-accent); border-radius: 999px; }
.ad-model__rate { text-align: right; color: var(--ds-subtle); font-size: 11px; margin-top: 2px; }

.ad-bottom { display: grid; grid-template-columns: 1fr 1fr; gap: 16px; }
.ad-ok { display: inline-flex; align-items: center; gap: 6px; color: var(--ds-success); font-size: 12px; }
.ad-ok .dot, .ad-service .dot { width: 7px; height: 7px; border-radius: 999px; background: var(--ds-success); display: inline-block; }
.ad-services { display: grid; }
.ad-service { display: flex; align-items: center; justify-content: space-between; padding: 9px 0; border-bottom: 1px solid var(--ds-border); }
.ad-service:last-child { border-bottom: 0; }
.ad-service > span:first-child { display: inline-flex; align-items: center; gap: 8px; color: var(--ds-text); font-size: 13px; }
.ad-service__meta { display: inline-flex; gap: 16px; }
.ad-service__meta b { color: var(--ds-muted); font-size: 12px; font-weight: 500; }
.ad-alerts { display: grid; }
.ad-alert { display: flex; align-items: flex-start; gap: 10px; padding: 9px 0; border-bottom: 1px solid var(--ds-border); }
.ad-alert:last-child { border-bottom: 0; }
.ad-alert__icon { flex: 0 0 auto; margin-top: 1px; }
.ad-alert__icon.warn { color: var(--ds-warning); }
.ad-alert__icon.info { color: var(--ds-accent); }
.ad-alert__icon.ok { color: var(--ds-success); }
.ad-alert__icon.err { color: var(--ds-danger); }
.ad-alert__msg { color: var(--ds-text); font-size: 13px; line-height: 1.4; }
.ad-alert__time { color: var(--ds-subtle); font-size: 12px; margin-top: 2px; }
.ad-quick { display: grid; grid-template-columns: 1fr 1fr; gap: 8px; margin-top: 16px; padding-top: 16px; border-top: 1px solid var(--ds-border); }
.ad-block-empty {
  display: grid;
  justify-items: center;
  align-content: center;
  gap: 6px;
  min-height: 150px;
  padding: 18px;
  text-align: center;
  color: var(--ds-muted);
}
.ad-block-empty svg { color: var(--ds-subtle); }
.ad-block-empty strong { color: var(--ds-heading); font-size: 13px; font-weight: 720; }
.ad-block-empty span { font-size: 12px; line-height: 1.6; max-width: 280px; }
.ad-quick a { display: inline-flex; align-items: center; justify-content: center; min-height: 38px; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control); color: var(--ds-muted); font-size: 12px; font-weight: 700; text-decoration: none; transition: background 150ms ease, color 150ms ease; }
.ad-quick a:hover { background: var(--ds-surface-2); color: var(--ds-heading); }

@media (max-width: 1100px) {
  .ad-kpis { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .ad-charts, .ad-bottom { grid-template-columns: 1fr; }
}
</style>

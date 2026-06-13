<template>
  <PixelShell
    :logo="siteLogo"
    :nav-items="agentNavItems"
    :note="agentShellNote"
    subtitle="收益统计"
    title="像素群岛"
    variant="agent"
  >
    <div class="ae">
      <div class="ae-head">
        <div>
          <h1>收益统计</h1>
          <p>查看代理佣金明细和结算状态</p>
        </div>
        <button class="ae-ghost" type="button" @click="refresh"><RefreshCw :size="15" aria-hidden="true" />{{ loading ? '刷新中…' : '刷新' }}</button>
      </div>

      <!-- 首屏加载骨架 -->
      <template v-if="!ready">
        <div class="ae-stats">
          <AppSkeleton v-for="n in 4" :key="n" height="120px" radius="16px" />
        </div>
        <AppSkeleton height="280px" radius="16px" />
      </template>

      <div v-if="ready" class="ae-stats">
        <div class="ae-stat"><div class="ae-stat__top"><span>本月收益</span><TrendingUp :size="16" aria-hidden="true" /></div><div class="ae-stat__value">¥{{ formatNum(overview.commission_month || 0) }}</div><div class="ae-stat__sub">本月累计佣金</div></div>
        <div class="ae-stat"><div class="ae-stat__top"><span>待结算</span><Wallet :size="16" aria-hidden="true" /></div><div class="ae-stat__value">¥{{ formatNum(pendingTotal) }}</div><div class="ae-stat__sub">{{ pendingCount }} 笔订单</div></div>
        <div class="ae-stat"><div class="ae-stat__top"><span>已结算</span><CheckCircle :size="16" aria-hidden="true" /></div><div class="ae-stat__value">¥{{ formatNum(settledTotal) }}</div><div class="ae-stat__sub">累计结算</div></div>
        <div class="ae-stat"><div class="ae-stat__top"><span>结算周期</span><Clock :size="16" aria-hidden="true" /></div><div class="ae-stat__value">T+7</div><div class="ae-stat__sub">工作日</div></div>
      </div>

      <div v-if="ready" class="ae-card ae-chart">
        <div class="ae-card__head">
          <div><strong>收益趋势</strong><span>月度佣金收益与结算情况</span></div>
          <div class="ae-legend"><i class="ae-legend__gold" />佣金总额<i class="ae-legend__green" />已结算</div>
        </div>
        <div v-if="monthlyData.length" class="ae-bars">
          <div v-for="(d, i) in monthlyData" :key="i" class="ae-bargroup">
            <div class="ae-barpair">
              <span class="ae-bar gold" :style="{ height: barH(d.earnings) }" />
              <span class="ae-bar green" :style="{ height: barH(d.settled) }" />
            </div>
            <small>{{ d.month }}</small>
          </div>
        </div>
        <div v-else class="ae-chart-empty">
          <TrendingUp :size="22" aria-hidden="true" />
          <strong>暂无趋势数据</strong>
          <span>产生佣金记录后，这里会按月汇总展示真实收益走势。</span>
        </div>
      </div>

      <div class="ae-card ae-table-card">
        <div class="ae-card__head pad"><strong>佣金明细</strong><span class="ae-tag">{{ records.length }} 条</span></div>
        <table class="ae-table">
          <thead>
            <tr><th>客户 / 来源</th><th class="c">层级</th><th class="r">订单金额</th><th class="r">佣金</th><th class="c">状态</th></tr>
          </thead>
          <tbody>
            <!-- 首屏加载骨架行 -->
            <template v-if="!ready">
              <tr v-for="n in 6" :key="`sk-${n}`" class="ae-skrow">
                <td colspan="5"><AppSkeleton height="20px" radius="8px" /></td>
              </tr>
            </template>
            <template v-else>
              <tr v-for="r in visibleRecords" :key="r.id">
                <td><div class="ae-client"><span class="ae-avatar">{{ (r.from_user || r.source || '客')[0] }}</span><strong>{{ r.from_user || r.source || '客户订单' }}</strong></div></td>
                <td class="c ae-muted">{{ r.level ? `${r.level} 级` : '一级' }}</td>
                <td class="r ae-muted">¥{{ formatNum(r.recharge_amount || r.amount) }}</td>
                <td class="r ae-gold">¥{{ formatNum(r.commission) }}</td>
                <td class="c"><span class="ae-badge" :class="statusClass(r.status)">{{ statusLabel(r.status) }}</span></td>
              </tr>
              <tr v-if="records.length === 0"><td colspan="5" class="ae-empty">暂无收益记录。</td></tr>
            </template>
          </tbody>
        </table>
        <button v-if="records.length > recordLimit" class="ae-more" type="button" @click="showAll = !showAll">{{ showAll ? '收起' : `查看全部 ${records.length} 条` }}</button>
      </div>

      <div class="ae-settle">
        <div>
          <div class="ae-settle__title">发起结算申请</div>
          <div class="ae-settle__desc">当前待结算金额 <strong>¥{{ formatNum(pendingTotal) }}</strong>，满 ¥500 可申请结算</div>
        </div>
        <NuxtLink to="/agent/settlements" class="ae-settle__btn">申请结算</NuxtLink>
      </div>
    </div>
  </PixelShell>
</template>

<script setup lang="ts">
import { TrendingUp, Wallet, Clock, CheckCircle, RefreshCw } from 'lucide-vue-next'
import { agentNavItems, agentShellNote } from '../../utils/pixelNav'

definePageMeta({ middleware: ['auth'] })

const { apiFetch } = useApiClient()
const { notifySuccess } = useAppFeedback()
const siteLogo = '/brand/pixel-islands-logo.svg'

const overview = ref<any>({})
const records = ref<any[]>([])
const loading = ref(false)
const ready = ref(false) // 首屏数据是否就绪（仅首次显示骨架，刷新保留内容）
const showAll = ref(false)
const recordLimit = 12

/* 趋势图由真实佣金记录按月聚合（2026-06 审查整改：原为硬编码假数据） */
const monthlyData = computed(() => {
  const byMonth = new Map<string, { month: string; earnings: number; settled: number }>()
  for (const r of records.value) {
    if (!r.created_at) continue
    const d = new Date(r.created_at)
    if (Number.isNaN(d.getTime())) continue
    const key = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}`
    const item = byMonth.get(key) || { month: `${d.getMonth() + 1}月`, earnings: 0, settled: 0 }
    item.earnings += Number(r.commission || 0)
    if (r.status === 'settled') item.settled += Number(r.commission || 0)
    byMonth.set(key, item)
  }
  return [...byMonth.entries()].sort((a, b) => a[0].localeCompare(b[0])).slice(-6).map(([, v]) => v)
})
const maxBar = computed(() => Math.max(...monthlyData.value.map((d) => d.earnings), 1))

const pendingTotal = computed(() => records.value.filter((r) => r.status === 'pending').reduce((s, r) => s + Number(r.commission || 0), 0))
const pendingCount = computed(() => records.value.filter((r) => r.status === 'pending').length)
const settledTotal = computed(() => records.value.filter((r) => r.status === 'settled').reduce((s, r) => s + Number(r.commission || 0), 0))
const visibleRecords = computed(() => showAll.value ? records.value : records.value.slice(0, recordLimit))

function barH(v: number) { return `${Math.max(2, (v / maxBar.value) * 160)}px` }
function formatNum(value: number | string) {
  return (Number(value) || 0).toLocaleString('zh-CN', { maximumFractionDigits: 0 })
}
function statusLabel(value: string) {
  return ({ pending: '待结算', settled: '已结算', rejected: '已驳回' } as Record<string, string>)[value] || value || '待结算'
}
function statusClass(value: string) {
  if (value === 'settled') return 'ok'
  if (value === 'rejected') return 'err'
  return 'warn'
}

onMounted(load)
async function load() {
  loading.value = true
  try {
    const [overviewRes, recordsRes] = await Promise.all([
      apiFetch<any>('/api/agent/overview'),
      apiFetch<any>('/api/affiliate/records')
    ])
    overview.value = overviewRes.data?.profile || overviewRes.data || {}
    records.value = recordsRes.data || []
  } finally {
    loading.value = false
    ready.value = true
  }
}
async function refresh() { await load(); notifySuccess('收益数据已刷新') }
</script>

<style scoped>
.ae { max-width: 1040px; }
.ae-head { display: flex; align-items: flex-end; justify-content: space-between; gap: 16px; margin-bottom: 22px; }
.ae-head h1 { margin: 0 0 4px; color: var(--ds-heading); font-size: 22px; font-weight: 760; line-height: 1.1; }
.ae-head p { margin: 0; color: var(--ds-muted); font-size: 13px; }
.ae-ghost { display: inline-flex; align-items: center; gap: 7px; min-height: 40px; padding: 0 16px; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control); background: var(--ds-surface); color: var(--ds-text); font-size: 13px; font-weight: 720; cursor: pointer; transition: background var(--ds-motion) var(--ds-ease), border-color var(--ds-motion) var(--ds-ease); }
.ae-ghost:hover { background: var(--ds-surface-2); }

.ae-stats { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 14px; margin-bottom: 18px; }
.ae-stat { border: 1px solid var(--ds-border); border-radius: var(--ds-radius-card); background: var(--ds-surface); padding: 18px; transition: transform var(--ds-motion) var(--ds-ease), box-shadow var(--ds-motion) var(--ds-ease); }
.ae-stat:hover { transform: translateY(-2px); box-shadow: var(--ds-shadow-lg); }
.ae-stat__top { display: flex; align-items: center; justify-content: space-between; margin-bottom: 10px; color: var(--ds-accent); }
.ae-stat__top span { color: var(--ds-muted); font-size: 12px; }
.ae-stat__value { color: var(--ds-heading); font-size: 24px; font-weight: 800; margin-bottom: 4px; font-variant-numeric: tabular-nums; }
.ae-stat__sub { display: inline-flex; align-items: center; gap: 3px; color: var(--ds-muted); font-size: 12px; }
.ae-stat__sub.up { color: var(--ds-success); }

.ae-card { border: 1px solid var(--ds-border); border-radius: var(--ds-radius-card); background: var(--ds-surface); padding: 18px; margin-bottom: 18px; transition: transform var(--ds-motion) var(--ds-ease), box-shadow var(--ds-motion) var(--ds-ease); }
.ae-card:not(.ae-table-card):hover { transform: translateY(-2px); box-shadow: var(--ds-shadow-lg); }
.ae-card__head { display: flex; align-items: flex-start; justify-content: space-between; gap: 12px; margin-bottom: 18px; }
.ae-card__head.pad { margin: 0; padding: 16px 18px; border-bottom: 1px solid var(--ds-border); }
.ae-card__head strong { color: var(--ds-heading); font-size: 15px; font-weight: 740; }
.ae-card__head span { display: block; margin-top: 4px; color: var(--ds-muted); font-size: 12px; }
.ae-legend { display: inline-flex; align-items: center; gap: 6px; color: var(--ds-muted); font-size: 12px; }
.ae-legend i { width: 11px; height: 11px; border-radius: 3px; margin-left: 8px; display: inline-block; }
.ae-legend__gold { background: var(--ds-accent); }
.ae-legend__green { background: var(--ds-success); }

.ae-bars { display: flex; align-items: flex-end; justify-content: space-around; gap: 12px; height: 196px; padding-top: 8px; }
.ae-chart-empty {
  display: grid;
  justify-items: center;
  align-content: center;
  gap: 6px;
  min-height: 196px;
  padding: 18px;
  text-align: center;
  color: var(--ds-muted);
}
.ae-chart-empty svg { color: var(--ds-subtle); }
.ae-chart-empty strong { color: var(--ds-heading); font-size: 13px; font-weight: 720; }
.ae-chart-empty span { font-size: 12px; line-height: 1.6; max-width: 280px; }
.ae-bargroup { display: flex; flex-direction: column; align-items: center; gap: 8px; flex: 1; }
.ae-barpair { display: flex; align-items: flex-end; gap: 4px; height: 160px; }
.ae-bar { width: 16px; border-radius: 4px 4px 0 0; display: block; }
.ae-bar.gold { background: var(--ds-accent); }
.ae-bar.green { background: var(--ds-success); }
.ae-bargroup small { color: var(--ds-subtle); font-size: 11px; }

.ae-table-card { padding: 0; overflow-x: auto; }
.ae-tag { color: var(--ds-muted); font-size: 12px; font-weight: 700; background: var(--ds-surface-2); padding: 3px 10px; border-radius: 999px; }
.ae-table { width: 100%; min-width: 640px; border-collapse: collapse; }
.ae-table thead tr { background: var(--ds-bg-soft); border-bottom: 1px solid var(--ds-border); }
.ae-table th { padding: 12px 18px; text-align: left; color: var(--ds-muted); font-size: 12px; font-weight: 760; }
.ae-table th.r, .ae-table td.r { text-align: right; }
.ae-table th.c, .ae-table td.c { text-align: center; }
.ae-table td { padding: 12px 18px; font-size: 13px; color: var(--ds-text); border-bottom: 1px solid var(--ds-border); }
.ae-table tbody tr:last-child td { border-bottom: 0; }
.ae-table tbody tr:hover { background: var(--ds-bg-soft); }
.ae-client { display: flex; align-items: center; gap: 9px; }
.ae-avatar { display: inline-flex; align-items: center; justify-content: center; width: 28px; height: 28px; border-radius: 999px; background: var(--ds-surface-2); color: var(--ds-muted); font-size: 12px; font-weight: 700; }
.ae-client strong { color: var(--ds-heading); font-weight: 700; }
.ae-muted { color: var(--ds-muted); }
.ae-gold { color: var(--ds-accent-strong); font-weight: 700; font-variant-numeric: tabular-nums; }
.ae-badge { display: inline-flex; padding: 3px 10px; border-radius: 999px; font-size: 12px; font-weight: 700; }
.ae-badge.ok { background: var(--ds-success-soft); color: var(--ds-success); }
.ae-badge.warn { background: var(--ds-accent-soft); color: var(--ds-accent-strong); }
.ae-badge.err { background: var(--ds-danger-soft); color: var(--ds-danger); }
.ae-empty { text-align: center; color: var(--ds-muted); padding: 32px; }
.ae-more { width: 100%; min-height: 40px; border: 0; border-top: 1px solid var(--ds-border); background: var(--ds-surface); color: var(--ds-text); font-size: 13px; font-weight: 700; cursor: pointer; transition: background var(--ds-motion) var(--ds-ease); }
.ae-more:hover { background: var(--ds-surface-2); }

.ae-settle { display: flex; align-items: center; justify-content: space-between; gap: 16px; padding: 18px 22px; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-card); background: var(--ds-surface); }
.ae-settle__title { color: var(--ds-heading); font-size: 14px; font-weight: 700; margin-bottom: 3px; }
.ae-settle__desc { color: var(--ds-muted); font-size: 13px; }
.ae-settle__desc strong { color: var(--ds-accent-strong); font-size: 15px; font-weight: 800; font-variant-numeric: tabular-nums; }
.ae-settle__btn { display: inline-flex; align-items: center; min-height: 42px; padding: 0 20px; border-radius: var(--ds-radius-control); background: var(--ds-primary); color: var(--ds-primary-text); font-size: 14px; font-weight: 760; text-decoration: none; transition: background var(--ds-motion) var(--ds-ease); }
.ae-settle__btn:hover { background: var(--ds-primary-hover); transform: none; }

@media (max-width: 1040px) { .ae-stats { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
</style>

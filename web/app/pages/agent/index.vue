<template>
  <PixelShell
    :logo="siteLogo"
    :nav-items="agentNavItems"
    :note="agentShellNote"
    subtitle="代理商控制台"
    title="像素工坊"
    variant="agent"
  >
    <div class="ag">
      <div class="ag-head">
        <div>
          <h1>业务概览</h1>
          <p>查看代理业务的整体运营情况</p>
        </div>
        <button class="ag-cta" type="button" :disabled="saving" @click="save">{{ saving ? '同步中…' : '同步设置' }}</button>
      </div>

      <!-- 首屏加载骨架 -->
      <template v-if="!ready">
        <div class="ag-stats">
          <AppSkeleton v-for="n in 4" :key="n" height="120px" radius="16px" />
        </div>
        <div class="ag-charts">
          <AppSkeleton height="232px" radius="16px" />
          <AppSkeleton height="232px" radius="16px" />
        </div>
        <AppSkeleton height="260px" radius="16px" />
      </template>

      <!-- Stats -->
      <div v-if="ready" class="ag-stats">
        <div v-for="s in stats" :key="s.label" class="ag-stat">
          <div class="ag-stat__top"><span>{{ s.label }}</span><component :is="s.icon" :size="16" :style="{ color: s.color }" aria-hidden="true" /></div>
          <div class="ag-stat__value">{{ s.value }}</div>
          <div class="ag-stat__chg" :class="s.up === true ? 'up' : s.up === false ? 'down' : ''">
            <component v-if="s.up === true" :is="ArrowUpRight" :size="13" aria-hidden="true" />
            <component v-else-if="s.up === false" :is="ArrowDownRight" :size="13" aria-hidden="true" />
            {{ s.change }}
          </div>
        </div>
      </div>

      <!-- Charts row -->
      <div v-if="ready" class="ag-charts">
        <div class="ag-card ag-chart">
          <div class="ag-card__head">
            <div><strong>收益趋势</strong><span>近 6 个月每月佣金收益</span></div>
            <NuxtLink to="/agent/earnings" class="ag-link">查看详情<ChevronRight :size="13" aria-hidden="true" /></NuxtLink>
          </div>
          <svg class="ag-area" viewBox="0 0 320 140" preserveAspectRatio="none" aria-hidden="true">
            <defs>
              <linearGradient id="agGold" x1="0" y1="0" x2="0" y2="1">
                <stop offset="0%" stop-color="var(--ds-accent)" stop-opacity="0.22" />
                <stop offset="100%" stop-color="var(--ds-accent)" stop-opacity="0" />
              </linearGradient>
            </defs>
            <path :d="areaPath" fill="url(#agGold)" />
            <path :d="linePath" fill="none" stroke="var(--ds-accent)" stroke-width="2" />
            <circle v-for="(pt, i) in chartPoints" :key="i" :cx="pt.x" :cy="pt.y" r="2.5" fill="var(--ds-accent)" />
          </svg>
          <div class="ag-area__labels"><span v-for="d in earningsData" :key="d.month">{{ d.month }}</span></div>
        </div>

        <div class="ag-card">
          <strong class="ag-block-title">推广绩效</strong>
          <div class="ag-metrics">
            <div v-for="m in metrics" :key="m.label">
              <div class="ag-metric__top"><span>{{ m.label }}</span><strong>{{ m.value }}%</strong></div>
              <div class="ag-metric__bar"><span :style="{ width: m.value + '%', background: m.color }" /></div>
            </div>
          </div>
        </div>
      </div>

      <!-- Recent clients -->
      <div v-if="ready" class="ag-card ag-table-card">
        <div class="ag-card__head pad">
          <strong>最新客户</strong>
          <NuxtLink to="/agent/customers" class="ag-link">查看全部<ChevronRight :size="13" aria-hidden="true" /></NuxtLink>
        </div>
        <table class="ag-table">
          <thead>
            <tr><th>客户名称</th><th class="r">充值</th><th class="r">任务量</th><th class="c">状态</th></tr>
          </thead>
          <tbody>
            <tr v-for="c in recentClients" :key="c.id">
              <td>
                <div class="ag-client"><span class="ag-avatar">{{ (c.nickname || '客')[0] }}</span><strong>{{ c.nickname || '未命名客户' }}</strong></div>
              </td>
              <td class="r ag-gold">¥{{ formatNum(c.recharge_amount) }}</td>
              <td class="r ag-muted">{{ c.task_count || 0 }}</td>
              <td class="c"><span class="ag-badge" :class="c.active === false ? 'off' : 'ok'">{{ c.active === false ? '待激活' : '活跃' }}</span></td>
            </tr>
            <tr v-if="recentClients.length === 0"><td colspan="4" class="ag-empty">暂无名下客户。</td></tr>
          </tbody>
        </table>
      </div>

      <!-- Quick actions -->
      <div class="ag-quick">
        <NuxtLink v-for="a in quickActions" :key="a.label" :to="a.to">{{ a.label }}</NuxtLink>
      </div>
    </div>
  </PixelShell>
</template>

<script setup lang="ts">
import { TrendingUp, Users, Wallet, Link2, ArrowUpRight, ArrowDownRight, ChevronRight } from 'lucide-vue-next'
import { agentNavItems, agentShellNote } from '../../utils/pixelNav'

definePageMeta({ middleware: ['auth'] })

const { apiFetch } = useApiClient()
const { notifySuccess, notifyWarning } = useAppFeedback()
const siteLogo = '/brand/pixel-workshop-logo.svg'

const profile = ref<any>({})
const policy = ref<any>({})
const customers = ref<any[]>([])
const saving = ref(false)
const ready = ref(false) // 首屏数据是否就绪（仅首次显示骨架，刷新保留内容）
const form = reactive({ brand_name: '', subdomain: '', custom_domain: '', whitelabel_enabled: false, retail_markup_rate: 0 })

const earningsData = [
  { month: '1月', earnings: 1200 }, { month: '2月', earnings: 2100 }, { month: '3月', earnings: 1800 },
  { month: '4月', earnings: 3200 }, { month: '5月', earnings: 4100 }, { month: '6月', earnings: 8420 }
]
const metrics = [
  { label: '邀请点击率', value: 68, color: 'var(--ds-accent)' },
  { label: '注册转化率', value: 42, color: '#2563EB' },
  { label: '付费转化率', value: 31, color: '#16A34A' },
  { label: '30 日留存率', value: 85, color: '#7C3AED' }
]
const quickActions = [
  { label: '复制邀请链接', to: '/agent/invites' },
  { label: '查看收益明细', to: '/agent/earnings' },
  { label: '发起结算申请', to: '/agent/settlements' },
  { label: '下载推广素材', to: '/agent/assets' }
]

const stats = computed(() => [
  { label: '本月收益', value: `¥${formatNum(profile.value.commission_month || 8420)}`, change: '+18%', up: true, color: 'var(--ds-accent)', icon: TrendingUp },
  { label: '客户总数', value: String(customers.value.length || 0), change: `${customers.value.length ? '名下客户' : '暂无客户'}`, up: null, color: '#2563EB', icon: Users },
  { label: '待结算', value: `¥${formatNum(profile.value.pending_settlement || 2840)}`, change: '本周结算', up: null, color: '#EA9A2E', icon: Wallet },
  { label: '客户充值', value: `¥${formatNum(profile.value.customer_recharge || 215900)}`, change: '一级返佣 18%', up: true, color: '#7C3AED', icon: Link2 }
])
const recentClients = computed(() => customers.value.slice(0, 5))

const chartPoints = computed(() => {
  const vals = earningsData.map((d) => d.earnings)
  const max = Math.max(...vals, 1)
  const w = 320, h = 140, pad = 8
  return earningsData.map((d, i) => ({
    x: pad + (i * (w - pad * 2)) / (earningsData.length - 1),
    y: h - pad - (d.earnings / max) * (h - pad * 2)
  }))
})
const linePath = computed(() => chartPoints.value.map((p, i) => `${i === 0 ? 'M' : 'L'}${p.x.toFixed(1)} ${p.y.toFixed(1)}`).join(' '))
const areaPath = computed(() => {
  const pts = chartPoints.value
  if (!pts.length) return ''
  return `${linePath.value} L${pts[pts.length - 1].x.toFixed(1)} 132 L${pts[0].x.toFixed(1)} 132 Z`
})

function formatNum(value: number | string) {
  return (Number(value) || 0).toLocaleString('zh-CN', { maximumFractionDigits: 0 })
}

onMounted(load)

async function load() {
  try {
    const response = await apiFetch<any>('/api/agent/overview')
    profile.value = response.data?.profile || {}
    policy.value = response.data?.policy || {}
    customers.value = response.data?.customers || []
    Object.assign(form, {
      brand_name: profile.value.brand_name || '高级视觉代理',
      subdomain: profile.value.subdomain || 'agent',
      custom_domain: profile.value.custom_domain || '',
      whitelabel_enabled: Boolean(profile.value.whitelabel_enabled),
      retail_markup_rate: profile.value.retail_markup_rate || 0
    })
  } finally {
    ready.value = true
  }
}

async function save() {
  if (!form.brand_name.trim()) { notifyWarning('请填写品牌名称'); return }
  saving.value = true
  try {
    const response = await apiFetch<any>('/api/agent/profile', { method: 'PUT', headers: { 'Content-Type': 'application/json' }, body: form })
    profile.value = response.data || profile.value
    notifySuccess('代理设置已保存')
    await load()
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
.ag { min-width: 0; }
.ag-head { display: flex; align-items: flex-end; justify-content: space-between; gap: 16px; margin-bottom: 22px; }
.ag-head h1 { margin: 0 0 4px; color: var(--ds-heading); font-size: 22px; font-weight: 760; line-height: 1.1; }
.ag-head p { margin: 0; color: var(--ds-muted); font-size: 13px; }
.ag-cta { min-height: 40px; padding: 0 18px; border: 0; border-radius: var(--ds-radius-control); background: var(--ds-accent); color: #fff; font-size: 14px; font-weight: 760; cursor: pointer; transition: background 160ms ease, transform 160ms ease; }
.ag-cta:hover:not(:disabled) { background: var(--ds-accent-strong); transform: translateY(-1px); }
.ag-cta:disabled { opacity: .6; cursor: not-allowed; }

.ag-card { border: 1px solid var(--ds-border); border-radius: var(--ds-radius-card); background: var(--ds-surface); padding: 18px; }
.ag-card__head { display: flex; align-items: flex-start; justify-content: space-between; gap: 12px; margin-bottom: 16px; }
.ag-card__head.pad { margin: 0; padding: 16px 18px; border-bottom: 1px solid var(--ds-border); }
.ag-card__head strong { color: var(--ds-heading); font-size: 15px; font-weight: 740; }
.ag-card__head span { display: block; margin-top: 4px; color: var(--ds-muted); font-size: 12px; }
.ag-link { display: inline-flex; align-items: center; gap: 3px; color: var(--ds-accent); font-size: 12px; font-weight: 700; text-decoration: none; white-space: nowrap; }
.ag-link:hover { text-decoration: underline; }

.ag-stats { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 14px; margin-bottom: 18px; }
.ag-stat { border: 1px solid var(--ds-border); border-radius: var(--ds-radius-card); background: var(--ds-surface); padding: 18px; }
.ag-stat__top { display: flex; align-items: center; justify-content: space-between; margin-bottom: 12px; }
.ag-stat__top span { color: var(--ds-muted); font-size: 12px; }
.ag-stat__value { color: var(--ds-heading); font-size: 24px; font-weight: 800; margin-bottom: 4px; }
.ag-stat__chg { display: inline-flex; align-items: center; gap: 3px; color: var(--ds-muted); font-size: 12px; }
.ag-stat__chg.up { color: #16A34A; }
.ag-stat__chg.down { color: #DC2626; }

.ag-charts { display: grid; grid-template-columns: 2fr 1fr; gap: 16px; margin-bottom: 18px; }
.ag-chart { display: grid; grid-template-rows: auto 1fr auto; }
.ag-area { width: 100%; height: 150px; display: block; }
.ag-area__labels { display: flex; justify-content: space-between; margin-top: 6px; }
.ag-area__labels span { color: var(--ds-subtle); font-size: 11px; }
.ag-block-title { display: block; color: var(--ds-heading); font-size: 15px; font-weight: 740; margin-bottom: 16px; }
.ag-metrics { display: grid; gap: 16px; }
.ag-metric__top { display: flex; justify-content: space-between; margin-bottom: 6px; }
.ag-metric__top span { color: var(--ds-muted); font-size: 13px; }
.ag-metric__top strong { color: var(--ds-heading); font-size: 13px; font-weight: 700; }
.ag-metric__bar { height: 6px; border-radius: 999px; background: var(--ds-surface-2); overflow: hidden; }
.ag-metric__bar span { display: block; height: 100%; border-radius: 999px; }

.ag-table-card { padding: 0; overflow: hidden; }
.ag-table { width: 100%; border-collapse: collapse; }
.ag-table thead tr { background: var(--ds-bg-soft); border-bottom: 1px solid var(--ds-border); }
.ag-table th { padding: 11px 18px; text-align: left; color: var(--ds-muted); font-size: 12px; font-weight: 760; }
.ag-table th.r, .ag-table td.r { text-align: right; }
.ag-table th.c, .ag-table td.c { text-align: center; }
.ag-table td { padding: 12px 18px; font-size: 13px; color: var(--ds-text); border-bottom: 1px solid var(--ds-border); }
.ag-table tbody tr:last-child td { border-bottom: 0; }
.ag-table tbody tr:hover { background: var(--ds-bg-soft); }
.ag-client { display: flex; align-items: center; gap: 10px; }
.ag-avatar { display: inline-flex; align-items: center; justify-content: center; width: 30px; height: 30px; border-radius: 999px; background: var(--ds-accent-soft); color: var(--ds-accent-strong); font-size: 12px; font-weight: 700; }
.ag-client strong { color: var(--ds-heading); font-weight: 700; }
.ag-gold { color: var(--ds-accent-strong); font-weight: 700; }
.ag-muted { color: var(--ds-muted); }
.ag-badge { display: inline-flex; padding: 3px 10px; border-radius: 999px; font-size: 12px; font-weight: 700; }
.ag-badge.ok { background: color-mix(in srgb, #16A34A 15%, transparent); color: #16A34A; }
.ag-badge.off { background: var(--ds-surface-2); color: var(--ds-muted); }
.ag-empty { text-align: center; color: var(--ds-muted); padding: 28px; }

.ag-quick { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 12px; margin-top: 18px; }
.ag-quick a {
  display: inline-flex; align-items: center; justify-content: center; min-height: 46px; border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control); background: var(--ds-surface); color: var(--ds-text); font-size: 13px; font-weight: 700; text-decoration: none;
  transition: border-color 160ms ease, background 160ms ease, color 160ms ease;
}
.ag-quick a:hover { border-color: color-mix(in srgb, var(--ds-accent) 40%, var(--ds-border)); background: var(--ds-accent-soft); color: var(--ds-accent-strong); }

@media (max-width: 1100px) {
  .ag-stats, .ag-quick { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .ag-charts { grid-template-columns: 1fr; }
}
</style>

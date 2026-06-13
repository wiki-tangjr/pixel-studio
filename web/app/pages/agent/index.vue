<template>
  <PixelShell
    :logo="siteLogo"
    :nav-items="agentNavItems"
    :note="agentShellNote"
    subtitle="代理商控制台"
    title="像素群岛"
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

      <!-- Charts row（趋势/绩效后端尚未提供统计接口，不展示伪造数据，给出诚实空态） -->
      <div v-if="ready" class="ag-charts">
        <div class="ag-card ag-chart">
          <div class="ag-card__head">
            <div><strong>收益趋势</strong><span>近 6 个月每月佣金收益</span></div>
            <NuxtLink to="/agent/earnings" class="ag-link">查看详情<ChevronRight :size="13" aria-hidden="true" /></NuxtLink>
          </div>
          <div class="ag-chart-empty">
            <TrendingUp :size="22" aria-hidden="true" />
            <strong>暂无趋势数据</strong>
            <span>产生结算记录后，这里会展示按月汇总的真实收益走势。</span>
          </div>
        </div>

        <div class="ag-card">
          <strong class="ag-block-title">推广绩效</strong>
          <div class="ag-chart-empty">
            <Users :size="22" aria-hidden="true" />
            <strong>暂无统计数据</strong>
            <span>邀请链接产生访问与注册后，这里会展示真实转化漏斗。</span>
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
import { TrendingUp, Users, Wallet, Coins, ArrowUpRight, ArrowDownRight, ChevronRight } from 'lucide-vue-next'
import { agentNavItems, agentShellNote } from '../../utils/pixelNav'

definePageMeta({ middleware: ['auth'] })

const { apiFetch } = useApiClient()
const { notifySuccess, notifyWarning } = useAppFeedback()
const siteLogo = '/brand/pixel-islands-logo.svg'

const profile = ref<any>({})
const policy = ref<any>({})
const customers = ref<any[]>([])
const saving = ref(false)
const ready = ref(false) // 首屏数据是否就绪（仅首次显示骨架，刷新保留内容）
const form = reactive({ brand_name: '', subdomain: '', custom_domain: '', whitelabel_enabled: false, retail_markup_rate: 0 })

const quickActions = [
  { label: '复制邀请链接', to: '/agent/invites' },
  { label: '查看收益明细', to: '/agent/earnings' },
  { label: '发起结算申请', to: '/agent/settlements' },
  { label: '下载推广素材', to: '/agent/assets' }
]

/* 统计卡只展示后端真实数据；不得用假数字兜底（2026-06 审查整改） */
const stats = computed(() => [
  { label: '本月收益', value: `¥${formatNum(profile.value.commission_month || 0)}`, change: '', up: null, color: 'var(--ds-accent)', icon: TrendingUp },
  { label: '客户总数', value: String(customers.value.length || 0), change: `${customers.value.length ? '名下客户' : '暂无客户'}`, up: null, color: 'var(--ds-accent)', icon: Users },
  { label: '待结算', value: `¥${formatNum(profile.value.pending_settlement || 0)}`, change: '', up: null, color: 'var(--ds-accent)', icon: Wallet },
  { label: '客户充值', value: `¥${formatNum(profile.value.customer_recharge || 0)}`, change: '', up: null, color: 'var(--ds-accent)', icon: Coins }
])
const recentClients = computed(() => customers.value.slice(0, 5))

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
.ag-cta { min-height: 40px; padding: 0 18px; border: 0; border-radius: var(--ds-radius-control); background: var(--ds-primary); color: var(--ds-primary-text); font-size: 14px; font-weight: 760; cursor: pointer; transition: background var(--ds-motion) var(--ds-ease); }
.ag-cta:hover:not(:disabled) { background: var(--ds-primary-hover); transform: none; }
.ag-cta:disabled { opacity: .6; cursor: not-allowed; }

.ag-card { border: 1px solid var(--ds-border); border-radius: var(--ds-radius-card); background: var(--ds-surface); padding: 18px; transition: transform var(--ds-motion) var(--ds-ease), box-shadow var(--ds-motion) var(--ds-ease); }
.ag-card:not(.ag-table-card):hover { transform: translateY(-2px); box-shadow: var(--ds-shadow-lg); }
.ag-card__head { display: flex; align-items: flex-start; justify-content: space-between; gap: 12px; margin-bottom: 16px; }
.ag-card__head.pad { margin: 0; padding: 16px 18px; border-bottom: 1px solid var(--ds-border); }
.ag-card__head strong { color: var(--ds-heading); font-size: 15px; font-weight: 740; }
.ag-card__head span { display: block; margin-top: 4px; color: var(--ds-muted); font-size: 12px; }
.ag-link { display: inline-flex; align-items: center; gap: 3px; color: var(--ds-accent); font-size: 12px; font-weight: 700; text-decoration: none; white-space: nowrap; }
.ag-link:hover { text-decoration: underline; }

.ag-stats { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 14px; margin-bottom: 18px; }
.ag-stat { border: 1px solid var(--ds-border); border-radius: var(--ds-radius-card); background: var(--ds-surface); padding: 18px; transition: transform var(--ds-motion) var(--ds-ease), box-shadow var(--ds-motion) var(--ds-ease); }
.ag-stat:hover { transform: translateY(-2px); box-shadow: var(--ds-shadow-lg); }
.ag-stat__top { display: flex; align-items: center; justify-content: space-between; margin-bottom: 12px; }
.ag-stat__top span { color: var(--ds-muted); font-size: 12px; }
.ag-stat__value { color: var(--ds-heading); font-size: 24px; font-weight: 800; margin-bottom: 4px; font-variant-numeric: tabular-nums; }
.ag-stat__chg { display: inline-flex; align-items: center; gap: 3px; color: var(--ds-muted); font-size: 12px; }
.ag-stat__chg.up { color: var(--ds-success); }
.ag-stat__chg.down { color: var(--ds-danger); }

.ag-charts { display: grid; grid-template-columns: 2fr 1fr; gap: 16px; margin-bottom: 18px; }
.ag-chart { display: grid; grid-template-rows: auto 1fr; }
.ag-block-title { display: block; color: var(--ds-heading); font-size: 15px; font-weight: 740; margin-bottom: 16px; }
.ag-chart-empty {
  display: grid;
  justify-items: center;
  align-content: center;
  gap: 6px;
  min-height: 150px;
  padding: 18px;
  text-align: center;
  color: var(--ds-muted);
}
.ag-chart-empty svg { color: var(--ds-subtle); }
.ag-chart-empty strong { color: var(--ds-heading); font-size: 13px; font-weight: 720; }
.ag-chart-empty span { font-size: 12px; line-height: 1.6; max-width: 260px; }

.ag-table-card { padding: 0; overflow: hidden; }
.ag-table { width: 100%; border-collapse: collapse; }
.ag-table thead tr { background: var(--ds-bg-soft); border-bottom: 1px solid var(--ds-border); }
.ag-table th { padding: 12px 18px; text-align: left; color: var(--ds-muted); font-size: 12px; font-weight: 760; }
.ag-table th.r, .ag-table td.r { text-align: right; }
.ag-table th.c, .ag-table td.c { text-align: center; }
.ag-table td { padding: 12px 18px; font-size: 13px; color: var(--ds-text); border-bottom: 1px solid var(--ds-border); }
.ag-table tbody tr:last-child td { border-bottom: 0; }
.ag-table tbody tr:hover { background: var(--ds-bg-soft); }
.ag-client { display: flex; align-items: center; gap: 10px; }
.ag-avatar { display: inline-flex; align-items: center; justify-content: center; width: 30px; height: 30px; border-radius: 999px; background: var(--ds-accent-soft); color: var(--ds-accent-strong); font-size: 12px; font-weight: 700; }
.ag-client strong { color: var(--ds-heading); font-weight: 700; }
.ag-gold { color: var(--ds-accent-strong); font-weight: 700; font-variant-numeric: tabular-nums; }
.ag-muted { color: var(--ds-muted); }
.ag-badge { display: inline-flex; padding: 3px 10px; border-radius: 999px; font-size: 12px; font-weight: 700; }
.ag-badge.ok { background: var(--ds-success-soft); color: var(--ds-success); }
.ag-badge.off { background: var(--ds-surface-2); color: var(--ds-muted); }
.ag-empty { text-align: center; color: var(--ds-muted); padding: 28px; }

.ag-quick { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 12px; margin-top: 18px; }
.ag-quick a {
  display: inline-flex; align-items: center; justify-content: center; min-height: 46px; border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control); background: var(--ds-surface); color: var(--ds-text); font-size: 13px; font-weight: 700; text-decoration: none;
  transition: border-color var(--ds-motion) var(--ds-ease), background var(--ds-motion) var(--ds-ease), color var(--ds-motion) var(--ds-ease);
}
.ag-quick a:hover { border-color: color-mix(in srgb, var(--ds-accent) 40%, var(--ds-border)); background: var(--ds-accent-soft); color: var(--ds-accent-strong); }

@media (max-width: 1100px) {
  .ag-stats, .ag-quick { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .ag-charts { grid-template-columns: 1fr; }
}
</style>

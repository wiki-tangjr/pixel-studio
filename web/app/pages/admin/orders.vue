<template>
  <PixelShell
    :logo="siteLogo"
    :nav-items="adminNavItems"
    :note="adminShellNote"
    brand-to="/admin"
    subtitle="订单管理"
    title="像素群岛"
    variant="admin"
  >
    <div class="ao">
      <div class="ao-head">
        <div>
          <h1>订单管理</h1>
          <p>统一查看充值订单与支付状态</p>
        </div>
        <button class="ao-ghost" type="button" :disabled="loading" @click="refresh">{{ loading ? '刷新中…' : '刷新' }}</button>
      </div>

      <div class="ao-stats">
        <div class="ao-stat"><div class="ao-stat__label">订单总数</div><div class="ao-stat__value">{{ formatNum(orders.length) }}</div><div class="ao-stat__sub">全部渠道</div></div>
        <div class="ao-stat"><div class="ao-stat__label">已支付金额</div><div class="ao-stat__value">¥{{ formatNum(paidAmount) }}</div><div class="ao-stat__sub">{{ paidCount }} 笔已支付</div></div>
        <div class="ao-stat"><div class="ao-stat__label">待支付</div><div class="ao-stat__value">{{ formatNum(pendingCount) }}</div><div class="ao-stat__sub">等待回调</div></div>
        <div class="ao-stat"><div class="ao-stat__label">发放积分</div><div class="ao-stat__value">{{ formatNum(paidCredits) }}</div><div class="ao-stat__sub">已支付订单合计</div></div>
      </div>

      <div class="ao-toolbar">
        <label class="ao-search"><Search :size="16" aria-hidden="true" /><input v-model="search" type="text" placeholder="搜索订单号..." aria-label="搜索订单" /></label>
        <select v-model="statusFilter" class="ao-select" aria-label="按状态筛选">
          <option value="all">全部状态</option><option value="paid">已支付</option><option value="pending">待支付</option><option value="failed">支付失败</option><option value="canceled">已取消</option>
        </select>
      </div>

      <div class="ao-table-wrap">
        <table class="ao-table">
          <thead>
            <tr><th>订单号</th><th>用户</th><th>渠道</th><th class="r">金额</th><th class="r">积分</th><th class="c">状态</th><th>时间</th></tr>
          </thead>
          <tbody>
            <!-- 首屏加载骨架行 -->
            <template v-if="!ready">
              <tr v-for="n in 8" :key="`sk-${n}`">
                <td colspan="7"><AppSkeleton height="20px" radius="8px" /></td>
              </tr>
            </template>
            <template v-else>
              <tr v-for="o in visible" :key="o.id">
                <td><span class="ao-mono">{{ shortNo(o.order_no) }}</span></td>
                <td class="ao-muted">#{{ o.user_id }}</td>
                <td class="ao-muted">{{ providerLabel(o.provider_id) }}</td>
                <td class="r"><strong>¥{{ o.amount }}</strong></td>
                <td class="r ao-gold">+{{ formatNum(o.credits) }}</td>
                <td class="c"><span class="ao-badge" :class="statusClass(o.status)">{{ statusLabel(o.status) }}</span></td>
                <td class="ao-muted ao-nowrap">{{ formatDate(o.created_at) }}</td>
              </tr>
              <tr v-if="filtered.length === 0"><td colspan="7" class="ao-empty">暂无订单。</td></tr>
            </template>
          </tbody>
        </table>
      </div>
      <div class="ao-foot">
        <span>共 {{ filtered.length }} 条记录</span>
        <button v-if="filtered.length > pageSize" class="ao-ghost" type="button" @click="showAll = !showAll">{{ showAll ? '收起' : `查看全部 ${filtered.length} 条` }}</button>
      </div>
    </div>
  </PixelShell>
</template>

<script setup lang="ts">
import { Search } from 'lucide-vue-next'
import { adminNavItems, adminShellNote } from '../../utils/pixelNav'

definePageMeta({ middleware: ['admin'] })

const { apiFetch } = useApiClient()
const siteLogo = '/brand/pixel-islands-logo.svg'

const orders = ref<any[]>([])
const loading = ref(false)
const ready = ref(false) // 首屏数据是否就绪（仅首次显示骨架，刷新保留内容）
const search = ref('')
const statusFilter = ref('all')
const showAll = ref(false)
const pageSize = 15

const paidOrders = computed(() => orders.value.filter((o) => o.status === 'paid'))
const paidAmount = computed(() => paidOrders.value.reduce((s, o) => s + Number(o.amount || 0), 0))
const paidCredits = computed(() => paidOrders.value.reduce((s, o) => s + Number(o.credits || 0), 0))
const paidCount = computed(() => paidOrders.value.length)
const pendingCount = computed(() => orders.value.filter((o) => o.status === 'pending').length)
const filtered = computed(() => {
  const kw = search.value.trim().toLowerCase()
  return orders.value.filter((o) => {
    if (statusFilter.value !== 'all' && o.status !== statusFilter.value) return false
    return !kw || String(o.order_no || '').toLowerCase().includes(kw)
  })
})
const visible = computed(() => showAll.value ? filtered.value : filtered.value.slice(0, pageSize))

function formatNum(v: number) { return (Number(v) || 0).toLocaleString('zh-CN') }
function providerLabel(v: string) { return ({ yipay: '易支付', alipay: '支付宝', wechat_pay: '微信支付', stripe: 'Stripe' } as Record<string, string>)[v] || v || '—' }
function statusLabel(v: string) { return ({ pending: '待支付', paid: '已支付', failed: '支付失败', canceled: '已取消', refunded: '已退款' } as Record<string, string>)[v] || v || '—' }
function statusClass(v: string) { return v === 'paid' ? 'ok' : v === 'pending' ? 'warn' : v === 'failed' ? 'err' : 'off' }
function shortNo(v: string) { const t = String(v || ''); return t.length <= 22 ? t : `${t.slice(0, 14)}…${t.slice(-5)}` }
function formatDate(v: string) { if (!v) return '—'; const d = new Date(v); return Number.isNaN(d.getTime()) ? '—' : d.toLocaleString('zh-CN', { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit' }) }

onMounted(load)
async function load() {
  loading.value = true
  try {
    const response = await apiFetch<any>('/api/admin/orders')
    orders.value = response.data?.items || response.data || []
  } finally {
    loading.value = false
    ready.value = true
  }
}
async function refresh() { await load() }
</script>

<style scoped>
.ao { min-width: 0; }
.ao-head { display: flex; align-items: flex-end; justify-content: space-between; gap: 16px; margin-bottom: 22px; }
.ao-head h1 { margin: 0 0 4px; color: var(--ds-heading); font-size: 22px; font-weight: 760; line-height: 1.1; }
.ao-head p { margin: 0; color: var(--ds-muted); font-size: 13px; }
.ao-ghost { min-height: 38px; padding: 0 16px; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control); background: var(--ds-surface); color: var(--ds-text); font-size: 13px; font-weight: 720; cursor: pointer; }
.ao-ghost:hover { background: var(--ds-surface-2); }
.ao-stats { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 14px; margin-bottom: 18px; }
.ao-stat { border: 1px solid var(--ds-border); border-radius: var(--ds-radius-card); background: var(--ds-surface); padding: 16px 18px; }
.ao-stat__label { color: var(--ds-muted); font-size: 12px; margin-bottom: 6px; }
.ao-stat__value { color: var(--ds-heading); font-size: 22px; font-weight: 800; font-variant-numeric: tabular-nums; }
.ao-stat__sub { color: var(--ds-subtle); font-size: 12px; margin-top: 3px; }
.ao-toolbar { display: flex; align-items: center; gap: 12px; margin-bottom: 16px; }
.ao-search { display: flex; align-items: center; gap: 8px; width: 240px; min-height: 40px; padding: 0 12px; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control); background: var(--ds-bg-soft); color: var(--ds-muted); }
.ao-search:focus-within { border-color: color-mix(in srgb, var(--ds-accent) 46%, var(--ds-border)); background: var(--ds-surface); box-shadow: 0 0 0 4px color-mix(in srgb, var(--ds-accent) 10%, transparent); }
.ao-search input { flex: 1; min-width: 0; border: 0; background: transparent; outline: 0; color: var(--ds-text); font-size: 13px; font-weight: 600; }
.ao-select { min-height: 40px; padding: 0 12px; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control); background: var(--ds-surface); color: var(--ds-text); font-size: 13px; font-weight: 600; cursor: pointer; }
.ao-table-wrap { overflow-x: auto; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-card); background: var(--ds-surface); }
.ao-table { width: 100%; min-width: 720px; border-collapse: collapse; }
.ao-table thead tr { background: var(--ds-bg-soft); border-bottom: 1px solid var(--ds-border); }
.ao-table th { padding: 11px 16px; text-align: left; color: var(--ds-muted); font-size: 12px; font-weight: 760; }
.ao-table th.r, .ao-table td.r { text-align: right; }
.ao-table td.r { font-variant-numeric: tabular-nums; }
.ao-table th.c, .ao-table td.c { text-align: center; }
.ao-table td { padding: 12px 16px; font-size: 13px; color: var(--ds-text); border-bottom: 1px solid var(--ds-border); }
.ao-table tbody tr:last-child td { border-bottom: 0; }
.ao-table tbody tr { transition: background var(--ds-motion-fast) var(--ds-ease); }
.ao-table tbody tr:hover { background: var(--ds-bg-soft); }
.ao-mono { font-family: ui-monospace, SFMono-Regular, Menlo, monospace; color: var(--ds-muted); font-size: 12px; }
.ao-muted { color: var(--ds-muted); }
.ao-nowrap { white-space: nowrap; }
.ao-gold { color: var(--ds-accent-strong); font-weight: 700; }
.ao-badge { display: inline-flex; padding: 3px 10px; border-radius: 999px; font-size: 12px; font-weight: 700; }
.ao-badge.ok { background: var(--ds-success-soft); color: var(--ds-success); }
.ao-badge.warn { background: var(--ds-accent-soft); color: var(--ds-accent-strong); }
.ao-badge.err { background: var(--ds-danger-soft); color: var(--ds-danger); }
.ao-badge.off { background: var(--ds-surface-2); color: var(--ds-muted); }
.ao-empty { text-align: center; color: var(--ds-muted); padding: 36px; }
.ao-foot { display: flex; align-items: center; justify-content: space-between; padding: 12px 2px; color: var(--ds-muted); font-size: 13px; }
@media (max-width: 1100px) { .ao-stats { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
</style>

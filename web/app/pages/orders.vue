<template>
  <PixelShell
    :logo="siteLogo"
    :nav-items="userNavItems"
    :note="userShellNote"
    subtitle="订单记录"
    title="像素群岛"
    variant="user"
  >
    <div class="ord">
      <!-- Header -->
      <div class="ord-head">
        <div>
          <h1>订单记录</h1>
          <p>查看所有充值和积分记录</p>
        </div>
        <NuxtLink to="/billing" class="ord-cta"><CreditCard :size="15" aria-hidden="true" />充值购买</NuxtLink>
      </div>

      <!-- Summary cards -->
      <div class="ord-summary">
        <div class="ord-sum">
          <div class="ord-sum__label">当前余额</div>
          <div class="ord-sum__value">{{ formatPoints(wallet.balance) }} <small>{{ planUnit }}</small></div>
          <div class="ord-sum__sub">可用于创作、修复和放大</div>
        </div>
        <div class="ord-sum">
          <div class="ord-sum__label">累计消费</div>
          <div class="ord-sum__value">¥{{ formatPoints(totalSpent) }}</div>
          <div class="ord-sum__sub">共 {{ paidCount }} 笔已支付订单</div>
        </div>
        <div class="ord-sum">
          <div class="ord-sum__label">积分流水</div>
          <div class="ord-sum__value">{{ transactions.length }}</div>
          <div class="ord-sum__sub">入账、消耗与退款记录</div>
        </div>
      </div>

      <!-- Toolbar -->
      <div class="ord-toolbar">
        <label class="ord-search">
          <Search :size="16" aria-hidden="true" />
          <input v-model="search" type="text" placeholder="搜索订单号..." />
        </label>
        <select v-model="statusFilter" class="ord-select">
          <option value="all">全部状态</option>
          <option value="pending">待支付</option>
          <option value="paid">已支付</option>
          <option value="failed">支付失败</option>
          <option value="canceled">已取消</option>
        </select>
        <button class="ord-ghost" type="button" @click="load"><RefreshCw :size="15" aria-hidden="true" />刷新</button>
      </div>

      <!-- Orders table -->
      <div class="ord-table">
        <table>
          <thead>
            <tr>
              <th>订单号</th>
              <th>商品</th>
              <th class="ord-r">金额</th>
              <th class="ord-c">状态</th>
              <th>支付方式</th>
              <th>时间</th>
              <th class="ord-r">操作</th>
            </tr>
          </thead>
          <tbody>
            <!-- 首屏加载骨架行 -->
            <template v-if="!ready">
              <tr v-for="n in 6" :key="`sk-${n}`" class="ord-skrow">
                <td colspan="7"><AppSkeleton height="20px" radius="8px" /></td>
              </tr>
            </template>
            <template v-for="order in visibleOrders" :key="order.id">
              <tr class="ord-row" @click="expandedId = expandedId === order.id ? null : order.id">
                <td><span class="ord-mono">{{ shortOrderNo(order.order_no) }}</span></td>
                <td>
                  <div class="ord-name">充值 {{ order.amount }} 元</div>
                  <div class="ord-sub">积分充值</div>
                </td>
                <td class="ord-r"><strong>¥{{ order.amount }}</strong></td>
                <td class="ord-c"><span class="ord-badge" :class="statusClass(order.status)">{{ orderStatusLabel(order.status) }}</span></td>
                <td class="ord-muted">{{ providerLabel(order.provider_id) }}</td>
                <td class="ord-muted ord-nowrap">{{ formatDate(order.created_at) }}</td>
                <td class="ord-r">
                  <div class="ord-rowops">
                    <button
                      v-if="order.status === 'pending'"
                      class="ord-pay"
                      type="button"
                      :disabled="payingOrder === order.order_no"
                      @click.stop="sandboxPay(order)"
                    >
                      <LoaderCircle v-if="payingOrder === order.order_no" :size="13" class="spin" aria-hidden="true" />
                      {{ payingOrder === order.order_no ? '确认中' : '去支付' }}
                    </button>
                    <ChevronDown :size="16" class="ord-caret" :class="{ open: expandedId === order.id }" aria-hidden="true" />
                  </div>
                </td>
              </tr>
              <tr v-if="expandedId === order.id" class="ord-detail">
                <td colspan="7">
                  <div class="ord-detail__grid">
                    <div><span>完整订单号</span><strong class="ord-mono">{{ order.order_no }}</strong></div>
                    <div><span>创建时间</span><strong>{{ formatDate(order.created_at, true) }}</strong></div>
                    <div><span>支付渠道</span><strong>{{ providerLabel(order.provider_id) }}</strong></div>
                  </div>
                </td>
              </tr>
            </template>
          </tbody>
        </table>

        <div v-if="ready && filteredOrders.length === 0" class="ord-empty">
          <FileText :size="30" aria-hidden="true" />
          <strong>暂无订单记录</strong>
          <span>{{ orders.length === 0 ? '充值后会在这里显示订单。' : '当前筛选条件下没有订单。' }}</span>
        </div>
      </div>
      <div class="ord-foot">
        <span>共 {{ filteredOrders.length }} 条记录</span>
        <button v-if="filteredOrders.length > ordersLimit" class="ord-ghost" type="button" @click="showAllOrders = !showAllOrders">
          {{ showAllOrders ? '收起' : `查看全部 ${filteredOrders.length} 条` }}
        </button>
      </div>

      <!-- Wallet flow -->
      <div class="ord-flow">
        <div class="ord-flow__head"><h3>积分流水</h3><span class="ord-tag">{{ transactions.length }} 条</span></div>
        <div class="ord-flow__list">
          <article v-for="item in visibleTransactions" :key="item.id" class="ord-txn">
            <span class="ord-txn__type">{{ txnTypeLabel(item.type) }}</span>
            <span class="ord-txn__amt" :class="{ neg: Number(item.amount) < 0 }">{{ formatPoints(item.amount) }} {{ planUnit }}</span>
            <span class="ord-txn__bal ord-muted">余额 {{ formatPoints(item.balance) }}</span>
            <span class="ord-txn__remark ord-muted">{{ item.remark || '系统记录' }}</span>
          </article>
          <p v-if="transactions.length === 0" class="ord-muted">暂无流水。生成或充值后会自动记录。</p>
        </div>
        <button v-if="transactions.length > flowLimit" class="ord-ghost ord-more" type="button" @click="showAllTransactions = !showAllTransactions">
          {{ showAllTransactions ? '收起流水' : `查看全部 ${transactions.length} 条` }}
        </button>
      </div>
    </div>
  </PixelShell>
</template>

<script setup lang="ts">
useHead({ title: '我的订单' })

import { Search, ChevronDown, FileText, CreditCard, RefreshCw, LoaderCircle } from 'lucide-vue-next'
import { userNavItems, userShellNote } from '../utils/pixelNav'

definePageMeta({ middleware: ['auth'] })

const { apiFetch } = useApiClient()
const { notifySuccess } = useAppFeedback()
const siteLogo = '/brand/pixel-islands-logo.svg'

const wallet = ref<any>({ balance: 0, currency: 'CNY' })
const operations = ref<any>({ billing: {} })
const orders = ref<any[]>([])
const transactions = ref<any[]>([])
const ready = ref(false) // 首屏数据是否就绪（仅首次显示骨架，刷新保留内容）
const search = ref('')
const statusFilter = ref('all')
const expandedId = ref<number | null>(null)
const payingOrder = ref('')
const showAllTransactions = ref(false)
const showAllOrders = ref(false)
const flowLimit = 8
const ordersLimit = 12

const planUnit = computed(() => operations.value.billing?.credit_unit_name || '积分')
const filteredOrders = computed(() => {
  const kw = search.value.trim().toLowerCase()
  return orders.value.filter((o) => {
    if (statusFilter.value !== 'all' && o.status !== statusFilter.value) return false
    if (kw && !String(o.order_no || '').toLowerCase().includes(kw)) return false
    return true
  })
})
const visibleOrders = computed(() => showAllOrders.value ? filteredOrders.value : filteredOrders.value.slice(0, ordersLimit))
const paidCount = computed(() => orders.value.filter((o) => o.status === 'paid').length)
const totalSpent = computed(() => orders.value.filter((o) => o.status === 'paid').reduce((sum, o) => sum + Number(o.amount || 0), 0))
const visibleTransactions = computed(() => showAllTransactions.value ? transactions.value : transactions.value.slice(0, flowLimit))

function formatPoints(value: number | string) {
  return (Number(value) || 0).toLocaleString('zh-CN', { maximumFractionDigits: 1 })
}

onMounted(load)

async function load() {
  try {
    const [walletResponse, ordersResponse, txnResponse, configResponse] = await Promise.all([
      apiFetch<any>('/api/me/wallet'),
      apiFetch<any>('/api/me/recharge-orders'),
      apiFetch<any>('/api/wallet/transactions'),
      apiFetch<any>('/api/public/config')
    ])
    wallet.value = walletResponse.data || wallet.value
    orders.value = ordersResponse.data || []
    transactions.value = txnResponse.data || []
    operations.value = configResponse.data?.operations_settings || operations.value
    showAllTransactions.value = false
    showAllOrders.value = false
  } finally {
    ready.value = true
  }
}

async function sandboxPay(order: any) {
  if (!order?.order_no) return
  payingOrder.value = order.order_no
  try {
    await apiFetch<any>(`/api/payment/orders/${order.order_no}/sandbox-pay`, { method: 'POST' })
    notifySuccess('支付成功', '余额和订单状态已更新。')
    await load()
  } finally {
    payingOrder.value = ''
  }
}

function providerLabel(value: string) {
  return ({ yipay: '易支付', alipay: '支付宝', wechat_pay: '微信支付', stripe: 'Stripe' } as Record<string, string>)[value] || value || '-'
}
function orderStatusLabel(value: string) {
  return ({ pending: '待支付', paid: '已支付', failed: '支付失败', canceled: '已取消', refunded: '已退款' } as Record<string, string>)[value] || value || '-'
}
function statusClass(value: string) {
  if (value === 'paid') return 'ok'
  if (value === 'pending') return 'warn'
  if (value === 'failed') return 'err'
  return 'off'
}
function txnTypeLabel(value: string) {
  return ({ recharge: '充值入账', consume: '创作消耗', refund: '退款返还' } as Record<string, string>)[value] || value || '-'
}
function shortOrderNo(value: string) {
  const text = String(value || '')
  return text.length <= 20 ? text : `${text.slice(0, 12)}…${text.slice(-5)}`
}
function formatDate(value: string, withTime = false) {
  if (!value) return '-'
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return '-'
  const opts: Intl.DateTimeFormatOptions = withTime
    ? { year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit' }
    : { year: 'numeric', month: '2-digit', day: '2-digit' }
  return d.toLocaleString('zh-CN', opts)
}
</script>

<style scoped>
.ord { max-width: 1040px; }

.ord-head { display: flex; align-items: flex-end; justify-content: space-between; gap: 16px; margin-bottom: 22px; }
.ord-head h1 { margin: 0 0 4px; color: var(--ds-heading); font-size: 22px; font-weight: 760; line-height: 1.1; }
.ord-head p { margin: 0; color: var(--ds-muted); font-size: 13px; }
.ord-cta {
  display: inline-flex; align-items: center; gap: 7px; min-height: 40px; padding: 0 16px;
  border: 0; border-radius: var(--ds-radius-control); background: var(--ds-primary); color: var(--ds-primary-text);
  font-size: 14px; font-weight: 760; text-decoration: none; transition: background var(--ds-motion) var(--ds-ease);
}
.ord-cta:hover { background: var(--ds-primary-hover); }

.ord-summary { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 14px; margin-bottom: 22px; }
.ord-sum { padding: 16px 18px; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-card); background: var(--ds-surface); }
.ord-sum__label { color: var(--ds-muted); font-size: 12px; margin-bottom: 6px; }
.ord-sum__value { color: var(--ds-heading); font-size: 22px; font-weight: 800; }
.ord-sum__value small { font-size: 13px; font-weight: 500; color: var(--ds-muted); }
.ord-sum__sub { color: var(--ds-subtle); font-size: 12px; margin-top: 4px; }

.ord-toolbar { display: flex; align-items: center; gap: 12px; margin-bottom: 16px; flex-wrap: wrap; }
.ord-search {
  display: flex; align-items: center; gap: 8px; width: 220px; min-height: 40px; padding: 0 12px;
  border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control); background: var(--ds-bg-soft); color: var(--ds-muted);
}
.ord-search:focus-within { border-color: color-mix(in srgb, var(--ds-accent) 46%, var(--ds-border)); background: var(--ds-surface); box-shadow: 0 0 0 4px color-mix(in srgb, var(--ds-accent) 10%, transparent); }
.ord-search input { flex: 1; min-width: 0; border: 0; background: transparent; outline: 0; color: var(--ds-text); font-size: 13px; font-weight: 600; }
.ord-select {
  min-height: 40px; padding: 0 12px; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control);
  background: var(--ds-surface); color: var(--ds-text); font-size: 13px; font-weight: 600; cursor: pointer;
}
.ord-ghost {
  display: inline-flex; align-items: center; gap: 7px; min-height: 40px; padding: 0 14px;
  border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control); background: var(--ds-surface);
  color: var(--ds-text); font-size: 13px; font-weight: 720; cursor: pointer; transition: background var(--ds-motion) var(--ds-ease);
}
.ord-ghost:hover { background: var(--ds-surface-2); }

.ord-table { overflow-x: auto; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-card); background: var(--ds-surface); }
.ord-table table { width: 100%; min-width: 640px; border-collapse: collapse; }
.ord-table thead tr { background: var(--ds-bg-soft); border-bottom: 1px solid var(--ds-border); }
.ord-table th { padding: 12px 14px; text-align: left; color: var(--ds-muted); font-size: 12px; font-weight: 760; }
.ord-r { text-align: right !important; }
.ord-c { text-align: center !important; }
.ord-row { border-bottom: 1px solid var(--ds-border); cursor: pointer; transition: background var(--ds-motion-fast) var(--ds-ease); }
.ord-row:hover { background: var(--ds-bg-soft); }
.ord-table td { padding: 12px 14px; font-size: 13px; color: var(--ds-text); }
.ord-table td strong, .ord-sum__value, .ord-txn__amt, .ord-txn__bal { font-variant-numeric: tabular-nums; }
.ord-mono { font-family: ui-monospace, SFMono-Regular, Menlo, monospace; color: var(--ds-muted); font-size: 12px; }
.ord-name { color: var(--ds-heading); font-weight: 700; }
.ord-sub { color: var(--ds-muted); font-size: 12px; margin-top: 1px; }
.ord-muted { color: var(--ds-muted); }
.ord-nowrap { white-space: nowrap; }
.ord-badge { display: inline-flex; align-items: center; padding: 3px 10px; border-radius: 999px; font-size: 12px; font-weight: 700; }
.ord-badge.ok { background: var(--ds-success-soft); color: var(--ds-success); }
.ord-badge.warn { background: var(--ds-accent-soft); color: var(--ds-accent-strong); }
.ord-badge.err { background: var(--ds-danger-soft); color: var(--ds-danger); }
.ord-badge.off { background: var(--ds-surface-2); color: var(--ds-muted); }
.ord-rowops { display: inline-flex; align-items: center; justify-content: flex-end; gap: 8px; }
.ord-pay {
  display: inline-flex; align-items: center; gap: 5px; min-height: 30px; padding: 0 12px; border: 0;
  border-radius: 8px; background: var(--ds-primary); color: var(--ds-primary-text); font-size: 12px; font-weight: 700; cursor: pointer;
  transition: background var(--ds-motion-fast) var(--ds-ease);
}
.ord-pay:hover:not(:disabled) { background: var(--ds-primary-hover); }
.ord-pay:disabled { opacity: .6; cursor: not-allowed; }
.ord-caret { color: var(--ds-muted); transition: transform var(--ds-motion) var(--ds-ease); }
.ord-caret.open { transform: rotate(180deg); }
.ord-detail { background: var(--ds-bg-soft); }
.ord-detail td { padding: 14px; }
.ord-detail__grid { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 22px; }
.ord-detail__grid span { display: block; color: var(--ds-muted); font-size: 12px; margin-bottom: 3px; }
.ord-detail__grid strong { color: var(--ds-heading); font-size: 13px; font-weight: 700; }
.ord-empty { display: grid; justify-items: center; gap: 7px; padding: 48px 20px; text-align: center; color: var(--ds-muted); }
.ord-empty strong { color: var(--ds-heading); font-size: 15px; }
.ord-empty span { font-size: 13px; }
.ord-foot { display: flex; justify-content: flex-start; padding: 12px 2px; color: var(--ds-muted); font-size: 13px; }

.ord-flow { margin-top: 18px; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-card); background: var(--ds-surface); padding: 18px; }
.ord-flow__head { display: flex; align-items: center; justify-content: space-between; margin-bottom: 12px; }
.ord-flow__head h3 { margin: 0; color: var(--ds-heading); font-size: 15px; font-weight: 760; }
.ord-tag { color: var(--ds-muted); font-size: 12px; font-weight: 700; background: var(--ds-surface-2); padding: 3px 10px; border-radius: 999px; }
.ord-flow__list { display: grid; }
.ord-txn { display: grid; grid-template-columns: 110px 120px 120px minmax(0, 1fr); gap: 12px; align-items: center; padding: 10px 0; border-bottom: 1px solid var(--ds-border); }
.ord-txn:last-child { border-bottom: 0; }
.ord-txn__type { color: var(--ds-heading); font-size: 13px; font-weight: 700; }
.ord-txn__amt { font-size: 13px; font-weight: 700; color: var(--ds-success); }
.ord-txn__amt.neg { color: var(--ds-danger); }
.ord-txn__bal, .ord-txn__remark { font-size: 13px; }
.ord-txn__remark { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.ord-more { width: 100%; margin-top: 12px; justify-content: center; }

@media (max-width: 900px) {
  .ord-summary { grid-template-columns: 1fr; }
  .ord-txn { grid-template-columns: 1fr 1fr; }
  .ord-detail__grid { grid-template-columns: 1fr; gap: 12px; }
}
</style>

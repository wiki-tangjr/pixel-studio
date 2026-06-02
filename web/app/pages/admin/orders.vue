<template>
  <AppAdminShell>
    <AppTopbar eyebrow="订单管理" title="支付订单" subtitle="统一查看易支付、支付宝、微信支付和 Stripe 的充值订单。">
      <NuxtLink class="nav-btn" to="/admin"><Settings2 :size="16" />配置中心</NuxtLink>
      <NuxtLink class="nav-btn" to="/admin/dashboard"><LineChart :size="16" />数据大盘</NuxtLink>
      <NuxtLink class="nav-btn" to="/admin/core-workflow"><Workflow :size="16" />业务闭环</NuxtLink>
      <button class="primary-btn" :disabled="loading" @click="refresh">
        <LoaderCircle v-if="loading" :size="16" class="spin" />
        <RefreshCw v-else :size="16" />
        {{ loading ? '刷新中' : '刷新' }}
      </button>
    </AppTopbar>
    <section class="panel">
      <div class="panel-head">
        <div>
          <p class="panel-title">订单列表</p>
          <p class="hint">默认显示最近 {{ orderLimit }} 单，展开后在列表内滚动查看。</p>
        </div>
        <span class="px-tag">{{ orders.length }} 单</span>
      </div>
      <div class="admin-order-list" :class="{ 'admin-order-list--scroll': showAllOrders }">
        <article v-for="order in visibleOrders" :key="order.id" class="row">
          <strong :title="order.order_no">{{ shortOrderNo(order.order_no) }}</strong>
          <span>{{ providerLabel(order.provider_id) }}</span>
          <span>{{ order.amount }} 元</span>
          <span>{{ orderStatusLabel(order.status) }}</span>
          <button v-if="order.status === 'pending'" class="mini-btn" :disabled="payingOrder === order.order_no" @click="sandboxPay(order)">
            <LoaderCircle v-if="payingOrder === order.order_no" :size="14" class="spin" />
            <CreditCard v-else :size="14" />
            {{ payingOrder === order.order_no ? '确认中' : '入账' }}
          </button>
          <button v-if="order.status === 'paid'" class="mini-btn ghost" :disabled="payingOrder === order.order_no" @click="adjustOrder(order, 'refunded')">
            <RotateCcw :size="14" />
            退款
          </button>
          <button v-if="order.status !== 'paid'" class="mini-btn ghost" :disabled="payingOrder === order.order_no" @click="adjustOrder(order, 'closed')">
            <XCircle :size="14" />
            关闭
          </button>
          <small>{{ order.fail_reason || `积分 ${order.credits || 0}` }}</small>
        </article>
      </div>
      <button v-if="orders.length > orderLimit" class="history-toggle" type="button" @click="showAllOrders = !showAllOrders">
        {{ showAllOrders ? '收起订单' : `查看全部 ${orders.length} 单` }}
      </button>
      <div v-if="orders.length === 0" class="px-empty"><strong>暂无订单</strong><span>用户创建充值订单后会显示。</span></div>
    </section>
  </AppAdminShell>
</template>

<script setup lang="ts">
import { CreditCard, LineChart, LoaderCircle, RefreshCw, RotateCcw, Settings2, Workflow, XCircle } from 'lucide-vue-next'

definePageMeta({ middleware: ['admin'] })
const { apiFetch } = useApiClient()
const { confirmAction, notifySuccess } = useAppFeedback()
const orders = ref<any[]>([])
const loading = ref(false)
const payingOrder = ref('')
const orderLimit = 12
const showAllOrders = ref(false)
const visibleOrders = computed(() => showAllOrders.value ? orders.value : orders.value.slice(0, orderLimit))
onMounted(load)
async function load() {
  loading.value = true
  try {
    const response = await apiFetch<any>('/api/admin/orders')
    orders.value = response.data || []
    showAllOrders.value = false
  } finally {
    loading.value = false
  }
}
async function refresh() {
  await load()
  notifySuccess('订单列表已刷新')
}
function providerLabel(value: string) {
  return ({ yipay: '易支付', alipay: '支付宝', wechat_pay: '微信支付', stripe: 'Stripe' } as Record<string, string>)[value] || value
}
function orderStatusLabel(value: string) {
  return ({ pending: '待支付', paid: '已支付', failed: '支付失败', closed: '已关闭', canceled: '已取消', refunded: '已退款', exception: '异常' } as Record<string, string>)[value] || value || '-'
}
function shortOrderNo(value: string) {
  const text = String(value || '')
  if (text.length <= 22) return text
  return `${text.slice(0, 12)}…${text.slice(-6)}`
}
async function sandboxPay(order: any) {
  payingOrder.value = order.order_no
  try {
    await apiFetch(`/api/payment/orders/${order.order_no}/sandbox-pay`, { method: 'POST' })
    await load()
    notifySuccess('订单已沙箱入账')
  } finally {
    payingOrder.value = ''
  }
}
async function adjustOrder(order: any, status: string) {
  const confirmed = await confirmAction({
    title: '调整订单状态',
    message: `确认将订单调整为「${orderStatusLabel(status)}」吗？此操作会写入审计日志。`,
    confirmText: '确认调整',
    tone: 'danger'
  })
  if (!confirmed) return
  payingOrder.value = order.order_no
  try {
    await apiFetch(`/api/admin/orders/${encodeURIComponent(order.order_no)}/status`, {
      method: 'PUT',
      body: { status, reason: '后台订单页人工修正' }
    })
    await load()
    notifySuccess('订单已修正')
  } finally {
    payingOrder.value = ''
  }
}
</script>

<style scoped>
.admin-shell { min-height: 100vh; padding: 24px; display: grid; gap: 16px; background: var(--ds-bg); }
.panel { border: 1px solid var(--ds-border); border-radius: var(--ds-radius-card); background: var(--ds-surface); box-shadow: var(--ds-shadow); padding: 18px; }
.panel-head { display: flex; align-items: flex-start; justify-content: space-between; gap: 16px; margin-bottom: 14px; }
.panel-title { margin: 0 0 6px; color: var(--ds-accent); font-size: 12px; letter-spacing: .16em; text-transform: uppercase; font-weight: 900; }
.admin-order-list { display: grid; gap: 10px; }
.admin-order-list--scroll { max-height: 640px; overflow: auto; padding-right: 4px; overscroll-behavior: contain; }
.row { display: grid; grid-template-columns: minmax(220px,1.35fr) 110px 86px 82px repeat(3, minmax(76px, auto)); gap: 12px; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control); background: var(--ds-surface-2); color: var(--ds-text); padding: 12px; align-items: center; }
.row strong, .row span, .row small { overflow-wrap: anywhere; }
.row strong, .row span { min-width: 0; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.row small { grid-column: 1 / -1; color: var(--ds-muted); }
.nav-btn, .primary-btn { display: inline-flex; align-items: center; justify-content: center; gap: 8px; min-height: 38px; border: 1px solid transparent; border-radius: var(--ds-radius-control); padding: 0 14px; text-decoration: none; font-weight: 760; cursor: pointer; }
.nav-btn { border-color: var(--ds-border); background: var(--ds-surface-2); color: var(--ds-text); }
.primary-btn { background: var(--ds-accent); color: var(--ds-bg); }
.mini-btn { display: inline-flex; align-items: center; justify-content: center; gap: 6px; min-height: 34px; border: 0; border-radius: var(--ds-radius-control); padding: 0 10px; background: var(--ds-accent); color: var(--ds-bg); font-weight: 760; cursor: pointer; }
.mini-btn.ghost { background: var(--ds-accent-soft); color: var(--ds-accent-strong); }
.hint { margin: 0; color: var(--ds-muted); }
.history-toggle { display: inline-flex; align-items: center; justify-content: center; margin-top: 14px; min-height: 38px; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control); background: var(--ds-surface-2); color: var(--ds-accent); padding: 0 14px; font-weight: 760; cursor: pointer; }
.spin { animation: spin 800ms linear infinite; }
@keyframes spin { to { transform: rotate(360deg); } }
@media (max-width: 1000px) { .row { grid-template-columns: 1fr; } }
</style>

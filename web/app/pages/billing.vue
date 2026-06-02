<template>
  <PixelShell
    :logo="siteLogo"
    :nav-items="userNavItems"
    :note="userShellNote"
    subtitle="充值购买"
    :title="siteTitle"
    variant="user"
  >
    <section class="px-page-head">
      <div>
        <p class="px-eyebrow">CREDITS & MEMBERSHIP</p>
        <h1>充值、积分与会员套餐</h1>
        <p>购买算力点，查看订单和流水。</p>
      </div>
      <div class="px-actions">
        <button class="px-btn" @click="load">
          <RefreshCw :size="16" :stroke-width="2" />
          刷新账单
        </button>
      </div>
    </section>

    <section class="billing-hero">
      <article class="px-card balance-card">
        <p class="px-eyebrow">CURRENT BALANCE</p>
        <h2>{{ wallet.balance }} {{ planUnit }}</h2>
        <p>可用于创作、修复和放大。</p>
        <div class="balance-meta">
          <span>{{ orders.length }} 单订单</span>
          <span>{{ transactions.length }} 条流水</span>
        </div>
      </article>

      <article class="px-card">
        <div class="px-section-head">
          <div>
            <p class="px-eyebrow">CREATE ORDER</p>
            <h2>创建充值订单</h2>
          </div>
          <button class="px-btn-secondary" :disabled="submitting" @click="createOrder">
            <LoaderCircle v-if="submitting" :size="16" :stroke-width="2" class="btn-icon--spin" />
            <Plus v-else :size="16" :stroke-width="2" />
            {{ submitting ? '创建中' : '创建订单' }}
          </button>
        </div>

        <div class="plan-grid">
          <button
            v-for="plan in plans"
            :key="plan.amount"
            class="plan-card"
            :class="{ active: form.amount === plan.amount }"
            @click="selectPlan(plan)"
          >
            <span>{{ plan.label }}</span>
            <strong>{{ plan.amount }} 元</strong>
            <small>{{ plan.credits }} {{ planUnit }}</small>
          </button>
        </div>

        <div class="px-form-stack">
          <label class="px-label">
            支付渠道
            <select v-model="form.provider_id" class="px-select">
              <option v-for="provider in enabledProviders" :key="provider.id" :value="provider.id">{{ provider.name }}</option>
            </select>
          </label>
          <label class="px-label">
            充值金额
            <input v-model.number="form.amount" class="px-field" step="1" type="number" />
          </label>
          <p class="px-muted">{{ statusText }}</p>
        </div>
      </article>
    </section>

    <section class="px-grid-2">
      <article class="px-card">
        <div class="px-section-head">
          <div>
            <p class="px-eyebrow">WALLET FLOW</p>
            <h2>钱包流水</h2>
          </div>
          <span class="px-tag">{{ transactions.length }} 条</span>
        </div>
        <div class="px-list billing-history" :class="{ 'billing-history--scroll': showAllTransactions }">
          <article v-for="item in visibleTransactions" :key="item.id" class="px-list-item txn-row">
            <strong>{{ txnTypeLabel(item.type) }}</strong>
            <span>{{ item.amount }} {{ planUnit }}</span>
            <span>余额 {{ item.balance }}</span>
            <p>{{ item.remark }}</p>
          </article>
          <p v-if="transactions.length === 0" class="px-muted">暂无钱包流水。</p>
        </div>
        <button
          v-if="transactions.length > historyLimit"
          class="history-toggle"
          type="button"
          @click="showAllTransactions = !showAllTransactions"
        >
          {{ showAllTransactions ? '收起流水' : `查看全部 ${transactions.length} 条` }}
        </button>
      </article>

      <article class="px-card">
        <div class="px-section-head">
          <div>
            <p class="px-eyebrow">RECHARGE ORDERS</p>
            <h2>充值订单</h2>
          </div>
          <span class="px-tag">{{ orders.length }} 单</span>
        </div>
        <div class="px-list billing-history" :class="{ 'billing-history--scroll': showAllOrders }">
          <article v-for="order in visibleOrders" :key="order.id" class="px-list-item order-row">
            <strong :title="order.order_no">{{ shortOrderNo(order.order_no) }}</strong>
            <span>{{ providerLabel(order.provider_id) }}</span>
            <span>{{ order.amount }} 元</span>
            <span>{{ orderStatusLabel(order.status) }}</span>
            <button v-if="order.status === 'pending'" class="mini-btn" :disabled="payingOrder === order.order_no" @click="sandboxPay(order)">
              <LoaderCircle v-if="payingOrder === order.order_no" :size="14" :stroke-width="2" class="btn-icon--spin" />
              {{ payingOrder === order.order_no ? '确认中' : '沙箱支付' }}
            </button>
          </article>
          <p v-if="orders.length === 0" class="px-muted">暂无充值订单。</p>
        </div>
        <button
          v-if="orders.length > historyLimit"
          class="history-toggle"
          type="button"
          @click="showAllOrders = !showAllOrders"
        >
          {{ showAllOrders ? '收起订单' : `查看全部 ${orders.length} 单` }}
        </button>
      </article>
    </section>
  </PixelShell>
</template>

<script setup lang="ts">
import { LoaderCircle, Plus, RefreshCw } from 'lucide-vue-next'
import { userNavItems, userShellNote } from '../utils/pixelNav'

definePageMeta({
  middleware: ['auth']
})

const { apiFetch } = useApiClient()
const { notifySuccess, notifyWarning } = useAppFeedback()

const siteLogo = computed(() => operations.value.logo_url || '/brand/pixel-workshop-logo.svg')
const siteTitle = computed(() => operations.value.app_name || '像素工坊')
const wallet = ref<any>({ balance: 0, currency: 'CNY' })
const operations = ref<any>({ app_name: '像素工坊', logo_url: '/brand/pixel-workshop-logo.svg', payment: { providers: [] }, billing: { min_recharge_amount: 10 } })
const orders = ref<any[]>([])
const plans = ref<any[]>([])
const transactions = ref<any[]>([])
const statusText = ref('选择渠道和金额后创建订单。')
const submitting = ref(false)
const payingOrder = ref('')
const showAllOrders = ref(false)
const showAllTransactions = ref(false)
const historyLimit = 6

const form = reactive({
  provider_id: 'yipay',
  amount: 10
})

const enabledProviders = computed(() =>
  (operations.value.payment?.providers || []).filter((provider: any) => provider.enabled)
)
const planUnit = computed(() => operations.value.billing?.credit_unit_name || '算力点')
const visibleOrders = computed(() => showAllOrders.value ? orders.value : orders.value.slice(0, historyLimit))
const visibleTransactions = computed(() => showAllTransactions.value ? transactions.value : transactions.value.slice(0, historyLimit))

onMounted(load)

watch(enabledProviders, (providers) => {
  if (providers.length > 0 && !providers.some((item: any) => item.id === form.provider_id)) {
    form.provider_id = providers[0].id
  }
})

async function load() {
  const [walletResponse, configResponse, ordersResponse, plansResponse, txnResponse] = await Promise.all([
    apiFetch<any>('/api/me/wallet'),
    apiFetch<any>('/api/public/config'),
    apiFetch<any>('/api/me/recharge-orders'),
    apiFetch<any>('/api/payment/plans'),
    apiFetch<any>('/api/wallet/transactions')
  ])
  wallet.value = walletResponse.data || wallet.value
  operations.value = {
    app_name: configResponse.data?.app_name || '像素工坊',
    logo_url: configResponse.data?.logo_url || '/brand/pixel-workshop-logo.svg',
    ...(configResponse.data?.operations_settings || operations.value)
  }
  orders.value = ordersResponse.data || []
  plans.value = plansResponse.data?.plans || []
  transactions.value = txnResponse.data || []
  showAllOrders.value = false
  showAllTransactions.value = false
  form.amount = operations.value.billing?.min_recharge_amount || 10
  if (enabledProviders.value.length > 0) {
    form.provider_id = enabledProviders.value[0].id
  }
}

async function createOrder() {
  const minAmount = Number(operations.value.billing?.min_recharge_amount || 1)
  if (!enabledProviders.value.length) {
    notifyWarning('暂无可用支付渠道', '请联系管理员开启支付方式。')
    return
  }
  if (!form.amount || form.amount < minAmount) {
    notifyWarning('金额过低', `最低充值金额为 ${minAmount} 元。`)
    return
  }

  submitting.value = true
  try {
    const response = await apiFetch<any>('/api/me/recharge-orders', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: form
    })
    statusText.value = `订单已创建：${response.data?.order_no || ''}`
    notifySuccess('订单已创建', response.data?.order_no || '请继续完成支付。')
    await load()
  } finally {
    submitting.value = false
  }
}

async function sandboxPay(order: any) {
  if (!order?.order_no) return
  payingOrder.value = order.order_no
  try {
    const response = await apiFetch<any>(`/api/payment/orders/${order.order_no}/sandbox-pay`, { method: 'POST' })
    statusText.value = `沙箱支付完成：${response.data?.order_no || order.order_no}`
    notifySuccess('沙箱支付成功', '余额和订单状态已更新。')
    await load()
  } finally {
    payingOrder.value = ''
  }
}

function selectPlan(plan: any) {
  form.amount = plan.amount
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

function orderStatusLabel(value: string) {
  const labels: Record<string, string> = {
    pending: '待支付',
    paid: '已支付',
    failed: '支付失败',
    canceled: '已取消'
  }
  return labels[value] || value || '-'
}

function txnTypeLabel(value: string) {
  const labels: Record<string, string> = {
    recharge: '充值入账',
    consume: '创作消耗',
    refund: '退款返还'
  }
  return labels[value] || value || '-'
}

function shortOrderNo(value: string) {
  const text = String(value || '')
  if (text.length <= 18) return text
  return `${text.slice(0, 10)}…${text.slice(-5)}`
}
</script>

<style scoped>
.billing-hero {
  display: grid;
  grid-template-columns: minmax(0, 0.9fr) minmax(0, 1.1fr);
  gap: 18px;
  align-items: start;
}

.balance-card {
  min-height: 300px;
  display: grid;
  align-content: center;
  gap: 12px;
}

.balance-card h2 {
  font-size: clamp(44px, 4.4vw, 72px);
  line-height: 1;
}

.plan-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 12px;
  margin-bottom: 16px;
}

.plan-card {
  display: grid;
  gap: 7px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  padding: 16px;
  background: var(--ds-surface-alpha);
  color: var(--ds-heading);
  text-align: left;
  cursor: pointer;
  transition: transform var(--ds-motion) var(--ds-ease), box-shadow var(--ds-motion) var(--ds-ease), border-color var(--ds-motion) var(--ds-ease);
}

.plan-card:hover {
  transform: translateY(-1px);
  box-shadow: 0 18px 36px rgba(19, 41, 71, 0.08);
}

.plan-card.active {
  border-color: var(--ds-border-focus);
  outline: 2px solid var(--ds-focus-ring);
  background: var(--ds-surface) !important;
}

.plan-card span,
.plan-card small {
  color: var(--luxury-gold);
  font-size: 12px;
  font-weight: 950;
}

.plan-card strong {
  font-size: 24px;
}

.txn-row {
  grid-template-columns: 90px 92px 96px minmax(0, 1fr);
  align-items: center;
}

.txn-row p {
  display: -webkit-box;
  overflow: hidden;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
}

.order-row {
  grid-template-columns: minmax(140px, 1fr) 82px 70px 72px;
  align-items: center;
}

.order-row:has(.mini-btn) {
  grid-template-columns: minmax(128px, 1fr) 80px 68px 72px 92px;
}

.order-row strong {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.order-row span,
.txn-row span,
.txn-row p {
  font-size: 13px;
}

.txn-row strong,
.order-row strong {
  line-height: 1.25;
}

.mini-btn {
  min-height: 38px;
  border: 0;
  border-radius: var(--ds-radius-control);
  padding: 0 12px;
  background: var(--ds-primary);
  color: var(--ds-primary-text);
  font-weight: 850;
  cursor: pointer;
}

.billing-history {
  max-height: none;
  overflow: visible;
}

.billing-history--scroll {
  max-height: 520px;
  overflow: auto;
  padding-right: 4px;
  overscroll-behavior: contain;
}

.history-toggle {
  width: 100%;
  min-height: 38px;
  margin-top: 12px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  background: var(--ds-surface-2);
  color: var(--ds-text);
  font-weight: 760;
  cursor: pointer;
}

@media (max-width: 1000px) {
  .billing-hero,
  .plan-grid,
  .txn-row,
  .order-row {
    grid-template-columns: 1fr;
  }
}
</style>

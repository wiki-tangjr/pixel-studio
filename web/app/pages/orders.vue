<template>
  <AppUserShell subtitle="订单记录">
    <section class="px-page-head">
      <div>
        <p class="px-eyebrow">ORDER HISTORY</p>
        <h1>订单与钱包记录</h1>
        <p>查看充值订单、支付状态和积分流水。</p>
      </div>
      <div class="px-actions">
        <NuxtLink class="px-btn-secondary" to="/billing">
          <CreditCard :size="16" :stroke-width="2" />
          充值购买
        </NuxtLink>
      </div>
    </section>

    <section class="px-kpi-grid">
      <article class="px-kpi dark">
        <span>当前余额</span>
        <strong>{{ wallet.balance }} 算力点</strong>
        <small>用于生成、修复、放大和后续视频能力。</small>
      </article>
      <article class="px-kpi">
        <span>充值订单</span>
        <strong>{{ orders.length }}</strong>
        <small>包含待支付、已支付和失败订单。</small>
      </article>
      <article class="px-kpi">
        <span>钱包流水</span>
        <strong>{{ transactions.length }}</strong>
        <small>记录入账、消耗和退款。</small>
      </article>
      <article class="px-kpi">
        <span>同步状态</span>
        <strong>{{ loadState }}</strong>
        <small>最近订单与钱包流水已同步。</small>
      </article>
    </section>

    <section class="px-grid-2">
      <article class="px-card">
        <div class="px-section-head">
          <div>
            <p class="px-eyebrow">RECHARGE ORDERS</p>
            <h2>充值订单</h2>
          </div>
          <NuxtLink class="px-btn-secondary" to="/billing">
            <Plus :size="16" :stroke-width="2" />
            新建订单
          </NuxtLink>
        </div>
        <div class="px-data-table order-history" :class="{ 'order-history--scroll': showAllOrders }">
          <article v-for="order in visibleOrders" :key="order.id" class="px-data-row order-row">
            <strong :title="order.order_no">{{ shortOrderNo(order.order_no) }}</strong>
            <span>{{ providerLabel(order.provider_id) }}</span>
            <span>{{ order.amount }} 元</span>
            <span class="px-status" :class="statusClass(order.status)">{{ orderStatusLabel(order.status) }}</span>
          </article>
          <div v-if="orders.length === 0" class="px-empty">
            <strong>暂无订单</strong>
            <span>充值后会在这里显示订单状态。</span>
          </div>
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

      <article class="px-card">
        <div class="px-section-head">
          <div>
            <p class="px-eyebrow">WALLET FLOW</p>
            <h2>积分流水</h2>
          </div>
          <span class="px-tag">{{ transactions.length }} 条</span>
        </div>
        <div class="px-data-table order-history" :class="{ 'order-history--scroll': showAllTransactions }">
          <article v-for="item in visibleTransactions" :key="item.id" class="px-data-row txn-row">
            <strong>{{ txnTypeLabel(item.type) }}</strong>
            <span>{{ item.amount }} 算力点</span>
            <span>余额 {{ item.balance }}</span>
            <p>{{ item.remark || '系统记录' }}</p>
          </article>
          <div v-if="transactions.length === 0" class="px-empty">
            <strong>暂无流水</strong>
            <span>生成或充值后会自动记录。</span>
          </div>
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
    </section>
  </AppUserShell>
</template>

<script setup lang="ts">
import { CreditCard, Plus } from 'lucide-vue-next'

definePageMeta({ middleware: ['auth'] })

const { apiFetch } = useApiClient()
const wallet = ref<any>({ balance: 0, currency: 'CNY' })
const orders = ref<any[]>([])
const transactions = ref<any[]>([])
const loadState = ref('加载中')
const loading = ref(false)
const showAllOrders = ref(false)
const showAllTransactions = ref(false)
const historyLimit = 8
const visibleOrders = computed(() => showAllOrders.value ? orders.value : orders.value.slice(0, historyLimit))
const visibleTransactions = computed(() => showAllTransactions.value ? transactions.value : transactions.value.slice(0, historyLimit))

onMounted(load)

async function load() {
  loading.value = true
  loadState.value = '同步中'
  try {
    const [walletResponse, ordersResponse, txnResponse] = await Promise.all([
      apiFetch<any>('/api/me/wallet'),
      apiFetch<any>('/api/me/recharge-orders'),
      apiFetch<any>('/api/wallet/transactions')
    ])
    wallet.value = walletResponse.data || wallet.value
    orders.value = ordersResponse.data || []
    transactions.value = txnResponse.data || []
    showAllOrders.value = false
    showAllTransactions.value = false
    loadState.value = '正常'
  } finally {
    loading.value = false
  }
}

function providerLabel(value: string) {
  return ({ yipay: '易支付', alipay: '支付宝', wechat_pay: '微信支付', stripe: 'Stripe' } as Record<string, string>)[value] || value || '-'
}

function orderStatusLabel(value: string) {
  return ({ pending: '待支付', paid: '已支付', failed: '失败', canceled: '已取消' } as Record<string, string>)[value] || value || '-'
}

function statusClass(value: string) {
  if (value === 'paid') return 'ok'
  if (value === 'pending') return 'warn'
  return 'off'
}

function txnTypeLabel(value: string) {
  return ({ recharge: '充值入账', consume: '创作消耗', refund: '退款返还' } as Record<string, string>)[value] || value || '-'
}

function shortOrderNo(value: string) {
  const text = String(value || '')
  if (text.length <= 18) return text
  return `${text.slice(0, 10)}…${text.slice(-5)}`
}
</script>

<style scoped>
.order-row {
  grid-template-columns: minmax(0, 1fr) 110px 100px 92px;
}

.txn-row {
  grid-template-columns: minmax(0, 1fr) 110px 100px minmax(0, 1.2fr);
}

.order-row strong {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.order-history {
  max-height: none;
  overflow: visible;
}

.order-history--scroll {
  max-height: 560px;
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

@media (max-width: 900px) {
  .order-row,
  .txn-row {
    grid-template-columns: 1fr;
  }
}
</style>

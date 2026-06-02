<template>
  <AppAgentShell subtitle="收益订单">
    <section class="px-page-head">
      <div>
        <p class="px-eyebrow">EARNINGS</p>
        <h1>订单与收益</h1>
        <p>查看客户充值、返佣来源和渠道收益，用于日常对账。</p>
      </div>
      <div class="px-actions">
        <NuxtLink class="px-btn-ghost" to="/agent/settlements">佣金结算</NuxtLink>
        <button class="px-btn" :disabled="loading" @click="refresh">{{ loading ? '刷新中' : '刷新' }}</button>
      </div>
    </section>

    <section class="px-kpi-grid">
      <article class="px-kpi dark">
        <span>本月佣金</span>
        <strong>¥{{ overview.commission_month || 0 }}</strong>
        <small>来自代理资料统计。</small>
      </article>
      <article class="px-kpi">
        <span>客户充值</span>
        <strong>¥{{ overview.customer_recharge || totalCustomerRecharge }}</strong>
        <small>按客户订单汇总。</small>
      </article>
      <article class="px-kpi">
        <span>返佣记录</span>
        <strong>{{ records.length }}</strong>
        <small>一级和二级返佣都会显示。</small>
      </article>
      <article class="px-kpi">
        <span>零售加价</span>
        <strong>{{ Math.round((overview.retail_markup_rate || 0) * 100) }}%</strong>
        <small>由代理设置页面调整。</small>
      </article>
    </section>

    <section class="px-card">
      <div class="px-section-head">
        <div>
          <p class="px-eyebrow">COMMISSION RECORDS</p>
          <h2>收益明细</h2>
        </div>
        <NuxtLink class="px-btn-secondary" to="/affiliate">提现</NuxtLink>
      </div>
      <div class="px-data-table">
        <article v-for="item in records" :key="item.id" class="px-data-row record-row">
          <strong>{{ item.from_user || item.source || '客户订单' }}</strong>
          <span>{{ item.level || 1 }} 级</span>
          <span>¥{{ item.commission || item.amount || 0 }}</span>
          <span class="px-status" :class="item.status === 'settled' ? 'ok' : 'warn'">{{ statusLabel(item.status) }}</span>
        </article>
        <div v-if="records.length === 0" class="px-empty">
          <strong>暂无收益</strong>
          <span>客户充值或消费后会产生返佣记录。</span>
        </div>
      </div>
    </section>
  </AppAgentShell>
</template>

<script setup lang="ts">
definePageMeta({ middleware: ['auth'] })

const { apiFetch } = useApiClient()
const { notifySuccess } = useAppFeedback()
const overview = ref<any>({})
const records = ref<any[]>([])
const customers = ref<any[]>([])
const loading = ref(false)

const totalCustomerRecharge = computed(() => customers.value.reduce((sum, item) => sum + Number(item.recharge_amount || 0), 0))

onMounted(load)

async function load() {
  loading.value = true
  try {
    const [agentResponse, recordsResponse] = await Promise.all([
      apiFetch<any>('/api/agent/overview'),
      apiFetch<any>('/api/affiliate/records')
    ])
    overview.value = agentResponse.data?.profile || {}
    customers.value = agentResponse.data?.customers || []
    records.value = recordsResponse.data || []
  } finally {
    loading.value = false
  }
}

async function refresh() {
  await load()
  notifySuccess('收益数据已刷新')
}

function statusLabel(value: string) {
  return ({ pending: '待结算', settled: '已结算', rejected: '已驳回' } as Record<string, string>)[value] || value || '待结算'
}
</script>

<style scoped>
.record-row {
  grid-template-columns: minmax(0, 1fr) 80px 120px 96px;
}

@media (max-width: 900px) {
  .record-row {
    grid-template-columns: 1fr;
  }
}
</style>

<template>
  <AppAgentShell subtitle="佣金结算">
    <section class="px-page-head">
      <div>
        <h1>佣金结算</h1>
        <p>查看可结算佣金、历史提现和结算状态。</p>
      </div>
      <div class="px-actions">
        <NuxtLink class="px-btn-ghost" to="/agent/earnings">收益订单</NuxtLink>
        <NuxtLink class="px-btn" to="/affiliate">发起提现</NuxtLink>
      </div>
    </section>

    <section class="px-grid-2">
      <article class="px-dark-card">
        <p class="px-eyebrow">AVAILABLE</p>
        <AppSkeleton v-if="!ready" height="40px" width="160px" radius="10px" />
        <h2 v-else>¥{{ formatNum(overview.available_commission ?? overview.commission_month) }}</h2>
        <p>可结算金额按已确认的返佣记录实时汇总，提现申请提交后会进入人工审核。</p>
      </article>
      <article class="px-card">
        <p class="px-eyebrow">RULE</p>
        <h2>结算规则</h2>
        <p class="px-muted">默认按一级和二级返佣记录汇总，具体比例以平台当前的结算策略为准。</p>
      </article>
    </section>

    <section class="px-card">
      <div class="px-section-head">
        <div>
          <p class="px-eyebrow">RECORDS</p>
          <h2>结算记录</h2>
        </div>
        <button class="px-btn" :disabled="loading" @click="refresh">{{ loading ? '刷新中' : '刷新' }}</button>
      </div>
      <div class="px-data-table">
        <!-- 首屏加载骨架 -->
        <AppSkeleton v-if="!ready" variant="lines" :lines="6" height="20px" gap="18px" last-width="100%" />
        <template v-else>
          <article v-for="item in records" :key="item.id" class="px-data-row record-row">
            <strong>{{ item.from_user || '佣金记录' }}</strong>
            <span class="record-amount">¥{{ formatNum(item.commission ?? item.amount) }}</span>
            <span>{{ item.created_at ? new Date(item.created_at).toLocaleDateString('zh-CN') : '待同步' }}</span>
            <span class="px-status" :class="item.status === 'settled' ? 'ok' : 'warn'">{{ statusLabel(item.status) }}</span>
          </article>
          <div v-if="records.length === 0" class="px-empty">
            <strong>暂无结算记录</strong>
            <span>产生返佣后可在这里查看状态。</span>
          </div>
        </template>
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
const loading = ref(false)
const ready = ref(false) // 首屏数据是否就绪（仅首次显示骨架，刷新保留内容）

onMounted(load)

async function load() {
  loading.value = true
  try {
    const [agentResponse, settlementResponse] = await Promise.all([
      apiFetch<any>('/api/agent/overview'),
      apiFetch<any>('/api/agent/settlements')
    ])
    overview.value = agentResponse.data?.profile || {}
    records.value = settlementResponse.data || []
  } finally {
    loading.value = false
    ready.value = true
  }
}

async function refresh() {
  await load()
  notifySuccess('结算记录已刷新')
}

function statusLabel(value: string) {
  return ({ pending: '待结算', settled: '已结算', rejected: '已驳回' } as Record<string, string>)[value] || value || '待结算'
}

function formatNum(value: number | string) {
  return (Number(value) || 0).toLocaleString('zh-CN', { maximumFractionDigits: 0 })
}
</script>

<style scoped>
/* 页头与新版代理页统一：22px 标题、无大卡片底（覆盖全局 px-page-head 旧样式） */
section.px-page-head {
  min-height: auto !important;
  margin: 0 !important;
  padding: 0 !important;
  border: 0 !important;
  border-radius: 0 !important;
  background: transparent !important;
  box-shadow: none !important;
}
section.px-page-head h1 {
  margin: 0 0 4px !important;
  font-size: 22px !important;
  font-weight: 760 !important;
  line-height: 1.1 !important;
  letter-spacing: 0 !important;
}

/* 可结算金额是页面最重要的数字：加大加重 + 等宽数字 */
.px-dark-card h2 {
  font-size: 32px;
  font-weight: 800;
  letter-spacing: -0.02em;
  font-variant-numeric: tabular-nums;
}

.record-row {
  grid-template-columns: minmax(0, 1fr) 120px 140px 96px;
  font-variant-numeric: tabular-nums;
}

/* 佣金金额是该行的核心数字：金色点缀 + 加重 */
.record-amount {
  color: var(--ds-accent-strong);
  font-weight: 700;
}

@media (max-width: 900px) {
  .record-row {
    grid-template-columns: 1fr;
  }
}
</style>

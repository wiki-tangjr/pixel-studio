<template>
  <AppAgentShell subtitle="客户管理">
    <section class="px-page-head">
      <div>
        <p class="px-eyebrow">CUSTOMER OPS</p>
        <h1>客户管理</h1>
        <p>查看代理名下客户、充值贡献和生成活跃度，客户隐私权限由总后台统一控制。</p>
      </div>
      <div class="px-actions">
        <NuxtLink class="px-btn-ghost" to="/agent">代理首页</NuxtLink>
        <button class="px-btn" :disabled="loading" @click="refresh">{{ loading ? '刷新中' : '刷新' }}</button>
      </div>
    </section>

    <section class="px-kpi-grid">
      <article class="px-kpi dark">
        <span>客户数</span>
        <strong>{{ customers.length }}</strong>
        <small>来自当前代理资料绑定关系。</small>
      </article>
      <article class="px-kpi">
        <span>累计充值</span>
        <strong>¥{{ totalRecharge }}</strong>
        <small>按客户充值金额汇总。</small>
      </article>
      <article class="px-kpi">
        <span>生成任务</span>
        <strong>{{ totalTasks }}</strong>
        <small>用于判断客户活跃。</small>
      </article>
      <article class="px-kpi">
        <span>作品权限</span>
        <strong>{{ canViewWorks ? '开启' : '关闭' }}</strong>
        <small>总后台控制是否可看客户图片。</small>
      </article>
    </section>

    <section class="px-card">
      <div class="px-section-head">
        <div>
          <p class="px-eyebrow">CUSTOMER LIST</p>
          <h2>客户列表</h2>
        </div>
        <NuxtLink class="px-btn-secondary" to="/agent/invites">邀请客户</NuxtLink>
      </div>
      <div class="px-data-table">
        <article v-for="customer in customers" :key="customer.id" class="px-data-row customer-row">
          <strong>{{ customer.nickname }}</strong>
          <span>充值 ¥{{ customer.recharge_amount || 0 }}</span>
          <span>任务 {{ customer.task_count || 0 }}</span>
          <span class="px-status ok">已归属</span>
        </article>
        <div v-if="customers.length === 0" class="px-empty">
          <strong>暂无客户</strong>
          <span>复制邀请链接后，新客户会出现在这里。</span>
        </div>
      </div>
    </section>
  </AppAgentShell>
</template>

<script setup lang="ts">
definePageMeta({ middleware: ['auth'] })

const { apiFetch } = useApiClient()
const { notifySuccess } = useAppFeedback()
const customers = ref<any[]>([])
const policy = ref<any>({})
const loading = ref(false)

const totalRecharge = computed(() => customers.value.reduce((sum, item) => sum + Number(item.recharge_amount || 0), 0))
const totalTasks = computed(() => customers.value.reduce((sum, item) => sum + Number(item.task_count || 0), 0))
const canViewWorks = computed(() => Boolean(policy.value.allow_agent_view_customer_images))

onMounted(load)

async function load() {
  loading.value = true
  try {
    const [overviewResponse, customersResponse] = await Promise.all([
      apiFetch<any>('/api/agent/overview'),
      apiFetch<any>('/api/agent/customers')
    ])
    policy.value = overviewResponse.data?.policy || {}
    customers.value = customersResponse.data || overviewResponse.data?.customers || []
  } finally {
    loading.value = false
  }
}

async function refresh() {
  await load()
  notifySuccess('客户列表已刷新')
}
</script>

<style scoped>
.customer-row {
  grid-template-columns: minmax(0, 1fr) 150px 120px 92px;
}

@media (max-width: 900px) {
  .customer-row {
    grid-template-columns: 1fr;
  }
}
</style>

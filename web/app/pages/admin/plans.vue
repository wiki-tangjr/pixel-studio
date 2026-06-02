<template>
  <AppAdminShell subtitle="套餐配置">
    <section class="px-page-head">
      <div>
        <p class="px-eyebrow">PLANS</p>
        <h1>套餐与计费</h1>
        <p>查看前台可购买套餐和计费规则。当前套餐来自公开支付接口，编辑能力在运营设置中维护。</p>
      </div>
      <div class="px-actions">
        <NuxtLink class="px-btn-ghost" to="/admin/operations">运营设置</NuxtLink>
        <button class="px-btn" :disabled="loading" @click="refresh">{{ loading ? '刷新中' : '刷新' }}</button>
      </div>
    </section>

    <section class="px-kpi-grid">
      <article class="px-kpi dark">
        <span>套餐数</span>
        <strong>{{ plans.length }}</strong>
        <small>公开购买页使用同一份数据。</small>
      </article>
      <article class="px-kpi">
        <span>最低充值</span>
        <strong>{{ billing.min_recharge_amount || 0 }}</strong>
        <small>{{ billing.credit_unit_name || '算力点' }}</small>
      </article>
      <article class="px-kpi">
        <span>游客试用</span>
        <strong>{{ billing.free_trial_credits || 0 }}</strong>
        <small>游客体验额度。</small>
      </article>
      <article class="px-kpi">
        <span>后端状态</span>
        <strong>只读</strong>
        <small>编辑接口在运营设置页。</small>
      </article>
    </section>

    <section class="px-card">
      <div class="px-section-head">
        <div>
          <p class="px-eyebrow">PUBLIC PLANS</p>
          <h2>前台套餐</h2>
        </div>
        <NuxtLink class="px-btn-secondary" to="/billing">查看购买页</NuxtLink>
      </div>
      <div class="plan-grid">
        <article v-for="plan in plans" :key="plan.amount" class="px-card plan-card">
          <p class="px-eyebrow">{{ plan.label }}</p>
          <h2>{{ plan.amount }} 元</h2>
          <p class="px-muted">{{ plan.credits }} {{ billing.credit_unit_name || '算力点' }}</p>
        </article>
        <div v-if="plans.length === 0" class="px-empty">
          <strong>暂无套餐</strong>
          <span>请在后端补充 `/api/payment/plans` 或运营设置。</span>
        </div>
      </div>
    </section>
  </AppAdminShell>
</template>

<script setup lang="ts">
definePageMeta({ middleware: ['admin'] })

const { apiFetch } = useApiClient()
const { notifySuccess } = useAppFeedback()
const plans = ref<any[]>([])
const billing = ref<any>({})
const loading = ref(false)

onMounted(load)

async function load() {
  loading.value = true
  try {
    const [plansResponse, configResponse] = await Promise.all([
      apiFetch<any>('/api/payment/plans'),
      apiFetch<any>('/api/public/config')
    ])
    plans.value = plansResponse.data?.plans || []
    billing.value = configResponse.data?.operations_settings?.billing || {}
  } finally {
    loading.value = false
  }
}

async function refresh() {
  await load()
  notifySuccess('套餐数据已刷新')
}
</script>

<style scoped>
.plan-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 14px;
}

.plan-card {
  box-shadow: none !important;
}

@media (max-width: 900px) {
  .plan-grid {
    grid-template-columns: 1fr;
  }
}
</style>

<template>
  <AppAdminShell>
    <AppTopbar eyebrow="返佣管理" title="返佣与提现" subtitle="管理一级/二级返佣记录、提现申请和结算状态。">
      <NuxtLink class="nav-btn" to="/admin">配置中心</NuxtLink>
      <NuxtLink class="nav-btn" to="/admin/operations">返佣规则</NuxtLink>
      <button class="primary-btn" :disabled="loading" @click="refresh">{{ loading ? '刷新中' : '刷新' }}</button>
    </AppTopbar>
    <section class="grid">
      <article class="panel">
        <p class="panel-title">返佣记录</p>
        <div v-for="item in data.records" :key="item.id" class="row">
          <strong>{{ item.from_user }}</strong><span>{{ item.level }} 级</span><span>{{ item.commission }} 元</span><span>{{ item.status }}</span>
        </div>
        <div v-if="!data.records?.length" class="px-empty"><strong>暂无返佣</strong><span>客户充值或消费后会产生记录。</span></div>
      </article>
      <article class="panel">
        <p class="panel-title">提现申请</p>
        <div v-for="item in data.withdraws" :key="item.id" class="row">
          <strong>{{ item.account }}</strong><span>{{ item.amount }} 元</span><span>{{ item.status }}</span>
        </div>
        <p v-if="!data.withdraws?.length" class="hint">暂无提现申请。</p>
      </article>
    </section>
  </AppAdminShell>
</template>

<script setup lang="ts">
definePageMeta({ middleware: ['admin'] })
const { apiFetch } = useApiClient()
const { notifySuccess } = useAppFeedback()
const data = ref<any>({ records: [], withdraws: [] })
const loading = ref(false)
onMounted(load)
async function load() {
  loading.value = true
  try {
    const response = await apiFetch<any>('/api/admin/affiliate/records')
    data.value = response.data || data.value
  } finally {
    loading.value = false
  }
}
async function refresh() {
  await load()
  notifySuccess('返佣数据已刷新')
}
</script>

<style scoped>
.grid { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }
.panel { border: 1px solid var(--ds-border); border-radius: var(--ds-radius-card); background: var(--ds-surface); box-shadow: var(--ds-shadow); padding: 18px; }
.panel-title { margin: 0 0 14px; color: var(--ds-accent); font-size: 11px; letter-spacing: .12em; text-transform: uppercase; font-weight: 820; }
.row { display: grid; grid-template-columns: minmax(0, 1fr) 72px 112px 88px; gap: 10px; align-items: center; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control); background: var(--ds-surface-2); padding: 12px; margin-bottom: 8px; }
.row strong { color: var(--ds-heading); font-size: 14px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.row span { color: var(--ds-muted); font-size: 13px; font-weight: 680; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.nav-btn, .primary-btn { display: inline-flex; align-items: center; justify-content: center; min-height: 38px; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control); padding: 0 12px; text-decoration: none; font-weight: 760; cursor: pointer; }
.nav-btn { background: var(--ds-surface-2); color: var(--ds-heading); }
.primary-btn { border-color: transparent; background: var(--ds-primary); color: var(--ds-primary-text); }
.hint { color: var(--ds-muted); }
@media (max-width: 1000px) { .grid, .row { grid-template-columns: 1fr; } }
</style>

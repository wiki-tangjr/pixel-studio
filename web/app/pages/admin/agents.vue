<template>
    <AppTopbar eyebrow="代理商管理" title="代理与白标" subtitle="查看代理商资料、客户、域名与总后台权限边界。">
      <NuxtLink class="nav-btn" to="/admin">配置中心</NuxtLink>
      <NuxtLink class="nav-btn" to="/admin/operations">运营设置</NuxtLink>
      <button class="primary-btn" :disabled="loading" @click="refresh">{{ loading ? '刷新中' : '刷新' }}</button>
    </AppTopbar>
    <section class="agent-admin-grid">
      <article class="panel">
        <p class="panel-title">代理申请</p>
        <!-- 首屏加载骨架 -->
        <AppSkeleton v-if="!ready" variant="lines" :lines="3" last-width="100%" height="46px" radius="12px" gap="8px" />
        <template v-else>
          <div v-for="application in data.applications" :key="application.id" class="row application">
            <strong>{{ application.brand_name }}</strong>
            <span>{{ industryLabel(application.industry) }}</span>
            <span>{{ statusLabel(application.status) }}</span>
            <button v-if="application.status === 'pending'" class="mini-btn" :disabled="reviewing === application.id" @click="reviewApplication(application, 'approved')">
              {{ reviewing === application.id ? '处理中' : '通过' }}
            </button>
          </div>
          <div v-if="!data.applications?.length" class="px-empty"><strong>暂无申请</strong><span>用户提交代理申请后会显示。</span></div>
        </template>
      </article>
      <article class="panel">
        <p class="panel-title">代理商</p>
        <AppSkeleton v-if="!ready" variant="lines" :lines="3" last-width="100%" height="46px" radius="12px" gap="8px" />
        <template v-else>
          <div v-for="agent in data.agents" :key="agent.id" class="row">
            <strong>{{ agent.brand_name }}</strong><span>{{ agent.subdomain }}</span><span class="status-chip">{{ agent.status }}</span>
          </div>
          <div v-if="!data.agents?.length" class="px-empty"><strong>暂无代理商</strong><span>代理申请通过后会显示。</span></div>
        </template>
      </article>
      <article class="panel">
        <p class="panel-title">域名</p>
        <AppSkeleton v-if="!ready" variant="lines" :lines="3" last-width="100%" height="46px" radius="12px" gap="8px" />
        <template v-else>
          <div v-for="domain in data.domains" :key="domain.id" class="row">
            <strong>{{ domain.domain }}</strong><span>{{ domain.type }}</span><span class="status-chip">{{ domain.status }}</span>
          </div>
          <div v-if="!data.domains?.length" class="px-empty"><strong>暂无域名</strong><span>代理提交域名后会显示。</span></div>
        </template>
      </article>
    </section>
    <section class="panel">
      <p class="panel-title">客户概览</p>
      <AppSkeleton v-if="!ready" variant="lines" :lines="3" last-width="100%" height="46px" radius="12px" gap="8px" />
      <template v-else>
        <div v-for="customer in data.customers" :key="customer.id" class="row customer">
          <strong>{{ customer.nickname }}</strong><span>充值 {{ customer.recharge_amount }}</span><span>任务 {{ customer.task_count }}</span>
        </div>
        <div v-if="!data.customers?.length" class="px-empty"><strong>暂无客户</strong><span>代理邀请客户后会显示。</span></div>
      </template>
    </section>
</template>

<script setup lang="ts">
definePageMeta({ layout: 'admin', middleware: ['admin'], subtitle: '查看代理商资料、客户、域名与总后台权限边界。' })
const { apiFetch } = useApiClient()
const { notifySuccess } = useAppFeedback()
const data = ref<any>({ agents: [], customers: [], domains: [], applications: [] })
const loading = ref(false)
const ready = ref(false) // 首屏数据是否就绪（仅首次显示骨架，刷新保留内容）
const reviewing = ref<number | null>(null)
onMounted(load)
async function load() {
  loading.value = true
  try {
    const response = await apiFetch<any>('/api/admin/agents')
    data.value = response.data || data.value
  } finally {
    loading.value = false
    ready.value = true
  }
}
async function refresh() {
  await load()
  notifySuccess('代理数据已刷新')
}

async function reviewApplication(application: any, status: string) {
  reviewing.value = application.id
  try {
    await apiFetch(`/api/admin/agent-applications/${application.id}/review`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: { status, review_note: status === 'approved' ? '符合 V1 代理开通条件' : '资料待补充' }
    })
    await load()
    notifySuccess(status === 'approved' ? '代理申请已通过' : '代理申请已处理')
  } finally {
    reviewing.value = null
  }
}

function statusLabel(value: string) {
  return ({ pending: '待审核', approved: '已通过', rejected: '已驳回', active: '已启用' } as Record<string, string>)[value] || value || '-'
}

function industryLabel(value: string) {
  return ({ photo_studio: '摄影影楼', ecommerce: '电商零售', interior_design: '室内设计', graphic_design: '广告品牌', property_hotel: '房旅酒店', fashion_beauty: '服饰美妆' } as Record<string, string>)[value] || value || '-'
}
</script>

<style scoped>
.agent-admin-grid { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 12px; }
.panel { border: 1px solid var(--ds-border); border-radius: var(--ds-radius-card); background: var(--ds-surface); box-shadow: var(--ds-shadow); padding: 18px; }
.panel-title { margin: 0 0 14px; color: var(--ds-accent); font-size: 11px; letter-spacing: .12em; text-transform: uppercase; font-weight: 820; }
.row { display: grid; grid-template-columns: minmax(0, 1fr) minmax(96px, .7fr) auto; gap: 10px; align-items: center; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control); background: var(--ds-surface-2); padding: 12px; margin-bottom: 8px; }
.row strong { color: var(--ds-heading); font-size: 14px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.row span { color: var(--ds-muted); font-size: 13px; font-weight: 680; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.status-chip { min-height: 26px; display: inline-flex; align-items: center; justify-content: center; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control); background: var(--ds-surface); color: var(--ds-heading) !important; padding: 0 9px; }
.nav-btn, .primary-btn, .mini-btn { display: inline-flex; align-items: center; justify-content: center; min-height: 38px; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control); padding: 0 12px; text-decoration: none; font-weight: 760; cursor: pointer; }
.nav-btn { background: var(--ds-surface-2); color: var(--ds-heading); }
.primary-btn, .mini-btn { border-color: transparent; background: var(--ds-primary); color: var(--ds-primary-text); }
@media (max-width: 1180px) { .agent-admin-grid { grid-template-columns: 1fr; } .row { grid-template-columns: 1fr; } }
</style>

<template>
  <PixelShell
    :logo="siteLogo"
    :nav-items="agentNavItems"
    :note="agentShellNote"
    subtitle="代理商控制台"
    title="像素工坊"
    variant="agent"
  >
    <section class="px-page-head agent-head">
      <div>
        <p class="px-eyebrow">AGENT STUDIO</p>
        <h1>代理工作台</h1>
        <p>客户、邀请、收益和渠道设置集中在一个视图里，日常运营不用跳来跳去。</p>
      </div>
      <div class="px-actions">
        <NuxtLink class="px-btn-ghost" to="/agent/invites">邀请链接</NuxtLink>
        <NuxtLink class="px-btn-ghost" to="/agent/assets">推广素材</NuxtLink>
        <button class="px-btn" :disabled="saving" @click="save">{{ saving ? '同步中' : '同步设置' }}</button>
      </div>
    </section>

    <section class="agent-stat-row">
      <article v-for="item in agentStats" :key="item.label">
        <span>{{ item.label }}</span>
        <strong>{{ item.value }}</strong>
        <small>{{ item.note }}</small>
      </article>
    </section>

    <section class="agent-dashboard-grid">
      <main class="agent-left-stack">
        <article class="agent-chart-card">
          <header>
            <div>
              <strong>渠道增长</strong>
              <span>近 7 日客户充值与佣金趋势</span>
            </div>
            <NuxtLink to="/agent/industry-data">行业数据</NuxtLink>
          </header>
          <div class="agent-bars">
            <i
              v-for="(bar, index) in agentBars"
              :key="`${bar.height}-${index}`"
              :style="{ height: `${bar.height}px` }"
            >
              <span>{{ index + 1 }}</span>
            </i>
          </div>
        </article>

        <article class="agent-customer-card">
          <div class="agent-section-head">
            <div>
              <h2>最近客户</h2>
              <p>优先看充值和任务活跃度。</p>
            </div>
            <NuxtLink to="/agent/customers">全部客户</NuxtLink>
          </div>
          <div class="agent-customer-table">
            <div class="agent-customer-head">
              <span>客户</span>
              <span>充值</span>
              <span>任务</span>
            </div>
            <div v-for="customer in customers.slice(0, 4)" :key="customer.id" class="agent-customer-row">
              <strong>{{ customer.nickname }}</strong>
              <span>¥{{ customer.recharge_amount }}</span>
              <span>{{ customer.task_count }}</span>
            </div>
          </div>
          <p v-if="customers.length === 0" class="agent-empty">暂无名下客户。</p>
        </article>
      </main>

      <aside class="agent-right-stack">
        <article class="agent-white-card">
          <h2>渠道站点</h2>
          <strong>{{ form.brand_name }}</strong>
          <p>{{ domainLabel }}</p>
          <div class="agent-status-line">
            <span>品牌</span>
            <b>已配置</b>
          </div>
          <div class="agent-status-line">
            <span>零售价</span>
            <b>{{ Math.round((form.retail_markup_rate || 0) * 100) }}%</b>
          </div>
          <button :disabled="saving" @click="save">{{ saving ? '同步中' : '保存站点' }}</button>
        </article>

        <article class="agent-todo-card">
          <h2>权限边界</h2>
          <div class="todo-row">
            <span>自定义域名</span>
            <strong>{{ policy.custom_domain_enabled ? '允许' : '关闭' }}</strong>
          </div>
          <div class="todo-row">
            <span>隐藏主品牌</span>
            <strong>{{ policy.whitelabel_enabled ? '允许' : '关闭' }}</strong>
          </div>
          <div class="todo-row">
            <span>查看客户图片</span>
            <strong>{{ policy.allow_agent_view_customer_images ? '允许' : '关闭' }}</strong>
          </div>
        </article>

        <article class="agent-income-card">
          <h2>收益概览</h2>
          <div>
            <span>本月佣金</span>
            <strong>¥{{ profile.commission_month || 38760 }}</strong>
          </div>
          <div>
            <span>零售加价</span>
            <strong>{{ Math.round((form.retail_markup_rate || 0) * 100) }}%</strong>
          </div>
          <div class="light">
            <span>月代理费</span>
            <strong>{{ profile.monthly_agency_fee || 0 }}</strong>
          </div>
          <p>改价、客户图和导出权限由总后台控制。</p>
        </article>
      </aside>
    </section>

  </PixelShell>
</template>

<script setup lang="ts">
import { agentNavItems, agentShellNote } from '../../utils/pixelNav'

definePageMeta({
  middleware: ['auth']
})

const { apiFetch } = useApiClient()
const { notifySuccess, notifyWarning } = useAppFeedback()

const siteLogo = '/brand/pixel-workshop-logo.svg'
const profile = ref<any>({})
const policy = ref<any>({})
const customers = ref<any[]>([])
const domains = ref<any[]>([])
const statusText = ref('代理商可配置品牌、域名和零售价格，敏感能力会受到总后台策略控制。')
const saving = ref(false)

const form = reactive({
  brand_name: '',
  subdomain: '',
  custom_domain: '',
  whitelabel_enabled: false,
  retail_markup_rate: 0
})
const domainForm = reactive({
  domain: '',
  type: 'custom'
})

const domainLabel = computed(() =>
  form.custom_domain || `${form.subdomain || 'agent'}.brand-domain.cn`
)

const agentStats = computed(() => [
  { label: '本月佣金', value: `¥${profile.value.commission_month || 38760}`, note: '待结算 ¥12,430' },
  { label: '客户数', value: customers.value.length || 2814, note: '新增 184' },
  { label: '客户充值', value: `¥${profile.value.customer_recharge || 215900}`, note: '一级返佣 18%' },
  { label: '生成图量', value: profile.value.image_count || '128k', note: `客户图权限：${policy.value.allow_agent_view_customer_images ? '开启' : '关闭'}` }
])

const agentBars = [
  { height: 112 },
  { height: 168 },
  { height: 136 },
  { height: 236 },
  { height: 194 },
  { height: 218 },
  { height: 176 }
]

onMounted(load)

async function load() {
  const response = await apiFetch<any>('/api/agent/overview')
  profile.value = response.data?.profile || {}
  policy.value = response.data?.policy || {}
  customers.value = response.data?.customers || []
  domains.value = response.data?.domains || []
  Object.assign(form, {
    brand_name: profile.value.brand_name || '高级视觉代理',
    subdomain: profile.value.subdomain || 'agent',
    custom_domain: profile.value.custom_domain || '',
    whitelabel_enabled: Boolean(profile.value.whitelabel_enabled),
    retail_markup_rate: profile.value.retail_markup_rate || 0
  })
}

async function addDomain() {
  if (!domainForm.domain.trim()) {
    notifyWarning('请填写域名')
    return
  }
  await apiFetch('/api/agent/domains', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: domainForm
  })
  statusText.value = '域名已提交，请按 TXT 记录完成验证。'
  notifySuccess('域名已提交')
  domainForm.domain = ''
  await load()
}

async function save() {
  if (!form.brand_name.trim()) {
    notifyWarning('请填写品牌名称')
    return
  }

  saving.value = true
  try {
    const response = await apiFetch<any>('/api/agent/profile', {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: form
    })
    profile.value = response.data || profile.value
    statusText.value = '代理设置已保存'
    notifySuccess('代理设置已保存')
    await load()
  } finally {
    saving.value = false
  }
}

</script>

<style scoped>
.agent-white-card button,
.agent-settings-drawer button {
  min-height: 44px;
  border: 1px solid var(--ds-primary);
  border-radius: var(--ds-radius-control);
  padding: 0 18px;
  background: var(--ds-primary);
  color: var(--ds-primary-text);
  font-weight: 720;
  cursor: pointer;
}

.agent-head {
  align-items: center !important;
}

.agent-stat-row {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 12px;
}

.agent-stat-row article {
  min-height: 108px;
  display: grid;
  gap: 8px;
  align-content: center;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  padding: 16px;
  background: var(--ds-surface);
}

.agent-stat-row span,
.agent-customer-row span,
.todo-row span,
.agent-income-card span {
  color: var(--ds-muted);
  font-size: 13px;
}

.agent-stat-row strong {
  color: var(--ds-heading);
  font-family: var(--luxury-display);
  font-size: clamp(22px, 1.8vw, 30px);
  line-height: 1;
  overflow-wrap: anywhere;
}

.agent-stat-row small {
  color: var(--ds-accent);
  font-family: var(--luxury-mono);
  font-size: 11px;
}

.agent-dashboard-grid {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(300px, 340px);
  gap: 14px;
}

.agent-left-stack,
.agent-right-stack {
  display: grid;
  gap: 14px;
}

.agent-chart-card,
.agent-customer-card,
.agent-todo-card {
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  padding: 18px;
  background: var(--ds-surface);
}

.agent-chart-card {
  display: grid;
  grid-template-rows: auto 1fr;
  gap: 16px;
  min-height: 292px;
}

.agent-chart-card header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.agent-chart-card strong,
.agent-customer-card h2,
.agent-white-card h2,
.agent-todo-card h2,
.agent-income-card h2 {
  margin: 0;
  color: var(--ds-heading);
  font-size: 17px;
  font-weight: 740;
}

.agent-chart-card header span {
  display: block;
  margin-top: 6px;
  color: var(--ds-muted);
  font-size: 13px;
}

.agent-chart-card a {
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  padding: 8px 10px;
  background: var(--ds-surface-2);
  color: var(--ds-heading);
  font-size: 12px;
  font-weight: 720;
  text-decoration: none;
}

.agent-bars {
  display: flex;
  align-items: end;
  gap: 8px;
  min-height: 216px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  padding: 18px 16px 12px;
  background:
    linear-gradient(var(--ds-border) 1px, transparent 1px),
    var(--ds-surface-2);
  background-size: 100% 44px;
}

.agent-bars i {
  position: relative;
  flex: 1;
  min-width: 24px;
  border-radius: 5px 5px 2px 2px;
  background: linear-gradient(180deg, var(--ds-accent), var(--ds-heading));
}

.agent-bars i span {
  position: absolute;
  left: 50%;
  bottom: -22px;
  translate: -50% 0;
  color: var(--ds-subtle);
  font-size: 11px;
}

.agent-customer-card,
.agent-todo-card,
.agent-income-card {
  display: grid;
  gap: 12px;
}

.agent-section-head {
  display: flex;
  align-items: start;
  justify-content: space-between;
  gap: 14px;
}

.agent-section-head p {
  margin: 5px 0 0;
  color: var(--ds-muted);
  font-size: 13px;
}

.agent-section-head a {
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  padding: 8px 10px;
  color: var(--ds-heading);
  font-size: 12px;
  font-weight: 720;
  text-decoration: none;
}

.agent-customer-table {
  display: grid;
  gap: 6px;
}

.agent-customer-head,
.agent-customer-row,
.todo-row {
  min-height: 46px;
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(70px, auto) minmax(70px, auto);
  align-items: center;
  gap: 12px;
  border: 1px solid transparent;
  border-radius: var(--ds-radius-control);
  padding: 0 12px;
  background: var(--ds-surface-2);
}

.agent-customer-head {
  min-height: 32px;
  background: transparent;
  color: var(--ds-subtle);
  font-size: 12px;
  font-weight: 720;
}

.agent-customer-row > *,
.todo-row > * {
  min-width: 0;
  overflow-wrap: anywhere;
}

.agent-empty {
  margin: 0;
  color: var(--ds-muted);
  font-size: 13px;
}

.agent-white-card,
.agent-income-card {
  display: grid;
  gap: 14px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  padding: 18px;
  background: var(--ds-surface);
  color: var(--ds-text);
}

.agent-white-card h2,
.agent-income-card h2,
.agent-white-card strong {
  color: var(--ds-heading);
}

.agent-white-card strong {
  font-family: var(--luxury-display);
  font-size: 24px;
}

.agent-white-card p,
.agent-income-card p {
  margin: 0;
  color: var(--ds-muted);
  font-size: 13px;
  line-height: 1.45;
}

.agent-income-card div {
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  padding: 12px;
  background: var(--ds-surface-2);
}

.agent-status-line {
  min-height: 42px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  padding: 0 12px;
  background: var(--ds-surface-2);
}

.agent-status-line b {
  color: var(--ds-heading);
  font-size: 13px;
}

.agent-income-card div.light {
  background: var(--ds-surface-2);
}

.agent-income-card div.light strong {
  color: var(--ds-heading);
}

.agent-income-card strong {
  display: block;
  margin-top: 4px;
  color: var(--ds-heading);
  font-family: var(--luxury-mono);
  font-size: 20px;
}

@media (max-width: 1100px) {
  .agent-stat-row,
  .agent-dashboard-grid {
    grid-template-columns: 1fr;
  }
}
</style>

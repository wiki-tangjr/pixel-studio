<template>
  <AppAdminShell>
    <section class="px-page-head">
      <div>
        <p class="px-eyebrow">SERVICE SANDBOX</p>
        <h1>外部服务联调</h1>
        <p>支付、模型、存储、通知和监控都在沙箱里检查，真实生产调用默认受保护。</p>
      </div>
      <div class="px-actions">
        <button class="px-btn-ghost" :disabled="loading" @click="loadServices">{{ loading ? '刷新中' : '刷新状态' }}</button>
        <NuxtLink class="px-btn-ghost" to="/admin/config-center">配置中心</NuxtLink>
        <NuxtLink class="px-btn-secondary" to="/admin/launch-readiness">上线体检</NuxtLink>
      </div>
    </section>

    <section class="px-grid-4">
      <article class="px-metric dark">
        <span>已通过</span>
        <strong>{{ readyCount }}</strong>
      </article>
      <article class="px-metric">
        <span>需检查</span>
        <strong>{{ warningCount }}</strong>
      </article>
      <article class="px-metric">
        <span>生产保护</span>
        <strong>{{ protectedCount }}</strong>
      </article>
      <article class="px-metric">
        <span>测试订单</span>
        <strong>{{ sandboxOrders.length }}</strong>
      </article>
    </section>

    <section class="px-card credential-handoff-card" :class="credentialHandoff.status || 'ready'">
      <div class="credential-head">
        <div>
          <p class="px-eyebrow">HANDOFF</p>
          <h2>待提供参数</h2>
          <p>{{ credentialHandoff.message || '补齐沙箱信息后，先测试连接再跑 UAT。' }}</p>
        </div>
        <span class="px-tag">{{ handoffStatusText }}</span>
      </div>
      <div class="handoff-metrics">
        <span>必填缺 <strong>{{ credentialHandoff.missing_required || 0 }}</strong></span>
        <span>可选缺 <strong>{{ credentialHandoff.missing_optional || 0 }}</strong></span>
        <span>服务器 <strong>{{ credentialHandoff.server_env_fields || 0 }}</strong></span>
        <span>后台 <strong>{{ credentialHandoff.admin_config_fields || 0 }}</strong></span>
      </div>
      <div class="handoff-list">
        <article v-for="item in visibleHandoffItems" :key="item.key" class="handoff-row" :class="item.status">
          <div>
            <h3>{{ item.name }}</h3>
            <p>{{ item.next_action }}</p>
            <small>{{ handoffFieldText(item) }}</small>
          </div>
          <span>{{ statusLabel(item.status) }}</span>
        </article>
      </div>
      <p class="handoff-fallback">未接真实沙箱时，可继续用本地沙箱完成演练。</p>
    </section>

    <section class="px-card credential-card">
      <div class="credential-head">
        <div>
          <p class="px-eyebrow">SANDBOX KEYS</p>
          <h2>沙箱参数</h2>
          <p>按服务确认必填项和填写位置。</p>
        </div>
        <span class="px-tag">{{ credentialMatrix.length }} 类</span>
      </div>
      <div class="credential-grid">
        <article v-for="item in credentialMatrix" :key="item.key" class="credential-row" :class="item.status">
          <div class="credential-title">
            <span>{{ statusLabel(item.status) }}</span>
            <div>
              <h3>{{ item.name }}</h3>
              <p>{{ item.summary }}</p>
            </div>
          </div>
          <div class="credential-meta">
            <span>必填缺 {{ item.required_missing || 0 }}</span>
            <span>敏感 {{ item.sensitive_fields || 0 }}</span>
            <span>服务器 {{ item.server_env_fields || 0 }}</span>
            <span>后台 {{ item.admin_config_fields || 0 }}</span>
          </div>
          <div class="credential-fields">
            <span v-for="field in visibleCredentialFields(item)" :key="field.key" :class="field.status">
              {{ compactFieldName(field.label || field.key) }}
            </span>
          </div>
        </article>
      </div>
    </section>

    <section v-if="loading" class="px-card">
      <p class="px-eyebrow">LOADING</p>
      <h2>正在读取联调状态</h2>
      <p class="px-muted">请稍候。</p>
    </section>

    <section v-else class="service-grid">
      <article v-for="service in services" :key="service.key" class="service-card" :class="service.status">
        <div class="service-head">
          <div>
            <p class="px-eyebrow">{{ service.category }}</p>
            <h2>{{ service.name }}</h2>
          </div>
          <span class="status-chip" :class="service.status">{{ statusLabel(service.status) }}</span>
        </div>
        <p class="service-message">{{ service.message }}</p>
        <div class="service-meta">
          <span>{{ service.mode }}</span>
          <span>{{ service.configured ? '已配置' : '待配置' }}</span>
          <span>{{ service.sandbox ? '沙箱' : '需保护' }}</span>
          <span v-if="service.production_blocked">生产保护</span>
        </div>
        <dl class="service-detail">
          <template v-for="item in detailRows(service)" :key="item.label">
            <dt>{{ item.label }}</dt>
            <dd>{{ item.value }}</dd>
          </template>
        </dl>
        <div v-if="service.requirements?.length" class="requirement-box">
          <div class="requirement-head">
            <span>接入清单</span>
            <small>{{ requirementSummary(service) }}</small>
          </div>
          <article v-for="item in service.requirements" :key="item.key" class="requirement-row" :class="item.status">
            <span class="requirement-dot" :class="item.status"></span>
            <div>
              <strong>{{ item.label }}</strong>
              <small>{{ requirementHint(item) }}</small>
            </div>
            <b>{{ requirementLabel(item.status) }}</b>
          </article>
        </div>
        <div class="service-actions">
          <button
            v-for="action in visibleActions(service)"
            :key="action.key"
            class="px-btn-ghost"
            :class="{ danger: action.dangerous }"
            :disabled="isBusy(service.key, action.key)"
            @click="runServiceAction(service.key, action.key)"
          >
            {{ isBusy(service.key, action.key) ? '执行中' : action.label }}
          </button>
        </div>
        <p v-if="service.last_test_at" class="last-test">最近：{{ formatTime(service.last_test_at) }} · {{ service.last_result }}</p>
      </article>
    </section>

    <section class="px-card sandbox-panel">
      <div>
        <p class="px-eyebrow">PAYMENT SANDBOX</p>
        <h2>支付沙箱订单</h2>
        <p class="px-muted">后台创建测试订单、模拟回调和查询状态，不会真实扣款。</p>
      </div>
      <div class="sandbox-actions">
        <button class="px-btn-ghost" :disabled="sandboxBusy" @click="createSandboxOrder">{{ sandboxBusy ? '创建中' : '创建沙箱单' }}</button>
        <button class="px-btn-secondary" :disabled="sandboxBusy || !activeOrderNo" @click="simulateCallback">{{ sandboxBusy ? '处理中' : '模拟回调' }}</button>
      </div>
      <div v-if="activeOrder" class="active-order">
        <span>{{ activeOrder.order_no }}</span>
        <strong>{{ activeOrder.status }}</strong>
        <span>{{ money(activeOrder.amount) }}</span>
      </div>
      <div v-if="sandboxOrders.length" class="orders-list">
        <button
          v-for="order in sandboxOrders"
          :key="order.order_no"
          class="order-row"
          :class="{ active: order.order_no === activeOrderNo }"
          @click="selectOrder(order)"
        >
          <span>{{ order.order_no }}</span>
          <strong>{{ order.status }}</strong>
          <span>{{ money(order.amount) }}</span>
        </button>
      </div>
      <p v-else class="px-muted">暂无沙箱订单。</p>
    </section>

    <section class="px-card audit-card">
      <div class="audit-head">
        <div>
          <p class="px-eyebrow">AUDIT</p>
          <h2>最近联调记录</h2>
        </div>
        <span>{{ recentTests.length }} 条</span>
      </div>
      <div v-if="recentTests.length" class="audit-list">
        <article v-for="item in recentTests" :key="item.id" class="audit-row">
          <span class="status-dot" :class="item.status"></span>
          <div>
            <strong>{{ serviceName(item.service) }} · {{ actionName(item.action) }}</strong>
            <p>{{ item.message }}</p>
          </div>
          <time>{{ formatTime(item.created_at) }}</time>
        </article>
      </div>
      <p v-else class="px-muted">还没有联调记录。</p>
    </section>
  </AppAdminShell>
</template>

<script setup lang="ts">
definePageMeta({
  middleware: ['admin']
})

type ServiceAction = {
  key: string
  label: string
  dangerous?: boolean
}

type ServiceRequirement = {
  key: string
  label: string
  status: string
  configured: boolean
  required: boolean
  sensitive?: boolean
  source?: string
  hint?: string
}

type ServiceStatus = {
  key: string
  name: string
  category: string
  status: string
  mode: string
  message: string
  configured: boolean
  sandbox: boolean
  production_blocked: boolean
  last_test_at?: string
  last_result?: string
  actions: ServiceAction[]
  requirements?: ServiceRequirement[]
  detail?: Record<string, any>
}

type SandboxOrder = {
  order_no: string
  provider_id: string
  amount: number
  status: string
}

const { apiFetch } = useApiClient()
const { notifySuccess, notifyWarning } = useAppFeedback()

const loading = ref(true)
const busyKey = ref('')
const sandboxBusy = ref(false)
const services = ref<ServiceStatus[]>([])
const credentialMatrix = ref<any[]>([])
const credentialHandoff = ref<any>({ items: [] })
const recentTests = ref<any[]>([])
const sandboxOrders = ref<SandboxOrder[]>([])
const activeOrder = ref<SandboxOrder | null>(null)

const readyCount = computed(() => services.value.filter((item) => item.status === 'ready').length)
const warningCount = computed(() => services.value.filter((item) => item.status !== 'ready').length)
const protectedCount = computed(() => services.value.filter((item) => item.production_blocked).length)
const activeOrderNo = computed(() => activeOrder.value?.order_no || sandboxOrders.value[0]?.order_no || '')
const visibleHandoffItems = computed(() => (credentialHandoff.value.items || []).slice(0, 4))
const handoffStatusText = computed(() => {
  if (credentialHandoff.value.status === 'warning') return '待补'
  if (credentialHandoff.value.status === 'info') return '可先验收'
  return '已就绪'
})
onMounted(loadServices)

async function loadServices() {
  loading.value = true
  try {
    const response = await apiFetch<any>('/api/admin/external-services')
    services.value = response.data?.services || []
    credentialMatrix.value = response.data?.sandbox_credential_matrix || []
    credentialHandoff.value = response.data?.sandbox_credential_handoff || { items: [] }
    recentTests.value = response.data?.recent_tests || []
    sandboxOrders.value = response.data?.sandbox_orders || []
    if (!activeOrder.value && sandboxOrders.value.length) {
      activeOrder.value = sandboxOrders.value[0]
    }
  } finally {
    loading.value = false
  }
}

async function runServiceAction(service: string, action: string) {
  if (service === 'payment' && action === 'sandbox_order') {
    await createSandboxOrder()
    return
  }
  if (service === 'payment' && action === 'simulate_callback') {
    await simulateCallback()
    return
  }
  busyKey.value = `${service}:${action}`
  try {
    const response = await apiFetch<any>('/api/admin/external-services/test', {
      method: 'POST',
      body: { service, action }
    })
    const data = response.data
    if (data?.ok) {
      notifySuccess('联调通过', data.message)
    } else {
      notifyWarning('需要检查', data?.message)
    }
    await loadServices()
  } finally {
    busyKey.value = ''
  }
}

async function createSandboxOrder() {
  sandboxBusy.value = true
  busyKey.value = 'payment:sandbox_order'
  try {
    const response = await apiFetch<any>('/api/admin/external-services/payment/sandbox-order', {
      method: 'POST',
      body: {}
    })
    activeOrder.value = response.data?.order || null
    notifySuccess('沙箱单已创建', response.data?.message)
    await loadServices()
  } finally {
    sandboxBusy.value = false
    busyKey.value = ''
  }
}

async function simulateCallback() {
  const orderNo = activeOrderNo.value
  if (!orderNo) {
    notifyWarning('请先创建沙箱单')
    return
  }
  sandboxBusy.value = true
  busyKey.value = 'payment:simulate_callback'
  try {
    const selected = activeOrder.value || sandboxOrders.value.find((item) => item.order_no === orderNo)
    const response = await apiFetch<any>('/api/admin/external-services/payment/simulate-callback', {
      method: 'POST',
      body: {
        order_no: orderNo,
        provider_id: selected?.provider_id || ''
      }
    })
    activeOrder.value = response.data?.order || activeOrder.value
    const verified = response.data?.record?.metadata?.signature_verified
    notifySuccess(verified ? '验签通过' : '回调已模拟', response.data?.message)
    await loadServices()
  } finally {
    sandboxBusy.value = false
    busyKey.value = ''
  }
}

function selectOrder(order: SandboxOrder) {
  activeOrder.value = order
}

function visibleActions(service: ServiceStatus) {
  return service.actions || []
}

function visibleCredentialFields(item: any) {
  return (item.fields || []).slice(0, 4)
}

function handoffFieldText(item: any) {
  const required = item.required_from_user || []
  if (required.length) return `缺 ${required.length} 项：${compactFieldNames(required).slice(0, 3).join('、')}`
  const optional = item.missing_optional || []
  if (optional.length) return `可选：${compactFieldNames(optional).slice(0, 2).join('、')}`
  return '字段已齐'
}

function compactFieldNames(fields: any[]) {
  return fields.map((field) => compactFieldName(typeof field === 'string' ? field : field?.label || field?.key || '')).filter(Boolean)
}

function compactFieldName(value: string) {
  const text = String(value || '').trim()
  const labels: Record<string, string> = {
    appid: 'AppID',
    app_id: 'AppID',
    merchant_id: '商户号',
    mch_id: '商户号',
    api_key: 'API Key',
    callback_secret: '回调密钥',
    callback_url: '回调地址',
    base_url: '接口地址',
    model_code: '模型编号',
    endpoint: 'Endpoint',
    bucket: 'Bucket',
    region: 'Region',
    access_key: 'AccessKey',
    secret_key: 'SecretKey',
    host: 'Host',
    port: '端口',
    sender: '发件人',
    username: '用户名',
    password: '密码',
    dsn: 'DSN',
    site_id: 'SiteID',
    token: 'Token'
  }
  const normalized = text.toLowerCase().replace(/[^a-z0-9]+/g, '_').replace(/^_|_$/g, '')
  if (normalized.includes('sandbox_enabled')) return '沙箱开关'
  if (normalized.includes('object_storage') && normalized.includes('enabled')) return '对象存储开关'
  if (normalized.includes('payment') && normalized.includes('sandbox')) return '支付沙箱开关'
  if (normalized.includes('smtp') && normalized.includes('sandbox')) return '邮件沙箱开关'
  if (normalized.includes('model_service')) return '模型服务开关'
  if (normalized.includes('sub2api')) return '模型密钥模式'
  if (normalized.includes('provider')) return '供应商'
  if (labels[normalized]) return labels[normalized]
  return text.replace(/（.*?）/g, '').replace(/\s*\/\s*/g, '/').replace(/后台配置|服务器环境变量|沙箱|配置中心|\.env\.preprod/g, '').trim()
}

function isBusy(service: string, action: string) {
  return busyKey.value === `${service}:${action}`
}

function detailRows(service: ServiceStatus) {
  const detail = service.detail || {}
  const pairs = Object.entries(detail).slice(0, 4)
  return pairs.map(([key, value]) => ({
    label: detailLabel(key),
    value: formatDetailValue(value)
  }))
}

function missingRequirements(service: ServiceStatus) {
  return (service.requirements || []).filter((item) => item.status === 'missing')
}

function requirementSummary(service: ServiceStatus) {
  const missing = missingRequirements(service).length
  if (missing > 0) return `${missing} 项待补`
  const optional = (service.requirements || []).filter((item) => item.status === 'optional').length
  if (optional > 0) return `${optional} 项可选`
  return '已齐'
}

function requirementLabel(status: string) {
  if (status === 'ready') return '已填'
  if (status === 'missing') return '缺少'
  return '可选'
}

function requirementHint(item: ServiceRequirement) {
  const tags = [item.source, item.sensitive ? '脱敏' : '', item.hint].filter(Boolean)
  return tags.join(' · ')
}

function detailLabel(key: string) {
  const labels: Record<string, string> = {
    enabled_providers: '渠道',
    order_timeout: '超时',
    enabled_backends: '节点',
    backend_name: '路由',
    model: '模型',
    driver: '驱动',
    object_on: '对象存储',
    max_upload_mb: '上传',
    host_set: '主机',
    sender_set: '发件',
    provider: '供应商',
    dsn_set: 'DSN',
    site_set: '站点'
  }
  return labels[key] || key
}

function formatDetailValue(value: any) {
  if (typeof value === 'boolean') return value ? '是' : '否'
  if (Array.isArray(value)) return value.join(', ')
  if (value === '' || value === null || value === undefined) return '-'
  return String(value)
}

function statusLabel(status: string) {
  if (status === 'ready') return '通过'
  if (status === 'blocked') return '拦截'
  if (status === 'info') return '可选'
  return '检查'
}

function serviceName(service: string) {
  const labels: Record<string, string> = {
    payment: '支付',
    model: '模型',
    storage: '存储',
    smtp: '邮件',
    sms: '短信',
    error_tracking: '错误追踪',
    analytics: '统计'
  }
  return labels[service] || service
}

function actionName(action: string) {
  const labels: Record<string, string> = {
    connection: '连接测试',
    sandbox_order: '沙箱下单',
    simulate_callback: '模拟回调',
    route_probe: '路由探测',
    permission_check: '权限检查',
    smtp_probe: 'SMTP 测试',
    sms_probe: '短信测试',
    dsn_check: 'DSN 检查',
    analytics_check: '统计检查'
  }
  return labels[action] || action
}

function money(value: number) {
  return `¥${Number(value || 0).toFixed(2)}`
}

function formatTime(value?: string) {
  if (!value) return '-'
  return new Date(value).toLocaleString('zh-CN', { hour12: false })
}
</script>

<style scoped>
.service-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 18px;
}

.credential-card,
.credential-handoff-card {
  display: grid;
  gap: 16px;
}

.credential-head {
  display: flex;
  justify-content: space-between;
  gap: 18px;
  align-items: flex-start;
}

.credential-head h2 {
  margin: 0;
  color: var(--ds-heading);
}

.credential-head p:not(.px-eyebrow) {
  margin: 8px 0 0;
  color: var(--ds-muted);
  font-size: 13px;
  line-height: 1.56;
}

.credential-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.credential-row {
  display: grid;
  gap: 12px;
  min-width: 0;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  padding: 14px;
  background: color-mix(in srgb, var(--ds-surface) 82%, var(--ds-bg));
}

.credential-row.warning {
  border-color: color-mix(in srgb, var(--ds-accent) 40%, var(--ds-border));
}

.credential-title {
  display: grid;
  grid-template-columns: 54px minmax(0, 1fr);
  gap: 12px;
  align-items: start;
}

.credential-title > span {
  display: inline-flex;
  justify-content: center;
  border-radius: var(--ds-radius-control);
  padding: 7px 9px;
  color: var(--ds-success);
  background: var(--ds-success-soft);
  font-size: 12px;
  font-weight: 720;
  white-space: nowrap;
}

.credential-row.warning .credential-title > span {
  background: var(--ds-accent-soft);
  color: var(--ds-accent-strong);
}

.credential-row.info .credential-title > span {
  background: var(--ds-surface-2);
  color: var(--ds-muted);
}

.credential-title h3 {
  margin: 0;
  color: var(--ds-heading);
}

.credential-title p {
  margin: 4px 0 0;
  color: var(--ds-muted);
  line-height: 1.5;
  overflow-wrap: anywhere;
}

.credential-meta,
.credential-fields {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.credential-meta span,
.credential-fields span {
  border-radius: var(--ds-radius-control);
  padding: 7px 10px;
  background: var(--ds-surface-2);
  color: var(--ds-muted);
  font-size: 12px;
  font-weight: 700;
}

.credential-fields span.ready {
  color: var(--ds-success);
  background: var(--ds-success-soft);
}

.credential-fields span.missing {
  color: var(--ds-danger);
  background: var(--ds-danger-soft);
}

.credential-fields span.optional {
  color: var(--ds-accent-strong);
  background: var(--ds-accent-soft);
}

.credential-handoff-card.warning {
  border-color: color-mix(in srgb, var(--ds-accent) 40%, var(--ds-border));
}

.credential-handoff-card.info {
  border-color: color-mix(in srgb, var(--ds-accent) 28%, var(--ds-border));
}

.handoff-metrics {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 10px;
}

.handoff-metrics span {
  min-width: 0;
  border-radius: var(--ds-radius-control);
  padding: 12px 14px;
  background: var(--ds-surface-2);
  color: var(--ds-muted);
  font-size: 12px;
  font-weight: 720;
}

.handoff-metrics strong {
  display: block;
  margin-top: 4px;
  color: var(--ds-heading);
  font-size: 20px;
}

.handoff-list {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.handoff-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  gap: 12px;
  align-items: start;
  min-width: 0;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  padding: 14px;
  background: color-mix(in srgb, var(--ds-surface) 82%, var(--ds-bg));
}

.handoff-row.warning {
  border-color: color-mix(in srgb, var(--ds-accent) 36%, var(--ds-border));
}

.handoff-row h3 {
  margin: 0;
  color: var(--ds-heading);
}

.handoff-row p {
  margin: 5px 0 0;
  color: var(--ds-muted);
  line-height: 1.5;
}

.handoff-row small {
  display: block;
  margin-top: 6px;
  color: var(--ds-subtle);
  line-height: 1.45;
  overflow-wrap: anywhere;
}

.handoff-row > span {
  border-radius: var(--ds-radius-control);
  padding: 7px 10px;
  background: var(--ds-success-soft);
  color: var(--ds-success);
  font-size: 12px;
  font-weight: 720;
  white-space: nowrap;
}

.handoff-row.warning > span {
  background: var(--ds-accent-soft);
  color: var(--ds-accent-strong);
}

.handoff-row.info > span {
  background: var(--ds-surface-2);
  color: var(--ds-muted);
}

.handoff-fallback {
  margin: 0;
  border-radius: var(--ds-radius-control);
  padding: 12px 14px;
  background: var(--ds-surface-2);
  color: var(--ds-muted);
  line-height: 1.56;
}

.service-card,
.sandbox-panel,
.audit-card {
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  padding: 18px;
  background: var(--ds-surface);
}

.service-card.blocked {
  border-color: color-mix(in srgb, var(--ds-danger) 40%, var(--ds-border));
}

.service-card.warning {
  border-color: color-mix(in srgb, var(--ds-accent) 40%, var(--ds-border));
}

.service-head,
.audit-head,
.sandbox-panel {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
}

.service-head h2,
.sandbox-panel h2,
.audit-head h2 {
  margin: 0;
  color: var(--ds-heading);
  font-size: 18px;
}

.service-message {
  min-height: 42px;
  margin: 12px 0;
  color: var(--ds-muted);
  font-size: 13px;
  line-height: 1.56;
}

.status-chip,
.service-meta span,
.last-test {
  border-radius: var(--ds-radius-control);
  padding: 8px 12px;
  background: var(--ds-success-soft);
  color: var(--ds-success);
  font-size: 12px;
  font-weight: 720;
  white-space: nowrap;
}

.status-chip.warning,
.service-meta span:nth-child(3) {
  background: var(--ds-accent-soft);
  color: var(--ds-accent-strong);
}

.status-chip.blocked {
  background: var(--ds-danger-soft);
  color: var(--ds-danger);
}

.service-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.service-detail {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px 14px;
  margin: 14px 0 0;
}

.service-detail dt {
  color: var(--ds-subtle);
  font-size: 12px;
  font-weight: 800;
}

.service-detail dd {
  margin: 2px 0 0;
  color: var(--ds-heading);
  font-weight: 720;
  word-break: break-word;
}

.requirement-box {
  display: grid;
  gap: 8px;
  margin-top: 14px;
  border-radius: var(--ds-radius-card);
  padding: 12px;
  background: var(--ds-surface-2);
}

.requirement-head,
.requirement-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  gap: 10px;
  align-items: center;
}

.requirement-head span {
  color: var(--ds-heading);
  font-weight: 740;
}

.requirement-head small {
  color: var(--ds-subtle);
  font-size: 12px;
  font-weight: 720;
  white-space: nowrap;
}

.requirement-row {
  grid-template-columns: 10px minmax(0, 1fr) auto;
  border-radius: var(--ds-radius-control);
  padding: 9px 10px;
  background: color-mix(in srgb, var(--ds-surface) 78%, var(--ds-bg));
}

.requirement-row strong {
  color: var(--ds-heading);
  font-size: 13px;
}

.requirement-row small {
  display: block;
  margin-top: 3px;
  color: var(--ds-subtle);
  font-size: 11px;
  line-height: 1.45;
  overflow-wrap: anywhere;
}

.requirement-row b {
  color: var(--ds-success);
  font-size: 12px;
  white-space: nowrap;
}

.requirement-row.missing b {
  color: var(--ds-danger);
}

.requirement-row.optional b {
  color: var(--ds-accent-strong);
}

.requirement-dot {
  width: 8px;
  height: 8px;
  border-radius: var(--ds-radius-sm);
  background: var(--ds-success);
}

.requirement-dot.missing {
  background: var(--ds-danger);
}

.requirement-dot.optional {
  background: var(--ds-accent);
}

.service-actions,
.sandbox-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-top: 14px;
}

.service-actions .danger {
  border-color: color-mix(in srgb, var(--ds-danger) 28%, var(--ds-border));
  color: var(--ds-danger);
}

.last-test {
  display: inline-block;
  max-width: 100%;
  margin: 16px 0 0;
  overflow-wrap: anywhere;
}

.sandbox-panel {
  flex-wrap: wrap;
}

.active-order {
  width: 100%;
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto auto;
  gap: 12px;
  align-items: center;
  border-radius: var(--ds-radius-control);
  padding: 14px;
  background: var(--ds-surface-2);
  color: var(--ds-heading);
  font-weight: 720;
}

.active-order span:first-child,
.order-row span:first-child {
  overflow-wrap: anywhere;
}

.orders-list {
  width: 100%;
  display: grid;
  gap: 10px;
}

.order-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto auto;
  gap: 12px;
  align-items: center;
  border: 1px solid transparent;
  border-radius: var(--ds-radius-control);
  padding: 12px 14px;
  background: color-mix(in srgb, var(--ds-surface) 78%, var(--ds-bg));
  color: var(--ds-heading);
  cursor: pointer;
}

.order-row.active {
  border-color: color-mix(in srgb, var(--ds-accent) 40%, var(--ds-border));
  background: var(--ds-accent-soft);
}

.audit-card {
  display: grid;
  gap: 16px;
}

.audit-head span {
  color: var(--ds-accent-strong);
  font-weight: 720;
}

.audit-list {
  display: grid;
  gap: 10px;
}

.audit-row {
  display: grid;
  grid-template-columns: 12px minmax(0, 1fr) auto;
  gap: 12px;
  align-items: center;
  border-radius: var(--ds-radius-control);
  padding: 12px;
  background: var(--ds-surface-2);
}

.audit-row strong {
  color: var(--ds-heading);
}

.audit-row p {
  margin: 4px 0 0;
  color: var(--ds-muted);
  line-height: 1.56;
}

.audit-row time {
  color: var(--ds-subtle);
  font-size: 12px;
  white-space: nowrap;
}

.status-dot {
  width: 10px;
  height: 10px;
  border-radius: var(--ds-radius-sm);
  background: var(--ds-accent);
}

.status-dot.ready {
  background: var(--ds-success);
}

.status-dot.blocked {
  background: var(--ds-danger);
}

@media (max-width: 960px) {
  .service-grid,
  .credential-grid,
  .handoff-list {
    grid-template-columns: 1fr;
  }

  .handoff-metrics {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 720px) {
  .credential-head,
  .credential-title {
    grid-template-columns: 1fr;
    display: grid;
  }

  .service-head,
  .sandbox-panel,
  .audit-head,
  .active-order,
  .order-row,
  .audit-row {
    grid-template-columns: 1fr;
    display: grid;
  }

  .service-detail {
    grid-template-columns: 1fr;
  }

  .requirement-head,
  .requirement-row {
    grid-template-columns: 1fr;
  }

  .requirement-row {
    gap: 6px;
  }

  .requirement-dot {
    display: none;
  }

  .audit-row time {
    white-space: normal;
  }

  .handoff-metrics,
  .handoff-row {
    grid-template-columns: 1fr;
  }
}
</style>

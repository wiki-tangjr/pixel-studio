<template>
  <AppAdminShell subtitle="业务闭环">
    <section class="px-page-head">
      <div>
        <p class="px-eyebrow">CORE WORKFLOW</p>
        <h1>支付、积分、生图闭环</h1>
        <p>集中查看订单、积分、任务、作品、回调、模型、存储和通知状态。</p>
      </div>
      <div class="px-actions">
        <button class="px-btn-secondary" :disabled="running" @click="runSandbox">
          {{ running ? '演练中' : '一键沙箱演练' }}
        </button>
        <button class="px-btn" :disabled="loading" @click="refresh">
          {{ loading ? '刷新中' : '刷新' }}
        </button>
      </div>
    </section>

    <section class="px-kpi-grid">
      <article class="px-kpi dark">
        <span>作品闭环</span>
        <strong>{{ overview.works || 0 }}</strong>
        <small>成功任务已转为作品。</small>
      </article>
      <article class="px-kpi">
        <span>订单异常</span>
        <strong>{{ overview.exception_orders || 0 }}</strong>
        <small>失败、异常或待人工处理。</small>
      </article>
      <article class="px-kpi">
        <span>失败任务</span>
        <strong>{{ overview.failed_tasks || 0 }}</strong>
        <small>可在本页重试。</small>
      </article>
      <article class="px-kpi">
        <span>审计记录</span>
        <strong>{{ data.operation_logs?.length || 0 }}</strong>
        <small>关键动作均写日志。</small>
      </article>
    </section>

    <section class="workflow-alerts">
      <article v-for="alert in data.alerts || []" :key="alert.title" class="workflow-alert" :class="alert.level">
        <strong>{{ alert.title }}</strong>
        <span>{{ alert.message }}</span>
      </article>
    </section>

    <section class="px-grid-2">
      <article class="px-card">
        <div class="px-section-head">
          <div>
            <p class="px-eyebrow">ORDERS</p>
            <h2>订单状态机</h2>
          </div>
          <span class="px-tag">{{ data.orders?.length || 0 }} 条</span>
        </div>
        <div class="px-data-table">
          <article v-for="order in data.orders || []" :key="order.order_no" class="px-data-row order-row">
            <strong>{{ order.order_no }}</strong>
            <span>{{ providerLabel(order.provider_id) }}</span>
            <span>{{ order.amount }} 元</span>
            <span class="px-status" :class="orderStatusClass(order.status)">{{ orderStatusLabel(order.status) }}</span>
            <div class="row-actions">
              <button v-if="order.status === 'pending'" class="mini-btn" :disabled="busyKey === order.order_no" @click="adjustOrder(order, 'closed')">关闭</button>
              <button v-if="order.status === 'paid'" class="mini-btn ghost" :disabled="busyKey === order.order_no" @click="adjustOrder(order, 'refunded')">退款</button>
              <button v-if="order.status !== 'paid'" class="mini-btn" :disabled="busyKey === order.order_no" @click="adjustOrder(order, 'paid')">入账</button>
            </div>
            <p>{{ order.fail_reason || `积分 ${order.credits || 0}` }}</p>
          </article>
          <div v-if="!data.orders?.length" class="px-empty">
            <strong>暂无订单</strong>
            <span>创建沙箱订单后会显示。</span>
          </div>
        </div>
      </article>

      <article class="px-card">
        <div class="px-section-head">
          <div>
            <p class="px-eyebrow">TASKS</p>
            <h2>任务状态机</h2>
          </div>
          <NuxtLink class="px-btn-ghost" to="/admin/tasks">任务记录</NuxtLink>
        </div>
        <div class="px-data-table">
          <article v-for="task in data.tasks || []" :key="task.id" class="px-data-row task-row">
            <strong>#{{ task.id }} {{ taskTypeLabel(task.task_type) }}</strong>
            <span>{{ task.resolution || '-' }}</span>
            <span>{{ costText(task) }}</span>
            <span class="px-status" :class="taskStatusClass(task.status)">{{ taskStatusLabel(task.status) }}</span>
            <button class="mini-btn" :disabled="busyKey === `task-${task.id}`" @click="retryTask(task)">重试</button>
            <p>{{ task.metadata?.failure_reason || task.prompt || '无提示词' }}</p>
          </article>
          <div v-if="!data.tasks?.length" class="px-empty">
            <strong>暂无任务</strong>
            <span>运行沙箱演练或用户创建任务后会显示。</span>
          </div>
        </div>
      </article>
    </section>

    <section class="px-grid-2">
      <article class="px-card">
        <div class="px-section-head">
          <div>
            <p class="px-eyebrow">WALLET</p>
            <h2>积分流水</h2>
          </div>
          <span class="px-tag">{{ data.transactions?.length || 0 }} 条</span>
        </div>
        <div class="px-data-table compact-list">
          <article v-for="item in data.transactions || []" :key="item.id" class="px-data-row flow-row">
            <strong>{{ txnTypeLabel(item.type) }}</strong>
            <span>{{ signedAmount(item.amount) }}</span>
            <span>余额 {{ item.balance }}</span>
            <p>{{ item.remark || '-' }}</p>
          </article>
          <div v-if="!data.transactions?.length" class="px-empty"><strong>暂无流水</strong><span>充值或生图后自动记录。</span></div>
        </div>
      </article>

      <article class="px-card">
        <div class="px-section-head">
          <div>
            <p class="px-eyebrow">CALLBACKS</p>
            <h2>支付回调</h2>
          </div>
          <span class="px-tag">{{ data.payment_events?.length || 0 }} 条</span>
        </div>
        <div class="px-data-table compact-list">
          <article v-for="item in data.payment_events || []" :key="item.id" class="px-data-row event-row">
            <strong>{{ item.order_no }}</strong>
            <span>{{ item.mode }}</span>
            <span class="px-status" :class="item.verified ? 'ok' : 'warn'">{{ item.verified ? '已验签' : '待确认' }}</span>
            <p>{{ item.message }}</p>
          </article>
          <div v-if="!data.payment_events?.length" class="px-empty"><strong>暂无回调</strong><span>沙箱支付后会显示。</span></div>
        </div>
      </article>
    </section>

    <section class="px-grid-3">
      <article class="px-card">
        <div class="px-section-head">
          <div>
            <p class="px-eyebrow">MODEL</p>
            <h2>模型调用</h2>
          </div>
          <span class="px-tag">沙箱</span>
        </div>
        <div class="px-data-table compact-list">
          <article v-for="item in data.model_calls || []" :key="item.id" class="px-data-row event-row">
            <strong>#{{ item.task_id }} {{ item.backend_name || '-' }}</strong>
            <span class="px-status" :class="item.status === 'succeeded' ? 'ok' : 'off'">{{ item.status }}</span>
            <p>{{ item.message }}</p>
          </article>
          <div v-if="!data.model_calls?.length" class="px-empty"><strong>暂无调用</strong><span>任务完成后会记录。</span></div>
        </div>
      </article>

      <article class="px-card">
        <div class="px-section-head">
          <div>
            <p class="px-eyebrow">STORAGE</p>
            <h2>存储保存</h2>
          </div>
          <span class="px-tag">本地/沙箱</span>
        </div>
        <div class="px-data-table compact-list">
          <article v-for="item in data.storage_tests || []" :key="item.id" class="px-data-row event-row">
            <strong>{{ item.action }}</strong>
            <span class="px-status ok">{{ item.status }}</span>
            <p>{{ item.message }}</p>
          </article>
          <div v-if="!data.storage_tests?.length" class="px-empty"><strong>暂无保存记录</strong><span>作品保存后会显示。</span></div>
        </div>
      </article>

      <article class="px-card">
        <div class="px-section-head">
          <div>
            <p class="px-eyebrow">NOTICE</p>
            <h2>通知占位</h2>
          </div>
          <span class="px-tag">{{ data.notifications?.length || 0 }} 条</span>
        </div>
        <div class="px-data-table compact-list">
          <article v-for="item in data.notifications || []" :key="item.id" class="px-data-row event-row">
            <strong>{{ noticeSceneLabel(item.scene) }}</strong>
            <span>{{ item.channel }}</span>
            <span class="px-status" :class="item.status === 'warning' ? 'warn' : 'ok'">{{ item.status }}</span>
            <p>{{ item.message }}</p>
          </article>
          <div v-if="!data.notifications?.length" class="px-empty"><strong>暂无通知</strong><span>任务或订单状态变化后会记录。</span></div>
        </div>
      </article>
    </section>
  </AppAdminShell>
</template>

<script setup lang="ts">
definePageMeta({ middleware: ['admin'] })

const { apiFetch } = useApiClient()
const { confirmAction, notifySuccess, notifyError } = useAppFeedback()
const data = ref<any>({ overview: {}, alerts: [], orders: [], tasks: [], transactions: [], payment_events: [], model_calls: [], storage_tests: [], notifications: [], operation_logs: [] })
const loading = ref(false)
const running = ref(false)
const busyKey = ref('')
const overview = computed(() => data.value.overview || {})

onMounted(load)

async function load() {
  loading.value = true
  try {
    const response = await apiFetch<any>('/api/admin/core-workflow')
    data.value = response.data || data.value
  } finally {
    loading.value = false
  }
}

async function refresh() {
  await load()
  notifySuccess('业务闭环已刷新')
}

async function runSandbox() {
  running.value = true
  try {
    const response = await apiFetch<any>('/api/admin/core-workflow/sandbox-run', {
      method: 'POST',
      body: {
        amount: 30,
        task: {
          task_type: 'image_generate',
          prompt: '沙箱闭环演练生成一张商业海报',
          generate_count: 1,
          resolution: '1024x1024'
        }
      }
    })
    if (response.data?.ok === false) {
      notifyError('演练未完成', response.data?.message || '请检查积分和支付配置。')
    } else {
      notifySuccess('沙箱闭环完成', '订单、积分、任务、作品已串联。')
    }
    await load()
  } finally {
    running.value = false
  }
}

async function adjustOrder(order: any, status: string) {
  const label = orderStatusLabel(status)
  const confirmed = await confirmAction({
    title: '调整订单状态',
    message: `确认将订单调整为「${label}」吗？此操作会写入审计日志。`,
    confirmText: '确认调整',
    tone: 'danger'
  })
  if (!confirmed) return
  busyKey.value = order.order_no
  try {
    await apiFetch(`/api/admin/orders/${encodeURIComponent(order.order_no)}/status`, {
      method: 'PUT',
      body: { status, reason: '后台人工修正' }
    })
    notifySuccess('订单已修正')
    await load()
  } finally {
    busyKey.value = ''
  }
}

async function retryTask(task: any) {
  busyKey.value = `task-${task.id}`
  try {
    await apiFetch(`/api/admin/tasks/${task.id}/retry`, { method: 'POST' })
    notifySuccess('任务已重试')
    await load()
  } finally {
    busyKey.value = ''
  }
}

function providerLabel(value: string) {
  return ({ yipay: '易支付', alipay: '支付宝', wechat_pay: '微信支付', stripe: 'Stripe' } as Record<string, string>)[value] || value || '-'
}

function orderStatusLabel(value: string) {
  return ({ pending: '待支付', paid: '已支付', failed: '失败', closed: '已关闭', canceled: '已取消', refunded: '已退款', exception: '异常' } as Record<string, string>)[value] || value || '-'
}

function orderStatusClass(value: string) {
  if (value === 'paid') return 'ok'
  if (value === 'pending') return 'warn'
  return 'off'
}

function taskTypeLabel(value: string) {
  return ({ image_generate: '文生图', image_edit: '图像修复', image_upscale: '高清放大', inpaint: '局部重绘', background_replace: '换背景', video_generate: '视频生成' } as Record<string, string>)[value] || value || '-'
}

function taskStatusLabel(value: string) {
  return ({ pending: '待处理', queued: '排队中', processing: '处理中', retrying: '重试中', succeeded: '成功', failed: '失败', canceled: '已取消' } as Record<string, string>)[value] || value || '-'
}

function taskStatusClass(value: string) {
  if (value === 'succeeded') return 'ok'
  if (['pending', 'queued', 'processing', 'retrying'].includes(value)) return 'warn'
  return 'off'
}

function txnTypeLabel(value: string) {
  return ({ recharge: '充值入账', consume: '任务扣费', refund: '退款返还', gift: '赠送' } as Record<string, string>)[value] || value || '-'
}

function signedAmount(value: number) {
  const number = Number(value || 0)
  return `${number > 0 ? '+' : ''}${number.toFixed(2)}`
}

function costText(task: any) {
  const amount = Number(task?.metadata?.cost || task?.metadata?.estimated_cost?.amount || 0)
  return amount ? `${amount} 积分` : '-'
}

function noticeSceneLabel(value: string) {
  return ({ task: '任务通知', order: '订单通知', security: '安全通知' } as Record<string, string>)[value] || value || '-'
}
</script>

<style scoped>
.workflow-alerts {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 14px;
}

.workflow-alert {
  display: grid;
  gap: 8px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  padding: 16px;
  background: var(--ds-surface);
  box-shadow: var(--ds-shadow);
}

.workflow-alert strong {
  color: var(--ds-heading);
}

.workflow-alert span {
  color: var(--ds-muted);
  line-height: 1.6;
}

.workflow-alert.ok {
  border-color: color-mix(in srgb, var(--ds-success) 30%, var(--ds-border));
}

.workflow-alert.warn,
.workflow-alert.info {
  border-color: color-mix(in srgb, var(--ds-accent) 32%, var(--ds-border));
}

.workflow-alert.danger {
  border-color: color-mix(in srgb, var(--ds-danger) 32%, var(--ds-border));
}

.order-row {
  grid-template-columns: minmax(0, 1fr) 96px 86px 86px minmax(120px, auto);
}

.task-row {
  grid-template-columns: minmax(0, 1fr) 98px 86px 86px 86px;
}

.flow-row {
  grid-template-columns: minmax(0, 1fr) 92px 92px minmax(0, 1.2fr);
}

.event-row {
  grid-template-columns: minmax(0, 1fr) 90px 92px;
}

.event-row p {
  grid-column: 1 / -1;
}

.order-row p,
.task-row p {
  grid-column: 1 / -1;
}

.row-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.mini-btn {
  min-height: 34px;
  border: 0;
  border-radius: var(--ds-radius-control);
  padding: 0 12px;
  background: var(--ds-primary);
  color: var(--ds-primary-text);
  font-size: 12px;
  font-weight: 760;
  cursor: pointer;
}

.mini-btn.ghost {
  background: var(--ds-surface-2);
  color: var(--ds-heading);
}

.compact-list {
  max-height: 520px;
  overflow: auto;
  padding-right: 2px;
}

@media (max-width: 1080px) {
  .workflow-alerts,
  .order-row,
  .task-row,
  .flow-row,
  .event-row {
    grid-template-columns: 1fr;
  }

  .row-actions {
    width: 100%;
  }
}
</style>

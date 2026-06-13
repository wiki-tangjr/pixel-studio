<template>
  <AppAdminShell subtitle="UAT 验收">
    <section class="px-page-head">
      <div>
        <p class="px-eyebrow">UAT PANEL</p>
        <h1>上线验收面板</h1>
        <p>给小白管理员做测试/预生产验收：一键演练、检查链路、导出报告、清理测试数据。</p>
      </div>
      <div class="px-actions">
        <button class="px-btn-ghost" :disabled="loading" @click="loadPanel">{{ loading ? '刷新中' : '刷新' }}</button>
        <button class="px-btn-secondary" :disabled="running" @click="runUat">{{ running ? '演练中' : '一键演练' }}</button>
        <button v-if="hasLedgerIssue" class="px-btn-secondary" :disabled="repairing" @click="repairLedger">{{ repairing ? '修复中' : '修复账务' }}</button>
        <button class="px-btn-ghost" :disabled="exporting" @click="exportReport">{{ exporting ? '导出中' : '导出报告' }}</button>
        <button class="px-btn-ghost" :disabled="exportingJson" @click="exportAcceptanceReport">{{ exportingJson ? '导出中' : '导出数据' }}</button>
        <button class="px-btn-secondary" :disabled="exportingBundle" @click="exportAcceptanceBundle">{{ exportingBundle ? '打包中' : '导出验收包' }}</button>
        <button class="px-btn-ghost danger" :disabled="cleaning" @click="cleanupUat">{{ cleaning ? '清理中' : '清理测试数据' }}</button>
      </div>
    </section>

    <section class="uat-metrics">
      <article class="px-metric dark">
        <span>环境</span>
        <strong>{{ environmentLabel(panel.environment) }}</strong>
        <small>{{ panel.storage_driver || '-' }} / {{ panel.state_store_driver || '-' }}</small>
      </article>
      <article class="px-metric">
        <span>已通过</span>
        <strong>{{ summary.ready || 0 }}</strong>
        <small>可继续验收。</small>
      </article>
      <article class="px-metric">
        <span>需处理</span>
        <strong>{{ (summary.warning || 0) + (summary.critical || 0) }}</strong>
        <small>先处理阻断项。</small>
      </article>
      <article class="px-metric">
        <span>配置版本</span>
        <strong>v{{ panel.config_version || 1 }}</strong>
        <small>{{ panel.config_has_draft ? '有草稿' : '已发布' }}</small>
      </article>
    </section>

    <section class="px-card artifact-card" :class="artifactStatusClass">
      <div class="artifact-head">
        <div>
          <p class="px-eyebrow">ARCHIVE</p>
          <h2>归档校验</h2>
          <p>{{ artifactCopy }}</p>
        </div>
        <NuxtLink class="px-btn-secondary" to="/admin/backups">查看归档</NuxtLink>
      </div>
      <div class="artifact-metrics">
        <span>{{ artifactMetricLabel('manifests') }} <strong>{{ artifactSummary.manifests || 0 }}</strong></span>
        <span>备份 <strong>{{ artifactSummary.backup_manifests || 0 }}</strong></span>
        <span>验收包 <strong>{{ artifactSummary.uat_bundles || 0 }}</strong></span>
        <span>体检 <strong>{{ artifactSummary.doctor_reports || 0 }}</strong></span>
        <span>迁移 <strong>{{ artifactSummary.migration_reports || 0 }}</strong></span>
        <span>恢复演练 <strong>{{ artifactSummary.restore_drill_reports || 0 }}</strong></span>
        <span>{{ artifactMetricLabel('smoke_reports') }} <strong>{{ artifactSummary.smoke_reports || 0 }}</strong></span>
        <span>{{ artifactMetricLabel('ci_reports') }} <strong>{{ artifactSummary.ci_reports || 0 }}</strong></span>
      </div>
      <div v-if="artifactIssues.length" class="artifact-issues">
        <article v-for="item in artifactIssues" :key="item.name">
          <strong>{{ artifactIssueTitle(item) }}</strong>
          <span>{{ artifactIssueText(item) }}</span>
        </article>
      </div>
    </section>

    <section v-if="lastRun" class="px-card run-card">
      <div>
        <p class="px-eyebrow">LAST RUN</p>
        <h2>{{ lastRun.run_id || 'UAT 演练完成' }}</h2>
        <p>{{ lastRun.message || '测试订单、积分、任务、作品、通知和审计已串联。' }}</p>
      </div>
      <NuxtLink class="px-btn-secondary" to="/admin/core-workflow">查看闭环</NuxtLink>
    </section>

    <section class="px-card handoff-card" :class="operatorHandoff.status">
      <div class="handoff-head">
        <div>
          <p class="px-eyebrow">HANDOFF</p>
          <h2>交接指南</h2>
          <p>{{ handoffMessage }}</p>
        </div>
        <span class="px-tag">{{ handoffText }}</span>
      </div>
      <div class="handoff-steps">
        <article v-for="step in operatorHandoff.steps || []" :key="step.key" class="handoff-step" :class="step.status">
          <span>{{ statusLabel(step.status) }}</span>
          <div>
            <p class="px-eyebrow">{{ step.owner }}</p>
            <h3>{{ step.title }}</h3>
            <p>{{ step.message }}</p>
          </div>
          <NuxtLink v-if="step.link" class="mini-link" :to="step.link">去处理</NuxtLink>
        </article>
        <div v-if="!loading && !operatorHandoff.steps?.length" class="px-empty">
          <strong>暂无步骤</strong>
          <span>刷新后会生成。</span>
        </div>
      </div>
      <div class="handoff-next">
        <strong>下一步</strong>
        <span>{{ operatorHandoff.next_action || '下载验收包，并按页面顺序测试。' }}</span>
      </div>
    </section>

    <section class="px-card runbook-card">
      <div class="px-section-head">
        <div>
          <p class="px-eyebrow">RUNBOOK</p>
          <h2>操作手册</h2>
          <p>{{ operatorRunbook.message || '按顺序完成预生产 UAT。' }}</p>
        </div>
        <span class="px-tag">{{ operatorRunbook.sections?.length || 0 }} 步</span>
      </div>
      <div class="runbook-grid">
        <article v-for="section in visibleRunbookSections" :key="section.key" class="runbook-section">
          <div>
            <p class="px-eyebrow">{{ section.key }}</p>
            <h3>{{ section.title }}</h3>
            <p>{{ section.goal }}</p>
          </div>
          <pre>{{ (section.commands || []).join('\n') }}</pre>
          <ul>
            <li v-for="item in section.checks || []" :key="item">{{ item }}</li>
          </ul>
        </article>
      </div>
    </section>

    <section class="px-card evidence-card">
      <div class="px-section-head">
        <div>
          <p class="px-eyebrow">EVIDENCE</p>
          <h2>证据矩阵</h2>
          <p>每个验收大项对应页面、命令和归档文件。</p>
        </div>
        <span class="px-tag">{{ visibleEvidenceMatrix.length }} 项</span>
      </div>
      <div class="evidence-grid">
        <article v-for="item in visibleEvidenceMatrix" :key="item.key" class="evidence-row" :class="item.status">
          <span>{{ statusLabel(item.status) }}</span>
          <div>
            <h3>{{ item.title }}</h3>
            <p>{{ item.what_it_proves }}</p>
            <small>{{ evidenceMeta(item) }}</small>
          </div>
          <NuxtLink v-if="item.page" class="mini-link" :to="item.page">查看</NuxtLink>
        </article>
      </div>
    </section>

    <section class="px-card sandbox-handoff-card" :class="sandboxHandoff.status || 'ready'">
      <div class="px-section-head">
        <div>
          <p class="px-eyebrow">SANDBOX HANDOFF</p>
          <h2>待提供参数</h2>
          <p>{{ sandboxHandoff.message || '补齐沙箱信息后，先测试连接再跑 UAT。' }}</p>
        </div>
        <span class="px-tag">{{ sandboxHandoffText }}</span>
      </div>
      <div class="sandbox-handoff-grid">
        <article v-for="item in visibleSandboxHandoffItems" :key="item.key" class="sandbox-handoff-row" :class="item.status">
          <span>{{ statusLabel(item.status) }}</span>
          <div>
            <h3>{{ item.name }}</h3>
            <p>{{ item.next_action }}</p>
            <small>{{ sandboxHandoffMeta(item) }}</small>
          </div>
          <NuxtLink class="mini-link" to="/admin/external-services">查看</NuxtLink>
        </article>
      </div>
    </section>

    <section class="px-card credential-card">
      <div class="px-section-head">
        <div>
          <p class="px-eyebrow">SANDBOX KEYS</p>
          <h2>沙箱参数</h2>
          <p>按服务确认必填项和填写位置。</p>
        </div>
        <span class="px-tag">{{ visibleCredentialMatrix.length }} 类</span>
      </div>
      <div class="credential-grid">
        <article v-for="item in visibleCredentialMatrix" :key="item.key" class="credential-row" :class="item.status">
          <span>{{ statusLabel(item.status) }}</span>
          <div>
            <h3>{{ item.name }}</h3>
            <p>{{ item.summary }}</p>
            <small>{{ credentialMeta(item) }}</small>
          </div>
          <NuxtLink class="mini-link" to="/admin/external-services">查看</NuxtLink>
        </article>
      </div>
    </section>

    <section class="px-card delivery-card">
      <div class="px-section-head">
        <div>
          <p class="px-eyebrow">DELIVERY</p>
          <h2>交付清单</h2>
        </div>
        <span class="px-tag">{{ deliveryText }}</span>
      </div>
      <div class="delivery-grid">
        <article v-for="item in panel.delivery_checklist || []" :key="item.key" class="delivery-row" :class="item.status">
          <span class="delivery-status">{{ statusLabel(item.status) }}</span>
          <div>
            <h3>{{ item.title }}</h3>
            <p>{{ item.message }}</p>
            <small v-if="item.evidence">{{ item.evidence }}</small>
          </div>
          <NuxtLink v-if="item.link" class="mini-link" :to="item.link">处理</NuxtLink>
        </article>
        <div v-if="!loading && !panel.delivery_checklist?.length" class="px-empty">
          <strong>暂无清单</strong>
          <span>刷新后会生成。</span>
        </div>
      </div>
    </section>

    <section class="px-grid-2">
      <article class="px-card">
        <div class="px-section-head">
          <div>
            <p class="px-eyebrow">CHECKLIST</p>
            <h2>验收清单</h2>
          </div>
          <span class="px-tag">{{ panel.items?.length || 0 }} 项</span>
        </div>
        <div class="uat-list">
          <article v-for="item in panel.items || []" :key="item.key" class="uat-row" :class="item.status">
            <span class="uat-status">{{ statusLabel(item.status) }}</span>
            <div>
              <p class="px-eyebrow">{{ item.module }}</p>
              <h3>{{ item.title }}</h3>
              <p>{{ item.message }}</p>
            </div>
            <NuxtLink v-if="item.link" class="mini-link" :to="item.link">处理</NuxtLink>
          </article>
          <div v-if="!loading && !panel.items?.length" class="px-empty">
            <strong>暂无检查项</strong>
            <span>刷新后会显示。</span>
          </div>
        </div>
      </article>

      <article class="px-card">
        <div class="px-section-head">
          <div>
            <p class="px-eyebrow">CONSISTENCY</p>
            <h2>一致性检查</h2>
          </div>
          <button class="px-btn-ghost" :disabled="loadingConsistency" @click="loadConsistency">
            {{ loadingConsistency ? '检查中' : '重新检查' }}
          </button>
        </div>
        <div class="uat-list">
          <article v-for="item in panel.consistency || []" :key="item.key" class="uat-row compact" :class="item.status">
            <span class="uat-status">{{ statusLabel(item.status) }}</span>
            <div>
              <h3>{{ item.title }}</h3>
              <p>{{ item.message }}</p>
            </div>
            <b v-if="item.count">{{ item.count }}</b>
          </article>
          <div v-if="!loading && !panel.consistency?.length" class="px-empty">
            <strong>暂无结果</strong>
            <span>点击重新检查。</span>
          </div>
        </div>
      </article>
    </section>

    <section class="px-grid-2">
      <article class="px-card">
        <div class="px-section-head">
          <div>
            <p class="px-eyebrow">RUNS</p>
            <h2>最近演练</h2>
          </div>
          <span class="px-tag">{{ panel.recent_runs?.length || 0 }} 次</span>
        </div>
        <div class="uat-list">
          <article v-for="run in panel.recent_runs || []" :key="run.run_id" class="uat-run-row">
            <div>
              <strong>{{ run.run_id }}</strong>
              <span>#{{ run.task_id || '-' }} · {{ run.order_no || '-' }}</span>
            </div>
            <span class="px-status" :class="run.status === 'succeeded' ? 'ok' : 'warn'">{{ taskStatusLabel(run.status) }}</span>
          </article>
          <div v-if="!panel.recent_runs?.length" class="px-empty">
            <strong>还没演练</strong>
            <span>点击一键演练创建测试数据。</span>
          </div>
        </div>
      </article>

      <article class="px-card report-card">
        <div class="px-section-head">
          <div>
            <p class="px-eyebrow">REPORT</p>
            <h2>报告预览</h2>
          </div>
          <span class="px-tag">TXT</span>
        </div>
        <pre>{{ panel.report_preview || '刷新后生成验收报告。' }}</pre>
      </article>
    </section>

    <section class="px-card bundle-card">
      <div>
        <p class="px-eyebrow">DELIVERY</p>
        <h2>验收包</h2>
        <p>包含上线体检、UAT 清单、持久化体检和验收结论，可直接归档。</p>
      </div>
      <button class="px-btn-secondary" :disabled="exportingBundle" @click="exportAcceptanceBundle">
        {{ exportingBundle ? '打包中' : '下载验收包' }}
      </button>
    </section>
  </AppAdminShell>
</template>

<script setup lang="ts">
definePageMeta({ middleware: ['admin'] })

const { apiFetch } = useApiClient()
const { confirmAction, notifySuccess, notifyWarning } = useAppFeedback()
const panel = ref<any>({ summary: {}, items: [], consistency: [], recent_runs: [] })
const loading = ref(true)
const running = ref(false)
const cleaning = ref(false)
const exporting = ref(false)
const exportingJson = ref(false)
const exportingBundle = ref(false)
const repairing = ref(false)
const loadingConsistency = ref(false)
const lastRun = ref<any>(null)
const summary = computed(() => panel.value.summary || {})
const deliverySummary = computed(() => panel.value.delivery_summary || {})
const operatorHandoff = computed(() => panel.value.operator_handoff || { steps: [] })
const operatorRunbook = computed(() => panel.value.operator_runbook || { sections: [] })
const visibleRunbookSections = computed(() => (operatorRunbook.value.sections || []).slice(0, 5))
const visibleEvidenceMatrix = computed(() => (panel.value.evidence_matrix || []).slice(0, 5))
const visibleCredentialMatrix = computed(() => (panel.value.sandbox_credential_matrix || []).slice(0, 7))
const sandboxHandoff = computed(() => panel.value.sandbox_credential_handoff || { items: [] })
const visibleSandboxHandoffItems = computed(() => (sandboxHandoff.value.items || []).slice(0, 7))
const artifactVerification = computed(() => panel.value.artifact_verification || { summary: {}, failed: [], warnings: [], pass: true })
const artifactSummary = computed(() => artifactVerification.value.summary || {})
const artifactIssues = computed(() => [
  ...(artifactVerification.value.failed || []),
  ...(artifactVerification.value.warnings || [])
].slice(0, 3))
const deliveryText = computed(() => {
  const critical = deliverySummary.value.critical || 0
  const warning = deliverySummary.value.warning || 0
  if (critical > 0) return `${critical} 项阻断`
  if (warning > 0) return `${warning} 项待处理`
  return '可交付'
})
const handoffText = computed(() => {
  if (operatorHandoff.value.status === 'critical') return '先处理'
  if (operatorHandoff.value.status === 'warning') return '可 UAT'
  return '已就绪'
})
const sandboxHandoffText = computed(() => {
  if (sandboxHandoff.value.status === 'warning') return `${sandboxHandoff.value.missing_required || 0} 项待补`
  if (sandboxHandoff.value.status === 'info') return '可选待补'
  return '已就绪'
})
const handoffMessage = computed(() => {
  const title = operatorHandoff.value.title || '按步骤完成 UAT 交接'
  const message = operatorHandoff.value.message || '下载验收包，并按页面顺序测试。'
  return `${title} · ${message}`
})
const artifactStatusClass = computed(() => {
  if (!artifactVerification.value.pass) return 'critical'
  if ((artifactVerification.value.warnings || []).length > 0) return 'warning'
  return 'ready'
})
const artifactCopy = computed(() => {
  if (!artifactVerification.value.pass) return `有 ${artifactSummary.value.failures || 0} 个失败项，先处理再交付。`
  if ((artifactVerification.value.warnings || []).length > 0) return `有 ${artifactSummary.value.warnings || 0} 个提醒项，交付前复核。`
  return '验收包、体检、迁移、恢复演练、备份和 smoke 报告可用于 UAT 留档。'
})
const hasLedgerIssue = computed(() => {
  return (panel.value.consistency || []).some((item: any) => item.key === 'paid_order_wallet_txn' && item.status !== 'ready')
})

onMounted(loadPanel)

async function loadPanel() {
  loading.value = true
  try {
    const response = await apiFetch<any>('/api/admin/uat')
    panel.value = response.data || panel.value
  } finally {
    loading.value = false
  }
}

async function loadConsistency() {
  loadingConsistency.value = true
  try {
    const response = await apiFetch<any>('/api/admin/uat/consistency')
    panel.value.consistency = response.data || []
    notifySuccess('一致性已检查')
  } finally {
    loadingConsistency.value = false
  }
}

async function runUat() {
  running.value = true
  try {
    const response = await apiFetch<any>('/api/admin/uat/prepare', { method: 'POST' })
    lastRun.value = response.data?.run || null
    panel.value = response.data?.panel || panel.value
    notifySuccess('UAT 演练完成', '测试链路已生成。')
  } finally {
    running.value = false
  }
}

async function cleanupUat() {
  const confirmed = await confirmAction({
    title: '清理测试数据',
    message: '会删除 UAT 测试订单、任务、流水和联调记录，审计日志会保留。',
    confirmText: '清理',
    tone: 'danger'
  })
  if (!confirmed) return
  cleaning.value = true
  try {
    const response = await apiFetch<any>('/api/admin/uat/cleanup', { method: 'POST' })
    notifyWarning('测试数据已清理', response.data?.message)
    await loadPanel()
  } finally {
    cleaning.value = false
  }
}

async function repairLedger() {
  const confirmed = await confirmAction({
    title: '修复账务',
    message: '会为已支付但缺少流水的订单补记积分流水，并写入审计日志。',
    confirmText: '修复',
    tone: 'danger'
  })
  if (!confirmed) return
  repairing.value = true
  try {
    const response = await apiFetch<any>('/api/admin/uat/repair-ledger', { method: 'POST' })
    notifySuccess('账务已检查', response.data?.message)
    await loadPanel()
  } finally {
    repairing.value = false
  }
}

async function exportReport() {
  exporting.value = true
  try {
    const response = await apiFetch<any>('/api/admin/uat/report')
    const data = response.data || {}
    const blob = new Blob([data.content || ''], { type: 'text/plain;charset=utf-8' })
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = data.file_name || 'uat-report.txt'
    link.click()
    URL.revokeObjectURL(url)
    notifySuccess('验收报告已导出')
  } finally {
    exporting.value = false
  }
}

async function exportAcceptanceReport() {
  exportingJson.value = true
  try {
    const response = await apiFetch<any>('/api/admin/uat/acceptance-report')
    const data = response.data || {}
    const blob = new Blob([JSON.stringify(data, null, 2)], { type: 'application/json;charset=utf-8' })
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = data.file_name || 'uat-acceptance-report.json'
    link.click()
    URL.revokeObjectURL(url)
    if (data.ready) {
      notifySuccess('JSON 报告已导出', data.verdict)
    } else {
      notifyWarning('JSON 报告已导出', data.verdict)
    }
  } finally {
    exportingJson.value = false
  }
}

async function exportAcceptanceBundle() {
  exportingBundle.value = true
  try {
    const response = await apiFetch<any>('/api/admin/uat/acceptance-bundle')
    const data = response.data || {}
    const blob = new Blob([JSON.stringify(data, null, 2)], { type: 'application/json;charset=utf-8' })
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = data.file_name || 'uat-acceptance-bundle.json'
    link.click()
    URL.revokeObjectURL(url)
    if (data.ready) {
      notifySuccess('验收包已导出', data.verdict)
    } else {
      notifyWarning('验收包已导出', data.verdict)
    }
  } finally {
    exportingBundle.value = false
  }
}

function statusLabel(status: string) {
  if (status === 'ready') return '通过'
  if (status === 'critical') return '阻断'
  if (status === 'info') return '提示'
  return '检查'
}

function environmentLabel(value: string) {
  const labels: Record<string, string> = {
    development: '本地开发',
    local: '本地开发',
    test: '测试环境',
    preprod: '预生产',
    staging: '预生产',
    production: '生产环境'
  }
  return labels[String(value || '').toLowerCase()] || value || '-'
}

function artifactMetricLabel(key: string) {
  const labels: Record<string, string> = {
    manifests: '清单',
    smoke_reports: '冒烟测试',
    ci_reports: '流水线'
  }
  return labels[key] || key
}

function taskStatusLabel(status: string) {
  const labels: Record<string, string> = {
    succeeded: '成功',
    failed: '失败',
    processing: '处理中',
    retrying: '重试中',
    queued: '排队',
    created: '已归档',
    cleaned: '已清理'
  }
  return labels[status] || status || '-'
}

function artifactIssueText(item: any) {
  const message = String(item.message || '')
  const name = String(item.name || '')
  if (name.includes('saved uat acceptance bundle')) {
    return '还没有找到已归档的验收包，可先导出验收包再交付。'
  }
  if (name.includes('preprod doctor report')) {
    return '还没有找到预生产体检报告，正式验收前建议先跑一次上线体检。'
  }
  if (name.includes('preprod migration report')) {
    return '还没有找到数据库迁移体检报告，正式验收前建议先跑一次迁移检查。'
  }
  if (message.includes('latest preprod migration static mode')) {
    return '迁移体检已生成，部署前再做一次 live migrate-check。'
  }
  if (item.message) return item.message
  if (item.next_action) return item.next_action
  if (item.file) return item.file
  if (item.missing?.length) return `缺少：${item.missing.join('、')}`
  return item.ok ? '通过' : '未通过'
}

function artifactIssueTitle(item: any) {
  const name = String(item.name || '')
  if (name.includes('saved uat acceptance bundle')) return '验收包未归档'
  if (name.includes('preprod doctor report')) return '缺少预生产体检'
  if (name.includes('preprod migration report')) return '缺少迁移体检'
  if (name.includes('latest preprod migration static mode')) return '迁移静态体检'
  return name || '归档提醒'
}

function evidenceMeta(item: any) {
  const files = Array.isArray(item.evidence_files) ? item.evidence_files.length : 0
  const commands = Array.isArray(item.commands) ? item.commands.length : 0
  return `${files} 份证据 / ${commands} 条命令`
}

function credentialMeta(item: any) {
  return `缺 ${item.required_missing || 0} 项 · 敏感 ${item.sensitive_fields || 0} 项 · 服务器 ${item.server_env_fields || 0} 项`
}

function sandboxHandoffMeta(item: any) {
  const required = item.required_from_user || []
  if (required.length) return `缺 ${required.length} 项：${compactFieldNames(required).slice(0, 3).join('、')}`
  if (item.local_fallback) return '可先用本地沙箱演练'
  return `敏感 ${item.sensitive_fields || 0} 项 · 后台 ${item.admin_config_fields || 0} 项`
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
</script>

<style scoped>
.uat-metrics {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 16px;
}

.px-metric small {
  display: block;
  margin-top: 6px;
  color: var(--ds-muted);
}

.run-card {
  display: flex;
  justify-content: space-between;
  gap: 18px;
  align-items: center;
}

.artifact-card {
  display: grid;
  gap: 16px;
}

.artifact-head {
  display: flex;
  justify-content: space-between;
  gap: 18px;
  align-items: center;
}

.artifact-head h2 {
  margin: 0;
  color: var(--ds-heading);
}

.artifact-head p:not(.px-eyebrow) {
  margin: 8px 0 0;
  color: var(--ds-muted);
  line-height: 1.6;
}

.artifact-metrics {
  display: grid;
  grid-template-columns: repeat(6, minmax(0, 1fr));
  gap: 10px;
}

.artifact-metrics span {
  display: flex;
  justify-content: space-between;
  gap: 10px;
  min-width: 0;
  border: 1px solid var(--ds-border);
  border-radius: 12px;
  padding: 12px;
  background: var(--ds-surface-2);
  color: var(--ds-muted);
  font-weight: 800;
}

.artifact-metrics strong {
  color: var(--ds-heading);
}

.artifact-issues {
  display: grid;
  gap: 8px;
}

.artifact-issues article {
  display: grid;
  grid-template-columns: minmax(180px, 0.42fr) minmax(0, 1fr);
  gap: 12px;
  min-width: 0;
  border: 1px solid var(--ds-warning-soft);
  border-radius: 12px;
  padding: 12px;
  background: var(--ds-warning-soft);
}

.artifact-issues strong,
.artifact-issues span {
  overflow-wrap: anywhere;
}

.artifact-issues strong {
  color: var(--ds-heading);
}

.artifact-issues span {
  color: var(--ds-muted);
  line-height: 1.5;
}

.artifact-card.critical .artifact-issues article {
  border-color: var(--ds-danger-soft);
  background: var(--ds-danger-soft);
}

.bundle-card {
  display: flex;
  justify-content: space-between;
  gap: 18px;
  align-items: center;
}

.handoff-card {
  display: grid;
  gap: 16px;
  overflow: hidden;
}

.handoff-head {
  display: flex;
  justify-content: space-between;
  gap: 18px;
  align-items: start;
}

.handoff-head p {
  margin: 8px 0 0;
  color: var(--ds-muted);
  line-height: 1.6;
}

.handoff-steps {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 12px;
}

.handoff-step {
  display: grid;
  grid-template-columns: 1fr;
  gap: 10px;
  align-content: start;
  min-width: 0;
  padding: 14px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  background: var(--ds-surface-2);
}

.handoff-step > span {
  width: fit-content;
  border: 1px solid var(--ds-success-soft);
  border-radius: var(--ds-radius-control);
  padding: 7px 10px;
  font-size: 12px;
  font-weight: 800;
  color: var(--ds-success);
  background: var(--ds-success-soft);
  white-space: nowrap;
}

.handoff-step.warning > span {
  border-color: var(--ds-warning-soft);
  background: var(--ds-warning-soft);
  color: var(--ds-warning);
}

.handoff-step.critical > span {
  border-color: var(--ds-danger-soft);
  background: var(--ds-danger-soft);
  color: var(--ds-danger);
}

.handoff-step.info > span {
  border-color: var(--ds-info-soft);
  background: var(--ds-info-soft);
  color: var(--ds-info);
}

.handoff-step h3 {
  margin: 0;
  color: var(--ds-heading);
}

.handoff-step p:not(.px-eyebrow) {
  margin: 4px 0 0;
  color: var(--ds-muted);
  line-height: 1.5;
  overflow-wrap: anywhere;
}

.handoff-next {
  display: flex;
  gap: 10px;
  align-items: center;
  padding: 12px 14px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  background: var(--ds-accent-soft);
  color: var(--ds-muted);
}

.handoff-next strong {
  color: var(--ds-heading);
  white-space: nowrap;
}

.delivery-card {
  display: grid;
  gap: 16px;
}

.runbook-card {
  display: grid;
  gap: 16px;
}

.runbook-card .px-section-head p:not(.px-eyebrow) {
  margin: 8px 0 0;
  color: var(--ds-muted);
  line-height: 1.6;
}

.runbook-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.runbook-section {
  display: grid;
  gap: 12px;
  min-width: 0;
  padding: 14px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  background: var(--ds-surface-2);
}

.runbook-section h3 {
  margin: 0;
  color: var(--ds-heading);
}

.runbook-section p:not(.px-eyebrow) {
  margin: 4px 0 0;
  color: var(--ds-muted);
  line-height: 1.5;
}

.runbook-section pre {
  margin: 0;
  padding: 12px;
  border-radius: var(--ds-radius-control);
  background: #1c1a17;
  color: #f4efe6;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 13px;
  line-height: 1.65;
  white-space: pre-wrap;
  word-break: break-word;
  overflow-wrap: anywhere;
}

.runbook-section ul {
  display: grid;
  gap: 6px;
  margin: 0;
  padding-left: 18px;
  color: var(--ds-muted);
  line-height: 1.5;
}

.evidence-card,
.credential-card,
.sandbox-handoff-card {
  display: grid;
  gap: 16px;
}

.evidence-card .px-section-head p:not(.px-eyebrow),
.credential-card .px-section-head p:not(.px-eyebrow),
.sandbox-handoff-card .px-section-head p:not(.px-eyebrow) {
  margin: 8px 0 0;
  color: var(--ds-muted);
  line-height: 1.6;
}

.evidence-grid,
.credential-grid,
.sandbox-handoff-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.evidence-row,
.credential-row,
.sandbox-handoff-row {
  display: grid;
  grid-template-columns: 58px minmax(0, 1fr) auto;
  gap: 12px;
  align-items: center;
  min-width: 0;
  padding: 13px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  background: var(--ds-surface-2);
}

.evidence-row > span,
.credential-row > span,
.sandbox-handoff-row > span {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 48px;
  border: 1px solid var(--ds-success-soft);
  padding: 7px 10px;
  border-radius: var(--ds-radius-control);
  color: var(--ds-success);
  font-size: 12px;
  font-weight: 800;
  background: var(--ds-success-soft);
  white-space: nowrap;
}

.evidence-row.warning > span,
.credential-row.warning > span,
.sandbox-handoff-row.warning > span {
  border-color: var(--ds-warning-soft);
  background: var(--ds-warning-soft);
  color: var(--ds-warning);
}

.evidence-row.critical > span,
.credential-row.critical > span,
.sandbox-handoff-row.critical > span {
  border-color: var(--ds-danger-soft);
  background: var(--ds-danger-soft);
  color: var(--ds-danger);
}

.evidence-row.info > span,
.credential-row.info > span,
.sandbox-handoff-row.info > span {
  border-color: var(--ds-info-soft);
  background: var(--ds-info-soft);
  color: var(--ds-info);
}

.evidence-row h3,
.credential-row h3,
.sandbox-handoff-row h3 {
  margin: 0;
  color: var(--ds-heading);
}

.evidence-row p,
.credential-row p,
.sandbox-handoff-row p {
  margin: 4px 0 0;
  color: var(--ds-muted);
  line-height: 1.5;
}

.evidence-row small,
.credential-row small,
.sandbox-handoff-row small {
  display: block;
  margin-top: 4px;
  color: var(--ds-subtle);
  overflow-wrap: anywhere;
}

.sandbox-handoff-card.warning {
  border-color: color-mix(in srgb, var(--ds-accent) 40%, var(--ds-border));
}

.run-card h2,
.bundle-card h2,
.handoff-card h2,
.px-section-head h2,
.uat-row h3,
.delivery-row h3 {
  margin: 0;
  color: var(--ds-heading);
}

.delivery-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.delivery-row {
  display: grid;
  grid-template-columns: 58px minmax(0, 1fr) auto;
  gap: 12px;
  align-items: center;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  padding: 13px;
  background: var(--ds-surface-2);
}

.delivery-row p {
  margin: 4px 0 0;
  color: var(--ds-muted);
  line-height: 1.5;
}

.delivery-row small {
  display: block;
  margin-top: 4px;
  color: var(--ds-subtle);
  font-size: 12px;
  overflow-wrap: anywhere;
}

.delivery-status {
  display: inline-flex;
  justify-content: center;
  align-items: center;
  min-width: 48px;
  border: 1px solid var(--ds-success-soft);
  border-radius: var(--ds-radius-control);
  padding: 7px 10px;
  font-size: 12px;
  font-weight: 800;
  color: var(--ds-success);
  background: var(--ds-success-soft);
  white-space: nowrap;
}

.delivery-row.warning .delivery-status {
  border-color: var(--ds-warning-soft);
  background: var(--ds-warning-soft);
  color: var(--ds-warning);
}

.delivery-row.critical .delivery-status {
  border-color: var(--ds-danger-soft);
  background: var(--ds-danger-soft);
  color: var(--ds-danger);
}

.delivery-row.info .delivery-status {
  border-color: var(--ds-info-soft);
  background: var(--ds-info-soft);
  color: var(--ds-info);
}

.uat-list {
  display: grid;
  gap: 12px;
  margin-top: 16px;
}

.uat-row {
  display: grid;
  grid-template-columns: 58px minmax(0, 1fr) auto;
  gap: 14px;
  align-items: center;
  padding: 14px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  background: var(--ds-surface-2);
}

.uat-row.compact {
  grid-template-columns: 58px minmax(0, 1fr) auto;
}

.uat-row p {
  margin: 4px 0 0;
  color: var(--ds-muted);
  line-height: 1.55;
}

.uat-status {
  display: inline-flex;
  justify-content: center;
  align-items: center;
  min-width: 48px;
  border: 1px solid var(--ds-success-soft);
  border-radius: var(--ds-radius-control);
  padding: 7px 10px;
  font-size: 12px;
  font-weight: 800;
  color: var(--ds-success);
  background: var(--ds-success-soft);
}

.uat-row.warning .uat-status {
  border-color: var(--ds-warning-soft);
  background: var(--ds-warning-soft);
  color: var(--ds-warning);
}

.uat-row.critical .uat-status {
  border-color: var(--ds-danger-soft);
  background: var(--ds-danger-soft);
  color: var(--ds-danger);
}

.uat-row.info .uat-status {
  border-color: var(--ds-info-soft);
  background: var(--ds-info-soft);
  color: var(--ds-info);
}

.mini-link {
  display: inline-flex;
  min-height: 36px;
  align-items: center;
  justify-content: center;
  align-self: center;
  border-radius: var(--ds-radius-control);
  padding: 0 12px;
  border: 1px solid var(--ds-border);
  background: transparent;
  color: var(--ds-text);
  font-weight: 800;
  text-decoration: none;
  white-space: nowrap;
  transition: background var(--ds-motion-fast) var(--ds-ease), border-color var(--ds-motion-fast) var(--ds-ease);
}

.mini-link:hover {
  background: var(--ds-surface-2);
  border-color: var(--ds-border-strong);
}

.uat-run-row {
  display: flex;
  justify-content: space-between;
  gap: 14px;
  align-items: center;
  padding: 14px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  background: var(--ds-surface-2);
}

.uat-run-row div {
  display: grid;
  gap: 4px;
  min-width: 0;
}

.uat-run-row strong,
.uat-run-row span {
  overflow-wrap: anywhere;
}

.report-card pre {
  max-height: 360px;
  overflow: auto;
  white-space: pre-wrap;
  word-break: break-word;
  margin: 16px 0 0;
  padding: 16px;
  border-radius: var(--ds-radius-control);
  background: #1c1a17;
  color: #f4efe6;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 13px;
  line-height: 1.75;
}

.danger {
  color: var(--ds-danger);
}

@media (max-width: 1100px) {
  .uat-metrics {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .delivery-grid {
    grid-template-columns: 1fr;
  }

  .evidence-grid {
    grid-template-columns: 1fr;
  }

  .credential-grid,
  .sandbox-handoff-grid {
    grid-template-columns: 1fr;
  }

  .runbook-grid {
    grid-template-columns: 1fr;
  }

  .artifact-metrics {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .handoff-steps {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 760px) {
  .uat-metrics {
    grid-template-columns: 1fr;
  }

  .run-card,
  .artifact-head,
  .handoff-head,
  .handoff-next,
  .bundle-card,
  .uat-run-row {
    align-items: stretch;
    flex-direction: column;
  }

  .handoff-steps {
    grid-template-columns: 1fr;
  }

  .artifact-metrics {
    grid-template-columns: 1fr;
  }

  .uat-row,
  .uat-row.compact,
  .delivery-row,
  .evidence-row,
  .credential-row,
  .sandbox-handoff-row {
    grid-template-columns: 1fr;
    align-items: start;
  }

  .uat-status,
  .delivery-status,
  .evidence-row > span,
  .credential-row > span,
  .sandbox-handoff-row > span {
    width: fit-content;
  }

  .mini-link {
    width: 100%;
    min-height: 40px;
  }
}
</style>

<template>
  <AppTopbar eyebrow="备份中心" title="备份中心" subtitle="导出站点配置和运行状态，便于迁移、回滚和上线前留档。">
      <NuxtLink class="nav-btn" to="/admin">配置中心</NuxtLink>
      <NuxtLink class="nav-btn" to="/admin/dashboard">数据大盘</NuxtLink>
      <button class="ghost-btn" :disabled="verifying" @click="verifyArtifacts">
        {{ verifying ? '校验中' : '校验归档' }}
      </button>
      <button class="primary-btn" :disabled="creating" @click="createBackup">
        {{ creating ? '创建中' : '创建备份' }}
      </button>
    </AppTopbar>

    <section class="panel">
      <div class="section-head">
        <div>
          <p class="panel-title">备份文件</p>
          <p class="hint">备份会保存在服务器备份目录，可用于迁移和回滚。</p>
        </div>
        <button class="ghost-btn" :disabled="loading" @click="refresh">
          {{ loading ? '刷新中' : '刷新' }}
        </button>
      </div>

      <div class="backup-list">
        <!-- 首屏加载骨架 -->
        <template v-if="!ready">
          <AppSkeleton v-for="n in 4" :key="`sk-${n}`" height="58px" radius="12px" />
        </template>
        <template v-else>
          <article v-for="backup in backups" :key="backup.file_name" class="backup-row">
            <div>
              <strong>{{ backup.file_name }}</strong>
              <small>{{ backup.kind || 'runtime-snapshot' }}</small>
            </div>
            <span>{{ backup.storage_driver || '-' }} / {{ backup.state_store_driver || '-' }}</span>
            <span>{{ formatBytes(backup.size_bytes) }}</span>
            <span>{{ formatHash(backup.checksum_sha256) }}</span>
            <span>{{ formatTime(backup.created_at) }}</span>
          </article>
          <p v-if="backups.length === 0" class="hint">暂无备份，点击右上角创建第一份。</p>
        </template>
      </div>
    </section>

    <section class="panel">
      <div class="section-head">
        <div>
          <p class="panel-title">归档校验</p>
          <p class="hint">检查验收包、恢复演练、Smoke 报告和备份 manifest，适合交付前复核。</p>
        </div>
        <span v-if="artifact" class="status-pill" :class="artifactBadgeClass">{{ artifactStatusLabel }}</span>
      </div>

      <div v-if="artifact" class="artifact-body">
        <div class="artifact-grid">
          <article v-for="item in artifactMetrics" :key="item.label" class="metric-card">
            <span>{{ item.label }}</span>
            <strong>{{ item.value }}</strong>
          </article>
        </div>

        <div class="artifact-paths">
          <div>
            <span>输出目录</span>
            <strong>{{ formatList(artifact.directories?.output_dirs) }}</strong>
          </div>
          <div>
            <span>备份目录</span>
            <strong>{{ formatList(artifact.directories?.backup_dirs) }}</strong>
          </div>
        </div>

        <div v-if="artifactFailures.length" class="check-block danger">
          <p>需处理</p>
          <article v-for="item in artifactFailures" :key="item.name" class="check-row">
            <strong>{{ item.name }}</strong>
            <span>{{ checkMessage(item) }}</span>
          </article>
        </div>

        <div v-if="artifactWarnings.length" class="check-block warning">
          <p>提醒</p>
          <article v-for="item in artifactWarnings" :key="item.name" class="check-row">
            <strong>{{ item.name }}</strong>
            <span>{{ checkMessage(item) }}</span>
          </article>
        </div>

        <p v-if="!artifactFailures.length && !artifactWarnings.length" class="artifact-empty">校验通过，可用于 UAT 留档。</p>
      </div>
      <p v-else class="hint">还未校验，点击“校验归档”查看当前交付状态。</p>
    </section>

    <section class="panel">
      <p class="panel-title">操作状态</p>
      <p class="status-copy">{{ statusText }}</p>
    </section>
</template>

<script setup lang="ts">
definePageMeta({
  layout: 'admin',
  middleware: ['admin'],
  subtitle: '导出站点配置和运行状态，便于迁移、回滚和上线前留档。'
})

const { apiFetch } = useApiClient()
const { confirmAction, notifySuccess, notifyWarning } = useAppFeedback()
const backups = ref<any[]>([])
const artifact = ref<any | null>(null)
const statusText = ref('暂无操作记录。')
const loading = ref(false)
const creating = ref(false)
const verifying = ref(false)
const ready = ref(false) // 首屏数据是否就绪（仅首次显示骨架）

const artifactFailures = computed(() => artifact.value?.failed || [])
const artifactWarnings = computed(() => artifact.value?.warnings || [])
const artifactMetrics = computed(() => {
  const summary = artifact.value?.summary || {}
  return [
    { label: 'Manifest', value: summary.manifests || 0 },
    { label: '备份', value: summary.backup_manifests || 0 },
    { label: '验收包', value: summary.uat_bundles || 0 },
    { label: '体检', value: summary.doctor_reports || 0 },
    { label: '迁移', value: summary.migration_reports || 0 },
    { label: '恢复演练', value: summary.restore_drill_reports || 0 },
    { label: 'Smoke', value: summary.smoke_reports || 0 },
    { label: 'CI', value: summary.ci_reports || 0 },
    { label: '提醒', value: summary.warnings || 0 },
    { label: '失败', value: summary.failures || 0 }
  ]
})
const artifactBadgeClass = computed(() => {
  if (!artifact.value) return ''
  if (!artifact.value.pass) return 'danger'
  if (artifactWarnings.value.length) return 'warning'
  return 'success'
})
const artifactStatusLabel = computed(() => {
  if (!artifact.value) return ''
  if (!artifact.value.pass) return '需处理'
  if (artifactWarnings.value.length) return '有提醒'
  return '校验通过'
})

onMounted(async () => {
  try {
    await Promise.all([loadBackups(), loadArtifactVerification(true)])
  } finally {
    ready.value = true
  }
})

async function loadBackups() {
  loading.value = true
  try {
    const response = await apiFetch<any>('/api/admin/backups')
    backups.value = response.data || []
  } finally {
    loading.value = false
  }
}

async function refresh() {
  await Promise.all([loadBackups(), loadArtifactVerification(true)])
  notifySuccess('备份列表已刷新')
}

async function createBackup() {
  const ok = await confirmAction({
    title: '创建备份',
    message: '将导出当前站点配置和运行状态，过程可能需要几秒。',
    confirmText: '创建'
  })
  if (!ok) return

  creating.value = true
  try {
    const response = await apiFetch<any>('/api/admin/backups', {
      method: 'POST'
    })
    statusText.value = response.data?.file_name
      ? `备份已创建：${response.data.file_name}`
      : '备份已创建。'
    notifySuccess('备份已创建', response.data?.file_name)
    await Promise.all([loadBackups(), loadArtifactVerification(true)])
  } finally {
    creating.value = false
  }
}

async function loadArtifactVerification(silent = false) {
  if (!silent) {
    verifying.value = true
  }
  try {
    const response = await apiFetch<any>('/api/admin/artifacts/verification')
    artifact.value = response.data
    if (!silent) {
      updateArtifactStatus()
    }
  } finally {
    if (!silent) {
      verifying.value = false
    }
  }
}

async function verifyArtifacts() {
  await loadArtifactVerification(false)
  if (!artifact.value) return
  if (!artifact.value.pass) {
    notifyWarning('归档需处理', `失败项 ${artifactFailures.value.length} 个。`)
    return
  }
  if (artifactWarnings.value.length) {
    notifyWarning('归档有提醒', `提醒 ${artifactWarnings.value.length} 个。`)
    return
  }
  notifySuccess('归档校验通过')
}

function updateArtifactStatus() {
  if (!artifact.value) return
  if (!artifact.value.pass) {
    statusText.value = `归档需处理：失败 ${artifactFailures.value.length} 个。`
  } else if (artifactWarnings.value.length) {
    statusText.value = `归档有提醒：${artifactWarnings.value.length} 个。`
  } else {
    statusText.value = '归档校验通过。'
  }
}

function formatBytes(value: number) {
  if (!value) return '0 B'
  if (value < 1024) return `${value} B`
  if (value < 1024 * 1024) return `${(value / 1024).toFixed(1)} KB`
  return `${(value / 1024 / 1024).toFixed(1)} MB`
}

function formatTime(value: string) {
  if (!value) return '-'
  return new Date(value).toLocaleString('zh-CN')
}

function formatHash(value: string) {
  if (!value) return '-'
  return `${value.slice(0, 8)}...${value.slice(-6)}`
}

function formatList(value?: string[]) {
  if (!value?.length) return '-'
  return value.join('、')
}

function checkMessage(item: any) {
  if (item.message) return item.message
  if (item.next_action) return item.next_action
  if (item.missing?.length) return `缺少：${item.missing.join('、')}`
  if (item.file) return item.file
  return item.ok ? '通过' : '未通过'
}
</script>

<style scoped>
.admin-shell {
  min-height: 100vh;
  padding: 24px;
  display: grid;
  gap: 16px;
  background: var(--ds-bg);
}

.panel {
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  background: var(--ds-surface);
  box-shadow: var(--ds-shadow);
  padding: 18px;
}

.section-head {
  display: flex;
  justify-content: space-between;
  gap: 18px;
  align-items: start;
}

.panel-title {
  margin: 0;
  color: var(--ds-accent);
  font-size: 12px;
  letter-spacing: 0.16em;
  text-transform: uppercase;
  font-weight: 800;
}

.backup-list {
  display: grid;
  gap: 10px;
  margin-top: 16px;
}

.backup-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 170px 100px 150px 190px;
  gap: 12px;
  align-items: center;
  padding: 14px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  background: var(--ds-surface-2);
}

.backup-row div {
  display: grid;
  gap: 4px;
  min-width: 0;
}

.backup-row strong,
.backup-row span,
.backup-row small {
  overflow-wrap: anywhere;
}

.backup-row span {
  white-space: nowrap;
}

.backup-row small {
  color: var(--ds-muted);
}

.status-copy {
  margin: 12px 0 0;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  padding: 16px;
  background: var(--ds-surface-2);
  color: var(--ds-muted);
  line-height: 1.8;
}

.artifact-body {
  display: grid;
  gap: 16px;
  margin-top: 16px;
}

.artifact-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(128px, 1fr));
  gap: 10px;
}

.metric-card {
  display: grid;
  gap: 8px;
  min-width: 0;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  padding: 14px;
  background: var(--ds-surface-2);
}

.metric-card span,
.artifact-paths span,
.check-row span {
  color: var(--ds-muted);
  font-size: 13px;
}

.metric-card strong {
  color: var(--ds-heading);
  font-size: 24px;
}

.artifact-paths {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
}

.artifact-paths div {
  display: grid;
  gap: 6px;
  min-width: 0;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  padding: 14px;
  background: var(--ds-surface-2);
}

.artifact-paths strong,
.check-row strong {
  overflow-wrap: anywhere;
}

.status-pill {
  display: inline-flex;
  align-items: center;
  min-height: 30px;
  border-radius: var(--ds-radius-control);
  padding: 0 12px;
  font-size: 12px;
  font-weight: 900;
  color: var(--ds-heading);
  background: var(--ds-surface-2);
  white-space: nowrap;
}

.status-pill.success {
  color: var(--ds-success);
  background: var(--ds-success-soft);
}

.status-pill.warning {
  color: var(--ds-warning);
  background: var(--ds-warning-soft);
}

.status-pill.danger {
  color: var(--ds-danger);
  background: var(--ds-danger-soft);
}

.check-block {
  display: grid;
  gap: 10px;
  border-radius: var(--ds-radius-control);
  padding: 14px;
}

.check-block p {
  margin: 0;
  font-size: 12px;
  font-weight: 900;
  letter-spacing: 0.12em;
  text-transform: uppercase;
}

.check-block.danger {
  background: var(--ds-danger-soft);
  color: var(--ds-danger);
}

.check-block.warning {
  background: var(--ds-warning-soft);
  color: var(--ds-warning);
}

.check-row {
  display: grid;
  gap: 4px;
  min-width: 0;
  border-top: 1px solid var(--ds-border);
  padding-top: 10px;
}

.artifact-empty {
  margin: 0;
  border-radius: var(--ds-radius-control);
  padding: 14px;
  color: var(--ds-success);
  background: var(--ds-success-soft);
  font-weight: 800;
}

.primary-btn,
.ghost-btn,
.nav-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 38px;
  border-radius: var(--ds-radius-control);
  padding: 0 14px;
  border: 1px solid transparent;
  text-decoration: none;
  font-weight: 760;
}

.primary-btn {
  background: var(--ds-primary);
  color: var(--ds-primary-text);
  cursor: pointer;
}

.ghost-btn,
.nav-btn {
  border-color: var(--ds-border);
  background: var(--ds-surface-2);
  color: var(--ds-heading);
}

.hint {
  color: var(--ds-muted);
}

@media (max-width: 1000px) {
  .backup-row,
  .artifact-paths {
    grid-template-columns: 1fr;
  }

  .artifact-grid {
    grid-template-columns: repeat(auto-fit, minmax(120px, 1fr));
  }
}

@media (max-width: 640px) {
  .section-head {
    flex-direction: column;
  }

  .artifact-grid {
    grid-template-columns: 1fr;
  }
}
</style>

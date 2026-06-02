<template>
  <AppAdminShell subtitle="任务记录">
    <section class="px-page-head">
      <div>
        <p class="px-eyebrow">TASK LOGS</p>
        <h1>生图记录</h1>
        <p>查看生成、修复、放大和重试任务，辅助排查模型通道与用户消耗。</p>
      </div>
      <div class="px-actions">
        <NuxtLink class="px-btn-ghost" to="/admin/dashboard">数据大盘</NuxtLink>
        <NuxtLink class="px-btn-secondary" to="/admin/core-workflow">业务闭环</NuxtLink>
        <button class="px-btn-ghost" :disabled="loading" @click="exportTasks">导出 CSV</button>
        <button class="px-btn" :disabled="loading" @click="refresh">{{ loading ? '刷新中' : '刷新' }}</button>
      </div>
    </section>

    <section class="px-kpi-grid">
      <article class="px-kpi dark">
        <span>任务数</span>
        <strong>{{ tasks.length }}</strong>
        <small>来自任务接口。</small>
      </article>
      <article class="px-kpi">
        <span>成功</span>
        <strong>{{ statusCount('succeeded') }}</strong>
        <small>成功生成或处理的任务。</small>
      </article>
      <article class="px-kpi">
        <span>处理中</span>
        <strong>{{ statusCount('processing') }}</strong>
        <small>排队、生成中或重试中。</small>
      </article>
      <article class="px-kpi">
        <span>失败</span>
        <strong>{{ statusCount('failed') }}</strong>
        <small>用于排查供应商或参数问题。</small>
      </article>
    </section>

    <section class="px-card">
      <div class="px-section-head">
        <div>
          <p class="px-eyebrow">RECENT TASKS</p>
          <h2>最近任务</h2>
        </div>
        <span class="px-tag">专用分页接口</span>
      </div>
      <div class="task-filters">
        <select v-model="filters.status" class="px-select" @change="load(1)">
          <option value="">全部状态</option>
          <option value="queued">排队中</option>
          <option value="processing">处理中</option>
          <option value="succeeded">成功</option>
          <option value="failed">失败</option>
        </select>
        <select v-model="filters.task_type" class="px-select" @change="load(1)">
          <option value="">全部类型</option>
          <option value="image_generate">文生图</option>
          <option value="image_edit">图像修复</option>
          <option value="image_upscale">高清放大</option>
          <option value="inpaint">局部重绘</option>
          <option value="background_replace">换背景</option>
        </select>
      </div>
      <div class="px-data-table">
        <article v-for="task in tasks" :key="task.id" class="px-data-row task-row">
          <strong>#{{ task.id }} {{ taskTypeLabel(task.task_type) }}</strong>
          <span>{{ task.resolution || '-' }}</span>
          <span>{{ taskCost(task) }}</span>
          <span class="px-status" :class="taskStatusClass(task.status)">{{ taskStatusLabel(task.status) }}</span>
          <button class="mini-btn" :disabled="retryingTask === task.id" @click="retryTask(task)">
            {{ retryingTask === task.id ? '重试中' : '重试' }}
          </button>
          <p>{{ task.prompt || '无提示词' }}</p>
        </article>
        <div v-if="tasks.length === 0" class="px-empty">
          <strong>暂无任务</strong>
          <span>当前筛选条件下没有生成记录。</span>
        </div>
      </div>
      <div class="pagination">
        <button class="px-btn-ghost" :disabled="pagination.page <= 1 || loading" @click="load(pagination.page - 1)">上一页</button>
        <span>第 {{ pagination.page }} 页 / 共 {{ totalPages }} 页</span>
        <button class="px-btn-ghost" :disabled="pagination.page >= totalPages || loading" @click="load(pagination.page + 1)">下一页</button>
      </div>
    </section>
  </AppAdminShell>
</template>

<script setup lang="ts">
definePageMeta({ middleware: ['admin'] })

const { apiFetch } = useApiClient()
const { notifySuccess } = useAppFeedback()
const tasks = ref<any[]>([])
const loading = ref(false)
const retryingTask = ref(0)
const filters = reactive({ status: '', task_type: '' })
const pagination = reactive({ page: 1, page_size: 10, total: 0 })
const totalPages = computed(() => Math.max(1, Math.ceil(pagination.total / pagination.page_size)))

onMounted(load)

async function load(page = pagination.page) {
  loading.value = true
  try {
    const params = new URLSearchParams({
      page: String(page),
      page_size: String(pagination.page_size)
    })
    if (filters.status) params.set('status', filters.status)
    if (filters.task_type) params.set('task_type', filters.task_type)
    const response = await apiFetch<any>(`/api/admin/tasks?${params}`)
    tasks.value = Array.isArray(response.data?.items) ? response.data.items : []
    pagination.page = Number(response.data?.page || page)
    pagination.page_size = Number(response.data?.page_size || pagination.page_size)
    pagination.total = Number(response.data?.total || 0)
  } finally {
    loading.value = false
  }
}

async function refresh() {
  await load()
  notifySuccess('任务记录已刷新')
}

async function exportTasks() {
  await apiFetch('/api/admin/tasks/export')
  notifySuccess('导出请求已通过', '接口已返回 CSV 数据。')
}

async function retryTask(task: any) {
  retryingTask.value = task.id
  try {
    await apiFetch(`/api/admin/tasks/${task.id}/retry`, { method: 'POST' })
    await load()
    notifySuccess('任务已重试')
  } finally {
    retryingTask.value = 0
  }
}

function statusCount(status: string) {
  if (status === 'processing') {
    return tasks.value.filter((task) => ['pending', 'queued', 'processing', 'retrying'].includes(task.status)).length
  }
  return tasks.value.filter((task) => task.status === status).length
}

function taskTypeLabel(value: string) {
  return ({ image_generate: '文生图', image_edit: '图像修复', image_upscale: '高清放大', inpaint: '局部重绘', background_replace: '换背景', video_generate: '视频生成' } as Record<string, string>)[value] || value || '-'
}

function taskStatusLabel(value: string) {
  return ({ pending: '待处理', queued: '排队中', processing: '处理中', retrying: '重试中', succeeded: '成功', failed: '失败', canceled: '已取消' } as Record<string, string>)[value] || value || '-'
}

function taskStatusClass(value: string) {
  if (value === 'succeeded') return 'ok'
  if (value === 'pending' || value === 'queued' || value === 'processing' || value === 'retrying') return 'warn'
  return 'off'
}

function taskCost(task: any) {
  const amount = Number(task?.metadata?.cost || task?.metadata?.estimated_cost?.amount || 0)
  return amount ? `${amount} 积分` : `${task.generate_count || 1} 张`
}
</script>

<style scoped>
.task-row {
  grid-template-columns: minmax(0, 1fr) 120px 90px 90px 86px;
}

.task-row p {
  grid-column: 1 / -1;
}

.task-filters,
.pagination {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  margin: 14px 0;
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

.pagination {
  justify-content: flex-end;
  color: var(--muted);
  font-weight: 850;
}

@media (max-width: 900px) {
  .task-row {
    grid-template-columns: 1fr;
  }
}
</style>

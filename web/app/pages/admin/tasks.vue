<template>
  <PixelShell
    :logo="siteLogo"
    :nav-items="adminNavItems"
    :note="adminShellNote"
    brand-to="/admin"
    subtitle="任务记录"
    title="像素群岛"
    variant="admin"
  >
    <div class="at">
      <div class="at-head">
        <div>
          <h1>任务记录</h1>
          <p>查看全平台生成任务与执行状态</p>
        </div>
        <button class="at-ghost" type="button" :disabled="loading" @click="refresh">{{ loading ? '刷新中…' : '刷新' }}</button>
      </div>

      <div class="at-stats">
        <div class="at-stat"><div class="at-stat__label">任务总数</div><div class="at-stat__value">{{ formatNum(tasks.length) }}</div><div class="at-stat__sub">全部类型</div></div>
        <div class="at-stat"><div class="at-stat__label">已完成</div><div class="at-stat__value">{{ formatNum(doneCount) }}</div><div class="at-stat__sub">{{ successRate }}% 成功率</div></div>
        <div class="at-stat"><div class="at-stat__label">进行中</div><div class="at-stat__value">{{ formatNum(runningCount) }}</div><div class="at-stat__sub">排队 + 生成中</div></div>
        <div class="at-stat"><div class="at-stat__label">失败</div><div class="at-stat__value">{{ formatNum(failedCount) }}</div><div class="at-stat__sub">可后台重试</div></div>
      </div>

      <div class="at-toolbar">
        <label class="at-search"><Search :size="16" aria-hidden="true" /><input v-model="search" type="text" placeholder="搜索提示词、任务号..." aria-label="搜索任务" /></label>
        <select v-model="typeFilter" class="at-select" aria-label="按类型筛选">
          <option value="all">全部类型</option>
          <option v-for="t in typeOptions" :key="t" :value="t">{{ taskTypeLabel(t) }}</option>
        </select>
        <select v-model="statusFilter" class="at-select" aria-label="按状态筛选">
          <option value="all">全部状态</option><option value="succeeded">已完成</option><option value="running">生成中</option><option value="queued">排队中</option><option value="failed">失败</option>
        </select>
      </div>

      <div class="at-table-wrap">
        <table class="at-table">
          <thead>
            <tr><th>任务</th><th>类型</th><th>模型节点</th><th class="c">张数</th><th>分辨率</th><th class="c">状态</th><th>时间</th></tr>
          </thead>
          <tbody>
            <!-- 首屏加载骨架行 -->
            <template v-if="!ready">
              <tr v-for="n in 8" :key="`sk-${n}`">
                <td colspan="7"><AppSkeleton height="20px" radius="8px" /></td>
              </tr>
            </template>
            <template v-else>
              <tr v-for="t in visible" :key="t.id">
                <td>
                  <div class="at-task"><span class="at-id">#{{ t.id }}</span><span class="at-prompt">{{ t.prompt || '—' }}</span></div>
                </td>
                <td class="at-muted">{{ taskTypeLabel(t.task_type) }}</td>
                <td class="at-muted">{{ t.backend_name || t.backend_id || '—' }}</td>
                <td class="c at-muted">{{ t.generate_count || 1 }}</td>
                <td class="at-muted">{{ t.resolution || '—' }}</td>
                <td class="c"><span class="at-badge" :class="statusClass(t.status)">{{ statusLabel(t.status) }}</span></td>
                <td class="at-muted at-nowrap">{{ formatDate(t.created_at) }}</td>
              </tr>
              <tr v-if="filtered.length === 0"><td colspan="7" class="at-empty">暂无任务记录。</td></tr>
            </template>
          </tbody>
        </table>
      </div>
      <div class="at-foot">
        <span>共 {{ filtered.length }} 条记录</span>
        <button v-if="filtered.length > pageSize" class="at-ghost" type="button" @click="showAll = !showAll">{{ showAll ? '收起' : `查看全部 ${filtered.length} 条` }}</button>
      </div>
    </div>
  </PixelShell>
</template>

<script setup lang="ts">
import { Search } from 'lucide-vue-next'
import { adminNavItems, adminShellNote } from '../../utils/pixelNav'

definePageMeta({ middleware: ['admin'] })

const { apiFetch } = useApiClient()
const siteLogo = '/brand/pixel-islands-logo.svg'

const tasks = ref<any[]>([])
const loading = ref(false)
const ready = ref(false) // 首屏数据是否就绪（仅首次显示骨架，刷新保留内容）
const search = ref('')
const typeFilter = ref('all')
const statusFilter = ref('all')
const showAll = ref(false)
const pageSize = 15

const doneCount = computed(() => tasks.value.filter((t) => t.status === 'succeeded').length)
const runningCount = computed(() => tasks.value.filter((t) => t.status === 'running' || t.status === 'queued').length)
const failedCount = computed(() => tasks.value.filter((t) => t.status === 'failed').length)
const successRate = computed(() => tasks.value.length ? Math.round((doneCount.value / tasks.value.length) * 100) : 0)
const typeOptions = computed(() => Array.from(new Set(tasks.value.map((t) => t.task_type).filter(Boolean))))
const filtered = computed(() => {
  const kw = search.value.trim().toLowerCase()
  return tasks.value.filter((t) => {
    if (typeFilter.value !== 'all' && t.task_type !== typeFilter.value) return false
    if (statusFilter.value !== 'all' && t.status !== statusFilter.value) return false
    return !kw || `${t.prompt || ''} ${t.id}`.toLowerCase().includes(kw)
  })
})
const visible = computed(() => showAll.value ? filtered.value : filtered.value.slice(0, pageSize))

function formatNum(v: number) { return (Number(v) || 0).toLocaleString('zh-CN') }
function taskTypeLabel(v: string) { return ({ image_generate: '文生图', image_to_image: '图生图', image_edit: '图像修复', image_upscale: '高清放大', background_replace: '背景移除', ecommerce_image: '电商图', video_generate: '视频生成', inpaint: '局部重绘', text_assist: '文本辅助' } as Record<string, string>)[v] || v || '—' }
function statusLabel(v: string) { return ({ queued: '排队中', running: '生成中', succeeded: '已完成', failed: '失败', canceled: '已取消' } as Record<string, string>)[v] || v || '—' }
function statusClass(v: string) { return v === 'succeeded' ? 'ok' : v === 'failed' || v === 'canceled' ? 'err' : 'warn' }
function formatDate(v: string) { if (!v) return '—'; const d = new Date(v); return Number.isNaN(d.getTime()) ? '—' : d.toLocaleString('zh-CN', { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit' }) }

onMounted(load)
async function load() {
  loading.value = true
  try {
    const response = await apiFetch<any>('/api/admin/tasks')
    tasks.value = response.data?.items || response.data || []
  } finally {
    loading.value = false
    ready.value = true
  }
}
async function refresh() { await load() }
</script>

<style scoped>
.at { min-width: 0; }
.at-head { display: flex; align-items: flex-end; justify-content: space-between; gap: 16px; margin-bottom: 22px; }
.at-head h1 { margin: 0 0 4px; color: var(--ds-heading); font-size: 22px; font-weight: 760; line-height: 1.1; }
.at-head p { margin: 0; color: var(--ds-muted); font-size: 13px; }
.at-ghost { min-height: 38px; padding: 0 16px; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control); background: var(--ds-surface); color: var(--ds-text); font-size: 13px; font-weight: 720; cursor: pointer; }
.at-ghost:hover { background: var(--ds-surface-2); }
.at-stats { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 14px; margin-bottom: 18px; }
.at-stat { border: 1px solid var(--ds-border); border-radius: var(--ds-radius-card); background: var(--ds-surface); padding: 16px 18px; }
.at-stat__label { color: var(--ds-muted); font-size: 12px; margin-bottom: 6px; }
.at-stat__value { color: var(--ds-heading); font-size: 22px; font-weight: 800; font-variant-numeric: tabular-nums; }
.at-stat__sub { color: var(--ds-subtle); font-size: 12px; margin-top: 3px; }
.at-toolbar { display: flex; align-items: center; gap: 12px; margin-bottom: 16px; flex-wrap: wrap; }
.at-search { display: flex; align-items: center; gap: 8px; width: 280px; min-height: 40px; padding: 0 12px; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control); background: var(--ds-bg-soft); color: var(--ds-muted); }
.at-search:focus-within { border-color: color-mix(in srgb, var(--ds-accent) 46%, var(--ds-border)); background: var(--ds-surface); box-shadow: 0 0 0 4px color-mix(in srgb, var(--ds-accent) 10%, transparent); }
.at-search input { flex: 1; min-width: 0; border: 0; background: transparent; outline: 0; color: var(--ds-text); font-size: 13px; font-weight: 600; }
.at-select { min-height: 40px; padding: 0 12px; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control); background: var(--ds-surface); color: var(--ds-text); font-size: 13px; font-weight: 600; cursor: pointer; }
.at-table-wrap { overflow-x: auto; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-card); background: var(--ds-surface); }
.at-table { width: 100%; min-width: 720px; border-collapse: collapse; table-layout: fixed; }
.at-table thead tr { background: var(--ds-bg-soft); border-bottom: 1px solid var(--ds-border); }
.at-table th { padding: 11px 16px; text-align: left; color: var(--ds-muted); font-size: 12px; font-weight: 760; }
.at-table th:first-child { width: 38%; }
.at-table th.c, .at-table td.c { text-align: center; }
.at-table td { padding: 12px 16px; font-size: 13px; color: var(--ds-text); border-bottom: 1px solid var(--ds-border); }
.at-table tbody tr:last-child td { border-bottom: 0; }
.at-table tbody tr { transition: background var(--ds-motion-fast) var(--ds-ease); }
.at-table tbody tr:hover { background: var(--ds-bg-soft); }
.at-task { display: flex; align-items: center; gap: 8px; min-width: 0; }
.at-id { color: var(--ds-subtle); font-size: 12px; flex: 0 0 auto; }
.at-prompt { color: var(--ds-heading); font-weight: 600; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.at-muted { color: var(--ds-muted); }
.at-nowrap { white-space: nowrap; }
.at-badge { display: inline-flex; padding: 3px 10px; border-radius: 999px; font-size: 12px; font-weight: 700; }
.at-badge.ok { background: var(--ds-success-soft); color: var(--ds-success); }
.at-badge.warn { background: var(--ds-accent-soft); color: var(--ds-accent-strong); }
.at-badge.err { background: var(--ds-danger-soft); color: var(--ds-danger); }
.at-empty { text-align: center; color: var(--ds-muted); padding: 36px; }
.at-foot { display: flex; align-items: center; justify-content: space-between; padding: 12px 2px; color: var(--ds-muted); font-size: 13px; }
@media (max-width: 1100px) { .at-stats { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
</style>

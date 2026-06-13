<template>
  <PixelShell
    :logo="siteLogo"
    :nav-items="adminNavItems"
    :note="adminShellNote"
    brand-to="/admin"
    subtitle="系统日志"
    title="像素群岛"
    variant="admin"
  >
    <div class="al">
      <div class="al-head">
        <div>
          <h1>系统日志</h1>
          <p>记录后台关键操作与审计轨迹</p>
        </div>
        <button class="al-ghost" type="button" :disabled="loading" @click="refresh">{{ loading ? '刷新中…' : '刷新' }}</button>
      </div>

      <div class="al-stats">
        <div class="al-stat"><div class="al-stat__label">日志总数</div><div class="al-stat__value">{{ formatNum(logs.length) }}</div><div class="al-stat__sub">全部模块</div></div>
        <div class="al-stat"><div class="al-stat__label">操作人</div><div class="al-stat__value">{{ formatNum(actorCount) }}</div><div class="al-stat__sub">去重统计</div></div>
        <div class="al-stat"><div class="al-stat__label">涉及模块</div><div class="al-stat__value">{{ formatNum(moduleOptions.length) }}</div><div class="al-stat__sub">功能域</div></div>
      </div>

      <div class="al-toolbar">
        <label class="al-search"><Search :size="16" aria-hidden="true" /><input v-model="search" type="text" placeholder="搜索操作、操作人、IP..." aria-label="搜索日志" /></label>
        <select v-model="moduleFilter" class="al-select" aria-label="按模块筛选">
          <option value="all">全部模块</option>
          <option v-for="m in moduleOptions" :key="m" :value="m">{{ m }}</option>
        </select>
      </div>

      <div class="al-table-wrap">
        <table class="al-table">
          <thead>
            <tr><th class="al-time-col">时间</th><th>操作人</th><th>操作</th><th>模块</th><th>IP</th></tr>
          </thead>
          <tbody>
            <!-- 首屏加载骨架行 -->
            <template v-if="!ready">
              <tr v-for="n in 8" :key="`sk-${n}`">
                <td colspan="5"><AppSkeleton height="20px" radius="8px" /></td>
              </tr>
            </template>
            <template v-else>
              <tr v-for="l in visible" :key="l.id">
                <td class="al-muted al-nowrap">{{ formatDate(l.created_at) }}</td>
                <td><strong class="al-actor">{{ l.actor || '系统' }}</strong></td>
                <td>{{ l.action || '—' }}</td>
                <td><span class="al-module">{{ l.module || '—' }}</span></td>
                <td class="al-muted al-mono">{{ l.ip || '—' }}</td>
              </tr>
              <tr v-if="filtered.length === 0"><td colspan="5" class="al-empty">暂无日志记录。</td></tr>
            </template>
          </tbody>
        </table>
      </div>
      <div class="al-foot">
        <span>共 {{ filtered.length }} 条记录</span>
        <button v-if="filtered.length > pageSize" class="al-ghost" type="button" @click="showAll = !showAll">{{ showAll ? '收起' : `查看全部 ${filtered.length} 条` }}</button>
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

const logs = ref<any[]>([])
const loading = ref(false)
const ready = ref(false) // 首屏数据是否就绪（仅首次显示骨架，刷新保留内容）
const search = ref('')
const moduleFilter = ref('all')
const showAll = ref(false)
const pageSize = 20

const actorCount = computed(() => new Set(logs.value.map((l) => l.actor).filter(Boolean)).size)
const moduleOptions = computed(() => Array.from(new Set(logs.value.map((l) => l.module).filter(Boolean))))
const filtered = computed(() => {
  const kw = search.value.trim().toLowerCase()
  return logs.value.filter((l) => {
    if (moduleFilter.value !== 'all' && l.module !== moduleFilter.value) return false
    return !kw || `${l.actor || ''} ${l.action || ''} ${l.ip || ''}`.toLowerCase().includes(kw)
  })
})
const visible = computed(() => showAll.value ? filtered.value : filtered.value.slice(0, pageSize))

function formatNum(v: number) { return (Number(v) || 0).toLocaleString('zh-CN') }
function formatDate(v: string) { if (!v) return '—'; const d = new Date(v); return Number.isNaN(d.getTime()) ? '—' : d.toLocaleString('zh-CN', { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit' }) }

onMounted(load)
async function load() {
  loading.value = true
  try {
    const response = await apiFetch<any>('/api/admin/logs')
    logs.value = response.data?.items || response.data || []
  } finally {
    loading.value = false
    ready.value = true
  }
}
async function refresh() { await load() }
</script>

<style scoped>
.al { min-width: 0; }
.al-head { display: flex; align-items: flex-end; justify-content: space-between; gap: 16px; margin-bottom: 22px; }
.al-head h1 { margin: 0 0 4px; color: var(--ds-heading); font-size: 22px; font-weight: 760; line-height: 1.1; }
.al-head p { margin: 0; color: var(--ds-muted); font-size: 13px; }
.al-ghost { min-height: 38px; padding: 0 16px; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control); background: var(--ds-surface); color: var(--ds-text); font-size: 13px; font-weight: 720; cursor: pointer; }
.al-ghost:hover { background: var(--ds-surface-2); }
.al-stats { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 14px; margin-bottom: 18px; }
.al-stat { border: 1px solid var(--ds-border); border-radius: var(--ds-radius-card); background: var(--ds-surface); padding: 16px 18px; }
.al-stat__label { color: var(--ds-muted); font-size: 12px; margin-bottom: 6px; }
.al-stat__value { color: var(--ds-heading); font-size: 22px; font-weight: 800; font-variant-numeric: tabular-nums; }
.al-stat__sub { color: var(--ds-subtle); font-size: 12px; margin-top: 3px; }
.al-toolbar { display: flex; align-items: center; gap: 12px; margin-bottom: 16px; }
.al-search { display: flex; align-items: center; gap: 8px; width: 280px; min-height: 40px; padding: 0 12px; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control); background: var(--ds-bg-soft); color: var(--ds-muted); }
.al-search:focus-within { border-color: color-mix(in srgb, var(--ds-accent) 46%, var(--ds-border)); background: var(--ds-surface); box-shadow: 0 0 0 4px color-mix(in srgb, var(--ds-accent) 10%, transparent); }
.al-search input { flex: 1; min-width: 0; border: 0; background: transparent; outline: 0; color: var(--ds-text); font-size: 13px; font-weight: 600; }
.al-select { min-height: 40px; padding: 0 12px; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control); background: var(--ds-surface); color: var(--ds-text); font-size: 13px; font-weight: 600; cursor: pointer; }
.al-table-wrap { overflow-x: auto; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-card); background: var(--ds-surface); }
.al-table { width: 100%; min-width: 720px; border-collapse: collapse; }
.al-table thead tr { background: var(--ds-bg-soft); border-bottom: 1px solid var(--ds-border); }
.al-table th { padding: 11px 16px; text-align: left; color: var(--ds-muted); font-size: 12px; font-weight: 760; }
.al-time-col { width: 150px; }
.al-table td { padding: 11px 16px; font-size: 13px; color: var(--ds-text); border-bottom: 1px solid var(--ds-border); }
.al-table tbody tr:last-child td { border-bottom: 0; }
.al-table tbody tr { transition: background var(--ds-motion-fast) var(--ds-ease); }
.al-table tbody tr:hover { background: var(--ds-bg-soft); }
.al-actor { color: var(--ds-heading); font-weight: 700; }
.al-module { display: inline-flex; padding: 2px 9px; border-radius: 999px; background: var(--ds-surface-2); color: var(--ds-muted); font-size: 12px; font-weight: 600; }
.al-muted { color: var(--ds-muted); }
.al-mono { font-family: ui-monospace, SFMono-Regular, Menlo, monospace; font-size: 12px; }
.al-nowrap { white-space: nowrap; }
.al-empty { text-align: center; color: var(--ds-muted); padding: 36px; }
.al-foot { display: flex; align-items: center; justify-content: space-between; padding: 12px 2px; color: var(--ds-muted); font-size: 13px; }
@media (max-width: 1100px) { .al-stats { grid-template-columns: 1fr; } }
</style>

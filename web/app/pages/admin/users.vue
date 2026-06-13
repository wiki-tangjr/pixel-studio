<template>
  <PixelShell
    :logo="siteLogo"
    :nav-items="adminNavItems"
    :note="adminShellNote"
    brand-to="/admin"
    subtitle="用户管理"
    title="像素群岛"
    variant="admin"
  >
    <div class="au">
      <div class="au-head">
        <div>
          <h1>用户管理</h1>
          <p>管理平台注册用户</p>
        </div>
        <button class="au-ghost" type="button" :disabled="loading" @click="refresh">{{ loading ? '刷新中…' : '刷新' }}</button>
      </div>

      <div class="au-stats">
        <div class="au-stat"><div class="au-stat__label">总用户数</div><div class="au-stat__value">{{ formatNum(users.length) }}</div><div class="au-stat__sub">注册账号</div></div>
        <div class="au-stat"><div class="au-stat__label">已绑邮箱</div><div class="au-stat__value">{{ formatNum(withEmail) }}</div><div class="au-stat__sub">可邮件触达</div></div>
        <div class="au-stat"><div class="au-stat__label">已绑手机</div><div class="au-stat__value">{{ formatNum(withMobile) }}</div><div class="au-stat__sub">可短信触达</div></div>
        <div class="au-stat"><div class="au-stat__label">本月新增</div><div class="au-stat__value">{{ formatNum(newThisMonth) }}</div><div class="au-stat__sub">近 30 天注册</div></div>
      </div>

      <div class="au-toolbar">
        <label class="au-search"><Search :size="16" aria-hidden="true" /><input v-model="search" type="text" placeholder="搜索用户名、邮箱、手机..." aria-label="搜索用户" /></label>
        <select v-model="localeFilter" class="au-select" aria-label="按语言筛选">
          <option value="all">全部语言</option>
          <option value="zh-CN">简体中文</option>
          <option value="en-US">English</option>
        </select>
      </div>

      <div class="au-table-wrap">
        <table class="au-table">
          <thead>
            <tr><th>用户</th><th>邮箱</th><th>手机</th><th>语言</th><th>注册时间</th><th class="c">状态</th></tr>
          </thead>
          <tbody>
            <!-- 首屏加载骨架行 -->
            <template v-if="!ready">
              <tr v-for="n in 8" :key="`sk-${n}`" class="au-skrow">
                <td colspan="6"><AppSkeleton height="20px" radius="8px" /></td>
              </tr>
            </template>
            <template v-else>
              <tr v-for="u in visible" :key="u.id">
                <td>
                  <div class="au-user">
                    <img v-if="u.avatar_url" :src="u.avatar_url" :alt="u.nickname" loading="lazy" />
                    <span v-else class="au-avatar">{{ (u.nickname || u.email || 'U')[0] }}</span>
                    <span><strong>{{ u.nickname || '未命名' }}</strong><small>#{{ u.id }}</small></span>
                  </div>
                </td>
                <td class="au-muted">{{ u.email || '—' }}</td>
                <td class="au-muted">{{ u.mobile || '—' }}</td>
                <td class="au-muted">{{ localeLabel(u.locale) }}</td>
                <td class="au-muted au-nowrap">{{ formatDate(u.created_at) }}</td>
                <td class="c"><span class="au-badge ok">正常</span></td>
              </tr>
              <tr v-if="filtered.length === 0"><td colspan="6" class="au-empty">{{ users.length === 0 ? '暂无注册用户。' : '没有匹配的用户。' }}</td></tr>
            </template>
          </tbody>
        </table>
      </div>
      <div class="au-foot">
        <span>共 {{ filtered.length }} 位用户</span>
        <button v-if="filtered.length > pageSize" class="au-ghost" type="button" @click="showAll = !showAll">{{ showAll ? '收起' : `查看全部 ${filtered.length} 位` }}</button>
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

const users = ref<any[]>([])
const loading = ref(false)
const ready = ref(false) // 首屏数据是否就绪（仅首次显示骨架）
const search = ref('')
const localeFilter = ref('all')
const showAll = ref(false)
const pageSize = 15

const withEmail = computed(() => users.value.filter((u) => u.email).length)
const withMobile = computed(() => users.value.filter((u) => u.mobile).length)
const newThisMonth = computed(() => {
  const cutoff = Date.now() - 30 * 24 * 3600 * 1000
  return users.value.filter((u) => u.created_at && new Date(u.created_at).getTime() >= cutoff).length
})
const filtered = computed(() => {
  const kw = search.value.trim().toLowerCase()
  return users.value.filter((u) => {
    if (localeFilter.value !== 'all' && u.locale !== localeFilter.value) return false
    if (!kw) return true
    return `${u.nickname || ''} ${u.email || ''} ${u.mobile || ''} ${u.id}`.toLowerCase().includes(kw)
  })
})
const visible = computed(() => showAll.value ? filtered.value : filtered.value.slice(0, pageSize))

function formatNum(v: number) { return (Number(v) || 0).toLocaleString('zh-CN') }
function localeLabel(v: string) { return ({ 'zh-CN': '简体中文', 'en-US': 'English' } as Record<string, string>)[v] || v || '—' }
function formatDate(v: string) {
  if (!v) return '—'
  const d = new Date(v)
  return Number.isNaN(d.getTime()) ? '—' : d.toLocaleDateString('zh-CN', { year: 'numeric', month: '2-digit', day: '2-digit' })
}

onMounted(load)
async function load() {
  loading.value = true
  try {
    const response = await apiFetch<any>('/api/admin/users')
    users.value = response.data?.items || response.data || []
  } finally {
    loading.value = false
    ready.value = true
  }
}
async function refresh() { await load() }
</script>

<style scoped>
.au { min-width: 0; }
.au-head { display: flex; align-items: flex-end; justify-content: space-between; gap: 16px; margin-bottom: 22px; }
.au-head h1 { margin: 0 0 4px; color: var(--ds-heading); font-size: 22px; font-weight: 760; line-height: 1.1; }
.au-head p { margin: 0; color: var(--ds-muted); font-size: 13px; }
.au-ghost { min-height: 38px; padding: 0 16px; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control); background: var(--ds-surface); color: var(--ds-text); font-size: 13px; font-weight: 720; cursor: pointer; }
.au-ghost:hover { background: var(--ds-surface-2); }

.au-stats { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 14px; margin-bottom: 18px; }
.au-stat { border: 1px solid var(--ds-border); border-radius: var(--ds-radius-card); background: var(--ds-surface); padding: 16px 18px; }
.au-stat__label { color: var(--ds-muted); font-size: 12px; margin-bottom: 6px; }
.au-stat__value { color: var(--ds-heading); font-size: 22px; font-weight: 800; font-variant-numeric: tabular-nums; }
.au-stat__sub { color: var(--ds-subtle); font-size: 12px; margin-top: 3px; }

.au-toolbar { display: flex; align-items: center; gap: 12px; margin-bottom: 16px; }
.au-search { display: flex; align-items: center; gap: 8px; width: 280px; min-height: 40px; padding: 0 12px; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control); background: var(--ds-bg-soft); color: var(--ds-muted); }
.au-search:focus-within { border-color: color-mix(in srgb, var(--ds-accent) 46%, var(--ds-border)); background: var(--ds-surface); box-shadow: 0 0 0 4px color-mix(in srgb, var(--ds-accent) 10%, transparent); }
.au-search input { flex: 1; min-width: 0; border: 0; background: transparent; outline: 0; color: var(--ds-text); font-size: 13px; font-weight: 600; }
.au-select { min-height: 40px; padding: 0 12px; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control); background: var(--ds-surface); color: var(--ds-text); font-size: 13px; font-weight: 600; cursor: pointer; }

.au-table-wrap { overflow-x: auto; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-card); background: var(--ds-surface); }
.au-table { width: 100%; min-width: 720px; border-collapse: collapse; }
.au-table thead tr { background: var(--ds-bg-soft); border-bottom: 1px solid var(--ds-border); }
.au-table th { padding: 11px 16px; text-align: left; color: var(--ds-muted); font-size: 12px; font-weight: 760; }
.au-table th.c, .au-table td.c { text-align: center; }
.au-table td { padding: 12px 16px; font-size: 13px; color: var(--ds-text); border-bottom: 1px solid var(--ds-border); }
.au-table tbody tr:last-child td { border-bottom: 0; }
.au-table tbody tr { transition: background var(--ds-motion-fast) var(--ds-ease); }
.au-table tbody tr:hover { background: var(--ds-bg-soft); }
.au-user { display: flex; align-items: center; gap: 10px; }
.au-user img { width: 32px; height: 32px; border-radius: 999px; object-fit: cover; flex: 0 0 auto; }
.au-avatar { display: inline-flex; align-items: center; justify-content: center; width: 32px; height: 32px; border-radius: 999px; background: var(--ds-accent-soft); color: var(--ds-accent-strong); font-size: 12px; font-weight: 700; flex: 0 0 auto; }
.au-user strong { display: block; color: var(--ds-heading); font-weight: 700; }
.au-user small { color: var(--ds-subtle); font-size: 11px; }
.au-muted { color: var(--ds-muted); }
.au-nowrap { white-space: nowrap; }
.au-badge { display: inline-flex; padding: 3px 10px; border-radius: 999px; font-size: 12px; font-weight: 700; }
.au-badge.ok { background: var(--ds-success-soft); color: var(--ds-success); }
.au-empty { text-align: center; color: var(--ds-muted); padding: 36px; }
.au-foot { display: flex; align-items: center; justify-content: space-between; padding: 12px 2px; color: var(--ds-muted); font-size: 13px; }

@media (max-width: 1100px) { .au-stats { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
</style>

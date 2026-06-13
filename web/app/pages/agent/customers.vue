<template>
  <PixelShell
    :logo="siteLogo"
    :nav-items="agentNavItems"
    :note="agentShellNote"
    subtitle="客户管理"
    title="像素群岛"
    variant="agent"
  >
    <div class="ac">
      <div class="ac-head">
        <div>
          <h1>客户管理</h1>
          <p>管理你推广的客户账号</p>
        </div>
        <NuxtLink to="/agent/invites" class="ac-cta"><UserPlus :size="16" aria-hidden="true" />邀请新客户</NuxtLink>
      </div>

      <!-- 首屏加载骨架 -->
      <div v-if="!ready" class="ac-stats">
        <AppSkeleton v-for="n in 3" :key="n" height="116px" radius="16px" />
      </div>

      <div v-if="ready" class="ac-stats">
        <div class="ac-stat"><div class="ac-stat__top"><span>客户总数</span><Users :size="16" aria-hidden="true" /></div><div class="ac-stat__value">{{ customers.length }}</div><div class="ac-stat__sub">{{ activeCount }} 位活跃</div></div>
        <div class="ac-stat"><div class="ac-stat__top"><span>累计充值</span><TrendingUp :size="16" aria-hidden="true" /></div><div class="ac-stat__value">¥{{ formatNum(totalRecharge) }}</div><div class="ac-stat__sub">名下客户合计</div></div>
        <div class="ac-stat"><div class="ac-stat__top"><span>任务总量</span><Mail :size="16" aria-hidden="true" /></div><div class="ac-stat__value">{{ formatNum(totalTasks) }}</div><div class="ac-stat__sub">客户图权限：{{ canViewWorks ? '开启' : '关闭' }}</div></div>
      </div>

      <div class="ac-toolbar">
        <label class="ac-search"><Search :size="16" aria-hidden="true" /><input v-model="search" type="text" placeholder="搜索客户名称..." /></label>
        <button class="ac-ghost" type="button" @click="refresh">刷新</button>
      </div>

      <div class="ac-table-wrap">
        <table class="ac-table">
          <thead>
            <tr><th>客户</th><th class="r">累计充值</th><th class="r">任务量</th><th class="c">状态</th><th class="r">操作</th></tr>
          </thead>
          <tbody>
            <!-- 首屏加载骨架行 -->
            <template v-if="!ready">
              <tr v-for="n in 6" :key="`sk-${n}`" class="ac-skrow">
                <td colspan="5"><AppSkeleton height="20px" radius="8px" /></td>
              </tr>
            </template>
            <template v-else>
              <tr v-for="c in filtered" :key="c.id">
                <td><div class="ac-client"><span class="ac-avatar">{{ (c.nickname || '客')[0] }}</span><span><strong>{{ c.nickname || '未命名客户' }}</strong><small>#{{ c.id }}</small></span></div></td>
                <td class="r ac-gold">¥{{ formatNum(c.recharge_amount) }}</td>
                <td class="r ac-muted">{{ c.task_count || 0 }}</td>
                <td class="c"><span class="ac-badge" :class="Number(c.recharge_amount) > 0 ? 'ok' : 'off'">{{ Number(c.recharge_amount) > 0 ? '活跃' : '待激活' }}</span></td>
                <td class="r">
                  <div class="ac-ops">
                    <NuxtLink to="/agent/invites" class="ac-iconbtn" aria-label="发送邀请" title="发送邀请"><Mail :size="15" aria-hidden="true" /></NuxtLink>
                    <NuxtLink to="/agent/earnings" class="ac-iconbtn" aria-label="查看收益" title="查看收益"><MoreHorizontal :size="15" aria-hidden="true" /></NuxtLink>
                  </div>
                </td>
              </tr>
              <tr v-if="filtered.length === 0"><td colspan="5" class="ac-empty">{{ customers.length === 0 ? '暂无名下客户，去邀请新客户吧。' : '没有匹配的客户。' }}</td></tr>
            </template>
          </tbody>
        </table>
      </div>
      <div class="ac-foot"><span>共 {{ filtered.length }} 位客户</span></div>
    </div>
  </PixelShell>
</template>

<script setup lang="ts">
import { Search, UserPlus, MoreHorizontal, Mail, TrendingUp, Users } from 'lucide-vue-next'
import { agentNavItems, agentShellNote } from '../../utils/pixelNav'

definePageMeta({ middleware: ['auth'] })

const { apiFetch } = useApiClient()
const siteLogo = '/brand/pixel-islands-logo.svg'

const customers = ref<any[]>([])
const policy = ref<any>({})
const search = ref('')
const ready = ref(false) // 首屏数据是否就绪（仅首次显示骨架，刷新保留内容）

const totalRecharge = computed(() => customers.value.reduce((s, i) => s + Number(i.recharge_amount || 0), 0))
const totalTasks = computed(() => customers.value.reduce((s, i) => s + Number(i.task_count || 0), 0))
const activeCount = computed(() => customers.value.filter((c) => Number(c.recharge_amount) > 0).length)
const canViewWorks = computed(() => Boolean(policy.value.allow_agent_view_customer_images))
const filtered = computed(() => {
  const kw = search.value.trim().toLowerCase()
  return customers.value.filter((c) => !kw || String(c.nickname || '').toLowerCase().includes(kw))
})

function formatNum(value: number | string) {
  return (Number(value) || 0).toLocaleString('zh-CN', { maximumFractionDigits: 0 })
}

onMounted(load)
async function load() {
  try {
    const [overviewRes, customersRes] = await Promise.all([
      apiFetch<any>('/api/agent/overview'),
      apiFetch<any>('/api/agent/customers')
    ])
    policy.value = overviewRes.data?.policy || {}
    customers.value = customersRes.data || overviewRes.data?.customers || []
  } finally {
    ready.value = true
  }
}
async function refresh() { await load() }
</script>

<style scoped>
.ac { min-width: 0; }
.ac-head { display: flex; align-items: flex-end; justify-content: space-between; gap: 16px; margin-bottom: 22px; }
.ac-head h1 { margin: 0 0 4px; color: var(--ds-heading); font-size: 22px; font-weight: 760; line-height: 1.1; }
.ac-head p { margin: 0; color: var(--ds-muted); font-size: 13px; }
.ac-cta { display: inline-flex; align-items: center; gap: 7px; min-height: 40px; padding: 0 16px; border: 0; border-radius: var(--ds-radius-control); background: var(--ds-primary); color: var(--ds-primary-text); font-size: 14px; font-weight: 760; text-decoration: none; transition: background var(--ds-motion) var(--ds-ease); }
.ac-cta:hover { background: var(--ds-primary-hover); transform: none; }

.ac-stats { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 14px; margin-bottom: 18px; }
.ac-stat { border: 1px solid var(--ds-border); border-radius: var(--ds-radius-card); background: var(--ds-surface); padding: 18px; transition: transform var(--ds-motion) var(--ds-ease), box-shadow var(--ds-motion) var(--ds-ease); }
.ac-stat:hover { transform: translateY(-2px); box-shadow: var(--ds-shadow-lg); }
.ac-stat__top { display: flex; align-items: center; justify-content: space-between; margin-bottom: 10px; color: var(--ds-accent); }
.ac-stat__top span { color: var(--ds-muted); font-size: 12px; }
.ac-stat__value { color: var(--ds-heading); font-size: 24px; font-weight: 800; font-variant-numeric: tabular-nums; }
.ac-stat__sub { color: var(--ds-muted); font-size: 12px; margin-top: 3px; }

.ac-toolbar { display: flex; align-items: center; gap: 12px; margin-bottom: 16px; }
.ac-search { display: flex; align-items: center; gap: 8px; width: 260px; min-height: 40px; padding: 0 12px; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control); background: var(--ds-bg-soft); color: var(--ds-muted); }
.ac-search:focus-within { border-color: color-mix(in srgb, var(--ds-accent) 46%, var(--ds-border)); background: var(--ds-surface); box-shadow: 0 0 0 4px color-mix(in srgb, var(--ds-accent) 10%, transparent); }
.ac-search input { flex: 1; min-width: 0; border: 0; background: transparent; outline: 0; color: var(--ds-text); font-size: 13px; font-weight: 600; }
.ac-ghost { min-height: 40px; padding: 0 16px; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control); background: var(--ds-surface); color: var(--ds-text); font-size: 13px; font-weight: 720; cursor: pointer; transition: background var(--ds-motion) var(--ds-ease), border-color var(--ds-motion) var(--ds-ease); }
.ac-ghost:hover { background: var(--ds-surface-2); }

.ac-table-wrap { overflow-x: auto; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-card); background: var(--ds-surface); }
.ac-table { width: 100%; min-width: 640px; border-collapse: collapse; }
.ac-table thead tr { background: var(--ds-bg-soft); border-bottom: 1px solid var(--ds-border); }
.ac-table th { padding: 12px 16px; text-align: left; color: var(--ds-muted); font-size: 12px; font-weight: 760; }
.ac-table th.r, .ac-table td.r { text-align: right; }
.ac-table th.c, .ac-table td.c { text-align: center; }
.ac-table td { padding: 12px 16px; font-size: 13px; color: var(--ds-text); border-bottom: 1px solid var(--ds-border); }
.ac-table tbody tr:last-child td { border-bottom: 0; }
.ac-table tbody tr:hover { background: var(--ds-bg-soft); }
.ac-client { display: flex; align-items: center; gap: 10px; }
.ac-avatar { display: inline-flex; align-items: center; justify-content: center; width: 30px; height: 30px; border-radius: 999px; background: var(--ds-accent-soft); color: var(--ds-accent-strong); font-size: 12px; font-weight: 700; flex: 0 0 auto; }
.ac-client strong { display: block; color: var(--ds-heading); font-weight: 700; }
.ac-client small { color: var(--ds-subtle); font-size: 11px; }
.ac-gold { color: var(--ds-accent-strong); font-weight: 700; font-variant-numeric: tabular-nums; }
.ac-muted { color: var(--ds-muted); }
.ac-badge { display: inline-flex; padding: 3px 10px; border-radius: 999px; font-size: 12px; font-weight: 700; }
.ac-badge.ok { background: var(--ds-success-soft); color: var(--ds-success); }
.ac-badge.off { background: var(--ds-surface-2); color: var(--ds-muted); }
.ac-ops { display: inline-flex; gap: 4px; justify-content: flex-end; }
.ac-iconbtn { display: inline-flex; align-items: center; justify-content: center; width: 30px; height: 30px; border-radius: 8px; color: var(--ds-muted); text-decoration: none; transition: background var(--ds-motion-fast) var(--ds-ease), color var(--ds-motion-fast) var(--ds-ease); }
.ac-iconbtn:hover { background: var(--ds-surface-2); color: var(--ds-heading); }
.ac-empty { text-align: center; color: var(--ds-muted); padding: 36px; }
.ac-foot { padding: 12px 2px; color: var(--ds-muted); font-size: 13px; }

@media (max-width: 1000px) { .ac-stats { grid-template-columns: 1fr; } }
</style>

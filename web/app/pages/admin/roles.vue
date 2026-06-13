<template>
  <PixelShell
    :logo="siteLogo"
    :nav-items="adminNavItems"
    :note="adminShellNote"
    brand-to="/admin"
    subtitle="角色权限"
    title="像素群岛"
    variant="admin"
  >
    <div class="ar">
      <div class="ar-head">
        <div>
          <h1>权限角色</h1>
          <p>管理后台角色和权限分配</p>
        </div>
        <button class="ar-cta" type="button" @click="notifyInfo('新增角色', '角色与权限通过后端 role:write 配置。')"><Plus :size="16" aria-hidden="true" />新增角色</button>
      </div>

      <div class="ar-grid">
        <div class="ar-list">
          <!-- 首屏加载骨架 -->
          <template v-if="!ready">
            <AppSkeleton v-for="n in 4" :key="`sk-${n}`" height="92px" radius="16px" />
          </template>
          <template v-else>
            <button
              v-for="role in roles"
              :key="role.id"
              type="button"
              class="ar-role"
              :class="{ active: selected?.id === role.id }"
              @click="selected = role"
            >
              <div class="ar-role__top">
                <span class="ar-role__name"><Shield :size="15" aria-hidden="true" />{{ role.name }}</span>
                <span v-if="!role.editable" class="ar-sys">系统角色</span>
              </div>
              <div class="ar-role__desc">{{ role.description }}</div>
              <div class="ar-role__meta"><Users :size="13" aria-hidden="true" />{{ (role.permissions || []).length }} 项权限</div>
            </button>
            <p v-if="roles.length === 0" class="ar-empty">暂无角色。</p>
          </template>
        </div>

        <div v-if="selected" class="ar-detail">
          <div class="ar-detail__head">
            <div><strong>{{ selected.name }}</strong><span>{{ selected.description }}</span></div>
            <div v-if="selected.editable" class="ar-detail__ops">
              <button type="button" class="ar-edit" @click="notifyInfo('编辑角色', '通过后端 role:write 配置。')"><Edit2 :size="14" aria-hidden="true" />编辑</button>
              <button type="button" class="ar-del" @click="notifyInfo('删除角色', '通过后端操作。')"><Trash2 :size="14" aria-hidden="true" />删除</button>
            </div>
            <span v-else class="ar-sys">系统角色</span>
          </div>

          <div class="ar-detail__body">
            <div class="ar-section-title">权限配置</div>
            <div class="ar-perm-groups">
              <div v-for="g in permGroups" :key="g.group" class="ar-perm-group">
                <div class="ar-perm-group__label">{{ g.group }}</div>
                <div class="ar-perm-grid">
                  <div v-for="p in g.perms" :key="p.key" class="ar-perm" :class="{ on: has(p.key) }">
                    <component :is="has(p.key) ? Check : X" :size="15" aria-hidden="true" />
                    <span>{{ p.label }}</span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </PixelShell>
</template>

<script setup lang="ts">
import { Shield, Plus, Edit2, Trash2, Check, X, Users } from 'lucide-vue-next'
import { adminNavItems, adminShellNote } from '../../utils/pixelNav'

definePageMeta({ middleware: ['admin'] })

const { apiFetch } = useApiClient()
const { notifyInfo } = useAppFeedback()
const siteLogo = '/brand/pixel-islands-logo.svg'

const roles = ref<any[]>([])
const selected = ref<any>(null)
const ready = ref(false) // 首屏数据是否就绪（仅首次显示骨架）

const domainLabels: Record<string, string> = {
  site: '站点', model: '模型', payment: '支付', agent: '代理', risk: '风控', role: '权限',
  template: '模板', showcase: '案例', analytics: '数据', customer: '客户', invite: '邀请',
  commission: '返佣', user: '用户', order: '订单', task: '任务', connector: '连接器', config: '配置'
}
const actionLabels: Record<string, string> = { read: '查看', write: '管理', export: '导出', audit: '审计' }

function permLabel(key: string) {
  const [dom, act] = String(key).split(':')
  return `${domainLabels[dom] || dom}${act ? ' · ' + (actionLabels[act] || act) : ''}`
}

// 由全部角色权限并集，按域前缀分组
const permGroups = computed(() => {
  const all = new Set<string>()
  roles.value.forEach((r) => (r.permissions || []).forEach((p: string) => all.add(p)))
  const byDomain = new Map<string, { key: string; label: string }[]>()
  Array.from(all).sort().forEach((key) => {
    const dom = key.split(':')[0]
    if (!byDomain.has(dom)) byDomain.set(dom, [])
    byDomain.get(dom)!.push({ key, label: permLabel(key) })
  })
  return Array.from(byDomain.entries()).map(([dom, perms]) => ({ group: domainLabels[dom] || dom, perms }))
})

function has(key: string) {
  return Array.isArray(selected.value?.permissions) && selected.value.permissions.includes(key)
}

onMounted(load)
async function load() {
  try {
    const response = await apiFetch<any>('/api/admin/roles')
    roles.value = response.data || []
    selected.value = roles.value[0] || null
  } finally {
    ready.value = true
  }
}
</script>

<style scoped>
.ar { min-width: 0; }
.ar-head { display: flex; align-items: flex-end; justify-content: space-between; gap: 16px; margin-bottom: 22px; }
.ar-head h1 { margin: 0 0 4px; color: var(--ds-heading); font-size: 22px; font-weight: 760; line-height: 1.1; }
.ar-head p { margin: 0; color: var(--ds-muted); font-size: 13px; }
.ar-cta { display: inline-flex; align-items: center; gap: 7px; min-height: 40px; padding: 0 16px; border: 0; border-radius: var(--ds-radius-control); background: var(--ds-primary); color: var(--ds-primary-text); font-size: 14px; font-weight: 760; cursor: pointer; transition: background var(--ds-motion-fast) var(--ds-ease); }
.ar-cta:hover { background: var(--ds-primary-hover); }

.ar-grid { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 2fr); gap: 18px; align-items: start; }
.ar-list { display: grid; gap: 10px; }
.ar-role { text-align: left; padding: 16px; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-card); background: var(--ds-surface); cursor: pointer; transition: border-color 160ms ease, background 160ms ease; }
.ar-role:hover { border-color: var(--ds-border-strong); }
.ar-role.active { border-color: color-mix(in srgb, var(--ds-accent) 50%, var(--ds-border)); background: var(--ds-accent-soft); }
.ar-role__top { display: flex; align-items: flex-start; justify-content: space-between; gap: 8px; margin-bottom: 8px; }
.ar-role__name { display: inline-flex; align-items: center; gap: 7px; color: var(--ds-heading); font-size: 14px; font-weight: 700; }
.ar-role.active .ar-role__name { color: var(--ds-accent-strong); }
.ar-sys { font-size: 10px; background: var(--ds-surface-2); color: var(--ds-muted); padding: 2px 8px; border-radius: 999px; flex: 0 0 auto; }
.ar-role__desc { color: var(--ds-muted); font-size: 12px; line-height: 1.5; margin-bottom: 8px; }
.ar-role__meta { display: inline-flex; align-items: center; gap: 5px; color: var(--ds-subtle); font-size: 12px; }
.ar-empty { color: var(--ds-muted); font-size: 13px; padding: 20px; }

.ar-detail { border: 1px solid var(--ds-border); border-radius: var(--ds-radius-card); background: var(--ds-surface); overflow: hidden; }
.ar-detail__head { display: flex; align-items: flex-start; justify-content: space-between; gap: 12px; padding: 16px 18px; border-bottom: 1px solid var(--ds-border); }
.ar-detail__head strong { display: block; color: var(--ds-heading); font-size: 15px; font-weight: 740; }
.ar-detail__head span { color: var(--ds-muted); font-size: 12px; margin-top: 3px; }
.ar-detail__ops { display: flex; gap: 8px; flex: 0 0 auto; }
.ar-edit { display: inline-flex; align-items: center; gap: 6px; min-height: 32px; padding: 0 12px; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control); background: var(--ds-surface); color: var(--ds-text); font-size: 13px; font-weight: 700; cursor: pointer; }
.ar-edit:hover { background: var(--ds-surface-2); }
.ar-del { display: inline-flex; align-items: center; gap: 6px; min-height: 32px; padding: 0 12px; border: 1px solid color-mix(in srgb, var(--ds-danger) 30%, var(--ds-border)); border-radius: var(--ds-radius-control); background: var(--ds-surface); color: var(--ds-danger); font-size: 13px; font-weight: 700; cursor: pointer; }
.ar-detail__body { padding: 18px; }
.ar-section-title { color: var(--ds-heading); font-size: 14px; font-weight: 700; margin-bottom: 16px; }
.ar-perm-groups { display: grid; gap: 18px; }
.ar-perm-group__label { color: var(--ds-muted); font-size: 12px; font-weight: 760; letter-spacing: .04em; margin-bottom: 10px; }
.ar-perm-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 8px; }
.ar-perm { display: flex; align-items: center; gap: 9px; padding: 9px 12px; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control); background: var(--ds-surface-2); color: var(--ds-muted); font-size: 13px; }
.ar-perm svg { flex: 0 0 auto; color: var(--ds-subtle); }
.ar-perm.on { border-color: color-mix(in srgb, var(--ds-success) 28%, var(--ds-border)); background: var(--ds-success-soft); color: var(--ds-text); }
.ar-perm.on svg { color: var(--ds-success); }

@media (max-width: 1100px) { .ar-grid { grid-template-columns: 1fr; } .ar-perm-grid { grid-template-columns: 1fr; } }
</style>

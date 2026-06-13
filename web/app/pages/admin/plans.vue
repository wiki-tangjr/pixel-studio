<template>
  <PixelShell
    :logo="siteLogo"
    :nav-items="adminNavItems"
    :note="adminShellNote"
    brand-to="/admin"
    subtitle="套餐配置"
    title="像素群岛"
    variant="admin"
  >
    <div class="ap">
      <div class="ap-head">
        <div>
          <h1>套餐配置</h1>
          <p>管理订阅套餐和积分包定价</p>
        </div>
        <button class="ap-cta" type="button" @click="showModal = true"><Plus :size="16" aria-hidden="true" />新增套餐</button>
      </div>

      <div class="ap-stats">
        <div class="ap-stat"><div class="ap-stat__label">积分包档位</div><div class="ap-stat__value">{{ plans.length }}</div><div class="ap-stat__sub">来自支付配置</div></div>
        <div class="ap-stat"><div class="ap-stat__label">订阅套餐</div><div class="ap-stat__value">{{ tiers.length }}</div><div class="ap-stat__sub">示例版式预览</div></div>
        <div class="ap-stat"><div class="ap-stat__label">单位名称</div><div class="ap-stat__value">{{ unitName }}</div><div class="ap-stat__sub">计费单位</div></div>
      </div>

      <!-- 首屏加载骨架：订阅档位 -->
      <div v-if="!ready" class="ap-tiers">
        <AppSkeleton v-for="n in 3" :key="`sk-tier-${n}`" height="320px" radius="16px" />
      </div>

      <!-- Subscription tiers -->
      <div v-if="ready" class="ap-section-head">
        <strong>订阅套餐</strong>
        <span class="ap-preview-tag">示例预览</span>
        <p>以下为版式示例，实际订阅档位在『运营设置』或后端配置后生效。</p>
      </div>
      <div v-if="ready" class="ap-tiers">
        <div v-for="t in tiers" :key="t.id" class="ap-tier" :class="{ off: !t.enabled }">
          <div class="ap-tier__top">
            <div class="ap-tier__name">
              <span class="ap-tier__icon"><Package :size="16" aria-hidden="true" /></span>
              <div><strong>{{ t.name }}</strong><span v-if="t.tag" class="ap-tag">{{ t.tag }}</span></div>
            </div>
            <!-- 开关不做假切换：本页为预览，启停状态在运营设置/后端持久化（2026-06 审查整改） -->
            <button type="button" class="ap-toggle" :aria-label="(t.enabled ? '停用' : '启用') + ' ' + t.name" @click="notifyInfo('套餐启停', '当前为预览：启停状态请在『运营设置』或后端配置，保存后此处同步。')">
              <component :is="t.enabled ? ToggleRight : ToggleLeft" :size="24" :class="t.enabled ? 'on' : ''" aria-hidden="true" />
            </button>
          </div>
          <div class="ap-tier__price">¥{{ t.price }}<small>/月</small></div>
          <div class="ap-tier__credits">{{ t.credits.toLocaleString() }} {{ unitName }}/月</div>
          <ul>
            <li v-for="f in t.features" :key="f"><Check :size="14" aria-hidden="true" />{{ f }}</li>
          </ul>
          <div class="ap-tier__ops">
            <button type="button" class="ap-edit" @click="notifyInfo('套餐编辑', '订阅档位通过运营设置 / 后端配置管理。')"><Edit2 :size="14" aria-hidden="true" />编辑</button>
            <button type="button" class="ap-del" :aria-label="'删除 ' + t.name" @click="notifyInfo('套餐删除', '请在运营设置 / 后端操作。')"><Trash2 :size="15" aria-hidden="true" /></button>
          </div>
        </div>
      </div>

      <!-- Credit packs (real) -->
      <div class="ap-card">
        <div class="ap-card__head">
          <strong>积分充值包</strong>
          <NuxtLink to="/admin/operations" class="ap-link"><Plus :size="14" aria-hidden="true" />在运营设置配置</NuxtLink>
        </div>
        <table class="ap-table">
          <thead>
            <tr><th>积分数量</th><th class="r">售价</th><th class="r">单价</th><th class="r">名称</th></tr>
          </thead>
          <tbody>
            <!-- 首屏加载骨架行 -->
            <template v-if="!ready">
              <tr v-for="n in 4" :key="`sk-pack-${n}`">
                <td colspan="4"><AppSkeleton height="20px" radius="8px" /></td>
              </tr>
            </template>
            <template v-else>
              <tr v-for="(p, i) in plans" :key="i">
                <td><strong>{{ Number(p.credits).toLocaleString() }} {{ unitName }}</strong></td>
                <td class="r ap-strong">¥{{ p.amount }}</td>
                <td class="r ap-muted">¥{{ unitPrice(p) }}/{{ unitName }}</td>
                <td class="r ap-muted">{{ p.label || '—' }}</td>
              </tr>
              <tr v-if="plans.length === 0"><td colspan="4" class="ap-empty">暂无积分包，请在运营设置配置。</td></tr>
            </template>
          </tbody>
        </table>
      </div>
    </div>

    <!-- New plan modal (Figma) -->
    <Teleport to="body">
      <div v-if="showModal" class="ap-mask" role="dialog" aria-modal="true" aria-label="新增套餐" @click.self="showModal = false">
        <div class="ap-modal">
          <h3>新增套餐</h3>
          <div class="ap-mform">
            <div class="ap-mrow">
              <label><span>套餐名称</span><input v-model="draft.name" placeholder="如：旗舰版" /></label>
              <label><span>月价格</span><input v-model="draft.price" type="number" placeholder="499" /></label>
            </div>
            <label><span>每月积分</span><input v-model="draft.credits" type="number" placeholder="5000" /></label>
            <label><span>套餐权益（每行一条）</span><textarea v-model="draft.features" rows="4" placeholder="全部模型&#10;高清生成&#10;商业授权"></textarea></label>
          </div>
          <div class="ap-mfoot">
            <button type="button" class="ap-mghost" @click="showModal = false">取消</button>
            <button type="button" class="ap-mcreate" @click="createPlan">创建套餐</button>
          </div>
        </div>
      </div>
    </Teleport>
  </PixelShell>
</template>

<script setup lang="ts">
import { Plus, Edit2, Trash2, ToggleRight, ToggleLeft, Package, Check } from 'lucide-vue-next'
import { adminNavItems, adminShellNote } from '../../utils/pixelNav'

definePageMeta({ middleware: ['admin'] })

const { apiFetch } = useApiClient()
const { notifyInfo } = useAppFeedback()
const siteLogo = '/brand/pixel-islands-logo.svg'

const plans = ref<any[]>([])
const billing = ref<any>({})
const loading = ref(false)
const ready = ref(false) // 首屏数据是否就绪（仅首次显示骨架）
const showModal = ref(false)
const draft = reactive({ name: '', price: '', credits: '', features: '' })

function onKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape' && showModal.value) showModal.value = false
}
onMounted(() => window.addEventListener('keydown', onKeydown))
onBeforeUnmount(() => window.removeEventListener('keydown', onKeydown))

const tiers = reactive([
  { id: 'starter', name: '入门版', price: 99, credits: 500, enabled: true, tag: '', features: ['基础模型', '标清生成', '个人授权', '邮件支持'] },
  { id: 'pro', name: '专业版', price: 299, credits: 2000, enabled: true, tag: '热门', features: ['全部模型', '高清生成', '商业授权', '优先支持', 'API 接入'] },
  { id: 'enterprise', name: '企业版', price: 999, credits: 10000, enabled: true, tag: '高级', features: ['专属模型', '超高清生成', '商业授权', '专属客服', '私有部署'] }
])
const unitName = computed(() => billing.value.credit_unit_name || '积分')

function unitPrice(p: any) {
  const c = Number(p.credits) || 0
  return c ? (Number(p.amount) / c).toFixed(2) : '—'
}
function createPlan() {
  notifyInfo('套餐配置', '当前为预览：订阅套餐请在『运营设置』或后端配置后生效。')
  showModal.value = false
}

onMounted(load)
async function load() {
  loading.value = true
  try {
    const [plansRes, configRes] = await Promise.all([
      apiFetch<any>('/api/payment/plans'),
      apiFetch<any>('/api/public/config')
    ])
    plans.value = plansRes.data?.plans || []
    billing.value = configRes.data?.operations_settings?.billing || {}
  } finally {
    loading.value = false
    ready.value = true
  }
}
</script>

<style scoped>
.ap { min-width: 0; }
.ap-head { display: flex; align-items: flex-end; justify-content: space-between; gap: 16px; margin-bottom: 22px; }
.ap-head h1 { margin: 0 0 4px; color: var(--ds-heading); font-size: 22px; font-weight: 760; line-height: 1.1; }
.ap-head p { margin: 0; color: var(--ds-muted); font-size: 13px; }
.ap-cta { display: inline-flex; align-items: center; gap: 7px; min-height: 40px; padding: 0 16px; border: 0; border-radius: var(--ds-radius-control); background: var(--ds-primary); color: var(--ds-primary-text); font-size: 14px; font-weight: 760; cursor: pointer; transition: background var(--ds-motion-fast) var(--ds-ease); }
.ap-cta:hover { background: var(--ds-primary-hover); }

.ap-stats { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 14px; margin-bottom: 18px; }
.ap-stat { border: 1px solid var(--ds-border); border-radius: var(--ds-radius-card); background: var(--ds-surface); padding: 16px 18px; }
.ap-stat__label { color: var(--ds-muted); font-size: 12px; margin-bottom: 6px; }
.ap-stat__value { color: var(--ds-heading); font-size: 22px; font-weight: 800; font-variant-numeric: tabular-nums; }
.ap-stat__sub { color: var(--ds-subtle); font-size: 12px; margin-top: 3px; }

.ap-section-head { display: flex; flex-wrap: wrap; align-items: center; gap: 8px 10px; margin-bottom: 12px; }
.ap-section-head strong { color: var(--ds-heading); font-size: 15px; font-weight: 740; }
.ap-preview-tag { font-size: 11px; font-weight: 700; padding: 2px 9px; border-radius: 999px; background: var(--ds-accent-soft); color: var(--ds-accent-strong); }
.ap-section-head p { flex-basis: 100%; margin: 0; color: var(--ds-muted); font-size: 12px; line-height: 1.5; }
.ap-tiers { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 16px; margin-bottom: 18px; }
.ap-tier { border: 1px solid var(--ds-border); border-radius: var(--ds-radius-card); background: var(--ds-surface); padding: 18px; transition: opacity 160ms ease; }
.ap-tier.off { opacity: 0.6; }
.ap-tier__top { display: flex; align-items: flex-start; justify-content: space-between; margin-bottom: 14px; }
.ap-tier__name { display: flex; align-items: center; gap: 9px; }
.ap-tier__icon { display: inline-flex; align-items: center; justify-content: center; width: 32px; height: 32px; border-radius: 9px; background: var(--ds-surface-2); color: var(--ds-muted); }
.ap-tier__name strong { display: block; color: var(--ds-heading); font-size: 14px; font-weight: 700; }
.ap-tag { display: inline-block; margin-top: 2px; font-size: 10px; background: var(--ds-accent-soft); color: var(--ds-accent-strong); padding: 1px 7px; border-radius: 999px; }
.ap-toggle { border: 0; background: transparent; cursor: pointer; color: var(--ds-muted); }
.ap-toggle .on { color: var(--ds-success); }
.ap-tier__price { color: var(--ds-heading); font-size: 24px; font-weight: 800; font-variant-numeric: tabular-nums; }
.ap-tier__price small { font-size: 13px; font-weight: 500; color: var(--ds-muted); }
.ap-tier__credits { color: var(--ds-accent-strong); font-size: 13px; font-weight: 600; margin: 2px 0 14px; }
.ap-tier ul { display: grid; gap: 8px; margin-bottom: 14px; }
.ap-tier li { display: flex; align-items: center; gap: 7px; color: var(--ds-text); font-size: 13px; }
.ap-tier li svg { color: var(--ds-success); flex: 0 0 auto; }
.ap-tier__ops { display: flex; gap: 8px; padding-top: 14px; border-top: 1px solid var(--ds-border); }
.ap-edit { flex: 1; display: inline-flex; align-items: center; justify-content: center; gap: 6px; min-height: 36px; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control); background: var(--ds-surface); color: var(--ds-text); font-size: 13px; font-weight: 700; cursor: pointer; }
.ap-edit:hover { background: var(--ds-surface-2); }
.ap-del { width: 36px; display: inline-flex; align-items: center; justify-content: center; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control); background: var(--ds-surface); color: var(--ds-muted); cursor: pointer; }
.ap-del:hover { color: var(--ds-danger); border-color: color-mix(in srgb, var(--ds-danger) 30%, var(--ds-border)); }

.ap-card { border: 1px solid var(--ds-border); border-radius: var(--ds-radius-card); background: var(--ds-surface); padding: 18px; }
.ap-card__head { display: flex; align-items: center; justify-content: space-between; margin-bottom: 12px; }
.ap-card__head strong { color: var(--ds-heading); font-size: 15px; font-weight: 740; }
.ap-link { display: inline-flex; align-items: center; gap: 4px; color: var(--ds-accent); font-size: 13px; font-weight: 700; text-decoration: none; }
.ap-link:hover { text-decoration: underline; }
.ap-table { width: 100%; border-collapse: collapse; }
.ap-table th { padding: 0 8px 11px; text-align: left; color: var(--ds-muted); font-size: 12px; font-weight: 760; border-bottom: 1px solid var(--ds-border); }
.ap-table th.r, .ap-table td.r { text-align: right; }
.ap-table td.r { font-variant-numeric: tabular-nums; }
.ap-table tbody tr { transition: background var(--ds-motion-fast) var(--ds-ease); }
.ap-table tbody tr:hover { background: var(--ds-bg-soft); }
.ap-table td { padding: 12px 8px; font-size: 13px; color: var(--ds-text); border-bottom: 1px solid var(--ds-border); }
.ap-table tbody tr:last-child td { border-bottom: 0; }
.ap-table strong { color: var(--ds-heading); font-weight: 700; }
.ap-strong { color: var(--ds-heading); font-weight: 700; }
.ap-muted { color: var(--ds-muted); }
.ap-empty { text-align: center; color: var(--ds-muted); padding: 28px; }

.ap-mask { position: fixed; inset: 0; background: rgba(0,0,0,.5); display: flex; align-items: center; justify-content: center; z-index: 200; padding: 16px; }
.ap-modal { width: 100%; max-width: 520px; max-height: calc(100vh - 32px); overflow-y: auto; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-card); background: var(--ds-surface); padding: 24px; box-shadow: var(--ds-shadow-xl); }
.ap-modal h3 { margin: 0 0 18px; color: var(--ds-heading); font-size: 16px; font-weight: 760; }
.ap-mform { display: grid; gap: 14px; }
.ap-mrow { display: grid; grid-template-columns: 1fr 1fr; gap: 14px; }
.ap-mform label { display: grid; gap: 6px; }
.ap-mform span { color: var(--ds-heading); font-size: 13px; font-weight: 600; }
.ap-mform input, .ap-mform textarea { width: 100%; min-height: 42px; padding: 0 12px; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control); background: var(--ds-bg-soft); color: var(--ds-heading); font: inherit; font-weight: 600; outline: 0; }
.ap-mform textarea { min-height: 96px; padding: 10px 12px; line-height: 1.6; resize: vertical; }
.ap-mform input:focus, .ap-mform textarea:focus { border-color: color-mix(in srgb, var(--ds-accent) 46%, var(--ds-border)); box-shadow: 0 0 0 4px color-mix(in srgb, var(--ds-accent) 10%, transparent); }
.ap-mfoot { display: flex; justify-content: flex-end; gap: 12px; margin-top: 22px; }
.ap-mghost { min-height: 40px; padding: 0 16px; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control); background: var(--ds-surface); color: var(--ds-text); font-size: 13px; font-weight: 700; cursor: pointer; }
.ap-mcreate { min-height: 40px; padding: 0 18px; border: 0; border-radius: var(--ds-radius-control); background: var(--ds-primary); color: var(--ds-primary-text); font-size: 13px; font-weight: 760; cursor: pointer; transition: background var(--ds-motion-fast) var(--ds-ease); }
.ap-mcreate:hover { background: var(--ds-primary-hover); }

@media (max-width: 1100px) { .ap-stats, .ap-tiers { grid-template-columns: 1fr; } .ap-mrow { grid-template-columns: 1fr; } }
</style>

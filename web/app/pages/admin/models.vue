<template>
  <PixelShell
    :logo="siteLogo"
    :nav-items="adminNavItems"
    :note="adminShellNote"
    brand-to="/admin"
    subtitle="模型节点"
    title="像素群岛"
    variant="admin"
  >
    <div class="am">
      <div class="am-head">
        <div>
          <h1>模型配置</h1>
          <p>管理 AI 生图模型节点与路由参数</p>
        </div>
        <NuxtLink to="/admin/model-routing" class="am-cta"><Plus :size="16" aria-hidden="true" />模型路由</NuxtLink>
      </div>

      <div class="am-stats">
        <div class="am-stat"><div class="am-stat__label">模型节点</div><div class="am-stat__value">{{ models.length }}</div><div class="am-stat__sub">{{ enabledCount }} 个启用</div></div>
        <div class="am-stat"><div class="am-stat__label">供应商</div><div class="am-stat__value">{{ providerCount }}</div><div class="am-stat__sub">接入类型</div></div>
        <div class="am-stat"><div class="am-stat__label">能力覆盖</div><div class="am-stat__value">{{ capabilityCount }}</div><div class="am-stat__sub">生成能力</div></div>
        <div class="am-stat"><div class="am-stat__label">总权重</div><div class="am-stat__value">{{ totalWeight }}</div><div class="am-stat__sub">加权调度</div></div>
      </div>

      <!-- 首屏加载骨架 -->
      <div v-if="!ready" class="am-grid">
        <AppSkeleton v-for="n in 4" :key="`sk-${n}`" height="220px" radius="16px" />
      </div>

      <div v-if="ready" class="am-grid">
        <div v-for="m in models" :key="m.id" class="am-card" :class="{ off: !m.enabled }">
          <div class="am-card__top">
            <div class="am-card__name">
              <span class="am-icon"><Cpu :size="17" aria-hidden="true" /></span>
              <div>
                <strong>{{ m.name }}</strong>
                <span class="am-cap">{{ capabilityLabel(m.capability) }}</span>
              </div>
            </div>
            <button type="button" class="am-toggle" :aria-label="(m.enabled ? '停用' : '启用') + ' ' + m.name" @click="notifyInfo('模型开关', '模型启用 / 权重通过模型路由或后端配置。')">
              <component :is="m.enabled ? ToggleRight : ToggleLeft" :size="24" :class="m.enabled ? 'on' : ''" aria-hidden="true" />
            </button>
          </div>

          <div class="am-meta">
            <div><span>接入类型</span><b>{{ m.backend_type || '—' }}</b></div>
            <div><span>模型代号</span><b class="am-mono">{{ m.model_code || '—' }}</b></div>
            <div><span>调度权重</span><b>{{ m.weight ?? '—' }}</b></div>
            <div><span>超时 / 重试</span><b>{{ m.timeout_seconds || '—' }}s / {{ m.retry_count ?? 0 }}</b></div>
          </div>

          <div class="am-tags">
            <span v-if="m.supports_image" class="am-tag">图像</span>
            <span v-if="m.supports_text" class="am-tag">文本</span>
            <span class="am-tag am-tag--state" :class="m.enabled ? 'on' : 'off'">{{ m.enabled ? '运行中' : '已停用' }}</span>
          </div>

          <div class="am-card__ops">
            <button type="button" class="am-edit" @click="notifyInfo('模型编辑', '节点参数通过模型路由 / 后端配置。')"><Settings :size="14" aria-hidden="true" />参数</button>
            <NuxtLink to="/admin/model-routing" class="am-edit am-edit--link"><Activity :size="14" aria-hidden="true" />路由</NuxtLink>
          </div>
        </div>
        <p v-if="models.length === 0" class="am-empty">暂无模型节点，请在模型路由 / 后端配置。</p>
      </div>
    </div>
  </PixelShell>
</template>

<script setup lang="ts">
import { Cpu, Plus, ToggleLeft, ToggleRight, Activity, Settings } from 'lucide-vue-next'
import { adminNavItems, adminShellNote } from '../../utils/pixelNav'

definePageMeta({ middleware: ['admin'] })

const { apiFetch } = useApiClient()
const { notifyInfo } = useAppFeedback()
const siteLogo = '/brand/pixel-islands-logo.svg'

const providers = ref<any[]>([])
const models = ref<any[]>([])
const ready = ref(false) // 首屏数据是否就绪（仅首次显示骨架）

const enabledCount = computed(() => models.value.filter((m) => m.enabled).length)
const providerCount = computed(() => new Set([...models.value, ...providers.value].map((m) => m.backend_type).filter(Boolean)).size)
const capabilityCount = computed(() => new Set(models.value.map((m) => m.capability).filter(Boolean)).size)
const totalWeight = computed(() => models.value.filter((m) => m.enabled).reduce((s, m) => s + (Number(m.weight) || 0), 0))

function capabilityLabel(v: string) {
  return ({ image_generate: '文生图', image_to_image: '图生图', image_edit: '图像修复', image_upscale: '高清放大', background_replace: '背景移除', video_generate: '视频生成', inpaint: '局部重绘', text_assist: '文本辅助' } as Record<string, string>)[v] || v || '通用'
}

onMounted(load)
async function load() {
  try {
    const [providersRes, modelsRes] = await Promise.all([
      apiFetch<any>('/api/admin/providers'),
      apiFetch<any>('/api/admin/models')
    ])
    providers.value = providersRes.data?.items || providersRes.data || []
    models.value = modelsRes.data?.items || modelsRes.data || []
  } finally {
    ready.value = true
  }
}
</script>

<style scoped>
.am { min-width: 0; }
.am-head { display: flex; align-items: flex-end; justify-content: space-between; gap: 16px; margin-bottom: 22px; }
.am-head h1 { margin: 0 0 4px; color: var(--ds-heading); font-size: 22px; font-weight: 760; line-height: 1.1; }
.am-head p { margin: 0; color: var(--ds-muted); font-size: 13px; }
.am-cta { display: inline-flex; align-items: center; gap: 7px; min-height: 40px; padding: 0 16px; border: 0; border-radius: var(--ds-radius-control); background: var(--ds-primary); color: var(--ds-primary-text); font-size: 14px; font-weight: 760; text-decoration: none; transition: background var(--ds-motion-fast) var(--ds-ease); }
.am-cta:hover { background: var(--ds-primary-hover); }

.am-stats { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 14px; margin-bottom: 18px; }
.am-stat { border: 1px solid var(--ds-border); border-radius: var(--ds-radius-card); background: var(--ds-surface); padding: 16px 18px; }
.am-stat__label { color: var(--ds-muted); font-size: 12px; margin-bottom: 6px; }
.am-stat__value { color: var(--ds-heading); font-size: 22px; font-weight: 800; font-variant-numeric: tabular-nums; }
.am-stat__sub { color: var(--ds-subtle); font-size: 12px; margin-top: 3px; }

.am-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 16px; }
.am-card { border: 1px solid var(--ds-border); border-radius: var(--ds-radius-card); background: var(--ds-surface); padding: 18px; transition: opacity 160ms ease; }
.am-card.off { opacity: 0.62; }
.am-card__top { display: flex; align-items: flex-start; justify-content: space-between; margin-bottom: 16px; }
.am-card__name { display: flex; align-items: center; gap: 10px; }
.am-icon { display: inline-flex; align-items: center; justify-content: center; width: 36px; height: 36px; border-radius: 10px; background: var(--ds-accent-soft); color: var(--ds-accent); flex: 0 0 auto; }
.am-card__name strong { display: block; color: var(--ds-heading); font-size: 14px; font-weight: 700; }
.am-cap { color: var(--ds-muted); font-size: 12px; }
.am-toggle { border: 0; background: transparent; cursor: pointer; color: var(--ds-muted); }
.am-toggle .on { color: var(--ds-success); }
.am-meta { display: grid; grid-template-columns: 1fr 1fr; gap: 12px 16px; margin-bottom: 14px; }
.am-meta > div { display: grid; gap: 3px; }
.am-meta span { color: var(--ds-muted); font-size: 12px; }
.am-meta b { color: var(--ds-heading); font-size: 13px; font-weight: 700; }
.am-mono { font-family: ui-monospace, SFMono-Regular, Menlo, monospace; font-size: 12px; }
.am-tags { display: flex; gap: 6px; flex-wrap: wrap; margin-bottom: 14px; }
.am-tag { font-size: 11px; padding: 3px 9px; border-radius: 999px; background: var(--ds-surface-2); color: var(--ds-muted); font-weight: 600; }
.am-tag--state.on { background: var(--ds-success-soft); color: var(--ds-success); }
.am-tag--state.off { background: var(--ds-surface-2); color: var(--ds-muted); }
.am-card__ops { display: flex; gap: 8px; padding-top: 14px; border-top: 1px solid var(--ds-border); }
.am-edit { flex: 1; display: inline-flex; align-items: center; justify-content: center; gap: 6px; min-height: 36px; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control); background: var(--ds-surface); color: var(--ds-text); font-size: 13px; font-weight: 700; cursor: pointer; text-decoration: none; }
.am-edit:hover { background: var(--ds-surface-2); }
.am-empty { grid-column: 1 / -1; text-align: center; color: var(--ds-muted); padding: 36px; }

@media (max-width: 1000px) { .am-stats { grid-template-columns: repeat(2, minmax(0, 1fr)); } .am-grid { grid-template-columns: 1fr; } }
</style>

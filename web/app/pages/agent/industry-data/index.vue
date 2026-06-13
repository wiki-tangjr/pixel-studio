<template>
  <PixelShell
    :logo="siteLogo"
    :nav-items="agentNavItems"
    :note="agentShellNote"
    subtitle="行业数据"
    title="像素群岛"
    variant="agent"
  >
    <section class="px-page-head">
      <div>
        <h1>代理商行业场景数据</h1>
        <p>代理商只查看自己权限范围内的行业客户、任务趋势和场景偏好，敏感图片权限由总后台控制。</p>
      </div>
      <div class="px-actions">
        <NuxtLink class="px-btn-ghost" to="/agent">代理商首页</NuxtLink>
        <NuxtLink class="px-btn-ghost" to="/industry-selection">行业入口</NuxtLink>
        <button class="px-btn-secondary" @click="load">刷新</button>
      </div>
    </section>

    <section class="px-dark-card policy-banner">
      <div>
        <p class="px-eyebrow">PERMISSION</p>
        <h2>{{ policy.allow_agent_view_customer_images ? '允许查看客户图片' : '客户图片已隐藏' }}</h2>
        <p>代理商可见数据范围由总后台统一控制，包括客户图片、提示词、导出能力和白标权限。</p>
      </div>
      <div class="policy-grid">
        <span>自定义域名：{{ policy.custom_domain_enabled ? '开启' : '关闭' }}</span>
        <span>白标：{{ policy.whitelabel_enabled ? '开启' : '关闭' }}</span>
        <span>客户图片：{{ policy.allow_agent_view_customer_images ? '可见' : '隐藏' }}</span>
        <span>客户提示词：{{ policy.allow_agent_view_customer_prompts ? '可见' : '隐藏' }}</span>
      </div>
    </section>

    <section class="scene-grid">
      <article v-for="scene in sceneRows" :key="scene.code" class="scene-card">
        <img :src="scene.heroImage" :alt="scene.label" />
        <div>
          <p class="px-eyebrow">{{ scene.short }}</p>
          <h2>{{ scene.label }}</h2>
          <!-- 分行业统计接口尚未提供，不展示推算的假数字（2026-06 审查整改） -->
          <div class="data-row">
            <span>分行业统计上线后展示客户 / 任务 / 转化数据</span>
          </div>
        </div>
      </article>
    </section>

    <section class="px-card">
      <div class="px-section-head">
        <div>
          <p class="px-eyebrow">CUSTOMERS</p>
          <h2>名下客户</h2>
        </div>
        <span class="px-muted">仅展示代理商权限范围内的客户概览。</span>
      </div>
      <article v-for="customer in customers" :key="customer.id" class="customer-row">
        <strong>{{ customer.nickname || '未命名客户' }}</strong>
        <span>充值 ¥{{ formatNum(customer.recharge_amount) }}</span>
        <span>任务 {{ formatNum(customer.task_count) }}</span>
        <span>最近活跃 {{ formatTime(customer.last_active_at) }}</span>
      </article>
      <p v-if="customers.length === 0" class="px-muted">暂无名下客户。</p>
    </section>
  </PixelShell>
</template>

<script setup lang="ts">
import { agentNavItems, agentShellNote } from '../../../utils/pixelNav'
import { studioScenes } from '../../../utils/studioCatalog'

definePageMeta({ middleware: ['auth'] })

const { apiFetch } = useApiClient()
const siteLogo = '/brand/pixel-islands-logo.svg'
const policy = ref<any>({})
const customers = ref<any[]>([])

/* 分行业的客户/任务/转化数据后端尚未提供，不再用 index 推算假数字（2026-06 审查整改） */
const sceneRows = computed(() => studioScenes.map((scene) => ({ ...scene })))

onMounted(load)

async function load() {
  const response = await apiFetch<any>('/api/agent/overview')
  policy.value = response.data?.policy || {}
  customers.value = response.data?.customers || []
}

function formatTime(value: string) {
  if (!value) return '-'
  return new Date(value).toLocaleString('zh-CN')
}

function formatNum(value: number | string) {
  return (Number(value) || 0).toLocaleString('zh-CN', { maximumFractionDigits: 0 })
}
</script>

<style scoped>
/* 页头与新版代理页统一：22px 标题、无大卡片底（覆盖全局 px-page-head 旧样式） */
section.px-page-head {
  min-height: auto !important;
  margin: 0 !important;
  padding: 0 !important;
  border: 0 !important;
  border-radius: 0 !important;
  background: transparent !important;
  box-shadow: none !important;
}
section.px-page-head h1 {
  margin: 0 0 4px !important;
  font-size: 22px !important;
  font-weight: 760 !important;
  line-height: 1.1 !important;
  letter-spacing: 0 !important;
}

/* 金色实底次级按钮 → 边框态（金色仅作点缀） */
.px-btn-secondary {
  border: 1px solid var(--ds-border) !important;
  background: transparent !important;
  color: var(--ds-text) !important;
}
.px-btn-secondary:hover {
  border-color: var(--ds-border-strong) !important;
  background: var(--ds-surface-2) !important;
}

.policy-banner {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(360px, 0.8fr);
  gap: 20px;
}

.policy-banner h2 {
  font-size: 22px;
  font-weight: 760;
}

.policy-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 10px;
  align-content: center;
}

.policy-grid span {
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  background: var(--ds-surface-2);
  color: var(--ds-text);
  padding: 12px 14px;
  font-weight: 720;
}

.scene-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 18px;
}

.scene-card {
  overflow: hidden;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  background: var(--ds-surface);
  box-shadow: var(--ds-shadow);
  transition: transform var(--ds-motion) var(--ds-ease), box-shadow var(--ds-motion) var(--ds-ease);
}

.scene-card:hover {
  transform: translateY(-2px);
  box-shadow: var(--ds-shadow-lg);
}

.scene-card img {
  width: 100%;
  height: 220px;
  object-fit: cover;
  transition: transform var(--ds-motion) var(--ds-ease);
}

.scene-card:hover img {
  transform: scale(1.03);
}

.scene-card div {
  padding: 22px;
}

.scene-card h2 {
  margin: 8px 0 0;
  color: var(--ds-heading);
  font-size: 24px;
}

.data-row {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.data-row span {
  border-radius: var(--ds-radius-control);
  background: var(--ds-surface-2);
  color: var(--ds-heading);
  padding: 8px 10px;
  font-weight: 760;
  font-variant-numeric: tabular-nums;
}

.customer-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 140px 120px 220px;
  gap: 14px;
  align-items: center;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  background: var(--ds-surface-2);
  padding: 14px;
  margin-top: 10px;
}

.customer-row strong {
  color: var(--ds-heading);
}

.customer-row span {
  color: var(--ds-muted);
  font-weight: 720;
  font-variant-numeric: tabular-nums;
}

@media (max-width: 1100px) {
  .policy-banner,
  .scene-grid,
  .customer-row {
    grid-template-columns: 1fr;
  }
}
</style>

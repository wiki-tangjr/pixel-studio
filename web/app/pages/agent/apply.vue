<template>
  <PixelShell
    :logo="siteLogo"
    :nav-items="userNavItems"
    :note="userShellNote"
    subtitle="代理申请"
    title="像素群岛"
    variant="user"
  >
    <section class="px-page-head">
      <div>
        <h1>申请成为行业视觉代理商</h1>
        <p>适合影楼、设计公司、营销机构、电商服务商和本地渠道团队。申请后由总后台审核，再开放白标、域名和零售价权限。</p>
      </div>
      <div class="px-actions">
        <NuxtLink class="px-btn-ghost" to="/workspace">返回工作台</NuxtLink>
        <NuxtLink class="px-btn-secondary" to="/agent">已有代理身份</NuxtLink>
      </div>
    </section>

    <section class="apply-grid">
      <article class="px-dark-card apply-hero">
        <p class="px-eyebrow">CHANNEL GROWTH</p>
        <h2>把平台能力变成你的私域视觉服务</h2>
        <p>代理商可以使用平台提供的二级域名或自定义域名，按总后台策略开启白标、定价、客户管理和返佣结算。</p>
        <div class="px-chip-row">
          <span class="px-chip light">自定义域名</span>
          <span class="px-chip light">白标品牌</span>
          <span class="px-chip light">客户管理</span>
          <span class="px-chip light">二级返佣</span>
        </div>
      </article>

      <article class="px-card">
        <div class="px-section-head">
          <div>
            <p class="px-eyebrow">APPLICATION FORM</p>
            <h2>申请资料</h2>
          </div>
          <button class="px-btn" :disabled="submitting" @click="submitApply">
            {{ submitting ? '提交中' : '提交申请' }}
          </button>
        </div>
        <div class="px-form-stack">
          <label class="px-label">
            代理品牌名
            <input v-model="form.brand_name" class="px-field" placeholder="例如：杭州影像营销中心" />
          </label>
          <label class="px-label">
            所在行业
            <select v-model="form.industry" class="px-select">
              <option value="photo_studio">摄影影楼 / 修图机构</option>
              <option value="ecommerce">电商 / 品牌零售</option>
              <option value="interior_design">装修 / 室内设计 / 软装</option>
              <option value="graphic_design">广告设计 / 品牌营销</option>
              <option value="property_hotel">房产 / 民宿 / 酒店营销</option>
              <option value="fashion_beauty">服装鞋包美妆</option>
            </select>
          </label>
          <label class="px-label">
            联系方式
            <input v-model="form.contact" class="px-field" placeholder="手机号 / 微信 / 邮箱" />
          </label>
          <label class="px-label">
            计划服务的客户类型
            <textarea v-model="form.plan" class="px-textarea" placeholder="例如：服务本地影楼和婚庆公司，提供样片生成与旧照修复。"></textarea>
          </label>
          <p class="px-muted">{{ statusText }}</p>
        </div>
      </article>
    </section>

    <section class="px-grid-3">
      <article v-for="item in benefits" :key="item.title" class="px-card benefit-card">
        <p class="px-eyebrow">{{ item.eyebrow }}</p>
        <h2>{{ item.title }}</h2>
        <p>{{ item.copy }}</p>
      </article>
    </section>
  </PixelShell>
</template>

<script setup lang="ts">
import { userNavItems, userShellNote } from '../../utils/pixelNav'

definePageMeta({
  middleware: ['auth']
})

const siteLogo = '/brand/pixel-islands-logo.svg'
const { apiFetch } = useApiClient()
const { notifySuccess, notifyWarning } = useAppFeedback()
const statusText = ref('提交后进入人工审核，审核通过后会开通代理商控制台。')
const submitting = ref(false)
const applications = ref<any[]>([])

const form = reactive({
  brand_name: '',
  industry: 'photo_studio',
  contact: '',
  plan: ''
})

const benefits = [
  {
    eyebrow: 'BRAND',
    title: '独立品牌体验',
    copy: '支持二级域名、自定义域名和白标隐藏主品牌，适合做自己的行业工具站。'
  },
  {
    eyebrow: 'PRICING',
    title: '零售价可控',
    copy: '总后台允许后，代理商可以配置自己的客户零售价和套餐策略。'
  },
  {
    eyebrow: 'GROWTH',
    title: '客户与返佣',
    copy: '代理可查看授权范围内的客户、订单和行业转化，配合一级、二级返佣增长。'
  }
]

onMounted(loadApplications)

async function loadApplications() {
  const response = await apiFetch<any>('/api/agent/applications')
  applications.value = Array.isArray(response.data) ? response.data : []
  const latest = applications.value[0]
  if (latest) {
    statusText.value = `最近申请：${applicationStatusLabel(latest.status)}`
  }
}

async function submitApply() {
  if (!form.brand_name.trim() || !form.contact.trim()) {
    notifyWarning('请填写品牌名和联系方式')
    return
  }
  submitting.value = true
  try {
    const response = await apiFetch<any>('/api/agent/applications', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: form
    })
    applications.value = [response.data, ...applications.value].filter(Boolean)
    statusText.value = `申请已提交：${applicationStatusLabel(response.data?.status)}`
    notifySuccess('申请已提交', '总后台可在代理管理中审核。')
  } finally {
    submitting.value = false
  }
}

function applicationStatusLabel(value: string) {
  return ({ pending: '待审核', approved: '已通过', rejected: '已驳回' } as Record<string, string>)[value] || '待审核'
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

.apply-grid {
  display: grid;
  grid-template-columns: minmax(0, 0.95fr) minmax(0, 1.05fr);
  gap: 18px;
}

.apply-hero {
  min-height: 420px;
  display: grid;
  align-content: center;
}

.apply-hero h2 {
  font-size: clamp(24px, 2.6vw, 34px);
  font-weight: 760;
}

.px-chip.light {
  border: 1px solid var(--ds-border);
  background: var(--ds-surface-2);
  color: var(--ds-text);
}

.benefit-card {
  min-height: 200px;
}

@media (max-width: 1000px) {
  .apply-grid {
    grid-template-columns: 1fr;
  }
}
</style>

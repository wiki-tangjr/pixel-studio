<template>
  <PixelShell
    :logo="siteLogo"
    :nav-items="userNavItems"
    :note="userShellNote"
    subtitle="创作者激励"
    :title="siteTitle"
    variant="user"
  >
    <section class="px-page-head">
      <div>
        <p class="px-eyebrow">CREATOR REWARDS</p>
        <h1>模板征集与创作者激励</h1>
        <p>投稿模板、提示词和案例，审核通过后获得积分奖励。推广奖励按平台规则统一结算。</p>
      </div>
      <div class="px-actions">
        <button class="px-btn-secondary" type="button" @click="load">
          <RefreshCw :size="16" :stroke-width="2" />
          刷新
        </button>
      </div>
    </section>

    <AppSkeleton v-if="!ready" variant="grid" :count="4" :columns="4" height="220px" radius="16px" gap="14px" />

    <section v-if="ready" class="reward-grid">
      <article v-for="program in programs" :key="program.id" class="px-card reward-card">
        <p class="px-eyebrow">{{ program.category }}</p>
        <h2>{{ program.name }}</h2>
        <p>{{ program.description }}</p>
        <div class="reward-meta">
          <span>{{ program.reward_label }}</span>
          <span>{{ program.status }}</span>
          <span>{{ program.deadline }}</span>
        </div>
        <button class="px-btn-secondary" type="button" @click="openSubmission(program)">
          <Send :size="15" :stroke-width="2" />
          投稿
        </button>
      </article>
    </section>

    <section class="px-card reward-form">
      <div>
        <p class="px-eyebrow">SUBMISSION</p>
        <h2>提交审核</h2>
        <p class="px-muted">投稿记录仅自己可见，审核通过后才会公开展示。</p>
      </div>
      <label class="px-label">
        征集计划
        <select v-model="form.program_id" class="px-select">
          <option v-for="program in programs" :key="program.id" :value="program.id">{{ program.name }}</option>
        </select>
      </label>
      <label class="px-label">
        投稿标题
        <input v-model="form.title" class="px-field" placeholder="例如：女装上新主图模板" />
      </label>
      <button class="px-btn" type="button" :disabled="submitting" @click="submit">
        <LoaderCircle v-if="submitting" :size="16" :stroke-width="2" class="btn-icon--spin" />
        <Send v-else :size="16" :stroke-width="2" />
        {{ submitting ? '提交中' : '提交投稿' }}
      </button>
    </section>
  </PixelShell>
</template>

<script setup lang="ts">
useHead({ title: '奖励计划' })

import { LoaderCircle, RefreshCw, Send } from 'lucide-vue-next'
import { userNavItems, userShellNote } from '../utils/pixelNav'

type ApiResponse<T> = { data: T }
type RewardProgram = {
  id: string
  name: string
  category: string
  description: string
  reward_label: string
  status: string
  deadline: string
}

const siteTitle = '像素群岛'
const siteLogo = '/brand/pixel-islands-logo.svg'
const { apiFetch } = useApiClient()
const { notifySuccess, notifyError } = useAppFeedback()
const programs = ref<RewardProgram[]>([])
const ready = ref(false) // 首屏数据是否就绪（仅首次显示骨架）
const submitting = ref(false)
const form = reactive({ program_id: '', title: '', category: '' })

async function load() {
  try {
    const res = await apiFetch<ApiResponse<RewardProgram[]>>('/api/rewards/programs', { toast: false })
    programs.value = res.data
    if (!form.program_id && programs.value[0]) openSubmission(programs.value[0])
  } catch (error: any) {
    notifyError('激励计划加载失败', error?.data?.message || '请稍后重试。')
  } finally {
    ready.value = true
  }
}

function openSubmission(program: RewardProgram) {
  form.program_id = program.id
  form.category = program.category
  if (!form.title) form.title = `${program.category}投稿`
}

async function submit() {
  if (!form.title.trim()) {
    notifyError('请填写标题')
    return
  }
  submitting.value = true
  try {
    await apiFetch('/api/rewards/submissions', { method: 'POST', body: form })
    notifySuccess('投稿已提交', '管理员审核后会更新状态。')
    form.title = ''
  } catch {
    // useApiClient already shows the error toast.
  } finally {
    submitting.value = false
  }
}

onMounted(load)
</script>

<style scoped>
/* 页头收敛：与 billing/orders 的 22px 级页头一致（全局层是大海报字号，此处用 !important 压制） */
.px-page-head h1 {
  font-size: 22px !important;
  font-weight: 760 !important;
  line-height: 1.15 !important;
  letter-spacing: 0 !important;
}

/* 金色降为点缀：次级按钮从金底改为边框态 */
.px-btn-secondary {
  border: 1px solid var(--ds-border) !important;
  background: transparent !important;
  color: var(--ds-text) !important;
}
.px-btn-secondary:hover { background: var(--ds-surface-2) !important; }

.reward-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 14px;
}

.reward-card {
  display: grid;
  gap: 14px;
  align-content: start;
  padding: 18px;
}

.reward-card h2 {
  margin: 0;
  color: var(--ds-heading);
  font-size: 19px;
}

.reward-card p:not(.px-eyebrow) {
  margin: 0;
  color: var(--ds-muted);
  font-size: 13px;
  line-height: 1.65;
}

.reward-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.reward-meta span {
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  padding: 5px 8px;
  color: var(--ds-muted);
  font-size: 12px;
  font-weight: 720;
}

.reward-form {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 220px minmax(280px, 1fr) auto;
  gap: 14px;
  align-items: end;
  padding: 18px;
}

.reward-form h2 {
  margin: 0;
  color: var(--ds-heading);
}

@media (max-width: 1320px) {
  .reward-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .reward-form {
    grid-template-columns: 1fr 1fr;
  }
}
</style>

<template>
  <PixelShell
    :logo="siteLogo"
    :nav-items="adminNavItems"
    :note="adminShellNote"
    brand-to="/admin"
    subtitle="投稿审核"
    title="像素工坊"
    variant="admin"
  >
    <section class="px-page-head">
      <div>
        <p class="px-eyebrow">REWARD REVIEW</p>
        <h1>模板与提示词投稿审核</h1>
        <p>审核用户提交的模板、提示词和案例，奖励积分由后台规则结算。</p>
      </div>
      <div class="px-actions">
        <button class="px-btn-secondary" type="button" @click="load">
          <RefreshCw :size="16" :stroke-width="2" />
          刷新
        </button>
      </div>
    </section>

    <section class="px-table review-table">
      <table>
        <thead>
          <tr>
            <th>标题</th>
            <th>类型</th>
            <th>作者</th>
            <th>状态</th>
            <th>奖励</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <!-- 首屏加载骨架行 -->
          <template v-if="!ready">
            <tr v-for="n in 6" :key="`sk-${n}`">
              <td colspan="6"><AppSkeleton height="20px" radius="8px" /></td>
            </tr>
          </template>
          <template v-else>
            <tr v-for="item in submissions" :key="item.id">
              <td><strong>{{ item.title }}</strong></td>
              <td>{{ item.category }}</td>
              <td>{{ item.author }}</td>
              <td><span class="px-tag">{{ item.status }}</span></td>
              <td>{{ item.reward_label }}</td>
              <td>
                <div class="review-actions">
                  <button class="px-btn-secondary" type="button" @click="review(item, 'approve')">
                    <Check :size="15" :stroke-width="2" />
                    通过
                  </button>
                  <button class="px-btn-ghost" type="button" @click="review(item, 'reject')">
                    <X :size="15" :stroke-width="2" />
                    拒绝
                  </button>
                </div>
              </td>
            </tr>
          </template>
        </tbody>
      </table>
    </section>
  </PixelShell>
</template>

<script setup lang="ts">
import { Check, RefreshCw, X } from 'lucide-vue-next'
import { adminNavItems, adminShellNote } from '../../utils/pixelNav'

definePageMeta({ middleware: ['admin'] })

type ApiResponse<T> = { data: T }
type Submission = {
  id: string
  title: string
  category: string
  author: string
  status: string
  reward_label: string
}

const siteLogo = '/brand/pixel-workshop-logo.svg'
const { apiFetch } = useApiClient()
const { notifySuccess, notifyError } = useAppFeedback()
const submissions = ref<Submission[]>([])
const ready = ref(false) // 首屏数据是否就绪（仅首次显示骨架）

async function load() {
  try {
    const res = await apiFetch<ApiResponse<Submission[]>>('/api/admin/reward-submissions', { toast: false })
    submissions.value = res.data
  } catch (error: any) {
    notifyError('投稿列表加载失败', error?.data?.message || '请稍后重试。')
  } finally {
    ready.value = true
  }
}

async function review(item: Submission, action: 'approve' | 'reject') {
  await apiFetch(`/api/admin/reward-submissions/${item.id}/${action}`, { method: 'POST' })
  item.status = action === 'approve' ? 'approved' : 'rejected'
  notifySuccess(action === 'approve' ? '已通过' : '已拒绝', item.title)
}

onMounted(load)
</script>

<style scoped>
.review-table {
  overflow: auto;
}

.review-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
</style>

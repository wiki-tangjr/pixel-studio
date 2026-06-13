<template>
  <PixelShell
    :logo="siteLogo"
    :nav-items="userNavItems"
    :note="userShellNote"
    subtitle="推广返佣"
    title="像素群岛"
    variant="user"
  >
    <section class="px-page-head">
      <div>
        <p class="px-eyebrow">AFFILIATE CENTER</p>
        <h1>推广返佣与提现</h1>
        <p>查看一级、二级返佣记录，并提交提现申请；支持按充值或按消费两种返佣方式。</p>
      </div>
      <div class="px-actions">
        <NuxtLink class="px-btn-ghost" to="/account">用户中心</NuxtLink>
        <NuxtLink class="px-btn-secondary" to="/agent">代理商台</NuxtLink>
      </div>
    </section>

    <AppSkeleton v-if="!ready" variant="grid" :count="3" :columns="3" height="160px" radius="16px" gap="14px" />

    <section v-if="ready" class="px-grid-3">
      <article class="px-dark-card invite-card">
        <p class="px-eyebrow">INVITE LINK</p>
        <h2>{{ overview.invite_code || '未生成' }}</h2>
        <p>{{ overview.invite_url || '系统会在用户启用推广后生成专属邀请链接。' }}</p>
      </article>
      <article class="px-metric">
        <span>可提现</span>
        <strong>{{ overview.withdrawable_amount || 0 }} 元</strong>
      </article>
      <article class="px-metric dark">
        <span>待结算</span>
        <strong>{{ overview.pending_amount || 0 }} 元</strong>
      </article>
    </section>

    <section class="px-card">
      <div class="px-section-head">
        <div>
          <p class="px-eyebrow">WITHDRAW</p>
          <h2>提现申请</h2>
        </div>
        <button class="px-btn-secondary" :disabled="submitting" @click="submitWithdraw">
          {{ submitting ? '提交中' : '提交提现' }}
        </button>
      </div>
      <div class="withdraw-panel">
        <input v-model.number="withdraw.amount" class="px-field" placeholder="提现金额" type="number" />
        <input v-model="withdraw.account" class="px-field" placeholder="收款账号，例如支付宝/银行卡备注" />
      </div>
      <p class="px-muted">{{ statusText }}</p>
    </section>

    <section class="px-card">
      <div class="px-section-head">
        <div>
          <p class="px-eyebrow">RECORDS</p>
          <h2>返佣记录</h2>
        </div>
      </div>
      <AppSkeleton v-if="!ready" variant="lines" :lines="4" height="46px" radius="12px" gap="10px" />
      <div v-else class="record-list">
        <article v-for="item in records" :key="item.id" class="record-row">
          <strong>{{ item.from_user }}</strong>
          <span>{{ item.level }} 级</span>
          <span>{{ basisLabel(item.basis) }}</span>
          <span>{{ item.commission }} 元</span>
          <span>{{ item.status }}</span>
        </article>
        <p v-if="records.length === 0" class="px-muted">暂无返佣记录。</p>
      </div>
    </section>
  </PixelShell>
</template>

<script setup lang="ts">
import { userNavItems, userShellNote } from '../utils/pixelNav'

definePageMeta({ middleware: ['auth'] })

const { apiFetch } = useApiClient()
const { notifySuccess, notifyWarning } = useAppFeedback()
const siteLogo = '/brand/pixel-islands-logo.svg'
const overview = ref<any>({})
const records = ref<any[]>([])
const ready = ref(false) // 首屏数据是否就绪（仅首次显示骨架，刷新保留内容）
const statusText = ref('提现申请会进入后台审核，审核通过后按平台结算规则处理。')
const submitting = ref(false)
const withdraw = reactive({ amount: 100, account: '' })

onMounted(load)

async function load() {
  try {
    const [overviewResponse, recordsResponse] = await Promise.all([
      apiFetch<any>('/api/affiliate/overview'),
      apiFetch<any>('/api/affiliate/records')
    ])
    overview.value = overviewResponse.data || {}
    records.value = recordsResponse.data || []
  } finally {
    ready.value = true
  }
}

async function submitWithdraw() {
  if (!withdraw.amount || withdraw.amount <= 0) {
    notifyWarning('请输入提现金额')
    return
  }
  if (!withdraw.account.trim()) {
    notifyWarning('请填写收款账号')
    return
  }

  submitting.value = true
  try {
    await apiFetch('/api/affiliate/withdraw', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: withdraw })
    statusText.value = '提现申请已提交，等待后台审核。'
    notifySuccess('提现申请已提交')
    await load()
  } finally {
    submitting.value = false
  }
}

function basisLabel(value: string) {
  return value === 'consumption' ? '按消费' : '按充值'
}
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
.px-btn-secondary:hover:not(:disabled) { background: var(--ds-surface-2) !important; }

.invite-card {
  min-height: 0;
  display: grid;
  align-content: center;
}

.invite-card h2 {
  font-size: 28px;
  font-variant-numeric: tabular-nums;
}

.withdraw-panel {
  display: grid;
  grid-template-columns: 200px minmax(0, 1fr);
  gap: 12px;
}

.record-list {
  display: grid;
  gap: 10px;
}

.record-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 80px 110px 120px 100px;
  gap: 10px;
  align-items: center;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  background: var(--ds-surface-alpha);
  padding: 14px;
  transition: background var(--ds-motion-fast) var(--ds-ease);
}

.record-row:hover {
  background: var(--ds-bg-soft);
}

.record-row strong {
  color: var(--ds-heading);
}

.record-row span {
  color: var(--ds-muted);
  font-weight: 850;
  font-variant-numeric: tabular-nums;
}

@media (max-width: 900px) {
  .withdraw-panel,
  .record-row {
    grid-template-columns: 1fr;
  }
}
</style>

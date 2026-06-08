<template>
  <AppUserShell subtitle="账号安全">
    <section class="px-page-head">
      <div>
        <p class="px-eyebrow">ACCOUNT SECURITY</p>
        <h1>登录、安全与密钥</h1>
        <p>集中查看登录方式、验证开关和外部密钥入口。敏感动作会给出明确反馈。</p>
      </div>
      <div class="px-actions">
        <NuxtLink class="px-btn-ghost" to="/account">个人设置</NuxtLink>
        <NuxtLink class="px-btn-secondary" to="/external-keys">外部密钥</NuxtLink>
      </div>
    </section>

    <section class="px-split">
      <article class="px-dark-card">
        <p class="px-eyebrow">CURRENT ACCOUNT</p>
        <h2>{{ profile.nickname || '未命名用户' }}</h2>
        <p>{{ contactLine }}</p>
        <div class="security-pills">
          <span class="px-status ok">Token 已保存</span>
          <span class="px-status" :class="profile.mobile ? 'ok' : 'warn'">手机 {{ profile.mobile ? '已绑定' : '未绑定' }}</span>
          <span class="px-status" :class="profile.email ? 'ok' : 'warn'">邮箱 {{ profile.email ? '已绑定' : '未绑定' }}</span>
          <span class="px-status" :class="mfa.enabled ? 'ok' : 'warn'">二次验证 {{ mfa.enabled ? '已开启' : '未开启' }}</span>
        </div>
      </article>

      <article class="px-card">
        <div class="px-section-head">
          <div>
            <p class="px-eyebrow">RESET PASSWORD</p>
            <h2>密码找回</h2>
          </div>
          <button class="px-btn" :disabled="!resetAccount || sending" @click="sendReset">
            {{ sending ? '发送中' : '发送链接' }}
          </button>
        </div>
        <div class="px-form-stack">
          <input v-model="resetAccount" class="px-field" placeholder="邮箱或手机号" aria-label="找回密码的邮箱或手机号" />
          <p class="px-muted">{{ statusText }}</p>
        </div>
      </article>
    </section>

    <section class="px-grid-3">
      <article v-for="item in securityCards" :key="item.title" class="px-card">
        <p class="px-eyebrow">{{ item.eyebrow }}</p>
        <h2>{{ item.title }}</h2>
        <p class="px-muted">{{ item.text }}</p>
        <NuxtLink v-if="item.to" class="px-btn-ghost" :to="item.to">{{ item.action }}</NuxtLink>
      </article>
    </section>

    <section class="px-card">
      <div class="px-section-head">
        <div>
          <p class="px-eyebrow">MFA</p>
          <h2>二次验证</h2>
        </div>
        <button class="px-btn" :disabled="savingMfa" @click="toggleMfa">
          {{ savingMfa ? '保存中' : (mfa.enabled ? '关闭验证' : '开启验证') }}
        </button>
      </div>
      <div class="mfa-grid">
        <span>方式：{{ mfa.method || 'totp' }}</span>
        <span>状态：{{ mfaStatusLabel(mfa.status) }}</span>
        <span>密钥：{{ mfa.secret_masked || '-' }}</span>
      </div>
    </section>

    <section v-if="realname.enabled" class="px-card">
      <div class="px-section-head">
        <div>
          <p class="px-eyebrow">REAL-NAME</p>
          <h2>实名认证</h2>
        </div>
        <span class="px-status" :class="realname.verified ? 'ok' : 'warn'">{{ realname.verified ? '已实名' : '未实名' }}</span>
      </div>
      <p v-if="realname.verified" class="px-muted">已认证：{{ realname.record?.real_name }} · {{ realname.record?.id_card_mask }}</p>
      <div v-else class="px-form-stack">
        <p class="px-muted">{{ realname.enforce ? '按平台要求需完成实名后方可使用相关功能。' : '完成实名以解锁更多能力。' }}身份证号仅用于核验，平台仅留存脱敏信息。</p>
        <input v-model="realnameForm.real_name" class="px-field" placeholder="真实姓名" aria-label="真实姓名" />
        <input v-model="realnameForm.id_card" class="px-field" placeholder="身份证号" aria-label="身份证号" />
        <button class="px-btn" :disabled="submittingRealname" @click="submitRealname">{{ submittingRealname ? '核验中' : '提交认证' }}</button>
      </div>
    </section>
  </AppUserShell>
</template>

<script setup lang="ts">
definePageMeta({ middleware: ['auth'] })

const { apiFetch } = useApiClient()
const { notifySuccess, notifyWarning } = useAppFeedback()
const profile = ref<any>({})
const mfa = ref<any>({})
const resetAccount = ref('')
const statusText = ref('输入账号后可发送找回密码请求。')
const sending = ref(false)
const savingMfa = ref(false)
const realname = ref<any>({ enabled: false, verified: false, record: {} })
const realnameForm = reactive({ real_name: '', id_card: '' })
const submittingRealname = ref(false)

const contactLine = computed(() => {
  const values = [profile.value.email, profile.value.mobile].filter(Boolean)
  return values.length ? values.join(' / ') : '暂未绑定联系方式'
})

const securityCards = [
  { eyebrow: 'LOGIN', title: '登录方式', text: '支持邮箱、手机号和微信登录，具体开关由后台控制。', to: '/login', action: '重新登录' },
  { eyebrow: 'API KEY', title: '外部密钥', text: '可选绑定外部中转接口，余额与本站长期分离。', to: '/external-keys', action: '管理密钥' },
  { eyebrow: 'MFA', title: '二次验证', text: '已接入本地开关接口，生产环境需替换为真实 TOTP 或短信校验。', to: '', action: '' }
]

onMounted(load)

async function submitRealname() {
  if (!realnameForm.real_name.trim() || !realnameForm.id_card.trim()) {
    notifyWarning('请填写姓名和身份证号')
    return
  }
  submittingRealname.value = true
  try {
    await apiFetch('/api/realname/verify', {
      method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: { real_name: realnameForm.real_name.trim(), id_card: realnameForm.id_card.trim() }
    })
    notifySuccess('实名认证已通过')
    realnameForm.id_card = ''
    await load()
  } finally {
    submittingRealname.value = false
  }
}

async function load() {
  const [profileResponse, mfaResponse, realnameResponse] = await Promise.all([
    apiFetch<any>('/api/me/profile'),
    apiFetch<any>('/api/me/security/mfa'),
    apiFetch<any>('/api/realname/status').catch(() => ({ data: { enabled: false } }))
  ])
  profile.value = profileResponse.data || {}
  mfa.value = mfaResponse.data || {}
  realname.value = realnameResponse.data || { enabled: false, verified: false, record: {} }
  resetAccount.value = profile.value.email || profile.value.mobile || ''
}

async function sendReset() {
  if (!resetAccount.value.trim()) {
    notifyWarning('请输入账号')
    return
  }
  sending.value = true
  try {
    await apiFetch('/api/auth/forgot-password', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: { account: resetAccount.value.trim() }
    })
    statusText.value = '找回请求已提交，请查看对应邮箱或短信。'
    notifySuccess('找回请求已提交')
  } finally {
    sending.value = false
  }
}

async function toggleMfa() {
  savingMfa.value = true
  try {
    const response = await apiFetch<any>('/api/me/security/mfa', {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: { enabled: !mfa.value.enabled, method: mfa.value.method || 'totp', code: '000000' }
    })
    mfa.value = response.data || {}
    notifySuccess(mfa.value.enabled ? '二次验证已开启' : '二次验证已关闭')
  } finally {
    savingMfa.value = false
  }
}

function mfaStatusLabel(value: string) {
  return ({ enabled: '已开启', not_enabled: '未开启' } as Record<string, string>)[value] || value || '未开启'
}
</script>

<style scoped>
.security-pills {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 18px;
}

.mfa-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 12px;
  color: var(--muted);
  font-weight: 850;
}

@media (max-width: 800px) {
  .mfa-grid {
    grid-template-columns: 1fr;
  }
}
</style>

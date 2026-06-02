<template>
  <PixelShell
    :logo="siteLogo"
    :nav-items="userNavItems"
    :note="userShellNote"
    subtitle="用户中心"
    title="像素工坊"
    variant="user"
  >
    <section class="px-page-head">
      <div>
        <p class="px-eyebrow">ACCOUNT PROFILE</p>
        <h1>账号、偏好与钱包状态</h1>
        <p>管理头像、昵称、语言、主题与联系方式；这里的设置会影响工作台和后续白标体验。</p>
      </div>
      <div class="px-actions">
        <NuxtLink class="px-btn-ghost" to="/workspace">返回工作台</NuxtLink>
        <NuxtLink class="px-btn-secondary" to="/billing">充值购买</NuxtLink>
      </div>
    </section>

    <section class="profile-grid">
      <article class="px-dark-card profile-hero">
        <img :src="form.avatar_url" alt="用户头像" />
        <div>
          <p class="px-eyebrow">CURRENT USER</p>
          <h2>{{ form.nickname || '未命名用户' }}</h2>
          <p>{{ contactLine }}</p>
        </div>
      </article>

      <article class="px-card wallet-card">
        <p class="px-eyebrow">WALLET</p>
        <h2>{{ wallet.balance }} {{ wallet.currency }}</h2>
        <p>冻结余额：{{ wallet.frozen_balance || 0 }}。本站余额与中转站余额长期分离，外部密钥只作为可选调用方式。</p>
      </article>
    </section>

    <section class="px-grid-2">
      <article class="px-card">
        <div class="px-section-head">
          <div>
            <p class="px-eyebrow">PROFILE SETTINGS</p>
            <h2>资料设置</h2>
          </div>
          <button class="px-btn" :disabled="saving" @click="saveProfile">
            {{ saving ? '保存中' : '保存资料' }}
          </button>
        </div>
        <div class="px-form-stack">
          <label class="px-label">
            昵称
            <input v-model="form.nickname" class="px-field" />
          </label>
          <label class="px-label">
            头像地址
            <input v-model="form.avatar_url" class="px-field" />
          </label>
          <label class="px-label">
            个人简介
            <textarea v-model="form.bio" class="px-textarea" placeholder="介绍你的行业、团队或创作偏好"></textarea>
          </label>
          <div class="px-grid-2">
            <label class="px-label">
              语言
              <select v-model="form.locale" class="px-select">
                <option value="zh-CN">简体中文</option>
                <option value="en-US">English</option>
              </select>
            </label>
            <label class="px-label">
              主题
              <select v-model="form.theme" class="px-select">
                <option value="light">白天模式</option>
                <option value="dark">黑夜模式</option>
                <option value="system">跟随系统</option>
              </select>
            </label>
          </div>
          <p class="px-muted">{{ statusText }}</p>
        </div>
      </article>

      <article class="px-card">
        <p class="px-eyebrow">QUICK ACTIONS</p>
        <h2>常用入口</h2>
        <div class="quick-grid">
          <button class="quick-card" @click="form.theme = form.theme === 'dark' ? 'light' : 'dark'">
            <span>主题切换</span>
            <strong>{{ form.theme === 'dark' ? '黑夜模式' : '白天模式' }}</strong>
          </button>
          <button class="quick-card" @click="form.locale = form.locale === 'zh-CN' ? 'en-US' : 'zh-CN'">
            <span>语言切换</span>
            <strong>{{ form.locale }}</strong>
          </button>
          <NuxtLink class="quick-card" to="/external-keys">
            <span>外部密钥</span>
            <strong>中转站可选调用</strong>
          </NuxtLink>
          <NuxtLink class="quick-card" to="/projects">
            <span>项目管理</span>
            <strong>查看项目与历史</strong>
          </NuxtLink>
        </div>
      </article>
    </section>
  </PixelShell>
</template>

<script setup lang="ts">
import { userNavItems, userShellNote } from '../utils/pixelNav'

definePageMeta({
  middleware: ['auth']
})

const { apiFetch } = useApiClient()
const { notifySuccess, notifyWarning } = useAppFeedback()

const siteLogo = '/brand/pixel-workshop-logo.svg'
const profile = ref<any>({})
const wallet = ref<any>({ balance: 0, frozen_balance: 0, currency: 'CNY' })
const statusText = ref('修改资料后点击保存，新的头像、昵称、语言和主题会同步到当前账号。')
const saving = ref(false)

const form = reactive({
  nickname: '',
  avatar_url: '/generated-showcases/china-brand-ip-character-hero.png',
  bio: '',
  locale: 'zh-CN',
  theme: 'light'
})

const contactLine = computed(() => {
  const contacts = [profile.value.email, profile.value.mobile].filter(Boolean)
  return contacts.length > 0 ? contacts.join('｜') : '暂未绑定联系方式'
})

onMounted(load)

async function load() {
  const [profileResponse, walletResponse] = await Promise.all([
    apiFetch<any>('/api/me/profile'),
    apiFetch<any>('/api/me/wallet')
  ])
  profile.value = profileResponse.data || {}
  wallet.value = walletResponse.data || wallet.value
  Object.assign(form, {
    nickname: profile.value.nickname || '',
    avatar_url: profile.value.avatar_url || '/generated-showcases/china-brand-ip-character-hero.png',
    bio: profile.value.bio || '',
    locale: profile.value.locale || 'zh-CN',
    theme: profile.value.theme || 'light'
  })
}

async function saveProfile() {
  if (!form.nickname.trim()) {
    notifyWarning('请填写昵称', '昵称会显示在工作台和账号中心。')
    return
  }

  saving.value = true
  try {
    const response = await apiFetch<any>('/api/me/profile', {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: form
    })
    profile.value = response.data || profile.value
    statusText.value = '资料已保存'
    notifySuccess('资料已保存')
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
.profile-grid {
  display: grid;
  grid-template-columns: minmax(0, 1.2fr) minmax(320px, 0.8fr);
  gap: 18px;
}

.profile-hero {
  min-height: 260px;
  display: flex;
  align-items: center;
  gap: 24px;
}

.profile-hero img {
  width: 148px;
  height: 148px;
  border-radius: var(--ds-radius-image);
  object-fit: cover;
  box-shadow: var(--ds-shadow-lg);
}

.profile-hero h2,
.wallet-card h2 {
  font-size: clamp(38px, 4vw, 68px);
}

.wallet-card {
  min-height: 260px;
  display: grid;
  align-content: center;
}

.quick-grid {
  display: grid;
  gap: 12px;
  margin-top: 18px;
}

.quick-card {
  display: grid;
  gap: 8px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  padding: 18px;
  background: var(--ds-surface-alpha);
  color: var(--ds-heading);
  text-align: left;
  text-decoration: none;
  cursor: pointer;
  transition: transform var(--ds-motion) var(--ds-ease), box-shadow var(--ds-motion) var(--ds-ease), border-color var(--ds-motion) var(--ds-ease);
}

.quick-card:hover {
  transform: translateY(-2px);
  border-color: var(--ds-border-focus);
  box-shadow: var(--ds-shadow-lg);
}

.quick-card span {
  color: var(--luxury-gold);
  font-size: 12px;
  font-weight: 950;
}

.quick-card strong {
  font-size: 20px;
}

@media (max-width: 1000px) {
  .profile-grid,
  .profile-hero {
    grid-template-columns: 1fr;
  }

  .profile-hero {
    display: grid;
  }
}
</style>

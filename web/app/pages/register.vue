<template>
  <div class="register-shell">
    <section class="register-visual">
      <div class="auth-brand">
        <span><img :src="siteLogo" alt="" /></span>
        <div>
          <strong>{{ publicConfig?.app_name || '像素工坊' }}</strong>
          <small>AI Commercial Visual Studio</small>
        </div>
      </div>
      <div class="register-visual__copy">
        <h1>保存每次灵感</h1>
        <p>生成记录、提示词和项目素材都会进入你的工作台。</p>
      </div>
    </section>

    <form class="register-card" @submit.prevent="submit">
      <h2>注册账号</h2>
      <p class="register-card__desc">创建账号后即可保存作品和生成记录。</p>

      <div class="auth-tabs">
        <button type="button" :class="{ active: method === 'phone' }" :disabled="!authSettings.phone_login_enabled" @click="method = 'phone'">手机</button>
        <button type="button" :class="{ active: method === 'email' }" :disabled="!authSettings.email_login_enabled" @click="method = 'email'">邮箱</button>
        <button type="button" :class="{ active: method === 'wechat' }" :disabled="!authSettings.wechat_login_enabled" @click="method = 'wechat'">微信</button>
      </div>

      <input
        v-if="method === 'email'"
        v-model="form.email"
        autocomplete="email"
        class="field"
        placeholder="手机号 / 邮箱"
      />

      <input
        v-if="method === 'phone'"
        v-model="form.mobile"
        autocomplete="tel"
        class="field"
        placeholder="手机号 / 邮箱"
      />

      <div v-if="method === 'wechat'" class="wechat-box">
        <div class="qr-mock">微信</div>
        <p>微信扫码后自动创建账号，手机号/邮箱后续可在用户中心绑定。</p>
      </div>

      <input
        v-if="method !== 'wechat'"
        v-model="form.password"
        autocomplete="new-password"
        class="field"
        placeholder="设置登录密码"
        type="password"
      />

      <input
        v-if="method === 'email' && authSettings.email_verify_enabled"
        v-model="form.email_code"
        autocomplete="one-time-code"
        class="field"
        placeholder="邮箱验证码"
      />

      <input
        v-if="method === 'phone' && authSettings.sms_verify_enabled"
        v-model="form.sms_code"
        autocomplete="one-time-code"
        class="field"
        placeholder="短信验证码"
      />

      <input
        v-if="method !== 'wechat'"
        class="field"
        placeholder="邀请码（选填）"
      />

      <div v-if="authSettings.human_verification_enabled" class="captcha-card">
        <span />
        <strong>人机验证，可在后台配置</strong>
      </div>

      <button class="primary-btn" :disabled="submitting" type="submit">
        {{ submitting ? '注册中' : '注册并继续创作' }}
      </button>
      <NuxtLink class="ghost-link" to="/login">已有账号，返回登录</NuxtLink>
      <p class="hint">{{ statusText }}</p>
    </form>
  </div>
</template>

<script setup lang="ts">
const router = useRouter()
const { apiFetch } = useApiClient()
const { writeToken } = useAuthToken()
const { publicApiURL } = usePublicApi()
const { notifySuccess, notifyWarning } = useAppFeedback()

const { data: publicConfig } = await useFetch<any>(publicApiURL('/api/public/config'), {
  key: 'register-public-config',
  default: () => ({
    app_name: '像素工坊',
    logo_url: '/brand/pixel-workshop-logo.svg',
    operations_settings: { auth: {} }
  }),
  transform: (response) => response.data
})

const siteLogo = computed(() => publicConfig.value?.logo_url || '/brand/pixel-workshop-logo.svg')

const authSettings = computed(() => ({
  email_login_enabled: publicConfig.value?.operations_settings?.auth?.email_login_enabled ?? true,
  phone_login_enabled: publicConfig.value?.operations_settings?.auth?.phone_login_enabled ?? true,
  wechat_login_enabled: publicConfig.value?.operations_settings?.auth?.wechat_login_enabled ?? true,
  email_verify_enabled: publicConfig.value?.operations_settings?.auth?.email_verify_enabled ?? true,
  sms_verify_enabled: publicConfig.value?.operations_settings?.auth?.sms_verify_enabled ?? false,
  human_verification_enabled: publicConfig.value?.operations_settings?.auth?.human_verification_enabled ?? true
}))

const method = ref<'email' | 'phone' | 'wechat'>('phone')
const statusText = ref('注册后会自动进入工作台。')
const submitting = ref(false)
const form = reactive({
  email: '',
  mobile: '',
  password: '',
  email_code: '',
  sms_code: ''
})

async function submit() {
  if (method.value !== 'wechat' && !form.password) {
    statusText.value = '请先设置登录密码。'
    notifyWarning('请先设置登录密码')
    return
  }
  if (method.value === 'email' && !form.email) {
    statusText.value = '请输入邮箱。'
    notifyWarning('请输入邮箱')
    return
  }
  if (method.value === 'phone' && !form.mobile) {
    statusText.value = '请输入手机号。'
    notifyWarning('请输入手机号')
    return
  }

  const path = method.value === 'wechat' ? '/api/auth/login/wechat' : '/api/auth/register'
  submitting.value = true
  try {
    const response = await apiFetch<any>(path, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: form
    })
    const loginData = response.data?.login || response.data
    if (loginData?.access_token) writeToken(loginData.access_token)
    statusText.value = '注册成功，正在进入工作台。'
    notifySuccess('注册成功')
    await router.push('/workspace')
  } catch (error: any) {
    statusText.value = error?.data?.message || error?.message || '注册失败，请稍后重试。'
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped>
.register-shell {
  width: min(1180px, calc(100vw - 88px));
  min-height: 100vh;
  margin: 0 auto;
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(390px, 440px);
  align-items: center;
  gap: 42px;
  padding: 64px 0;
  background: transparent;
  overflow-x: clip;
}

.register-visual {
  min-height: 560px;
  display: grid;
  align-content: end;
  gap: 22px;
  overflow: hidden;
  border: 1px solid var(--ds-border);
  border-radius: 14px;
  padding: 30px;
  background:
    linear-gradient(180deg, rgba(16, 17, 20, 0.08), rgba(16, 17, 20, 0.58)),
    url("/generated-ui/review-client-atelier.png") center / cover;
  color: #fffdf8;
  box-shadow: 0 22px 70px rgba(34, 28, 18, 0.12);
}

.auth-brand {
  display: inline-flex;
  align-items: center;
  gap: 14px;
  width: 280px;
  height: 92px;
  border-radius: var(--ds-radius-card);
  padding: 18px;
  background: #101d33;
}

.auth-brand span {
  width: 48px;
  height: 48px;
  display: grid;
  place-items: center;
  border-radius: var(--ds-radius-control);
  background: linear-gradient(135deg, #e8d7b3, #c9a45c);
}

.auth-brand img {
  width: 28px;
  height: 28px;
  object-fit: contain;
  display: block;
}

.auth-brand strong {
  color: #fffdf8;
  font-family: var(--luxury-display);
  font-size: 20px;
  font-weight: 700;
  line-height: 1;
}

.auth-brand small {
  display: block;
  margin-top: 3px;
  color: #e8d7b3;
  font-size: 9px;
  letter-spacing: 0.04em;
}

.register-visual__copy h1 {
  max-width: 11ch;
  margin: 0;
  color: #fffdf8;
  font-family: var(--luxury-display);
  font-size: clamp(36px, 3.6vw, 56px);
  font-weight: 700;
  line-height: 1.05;
  letter-spacing: 0;
  overflow-wrap: anywhere;
}

.register-visual__copy p {
  max-width: 620px;
  margin: 18px 0 0;
  color: #fffdf8;
  font-size: 17px;
  line-height: 1.65;
}

.register-card {
  align-self: center;
  width: 100%;
  max-width: 440px;
  display: grid;
  align-content: start;
  gap: 14px;
  border: 1px solid var(--ds-border);
  border-radius: 14px;
  padding: 28px;
  background:
    linear-gradient(180deg, color-mix(in srgb, var(--ds-surface) 98%, transparent), color-mix(in srgb, var(--ds-surface) 90%, transparent));
  box-shadow: 0 24px 70px rgba(34, 28, 18, 0.11);
  backdrop-filter: blur(16px);
}

.register-card h2 {
  margin: 0;
  color: var(--ds-heading);
  font-family: var(--luxury-display);
  font-size: 28px;
  font-weight: 700;
  line-height: 1;
  letter-spacing: 0;
  overflow-wrap: anywhere;
}

.register-card__desc,
.hint,
.wechat-box p {
  margin: 0;
  color: var(--ds-muted);
  font-size: 14px;
  line-height: 1.65;
}

.auth-tabs {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 4px;
  min-height: 42px;
  border: 1px solid var(--ds-border);
  border-radius: 10px;
  padding: 4px;
  background: var(--ds-surface-2);
}

.auth-tabs button,
.primary-btn,
.ghost-link {
  border: 0;
  border-radius: var(--ds-radius-control);
  font-family: var(--luxury-sans);
  cursor: pointer;
}

.auth-tabs button {
  min-height: 32px;
  background: transparent;
  color: var(--ds-muted);
  font-weight: 760;
}

.auth-tabs button.active {
  background: var(--ds-surface);
  color: var(--ds-heading);
  box-shadow: inset 0 0 0 1px var(--ds-border);
}

.auth-tabs button:disabled {
  cursor: not-allowed;
  opacity: 0.46;
}

.field {
  width: 100%;
  min-height: 42px;
  border: 1px solid var(--ds-border);
  border-radius: 10px;
  padding: 0 13px;
  background: var(--ds-surface);
  color: var(--ds-heading);
  font-weight: 700;
}

.field::placeholder {
  color: #8b8173;
}

.wechat-box,
.captcha-card {
  display: grid;
  gap: 10px;
  border-radius: var(--ds-radius-card);
  background: #f8f1e7;
  padding: 16px;
}

.captcha-card {
  min-height: 54px;
  display: flex;
  align-items: center;
  gap: 10px;
  color: #8b8173;
}

.captcha-card span {
  width: 18px;
  height: 18px;
  border: 1px solid #c9a45c;
  border-radius: var(--ds-radius-sm);
  background: #fff;
}

.qr-mock {
  width: 92px;
  height: 92px;
  display: grid;
  place-items: center;
  border-radius: var(--ds-radius-card);
  background: #fff;
  color: #101d33;
  font-weight: 900;
}

.primary-btn {
  width: 100%;
  min-height: 42px;
  padding: 0 18px;
  background: var(--ds-primary);
  color: var(--ds-primary-text);
  box-shadow: var(--ds-shadow);
  font-size: 15px;
  font-weight: 800;
}

.ghost-link {
  min-height: 42px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: #101d33;
  font-weight: 800;
  text-decoration: none;
}

@media (max-width: 900px) {
  .register-shell {
    width: 100%;
    grid-template-columns: 1fr;
    padding: 18px;
    gap: 18px;
  }

  .register-card {
    width: 100%;
  }
}
</style>

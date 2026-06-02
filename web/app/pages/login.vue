<template>
  <div class="login-shell">
    <section class="login-brand">
      <div class="auth-brand">
        <span><img :src="siteLogo" alt="" /></span>
        <div>
          <strong>{{ publicConfig?.app_name || '像素工坊' }}</strong>
          <small>AI Commercial Visual Studio</small>
        </div>
      </div>
      <div class="login-brand__mosaic" aria-hidden="true">
        <img src="/generated-showcases/china-ecommerce-product-hero.png" alt="" />
        <img src="/generated-showcases/china-fashion-seasonal-kv-hero.png" alt="" />
        <img src="/generated-showcases/china-interior-soft-decor-hero.png" alt="" />
      </div>
      <div class="login-brand__copy">
        <span>Secure Studio</span>
        <h1>登录后继续创作</h1>
        <p>作品、素材、项目和团队协作都会同步到工作台。</p>
      </div>
    </section>

    <form class="login-card" @submit.prevent="submitAuth">
      <h2>{{ mode === 'login' ? '登录像素工坊' : '注册账号' }}</h2>
      <p class="login-card__desc">选择一种方式进入工作台</p>

      <div class="auth-tabs">
        <button type="button" :class="{ active: loginMethod === 'phone' }" :disabled="!authSettings.phone_login_enabled" @click="loginMethod = 'phone'">手机号</button>
        <button type="button" :class="{ active: loginMethod === 'email' }" :disabled="!authSettings.email_login_enabled" @click="loginMethod = 'email'">邮箱</button>
        <button type="button" :class="{ active: loginMethod === 'wechat' }" :disabled="!authSettings.wechat_login_enabled" @click="loginMethod = 'wechat'">微信</button>
      </div>

      <div v-if="loginMethod === 'email'">
        <input v-model="form.email" autocomplete="email" class="field" placeholder="请输入邮箱" />
      </div>

      <div v-else-if="loginMethod === 'phone'">
        <input v-model="form.mobile" autocomplete="tel" class="field" placeholder="请输入手机号" />
      </div>

      <div v-else class="wechat-box">
        <div class="qr-mock">微信</div>
        <p>使用微信扫码登录，授权后将自动进入工作台。</p>
      </div>

      <template v-if="loginMethod !== 'wechat'">
        <div class="code-field">
          <input v-model="form.password" autocomplete="current-password" class="field" placeholder="验证码 / 密码" type="password" />
          <button type="button" @click="forgotPassword">获取验证码</button>
        </div>
      </template>

      <div v-if="mode === 'register'" class="register-grid">
        <label v-if="authSettings.email_verify_enabled" class="field-label">
          邮箱验证码
          <input v-model="form.email_code" autocomplete="one-time-code" class="field" placeholder="请输入邮箱验证码" />
        </label>
        <label v-if="authSettings.sms_verify_enabled" class="field-label">
          短信验证码
          <input v-model="form.sms_code" autocomplete="one-time-code" class="field" placeholder="请输入短信验证码" />
        </label>
      </div>

      <div v-if="authSettings.human_verification_enabled" class="captcha-card">
        <span />
        <strong>安全验证</strong>
      </div>

      <button class="primary-btn" :disabled="submitting" type="submit">
        {{ submitting ? '处理中' : mode === 'login' ? '登录' : '注册并登录' }}
      </button>
      <NuxtLink v-if="mode === 'login'" class="text-btn" to="/register">还没有账号？立即注册</NuxtLink>
      <button v-else class="text-btn" type="button" @click="toggleMode">已有账号？返回登录</button>
      <button v-if="mode === 'login'" class="text-btn subtle" type="button" @click="forgotPassword">忘记密码？</button>

      <p class="login-note">{{ statusText }}</p>
    </form>
  </div>
</template>

<script setup lang="ts">
const router = useRouter()
const { writeToken } = useAuthToken()
const { apiFetch } = useApiClient()
const { publicApiURL } = usePublicApi()
const { notifySuccess, notifyWarning } = useAppFeedback()

const { data: publicConfig } = await useFetch<any>(publicApiURL('/api/public/config'), {
  key: 'login-public-config',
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

const form = reactive({
  email: '',
  mobile: '',
  password: '',
  email_code: '',
  sms_code: ''
})

const mode = ref<'login' | 'register'>('login')
const loginMethod = ref<'email' | 'phone' | 'wechat'>('email')
const statusText = ref('输入账号后即可进入工作台。')
const submitting = ref(false)

watch(authSettings, (settings) => {
  if (loginMethod.value === 'email' && !settings.email_login_enabled) {
    loginMethod.value = settings.phone_login_enabled ? 'phone' : 'wechat'
  }
  if (loginMethod.value === 'phone' && !settings.phone_login_enabled) {
    loginMethod.value = settings.email_login_enabled ? 'email' : 'wechat'
  }
  if (loginMethod.value === 'wechat' && !settings.wechat_login_enabled) {
    loginMethod.value = settings.email_login_enabled ? 'email' : 'phone'
  }
}, { immediate: true })

async function submitAuth() {
  if (loginMethod.value === 'email' && (!form.email || !form.password)) {
    statusText.value = '请输入邮箱和密码。'
    notifyWarning('请输入邮箱和密码')
    return
  }
  if (loginMethod.value === 'phone' && (!form.mobile || !form.password)) {
    statusText.value = '请输入手机号和密码。'
    notifyWarning('请输入手机号和密码')
    return
  }

  const path = mode.value === 'register'
    ? '/api/auth/register'
    : loginMethod.value === 'phone'
      ? '/api/auth/login/phone'
      : loginMethod.value === 'wechat'
        ? '/api/auth/login/wechat'
        : '/api/auth/login/email'

  submitting.value = true
  try {
    const response = await apiFetch<any>(path, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json'
      },
      body: form
    })

    const loginData = response.data?.login || response.data
    writeToken(loginData.access_token)

    statusText.value = `${mode.value === 'login' ? '登录成功' : '注册成功'}，正在进入工作台。`
    notifySuccess(mode.value === 'login' ? '登录成功' : '注册成功')
    await router.push('/workspace')
  } catch (error: any) {
    statusText.value = error?.data?.message || error?.message || '登录失败，请检查账号信息后重试。'
  } finally {
    submitting.value = false
  }
}

function toggleMode() {
  mode.value = mode.value === 'login' ? 'register' : 'login'
}

async function forgotPassword() {
  if (loginMethod.value === 'email' && !form.email.trim()) {
    notifyWarning('请先填写邮箱')
    return
  }
  if (loginMethod.value === 'phone' && !form.mobile.trim()) {
    notifyWarning('请先填写手机号')
    return
  }
  await apiFetch('/api/auth/forgot-password', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: form
  })
  statusText.value = '重置验证码已发送，请按账号绑定方式完成验证。'
  notifySuccess('重置验证码已发送')
}
</script>

<style scoped>
.login-shell {
  width: min(1120px, calc(100vw - 88px));
  min-height: 100vh;
  margin: 0 auto;
  display: grid;
  grid-template-columns: minmax(0, 1.04fr) minmax(380px, 420px);
  align-items: center;
  gap: 42px;
  padding: 42px 0;
  background: transparent;
  overflow-x: clip;
}

.login-brand {
  min-height: 560px;
  display: grid;
  align-content: space-between;
  gap: 16px;
  overflow: hidden;
  border: 1px solid var(--ds-border);
  border-radius: 14px;
  padding: 24px;
  background:
    linear-gradient(180deg, rgba(16, 17, 20, 0.08), rgba(16, 17, 20, 0.58)),
    url("/generated-ui/final-cta-workstation.png") center / cover;
  color: #fffdf8;
  box-shadow: 0 22px 70px rgba(34, 28, 18, 0.12);
}

.login-brand__mosaic {
  align-self: center;
  display: grid;
  grid-template-columns: 1.18fr .82fr;
  grid-template-rows: 104px 104px;
  gap: 10px;
  max-width: 460px;
  margin: 8px 0 0 auto;
  width: min(68%, 460px);
}

.login-brand__mosaic img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
  border: 1px solid rgba(255, 253, 248, 0.18);
  border-radius: 13px;
  box-shadow: 0 18px 44px rgba(0, 0, 0, 0.22);
}

.login-brand__mosaic img:first-child {
  grid-row: 1 / span 2;
}

.login-brand__mosaic img:nth-child(2) {
  transform: translateY(12px);
}

.login-brand__mosaic img:nth-child(3) {
  transform: translateY(-6px);
}

.auth-brand {
  display: inline-flex;
  align-items: center;
  gap: 12px;
  width: fit-content;
  min-width: 218px;
  min-height: 64px;
  border: 1px solid rgba(255, 253, 248, 0.16);
  border-radius: 12px;
  padding: 12px;
  background: rgba(16, 17, 20, 0.58);
  backdrop-filter: blur(16px);
}

.auth-brand span {
  width: 40px;
  height: 40px;
  display: grid;
  place-items: center;
  border-radius: 10px;
  background: linear-gradient(135deg, #e8d7b3, #c9a45c);
}

.auth-brand img {
  width: 28px;
  height: 28px;
  object-fit: contain;
  display: block;
}

.auth-brand strong {
  font-family: var(--luxury-display);
  font-size: 17px;
  font-weight: 700;
  line-height: 1;
  letter-spacing: 0.035em;
}

.auth-brand small {
  display: block;
  margin-top: 3px;
  color: #e8d7b3;
  font-size: 9px;
  letter-spacing: 0.04em;
}

.login-brand__copy h1 {
  max-width: 11ch;
  margin: 0;
  color: #fffdf8;
  font-family: var(--luxury-display);
  font-size: clamp(31px, 2.65vw, 40px);
  font-weight: 700;
  line-height: 1.08;
  letter-spacing: 0.01em;
  overflow-wrap: anywhere;
}

.login-brand__copy span {
  display: inline-flex;
  width: fit-content;
  min-height: 28px;
  align-items: center;
  border: 1px solid rgba(255, 253, 248, 0.2);
  border-radius: 8px;
  background: rgba(255, 253, 248, 0.08);
  color: #e8d7b3;
  padding: 0 10px;
  font-size: 11px;
  font-weight: 760;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}

.login-brand__copy p {
  max-width: 420px;
  margin: 10px 0 0;
  color: #e8d7b3;
  font-size: 14px;
  line-height: 1.65;
}

.login-card {
  align-self: center;
  width: 100%;
  max-width: 420px;
  display: grid;
  align-content: start;
  gap: 13px;
  border: 1px solid var(--ds-border);
  border-radius: 14px;
  padding: 28px;
  background:
    linear-gradient(180deg, color-mix(in srgb, var(--ds-surface) 98%, transparent), color-mix(in srgb, var(--ds-surface) 90%, transparent));
  box-shadow: 0 24px 70px rgba(34, 28, 18, 0.11);
  backdrop-filter: blur(16px);
}

.small-label {
  margin: 0 0 8px;
  font-size: 12px;
  letter-spacing: 0.14em;
  text-transform: uppercase;
  color: #91612a;
  font-weight: 700;
}

h1 {
  margin: 0;
  font-size: 32px;
}

h2 {
  margin: 0;
  color: var(--ds-heading);
  font-family: var(--luxury-display);
  font-size: 25px;
  font-weight: 700;
  line-height: 1.1;
  letter-spacing: 0.01em;
  overflow-wrap: anywhere;
}

.login-card__desc {
  margin: -4px 0 0;
  color: var(--ds-muted);
  font-size: 14px;
}

.auth-tabs {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 4px;
  min-height: 40px;
  border: 1px solid var(--ds-border);
  border-radius: 10px;
  padding: 4px;
  background: var(--ds-surface-2);
}

.auth-tabs button {
  min-height: 32px;
  border-radius: 8px;
  border: 0;
  background: transparent;
  color: var(--ds-muted);
  font-weight: 760;
  cursor: pointer;
  transition: background var(--ds-motion), color var(--ds-motion), transform var(--ds-motion-fast);
}

.auth-tabs button.active {
  background: var(--ds-surface);
  color: var(--ds-heading);
  box-shadow: inset 0 0 0 1px var(--ds-border);
}

.auth-tabs button:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}

.desc {
  margin: 12px 0 20px;
  color: #56647f;
  line-height: 1.7;
}

.field {
  width: 100%;
  box-sizing: border-box;
  min-height: 42px;
  border-radius: 10px;
  border: 1px solid var(--ds-border);
  padding: 0 13px;
  background: var(--ds-surface);
  margin: 0;
  color: var(--ds-heading);
  font-weight: 700;
}

.field-label {
  display: block;
  margin: 0 0 8px;
  color: #5f6b81;
  font-size: 12px;
  font-weight: 800;
}

.register-grid {
  display: grid;
  gap: 10px;
}

.captcha-card,
.wechat-box {
  border: 1px solid var(--ds-border);
  border-radius: 10px;
  background: var(--ds-surface-2);
  padding: 0 16px;
}

.captcha-card {
  display: flex;
  min-height: 42px;
  align-items: center;
  gap: 10px;
  color: var(--ds-text);
}

.captcha-card span {
  width: 16px;
  height: 16px;
  border: 1px solid #c9a45c;
  border-radius: var(--ds-radius-sm);
  background: var(--ds-surface);
}

.wechat-box {
  display: grid;
  gap: 12px;
  justify-items: center;
  text-align: center;
  color: #53637c;
}

.qr-mock {
  width: 128px;
  height: 128px;
  display: grid;
  place-items: center;
  border-radius: var(--ds-radius-card);
  background:
    linear-gradient(90deg, rgba(24, 49, 83, 0.08) 1px, transparent 1px),
    linear-gradient(rgba(24, 49, 83, 0.08) 1px, transparent 1px),
    var(--ds-surface);
  background-size: 12px 12px;
  font-weight: 900;
  color: var(--ds-heading);
}

.code-field {
  position: relative;
}

.code-field button {
  position: absolute;
  top: 0;
  right: 13px;
  height: 42px;
  border: 0;
  background: transparent;
  color: var(--ds-accent);
  font-weight: 800;
  cursor: pointer;
}

.primary-btn {
  width: 100%;
  min-height: 42px;
  border-radius: 10px;
  border: 0;
  padding: 0 18px;
  font-size: 15px;
  font-weight: 800;
  cursor: pointer;
  background: var(--ds-primary);
  color: var(--ds-primary-text);
  box-shadow: var(--ds-shadow);
}

.text-btn {
  width: 100%;
  min-height: 40px;
  border: 1px solid var(--ds-border);
  border-radius: 10px;
  background: var(--ds-surface);
  color: var(--ds-heading);
  font-weight: 800;
  cursor: pointer;
  text-decoration: none;
  display: inline-flex;
  align-items: center;
  justify-content: center;
}

.text-btn.subtle {
  color: var(--ds-muted);
}

.login-note {
  margin: 2px 0 0;
  font-size: 12px;
  line-height: 1.6;
  color: var(--ds-muted);
}

@media (max-width: 900px) {
  .login-shell {
    width: 100%;
    grid-template-columns: 1fr;
    padding: 18px;
    gap: 18px;
  }

  .login-brand {
    min-height: auto;
    padding: 28px;
  }

  .login-brand h1 {
    max-width: 12ch;
  }

  .login-card {
    width: 100%;
    margin: 0 0 28px;
  }
}
</style>

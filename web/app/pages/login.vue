<template>
  <div class="fx min-h-screen bg-background flex">
    <!-- 左品牌区 -->
    <div class="hidden lg:flex lg:w-[45%] bg-[#0B0907] flex-col p-12 justify-between relative overflow-hidden">
      <div class="absolute inset-0 pointer-events-none overflow-hidden">
        <div class="login-glow absolute bottom-1/4 left-1/4 w-80 h-80 bg-gold-600 rounded-full blur-[100px]" />
      </div>
      <div class="absolute inset-0 pointer-events-none opacity-[0.03]" :style="gridStyle" />

      <div class="relative">
        <AppBrand to="/" dark :name="loginBrandName" />
      </div>

      <div class="relative">
        <h2 class="login-headline text-3xl font-bold leading-snug mb-3" style="color: #ffffff !important">用 AI 把创意<br />秒级变成商业作品</h2>
        <p class="text-white/55 text-sm leading-relaxed mb-7 max-w-sm">图像、视频、文案、网站，一个账号全流程搞定。</p>
        <ul class="space-y-3">
          <li class="flex items-center gap-3 text-white/85 text-sm">
            <span class="login-feat"><Check :size="13" aria-hidden="true" /></span> 文生图 / 图生图 / 电商商品图
          </li>
          <li class="flex items-center gap-3 text-white/85 text-sm">
            <span class="login-feat"><Check :size="13" aria-hidden="true" /></span> 文生视频 / 一句话生成网站
          </li>
          <li class="flex items-center gap-3 text-white/85 text-sm">
            <span class="login-feat"><Check :size="13" aria-hidden="true" /></span> 商业可用，生成失败自动退积分
          </li>
        </ul>
      </div>

      <div class="relative">
        <div class="w-8 h-0.5 bg-gold-600 mb-6 rounded-full" />
        <blockquote class="text-white/85 text-xl font-medium leading-[1.6] mb-8">
          “像素群岛让我们的内容产出效率提升了 8 倍，质量反而更好了。”
        </blockquote>
        <div class="flex items-center gap-3">
          <div class="w-10 h-10 rounded-full bg-gradient-to-br from-gold-600/40 to-gold-800/40 border border-gold-600/30 flex items-center justify-center">
            <span class="text-gold-300 font-semibold text-sm">李</span>
          </div>
          <div>
            <div class="text-white text-sm font-medium">李总监</div>
            <div class="text-white/40 text-xs mt-0.5">某知名电商品牌 · 创意总监</div>
          </div>
        </div>
      </div>
    </div>

    <!-- 右表单区 -->
    <div class="auth-form-side flex-1 flex items-center justify-center p-8">
      <div class="auth-card-shell w-full max-w-md login-rise">
        <NuxtLink to="/" class="inline-flex items-center gap-1.5 text-sm text-muted-foreground hover:text-foreground transition-colors mb-10 group">
          <ArrowLeft class="w-4 h-4 group-hover:-translate-x-0.5 transition-transform" />
          返回首页
        </NuxtLink>

        <div class="lg:hidden mb-8">
          <AppBrand :name="loginBrandName" />
        </div>

        <div class="auth-title-block">
          <p>PIXEL ACCOUNT</p>
          <h1 class="text-2xl font-bold text-foreground mb-1.5">欢迎回来</h1>
          <span>登录你的像素群岛账号，继续生成、管理和复用作品。</span>
        </div>

        <form class="space-y-3" @submit.prevent="submitAuth">
          <div v-if="loginMethod === 'email'">
            <label for="login-email" class="block text-sm font-medium text-foreground mb-1.5">邮箱地址</label>
            <input
              id="login-email"
              v-model="form.email"
              type="email"
              placeholder="your@email.com"
              autocomplete="email"
              class="auth-input w-full px-3.5 py-2.5 bg-input-background border border-border rounded-xl text-sm text-foreground placeholder:text-muted-foreground focus:outline-none focus:ring-2 focus:ring-[var(--ds-focus-ring)] focus:border-[var(--ds-border-focus)] transition-all"
            />
          </div>

          <div v-else-if="loginMethod === 'phone'">
            <label for="login-mobile" class="block text-sm font-medium text-foreground mb-1.5">手机号</label>
            <input
              id="login-mobile"
              v-model="form.mobile"
              type="tel"
              placeholder="请输入手机号"
              autocomplete="tel"
              class="auth-input w-full px-3.5 py-2.5 bg-input-background border border-border rounded-xl text-sm text-foreground placeholder:text-muted-foreground focus:outline-none focus:ring-2 focus:ring-[var(--ds-focus-ring)] focus:border-[var(--ds-border-focus)] transition-all"
            />
          </div>

          <!-- 微信登录后端暂未接入（503），不展示假二维码（2026-06 审查整改） -->
          <div v-else class="flex flex-col items-center justify-center py-8 gap-2 text-center">
            <p class="text-foreground text-sm font-semibold">微信扫码登录即将开放</p>
            <p class="text-muted-foreground text-sm">当前请使用邮箱或手机号登录。</p>
          </div>

          <div v-if="loginMethod !== 'wechat'">
            <label for="login-password" class="block text-sm font-medium text-foreground mb-1.5">{{ loginMethod === 'email' ? '密码' : '验证码 / 密码' }}</label>
            <div class="relative">
              <input
                id="login-password"
                v-model="form.password"
                :type="showPassword ? 'text' : 'password'"
                placeholder="••••••••"
                autocomplete="current-password"
                class="auth-input w-full px-3.5 py-2.5 bg-input-background border border-border rounded-xl text-sm text-foreground placeholder:text-muted-foreground focus:outline-none focus:ring-2 focus:ring-[var(--ds-focus-ring)] focus:border-[var(--ds-border-focus)] transition-all pr-10"
              />
              <button
                type="button"
                :aria-label="showPassword ? '隐藏密码' : '显示密码'"
                :title="showPassword ? '隐藏密码' : '显示密码'"
                class="absolute right-3 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-foreground transition-colors"
                @click="showPassword = !showPassword"
              >
                <EyeOff v-if="showPassword" class="w-4 h-4" />
                <Eye v-else class="w-4 h-4" />
              </button>
            </div>
          </div>

          <div v-if="authSettings.human_verification_enabled && loginMethod !== 'wechat'" class="space-y-2">
            <button
              type="button"
              :disabled="captchaLoading || Boolean(captchaToken)"
              class="w-full flex items-center gap-2.5 border border-border rounded-xl px-4 py-2.5 text-sm text-foreground hover:bg-muted disabled:opacity-70 transition-all"
              @click="loadCaptcha"
            >
              <span class="w-4 h-4 rounded border border-gold-400 shrink-0 flex items-center justify-center">
                <Check v-if="captchaToken" :size="12" aria-hidden="true" />
              </span>
              {{ captchaToken ? '安全验证已完成' : (captchaLoading && !captchaChallenge ? '加载校验题...' : '安全验证 / 点击获取校验题') }}
            </button>
            <div v-if="captchaChallenge && !captchaToken" class="flex items-center gap-2">
              <span class="text-sm text-foreground whitespace-nowrap">{{ captchaChallenge.prompt }}</span>
              <input
                v-model="captchaAnswer"
                type="text"
                inputmode="numeric"
                :placeholder="captchaChallenge.hint || '答案'"
                aria-label="人机校验答案"
                class="auth-input flex-1 min-w-0 px-3 py-2 bg-input-background border border-border rounded-xl text-sm text-foreground placeholder:text-muted-foreground"
                @keydown.enter.prevent="submitCaptcha"
              />
              <button
                type="button"
                class="px-4 py-2 border border-border rounded-xl text-sm text-foreground hover:bg-muted disabled:opacity-50 flex-shrink-0"
                :disabled="captchaLoading || !captchaAnswer.trim()"
                @click="submitCaptcha"
              >
                {{ captchaLoading ? '校验中…' : '确认' }}
              </button>
            </div>
            <p v-if="captchaError" class="text-xs text-destructive" role="alert">{{ captchaError }}</p>
          </div>

          <Transition name="login-err">
            <div v-if="statusError" role="alert" aria-live="polite" class="bg-destructive/10 border border-destructive/20 rounded-xl px-4 py-3 text-sm text-destructive">
              {{ statusError }}
            </div>
          </Transition>

          <button
            v-if="loginMethod !== 'wechat'"
            type="submit"
            :disabled="submitting"
            class="login-cta w-full disabled:opacity-60 disabled:cursor-not-allowed py-3.5 rounded-xl font-semibold transition-colors flex items-center justify-center gap-2"
          >
            <Loader2 v-if="submitting" class="w-4 h-4 animate-spin" />
            {{ submitting ? '登录中...' : '登录' }}
          </button>

          <div v-if="loginMethod !== 'wechat'" class="text-center">
            <button type="button" class="text-xs text-gold-600 dark:text-gold-400 hover:underline" @click="forgotPassword">忘记密码？</button>
          </div>
        </form>

        <div v-if="otherMethods.length" class="relative my-6">
          <div class="absolute inset-0 flex items-center"><div class="w-full border-t border-border" /></div>
          <div class="relative flex justify-center"><span class="text-xs text-muted-foreground bg-background px-3">或</span></div>
        </div>

        <div v-if="otherMethods.length" class="grid grid-cols-2 gap-3">
          <button
            v-for="m in otherMethods"
            :key="m"
            type="button"
            class="login-alt flex items-center justify-center gap-2 border border-border rounded-xl py-2.5 text-sm text-foreground hover:bg-muted hover:border-stone-300 dark:hover:border-stone-600 transition-all"
            @click="loginMethod = m"
          >
            {{ methodLabel[m] }}
          </button>
        </div>

        <p class="text-center text-sm text-muted-foreground mt-7">
          没有账号？
          <NuxtLink to="/register" class="text-gold-600 dark:text-gold-400 hover:underline font-semibold">立即注册</NuxtLink>
        </p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
useHead({ title: '登录' })

import { Eye, EyeOff, ArrowLeft, Loader2, Check } from 'lucide-vue-next'

const router = useRouter()
const { writeToken } = useAuthToken()
const { apiFetch } = useApiClient()
const { publicApiURL } = usePublicApi()
const { notifySuccess, notifyWarning } = useAppFeedback()

const { data: publicConfig } = await useFetch<any>(publicApiURL('/api/public/config'), {
  key: 'login-public-config',
  default: () => ({
    app_name: '像素群岛',
    logo_url: '/brand/pixel-islands-logo.svg',
    operations_settings: { auth: {} }
  }),
  transform: (response) => response.data
})

const loginBrandName = computed(() => normalizeBrandName(publicConfig.value?.app_name))

const authSettings = computed(() => ({
  email_login_enabled: publicConfig.value?.operations_settings?.auth?.email_login_enabled ?? true,
  phone_login_enabled: publicConfig.value?.operations_settings?.auth?.phone_login_enabled ?? true,
  wechat_login_enabled: publicConfig.value?.operations_settings?.auth?.wechat_login_enabled ?? true,
  human_verification_enabled: publicConfig.value?.operations_settings?.auth?.human_verification_enabled ?? true
}))

const form = reactive({ email: '', mobile: '', password: '', email_code: '', sms_code: '' })
const loginMethod = ref<'email' | 'phone' | 'wechat'>('email')
const showPassword = ref(false)
const submitting = ref(false)
const statusError = ref('')
const { captchaToken, captchaLoading, captchaChallenge, captchaAnswer, captchaError, loadCaptcha, submitCaptcha } = useCaptchaChallenge()

const methodLabel: Record<string, string> = { email: '邮箱登录', phone: '手机号登录', wechat: '微信登录' }
const otherMethods = computed(() =>
  (['wechat', 'phone', 'email'] as const).filter(
    (m) => m !== loginMethod.value && (authSettings.value as any)[`${m}_login_enabled`]
  )
)

const gridStyle = {
  backgroundImage:
    'linear-gradient(rgba(255,255,255,1) 1px, transparent 1px), linear-gradient(90deg, rgba(255,255,255,1) 1px, transparent 1px)',
  backgroundSize: '48px 48px'
}

watch(authSettings, (s) => {
  if (loginMethod.value === 'email' && !s.email_login_enabled) loginMethod.value = s.phone_login_enabled ? 'phone' : 'wechat'
  if (loginMethod.value === 'phone' && !s.phone_login_enabled) loginMethod.value = s.email_login_enabled ? 'email' : 'wechat'
  if (loginMethod.value === 'wechat' && !s.wechat_login_enabled) loginMethod.value = s.email_login_enabled ? 'email' : 'phone'
}, { immediate: true })

async function submitAuth() {
  if (loginMethod.value === 'email' && (!form.email || !form.password)) { statusError.value = '请填写邮箱和密码'; return }
  if (loginMethod.value === 'phone' && (!form.mobile || !form.password)) { statusError.value = '请填写手机号和验证码/密码'; return }
  if (authSettings.value.human_verification_enabled && !captchaToken.value) { statusError.value = '请先完成人机校验'; return }
  statusError.value = ''
  const path = loginMethod.value === 'phone'
    ? '/api/auth/login/phone'
    : loginMethod.value === 'wechat'
      ? '/api/auth/login/wechat'
      : '/api/auth/login/email'
  submitting.value = true
  try {
    const response = await apiFetch<any>(path, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: { ...form, captcha_token: captchaToken.value }
    })
    const loginData = response.data?.login || response.data
    writeToken(loginData.access_token)
    notifySuccess('登录成功')
    await router.push('/workspace')
  } catch (error: any) {
    statusError.value = error?.data?.message || error?.message || '登录失败，请检查账号信息后重试。'
    captchaToken.value = ''
  } finally {
    submitting.value = false
  }
}

async function forgotPassword() {
  if (loginMethod.value === 'email' && !form.email.trim()) { notifyWarning('请先填写邮箱'); return }
  if (loginMethod.value === 'phone' && !form.mobile.trim()) { notifyWarning('请先填写手机号'); return }
  if (authSettings.value.human_verification_enabled && !captchaToken.value) { notifyWarning('请先完成人机校验'); return }
  try {
    await apiFetch('/api/auth/forgot-password', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: { ...form, account: loginMethod.value === 'email' ? form.email : form.mobile, captcha_token: captchaToken.value }
    })
    notifySuccess('重置验证码已发送')
  } catch {
    // apiFetch 已弹出错误提示，这里吞掉异常避免未捕获 Promise 报错
  }
  captchaToken.value = ''
}
</script>

<style scoped>
/* 深色品牌区标题：盖过全局浅色主题对 h1-h6 的 !important 强制色 */
.login-headline { color: #fff !important; }
.auth-form-side {
  background:
    radial-gradient(circle at 82% 18%, color-mix(in srgb, var(--ds-accent) 8%, transparent), transparent 34%),
    linear-gradient(180deg, color-mix(in srgb, var(--ds-bg) 92%, var(--ds-surface)), var(--ds-bg));
}
.auth-card-shell {
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  background: color-mix(in srgb, var(--ds-surface) 92%, transparent);
  padding: 28px;
  box-shadow: 0 18px 48px color-mix(in srgb, var(--ds-heading) 7%, transparent);
}
.auth-title-block {
  margin-bottom: 28px;
}
.auth-title-block p {
  margin: 0 0 8px;
  color: var(--ds-accent);
  font-size: 11px;
  font-weight: 760;
  letter-spacing: .12em;
}
.auth-title-block h1 {
  margin-bottom: 6px !important;
  line-height: 1.16;
}
.auth-title-block span {
  display: block;
  color: var(--ds-muted);
  font-size: 14px;
  line-height: 1.65;
}
.auth-input {
  min-height: 44px;
}
.login-feat {
  display: inline-flex; align-items: center; justify-content: center;
  width: 20px; height: 20px; flex: 0 0 auto;
  border-radius: 999px;
  background: rgba(205, 166, 78, 0.1);
  color: #EBD08A;
  border: 1px solid rgba(205, 166, 78, 0.22);
}
.login-glow {
  animation: login-glow 7s ease-in-out infinite;
}
@keyframes login-glow {
  0%, 100% { transform: scale(1); opacity: 0.06; }
  50% { transform: scale(1.08); opacity: 0.1; }
}

.login-rise {
  animation: login-rise 0.55s cubic-bezier(0.16, 1, 0.3, 1) both;
}
@keyframes login-rise {
  from { opacity: 0; transform: translateX(24px); }
  to { opacity: 1; transform: translateX(0); }
}

.login-logo { transition: transform 0.2s ease; }
.login-logo:hover { transform: scale(1.1) rotate(8deg); }

.login-cta {
  min-height: 52px;
  background: var(--ds-primary);
  color: var(--ds-primary-text);
  transition: background-color var(--ds-motion) var(--ds-ease), color var(--ds-motion) var(--ds-ease);
}
.login-cta:hover:not(:disabled) { background: var(--ds-primary-hover); }
.login-cta:active:not(:disabled) { transform: scale(0.98); }
.login-alt { transition: background-color var(--ds-motion) var(--ds-ease), border-color var(--ds-motion) var(--ds-ease); }

@media (max-width: 640px) {
  .auth-card-shell {
    border: 0;
    background: transparent;
    box-shadow: none;
    padding: 0;
  }
}

.login-err-enter-active, .login-err-leave-active { transition: opacity var(--ds-motion) var(--ds-ease), transform var(--ds-motion) var(--ds-ease); }
.login-err-enter-from, .login-err-leave-to { opacity: 0; transform: translateY(-8px); }
</style>

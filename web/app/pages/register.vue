<template>
  <div v-if="success" class="fx min-h-screen bg-background flex items-center justify-center p-8">
    <div class="text-center max-w-sm">
      <div class="w-16 h-16 rounded-full bg-green-100 dark:bg-green-900/30 flex items-center justify-center mx-auto mb-5">
        <Check class="w-8 h-8 text-green-600 dark:text-green-400" />
      </div>
      <h2 class="text-xl font-bold text-foreground mb-2">注册成功！</h2>
      <p class="text-muted-foreground mb-1">欢迎加入像素工坊，已赠送 100 积分</p>
      <p class="text-sm text-muted-foreground">正在跳转到工作台...</p>
    </div>
  </div>

  <div v-else class="fx min-h-screen bg-background flex">
    <!-- 左品牌区 -->
    <div class="hidden lg:flex lg:w-1/2 bg-stone-900 dark:bg-stone-950 flex-col p-12 justify-between relative overflow-hidden">
      <div class="absolute inset-0 bg-gradient-to-br from-gold-900/20 to-transparent" />
      <div class="relative">
        <AppBrand to="/" dark :name="publicConfig?.app_name || '像素工坊'" />
      </div>
      <div class="relative space-y-5">
        <div class="text-white/80 text-lg font-medium">注册即可获得</div>
        <div v-for="benefit in benefits" :key="benefit" class="flex items-center gap-3">
          <div class="w-5 h-5 rounded-full bg-gold-600 flex items-center justify-center flex-shrink-0">
            <Check class="w-3 h-3 text-white" />
          </div>
          <span class="text-white/90 text-sm">{{ benefit }}</span>
        </div>
      </div>
    </div>

    <!-- 右表单区 -->
    <div class="auth-form-side flex-1 flex items-center justify-center p-8 overflow-y-auto">
      <div class="auth-card-shell w-full max-w-md py-8 register-rise">
        <NuxtLink to="/" class="inline-flex items-center gap-2 text-sm text-muted-foreground hover:text-foreground transition-colors mb-8">
          <ArrowLeft class="w-4 h-4" />
          返回首页
        </NuxtLink>

        <div class="auth-title-block">
          <p>CREATE ACCOUNT</p>
          <h1 class="text-2xl font-bold text-foreground mb-2">创建账号</h1>
          <span>注册即赠 100 积分，先跑通图片生成、修复、放大和作品管理。</span>
        </div>

        <form class="space-y-4" @submit.prevent="handleSubmit">
          <div>
            <label for="reg-name" class="block text-sm font-medium text-foreground mb-1.5">姓名</label>
            <input
              id="reg-name"
              v-model="form.name"
              type="text"
              placeholder="你的姓名"
              :aria-describedby="errors.name ? 'reg-name-error' : undefined"
              :class="['auth-input w-full px-3.5 py-2.5 bg-input-background border rounded-lg text-sm text-foreground placeholder:text-muted-foreground focus:outline-none focus:ring-2 focus:ring-gold-400/50 focus:border-gold-400 transition-all', errors.name ? 'border-destructive' : 'border-border']"
            />
            <p v-if="errors.name" id="reg-name-error" class="text-xs text-destructive mt-1">{{ errors.name }}</p>
          </div>

          <div>
            <label for="reg-email" class="block text-sm font-medium text-foreground mb-1.5">邮箱地址</label>
            <input
              id="reg-email"
              v-model="form.email"
              type="email"
              placeholder="your@email.com"
              :aria-describedby="errors.email ? 'reg-email-error' : undefined"
              :class="['auth-input w-full px-3.5 py-2.5 bg-input-background border rounded-lg text-sm text-foreground placeholder:text-muted-foreground focus:outline-none focus:ring-2 focus:ring-gold-400/50 focus:border-gold-400 transition-all', errors.email ? 'border-destructive' : 'border-border']"
            />
            <p v-if="errors.email" id="reg-email-error" class="text-xs text-destructive mt-1">{{ errors.email }}</p>
          </div>

          <div>
            <label for="reg-phone" class="block text-sm font-medium text-foreground mb-1.5">手机号</label>
            <div class="flex gap-2">
              <input
                id="reg-phone"
                v-model="form.phone"
                type="tel"
                placeholder="13xxxxxxxxx"
                :aria-describedby="errors.phone ? 'reg-phone-error' : undefined"
                :class="['auth-input flex-1 px-3.5 py-2.5 bg-input-background border rounded-lg text-sm text-foreground placeholder:text-muted-foreground focus:outline-none focus:ring-2 focus:ring-gold-400/50 focus:border-gold-400 transition-all', errors.phone ? 'border-destructive' : 'border-border']"
              />
              <button
                type="button"
                :disabled="codeCountdown > 0"
                class="px-4 py-2.5 border border-border rounded-lg text-sm text-foreground hover:bg-muted disabled:opacity-50 disabled:cursor-not-allowed whitespace-nowrap transition-colors flex-shrink-0"
                @click="sendCode"
              >
                {{ codeCountdown > 0 ? `${codeCountdown}s` : '发送验证码' }}
              </button>
            </div>
            <p v-if="errors.phone" id="reg-phone-error" class="text-xs text-destructive mt-1">{{ errors.phone }}</p>
          </div>

          <div v-if="codeSent">
            <label for="reg-code" class="block text-sm font-medium text-foreground mb-1.5">验证码</label>
            <input
              id="reg-code"
              v-model="form.code"
              type="text"
              placeholder="输入 6 位验证码"
              class="auth-input w-full px-3.5 py-2.5 bg-input-background border border-border rounded-lg text-sm text-foreground placeholder:text-muted-foreground focus:outline-none focus:ring-2 focus:ring-gold-400/50 focus:border-gold-400 transition-all"
            />
          </div>

          <div>
            <label for="reg-password" class="block text-sm font-medium text-foreground mb-1.5">密码</label>
            <div class="relative">
              <input
                id="reg-password"
                v-model="form.password"
                :type="showPassword ? 'text' : 'password'"
                placeholder="至少 8 位字符"
                :aria-describedby="errors.password ? 'reg-password-error' : undefined"
                :class="['auth-input w-full px-3.5 py-2.5 bg-input-background border rounded-lg text-sm text-foreground placeholder:text-muted-foreground focus:outline-none focus:ring-2 focus:ring-gold-400/50 focus:border-gold-400 transition-all pr-10', errors.password ? 'border-destructive' : 'border-border']"
              />
              <button type="button" :aria-label="showPassword ? '隐藏密码' : '显示密码'" :title="showPassword ? '隐藏密码' : '显示密码'" class="absolute right-3 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-foreground" @click="showPassword = !showPassword">
                <EyeOff v-if="showPassword" class="w-4 h-4" />
                <Eye v-else class="w-4 h-4" />
              </button>
            </div>
            <p v-if="errors.password" id="reg-password-error" class="text-xs text-destructive mt-1">{{ errors.password }}</p>
          </div>

          <div class="flex items-start gap-2.5">
            <input id="agree" v-model="form.agree" type="checkbox" :aria-describedby="errors.agree ? 'reg-agree-error' : undefined" class="mt-0.5 rounded border-border accent-gold-600" />
            <label for="agree" class="text-sm text-muted-foreground leading-relaxed">
              我已阅读并同意
              <NuxtLink to="/terms" target="_blank" rel="noopener noreferrer" class="text-gold-600 dark:text-gold-400 hover:underline">用户协议</NuxtLink>
              和
              <NuxtLink to="/privacy" target="_blank" rel="noopener noreferrer" class="text-gold-600 dark:text-gold-400 hover:underline">隐私政策</NuxtLink>
            </label>
          </div>
          <p v-if="errors.agree" id="reg-agree-error" class="text-xs text-destructive">{{ errors.agree }}</p>

          <button
            v-if="authSettings.human_verification_enabled"
            type="button"
            :disabled="captchaLoading || Boolean(captchaToken)"
            class="w-full flex items-center gap-2.5 border border-border rounded-lg px-4 py-2.5 text-sm text-foreground hover:bg-muted disabled:opacity-70 transition-all"
            @click="verifyCaptcha"
          >
            <span class="w-4 h-4 rounded border border-gold-400 shrink-0 flex items-center justify-center">
              <Check v-if="captchaToken" :size="12" aria-hidden="true" />
            </span>
            {{ captchaToken ? '安全验证已完成' : (captchaLoading ? '校验中...' : '安全验证 / 点击完成人机校验') }}
          </button>
          <p v-if="errors.captcha" class="text-xs text-destructive">{{ errors.captcha }}</p>

          <button
            type="submit"
            :disabled="loading"
            class="register-cta w-full bg-gold-600 hover:bg-gold-700 disabled:opacity-60 disabled:cursor-not-allowed text-white py-2.5 rounded-lg font-medium transition-colors flex items-center justify-center gap-2 mt-2"
          >
            <Loader2 v-if="loading" class="w-4 h-4 animate-spin" />
            {{ loading ? '注册中...' : '创建账号' }}
          </button>
        </form>

        <p class="text-center text-sm text-muted-foreground mt-6">
          已有账号？
          <NuxtLink to="/login" class="text-gold-600 dark:text-gold-400 hover:underline font-medium">立即登录</NuxtLink>
        </p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { Eye, EyeOff, ArrowLeft, Loader2, Check } from 'lucide-vue-next'

const router = useRouter()
const { writeToken } = useAuthToken()
const { apiFetch } = useApiClient()
const { publicApiURL } = usePublicApi()
const { notifySuccess, notifyWarning } = useAppFeedback()

const { data: publicConfig } = await useFetch<any>(publicApiURL('/api/public/config'), {
  key: 'register-public-config',
  default: () => ({ app_name: '像素工坊', operations_settings: { auth: {} } }),
  transform: (response) => response.data
})

const authSettings = computed(() => ({
  human_verification_enabled: publicConfig.value?.operations_settings?.auth?.human_verification_enabled ?? true
}))

const benefits = ['100 积分免费体验', '6 大行业场景预设', '图像 / 视频 / 代码生成', '完整工作台功能']

const form = reactive({ name: '', email: '', phone: '', code: '', password: '', agree: false })
const errors = ref<Record<string, string>>({})
const showPassword = ref(false)
const loading = ref(false)
const success = ref(false)
const codeSent = ref(false)
const codeCountdown = ref(0)
const captchaToken = ref('')
const captchaLoading = ref(false)
let codeTimer: ReturnType<typeof setInterval> | null = null

function sendCode() {
  if (!form.phone) { errors.value = { ...errors.value, phone: '请输入手机号' }; return }
  errors.value = { ...errors.value, phone: '' }
  codeSent.value = true
  codeCountdown.value = 60
  notifySuccess('验证码已发送')
  codeTimer = setInterval(() => {
    codeCountdown.value -= 1
    if (codeCountdown.value <= 0 && codeTimer) { clearInterval(codeTimer); codeTimer = null }
  }, 1000)
}

onBeforeUnmount(() => { if (codeTimer) clearInterval(codeTimer) })

async function handleSubmit() {
  const e: Record<string, string> = {}
  if (!form.name) e.name = '请输入姓名'
  if (!form.email) e.email = '请输入邮箱'
  if (!form.phone) e.phone = '请输入手机号'
  if (!form.password || form.password.length < 8) e.password = '密码至少 8 位'
  if (!form.agree) e.agree = '请同意用户协议'
  if (authSettings.value.human_verification_enabled && !captchaToken.value) e.captcha = '请先完成人机校验'
  errors.value = e
  if (Object.keys(e).length > 0) return

  loading.value = true
  try {
    const response = await apiFetch<any>('/api/auth/register', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: {
        nickname: form.name,
        email: form.email,
        mobile: form.phone,
        password: form.password,
        sms_code: form.code,
        captcha_token: captchaToken.value
      }
    })
    const loginData = response.data?.login || response.data
    if (loginData?.access_token) writeToken(loginData.access_token)
    success.value = true
    setTimeout(() => router.push('/workspace'), 1500)
  } catch (error: any) {
    errors.value = { password: error?.data?.message || error?.message || '注册失败，请稍后重试' }
    captchaToken.value = ''
    notifyWarning('注册失败')
  } finally {
    loading.value = false
  }
}

async function verifyCaptcha() {
  captchaLoading.value = true
  try {
    const config = await apiFetch<any>('/api/auth/captcha/config', { toast: false })
    const challenge = config.data || {}
    const answer = process.client ? window.prompt(challenge.prompt || '请输入验证码') : ''
    if (!answer) return
    const result = await apiFetch<any>('/api/auth/captcha/verify', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: { challenge_id: challenge.challenge_id, answer },
      toast: false
    })
    captchaToken.value = result.data?.captcha_token || ''
    errors.value = { ...errors.value, captcha: captchaToken.value ? '' : '人机校验失败，请重试' }
  } catch (error: any) {
    errors.value = { ...errors.value, captcha: error?.data?.message || error?.message || '人机校验失败，请重试' }
  } finally {
    captchaLoading.value = false
  }
}
</script>

<style scoped>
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
.register-rise { animation: register-rise 0.5s cubic-bezier(0.16, 1, 0.3, 1) both; }
@keyframes register-rise {
  from { opacity: 0; transform: translateY(14px); }
  to { opacity: 1; transform: translateY(0); }
}
.register-cta { transition: transform 0.15s ease, background-color 0.2s ease; }
.register-cta:hover:not(:disabled) { transform: translateY(-1px); }
.register-cta:active:not(:disabled) { transform: scale(0.98); }

@media (max-width: 640px) {
  .auth-card-shell {
    border: 0;
    background: transparent;
    box-shadow: none;
    padding: 0;
  }
}
</style>

<template>
  <div class="setup-page">
    <main class="setup-shell" aria-labelledby="setup-title">
      <section class="setup-intro">
        <div class="setup-intro__top">
          <AppBrand :name="form.app_name || '像素群岛'" to="/" />
          <span class="setup-badge">本地部署</span>
        </div>
        <p class="setup-eyebrow">DEPLOYMENT WIZARD</p>
        <h1 id="setup-title">系统初始化向导</h1>
        <p class="setup-copy">
          完成数据库、缓存、站点信息和管理员账号配置，让平台进入可管理状态。
        </p>

        <div class="setup-status">
          <span class="setup-status__dot" />
          <div>
            <strong>{{ currentTitle }}</strong>
            <p>{{ currentHint }}</p>
          </div>
        </div>

        <ol class="setup-steps" aria-label="初始化步骤">
          <li
            v-for="(s, i) in stepLabels"
            :key="s"
            :class="{ 'is-active': i === step, 'is-done': i < step }"
            :aria-current="i === step ? 'step' : undefined"
          >
            <span class="setup-step__icon">
              <Check v-if="i < step" :size="14" aria-hidden="true" />
              <span v-else>{{ i + 1 }}</span>
            </span>
            <span>{{ s }}</span>
          </li>
        </ol>

        <div class="setup-note">
          <ShieldCheck :size="17" aria-hidden="true" />
          <span>密钥与连接信息只写入服务器本地配置，不会上传到外部服务。</span>
        </div>
      </section>

      <section class="setup-card">
        <Transition name="setup-fade" mode="out-in">
          <!-- 0 欢迎 -->
          <section v-if="step === 0" key="welcome" class="setup-body">
            <div class="setup-section-head">
              <span class="setup-section-icon"><Rocket :size="20" aria-hidden="true" /></span>
              <div>
                <p class="setup-kicker">WELCOME</p>
                <h2>欢迎使用 {{ form.app_name || '像素群岛' }}</h2>
              </div>
            </div>
            <p class="setup-muted">按顺序完成以下配置。生产环境建议使用 PostgreSQL，并在初始化完成后重启服务。</p>
            <ul class="setup-list">
              <li v-for="item in welcomeItems" :key="item.title">
                <span><component :is="item.icon" :size="16" aria-hidden="true" /></span>
                <div>
                  <strong>{{ item.title }}</strong>
                  <p>{{ item.text }}</p>
                </div>
              </li>
            </ul>
          </section>

          <!-- 1 数据库 -->
          <section v-else-if="step === 1" key="database" class="setup-body">
            <div class="setup-section-head">
              <span class="setup-section-icon"><Database :size="20" aria-hidden="true" /></span>
              <div>
                <p class="setup-kicker">DATABASE</p>
                <h2>数据库连接</h2>
              </div>
            </div>
            <div class="setup-field setup-field--wide">
              <label for="setup-storage-driver">存储驱动</label>
              <select id="setup-storage-driver" v-model="form.storage_driver" class="setup-input">
                <option value="postgres">PostgreSQL（推荐 / 生产必选）</option>
                <option value="json">本地 JSON（仅开发体验）</option>
              </select>
            </div>
            <template v-if="form.storage_driver === 'postgres'">
              <div class="setup-grid">
                <div class="setup-field"><label for="setup-db-host">主机</label><input id="setup-db-host" v-model="form.db.host" class="setup-input" placeholder="postgres" /></div>
                <div class="setup-field"><label for="setup-db-port">端口</label><input id="setup-db-port" v-model="form.db.port" class="setup-input" placeholder="5432" /></div>
                <div class="setup-field"><label for="setup-db-name">数据库名</label><input id="setup-db-name" v-model="form.db.name" class="setup-input" placeholder="image_site" /></div>
                <div class="setup-field"><label for="setup-db-user">用户名</label><input id="setup-db-user" v-model="form.db.user" class="setup-input" placeholder="image_site" /></div>
                <div class="setup-field"><label for="setup-db-password">密码</label><input id="setup-db-password" v-model="form.db.password" type="password" class="setup-input" autocomplete="new-password" /></div>
                <div class="setup-field"><label for="setup-db-ssl">SSL</label>
                  <select id="setup-db-ssl" v-model="form.db.ssl_mode" class="setup-input"><option value="disable">disable</option><option value="require">require</option></select>
                </div>
              </div>
              <div class="setup-inline">
                <button class="setup-btn setup-btn--secondary" type="button" :disabled="testing" @click="testDB">
                  <Loader2 v-if="testing" :size="15" class="setup-spin" aria-hidden="true" />
                  <PlugZap v-else :size="15" aria-hidden="true" />
                  {{ testing ? '测试中' : '测试连接' }}
                </button>
                <p v-if="dbResult" class="setup-result" :class="dbResult.ok ? 'is-ok' : 'is-bad'" role="status">
                  <CheckCircle2 v-if="dbResult.ok" :size="15" aria-hidden="true" />
                  <AlertTriangle v-else :size="15" aria-hidden="true" />
                  {{ dbResult.message }}
                </p>
              </div>
            </template>
            <p v-else class="setup-muted">本地 JSON 模式开箱即用，无需数据库；仅适合开发体验，不建议上线使用。</p>
          </section>

          <!-- 2 Redis -->
          <section v-else-if="step === 2" key="redis" class="setup-body">
            <div class="setup-section-head">
              <span class="setup-section-icon"><Bolt :size="20" aria-hidden="true" /></span>
              <div>
                <p class="setup-kicker">CACHE</p>
                <h2>Redis 缓存 <small>可选</small></h2>
              </div>
            </div>
            <div class="setup-field"><label for="setup-redis-addr">地址</label><input id="setup-redis-addr" v-model="form.redis.addr" class="setup-input" placeholder="redis:6379（留空跳过）" /></div>
            <div class="setup-field"><label for="setup-redis-password">密码</label><input id="setup-redis-password" v-model="form.redis.password" type="password" class="setup-input" placeholder="无则留空" autocomplete="new-password" /></div>
            <div class="setup-inline">
              <button class="setup-btn setup-btn--secondary" type="button" :disabled="testing || !form.redis.addr" @click="testRedis">
                <Loader2 v-if="testing" :size="15" class="setup-spin" aria-hidden="true" />
                <PlugZap v-else :size="15" aria-hidden="true" />
                {{ testing ? '测试中' : '测试连接' }}
              </button>
              <p v-if="redisResult" class="setup-result" :class="redisResult.ok ? 'is-ok' : 'is-bad'" role="status">
                <CheckCircle2 v-if="redisResult.ok" :size="15" aria-hidden="true" />
                <AlertTriangle v-else :size="15" aria-hidden="true" />
                {{ redisResult.message }}
              </p>
            </div>
          </section>

          <!-- 3 站点 -->
          <section v-else-if="step === 3" key="site" class="setup-body">
            <div class="setup-section-head">
              <span class="setup-section-icon"><Settings2 :size="20" aria-hidden="true" /></span>
              <div>
                <p class="setup-kicker">SITE INFO</p>
                <h2>站点信息</h2>
              </div>
            </div>
            <div class="setup-field"><label for="setup-app-name">站点名称</label><input id="setup-app-name" v-model="form.app_name" class="setup-input" placeholder="像素群岛" /></div>
            <div class="setup-field"><label for="setup-web-url">站点访问地址</label><input id="setup-web-url" v-model="form.web_base_url" class="setup-input" placeholder="https://你的域名" /></div>
            <div class="setup-field"><label for="setup-api-url">API 地址</label><input id="setup-api-url" v-model="form.public_base_url" class="setup-input" placeholder="https://api.你的域名" /></div>
          </section>

          <!-- 4 管理员 -->
          <section v-else-if="step === 4" key="admin" class="setup-body">
            <div class="setup-section-head">
              <span class="setup-section-icon"><UserRoundCog :size="20" aria-hidden="true" /></span>
              <div>
                <p class="setup-kicker">ADMIN</p>
                <h2>管理员账号</h2>
              </div>
            </div>
            <div class="setup-field"><label for="setup-admin-email">邮箱</label><input id="setup-admin-email" v-model="form.admin_email" class="setup-input" placeholder="admin@你的域名" autocomplete="email" /></div>
            <div class="setup-field"><label for="setup-admin-mobile">手机号（可选）</label><input id="setup-admin-mobile" v-model="form.admin_mobile" class="setup-input" autocomplete="tel" /></div>
            <div class="setup-field"><label for="setup-admin-password">密码（至少 8 位）</label><input id="setup-admin-password" v-model="form.admin_password" type="password" class="setup-input" autocomplete="new-password" /></div>
            <div class="setup-field"><label for="setup-admin-password2">确认密码</label><input id="setup-admin-password2" v-model="adminPassword2" type="password" class="setup-input" autocomplete="new-password" /></div>
          </section>

          <!-- 5 完成 -->
          <section v-else key="done" class="setup-body setup-done">
            <div class="setup-check"><Check :size="30" aria-hidden="true" /></div>
            <p class="setup-kicker">READY</p>
            <h2>初始化完成</h2>
            <p class="setup-muted">{{ doneMessage }}</p>
            <NuxtLink class="setup-btn setup-btn--primary" to="/login">前往登录</NuxtLink>
          </section>
        </Transition>

        <footer v-if="step < 5" class="setup-foot">
          <button v-if="step > 0" class="setup-btn setup-btn--ghost" type="button" @click="step--">
            <ArrowLeft :size="15" aria-hidden="true" />
            上一步
          </button>
          <span class="setup-spacer" />
          <button v-if="step < 4" class="setup-btn setup-btn--primary" type="button" @click="next">
            下一步
            <ArrowRight :size="15" aria-hidden="true" />
          </button>
          <button v-else class="setup-btn setup-btn--primary" type="button" :disabled="submitting" @click="complete">
            <Loader2 v-if="submitting" :size="15" class="setup-spin" aria-hidden="true" />
            {{ submitting ? '初始化中' : '完成初始化' }}
          </button>
        </footer>
        <Transition name="setup-fade">
          <p v-if="errorMsg" class="setup-result is-bad setup-error" role="alert" aria-live="polite">
            <AlertTriangle :size="15" aria-hidden="true" />
            {{ errorMsg }}
          </p>
        </Transition>
      </section>
    </main>
  </div>
</template>

<script setup lang="ts">
import {
  AlertTriangle,
  ArrowLeft,
  ArrowRight,
  Bolt,
  Check,
  CheckCircle2,
  Database,
  Loader2,
  PlugZap,
  Rocket,
  Settings2,
  ShieldCheck,
  UserRoundCog
} from 'lucide-vue-next'

definePageMeta({ layout: false })
const { apiFetch } = useApiClient()

const stepLabels = ['欢迎', '数据库', 'Redis', '站点', '管理员', '完成']
const step = ref(0)
const testing = ref(false)
const submitting = ref(false)
const dbResult = ref<any>(null)
const redisResult = ref<any>(null)
const errorMsg = ref('')
const doneMessage = ref('现在可以用管理员账号登录。')
const adminPassword2 = ref('')

const form = reactive({
  storage_driver: 'postgres',
  app_name: '像素群岛',
  public_base_url: '',
  web_base_url: '',
  db: { host: 'postgres', port: '5432', name: 'image_site', user: 'image_site', password: '', ssl_mode: 'disable' },
  redis: { addr: '', password: '', db: '0' },
  admin_email: '',
  admin_mobile: '',
  admin_password: ''
})

const stepHints = [
  '确认全新环境并了解初始化流程。',
  '连接生产数据库，保证业务数据可持久化。',
  '配置缓存能力；没有 Redis 时可以跳过。',
  '写入站点名称和访问地址。',
  '创建第一个管理员账号。',
  '初始化完成，可以进入登录页。'
]

const currentTitle = computed(() => stepLabels[step.value] || '初始化')
const currentHint = computed(() => stepHints[step.value] || stepHints[0])

const welcomeItems = [
  { title: '环境检查', text: '确认当前实例需要进入安装流程。', icon: ShieldCheck },
  { title: '数据库连接', text: '推荐使用 PostgreSQL，生产环境必须持久化。', icon: Database },
  { title: '缓存配置', text: 'Redis 可提升任务和会话性能，可稍后补充。', icon: Bolt },
  { title: '管理员账号', text: '创建第一个后台管理员，用于后续配置。', icon: UserRoundCog }
]

onMounted(async () => {
  try {
    const res = await apiFetch<any>('/api/setup/status', { toast: false })
    if (res.data?.completed) { await navigateTo('/login'); return }
    const sug = res.data?.suggested || {}
    form.db.host = sug.db_host || form.db.host
    form.db.port = sug.db_port || form.db.port
    form.db.name = sug.db_name || form.db.name
    form.db.user = sug.db_user || form.db.user
    form.redis.addr = sug.redis_addr || form.redis.addr
  } catch { /* 向导态下其它接口被网关拦，忽略 */ }
})

async function testDB() {
  testing.value = true; dbResult.value = null
  try {
    const res = await apiFetch<any>('/api/setup/test-database', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: form.db, toast: false })
    dbResult.value = res.data
  } catch (e: any) { dbResult.value = { ok: false, message: e?.data?.message || '连接失败' } } finally { testing.value = false }
}
async function testRedis() {
  testing.value = true; redisResult.value = null
  try {
    const res = await apiFetch<any>('/api/setup/test-redis', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: form.redis, toast: false })
    redisResult.value = res.data
  } catch (e: any) { redisResult.value = { ok: false, message: e?.data?.message || '连接失败' } } finally { testing.value = false }
}

function next() {
  errorMsg.value = ''
  if (step.value === 1 && form.storage_driver === 'postgres' && !(dbResult.value && dbResult.value.ok)) {
    errorMsg.value = '请先测试数据库连接并确保成功'; return
  }
  step.value++
}

async function complete() {
  errorMsg.value = ''
  if (!form.admin_email && !form.admin_mobile) { errorMsg.value = '请填写管理员邮箱或手机号'; return }
  if (form.admin_password.length < 8) { errorMsg.value = '管理员密码至少 8 位'; return }
  if (form.admin_password !== adminPassword2.value) { errorMsg.value = '两次密码不一致'; return }
  submitting.value = true
  try {
    const res = await apiFetch<any>('/api/setup/complete', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: form, toast: false })
    doneMessage.value = res.data?.message || '初始化完成。'
    step.value = 5
  } catch (e: any) {
    errorMsg.value = e?.data?.message || '初始化失败，请检查配置'
  } finally { submitting.value = false }
}
</script>

<style scoped>
.setup-page {
  min-height: 100vh;
  padding: clamp(18px, 3.5vw, 44px);
  display: grid;
  place-items: center;
  background:
    radial-gradient(circle at 16% 10%, color-mix(in srgb, var(--ds-accent) 9%, transparent), transparent 30%),
    radial-gradient(circle at 88% 86%, color-mix(in srgb, var(--ds-accent) 7%, transparent), transparent 28%),
    linear-gradient(180deg, var(--ds-bg-soft), var(--ds-bg));
  color: var(--ds-text);
}

.setup-shell {
  width: min(1120px, 100%);
  display: grid;
  grid-template-columns: minmax(300px, 0.9fr) minmax(0, 1.12fr);
  gap: 18px;
  align-items: stretch;
}

.setup-intro,
.setup-card {
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  background: color-mix(in srgb, var(--ds-surface) 90%, transparent);
  box-shadow: var(--ds-shadow-lg);
  backdrop-filter: blur(18px);
}

.setup-intro {
  position: relative;
  overflow: hidden;
  padding: clamp(22px, 3vw, 34px);
}

.setup-intro::before {
  content: "";
  position: absolute;
  inset: 0;
  pointer-events: none;
  background:
    linear-gradient(color-mix(in srgb, var(--ds-heading) 3%, transparent) 1px, transparent 1px),
    linear-gradient(90deg, color-mix(in srgb, var(--ds-heading) 3%, transparent) 1px, transparent 1px);
  background-size: 42px 42px;
  mask-image: linear-gradient(180deg, black, transparent 80%);
  opacity: 0.72;
}

.setup-intro > * {
  position: relative;
  z-index: 1;
}

.setup-intro__top,
.setup-section-head,
.setup-inline,
.setup-foot,
.setup-result {
  display: flex;
  align-items: center;
}

.setup-intro__top {
  justify-content: space-between;
  gap: 16px;
  margin-bottom: clamp(36px, 7vw, 72px);
}

.setup-badge {
  flex: 0 0 auto;
  border: 1px solid var(--ds-border);
  border-radius: 999px;
  padding: 5px 10px;
  background: var(--ds-accent-soft);
  color: var(--ds-accent-strong);
  font-size: 12px;
  font-weight: 720;
}

.setup-eyebrow,
.setup-kicker {
  margin: 0 0 8px;
  color: var(--ds-accent) !important;
  font-size: 11px;
  font-weight: 760;
  letter-spacing: 0.1em !important;
}

.setup-intro h1 {
  margin: 0;
  color: var(--ds-heading) !important;
  font-size: clamp(32px, 4vw, 52px);
  font-weight: 780;
  line-height: 1.08;
  letter-spacing: 0.02em !important;
}

.setup-copy,
.setup-muted {
  color: var(--ds-muted) !important;
  font-size: 14px;
  line-height: 1.7;
}

.setup-copy {
  max-width: 410px;
  margin: 16px 0 0;
}

.setup-status {
  display: flex;
  gap: 12px;
  align-items: flex-start;
  margin-top: 28px;
  padding: 14px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  background: color-mix(in srgb, var(--ds-surface) 72%, transparent);
}

.setup-status__dot {
  width: 10px;
  height: 10px;
  margin-top: 5px;
  border-radius: 999px;
  background: var(--ds-accent);
  box-shadow: 0 0 0 5px var(--ds-accent-soft);
}

.setup-status strong,
.setup-list strong {
  display: block;
  color: var(--ds-heading) !important;
  font-size: 14px;
  font-weight: 760;
}

.setup-status p,
.setup-list p {
  margin: 3px 0 0;
  color: var(--ds-muted) !important;
  font-size: 12px;
  line-height: 1.55;
}

.setup-steps {
  display: grid;
  gap: 8px;
  margin: 24px 0 0;
  padding: 0;
  list-style: none;
}

.setup-steps li {
  display: flex;
  align-items: center;
  gap: 10px;
  min-height: 40px;
  padding: 8px 10px;
  border: 1px solid transparent;
  border-radius: var(--ds-radius-control);
  color: var(--ds-muted) !important;
  font-size: 13px;
  font-weight: 680;
  transition:
    background var(--ds-motion-fast) var(--ds-ease),
    border-color var(--ds-motion-fast) var(--ds-ease),
    color var(--ds-motion-fast) var(--ds-ease);
}

.setup-steps li.is-active {
  border-color: color-mix(in srgb, var(--ds-accent) 38%, var(--ds-border));
  background: var(--ds-accent-soft);
  color: var(--ds-heading) !important;
}

.setup-steps li.is-done {
  color: var(--ds-heading) !important;
}

.setup-step__icon,
.setup-section-icon,
.setup-list li > span,
.setup-check {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: 0 0 auto;
}

.setup-step__icon {
  width: 24px;
  height: 24px;
  border-radius: 8px;
  border: 1px solid var(--ds-border);
  background: var(--ds-surface);
  color: var(--ds-muted);
  font-size: 12px;
  font-weight: 760;
}

.setup-steps li.is-active .setup-step__icon,
.setup-steps li.is-done .setup-step__icon {
  border-color: color-mix(in srgb, var(--ds-accent) 42%, var(--ds-border));
  background: var(--ds-accent);
  color: var(--ds-primary-text);
}

.setup-note {
  display: flex;
  gap: 9px;
  align-items: flex-start;
  margin-top: 26px;
  color: var(--ds-muted) !important;
  font-size: 12px;
  line-height: 1.65;
}

.setup-note svg {
  color: var(--ds-accent);
  margin-top: 1px;
}

.setup-card {
  min-height: 620px;
  display: flex;
  flex-direction: column;
  padding: clamp(22px, 3vw, 34px);
}

.setup-body {
  flex: 1;
}

.setup-section-head {
  gap: 12px;
  margin-bottom: 22px;
}

.setup-section-icon {
  width: 44px;
  height: 44px;
  border-radius: var(--ds-radius-control);
  background: var(--ds-accent-soft);
  color: var(--ds-accent);
}

.setup-section-head h2 {
  margin: 0;
  color: var(--ds-heading) !important;
  font-size: clamp(22px, 2vw, 30px);
  font-weight: 760;
  line-height: 1.16;
}

.setup-section-head h2 small {
  color: var(--ds-muted) !important;
  font-size: 13px;
  font-weight: 620;
}

.setup-list {
  display: grid;
  gap: 10px;
  margin: 20px 0 0;
  padding: 0;
  list-style: none;
}

.setup-list li {
  display: flex;
  gap: 12px;
  align-items: flex-start;
  padding: 13px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  background: var(--ds-bg-soft);
}

.setup-list li > span {
  width: 30px;
  height: 30px;
  border-radius: 9px;
  background: var(--ds-surface);
  color: var(--ds-accent);
}

.setup-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.setup-field {
  display: flex;
  flex-direction: column;
  gap: 7px;
  margin-bottom: 14px;
}

.setup-field--wide {
  max-width: 100%;
}

.setup-field label {
  color: var(--ds-muted) !important;
  font-size: 12px;
  font-weight: 700;
}

.setup-input {
  width: 100%;
  min-height: 42px !important;
  border-radius: var(--ds-radius-control) !important;
  background: var(--ds-surface) !important;
  transition:
    border-color var(--ds-motion-fast) var(--ds-ease),
    box-shadow var(--ds-motion-fast) var(--ds-ease),
    background var(--ds-motion-fast) var(--ds-ease);
}

.setup-input:focus {
  border-color: var(--ds-border-focus) !important;
  box-shadow: 0 0 0 4px var(--ds-focus-ring) !important;
}

.setup-inline {
  flex-wrap: wrap;
  gap: 10px;
  margin-top: 4px;
}

.setup-result {
  gap: 7px;
  margin: 0;
  border-radius: var(--ds-radius-control);
  padding: 8px 10px;
  font-size: 13px;
  font-weight: 680;
  line-height: 1.45;
}

.setup-result.is-ok {
  border: 1px solid color-mix(in srgb, var(--ds-success) 32%, transparent);
  background: var(--ds-success-soft);
  color: var(--ds-success) !important;
}

.setup-result.is-bad {
  border: 1px solid color-mix(in srgb, var(--ds-danger) 32%, transparent);
  background: var(--ds-danger-soft);
  color: var(--ds-danger) !important;
}

.setup-error {
  margin-top: 16px;
}

.setup-foot {
  gap: 10px;
  margin-top: 24px;
  padding-top: 18px;
  border-top: 1px solid var(--ds-border);
}

.setup-spacer {
  flex: 1;
}

.setup-btn {
  min-height: 40px !important;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 7px;
  border-radius: var(--ds-radius-control) !important;
  padding: 0 16px !important;
  border: 1px solid var(--ds-border);
  font-size: 13px;
  font-weight: 740;
  line-height: 1;
  text-decoration: none;
  cursor: pointer;
  transition:
    transform var(--ds-motion-fast) var(--ds-ease),
    border-color var(--ds-motion-fast) var(--ds-ease),
    background var(--ds-motion-fast) var(--ds-ease),
    color var(--ds-motion-fast) var(--ds-ease);
}

.setup-btn--primary {
  border-color: transparent;
  background: var(--ds-primary);
  color: var(--ds-primary-text) !important;
}

.setup-btn--secondary {
  border-color: var(--ds-border-strong);
  background: var(--ds-secondary);
  color: var(--ds-heading) !important;
}

.setup-btn--ghost {
  background: transparent;
  color: var(--ds-text) !important;
}

.setup-btn:hover:not(:disabled) {
  border-color: var(--ds-border-focus);
}

.setup-btn--primary:hover:not(:disabled) {
  background: var(--ds-primary-hover);
  border-color: transparent;
}

.setup-btn:disabled {
  cursor: not-allowed;
  opacity: 0.52;
  transform: none;
}

.setup-done {
  display: grid;
  place-items: center;
  align-content: center;
  min-height: 430px;
  text-align: center;
}

.setup-check {
  width: 68px;
  height: 68px;
  margin-bottom: 18px;
  border-radius: 999px;
  background: var(--ds-success-soft);
  color: var(--ds-success);
  border: 1px solid color-mix(in srgb, var(--ds-success) 32%, transparent);
}

.setup-done h2 {
  margin: 0 0 8px;
  color: var(--ds-heading) !important;
  font-size: 30px;
}

.setup-spin {
  animation: setup-spin 900ms linear infinite;
}

.setup-fade-enter-active,
.setup-fade-leave-active {
  transition: opacity var(--ds-motion) var(--ds-ease), transform var(--ds-motion) var(--ds-ease);
}

.setup-fade-enter-from,
.setup-fade-leave-to {
  opacity: 0;
  transform: translateY(8px);
}

@keyframes setup-spin {
  to { transform: rotate(360deg); }
}

@media (max-width: 900px) {
  .setup-shell {
    grid-template-columns: 1fr;
  }

  .setup-intro__top {
    margin-bottom: 34px;
  }

  .setup-steps {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .setup-card {
    min-height: auto;
  }
}

@media (max-width: 560px) {
  .setup-page {
    padding: 12px;
    place-items: start center;
  }

  .setup-intro,
  .setup-card {
    padding: 18px;
  }

  .setup-intro h1 {
    font-size: 34px;
    line-height: 1.12;
  }

  .setup-copy,
  .setup-muted {
    font-size: 13px;
  }

  .setup-intro__top {
    gap: 12px;
    margin-bottom: 30px;
  }

  .setup-grid,
  .setup-steps {
    grid-template-columns: 1fr;
  }

  .setup-foot {
    align-items: stretch;
    flex-direction: column-reverse;
  }

  .setup-spacer {
    display: none;
  }

  .setup-btn {
    width: 100%;
  }
}
</style>

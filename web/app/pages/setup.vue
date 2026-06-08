<template>
  <div class="su">
    <div class="su-card">
      <header class="su-head">
        <img :src="logo" alt="" class="su-logo" />
        <div>
          <h1>系统初始化向导</h1>
          <p>像配置新设备一样，几步完成你的平台部署。</p>
        </div>
      </header>

      <ol class="su-steps">
        <li v-for="(s, i) in stepLabels" :key="s" :class="{ on: i === step, done: i < step }">
          <span class="su-dot">{{ i < step ? '✓' : i + 1 }}</span>{{ s }}
        </li>
      </ol>

      <!-- 0 欢迎 -->
      <section v-if="step === 0" class="su-body">
        <h2>欢迎使用 {{ form.app_name || '像素工坊' }}</h2>
        <p class="su-muted">本向导将引导你配置数据库、缓存、站点信息与管理员账号。所有密钥仅保存在服务器本地，绝不上传。</p>
        <ul class="su-list">
          <li>✅ 检测到全新环境，开始初始化</li>
          <li>🗄️ 配置 PostgreSQL 数据库连接</li>
          <li>⚡ 可选配置 Redis 缓存</li>
          <li>👤 创建管理员账号</li>
        </ul>
      </section>

      <!-- 1 数据库 -->
      <section v-else-if="step === 1" class="su-body">
        <h2>数据库</h2>
        <div class="su-field"><label>存储驱动</label>
          <select v-model="form.storage_driver" class="su-input">
            <option value="postgres">PostgreSQL（推荐 / 生产必选）</option>
            <option value="json">本地 JSON（仅开发体验）</option>
          </select>
        </div>
        <template v-if="form.storage_driver === 'postgres'">
          <div class="su-grid">
            <div class="su-field"><label>主机</label><input v-model="form.db.host" class="su-input" placeholder="postgres" /></div>
            <div class="su-field"><label>端口</label><input v-model="form.db.port" class="su-input" placeholder="5432" /></div>
            <div class="su-field"><label>数据库名</label><input v-model="form.db.name" class="su-input" placeholder="image_site" /></div>
            <div class="su-field"><label>用户名</label><input v-model="form.db.user" class="su-input" placeholder="image_site" /></div>
            <div class="su-field"><label>密码</label><input v-model="form.db.password" type="password" class="su-input" /></div>
            <div class="su-field"><label>SSL</label>
              <select v-model="form.db.ssl_mode" class="su-input"><option value="disable">disable</option><option value="require">require</option></select>
            </div>
          </div>
          <button class="su-ghost" :disabled="testing" @click="testDB">{{ testing ? '测试中…' : '测试连接' }}</button>
          <p v-if="dbResult" class="su-result" :class="dbResult.ok ? 'ok' : 'bad'">{{ dbResult.ok ? '✅ ' : '❌ ' }}{{ dbResult.message }}</p>
        </template>
        <p v-else class="su-muted">本地 JSON 模式开箱即用，无需数据库（不适用于生产）。</p>
      </section>

      <!-- 2 Redis -->
      <section v-else-if="step === 2" class="su-body">
        <h2>Redis 缓存 <small class="su-muted">（可选）</small></h2>
        <div class="su-field"><label>地址</label><input v-model="form.redis.addr" class="su-input" placeholder="redis:6379（留空跳过）" /></div>
        <div class="su-field"><label>密码</label><input v-model="form.redis.password" type="password" class="su-input" placeholder="无则留空" /></div>
        <button class="su-ghost" :disabled="testing || !form.redis.addr" @click="testRedis">{{ testing ? '测试中…' : '测试连接' }}</button>
        <p v-if="redisResult" class="su-result" :class="redisResult.ok ? 'ok' : 'bad'">{{ redisResult.ok ? '✅ ' : '❌ ' }}{{ redisResult.message }}</p>
      </section>

      <!-- 3 站点 -->
      <section v-else-if="step === 3" class="su-body">
        <h2>站点信息</h2>
        <div class="su-field"><label>站点名称</label><input v-model="form.app_name" class="su-input" placeholder="像素工坊" /></div>
        <div class="su-field"><label>站点访问地址</label><input v-model="form.web_base_url" class="su-input" placeholder="https://你的域名" /></div>
        <div class="su-field"><label>API 地址</label><input v-model="form.public_base_url" class="su-input" placeholder="https://api.你的域名" /></div>
      </section>

      <!-- 4 管理员 -->
      <section v-else-if="step === 4" class="su-body">
        <h2>管理员账号</h2>
        <div class="su-field"><label>邮箱</label><input v-model="form.admin_email" class="su-input" placeholder="admin@你的域名" /></div>
        <div class="su-field"><label>手机号（可选）</label><input v-model="form.admin_mobile" class="su-input" /></div>
        <div class="su-field"><label>密码（≥8 位）</label><input v-model="form.admin_password" type="password" class="su-input" /></div>
        <div class="su-field"><label>确认密码</label><input v-model="adminPassword2" type="password" class="su-input" /></div>
      </section>

      <!-- 5 完成 -->
      <section v-else class="su-body su-done">
        <div class="su-check">✓</div>
        <h2>初始化完成！</h2>
        <p class="su-muted">{{ doneMessage }}</p>
        <a class="su-primary" href="/login">前往登录</a>
      </section>

      <footer v-if="step < 5" class="su-foot">
        <button v-if="step > 0" class="su-ghost" @click="step--">上一步</button>
        <span class="su-sp" />
        <button v-if="step < 4" class="su-primary" @click="next">下一步</button>
        <button v-else class="su-primary" :disabled="submitting" @click="complete">{{ submitting ? '初始化中…' : '完成初始化' }}</button>
      </footer>
      <p v-if="errorMsg" class="su-result bad">{{ errorMsg }}</p>
    </div>
  </div>
</template>

<script setup lang="ts">
definePageMeta({ layout: false })
const { apiFetch } = useApiClient()
const logo = '/brand/pixel-workshop-logo.svg'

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
  app_name: '像素工坊',
  public_base_url: '',
  web_base_url: '',
  db: { host: 'postgres', port: '5432', name: 'image_site', user: 'image_site', password: '', ssl_mode: 'disable' },
  redis: { addr: '', password: '', db: '0' },
  admin_email: '',
  admin_mobile: '',
  admin_password: ''
})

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
.su { min-height: 100vh; display: flex; align-items: center; justify-content: center; padding: 24px; background: #0e0f13; color: #e8e8ea; font-family: system-ui, -apple-system, 'PingFang SC', 'Microsoft YaHei', sans-serif; }
.su-card { width: 100%; max-width: 620px; background: #16181d; border: 1px solid #2a2d36; border-radius: 16px; padding: 28px; }
.su-head { display: flex; align-items: center; gap: 14px; margin-bottom: 20px; }
.su-logo { width: 44px; height: 44px; border-radius: 10px; }
.su-head h1 { margin: 0; font-size: 20px; }
.su-head p { margin: 2px 0 0; font-size: 13px; color: #9aa0ad; }
.su-steps { display: flex; gap: 6px; list-style: none; padding: 0; margin: 0 0 22px; flex-wrap: wrap; }
.su-steps li { display: flex; align-items: center; gap: 6px; font-size: 12px; color: #6b7280; }
.su-steps li.on { color: #e8e8ea; }
.su-steps li.done { color: #34d399; }
.su-dot { width: 20px; height: 20px; border-radius: 50%; background: #2a2d36; display: inline-flex; align-items: center; justify-content: center; font-size: 11px; }
.su-steps li.on .su-dot { background: #6366f1; color: #fff; }
.su-steps li.done .su-dot { background: #34d399; color: #0e0f13; }
.su-body h2 { margin: 0 0 12px; font-size: 17px; }
.su-muted { color: #9aa0ad; font-size: 13px; }
.su-list { list-style: none; padding: 0; margin: 14px 0; }
.su-list li { padding: 8px 0; border-bottom: 1px solid #23262e; font-size: 14px; }
.su-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }
.su-field { margin-bottom: 12px; display: flex; flex-direction: column; gap: 5px; }
.su-field label { font-size: 12px; color: #9aa0ad; }
.su-input { height: 40px; padding: 0 12px; border-radius: 9px; border: 1px solid #2a2d36; background: #0e0f13; color: #e8e8ea; font-size: 14px; }
.su-input:focus { outline: none; border-color: #6366f1; }
.su-result { margin: 10px 0 0; font-size: 13px; }
.su-result.ok { color: #34d399; } .su-result.bad { color: #f87171; }
.su-foot { display: flex; align-items: center; gap: 10px; margin-top: 22px; }
.su-sp { flex: 1; }
.su-primary { height: 40px; padding: 0 22px; border: none; border-radius: 9px; background: #6366f1; color: #fff; font-size: 14px; font-weight: 600; cursor: pointer; text-decoration: none; display: inline-flex; align-items: center; }
.su-primary:disabled { opacity: .6; cursor: default; }
.su-ghost { height: 38px; padding: 0 16px; border: 1px solid #2a2d36; border-radius: 9px; background: transparent; color: #e8e8ea; font-size: 13px; cursor: pointer; }
.su-done { text-align: center; padding: 20px 0; }
.su-check { width: 64px; height: 64px; border-radius: 50%; background: #34d399; color: #0e0f13; font-size: 34px; display: flex; align-items: center; justify-content: center; margin: 0 auto 16px; }
@media (max-width: 560px) { .su-grid { grid-template-columns: 1fr; } }
</style>

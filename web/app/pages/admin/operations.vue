<template>
    <AppTopbar
      eyebrow="后台配置"
      title="运营设置"
      subtitle="把登录、支付、返佣、代理商、通知、合规和外部接口开关集中到一个后台入口。"
    >
      <NuxtLink class="nav-btn" to="/admin">配置中心</NuxtLink>
      <NuxtLink class="nav-btn" to="/admin/site-settings">站点设置</NuxtLink>
      <button class="save-btn" :disabled="saving" @click="save">
        {{ saving ? '保存中' : '保存设置' }}
      </button>
    </AppTopbar>

    <section class="settings-grid">
      <article class="panel">
        <p class="panel-title">登录与验证</p>
        <label><input v-model="form.auth.email_login_enabled" type="checkbox" /> 邮箱登录</label>
        <label><input v-model="form.auth.phone_login_enabled" type="checkbox" /> 手机号登录</label>
        <label><input v-model="form.auth.wechat_login_enabled" type="checkbox" /> 微信登录</label>
        <label><input v-model="form.auth.email_verify_enabled" type="checkbox" /> 邮箱验证</label>
        <label><input v-model="form.auth.sms_verify_enabled" type="checkbox" /> 短信验证</label>
        <label><input v-model="form.auth.human_verification_enabled" type="checkbox" /> 人机检测</label>
      </article>

      <article class="panel">
        <p class="panel-title">支付渠道</p>
        <label><input v-model="form.payment.enabled" type="checkbox" /> 开启充值系统</label>
        <div v-for="provider in form.payment.providers" :key="provider.id" class="provider-row">
          <label><input v-model="provider.enabled" type="checkbox" /> {{ provider.name }}</label>
          <input v-model="provider.mode" class="field compact-field" />
        </div>
        <div v-for="provider in form.payment.providers" :key="`${provider.id}-merchant`" class="provider-config">
          <p>{{ provider.name }} 商户参数</p>
          <input v-model="provider.app_id" class="field" placeholder="AppID / Client ID" />
          <input v-model="provider.merchant_id" class="field" placeholder="商户号 / Merchant ID" />
          <input v-model="provider.api_key" class="field" placeholder="API Key / Secret（微信为 APIv3 密钥）" />
          <input v-model="provider.public_key" class="field" placeholder="渠道公钥/平台证书（支付宝公钥 / 微信平台证书）" />
          <input v-model="provider.notify_url" class="field" placeholder="异步回调地址" />
          <input v-model="provider.return_url" class="field" placeholder="支付完成返回地址" />
        </div>
      </article>

      <article class="panel wide-panel">
        <div class="panel-head">
          <div>
            <p class="panel-title">计费与价格矩阵</p>
            <p class="hint">按任务类型、分辨率和张数计算费用，后续接入真实余额扣费时直接复用这里的规则。</p>
          </div>
          <button class="small-btn" @click="addPricingRule">新增价格规则</button>
        </div>
        <div class="billing-row">
          <label class="field-block">
            <span>币种</span>
            <input v-model="form.billing.currency" class="field" />
          </label>
          <label class="field-block">
            <span>积分名称</span>
            <input v-model="form.billing.credit_unit_name" class="field" />
          </label>
          <label class="field-block">
            <span>最低充值金额</span>
            <input v-model.number="form.billing.min_recharge_amount" class="field" type="number" step="0.01" />
          </label>
          <label class="field-block">
            <span>游客试用积分</span>
            <input v-model.number="form.billing.free_trial_credits" class="field" type="number" step="0.01" />
          </label>
        </div>

        <div class="pricing-table">
          <div class="pricing-head">
            <span>启用</span>
            <span>类型</span>
            <span>分辨率</span>
            <span>单价</span>
            <span>说明</span>
          </div>
          <div v-for="rule in form.billing.pricing_rules" :key="rule.id" class="pricing-row">
            <label><input v-model="rule.enabled" type="checkbox" /></label>
            <select v-model="rule.task_type" class="field compact">
              <option value="image_generate">文生图</option>
              <option value="image_edit">图像修复</option>
              <option value="image_upscale">分辨率放大</option>
              <option value="inpaint">局部重绘</option>
              <option value="video_generate">视频生成</option>
            </select>
            <input v-model="rule.resolution" class="field compact" placeholder="1024x1024 或 *" />
            <input v-model.number="rule.unit_price" class="field compact" type="number" step="0.01" />
            <input v-model="rule.description" class="field" />
          </div>
        </div>
      </article>

      <article class="panel">
        <p class="panel-title">返佣系统</p>
        <label><input v-model="form.commission.enabled" type="checkbox" /> 开启返佣</label>
        <label class="field-block">
          <span>结算依据</span>
          <select v-model="form.commission.settlement_basis" class="field">
            <option value="recharge">按充值</option>
            <option value="consumption">按消费</option>
          </select>
        </label>
        <label class="field-block">
          <span>一级返佣比例</span>
          <input v-model.number="form.commission.level1_rate" class="field" type="number" step="0.01" />
        </label>
        <label class="field-block">
          <span>二级返佣比例</span>
          <input v-model.number="form.commission.level2_rate" class="field" type="number" step="0.01" />
        </label>
      </article>

      <article class="panel">
        <p class="panel-title">代理商与白标</p>
        <label><input v-model="form.agent.enabled" type="checkbox" /> 开启代理商</label>
        <label><input v-model="form.agent.custom_domain_enabled" type="checkbox" /> 允许自定义域名</label>
        <label><input v-model="form.agent.whitelabel_enabled" type="checkbox" /> 允许隐藏主品牌</label>
        <label><input v-model="form.agent.agent_pricing_enabled" type="checkbox" /> 允许代理自定零售价</label>
        <label><input v-model="form.agent.allow_agent_view_customer_images" type="checkbox" /> 代理可看客户图片</label>
        <label><input v-model="form.agent.allow_agent_view_customer_prompts" type="checkbox" /> 代理可看客户提示词</label>
        <label><input v-model="form.agent.limit_agent_customer_export" type="checkbox" /> 限制代理导出客户数据</label>
        <label><input v-model="form.agent.min_price_protection_enabled" type="checkbox" /> 开启最低价保护</label>
      </article>

      <article class="panel">
        <p class="panel-title">通知服务</p>
        <label><input v-model="form.notification.smtp_enabled" type="checkbox" /> SMTP</label>
        <label><input v-model="form.notification.sms_enabled" type="checkbox" /> 短信接口</label>
        <div class="field-grid small-grid">
          <label class="field-block">
            <span>SMTP Host</span>
            <input v-model="form.notification.smtp_host" class="field" />
          </label>
          <label class="field-block">
            <span>SMTP Port</span>
            <input v-model.number="form.notification.smtp_port" class="field" type="number" />
          </label>
          <label class="field-block">
            <span>SMTP 用户名</span>
            <input v-model="form.notification.smtp_username" class="field" />
          </label>
          <label class="field-block">
            <span>SMTP 密码</span>
            <input v-model="form.notification.smtp_password" class="field" type="password" />
          </label>
          <label class="field-block">
            <span>发件人</span>
            <input v-model="form.notification.smtp_sender" class="field" />
          </label>
        </div>
        <label class="field-block">
          <span>短信服务商</span>
          <input v-model="form.notification.sms_provider" class="field" />
        </label>
        <div class="field-grid small-grid">
          <label class="field-block">
            <span>短信 AccessKey</span>
            <input v-model="form.notification.sms_access_key" class="field" />
          </label>
          <label class="field-block">
            <span>短信 Secret</span>
            <input v-model="form.notification.sms_secret" class="field" type="password" />
          </label>
          <label class="field-block">
            <span>短信签名</span>
            <input v-model="form.notification.sms_sign_name" class="field" />
          </label>
        </div>
      </article>

      <article class="panel">
        <p class="panel-title">大陆部署与合规</p>
        <label class="field-block">
          <span>ICP备案号</span>
          <input v-model="form.compliance.icp_number" class="field" placeholder="例如：粤ICP备..." />
        </label>
        <label class="field-block">
          <span>公安备案号</span>
          <input v-model="form.compliance.police_record_number" class="field" />
        </label>
        <label><input v-model="form.compliance.content_review_enabled" type="checkbox" /> 内容审核</label>
        <label><input v-model="form.compliance.report_entry_enabled" type="checkbox" /> 投诉举报入口</label>
        <label><input v-model="form.compliance.generated_label_required" type="checkbox" /> AI 生成标识要求</label>
        <label class="field-block">
          <span>审计日志保留天数</span>
          <input v-model.number="form.compliance.audit_log_retention_days" class="field" type="number" />
        </label>
      </article>

      <article class="panel">
        <p class="panel-title">外部接口密钥模式</p>
        <label><input v-model="form.sub2api.api_key_mode_enabled" type="checkbox" /> 允许用户绑定自己的接口密钥</label>
        <label class="field-block">
          <span>文本接口地址</span>
          <input v-model="form.sub2api.text_base_url" class="field" />
        </label>
        <label class="field-block">
          <span>图片接口地址</span>
          <input v-model="form.sub2api.image_base_url" class="field" />
        </label>
        <label class="field-block">
          <span>余额模式</span>
          <input v-model="form.sub2api.balance_sync_mode" class="field" />
        </label>
      </article>

      <article class="panel">
        <p class="panel-title">视频模型预留</p>
        <label><input v-model="form.video_models.enabled" type="checkbox" /> 开启视频模型入口</label>
        <p class="hint">视频服务会复用模型路由的节点结构，后续可在模型路由里扩展视频生成能力。</p>
      </article>
    </section>

    <section class="panel status-panel">
      <p class="panel-title">保存状态</p>
      <p class="status-copy">{{ statusText }}</p>
    </section>
</template>

<script setup lang="ts">
definePageMeta({
  layout: 'admin',
  middleware: ['admin'],
  subtitle: '把登录、支付、返佣、代理商、通知、合规和外部接口开关集中到一个后台入口。'
})

import { useApiClient } from '../../composables/useApiClient'

const { apiFetch } = useApiClient()
const { notifySuccess, notifyWarning } = useAppFeedback()

const emptySettings = () => ({
  auth: {
    email_login_enabled: true,
    phone_login_enabled: true,
    wechat_login_enabled: true,
    email_verify_enabled: true,
    sms_verify_enabled: false,
    human_verification_enabled: true
  },
  payment: {
    enabled: true,
    providers: []
  },
  billing: {
    currency: 'CNY',
    credit_unit_name: '算力点',
    min_recharge_amount: 10,
    free_trial_credits: 1,
    pricing_rules: []
  },
  commission: {
    enabled: true,
    settlement_basis: 'recharge',
    level1_rate: 0.12,
    level2_rate: 0.04
  },
  agent: {
    enabled: true,
    custom_domain_enabled: true,
    whitelabel_enabled: true,
    agent_pricing_enabled: true,
    allow_agent_view_customer_images: false,
    allow_agent_view_customer_prompts: false,
    limit_agent_customer_export: true,
    min_price_protection_enabled: true
  },
      notification: {
    smtp_enabled: true,
    smtp_host: 'smtp.example.com',
    smtp_port: 465,
    smtp_username: '',
    smtp_password: '',
    smtp_sender: 'noreply@example.com',
    sms_enabled: false,
    sms_provider: 'aliyun',
    sms_access_key: '',
    sms_secret: '',
    sms_sign_name: 'AI生图平台'
  },
  compliance: {
    icp_number: '',
    police_record_number: '',
    content_review_enabled: true,
    report_entry_enabled: true,
    generated_label_required: true,
    audit_log_retention_days: 180
  },
  sub2api: {
    api_key_mode_enabled: true,
    text_base_url: '',
    image_base_url: '',
    balance_sync_mode: 'separated'
  },
  video_models: {
    enabled: false,
    backends: []
  }
})

const form = reactive<any>(emptySettings())
const statusText = ref('运营设置会影响登录、支付、返佣、代理、通知、合规和外部接口开关，请保存后再刷新前台验证。')
const saving = ref(false)

onMounted(loadSettings)

async function loadSettings() {
  const response = await apiFetch<any>('/api/admin/settings/operations')
  if (!response.data) return
  Object.assign(form, JSON.parse(JSON.stringify(response.data)))
}

async function save() {
  if (Number(form.billing.min_recharge_amount) < 0) {
    notifyWarning('最低充值金额不能小于 0')
    return
  }
  if (Number(form.commission.level1_rate) < 0 || Number(form.commission.level2_rate) < 0) {
    notifyWarning('返佣比例不能小于 0')
    return
  }

  saving.value = true
  try {
    const response = await apiFetch<any>('/api/admin/settings/operations', {
      method: 'PUT',
      headers: {
        'Content-Type': 'application/json'
      },
      body: form
    })

    statusText.value = response.data ? '运营设置已保存，前台和工作台会按新策略生效。' : '运营设置已提交。'
    notifySuccess('运营设置已保存')
    await loadSettings()
  } finally {
    saving.value = false
  }
}

function addPricingRule() {
  form.billing.pricing_rules.push({
    id: `custom-${Date.now()}`,
    task_type: 'image_generate',
    resolution: '1024x1024',
    unit_price: 1,
    enabled: true,
    description: '自定义价格规则'
  })
  notifySuccess('已新增价格规则')
}
</script>

<style scoped>
.admin-shell {
  min-height: 100vh;
  padding: 28px;
  background: var(--ds-bg);
  display: grid;
  gap: 16px;
}

.settings-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
  align-items: start;
}

.wide-panel {
  grid-column: 1 / -1;
}

.panel-head {
  display: flex;
  justify-content: space-between;
  gap: 18px;
  align-items: start;
}

.billing-row {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 12px;
}

.field-grid.small-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.panel {
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  background: var(--ds-surface);
  box-shadow: var(--ds-shadow);
  padding: 18px;
}

.panel {
  display: grid;
  gap: 14px;
  align-content: start;
}

.panel-title {
  width: fit-content;
  min-height: auto;
  display: inline-flex;
  align-items: center;
  margin: 0 0 8px;
  border-radius: 0;
  padding: 0;
  background: transparent;
  color: var(--ds-accent);
  font-size: 11px;
  letter-spacing: 0.12em;
  text-transform: uppercase;
  font-weight: 820;
}

label {
  min-height: 34px;
  display: inline-flex;
  gap: 10px;
  align-items: center;
  color: var(--ds-text);
  font-size: 13px;
  font-weight: 680;
}

.panel > label:not(.field-block),
.provider-row {
  width: 100%;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  padding: 8px 12px;
  background: var(--ds-surface-2);
}

input[type="checkbox"] {
  width: 17px;
  height: 17px;
  accent-color: var(--ds-accent);
}

.field-block {
  display: grid;
  gap: 8px;
  align-items: start;
}

.field-block label,
.panel label.field-block {
  display: grid;
  gap: 8px;
}

.field-block span {
  color: var(--ds-muted);
  font-size: 12px;
  font-weight: 720;
}

.field {
  min-height: 42px;
  width: 100%;
  border-radius: var(--ds-radius-control);
  border: 1px solid var(--ds-border);
  background: var(--ds-surface);
  color: var(--ds-heading);
  padding: 0 12px;
}

.compact-field {
  max-width: 120px;
}

.compact {
  margin: 0;
}

.pricing-table {
  display: grid;
  gap: 10px;
}

.pricing-head,
.pricing-row {
  display: grid;
  grid-template-columns: 58px 150px 160px 120px minmax(220px, 1fr);
  gap: 10px;
  align-items: center;
}

.pricing-head {
  color: var(--ds-muted);
  font-size: 12px;
  font-weight: 760;
  padding: 0 10px;
}

.pricing-row {
  padding: 12px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  background: var(--ds-surface-2);
}

.provider-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.provider-config {
  display: grid;
  gap: 10px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  padding: 14px;
  background: var(--ds-surface-2);
}

.provider-config p {
  margin: 0;
  color: var(--ds-accent);
  font-size: 12px;
  font-weight: 820;
}

.hint {
  margin: 0;
  color: var(--ds-muted);
  line-height: 1.58;
  font-size: 13px;
}

.save-btn,
.nav-btn,
.small-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 38px;
  border-radius: var(--ds-radius-control);
  padding: 0 12px;
  border: 1px solid var(--ds-border);
  text-decoration: none;
  font-weight: 760;
}

.save-btn {
  border-color: transparent;
  background: var(--ds-primary);
  color: var(--ds-primary-text);
  cursor: pointer;
}

.nav-btn {
  background: var(--ds-surface-2);
  color: var(--ds-heading);
}

.small-btn {
  min-height: 36px;
  border-color: transparent;
  background: var(--ds-primary);
  color: var(--ds-primary-text);
  cursor: pointer;
}

.status-copy {
  margin: 0;
  color: var(--ds-muted);
  line-height: 1.6;
}

@media (max-width: 980px) {
  .settings-grid,
  .billing-row,
  .field-grid.small-grid {
    grid-template-columns: 1fr;
  }

  .pricing-head {
    display: none;
  }

  .pricing-row {
    grid-template-columns: 1fr;
  }
}
</style>

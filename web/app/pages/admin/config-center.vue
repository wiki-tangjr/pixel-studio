<template>
  <AppAdminShell>
    <section class="px-page-head">
      <div>
        <p class="px-eyebrow">CONFIG CENTER</p>
        <h1>后台配置中心</h1>
        <p>站点、登录、生图、支付、代理、存储、风控和外部服务都在这里管理。</p>
      </div>
      <div class="px-actions">
        <button class="px-btn-ghost" :disabled="loading" @click="loadConfig">{{ loading ? '加载中' : '刷新' }}</button>
        <button class="px-btn-ghost" :disabled="testing" @click="testCurrentTab">{{ testing ? '检测中' : '测试连接' }}</button>
        <button class="px-btn-ghost" :disabled="drafting" @click="saveDraft">{{ drafting ? '保存中' : '保存草稿' }}</button>
        <button class="px-btn-secondary" :disabled="publishing" @click="publishConfig">{{ publishing ? '发布中' : '发布配置' }}</button>
      </div>
    </section>

    <section class="config-tabs" aria-label="配置分组">
      <button
        v-for="tab in tabs"
        :key="tab.key"
        class="tab-btn"
        :class="{ active: activeTab === tab.key }"
        @click="activeTab = tab.key"
      >
        <span aria-hidden="true">
          <component :is="tab.icon" :size="14" :stroke-width="2" />
        </span>
        {{ tab.label }}
      </button>
    </section>

    <section v-if="loading" class="px-card empty-state">
      <p class="px-eyebrow">LOADING</p>
      <h2>正在读取配置</h2>
      <p class="px-muted">请稍候。</p>
    </section>

    <template v-else>
      <section class="lifecycle-grid">
        <article class="px-card lifecycle-card">
          <p class="px-eyebrow">LIVE</p>
          <h2>当前生效 v{{ lifecycle.version || 1 }}</h2>
          <p>{{ lifecycle.last_summary || '当前配置' }}</p>
          <span>{{ lifecycle.published_by || 'system' }} · {{ formatDate(lifecycle.published_at) }}</span>
        </article>
        <article class="px-card lifecycle-card" :class="{ pending: lifecycle.has_draft }">
          <p class="px-eyebrow">DRAFT</p>
          <h2>{{ lifecycle.has_draft ? `草稿 v${lifecycle.draft_version}` : '暂无草稿' }}</h2>
          <p>{{ lifecycle.has_draft ? draftState?.summary || '待发布配置' : '编辑后可先保存草稿。' }}</p>
          <div class="mini-actions">
            <button v-if="draftState" class="px-btn-ghost" @click="useDraft">载入草稿</button>
            <button v-if="draftState" class="danger-link" :disabled="clearingDraft" @click="clearDraft">清除草稿</button>
          </div>
        </article>
        <article class="px-card lifecycle-card">
          <p class="px-eyebrow">STORAGE</p>
          <h2>{{ lifecycle.storage || 'json' }}</h2>
          <p>{{ lifecycle.production_ready ? '可用于预生产' : '本地开发模式' }}</p>
          <span>发布后立即生效</span>
        </article>
      </section>

      <section v-show="activeTab === 'site'" class="config-grid">
        <article class="px-card span-2">
          <SectionTitle title="站点配置" text="前台展示和基础 SEO。" />
          <div class="form-grid">
            <FieldText label="网站名称" v-model="form.app_name" />
            <FieldText label="Logo 地址" v-model="form.logo_url" placeholder="/brand/logo.svg" />
            <FieldText label="主视觉图" v-model="form.hero_image_url" />
            <FieldText label="默认语言" v-model="form.default_locale" />
            <FieldText label="客服邮箱" v-model="form.customer_service_email" />
            <FieldText label="客服电话" v-model="form.customer_service_phone" />
            <FieldText label="客服链接" v-model="form.customer_service_url" />
            <FieldText label="页脚文字" v-model="form.footer_text" />
            <FieldArea label="站点标语" v-model="form.tagline" />
            <FieldArea label="首页短文案" v-model="form.home_subheadline" />
            <FieldText label="SEO 标题" v-model="form.seo_title" />
            <FieldText label="SEO 关键词" v-model="form.seo_keywords" />
            <FieldArea label="SEO 描述" v-model="form.seo_description" />
          </div>
        </article>
        <article class="px-card">
          <SectionTitle title="公开开关" text="影响未登录用户。" />
          <ToggleRow label="游客体验" v-model="form.feature_guest_trial" />
          <ToggleRow label="AI 标识" v-model="form.feature_ai_label" />
        </article>
        <article class="px-card">
          <SectionTitle title="备案信息" text="页脚和合规展示。" />
          <FieldText label="ICP备案号" v-model="ops.compliance.icp_number" />
          <FieldText label="公安备案号" v-model="ops.compliance.police_record_number" />
          <FieldNumber label="日志保留天数" v-model="ops.compliance.audit_log_retention_days" />
        </article>
      </section>

      <section v-show="activeTab === 'auth'" class="config-grid">
        <article class="px-card">
          <SectionTitle title="用户与登录" text="日常注册登录开关。" />
          <ToggleRow label="开放注册" v-model="ops.auth.registration_enabled" />
          <ToggleRow label="邮箱登录" v-model="ops.auth.email_login_enabled" />
          <ToggleRow label="手机号登录" v-model="ops.auth.phone_login_enabled" />
          <ToggleRow label="微信登录" v-model="ops.auth.wechat_login_enabled" />
          <ToggleRow label="邮箱验证" v-model="ops.auth.email_verify_enabled" />
          <ToggleRow label="短信验证" v-model="ops.auth.sms_verify_enabled" />
          <ToggleRow label="人机校验" v-model="ops.auth.human_verification_enabled" />
          <ToggleRow label="强制 MFA" v-model="ops.auth.mfa_required" />
          <FieldNumber label="密码最短位数" v-model="ops.auth.password_min_length" />
        </article>
        <article class="px-card">
          <SectionTitle title="通知开关" text="先配置通道，再开启消息。" />
          <ToggleRow label="站内通知" v-model="ops.notification.site_notice_enabled" />
          <ToggleRow label="订单通知" v-model="ops.notification.order_notice_enabled" />
          <ToggleRow label="任务通知" v-model="ops.notification.task_notice_enabled" />
          <ToggleRow label="SMTP 邮件" v-model="ops.notification.smtp_enabled" />
          <ToggleRow label="短信服务" v-model="ops.notification.sms_enabled" />
        </article>
        <article class="px-card span-2">
          <SectionTitle title="通知通道" text="敏感字段保存后会加密。" />
          <div class="form-grid">
            <FieldText label="SMTP Host" v-model="ops.notification.smtp_host" />
            <FieldNumber label="SMTP Port" v-model="ops.notification.smtp_port" />
            <FieldText label="SMTP 用户名" v-model="ops.notification.smtp_username" />
            <FieldText label="SMTP 密码" v-model="ops.notification.smtp_password" secret />
            <FieldText label="发件人" v-model="ops.notification.smtp_sender" />
            <FieldText label="短信服务商" v-model="ops.notification.sms_provider" />
            <FieldText label="短信 AccessKey" v-model="ops.notification.sms_access_key" secret />
            <FieldText label="短信 Secret" v-model="ops.notification.sms_secret" secret />
            <FieldText label="短信签名" v-model="ops.notification.sms_sign_name" />
          </div>
        </article>
      </section>

      <section v-show="activeTab === 'generation'" class="config-grid">
        <article class="px-card span-2">
          <SectionTitle title="生图配置" text="生成默认值和队列策略。" />
          <div class="form-grid">
            <FieldText label="默认模型" v-model="ops.generation.default_model" />
            <FieldText label="默认节点" v-model="ops.generation.default_provider" />
            <FieldNumber label="任务并发" v-model="ops.generation.max_concurrent_tasks" />
            <FieldNumber label="单次张数" v-model="ops.generation.max_generate_count" />
            <FieldText label="默认分辨率" v-model="ops.generation.default_resolution" />
            <FieldNumber label="失败重试" v-model="ops.generation.failure_retry_count" />
            <FieldText label="队列策略" v-model="ops.generation.queue_strategy" />
            <FieldTags label="可用分辨率" v-model="ops.generation.allowed_resolutions" />
          </div>
          <ToggleRow label="提示词审核" v-model="ops.generation.prompt_moderation_enabled" />
        </article>
        <article class="px-card span-2">
          <div class="section-row">
            <SectionTitle title="模型路由" text="节点密钥只脱敏展示。" />
            <button class="px-btn-ghost" @click="addBackend">新增节点</button>
          </div>
          <div class="stack-list">
            <div v-for="backend in form.model_routing.backends" :key="backend.id" class="line-card">
              <div class="form-grid compact-grid">
                <FieldText label="节点 ID" v-model="backend.id" />
                <FieldText label="名称" v-model="backend.name" />
                <FieldText label="能力" v-model="backend.capability" />
                <FieldText label="接口地址" v-model="backend.base_url" />
                <FieldText label="模型编码" v-model="backend.model_code" />
                <FieldText label="接口密钥" v-model="backend.api_key" secret />
                <FieldNumber label="权重" v-model="backend.weight" />
                <FieldNumber label="超时秒数" v-model="backend.timeout_seconds" />
              </div>
              <div class="line-actions">
                <ToggleRow label="启用" v-model="backend.enabled" />
                <ToggleRow label="文本" v-model="backend.supports_text" />
                <ToggleRow label="图片" v-model="backend.supports_image" />
                <button class="danger-link" @click="removeBackend(backend.id)">删除</button>
              </div>
            </div>
          </div>
        </article>
      </section>

      <section v-show="activeTab === 'payment'" class="config-grid">
        <article class="px-card">
          <SectionTitle title="支付配置" text="不触发真实扣款。" />
          <ToggleRow label="充值系统" v-model="ops.payment.enabled" />
          <ToggleRow label="沙箱模式" v-model="ops.payment.sandbox_enabled" />
          <FieldNumber label="订单超时分钟" v-model="ops.payment.order_timeout_minutes" />
          <FieldNumber label="最低充值" v-model="ops.billing.min_recharge_amount" />
          <FieldNumber label="积分比例" v-model="ops.billing.credit_ratio" />
          <FieldText label="币种" v-model="ops.billing.currency" />
          <FieldText label="积分名称" v-model="ops.billing.credit_unit_name" />
        </article>
        <article class="px-card">
          <div class="section-row">
            <SectionTitle title="充值套餐" text="前台购买页读取这里。" />
            <button class="px-btn-ghost" @click="addPlan">新增套餐</button>
          </div>
          <div class="stack-list">
            <div v-for="plan in ops.billing.recharge_plans" :key="plan.id" class="mini-card">
              <ToggleRow label="启用" v-model="plan.enabled" />
              <FieldText label="名称" v-model="plan.label" />
              <FieldNumber label="金额" v-model="plan.amount" />
              <FieldNumber label="积分" v-model="plan.credits" />
            </div>
          </div>
        </article>
        <article class="px-card span-2">
          <SectionTitle title="支付渠道" text="商户密钥加密保存。" />
          <div class="stack-list">
            <div v-for="provider in ops.payment.providers" :key="provider.id" class="line-card">
              <div class="line-title">
                <strong>{{ provider.name }}</strong>
                <ToggleRow label="启用" v-model="provider.enabled" />
              </div>
              <div class="form-grid compact-grid">
                <FieldText label="AppID" v-model="provider.app_id" />
                <FieldText label="商户号" v-model="provider.merchant_id" />
                <FieldText label="API Key" v-model="provider.api_key" secret />
                <FieldText label="渠道公钥/平台证书" v-model="provider.public_key" />
                <FieldText label="回调地址" v-model="provider.notify_url" />
                <FieldText label="返回地址" v-model="provider.return_url" />
                <FieldText label="模式" v-model="provider.mode" />
              </div>
            </div>
          </div>
        </article>
      </section>

      <section v-show="activeTab === 'agent'" class="config-grid">
        <article class="px-card">
          <SectionTitle title="代理商配置" text="申请、佣金和客户范围。" />
          <ToggleRow label="代理系统" v-model="ops.agent.enabled" />
          <ToggleRow label="开放申请" v-model="ops.agent.application_enabled" />
          <ToggleRow label="自定义域名" v-model="ops.agent.custom_domain_enabled" />
          <ToggleRow label="白标能力" v-model="ops.agent.whitelabel_enabled" />
          <ToggleRow label="代理定价" v-model="ops.agent.agent_pricing_enabled" />
          <ToggleRow label="最低价保护" v-model="ops.agent.min_price_protection_enabled" />
          <FieldText label="结算周期" v-model="ops.agent.settlement_cycle" />
          <FieldText label="邀请码前缀" v-model="ops.agent.invite_code_prefix" />
          <FieldText label="客户范围" v-model="ops.agent.customer_scope" />
        </article>
        <article class="px-card">
          <SectionTitle title="佣金规则" text="比例使用小数。" />
          <ToggleRow label="开启返佣" v-model="ops.commission.enabled" />
          <FieldText label="结算依据" v-model="ops.commission.settlement_basis" />
          <FieldNumber label="一级比例" v-model="ops.commission.level1_rate" step="0.01" />
          <FieldNumber label="二级比例" v-model="ops.commission.level2_rate" step="0.01" />
          <ToggleRow label="代理可看图片" v-model="ops.agent.allow_agent_view_customer_images" />
          <ToggleRow label="代理可看提示词" v-model="ops.agent.allow_agent_view_customer_prompts" />
          <ToggleRow label="限制导出客户" v-model="ops.agent.limit_agent_customer_export" />
        </article>
      </section>

      <section v-show="activeTab === 'storage'" class="config-grid">
        <article class="px-card span-2">
          <div class="section-head">
            <SectionTitle title="存储配置" text="生产环境建议对象存储。" />
            <button class="px-btn-ghost" type="button" @click="applyMinioPreset">MinIO 沙箱</button>
          </div>
          <div class="form-grid">
            <FieldText label="存储类型" v-model="ops.storage.driver" />
            <FieldText label="上传目录" v-model="ops.storage.local_upload_dir" />
            <FieldText label="生成目录" v-model="ops.storage.local_generated_dir" />
            <FieldText label="对象存储商" v-model="ops.storage.object_storage_provider" />
            <FieldText label="Endpoint" v-model="ops.storage.endpoint" />
            <FieldText label="Bucket" v-model="ops.storage.bucket" />
            <FieldText label="AccessKey" v-model="ops.storage.access_key" secret />
            <FieldText label="SecretKey" v-model="ops.storage.secret_key" secret />
            <FieldText label="CDN 域名" v-model="ops.storage.cdn_domain" />
            <FieldNumber label="上传上限 MB" v-model="ops.storage.max_upload_mb" />
            <FieldTags label="允许类型" v-model="ops.storage.allowed_types" />
          </div>
          <ToggleRow label="启用对象存储" v-model="ops.storage.object_storage_enabled" />
        </article>
      </section>

      <section v-show="activeTab === 'security'" class="config-grid">
        <article class="px-card span-2">
          <SectionTitle title="安全与风控" text="生产核心安全不允许后台关闭。" />
          <div class="form-grid">
            <FieldTags label="CORS 白名单" v-model="ops.security.cors_allowed_origins" />
            <FieldTags label="敏感词" v-model="ops.security.sensitive_words" />
            <FieldTags label="IP 黑名单" v-model="ops.security.ip_blocklist" />
            <FieldTags label="IP 白名单" v-model="ops.security.ip_allowlist" />
            <FieldNumber label="每分钟频率" v-model="ops.security.rate_limit_per_minute" />
            <FieldNumber label="异常登录次数" v-model="ops.security.abnormal_login_max_attempts" />
          </div>
          <ToggleRow label="管理员审计" v-model="ops.security.admin_audit_enabled" />
          <ToggleRow label="异常登录锁定" v-model="ops.security.abnormal_login_lock_enabled" />
          <ToggleRow label="内容审核" v-model="ops.compliance.content_review_enabled" />
          <ToggleRow label="举报入口" v-model="ops.compliance.report_entry_enabled" />
          <ToggleRow label="AI 标识要求" v-model="ops.compliance.generated_label_required" />
        </article>
      </section>

      <section v-show="activeTab === 'external'" class="config-grid">
        <article class="px-card">
          <SectionTitle title="模型服务" text="仅保存配置，不调用生产服务。" />
          <ToggleRow label="模型服务" v-model="ops.external_services.model_service_enabled" />
          <ToggleRow label="用户密钥模式" v-model="ops.sub2api.api_key_mode_enabled" />
          <FieldText label="平台 API Key" v-model="ops.sub2api.api_key" secret />
          <FieldText label="文本接口" v-model="ops.sub2api.text_base_url" />
          <FieldText label="图片接口" v-model="ops.sub2api.image_base_url" />
          <FieldText label="余额模式" v-model="ops.sub2api.balance_sync_mode" />
        </article>
        <article class="px-card">
          <SectionTitle title="外部服务" text="错误追踪和统计预留。" />
          <ToggleRow label="支付服务" v-model="ops.external_services.payment_service_enabled" />
          <ToggleRow label="错误追踪" v-model="ops.external_services.error_tracking_enabled" />
          <FieldText label="追踪 DSN" v-model="ops.external_services.error_tracking_dsn" secret />
          <ToggleRow label="统计分析" v-model="ops.external_services.analytics_enabled" />
          <FieldText label="统计服务商" v-model="ops.external_services.analytics_provider" />
          <FieldText label="站点 ID" v-model="ops.external_services.analytics_site_id" />
          <FieldText label="统计 Token" v-model="ops.external_services.analytics_token" secret />
        </article>
      </section>

      <section v-show="activeTab === 'history'" class="config-grid">
        <article class="px-card">
          <div class="section-row">
            <SectionTitle title="版本历史" text="可回滚到已发布版本。" />
            <button class="px-btn-ghost" @click="loadHistory">刷新</button>
          </div>
          <div class="stack-list">
            <article v-for="version in versions" :key="version.version" class="history-row">
              <div>
                <strong>v{{ version.version }}</strong>
                <span>{{ version.summary || '配置发布' }}</span>
                <small>{{ version.actor || '-' }} · {{ formatDate(version.published_at) }}</small>
              </div>
              <button class="px-btn-ghost danger" :disabled="rollingBack === version.version" @click="rollbackConfig(version.version)">
                {{ rollingBack === version.version ? '回滚中' : '回滚' }}
              </button>
            </article>
            <p v-if="versions.length === 0" class="px-muted">暂无版本记录。</p>
          </div>
        </article>
        <article class="px-card">
          <SectionTitle title="配置审计" text="记录配置变更动作。" />
          <div class="stack-list">
            <article v-for="log in audits" :key="log.id" class="audit-row">
              <strong>{{ log.action }}</strong>
              <span>{{ log.summary || log.module }}</span>
              <small>{{ log.actor || '-' }} · {{ formatDate(log.created_at) }}</small>
            </article>
            <p v-if="audits.length === 0" class="px-muted">暂无审计记录。</p>
          </div>
        </article>
      </section>

      <section class="px-card footer-panel">
        <div>
          <p class="px-eyebrow">CHECK</p>
          <h2>{{ statusText }}</h2>
          <p class="px-muted">敏感字段脱敏展示，重新填写即可覆盖，留空会清空。</p>
        </div>
        <div class="footer-actions">
          <button class="px-btn-ghost" :disabled="validating" @click="validateConfig">{{ validating ? '校验中' : '校验配置' }}</button>
          <button class="px-btn-ghost" :disabled="drafting" @click="saveDraft">{{ drafting ? '保存中' : '保存草稿' }}</button>
          <button class="px-btn-secondary" :disabled="publishing" @click="publishConfig">{{ publishing ? '发布中' : '发布配置' }}</button>
          <button class="px-btn-ghost" @click="exportConfig">导出快照</button>
          <button class="px-btn-ghost danger" :disabled="resetting" @click="resetConfig">{{ resetting ? '恢复中' : '恢复默认' }}</button>
        </div>
      </section>

      <section v-if="validationIssues.length" class="issue-list">
        <article v-for="issue in validationIssues" :key="`${issue.module}-${issue.message}`" class="issue-card" :class="issue.level">
          <strong>{{ issue.module }}</strong>
          <span>{{ issue.message }}</span>
        </article>
      </section>
    </template>
  </AppAdminShell>
</template>

<script setup lang="ts">
import { defineComponent, h, type Component } from 'vue'
import { CreditCard, Database, Handshake, History, LogIn, PanelTop, PlugZap, ShieldCheck, WandSparkles } from 'lucide-vue-next'
import { useApiClient } from '../../composables/useApiClient'

definePageMeta({
  middleware: ['admin']
})

type TabKey = 'site' | 'auth' | 'generation' | 'payment' | 'agent' | 'storage' | 'security' | 'external' | 'history'

const { apiFetch } = useApiClient()
const { confirmAction, notifySuccess, notifyWarning } = useAppFeedback()

const tabs: Array<{ key: TabKey; label: string; icon: Component }> = [
  { key: 'site', label: '站点', icon: PanelTop },
  { key: 'auth', label: '登录', icon: LogIn },
  { key: 'generation', label: '生图', icon: WandSparkles },
  { key: 'payment', label: '支付', icon: CreditCard },
  { key: 'agent', label: '代理', icon: Handshake },
  { key: 'storage', label: '存储', icon: Database },
  { key: 'security', label: '风控', icon: ShieldCheck },
  { key: 'external', label: '外部', icon: PlugZap },
  { key: 'history', label: '历史', icon: History }
]

const SectionTitle = defineComponent({
  props: { title: String, text: String },
  setup(props) {
    return () => h('div', { class: 'section-title' }, [
      h('p', { class: 'px-eyebrow' }, props.title || ''),
      props.text ? h('span', props.text) : null
    ])
  }
})

const FieldText = defineComponent({
  props: { label: String, modelValue: [String, Number], placeholder: String, secret: Boolean },
  emits: ['update:modelValue'],
  setup(props, { emit }) {
    return () => h('label', { class: 'control' }, [
      h('span', props.label || ''),
      h('input', {
        class: 'px-field',
        type: props.secret ? 'password' : 'text',
        value: props.modelValue ?? '',
        placeholder: props.placeholder || (props.secret ? '留空或保留脱敏值' : ''),
        onInput: (event: Event) => emit('update:modelValue', (event.target as HTMLInputElement).value)
      })
    ])
  }
})

const FieldNumber = defineComponent({
  props: { label: String, modelValue: Number, step: { type: String, default: '1' } },
  emits: ['update:modelValue'],
  setup(props, { emit }) {
    return () => h('label', { class: 'control' }, [
      h('span', props.label || ''),
      h('input', {
        class: 'px-field',
        type: 'number',
        step: props.step,
        value: props.modelValue ?? 0,
        onInput: (event: Event) => emit('update:modelValue', Number((event.target as HTMLInputElement).value))
      })
    ])
  }
})

const FieldArea = defineComponent({
  props: { label: String, modelValue: String },
  emits: ['update:modelValue'],
  setup(props, { emit }) {
    return () => h('label', { class: 'control span-2' }, [
      h('span', props.label || ''),
      h('textarea', {
        class: 'px-textarea',
        value: props.modelValue ?? '',
        onInput: (event: Event) => emit('update:modelValue', (event.target as HTMLTextAreaElement).value)
      })
    ])
  }
})

const FieldTags = defineComponent({
  props: { label: String, modelValue: Array },
  emits: ['update:modelValue'],
  setup(props, { emit }) {
    const value = () => (props.modelValue || []).join(', ')
    return () => h('label', { class: 'control span-2' }, [
      h('span', props.label || ''),
      h('input', {
        class: 'px-field',
        value: value(),
        placeholder: '用英文逗号分隔',
        onInput: (event: Event) => {
          const next = (event.target as HTMLInputElement).value
            .split(',')
            .map((item) => item.trim())
            .filter(Boolean)
          emit('update:modelValue', next)
        }
      })
    ])
  }
})

const ToggleRow = defineComponent({
  props: { label: String, modelValue: Boolean },
  emits: ['update:modelValue'],
  setup(props, { emit }) {
    return () => h('label', { class: 'toggle-row' }, [
      h('input', {
        type: 'checkbox',
        checked: !!props.modelValue,
        onChange: (event: Event) => emit('update:modelValue', (event.target as HTMLInputElement).checked)
      }),
      h('span', props.label || '')
    ])
  }
})

const activeTab = ref<TabKey>('site')
const loading = ref(true)
const drafting = ref(false)
const publishing = ref(false)
const validating = ref(false)
const testing = ref(false)
const resetting = ref(false)
const clearingDraft = ref(false)
const rollingBack = ref(0)
const statusText = ref('配置加载后可编辑。')
const validationIssues = ref<Array<{ level: string; module: string; message: string }>>([])
const lifecycle = reactive<any>({})
const draftState = ref<any>(null)
const versions = ref<any[]>([])
const audits = ref<any[]>([])

const form = reactive<any>(defaultConfig())
const ops = computed<any>(() => form.operations_settings)

onMounted(loadConfig)

async function loadConfig() {
  loading.value = true
  try {
    const response = await apiFetch<any>('/api/admin/config-center')
    const value = response.data?.config || response.data
    Object.assign(form, normalizeConfig(value || defaultConfig()))
    Object.assign(lifecycle, response.data?.status || {})
    draftState.value = response.data?.draft || null
    statusText.value = lifecycle.has_draft ? '有未发布草稿' : '当前配置已加载'
    await loadHistory()
  } finally {
    loading.value = false
  }
}

function validateLocal() {
  if (!form.app_name?.trim()) {
    notifyWarning('请填写网站名称')
    activeTab.value = 'site'
    return false
  }
  if (Number(ops.value.auth.password_min_length) < 8) {
    notifyWarning('密码最短 8 位')
    activeTab.value = 'auth'
    return false
  }
  return true
}

async function saveDraft() {
  if (!validateLocal()) return
  drafting.value = true
  try {
    const response = await apiFetch<any>('/api/admin/config-center/draft', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: form
    })
    Object.assign(lifecycle, response.data?.status || {})
    draftState.value = response.data?.draft || null
    statusText.value = '草稿已保存'
    notifySuccess('草稿已保存')
    await loadHistory()
  } finally {
    drafting.value = false
  }
}

async function publishConfig() {
  if (!validateLocal()) return
  const ok = await confirmAction({
    title: '发布配置',
    message: '发布后会立即影响全站。',
    confirmText: '发布',
    tone: riskyTabActive.value ? 'danger' : 'default'
  })
  if (!ok) return
  publishing.value = true
  try {
    const response = await apiFetch<any>('/api/admin/config-center/publish', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: { config: form, summary: statusText.value || '发布配置' }
    })
    draftState.value = null
    statusText.value = `已发布 v${response.data?.version || ''}`
    notifySuccess('配置已发布')
    await loadConfig()
  } finally {
    publishing.value = false
  }
}

async function validateConfig() {
  validating.value = true
  try {
    const response = await apiFetch<any>('/api/admin/config-center/validate', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: form
    })
    validationIssues.value = response.data?.issues || []
    if (validationIssues.value.length === 0) {
      notifySuccess('配置校验通过')
      statusText.value = '配置校验通过'
    } else {
      notifyWarning('发现配置提醒')
      statusText.value = `发现 ${validationIssues.value.length} 条提醒`
      const issueTab = tabForIssue(validationIssues.value[0]?.module || '')
      if (issueTab) activeTab.value = issueTab
    }
  } finally {
    validating.value = false
  }
}

async function testCurrentTab() {
  testing.value = true
  try {
    const tab = tabs.find((item) => item.key === activeTab.value)
    const response = await apiFetch<any>('/api/admin/config-center/test', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: { module: tab?.label || '配置' }
    })
    notifySuccess('检测通过', response.data?.message)
  } finally {
    testing.value = false
  }
}

async function resetConfig() {
  const ok = await confirmAction({
    title: '恢复默认配置',
    message: '当前后台配置会被默认值覆盖。',
    confirmText: '恢复默认',
    tone: 'danger'
  })
  if (!ok) return
  resetting.value = true
  try {
    const response = await apiFetch<any>('/api/admin/config-center/reset', { method: 'POST' })
    Object.assign(form, normalizeConfig(response.data || defaultConfig()))
    validationIssues.value = []
    statusText.value = '已恢复默认配置'
    notifySuccess('已恢复默认')
    await loadConfig()
  } finally {
    resetting.value = false
  }
}

async function loadHistory() {
  const [versionResponse, auditResponse] = await Promise.all([
    apiFetch<any>('/api/admin/config-center/versions', { toast: false }),
    apiFetch<any>('/api/admin/config-center/audit', { toast: false })
  ])
  versions.value = versionResponse.data || []
  audits.value = auditResponse.data || []
}

function useDraft() {
  if (!draftState.value?.config) return
  Object.assign(form, normalizeConfig(draftState.value.config))
  statusText.value = '已载入草稿'
  notifySuccess('已载入草稿')
}

async function clearDraft() {
  const ok = await confirmAction({
    title: '清除草稿',
    message: '未发布的配置草稿会被删除。',
    confirmText: '清除',
    tone: 'danger'
  })
  if (!ok) return
  clearingDraft.value = true
  try {
    const response = await apiFetch<any>('/api/admin/config-center/draft', { method: 'DELETE' })
    Object.assign(lifecycle, response.data || {})
    draftState.value = null
    statusText.value = '草稿已清除'
    notifySuccess('草稿已清除')
    await loadHistory()
  } finally {
    clearingDraft.value = false
  }
}

async function rollbackConfig(version: number) {
  const ok = await confirmAction({
    title: `回滚到 v${version}`,
    message: '回滚会生成一个新的发布版本。',
    confirmText: '回滚',
    tone: 'danger'
  })
  if (!ok) return
  rollingBack.value = version
  try {
    const response = await apiFetch<any>(`/api/admin/config-center/rollback/${version}`, { method: 'POST' })
    statusText.value = `已回滚，新版本 v${response.data?.version || ''}`
    notifySuccess('配置已回滚')
    await loadConfig()
  } finally {
    rollingBack.value = 0
  }
}

async function exportConfig() {
  const response = await apiFetch<any>('/api/admin/config-center/export')
  const blob = new Blob([JSON.stringify(response.data, null, 2)], { type: 'application/json' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `pixel-config-${Date.now()}.json`
  a.click()
  URL.revokeObjectURL(url)
  notifySuccess('配置快照已导出')
}

function addBackend() {
  form.model_routing.backends.push({
    id: `node-${Date.now()}`,
    name: '新模型节点',
    backend_type: 'openai-compatible',
    capability: 'image_generate',
    base_url: '',
    model_code: '',
    api_key: '',
    enabled: true,
    weight: 10,
    timeout_seconds: 60,
    retry_count: 1,
    supports_text: false,
    supports_image: true
  })
}

function removeBackend(id: string) {
  form.model_routing.backends = form.model_routing.backends.filter((item: any) => item.id !== id)
}

function addPlan() {
  ops.value.billing.recharge_plans.push({
    id: `plan-${Date.now()}`,
    label: '新套餐',
    amount: 100,
    credits: 100,
    enabled: true
  })
}

function applyMinioPreset() {
  Object.assign(ops.value.storage, {
    driver: 's3',
    object_storage_enabled: true,
    object_storage_provider: 'minio',
    endpoint: 'http://minio:9000',
    bucket: 'image-site-sandbox',
    access_key: ops.value.storage.access_key || 'image-site-minio',
    secret_key: ops.value.storage.secret_key || '',
    cdn_domain: ''
  })
  statusText.value = '已填入 MinIO 沙箱'
  notifySuccess('已填入 MinIO 沙箱', 'SecretKey 使用预生产环境值')
}

const riskyTabActive = computed(() => ['payment', 'generation', 'storage', 'security', 'external'].includes(activeTab.value))

function tabForIssue(module: string): TabKey | '' {
  if (module.includes('站点')) return 'site'
  if (module.includes('登录')) return 'auth'
  if (module.includes('生图') || module.includes('模型')) return 'generation'
  if (module.includes('支付') || module.includes('套餐')) return 'payment'
  if (module.includes('代理')) return 'agent'
  if (module.includes('存储')) return 'storage'
  if (module.includes('安全')) return 'security'
  return ''
}

function formatDate(value: string) {
  if (!value) return '-'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return '-'
  return date.toLocaleString('zh-CN', { hour12: false })
}

function defaultConfig() {
  return normalizeConfig({})
}

function normalizeConfig(input: any) {
  return {
    app_name: input.app_name || '像素群岛',
    logo_url: input.logo_url || '/brand/pixel-islands-logo.svg',
    hero_image_url: input.hero_image_url || '/generated-ui/workspace-atmosphere.png',
    tagline: input.tagline || '',
    home_headline: input.home_headline || '',
    home_subheadline: input.home_subheadline || '',
    customer_service_email: input.customer_service_email || '',
    customer_service_phone: input.customer_service_phone || '',
    customer_service_url: input.customer_service_url || '',
    footer_text: input.footer_text || '',
    seo_title: input.seo_title || '',
    seo_keywords: input.seo_keywords || '',
    seo_description: input.seo_description || '',
    default_locale: input.default_locale || 'zh-CN',
    languages: Array.isArray(input.languages) ? input.languages : [],
    feature_guest_trial: input.feature_guest_trial ?? true,
    feature_ai_label: input.feature_ai_label ?? true,
    ai_label_strategy: input.ai_label_strategy || { enabled: true },
    model_routing: {
      strategy: input.model_routing?.strategy || 'weighted',
      backends: Array.isArray(input.model_routing?.backends) ? input.model_routing.backends : []
    },
    operations_settings: normalizeOps(input.operations_settings || {})
  }
}

function normalizeOps(input: any) {
  return {
    auth: {
      registration_enabled: input.auth?.registration_enabled ?? true,
      email_login_enabled: input.auth?.email_login_enabled ?? true,
      phone_login_enabled: input.auth?.phone_login_enabled ?? true,
      wechat_login_enabled: input.auth?.wechat_login_enabled ?? true,
      email_verify_enabled: input.auth?.email_verify_enabled ?? true,
      sms_verify_enabled: input.auth?.sms_verify_enabled ?? false,
      human_verification_enabled: input.auth?.human_verification_enabled ?? true,
      mfa_required: input.auth?.mfa_required ?? false,
      password_min_length: input.auth?.password_min_length || 8
    },
    generation: {
      default_model: input.generation?.default_model || 'gpt-image-1',
      default_provider: input.generation?.default_provider || 'image-primary-node',
      max_concurrent_tasks: input.generation?.max_concurrent_tasks || 4,
      max_generate_count: input.generation?.max_generate_count || 4,
      allowed_resolutions: input.generation?.allowed_resolutions || ['1024x1024'],
      default_resolution: input.generation?.default_resolution || '1024x1024',
      failure_retry_count: input.generation?.failure_retry_count ?? 1,
      queue_strategy: input.generation?.queue_strategy || 'balanced',
      prompt_moderation_enabled: input.generation?.prompt_moderation_enabled ?? true
    },
    payment: {
      enabled: input.payment?.enabled ?? true,
      sandbox_enabled: input.payment?.sandbox_enabled ?? true,
      order_timeout_minutes: input.payment?.order_timeout_minutes || 30,
      providers: input.payment?.providers || []
    },
    billing: {
      currency: input.billing?.currency || 'CNY',
      credit_unit_name: input.billing?.credit_unit_name || '算力点',
      credit_ratio: input.billing?.credit_ratio || 1,
      min_recharge_amount: input.billing?.min_recharge_amount || 10,
      free_trial_credits: input.billing?.free_trial_credits || 1,
      recharge_plans: input.billing?.recharge_plans || [],
      pricing_rules: input.billing?.pricing_rules || []
    },
    commission: {
      enabled: input.commission?.enabled ?? true,
      settlement_basis: input.commission?.settlement_basis || 'recharge',
      level1_rate: input.commission?.level1_rate ?? 0.12,
      level2_rate: input.commission?.level2_rate ?? 0.04
    },
    agent: {
      enabled: input.agent?.enabled ?? true,
      application_enabled: input.agent?.application_enabled ?? true,
      custom_domain_enabled: input.agent?.custom_domain_enabled ?? true,
      whitelabel_enabled: input.agent?.whitelabel_enabled ?? true,
      agent_pricing_enabled: input.agent?.agent_pricing_enabled ?? true,
      allow_agent_view_customer_images: input.agent?.allow_agent_view_customer_images ?? false,
      allow_agent_view_customer_prompts: input.agent?.allow_agent_view_customer_prompts ?? false,
      limit_agent_customer_export: input.agent?.limit_agent_customer_export ?? true,
      min_price_protection_enabled: input.agent?.min_price_protection_enabled ?? true,
      settlement_cycle: input.agent?.settlement_cycle || 'monthly',
      invite_code_prefix: input.agent?.invite_code_prefix || 'PX',
      customer_scope: input.agent?.customer_scope || 'own'
    },
    storage: {
      driver: input.storage?.driver || 'local',
      local_upload_dir: input.storage?.local_upload_dir || '../web/public/uploads',
      local_generated_dir: input.storage?.local_generated_dir || '../web/public/generated',
      object_storage_enabled: input.storage?.object_storage_enabled ?? false,
      object_storage_provider: input.storage?.object_storage_provider || 's3',
      endpoint: input.storage?.endpoint || '',
      bucket: input.storage?.bucket || '',
      access_key: input.storage?.access_key || '',
      secret_key: input.storage?.secret_key || '',
      cdn_domain: input.storage?.cdn_domain || '',
      max_upload_mb: input.storage?.max_upload_mb || 20,
      allowed_types: input.storage?.allowed_types || ['image/png', 'image/jpeg', 'image/webp']
    },
    security: {
      cors_allowed_origins: input.security?.cors_allowed_origins || ['http://localhost:3000'],
      sensitive_words: input.security?.sensitive_words || [],
      rate_limit_per_minute: input.security?.rate_limit_per_minute || 120,
      ip_blocklist: input.security?.ip_blocklist || [],
      ip_allowlist: input.security?.ip_allowlist || [],
      admin_audit_enabled: input.security?.admin_audit_enabled ?? true,
      abnormal_login_lock_enabled: input.security?.abnormal_login_lock_enabled ?? true,
      abnormal_login_max_attempts: input.security?.abnormal_login_max_attempts || 5
    },
    notification: {
      smtp_enabled: input.notification?.smtp_enabled ?? true,
      smtp_host: input.notification?.smtp_host || '',
      smtp_port: input.notification?.smtp_port || 465,
      smtp_username: input.notification?.smtp_username || '',
      smtp_password: input.notification?.smtp_password || '',
      smtp_sender: input.notification?.smtp_sender || '',
      sms_enabled: input.notification?.sms_enabled ?? false,
      sms_provider: input.notification?.sms_provider || 'aliyun',
      sms_access_key: input.notification?.sms_access_key || '',
      sms_secret: input.notification?.sms_secret || '',
      sms_sign_name: input.notification?.sms_sign_name || '',
      site_notice_enabled: input.notification?.site_notice_enabled ?? true,
      order_notice_enabled: input.notification?.order_notice_enabled ?? true,
      task_notice_enabled: input.notification?.task_notice_enabled ?? true
    },
    compliance: {
      icp_number: input.compliance?.icp_number || '',
      police_record_number: input.compliance?.police_record_number || '',
      content_review_enabled: input.compliance?.content_review_enabled ?? true,
      report_entry_enabled: input.compliance?.report_entry_enabled ?? true,
      generated_label_required: input.compliance?.generated_label_required ?? true,
      audit_log_retention_days: input.compliance?.audit_log_retention_days || 180
    },
    sub2api: {
      api_key_mode_enabled: input.sub2api?.api_key_mode_enabled ?? false,
      api_key: input.sub2api?.api_key || '',
      text_base_url: input.sub2api?.text_base_url || '',
      image_base_url: input.sub2api?.image_base_url || '',
      balance_sync_mode: input.sub2api?.balance_sync_mode || 'separated'
    },
    video_models: {
      enabled: input.video_models?.enabled ?? false,
      backends: input.video_models?.backends || []
    },
    external_services: {
      model_service_enabled: input.external_services?.model_service_enabled ?? false,
      payment_service_enabled: input.external_services?.payment_service_enabled ?? false,
      error_tracking_enabled: input.external_services?.error_tracking_enabled ?? false,
      error_tracking_dsn: input.external_services?.error_tracking_dsn || '',
      analytics_enabled: input.external_services?.analytics_enabled ?? false,
      analytics_provider: input.external_services?.analytics_provider || '',
      analytics_site_id: input.external_services?.analytics_site_id || '',
      analytics_token: input.external_services?.analytics_token || ''
    }
  }
}
</script>

<style scoped>
.config-tabs {
  display: flex;
  gap: 10px;
  overflow-x: auto;
  padding: 4px 2px 10px;
  scrollbar-width: thin;
}

.tab-btn {
  min-height: 38px;
  display: inline-flex;
  align-items: center;
  gap: 8px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  background: var(--ds-surface-2);
  color: var(--ds-heading);
  padding: 0 14px;
  font-weight: 760;
  white-space: nowrap;
  cursor: pointer;
  transition: background 160ms ease, color 160ms ease, border-color 160ms ease;
}

.tab-btn span {
  width: 24px;
  height: 24px;
  display: inline-grid;
  place-items: center;
  border-radius: var(--ds-radius-sm);
  background: var(--ds-accent-soft);
  color: var(--ds-accent-strong);
  font-size: 12px;
}

.tab-btn.active {
  border-color: var(--ds-primary);
  background: var(--ds-primary);
  color: var(--ds-primary-text);
  box-shadow: none;
}

.config-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 18px;
  align-items: start;
}

.lifecycle-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 14px;
}

.lifecycle-card {
  display: grid;
  gap: 8px;
}

.lifecycle-card h2 {
  margin: 0;
  color: var(--ds-heading);
  font-size: 24px;
  line-height: 1.15;
}

.lifecycle-card p {
  margin: 0;
  color: var(--ds-muted);
  line-height: 1.55;
}

.lifecycle-card span,
.history-row small,
.audit-row small {
  color: var(--ds-subtle);
  font-size: 12px;
  font-weight: 800;
}

.lifecycle-card.pending {
  border-color: color-mix(in srgb, var(--ds-accent) 28%, var(--ds-border));
  background: var(--ds-surface);
}

.mini-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.span-2 {
  grid-column: 1 / -1;
}

.form-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
}

.compact-grid {
  grid-template-columns: repeat(4, minmax(0, 1fr));
}

.section-title {
  display: grid;
  gap: 4px;
  margin-bottom: 18px;
}

.section-head {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  align-items: flex-start;
  margin-bottom: 18px;
}

.section-head .section-title {
  margin-bottom: 0;
}

.section-title span {
  color: var(--ds-muted);
  font-size: 13px;
  font-weight: 760;
}

.section-row,
.footer-panel {
  display: flex;
  justify-content: space-between;
  gap: 16px;
  align-items: flex-start;
}

.footer-panel h2 {
  margin: 0;
  color: var(--ds-heading);
  font-size: 24px;
  line-height: 1.2;
}

.footer-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  justify-content: flex-end;
}

.control {
  display: grid;
  gap: 8px;
  color: var(--ds-muted);
  font-size: 12px;
  font-weight: 900;
}

.control :deep(input),
.control :deep(textarea) {
  font-size: 14px;
}

.toggle-row {
  min-height: 38px;
  display: inline-flex;
  align-items: center;
  gap: 10px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  background: var(--ds-surface-2);
  color: var(--ds-heading);
  padding: 8px 12px;
  font-size: 13px;
  font-weight: 760;
  line-height: 1.2;
}

.toggle-row input {
  width: 18px;
  height: 18px;
  accent-color: var(--ds-accent);
}

.stack-list {
  display: grid;
  gap: 14px;
}

.line-card,
.mini-card,
.issue-card,
.history-row,
.audit-row {
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  background: var(--ds-surface-2);
  padding: 16px;
}

.line-card {
  display: grid;
  gap: 14px;
}

.line-title,
.line-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  align-items: center;
  justify-content: space-between;
}

.line-title strong {
  color: var(--ds-heading);
  overflow-wrap: anywhere;
}

.history-row,
.audit-row {
  display: grid;
  gap: 10px;
}

.history-row {
  grid-template-columns: minmax(0, 1fr) auto;
  align-items: center;
}

.history-row div,
.audit-row {
  min-width: 0;
}

.history-row strong,
.audit-row strong {
  color: var(--ds-heading);
}

.history-row span,
.audit-row span {
  display: block;
  margin-top: 4px;
  color: var(--ds-muted);
  overflow-wrap: anywhere;
}

.mini-card {
  display: grid;
  grid-template-columns: 110px repeat(3, minmax(0, 1fr));
  gap: 10px;
  align-items: end;
}

.danger-link,
.danger {
  color: var(--ds-danger) !important;
}

.danger-link {
  min-height: 36px;
  border: 0;
  background: transparent;
  font-weight: 900;
  cursor: pointer;
}

.empty-state {
  min-height: 220px;
}

.issue-list {
  display: grid;
  gap: 10px;
}

.issue-card {
  display: flex;
  justify-content: space-between;
  gap: 14px;
  color: var(--ds-heading);
}

.issue-card.error {
  border-color: color-mix(in srgb, var(--ds-danger) 38%, var(--ds-border));
}

.issue-card.warning {
  border-color: color-mix(in srgb, var(--ds-accent) 38%, var(--ds-border));
}

@media (max-width: 980px) {
  .lifecycle-grid,
  .config-grid,
  .form-grid,
  .compact-grid,
  .mini-card {
    grid-template-columns: 1fr;
  }

  .span-2 {
    grid-column: auto;
  }

  .section-row,
  .section-head,
  .footer-panel,
  .history-row {
    display: grid;
  }

  .footer-actions {
    justify-content: flex-start;
  }
}

@media (max-width: 640px) {
  .config-tabs {
    margin-inline: -4px;
    padding-inline: 4px;
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    overflow: visible;
  }

  .tab-btn {
    min-height: 42px;
    gap: 6px;
    padding: 0 10px;
    white-space: normal;
    line-height: 1.15;
  }

  .tab-btn span {
    width: 22px;
    height: 22px;
    flex: 0 0 auto;
  }

  .toggle-row {
    width: 100%;
    border-radius: 12px;
  }
}
</style>

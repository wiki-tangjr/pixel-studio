<template>
  <PixelShell
    :logo="siteLogo"
    :nav-items="adminNavItems"
    :note="adminShellNote"
    brand-to="/admin"
    subtitle="总管理后台"
    title="像素群岛"
    variant="admin"
  >
    <section class="px-page-head admin-home-head">
      <div>
        <p class="px-eyebrow">ADMIN CONSOLE</p>
        <h1>管理控制台</h1>
        <p>把上线、运营、模型、渠道和安全入口按任务分组，小白管理员先看待办，高频管理员快速进入配置。</p>
      </div>
      <div class="px-actions">
        <NuxtLink class="px-btn-ghost" to="/">查看前台</NuxtLink>
        <NuxtLink class="px-btn-secondary" to="/admin/dashboard">数据大盘</NuxtLink>
      </div>
    </section>

    <section class="admin-priority-grid">
      <NuxtLink
        v-for="item in priorityCards"
        :key="item.to"
        class="admin-priority-card"
        :to="item.to"
      >
        <span>{{ item.eyebrow }}</span>
        <strong>{{ item.title }}</strong>
        <p>{{ item.description }}</p>
      </NuxtLink>
    </section>

    <section class="admin-section-stack">
      <article v-for="section in adminSections" :key="section.title" class="admin-link-section">
        <header>
          <div>
            <p class="px-eyebrow">{{ section.eyebrow }}</p>
            <h2>{{ section.title }}</h2>
          </div>
          <span>{{ section.items.length }} 项</span>
        </header>
        <div class="admin-link-grid">
          <NuxtLink v-for="item in section.items" :key="item.to" class="admin-link-card" :to="item.to">
            <strong>{{ item.title }}</strong>
            <p>{{ item.description }}</p>
          </NuxtLink>
        </div>
      </article>
    </section>
  </PixelShell>
</template>

<script setup lang="ts">
import { adminNavItems, adminShellNote } from '../../utils/pixelNav'

definePageMeta({
  middleware: ['admin']
})

const siteLogo = '/brand/pixel-islands-logo.svg'

const adminCards = [
  {
    eyebrow: '运营初始化',
    title: '初始化向导',
    description: '按步骤完成站点、登录、套餐、支付、模型和风控配置。',
    to: '/admin/onboarding',
    group: 'launch'
  },
  {
    eyebrow: '上线检查',
    title: '上线体检',
    description: '检查密钥、沙箱、CORS、备份和关键接口。',
    to: '/admin/launch-readiness',
    group: 'launch'
  },
  {
    eyebrow: '沙箱联调',
    title: '外部服务联调',
    description: '测试支付、模型、存储、通知和监控配置。',
    to: '/admin/external-services',
    group: 'launch'
  },
  {
    eyebrow: '生态资源',
    title: '市场资源管理',
    description: '查看智能体、技能、模型、提示词和模板资源状态。',
    to: '/admin/market',
    group: 'operations'
  },
  {
    eyebrow: '连接器',
    title: '外部工具连接器',
    description: '管理模型、支付、存储、邮件和分析连接器。',
    to: '/admin/connectors',
    group: 'operations'
  },
  {
    eyebrow: '创作者激励',
    title: '投稿审核',
    description: '审核模板、提示词和案例投稿。',
    to: '/admin/reward-submissions',
    group: 'channel'
  },
  {
    eyebrow: '业务闭环',
    title: '支付积分生图',
    description: '演练订单入账、积分扣减、生图和作品保存。',
    to: '/admin/core-workflow',
    group: 'launch'
  },
  {
    eyebrow: '上线验收',
    title: 'UAT 验收面板',
    description: '创建测试数据、跑验收、导出报告。',
    to: '/admin/uat',
    group: 'launch'
  },
  {
    eyebrow: '小白运营',
    title: '后台配置中心',
    description: '集中配置站点、登录、生图、支付和外部服务。',
    to: '/admin/config-center',
    group: 'operations'
  },
  {
    eyebrow: '模型调度',
    title: '模型路由配置',
    description: '管理模型节点、权重、超时、重试和启停。',
    to: '/admin/model-routing',
    group: 'model'
  },
  {
    eyebrow: '站点品牌',
    title: '站点设置',
    description: '配置站点名称、Logo、游客体验和公开信息。',
    to: '/admin/site-settings',
    group: 'operations'
  },
  {
    eyebrow: '内容标识',
    title: 'AI 标识策略',
    description: '控制水印、隐式标识和下载权限。',
    to: '/admin/ai-label',
    group: 'operations'
  },
  {
    eyebrow: '数据运营',
    title: '数据大盘',
    description: '查看用户、任务、充值、代理商和模型数据。',
    to: '/admin/dashboard',
    group: 'operations'
  },
  {
    eyebrow: '任务记录',
    title: '生图记录',
    description: '查看生成、修复、放大和重试任务。',
    to: '/admin/tasks',
    group: 'model'
  },
  {
    eyebrow: '安全备份',
    title: '备份中心',
    description: '创建配置备份，支持迁移和回滚。',
    to: '/admin/backups',
    group: 'security'
  },
  {
    eyebrow: '商业设置',
    title: '运营设置',
    description: '管理登录、支付、返佣、通知和合规。',
    to: '/admin/operations',
    group: 'operations'
  },
  {
    eyebrow: '用户资产',
    title: '用户管理',
    description: '查看用户资料、余额、账号状态和风控信息。',
    to: '/admin/users',
    group: 'operations'
  },
  {
    eyebrow: '支付订单',
    title: '订单管理',
    description: '查看充值订单、渠道状态和回调记录。',
    to: '/admin/orders',
    group: 'operations'
  },
  {
    eyebrow: '套餐计费',
    title: '套餐配置',
    description: '配置套餐、最低充值和游客试用额度。',
    to: '/admin/plans',
    group: 'operations'
  },
  {
    eyebrow: '渠道增长',
    title: '返佣管理',
    description: '查看返佣、提现申请和结算状态。',
    to: '/admin/affiliate',
    group: 'channel'
  },
  {
    eyebrow: '白标渠道',
    title: '代理商管理',
    description: '管理代理商、客户、域名和权限边界。',
    to: '/admin/agents',
    group: 'channel'
  },
  {
    eyebrow: '模型资产',
    title: '模型与供应商',
    description: '查看供应商、模型能力和启停状态。',
    to: '/admin/models',
    group: 'model'
  },
  {
    eyebrow: '提示词资产',
    title: '模板管理',
    description: '管理行业提示词模板、标签和版本。',
    to: '/admin/templates',
    group: 'model'
  },
  {
    eyebrow: '行业场景',
    title: '行业场景配置',
    description: '管理六大行业、细分场景和前台入口。',
    to: '/admin/industry-scenes',
    group: 'model'
  },
  {
    eyebrow: '提示词策略',
    title: '侧向提示词配置',
    description: '配置行业侧向提示词、负向词和输出规范。',
    to: '/admin/prompt-strategy',
    group: 'model'
  },
  {
    eyebrow: '行业运营',
    title: '行业运营数据',
    description: '按行业查看任务、积分、渠道和转化数据。',
    to: '/admin/industry-analytics',
    group: 'channel'
  },
  {
    eyebrow: '安全审计',
    title: '日志与风控',
    description: '查看操作日志、风控开关和审核配置。',
    to: '/admin/risk-control',
    group: 'security'
  },
  {
    eyebrow: '权限体系',
    title: '角色权限',
    description: '查看管理员、运营、代理商和用户权限。',
    to: '/admin/roles',
    group: 'security'
  },
  {
    eyebrow: '系统审计',
    title: '系统日志',
    description: '查看后台操作、风控动作和系统事件。',
    to: '/admin/logs',
    group: 'security'
  }
]

const priorityCards = adminCards.filter((item) => item.group === 'launch')

const sectionConfig = [
  { key: 'operations', eyebrow: 'OPERATIONS', title: '日常运营' },
  { key: 'model', eyebrow: 'AI STUDIO', title: '模型与内容' },
  { key: 'channel', eyebrow: 'CHANNEL', title: '代理与增长' },
  { key: 'security', eyebrow: 'SECURITY', title: '安全与审计' }
]

const adminSections = sectionConfig.map((section) => ({
  ...section,
  items: adminCards.filter((item) => item.group === section.key)
}))
</script>

<style scoped>
.admin-home-head {
  align-items: center !important;
}

.admin-priority-grid {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: 12px;
}

.admin-priority-card,
.admin-link-section,
.admin-link-card {
  position: relative;
  overflow: hidden;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  background: var(--ds-surface);
  color: inherit;
  text-decoration: none;
  transition: border-color var(--ds-motion) var(--ds-ease), background var(--ds-motion) var(--ds-ease), transform var(--ds-motion) var(--ds-ease), box-shadow var(--ds-motion) var(--ds-ease);
}

.admin-priority-card {
  min-height: 176px;
  display: grid;
  align-content: space-between;
  gap: 14px;
  padding: 18px;
}

.admin-priority-card:first-child {
  background: var(--ds-primary);
  color: var(--ds-primary-text);
}

.admin-priority-card:hover,
.admin-link-card:hover {
  transform: translateY(-2px);
  border-color: var(--ds-border-strong);
  background: color-mix(in srgb, var(--ds-surface) 72%, var(--ds-bg));
  box-shadow: var(--ds-shadow-lg);
}

.admin-priority-card span {
  color: var(--ds-accent);
  font-size: 11px;
  font-weight: 760;
  letter-spacing: 0.08em;
}

.admin-priority-card:first-child span {
  color: color-mix(in srgb, var(--ds-accent-strong) 62%, white) !important;
}

.admin-priority-card strong {
  color: inherit;
  font-size: clamp(18px, 1.4vw, 24px);
  line-height: 1.18;
}

.admin-priority-card:first-child strong {
  color: var(--ds-primary-text) !important;
}

.admin-priority-card p {
  margin: 0;
  color: var(--ds-muted);
  font-size: 13px;
  line-height: 1.55;
}

.admin-priority-card:first-child p {
  color: color-mix(in srgb, var(--ds-primary-text) 72%, transparent) !important;
}

:global(:root[data-theme="dark"] .admin-priority-card:first-child) {
  border-color: color-mix(in srgb, var(--ds-accent) 36%, var(--ds-border)) !important;
  background:
    radial-gradient(circle at 20% 0%, var(--ds-accent-soft), transparent 46%),
    color-mix(in srgb, var(--ds-surface-2) 82%, var(--ds-bg)) !important;
  color: var(--ds-heading) !important;
}

:global(:root[data-theme="dark"] .admin-priority-card:first-child strong) {
  color: var(--ds-heading) !important;
}

:global(:root[data-theme="dark"] .admin-priority-card:first-child p) {
  color: var(--ds-muted) !important;
}

.admin-section-stack {
  display: grid;
  gap: 14px;
}

.admin-link-section {
  display: grid;
  gap: 14px;
  padding: 18px;
}

.admin-link-section header {
  display: flex;
  align-items: end;
  justify-content: space-between;
  gap: 14px;
  padding-bottom: 12px;
  border-bottom: 1px solid var(--ds-border);
}

.admin-link-section h2 {
  margin: 0;
  color: var(--ds-heading);
  font-size: 18px;
}

.admin-link-section header > span {
  color: var(--ds-subtle);
  font-size: 12px;
  font-weight: 720;
}

.admin-link-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 10px;
}

.admin-link-card {
  min-height: 116px;
  display: grid;
  gap: 8px;
  align-content: start;
  padding: 14px;
  background: color-mix(in srgb, var(--ds-surface) 78%, var(--ds-bg));
}

.admin-link-card strong {
  color: var(--ds-heading);
  font-size: 15px;
  line-height: 1.25;
}

.admin-link-card p {
  margin: 0;
  color: var(--ds-muted);
  font-size: 12px;
  line-height: 1.5;
}

@media (max-width: 1200px) {
  .admin-priority-grid {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }

  .admin-link-grid {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
}

@media (max-width: 760px) {
  .admin-priority-grid,
  .admin-link-grid {
    grid-template-columns: 1fr;
  }
}
</style>

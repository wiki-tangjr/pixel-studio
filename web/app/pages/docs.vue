<template>
  <PixelShell
    :logo="siteLogo"
    :nav-items="userNavItems"
    :note="userShellNote"
    subtitle="开放接入文档"
    :title="siteTitle"
    variant="user"
  >
    <section class="px-page-head">
      <div>
        <p class="px-eyebrow">OPEN DOCS</p>
        <h1>开放接入文档</h1>
        <p>当前提供沙箱联调、外部服务配置和 API 接入说明入口。项目未声明开源时，不误导为已开源。</p>
      </div>
      <div class="px-actions">
        <NuxtLink class="px-btn-secondary" to="/admin/external-services">
          <PlugZap :size="16" :stroke-width="2" />
          外部联调
        </NuxtLink>
      </div>
    </section>

    <section class="docs-grid">
      <article v-for="doc in docs" :key="doc.title" class="px-card docs-card">
        <component :is="doc.icon" :size="24" :stroke-width="1.9" />
        <div>
          <h2>{{ doc.title }}</h2>
          <p>{{ doc.text }}</p>
        </div>
        <NuxtLink class="px-btn-ghost" :to="doc.to">查看</NuxtLink>
      </article>
    </section>
  </PixelShell>
</template>

<script setup lang="ts">
import { BookOpenText, Code2, Database, PlugZap, ShieldCheck } from 'lucide-vue-next'
import { userNavItems, userShellNote } from '../utils/pixelNav'

const siteTitle = '像素工坊'
const siteLogo = '/brand/pixel-workshop-logo.svg'
const docs = [
  { title: 'API 接入说明', text: '市场、任务、作品、订单和积分接口的沙箱结构。', to: '/docs#api', icon: Code2 },
  { title: '外部服务配置', text: '模型、支付、存储、邮件和统计的安全配置方式。', to: '/admin/external-services', icon: PlugZap },
  { title: '沙箱联调流程', text: '不真实扣款、不调用生产模型的联调检查路径。', to: '/admin/launch-readiness', icon: ShieldCheck },
  { title: '数据与备份', text: '预生产迁移、备份、恢复和回滚说明入口。', to: '/admin/backups', icon: Database },
  { title: '运营手册', text: '小白管理员可按初始化、体检、UAT 逐步完成验收。', to: '/admin/onboarding', icon: BookOpenText }
]
</script>

<style scoped>
.docs-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
}

.docs-card {
  display: grid;
  grid-template-columns: 42px minmax(0, 1fr) auto;
  gap: 14px;
  align-items: center;
  padding: 18px;
}

.docs-card > svg {
  color: var(--ds-accent-strong);
}

.docs-card h2 {
  margin: 0;
  color: var(--ds-heading);
  font-size: 18px;
}

.docs-card p {
  margin: 6px 0 0;
  color: var(--ds-muted);
  font-size: 13px;
  line-height: 1.55;
}
</style>

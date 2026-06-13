<template>
  <div class="rules-shell">
    <AppTopbar eyebrow="PRODUCT RULES" title="公开页与登录后工作台边界" subtitle="首页负责吸引和建立信任，价格、积分、下载、项目管理、代理能力放到登录后承接。">
      <NuxtLink class="nav-btn" to="/">公开首页</NuxtLink>
      <NuxtLink class="nav-btn" to="/workspace">用户工作台</NuxtLink>
      <NuxtLink class="nav-btn" to="/admin">后台配置</NuxtLink>
    </AppTopbar>

    <section class="rules-hero">
      <div>
        <p class="panel-title">CONVERSION LOGIC</p>
        <h2>先展示价值，再承接付费</h2>
        <p>未登录前不强调收费，只突出结果、行业案例和一次免费试用。登录后再展示积分、套餐、下载、项目库和后台配置。</p>
      </div>
      <img src="/generated-ui/review-client-atelier.png" alt="工作台承接" />
    </section>

    <section class="rules-grid">
      <article v-for="rule in rules" :key="rule.title" class="rule-card" :class="{ dark: rule.dark }">
        <span>{{ rule.stage }}</span>
        <h2>{{ rule.title }}</h2>
        <p>{{ rule.copy }}</p>
      </article>
    </section>
  </div>
</template>

<script setup lang="ts">
const rules = [
  {
    stage: '公开首页',
    title: '不主动暴露收费',
    copy: '首页只展示网站能力、行业案例、客户评价和免费试用窗口，吸引用户注册。',
    dark: true
  },
  {
    stage: '游客试用',
    title: '生成带水印预览',
    copy: '游客可体验一张图，结果带网站水印，下载和继续使用时引导登录。',
    dark: false
  },
  {
    stage: '登录工作台',
    title: '积分与套餐承接',
    copy: '登录后展示余额、积分消耗、充值、包月套餐和项目库。',
    dark: false
  },
  {
    stage: '后台配置',
    title: '大部分规则后台可调',
    copy: '注册方式、支付渠道、积分价格、AI 标识、代理权限、模型路由都进入后台配置。',
    dark: false
  }
]
</script>

<style scoped>
.rules-shell {
  min-height: 100vh;
  padding: 28px;
  display: grid;
  gap: 22px;
  background:
    radial-gradient(circle at 16% 0%, var(--ds-bg-glow), transparent 30%),
    var(--ds-bg);
}

.rules-hero {
  display: grid;
  grid-template-columns: minmax(0, 0.8fr) minmax(360px, 0.7fr);
  gap: 20px;
  align-items: stretch;
  border: 1px solid var(--luxury-border);
  border-radius: var(--ds-radius-card);
  background: var(--ds-surface-alpha);
  box-shadow: var(--luxury-shadow);
  padding: 28px;
}

.rules-hero h2 {
  max-width: 8ch;
  margin: 12px 0 0;
  color: var(--luxury-navy);
  font-size: clamp(50px, 7vw, 96px);
  line-height: 0.95;
}

.rules-hero p {
  color: var(--ds-muted);
  line-height: 1.85;
}

.rules-hero img {
  min-height: 420px;
  border-radius: var(--ds-radius-image);
  object-fit: cover;
}

.rules-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 18px;
}

.rule-card {
  min-height: 280px;
  display: grid;
  align-content: space-between;
  border: 1px solid var(--luxury-border);
  border-radius: var(--ds-radius-card);
  background: var(--ds-surface-alpha);
  box-shadow: var(--luxury-shadow);
  padding: 28px;
}

.rule-card.dark {
  background: var(--ds-primary);
  color: var(--ds-primary-text);
}

.rule-card span {
  color: var(--luxury-gold);
  font-family: var(--luxury-mono);
  font-weight: 900;
}

.rule-card h2 {
  margin: 14px 0;
  color: var(--luxury-navy);
  font-size: 36px;
}

.rule-card.dark h2 {
  color: var(--ds-primary-text);
}

.rule-card p {
  color: var(--ds-muted);
  line-height: 1.8;
}

.rule-card.dark p {
  color: color-mix(in srgb, var(--ds-primary-text) 74%, transparent);
}

.nav-btn {
  min-height: 42px;
  border-radius: var(--ds-radius-control);
  padding: 0 14px;
  background: var(--ds-secondary);
  color: var(--ds-heading);
  text-decoration: none;
  font-weight: 850;
  display: inline-flex;
  align-items: center;
  transition: background var(--ds-motion-fast) var(--ds-ease);
}

.nav-btn:hover {
  background: var(--ds-secondary-hover);
}

@media (max-width: 1180px) {
  .rules-hero,
  .rules-grid {
    grid-template-columns: 1fr;
  }
}
</style>

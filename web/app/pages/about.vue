<template>
  <div class="info-page">
    <nav class="info-nav">
      <NuxtLink to="/">像素群岛</NuxtLink>
      <div>
        <NuxtLink to="/help">帮助中心</NuxtLink>
        <NuxtLink to="/login">登录</NuxtLink>
      </div>
    </nav>

    <main class="info-page__main">
      <section class="px-page-head">
        <div>
          <p class="px-eyebrow">ABOUT PIXEL ATELIER</p>
          <h1>给中国商业团队用的 AI 全能创作平台</h1>
          <p>像素群岛不是单纯的模型演示站，而是围绕行业、素材、提示词、扣点、代理商和后台运营搭建的商业创作平台，覆盖图像、视频与网站代码生成。</p>
        </div>
        <NuxtLink class="px-btn-secondary" to="/workspace">进入用户中心</NuxtLink>
      </section>

      <section v-reveal class="px-grid-3">
        <article v-for="item in values" :key="item.title" class="px-card">
          <p class="px-eyebrow">{{ item.eyebrow }}</p>
          <h2>{{ item.title }}</h2>
          <p class="px-muted">{{ item.text }}</p>
        </article>
      </section>

      <section v-reveal class="px-dark-card about-statement">
        <p class="px-eyebrow">WHY IT WORKS</p>
        <h2>让客户先看见结果，再决定继续</h2>
        <p>落地页负责吸引，用户中心负责持续创作，代理商后台负责渠道，总后台负责统一配置和风控。</p>
      </section>
    </main>
  </div>
</template>

<script setup lang="ts">
useHead({ title: '关于我们' })

const values = [
  { eyebrow: '行业化', title: '按真实业务场景组织', text: '电商、服饰、影楼、家装、广告、房旅都有独立入口、示例图和侧向提示词。' },
  { eyebrow: '可运营', title: '后台能控制大部分配置', text: '站点、支付、积分、模型路由、代理商、返佣、AI 内容标识都可以后台调整。' },
  { eyebrow: '可扩展', title: '不绑定单一供应商', text: '支持多模型、多接口地址和权重配置，并为视频模型预留扩展空间。' }
]
</script>

<style scoped>
.info-page {
  min-height: 100vh;
  padding: 24px;
  background: linear-gradient(180deg, var(--ds-bg-soft), var(--ds-bg));
}

.info-nav,
.info-page__main {
  width: min(1180px, 100%);
  margin: 0 auto;
}

.info-nav {
  min-height: 70px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 22px;
}

.info-nav a {
  min-width: 44px;
  min-height: 40px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: var(--ds-heading);
  font-weight: 950;
  text-decoration: none;
  transition: color var(--ds-motion-fast) var(--ds-ease);
}

.info-nav a:hover {
  color: var(--ds-accent-strong);
}

.info-nav div {
  display: flex;
  gap: 18px;
  flex-wrap: wrap;
  justify-content: flex-end;
}

.info-page__main {
  display: grid;
  gap: 20px;
}

.about-statement h2 {
  max-width: 12ch;
  font-size: clamp(42px, 6vw, 82px);
}
</style>

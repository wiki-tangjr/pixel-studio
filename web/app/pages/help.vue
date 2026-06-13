<template>
  <div class="info-page">
    <nav class="info-nav">
      <NuxtLink to="/">像素群岛</NuxtLink>
      <div>
        <NuxtLink to="/about">关于我们</NuxtLink>
        <NuxtLink to="/login">登录</NuxtLink>
      </div>
    </nav>

    <main class="info-page__main">
      <section class="px-page-head">
        <div>
          <p class="px-eyebrow">HELP CENTER</p>
          <h1>帮助中心</h1>
          <p>把游客试用、用户创作、充值扣点、代理商申请和常见合规问题整理成清晰入口。</p>
        </div>
        <input class="px-field" placeholder="搜索：水印、积分、修复、代理商..." aria-label="搜索帮助" />
      </section>

      <section class="px-grid-3">
        <article v-for="item in helpCards" :key="item.title" class="px-card">
          <p class="px-eyebrow">{{ item.eyebrow }}</p>
          <h2>{{ item.title }}</h2>
          <p class="px-muted">{{ item.text }}</p>
        </article>
      </section>

      <section class="px-card">
        <p class="px-eyebrow">FAQ</p>
        <div class="faq-list">
          <article v-for="item in faqs" :key="item.q">
            <strong>{{ item.q }}</strong>
            <p>{{ item.a }}</p>
          </article>
        </div>
      </section>
    </main>
  </div>
</template>

<script setup lang="ts">
useHead({ title: '帮助中心' })

const helpCards = [
  { eyebrow: '创作', title: '如何生成第一张图', text: '选择行业、输入正向需求、选择尺寸和张数，系统会补全行业侧向提示词。' },
  { eyebrow: '素材', title: '哪些功能需要上传图片', text: '图生图、修复、放大、局部重绘、背景替换和拼图都需要用户上传素材。' },
  { eyebrow: '渠道', title: '如何申请代理商', text: '用户中心可提交代理商申请，通过后进入独立代理商后台配置品牌、域名和价格。' }
]

const faqs = [
  { q: '免费试用生成的图能下载吗？', a: '游客只能看到带水印预览，下载高清图或继续编辑需要登录。' },
  { q: '积分如何扣除？', a: '后台按模型、功能、分辨率和张数配置扣点规则，用户下单前会展示预估消耗。' },
  { q: '代理商能看客户作品吗？', a: '这是敏感权限，由平台管理员统一控制，代理商后台只展示当前权限状态。' }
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

.faq-list {
  display: grid;
  gap: 12px;
}

.faq-list article {
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  background: var(--ds-surface-alpha);
  padding: 18px;
}

.faq-list strong {
  color: var(--ds-heading);
}

.faq-list p {
  margin: 8px 0 0;
  color: var(--ds-muted);
  line-height: 1.8;
}
</style>

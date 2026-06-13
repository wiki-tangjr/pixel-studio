<template>
  <div class="policy-page">
    <nav class="policy-nav">
      <NuxtLink to="/">像素群岛</NuxtLink>
      <div>
        <NuxtLink to="/privacy">隐私政策</NuxtLink>
        <NuxtLink to="/terms">服务条款</NuxtLink>
      </div>
    </nav>
    <main class="policy-layout">
      <aside class="px-dark-card">
        <p class="px-eyebrow">{{ eyebrow }}</p>
        <h1>{{ title }}</h1>
        <p>版本日期：2026-05-14。条款如有更新，我们会在本页发布最新版本。</p>
      </aside>
      <section class="policy-doc px-card">
        <article v-for="section in sections" :key="section.title">
          <h2>{{ section.title }}</h2>
          <p>{{ section.text }}</p>
        </article>
      </section>
    </main>
  </div>
</template>

<script setup lang="ts">
defineProps<{
  title: string
  eyebrow: string
  sections: Array<{ title: string; text: string }>
}>()
</script>

<style scoped>
.policy-page {
  min-height: 100vh;
  padding: 24px;
  background: linear-gradient(180deg, var(--ds-bg-soft), var(--ds-bg));
}

.policy-nav,
.policy-layout {
  width: min(1180px, 100%);
  margin: 0 auto;
}

.policy-nav {
  min-height: 70px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 22px;
}

.policy-nav a {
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

.policy-nav a:hover {
  color: var(--ds-accent-strong);
}

.policy-nav div {
  display: flex;
  gap: 18px;
  flex-wrap: wrap;
  justify-content: flex-end;
}

.policy-layout {
  display: grid;
  grid-template-columns: 360px minmax(0, 1fr);
  gap: 22px;
}

.px-dark-card h1 {
  margin: 0;
  font-size: clamp(44px, 6vw, 76px);
  line-height: 0.98;
}

.policy-doc {
  display: grid;
  gap: 22px;
}

.policy-doc article {
  border-bottom: 1px solid var(--ds-border);
  padding-bottom: 20px;
}

.policy-doc article:last-child {
  border-bottom: 0;
  padding-bottom: 0;
}

.policy-doc h2 {
  margin: 0;
  color: var(--ds-heading);
  font-size: 28px;
}

.policy-doc p {
  margin: 10px 0 0;
  color: var(--ds-muted);
  line-height: 1.9;
}

@media (max-width: 900px) {
  .policy-layout {
    grid-template-columns: 1fr;
  }
}
</style>

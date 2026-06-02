<template>
  <AppAdminShell>
    <AppTopbar eyebrow="行业配置" title="行业场景配置" subtitle="配置六大行业、细分场景、默认任务、示例图和前台展示开关。">
      <NuxtLink class="nav-btn" to="/admin">配置中心</NuxtLink>
      <NuxtLink class="nav-btn" to="/admin/prompt-strategy">提示词策略</NuxtLink>
      <NuxtLink class="nav-btn" to="/admin/industry-analytics">行业数据</NuxtLink>
    </AppTopbar>

    <section class="scene-admin-grid">
      <article v-for="scene in scenes" :key="scene.code" class="scene-admin-card">
        <img :src="scene.heroImage" :alt="scene.label" />
        <div>
          <p class="panel-title">{{ scene.badge }}</p>
          <h2>{{ scene.label }}</h2>
          <p>{{ scene.description }}</p>
          <div class="setting-grid">
            <label><input checked type="checkbox" /> 前台展示</label>
            <label><input checked type="checkbox" /> 工作台启用</label>
            <label><input checked type="checkbox" /> 游客可体验</label>
            <label><input type="checkbox" /> 代理单独定价</label>
          </div>
          <div class="service-row">
            <span v-for="service in scene.services" :key="service">{{ service }}</span>
          </div>
        </div>
      </article>
    </section>
  </AppAdminShell>
</template>

<script setup lang="ts">
import { studioScenes } from '../../../utils/studioCatalog'

definePageMeta({ middleware: ['admin'] })

const scenes = studioScenes
</script>

<style scoped>
.admin-scene-shell {
  min-height: 100vh;
  padding: 28px;
  display: grid;
  gap: 16px;
  background: var(--ds-bg);
}

.scene-admin-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
}

.scene-admin-card {
  overflow: hidden;
  display: grid;
  grid-template-columns: minmax(220px, 0.44fr) minmax(0, 0.56fr);
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  background: var(--ds-surface);
  box-shadow: var(--ds-shadow);
}

.scene-admin-card img {
  width: 100%;
  height: 100%;
  min-height: 300px;
  object-fit: cover;
}

.scene-admin-card > div {
  padding: 22px;
}

.scene-admin-card h2 {
  margin: 10px 0 0;
  color: var(--ds-heading);
  font-size: clamp(26px, 2vw, 32px);
  line-height: 1.15;
}

.scene-admin-card p {
  color: var(--ds-muted);
  line-height: 1.65;
}

.setting-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 8px;
  margin: 18px 0;
}

.setting-grid label {
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  background: var(--ds-surface-2);
  padding: 9px 10px;
  color: var(--ds-text);
  font-weight: 760;
  line-height: 1.35;
}

.service-row {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.service-row span {
  border-radius: var(--ds-radius-control);
  background: var(--ds-accent-soft);
  color: var(--ds-accent);
  padding: 7px 9px;
  font-weight: 800;
}

.nav-btn {
  min-height: 38px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  padding: 0 14px;
  background: var(--ds-surface);
  color: var(--ds-text);
  text-decoration: none;
  font-weight: 760;
  display: inline-flex;
  align-items: center;
}

@media (max-width: 1200px) {
  .scene-admin-grid,
  .scene-admin-card {
    grid-template-columns: 1fr;
  }
}
</style>

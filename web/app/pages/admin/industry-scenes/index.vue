<template>
  <AppTopbar eyebrow="行业配置" title="行业场景配置" subtitle="配置六大行业、细分场景、默认任务、示例图和前台展示开关。">
      <NuxtLink class="nav-btn" to="/admin">配置中心</NuxtLink>
      <NuxtLink class="nav-btn" to="/admin/prompt-strategy">提示词策略</NuxtLink>
      <NuxtLink class="nav-btn" to="/admin/industry-analytics">行业数据</NuxtLink>
    </AppTopbar>

    <section class="scene-note">
      <Info :size="16" :stroke-width="2" aria-hidden="true" />
      <p>当前展示的是六大行业的内置场景目录（只读）。展示开关、定价和提示词需在对应配置页修改：前台展示与定价见<NuxtLink to="/admin/operations">运营设置</NuxtLink>，默认策略见<NuxtLink to="/admin/prompt-strategy">提示词策略</NuxtLink>。</p>
    </section>

    <section class="scene-admin-grid">
      <article v-for="scene in scenes" :key="scene.code" class="scene-admin-card">
        <img :src="scene.heroImage" :alt="scene.label" />
        <div>
          <p class="panel-title">{{ scene.badge }}</p>
          <h2>{{ scene.label }}</h2>
          <p>{{ scene.description }}</p>
          <div class="service-row">
            <span v-for="service in scene.services" :key="service">{{ service }}</span>
          </div>
          <NuxtLink class="scene-link" :to="`/admin/prompt-strategy?scene=${scene.code}`">
            调整该行业策略
            <ArrowRight :size="15" :stroke-width="2" />
          </NuxtLink>
        </div>
      </article>
    </section>
</template>

<script setup lang="ts">
import { ArrowRight, Info } from 'lucide-vue-next'
import { studioScenes } from '../../../utils/studioCatalog'

definePageMeta({ layout: 'admin', middleware: ['admin'], subtitle: '配置六大行业、细分场景、默认任务、示例图和前台展示开关。' })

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

.scene-note {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  background: var(--ds-surface-2);
  padding: 12px 14px;
  color: var(--ds-accent-strong);
}

.scene-note p {
  margin: 0;
  color: var(--ds-muted);
  font-size: 13px;
  line-height: 1.6;
}

.scene-note a {
  color: var(--ds-accent-strong);
  font-weight: 760;
  text-decoration: none;
}

.scene-note a:hover {
  text-decoration: underline;
}

.service-row {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin: 16px 0 0;
}

.service-row span {
  border-radius: var(--ds-radius-control);
  background: var(--ds-accent-soft);
  color: var(--ds-accent-strong);
  padding: 7px 9px;
  font-weight: 800;
}

.scene-link {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  margin-top: 16px;
  min-height: 36px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  padding: 0 14px;
  background: var(--ds-surface-2);
  color: var(--ds-heading);
  font-weight: 760;
  text-decoration: none;
  transition: background var(--ds-motion-fast) var(--ds-ease), border-color var(--ds-motion-fast) var(--ds-ease);
}

.scene-link:hover {
  background: var(--ds-surface);
  border-color: var(--ds-border-strong);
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

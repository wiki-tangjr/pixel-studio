<template>
  <div class="pixel-shell" :class="[`pixel-shell--${variant}`]">
    <PixelSidebar
      :brand-to="brandTo"
      :items="navItems"
      :logo="logo"
      :note="note"
      :subtitle="subtitle"
      :title="title"
    />
    <main class="pixel-shell__main">
      <slot />
    </main>
  </div>
</template>

<script setup lang="ts">
withDefaults(defineProps<{
  title?: string
  subtitle?: string
  logo?: string
  brandTo?: string
  variant?: 'user' | 'admin' | 'agent'
  navItems: Array<{ label: string; to: string; icon?: string; group?: string }>
  note?: { eyebrow: string; title: string; text: string } | null
}>(), {
  title: '像素工坊',
  subtitle: 'AI 视觉工作台',
  logo: '/brand/pixel-workshop-logo.svg',
  brandTo: '/',
  variant: 'user',
  note: null
})
</script>

<style scoped>
.pixel-shell {
  width: 100%;
  max-width: 100vw;
  min-height: 100vh;
  margin: 0;
  display: grid;
  grid-template-columns: 264px minmax(0, 1fr);
  gap: 0;
  padding: 0;
  background: var(--ds-bg);
  overflow-x: clip;
}

:global(body:has(.pixel-shell)) {
  background: var(--ds-bg);
}

.pixel-shell__main {
  min-width: 0;
  max-width: none;
  width: 100%;
  min-height: 100vh;
  display: grid;
  align-content: start;
  gap: 22px;
  padding: 28px 32px 40px;
  border-left: 1px solid var(--ds-border);
  background:
    linear-gradient(180deg, var(--ds-bg), var(--ds-bg-soft));
}

.pixel-shell--admin {
  background: var(--ds-bg);
}

.pixel-shell--agent {
  background: var(--ds-bg);
}

@media (max-width: 980px) {
  .pixel-shell {
    width: 100%;
    min-height: 100vh;
    grid-template-columns: 1fr;
    padding: 0;
  }

  .pixel-shell__main {
    max-width: none;
    gap: 14px;
    padding: 16px;
    border-left: 0;
  }
}
</style>

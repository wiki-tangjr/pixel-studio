<template>
  <button
    class="app-theme-toggle"
    type="button"
    :aria-label="theme === 'dark' ? '切换到浅色模式' : '切换到深色模式'"
    :title="theme === 'dark' ? '切换到浅色模式' : '切换到深色模式'"
    @click="toggleTheme"
  >
    <span class="app-theme-toggle__icon" aria-hidden="true">
      <Sun v-if="theme === 'dark'" :size="15" :stroke-width="2" />
      <Moon v-else :size="15" :stroke-width="2" />
    </span>
  </button>
</template>

<script setup lang="ts">
import { Moon, Sun } from 'lucide-vue-next'

const { theme, initTheme, toggleTheme } = useThemeMode()

onMounted(initTheme)
</script>

<style scoped>
.app-theme-toggle {
  position: fixed;
  right: max(16px, env(safe-area-inset-right));
  bottom: max(16px, env(safe-area-inset-bottom));
  z-index: 95;
  width: 36px;
  height: 36px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  border: 1px solid var(--ds-border-strong);
  border-radius: 10px;
  padding: 0;
  background: var(--ds-floating);
  color: var(--ds-text);
  box-shadow: var(--ds-shadow);
  backdrop-filter: blur(16px);
  cursor: pointer;
  transition:
    transform 160ms ease,
    border-color 160ms ease,
    background 160ms ease,
    box-shadow 160ms ease;
}

.app-theme-toggle:hover {
  transform: translateY(-1px);
  border-color: var(--ds-border-focus);
  box-shadow: var(--ds-shadow-lg);
}

.app-theme-toggle:focus-visible {
  outline: 3px solid var(--ds-focus-ring);
  outline-offset: 3px;
}

.app-theme-toggle__icon {
  width: 22px;
  height: 22px;
  display: grid;
  place-items: center;
  border-radius: 7px;
  background: transparent;
  color: var(--ds-accent);
}
</style>

<template>
  <div class="empty-studio-state">
    <PackageOpen :size="34" aria-hidden="true" />
    <strong>{{ title }}</strong>
    <p>{{ text }}</p>
    <button v-if="actionLabel" class="empty-studio-state__action" type="button" @click="$emit('action')">
      {{ actionLabel }}
    </button>
  </div>
</template>

<script setup lang="ts">
import { PackageOpen } from 'lucide-vue-next'

defineProps<{
  title: string
  text: string
  actionLabel?: string
}>()

defineEmits<{
  action: []
}>()
</script>

<style scoped>
.empty-studio-state {
  display: grid;
  place-items: center;
  gap: 8px;
  min-height: 220px;
  padding: 28px;
  color: var(--ds-muted);
  text-align: center;
}

.empty-studio-state strong {
  color: var(--ds-heading);
}

.empty-studio-state p {
  max-width: 360px;
  margin: 0;
  line-height: 1.65;
}

.empty-studio-state__action {
  min-height: 34px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  padding: 0 14px;
  background: var(--ds-surface);
  color: var(--ds-heading);
  font-weight: 760;
  cursor: pointer;
  transition: background var(--ds-motion-fast) var(--ds-ease), border-color var(--ds-motion-fast) var(--ds-ease);
}

.empty-studio-state__action:hover,
.empty-studio-state__action:focus-visible {
  border-color: var(--ds-border-strong);
  background: var(--ds-surface-2);
  outline: 0;
}
</style>

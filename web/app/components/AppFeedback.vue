<template>
  <Teleport to="body">
    <TransitionGroup class="app-toast-stack" name="app-toast-motion" tag="div" aria-live="polite">
      <article v-for="toast in toasts" :key="toast.id" class="app-toast" :class="`app-toast--${toast.type}`">
        <span class="app-toast__icon" aria-hidden="true">
          <component :is="toastIcon(toast.type)" :size="18" :stroke-width="2" />
        </span>
        <div>
          <strong>{{ toast.title }}</strong>
          <p v-if="toast.message">{{ toast.message }}</p>
        </div>
        <button class="app-toast__close" type="button" aria-label="关闭提示" title="关闭提示" @click="removeToast(toast.id)">
          <X :size="16" :stroke-width="2" />
        </button>
      </article>
    </TransitionGroup>

    <div v-if="confirmState.open" class="app-confirm" role="dialog" aria-modal="true" @click.self="resolveConfirm(false)">
      <article class="app-confirm__panel">
        <span class="app-confirm__icon" :class="{ danger: confirmState.tone === 'danger' }" aria-hidden="true">
          <component :is="confirmState.tone === 'danger' ? ShieldAlert : CircleHelp" :size="22" :stroke-width="2" />
        </span>
        <div class="app-confirm__copy">
          <p class="px-eyebrow">CONFIRM</p>
          <h2>{{ confirmState.title }}</h2>
          <p>{{ confirmState.message }}</p>
        </div>
        <div class="app-confirm__actions">
          <button class="px-btn-ghost" type="button" @click="resolveConfirm(false)">
            {{ confirmState.cancelText }}
          </button>
          <button
            class="px-btn"
            :class="{ 'app-confirm__danger': confirmState.tone === 'danger' }"
            type="button"
            @click="resolveConfirm(true)"
          >
            {{ confirmState.confirmText }}
          </button>
        </div>
      </article>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { AlertTriangle, CheckCircle2, CircleHelp, Info, ShieldAlert, X, XCircle } from 'lucide-vue-next'

const { toasts, confirmState, removeToast, resolveConfirm } = useAppFeedback()

function toastIcon(type: 'success' | 'error' | 'info' | 'warning') {
  const icons = {
    success: CheckCircle2,
    error: XCircle,
    info: Info,
    warning: AlertTriangle
  }

  return icons[type] || Info
}
</script>

<style scoped>
.app-toast-stack {
  position: fixed;
  right: max(18px, env(safe-area-inset-right));
  top: max(18px, env(safe-area-inset-top));
  z-index: 90;
  display: grid;
  gap: 10px;
  width: min(360px, calc(100vw - 28px));
  pointer-events: none;
}

.app-toast {
  position: relative;
  pointer-events: auto;
  display: grid;
  grid-template-columns: 34px minmax(0, 1fr) auto;
  gap: 12px;
  align-items: start;
  border: 1px solid var(--ds-border);
  border-radius: 14px;
  padding: 12px;
  background: var(--ds-floating);
  color: var(--ds-text);
  box-shadow: var(--ds-shadow-lg);
  backdrop-filter: blur(16px);
}

.app-toast__icon {
  width: 34px;
  height: 34px;
  display: inline-grid;
  place-items: center;
  border: 1px solid var(--ds-border);
  border-radius: 10px;
  background: var(--ds-surface-2);
  color: var(--ds-info);
}

.app-toast strong {
  display: block;
  font-size: 14px;
}

.app-toast p {
  margin: 4px 0 0;
  color: var(--ds-muted);
  font-size: 13px;
  line-height: 1.55;
}

.app-toast__close {
  width: 34px;
  height: 34px;
  display: inline-grid;
  place-items: center;
  border: 0;
  border-radius: 10px;
  background: var(--ds-surface-2);
  color: var(--ds-text);
  cursor: pointer;
}

.app-toast--success {
  border-left: 4px solid var(--ds-success);
}

.app-toast--success .app-toast__icon {
  color: var(--ds-success);
  background: var(--ds-success-soft);
}

.app-toast--error {
  border-left: 4px solid var(--ds-danger);
}

.app-toast--error .app-toast__icon {
  color: var(--ds-danger);
  background: var(--ds-danger-soft);
}

.app-toast--warning {
  border-left: 4px solid var(--ds-warning);
}

.app-toast--warning .app-toast__icon {
  color: var(--ds-warning);
  background: var(--ds-warning-soft);
}

.app-toast--info {
  border-left: 4px solid var(--ds-info);
}

.app-toast--info .app-toast__icon {
  color: var(--ds-info);
  background: var(--ds-info-soft);
}

.app-toast-motion-enter-active,
.app-toast-motion-leave-active {
  transition:
    opacity var(--ds-motion) ease,
    transform var(--ds-motion) ease;
}

.app-toast-motion-enter-from,
.app-toast-motion-leave-to {
  opacity: 0;
  transform: translateY(-8px);
}

.app-confirm {
  position: fixed;
  inset: 0;
  z-index: 80;
  display: grid;
  place-items: center;
  padding: 20px;
  background: var(--ds-overlay);
  backdrop-filter: blur(10px);
}

.app-confirm__panel {
  width: min(460px, 100%);
  display: grid;
  grid-template-columns: 42px minmax(0, 1fr);
  gap: 14px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-xl);
  padding: 24px;
  background: var(--ds-surface);
  box-shadow: var(--ds-shadow-xl);
}

.app-confirm__icon {
  width: 42px;
  height: 42px;
  display: inline-grid;
  place-items: center;
  border: 1px solid var(--ds-border);
  border-radius: 12px;
  background: var(--ds-info-soft);
  color: var(--ds-info);
}

.app-confirm__icon.danger {
  background: var(--ds-danger-soft);
  color: var(--ds-danger);
}

.app-confirm__panel h2 {
  margin: 0;
  color: var(--ds-text);
  font-size: 28px;
  line-height: 1.1;
}

.app-confirm__copy > p:not(.px-eyebrow) {
  margin: 12px 0 0;
  color: var(--ds-muted);
  line-height: 1.7;
}

.app-confirm__actions {
  grid-column: 1 / -1;
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  margin-top: 22px;
}

.app-confirm__danger {
  background: var(--ds-danger) !important;
  color: #fff !important;
}

@media (max-width: 620px) {
  .app-toast-stack {
    left: 14px;
    right: 14px;
    width: auto;
  }

  .app-confirm__actions {
    display: grid;
  }
}
</style>

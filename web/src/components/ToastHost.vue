<script setup lang="ts">
import { useToast } from "@/composables/useToast";
import { useI18n } from "@/i18n/useI18n";

const { t } = useI18n();
const { toasts, dismiss } = useToast();
</script>

<template>
  <div
    class="fleet-toasts"
    :aria-label="t('toast.region')"
    aria-live="polite"
    aria-relevant="additions text"
  >
    <div
      v-for="item in toasts"
      :key="item.id"
      class="fleet-toast"
      :data-kind="item.kind"
      role="status"
      :aria-live="item.kind === 'error' ? 'assertive' : 'polite'"
    >
      <p class="fleet-toast-msg">
        {{ item.message }}
      </p>
      <button
        type="button"
        class="fleet-toast-dismiss"
        :aria-label="t('toast.dismiss')"
        @click="dismiss(item.id)"
      >
        ×
      </button>
    </div>
  </div>
</template>

<style scoped>
.fleet-toasts {
  position: fixed;
  z-index: 12000;
  right: 16px;
  bottom: calc(var(--fleet-statusbar-h, 32px) + 16px);
  display: flex;
  flex-direction: column-reverse;
  gap: 8px;
  width: min(380px, calc(100vw - 24px));
  pointer-events: none;
}

.fleet-toast {
  pointer-events: auto;
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 10px 12px;
  border-radius: var(--fleet-radius, 8px);
  border: 1px solid var(--fleet-border);
  background: var(--fleet-surface);
  box-shadow: var(--fleet-shadow);
  color: var(--fleet-foreground);
  animation: fleet-toast-in 160ms ease-out;
}

.fleet-toast[data-kind="ok"] {
  border-color: color-mix(in srgb, var(--fleet-status-ok) 45%, var(--fleet-border));
}

.fleet-toast[data-kind="error"] {
  border-color: color-mix(in srgb, var(--fleet-status-bad) 50%, var(--fleet-border));
}

.fleet-toast[data-kind="warn"] {
  border-color: color-mix(in srgb, var(--fleet-status-warn) 50%, var(--fleet-border));
}

.fleet-toast[data-kind="info"] {
  border-color: color-mix(in srgb, var(--fleet-accent) 35%, var(--fleet-border));
}

.fleet-toast-msg {
  margin: 0;
  flex: 1;
  font-size: 13px;
  line-height: 1.4;
  white-space: pre-wrap;
  word-break: break-word;
}

.fleet-toast[data-kind="ok"] .fleet-toast-msg {
  color: var(--fleet-primary-text);
}

.fleet-toast[data-kind="error"] .fleet-toast-msg {
  color: var(--fleet-destructive-text);
}

.fleet-toast[data-kind="warn"] .fleet-toast-msg {
  color: var(--fleet-status-warn);
}

.fleet-toast-dismiss {
  flex-shrink: 0;
  margin: -2px -4px 0 0;
  border: 0;
  background: transparent;
  color: var(--fleet-fg-muted);
  font-size: 18px;
  line-height: 1;
  cursor: pointer;
  padding: 2px 6px;
  border-radius: 4px;
}

.fleet-toast-dismiss:hover {
  color: var(--fleet-foreground);
  background: var(--fleet-surface-2);
}

@keyframes fleet-toast-in {
  from {
    opacity: 0;
    transform: translateY(8px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

@media (max-width: 640px) {
  .fleet-toasts {
    left: 12px;
    right: 12px;
    width: auto;
    bottom: calc(var(--fleet-statusbar-h, 32px) + 12px);
  }
}
</style>

import { readonly, ref } from "vue";

export type ToastKind = "ok" | "error" | "info" | "warn";

export type ToastItem = {
  id: number;
  kind: ToastKind;
  message: string;
  createdAt: number;
};

type ToastOptions = {
  kind?: ToastKind;
  /** Autodismiss delay in ms; 0 = sticky until dismissed. */
  duration?: number;
};

const toasts = ref<ToastItem[]>([]);
const timers = new Map<number, ReturnType<typeof setTimeout>>();
let seq = 0;

const DEFAULT_DURATION: Record<ToastKind, number> = {
  ok: 4000,
  info: 4000,
  warn: 6000,
  error: 8000,
};

const MAX_TOASTS = 5;

function clearTimer(id: number) {
  const t = timers.get(id);
  if (t) {
    clearTimeout(t);
    timers.delete(id);
  }
}

function dismiss(id: number) {
  clearTimer(id);
  toasts.value = toasts.value.filter((item) => item.id !== id);
}

function push(message: string, opts: ToastOptions = {}): number {
  const text = message.trim();
  if (!text) return -1;

  const kind = opts.kind ?? "info";
  const duration = opts.duration ?? DEFAULT_DURATION[kind];
  const id = ++seq;
  const item: ToastItem = {
    id,
    kind,
    message: text,
    createdAt: Date.now(),
  };

  toasts.value = [...toasts.value, item].slice(-MAX_TOASTS);

  if (duration > 0) {
    timers.set(
      id,
      setTimeout(() => {
        dismiss(id);
      }, duration),
    );
  }

  return id;
}

function clear() {
  for (const id of [...timers.keys()]) clearTimer(id);
  toasts.value = [];
}

export function useToast() {
  return {
    toasts: readonly(toasts),
    push,
    dismiss,
    clear,
    ok: (message: string, duration?: number) => push(message, { kind: "ok", duration }),
    error: (message: string, duration?: number) => push(message, { kind: "error", duration }),
    info: (message: string, duration?: number) => push(message, { kind: "info", duration }),
    warn: (message: string, duration?: number) => push(message, { kind: "warn", duration }),
  };
}

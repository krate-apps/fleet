<script setup lang="ts">
import { onMounted, onUnmounted, ref, watch } from "vue";
import {
  controlDownloadQueue,
  fetchDownloadQueues,
  type NativeQueueItem,
} from "@/api/client";
import type { QueueControlAction } from "@/extensions/downloadQueues";
import { useI18n } from "@/i18n/useI18n";

const props = withDefaults(
  defineProps<{
    family: "nzb" | "hoster";
    actions?: QueueControlAction[];
    autoPoll?: boolean;
  }>(),
  {
    actions: () => ["pause", "resume", "remove"],
    autoPoll: true,
  },
);

const emit = defineEmits<{
  notice: [msg: string, kind: "ok" | "error"];
  loaded: [count: number];
}>();

const { t } = useI18n();
const busy = ref(false);
const items = ref<NativeQueueItem[]>([]);
const error = ref("");
let pollTimer: ReturnType<typeof setInterval> | undefined;

function formatBytes(n: number): string {
  if (!Number.isFinite(n) || n < 0) return "—";
  const u = ["B", "KiB", "MiB", "GiB", "TiB"];
  let v = n;
  let i = 0;
  while (v >= 1024 && i < u.length - 1) {
    v /= 1024;
    i++;
  }
  return `${v < 10 && i > 0 ? v.toFixed(1) : Math.round(v)} ${u[i]}`;
}

function formatEta(sec: number): string {
  if (!sec || sec <= 0) return "—";
  const h = Math.floor(sec / 3600);
  const m = Math.floor((sec % 3600) / 60);
  const s = Math.floor(sec % 60);
  if (h > 0) return `${h}h ${m}m`;
  if (m > 0) return `${m}m ${s}s`;
  return `${s}s`;
}

function progress(it: NativeQueueItem): number {
  if (Number.isFinite(it.progress) && it.progress > 0) {
    return Math.min(100, Math.round(it.progress));
  }
  if (!it.size) return 0;
  return Math.min(100, Math.round((100 * it.downloaded) / it.size));
}

function actionLabel(action: QueueControlAction): string {
  switch (action) {
    case "pause":
      return t("files.queue.pause");
    case "resume":
      return t("files.queue.resume");
    case "remove":
      return t("files.queue.remove");
    default:
      return action;
  }
}

async function refresh() {
  busy.value = true;
  error.value = "";
  try {
    const res = await fetchDownloadQueues(props.family);
    items.value = res.items ?? [];
    emit("loaded", items.value.length);
    if (res.problems?.length) {
      error.value = res.problems.slice(0, 2).join(" · ");
    }
  } catch (e) {
    error.value = e instanceof Error ? e.message : String(e);
    items.value = [];
    emit("loaded", 0);
  } finally {
    busy.value = false;
  }
}

async function onAction(action: QueueControlAction, it: NativeQueueItem) {
  if (!it.clientId) {
    emit("notice", "missing clientId", "error");
    return;
  }
  busy.value = true;
  try {
    await controlDownloadQueue({
      clientId: it.clientId,
      action,
      ids: [it.id],
    });
    emit("notice", t("files.queue.controlOk", { action }), "ok");
    await refresh();
  } catch (e) {
    emit("notice", e instanceof Error ? e.message : String(e), "error");
  } finally {
    busy.value = false;
  }
}

function startPoll() {
  stopPoll();
  if (!props.autoPoll) return;
  pollTimer = setInterval(() => {
    void refresh();
  }, 5000);
}

function stopPoll() {
  if (pollTimer) clearInterval(pollTimer);
  pollTimer = undefined;
}

onMounted(() => {
  void refresh();
  startPoll();
});

onUnmounted(stopPoll);

watch(
  () => props.family,
  () => {
    void refresh();
    startPoll();
  },
);

defineExpose({ refresh });
</script>

<template>
  <div class="fleet-native-queue">
    <div class="fleet-native-queue-toolbar">
      <button
        type="button"
        class="fleet-btn"
        :disabled="busy"
        @click="refresh"
      >
        {{ t("files.refresh") }}
      </button>
    </div>
    <p
      v-if="error"
      class="fleet-banner"
      data-kind="error"
    >
      {{ error }}
    </p>
    <p
      v-else-if="!items.length"
      class="fleet-ext-note"
    >
      {{ t("files.queue.empty") }}
    </p>
    <table
      v-else
      class="fleet-native-queue-table"
    >
      <thead>
        <tr>
          <th>{{ t("files.queue.colName") }}</th>
          <th>{{ t("files.queue.colStatus") }}</th>
          <th>{{ t("files.queue.colProgress") }}</th>
          <th>{{ t("files.queue.colSpeed") }}</th>
          <th>{{ t("files.queue.colEta") }}</th>
          <th>{{ t("files.queue.colActions") }}</th>
        </tr>
      </thead>
      <tbody>
        <tr
          v-for="it in items"
          :key="`${it.clientId}:${it.id}`"
        >
          <td>
            <strong>{{ it.name }}</strong>
            <span
              v-if="it.clientKind"
              class="fleet-muted"
            > · {{ it.clientKind }}</span>
          </td>
          <td>{{ it.status || "—" }}</td>
          <td>{{ progress(it) }}% · {{ formatBytes(it.downloaded) }} / {{ formatBytes(it.size) }}</td>
          <td>{{ formatBytes(it.speed) }}/s</td>
          <td>{{ formatEta(it.eta) }}</td>
          <td class="fleet-native-queue-actions">
            <button
              v-for="action in actions"
              :key="action"
              type="button"
              class="fleet-btn"
              :disabled="busy"
              @click="onAction(action, it)"
            >
              {{ actionLabel(action) }}
            </button>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<style scoped>
.fleet-native-queue-toolbar {
  display: flex;
  gap: 0.5rem;
  margin-bottom: 0.75rem;
}

.fleet-native-queue-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 0.85rem;
}

.fleet-native-queue-table th,
.fleet-native-queue-table td {
  text-align: left;
  padding: 0.4rem 0.5rem;
  border-bottom: 1px solid color-mix(in srgb, var(--fleet-fg-muted) 25%, transparent);
  vertical-align: top;
}

.fleet-native-queue-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.25rem;
}
</style>

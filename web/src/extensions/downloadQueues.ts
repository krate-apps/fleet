import type { MessageKey } from "@/i18n/messages";
import type { GatewayClient, GatewayFamily } from "@/api/client";

/** First-party download-queue providers shown as Files tabs (native clients). */
export type QueueControlAction = "pause" | "resume" | "remove" | "abort" | "restart" | "delete" | "stop" | "force";

export type QueueFamily = "hoster" | "nzb";

export type NativeQueueTab = {
  id: QueueFamily;
  labelKey: MessageKey;
  family: QueueFamily;
  actions: QueueControlAction[];
};

export const NATIVE_QUEUE_TABS: NativeQueueTab[] = [
  {
    id: "nzb",
    labelKey: "files.tab.nzb",
    family: "nzb",
    actions: ["pause", "resume", "remove"],
  },
  {
    id: "hoster",
    labelKey: "files.tab.hosters",
    family: "hoster",
    actions: ["pause", "resume", "remove"],
  },
];

export function familyOfGateway(c: GatewayClient): GatewayFamily | "" {
  if (c.family) return c.family;
  switch (c.kind) {
    case "nzbget":
    case "sabnzbd":
      return "nzb";
    case "jdownloader":
    case "pyload":
      return "hoster";
    case "rtorrent":
    case "deluge":
    case "transmission":
    case "qbittorrent":
      return "torrent";
    default:
      return "";
  }
}

export function nativeQueueTabsForClients(clients: GatewayClient[]): NativeQueueTab[] {
  const families = new Set<QueueFamily>();
  for (const c of clients) {
    if (!c.enabled) continue;
    const f = familyOfGateway(c);
    if (f === "nzb" || f === "hoster") families.add(f);
  }
  return NATIVE_QUEUE_TABS.filter((t) => families.has(t.family));
}

export function countEnabledGatewaysByFamily(
  clients: GatewayClient[],
  family: QueueFamily,
): number {
  return clients.filter((c) => c.enabled && familyOfGateway(c) === family).length;
}

export const FILES_TAB_FOLDERS = "folders";

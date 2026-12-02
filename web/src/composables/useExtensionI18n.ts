import { watch } from "vue";
import type { ExtensionLocalePacks, ExtensionRecord } from "@/extensions/types";
import { useI18n } from "@/i18n/useI18n";

const packsByExt = new Map<string, ExtensionLocalePacks>();

export function registerExtensionI18n(extensions: ExtensionRecord[]) {
  packsByExt.clear();
  for (const ext of extensions) {
    if (ext.i18n && Object.keys(ext.i18n).length) {
      packsByExt.set(ext.id, ext.i18n);
    }
  }
}

/** locale → en → raw key (debug). Supports `{name}` placeholders. */
export function resolveExtensionMessage(
  packs: ExtensionLocalePacks | undefined,
  locale: string,
  key: string | undefined | null,
  vars?: Record<string, string | number>,
): string {
  const k = (key ?? "").trim();
  if (!k) return "";
  let out = packs?.[locale]?.[k] ?? packs?.en?.[k] ?? k;
  if (vars) {
    for (const [name, value] of Object.entries(vars)) {
      out = out.replaceAll(`{${name}}`, String(value));
    }
  }
  return out;
}

export function useExtensionI18n() {
  const { locale } = useI18n();

  function tExt(
    extensionId: string,
    key: string | undefined | null,
    vars?: Record<string, string | number>,
  ): string {
    return resolveExtensionMessage(packsByExt.get(extensionId), locale.value, key, vars);
  }

  function syncFrom(list: ExtensionRecord[]) {
    registerExtensionI18n(list);
  }

  return { tExt, syncFrom, registerExtensionI18n };
}

/** Keep packs in sync when the extension list changes. */
export function watchExtensionI18n(getList: () => ExtensionRecord[]) {
  watch(
    getList,
    (list) => {
      registerExtensionI18n(list ?? []);
    },
    { immediate: true, deep: false },
  );
}

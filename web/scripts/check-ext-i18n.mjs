/** Smoke: extension message resolve locale → en → key. */
function resolveExtensionMessage(packs, locale, key, vars) {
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

const packs = {
  en: { "vue.traffic.hint": "Hint EN", "pages.a.title": "A" },
  fr: { "vue.traffic.hint": "Astuce FR", "pages.a.title": "A FR" },
};

const cases = [
  [resolveExtensionMessage(packs, "fr", "vue.traffic.hint"), "Astuce FR"],
  [resolveExtensionMessage(packs, "de", "vue.traffic.hint"), "Hint EN"],
  [resolveExtensionMessage(packs, "fr", "missing.key"), "missing.key"],
  [resolveExtensionMessage(packs, "fr", "vue.traffic.hint", { n: 2 }), "Astuce FR"],
  [resolveExtensionMessage({ en: { "x": "Hi {n}" } }, "fr", "x", { n: 3 }), "Hi 3"],
];

let failed = 0;
for (const [got, want] of cases) {
  if (got !== want) {
    console.error(`fail: got=${JSON.stringify(got)} want=${JSON.stringify(want)}`);
    failed++;
  }
}
if (failed) process.exit(1);
console.log("check-ext-i18n: ok");

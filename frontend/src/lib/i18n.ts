import { createI18n } from "vue-i18n";
import { watch } from "vue";
import { messages as appMessages } from "./messages";
import { landingMessages } from "./landingMessages";
const messages = { ...appMessages, ...landingMessages };
export type Locale = "pt-BR" | "en";
const keys = Object.keys(messages);
const index = new Map(keys.map((key, i) => [key, `m${i}`]));
let initial: Locale = "pt-BR";
try {
  if (localStorage.getItem("pollfy:locale") === "en") initial = "en";
} catch {}
export const i18n = createI18n({
  legacy: false,
  locale: initial,
  fallbackLocale: "pt-BR",
  messages: {
    "pt-BR": Object.fromEntries(keys.map((key, i) => [`m${i}`, key])),
    en: Object.fromEntries(keys.map((key, i) => [`m${i}`, messages[key]!])),
  },
});
// Source phrases are stable keys; user-written content never goes through this function.
export function tr(
  source: string,
  params: Record<string, string | number> = {},
  plural?: number,
): string {
  const key = index.get(source);
  if (!key) return source;
  return plural === undefined
    ? i18n.global.t(key, params)
    : i18n.global.t(key, params, plural);
}
export const numberLabel = (value: number) =>
  new Intl.NumberFormat(i18n.global.locale.value).format(value);
export const percentLabel = (value: number) =>
  new Intl.NumberFormat(i18n.global.locale.value, {
    style: "percent",
    maximumFractionDigits: 0,
  }).format(value);
export const voteCount = (n: number) =>
  tr("{n} voto | {n} votos", { n: numberLabel(n) }, n === 1 ? 1 : 2);
watch(
  i18n.global.locale,
  (locale) => {
    document.documentElement.lang = locale;
    try {
      localStorage.setItem("pollfy:locale", locale);
    } catch {}
  },
  { immediate: true },
);

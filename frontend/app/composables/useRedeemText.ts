import en from "~/lang/redeem/en";
import { matchLanguage, REDEEM_LANGUAGES, type RedeemLanguage } from "~/lang/redeem/languages";

export type RedeemTextKey = keyof typeof en;

// Each language is its own file, fetched only when someone reads the pages in it.
// English is always there and the list isn't a language, so neither is fetched.
const files = import.meta.glob<{ default: Record<RedeemTextKey, string> }>(["../lang/redeem/*.ts", "!../lang/redeem/en.ts", "!../lang/redeem/languages.ts"]);

const STORAGE_KEY = "campfire-tools-redeem-language";

// pickLanguage is the language someone chose before on this device, or else the first of their browser that the pages
// have, or English.
function pickLanguage(): RedeemLanguage {
  try {
    const saved = localStorage.getItem(STORAGE_KEY);
    if (saved && saved in REDEEM_LANGUAGES) return saved as RedeemLanguage;
  } catch {
    // Storage is blocked; the browser decides.
  }
  for (const tag of navigator.languages ?? [navigator.language]) {
    const match = matchLanguage(tag);
    if (match) return match;
  }
  return "en";
}

// useRedeemText translates the pages behind the QR codes of rewards. t fills in the {placeholders}; until the texts
// of a language are loaded, and for any text they miss, it is English.
export function useRedeemText() {
  const language = useState<RedeemLanguage>("redeem-language", () => (import.meta.client ? pickLanguage() : "en"));
  const texts = useState<Record<RedeemTextKey, string>>("redeem-texts", () => en);

  async function load(code: RedeemLanguage) {
    if (code === "en") {
      texts.value = en;
      return;
    }
    const file = files[`../lang/redeem/${code}.ts`];
    if (!file) return;
    try {
      const loaded = (await file()).default;
      // Someone may have picked another language while this one loaded.
      if (language.value === code) texts.value = loaded;
    } catch (error) {
      console.error(`Couldn't load the language ${code}`, error);
    }
  }

  function setLanguage(code: RedeemLanguage) {
    language.value = code;
    try {
      localStorage.setItem(STORAGE_KEY, code);
    } catch {
      // Storage is blocked; the choice lasts until the page closes.
    }
  }

  watch(language, load, { immediate: true });

  function t(key: RedeemTextKey, params: Record<string, string | number> = {}): string {
    const text = texts.value[key] ?? en[key];
    return text.replace(/\{(\w+)}/g, (match, name: string) => (name in params ? String(params[name]) : match));
  }

  // Dates and times are written the way the language does, in the time zone of the device, with seconds: codes expire
  // to the second.
  function formatDateTime(iso: string): string {
    return new Intl.DateTimeFormat(language.value, { dateStyle: "medium", timeStyle: "medium" }).format(new Date(iso));
  }

  const rtl = computed(() => "rtl" in REDEEM_LANGUAGES[language.value]);
  useHead({ htmlAttrs: { lang: language, dir: computed(() => (rtl.value ? "rtl" : "ltr")) } });

  const languageItems = (Object.entries(REDEEM_LANGUAGES) as [RedeemLanguage, { label: string }][])
    .map(([value, { label }]) => ({ label, value }))
    .sort((a, b) => a.label.localeCompare(b.label));

  return { t, language, setLanguage, languageItems, formatDateTime };
}

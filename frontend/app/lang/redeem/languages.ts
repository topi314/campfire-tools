// The languages of the pages behind the QR codes of rewards, the same as the ones of Wrapped. The menu shows each in
// its own name, so people find theirs. rtl languages are written right to left. The texts are in the files next to
// this one; frontend/redeem_languages_test.go checks that every language here has one.
export const REDEEM_LANGUAGES = {
  "ar": { label: "العربية", rtl: true },
  "bn": { label: "বাংলা" },
  "cs": { label: "Čeština" },
  "da": { label: "Dansk" },
  "de": { label: "Deutsch" },
  "el": { label: "Ελληνικά" },
  "en": { label: "English" },
  "es": { label: "Español (España)" },
  "es-419": { label: "Español (Latinoamérica)" },
  "fil": { label: "Filipino" },
  "fi": { label: "Suomi" },
  "fr": { label: "Français" },
  "he": { label: "עברית", rtl: true },
  "hi": { label: "हिन्दी" },
  "hu": { label: "Magyar" },
  "id": { label: "Bahasa Indonesia" },
  "it": { label: "Italiano" },
  "ja": { label: "日本語" },
  "ko": { label: "한국어" },
  "ms": { label: "Bahasa Melayu" },
  "nb": { label: "Norsk" },
  "nl": { label: "Nederlands" },
  "pl": { label: "Polski" },
  "pt-BR": { label: "Português (Brasil)" },
  "ro": { label: "Română" },
  "ru": { label: "Русский" },
  "sv": { label: "Svenska" },
  "th": { label: "ไทย" },
  "tr": { label: "Türkçe" },
  "uk": { label: "Українська" },
  "vi": { label: "Tiếng Việt" },
  "zh-Hans": { label: "简体中文" },
  "zh-Hant": { label: "繁體中文" },
} as const satisfies Record<string, { label: string; rtl?: boolean }>;

export type RedeemLanguage = keyof typeof REDEEM_LANGUAGES;

// matchLanguage is the language of the pages for a language of the browser, like de-AT, or null when there is none.
export function matchLanguage(tag: string): RedeemLanguage | null {
  const lower = tag.toLowerCase();
  const exact = (Object.keys(REDEEM_LANGUAGES) as RedeemLanguage[]).find((code) => code.toLowerCase() === lower);
  if (exact) return exact;

  const [base, ...rest] = lower.split("-");
  switch (base) {
    case "zh":
      // Taiwan, Hong Kong and Macao write traditional characters, also when the browser only says zh-TW.
      return rest.some((part) => ["hant", "tw", "hk", "mo"].includes(part)) ? "zh-Hant" : "zh-Hans";
    case "es":
      // Spain is es-ES; every other Spanish, like es-MX or es-AR, reads the Latin American texts.
      return rest.length === 0 || rest.includes("es") ? "es" : "es-419";
    case "pt":
      return "pt-BR";
    case "no":
    case "nn":
      return "nb";
    case "tl":
      return "fil";
    case "iw":
      return "he";
    case "in":
      return "id";
  }
  return base && base in REDEEM_LANGUAGES ? (base as RedeemLanguage) : null;
}

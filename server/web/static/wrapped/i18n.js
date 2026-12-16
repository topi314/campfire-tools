// The languages of the slides. The texts are in lang/, the editor itself is only in English.

import en from "./lang/en.js";

// letters is set for languages that need letters some of our fonts don't have, see FONTS in themes.js. system are the
// fonts of the device for scripts that none of our fonts have. tall scripts need more room between the lines.
// joined languages have no space between a number and its word.
export const LANGUAGES = {
    "ar": {label: "Arabic", tall: true, system: "\"Segoe UI\", \"Geeza Pro\", \"Noto Sans Arabic\", \"Noto Naskh Arabic\""},
    "bn": {label: "Bengali", tall: true, system: "\"Nirmala UI\", \"Kohinoor Bangla\", \"Noto Sans Bengali\""},
    "zh-Hans": {label: "Chinese (Simplified)", joined: true, system: "\"PingFang SC\", \"Microsoft YaHei\", \"Noto Sans SC\", \"Noto Sans CJK SC\""},
    "zh-Hant": {label: "Chinese (Traditional)", joined: true, system: "\"PingFang TC\", \"Microsoft JhengHei\", \"Noto Sans TC\", \"Noto Sans CJK TC\""},
    "cs": {label: "Czech", letters: "pl"},
    "da": {label: "Danish", letters: "da"},
    "nl": {label: "Dutch"},
    "en": {label: "English"},
    "fil": {label: "Filipino"},
    "fi": {label: "Finnish"},
    "fr": {label: "French"},
    "de": {label: "German"},
    "el": {label: "Greek", system: "\"Segoe UI\", \"Helvetica Neue\", \"Roboto\", \"Noto Sans\""},
    "he": {label: "Hebrew", system: "\"Segoe UI\", \"Arial Hebrew\", \"Noto Sans Hebrew\""},
    "hi": {label: "Hindi", tall: true, system: "\"Nirmala UI\", \"Kohinoor Devanagari\", \"Noto Sans Devanagari\""},
    "hu": {label: "Hungarian", letters: "pl"},
    "id": {label: "Indonesian"},
    "it": {label: "Italian"},
    "ja": {label: "Japanese", joined: true, system: "\"Hiragino Sans\", \"Yu Gothic UI\", Meiryo, \"Noto Sans JP\", \"Noto Sans CJK JP\""},
    "ko": {label: "Korean", joined: true, system: "\"Apple SD Gothic Neo\", \"Malgun Gothic\", \"Noto Sans KR\", \"Noto Sans CJK KR\""},
    "ms": {label: "Malay"},
    "nb": {label: "Norwegian", letters: "da"},
    "pl": {label: "Polish", letters: "pl"},
    "pt-BR": {label: "Portuguese (Brazil)"},
    "ro": {label: "Romanian", letters: "ro"},
    "ru": {label: "Russian", letters: "ru"},
    "es-419": {label: "Spanish (Latin America)"},
    "es": {label: "Spanish (Spain)"},
    "sv": {label: "Swedish"},
    "th": {label: "Thai", tall: true, system: "\"Leelawadee UI\", Thonburi, \"Noto Sans Thai\""},
    "tr": {label: "Turkish", letters: "tr"},
    "uk": {label: "Ukrainian", letters: "ru"},
    "vi": {label: "Vietnamese", letters: "vi", tall: true},
};

// Digits are always the western ones, because the designs count them up.
const LOCALES = {en: "en-US", ar: "ar-u-ca-gregory-nu-latn", bn: "bn-u-nu-latn", hi: "hi-IN-u-nu-latn", th: "th-u-ca-gregory-nu-latn"};

const loaded = new Map([["en", en]]);
let current = "en";
let texts = en;
let rules;
let numbers;
let separators;

const locale = () => LOCALES[current] || current;

// setLanguage picks the language everything is drawn in. Until loadLanguage has fetched it, the texts stay English.
export function setLanguage(code) {
    current = loaded.has(code) ? code : "en";
    texts = loaded.get(current);
    rules = new Intl.PluralRules(locale());
    numbers = new Intl.NumberFormat(locale());
    const part = (type) => plainSpaces(numbers.formatToParts(1234567.5).find((p) => p.type === type)?.value ?? "");
    separators = {group: part("group"), decimal: part("decimal")};
}

// loadLanguage fetches the texts of a language. It resolves to true for the call that fetched them, so the caller can
// build the slides again.
export async function loadLanguage(code) {
    if (!LANGUAGES[code] || loaded.has(code)) {
        return false;
    }
    try {
        const {default: fetched} = await import(`./lang/${code}.js`);
        const isNew = !loaded.has(code);
        loaded.set(code, fetched);
        return isNew;
    } catch (e) {
        console.error(`Couldn't load the language ${code}`, e);
        return false;
    }
}

export const language = () => current;
export const languageInfo = () => LANGUAGES[current];
export const isEnglish = () => current === "en";

// Languages of browsers that have another name here.
const SAME = {pt: "pt-BR", no: "nb", nn: "nb", tl: "fil"};

// browserLanguage returns the first language of the browser that the slides have.
export function browserLanguage() {
    for (const wanted of navigator.languages || []) {
        const {language: base, script, region} = new Intl.Locale(wanted).maximize();
        const code = base === "zh" ? `zh-${script}` : base === "es" && region !== "ES" ? "es-419" : SAME[base] || base;
        if (LANGUAGES[code]) {
            return code;
        }
    }
    return "en";
}

// languageOptions returns the options of a select with all languages.
export const languageOptions = () => Object.entries(LANGUAGES).map(([code, {label}]) => new Option(label, code));

const fill = (text, values) => text.replace(/\{(\w+)\}/g, (_, name) => values[name] ?? "");

// t returns a text in the current language.
export function t(key, values = {}) {
    return fill([texts[key] ?? en[key]].flat().at(-1), values);
}

// plural returns the form of a text that belongs to a number. Two forms are for one and more, three for one, few and
// many as in Polish, four for one, two, few and many as in Arabic.
export function plural(v, key, values = {}) {
    const forms = [texts[key] ?? en[key]].flat();
    const order = forms.length === 4 ? ["one", "two", "few"] : forms.length === 3 ? ["one", "few"] : ["one"];
    const at = order.indexOf(rules.select(v));
    return fill(at < 0 ? forms.at(-1) : forms[Math.min(at, forms.length - 1)], {n: number(v), ...values});
}

// count writes a number with its word, like 1 EVENT or 12 EVENTS.
export const count = (v, key) => number(v) + (languageInfo().joined ? "" : " ") + plural(v, key);

// The narrow spaces some languages use in numbers are missing in most fonts.
const plainSpaces = (str) => str.replace(/ /g, " ");

export const number = (v) => plainSpaces(numbers.format(Number(v || 0)));

// parseNumber reads what number wrote, or returns NaN.
export function parseNumber(str) {
    str = String(str);
    const {group, decimal} = separators;
    return str.trim() ? Number((group ? str.replaceAll(group, "") : str).replace(decimal, ".")) : NaN;
}

// date writes a date in UTC, options are those of Intl.DateTimeFormat. Names start with a capital.
export function date(time, options) {
    const str = new Intl.DateTimeFormat(locale(), {timeZone: "UTC", ...options}).format(new Date(time));
    return str.charAt(0).toLocaleUpperCase(locale()) + str.slice(1);
}

// Browsers only know the Greek months as they are used in a date, like "of June".
const MONTHS = {el: ["Ιανουάριος", "Φεβρουάριος", "Μάρτιος", "Απρίλιος", "Μάιος", "Ιούνιος", "Ιούλιος", "Αύγουστος", "Σεπτέμβριος", "Οκτώβριος", "Νοέμβριος", "Δεκέμβριος"]};

// monthName writes the name of a month on its own, 0 is January.
export const monthName = (month) => MONTHS[current]?.[month] || date(Date.UTC(2000, month, 1), {month: "long"});

// monthLetters returns a letter for every month. Where months have numbers, like 1月 in Japanese, or long short forms, it
// is the number.
export const monthLetters = () => Array.from({length: 12}, (_, i) => {
    const letter = date(Date.UTC(2000, i, 1), {month: "narrow"});
    return /\d/.test(letter) || letter.length > 3 ? String(i + 1) : letter;
});

// upper turns text into capitals by the rules of the language, for example İ in Turkish. ß becomes ẞ, because browsers
// would make it SS.
export const upper = (str) => str.replace(/ß/g, "ẞ").toLocaleUpperCase(locale());

// caps is for names inside of titles, the slides only have titles in capitals in English.
export const caps = (str) => (isEnglish() ? upper(str) : str);

// These are written without spaces, so a line can break between any two words.
const SPACELESS = /[฀-๿぀-ヿ㐀-鿿]/;
const CLOSING = /^[\p{Pe}\p{Pf}\p{Po}ー〜ๆ…]+$/u;
const OPENING = /[\p{Ps}\p{Pi}]$/u;
const broken = new Map();

// splitWord returns the parts of a word between which a line can break.
export function splitWord(word) {
    if (!SPACELESS.test(word) || !Intl.Segmenter) {
        return [word];
    }
    const key = `${current} ${word}`;
    if (!broken.has(key)) {
        if (broken.size > 2000) {
            broken.clear();
        }
        const parts = [];
        for (const {segment} of new Intl.Segmenter(current, {granularity: "word"}).segment(word)) {
            if (parts.length && (CLOSING.test(segment) || OPENING.test(parts.at(-1)))) {
                parts[parts.length - 1] += segment;
            } else {
                parts.push(segment);
            }
        }
        broken.set(key, parts);
    }
    return broken.get(key);
}

const RTL = /[֐-ࣿ]/;

// direction returns in which direction a line is written.
export const direction = (str) => (RTL.test(str) ? "rtl" : "ltr");

setLanguage("en");

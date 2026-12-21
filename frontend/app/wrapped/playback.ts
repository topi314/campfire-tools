// Shared parts of the Wrapped player and editor: volume, export formats, languages and requests.

import { LANGUAGES } from "./engine/i18n.js";
import { availableFormats, FORMATS } from "./engine/export.js";
import type { Music } from "./engine/export.js";

const VOLUME = "campfire-wrapped-volume";
const FORMAT = "campfire-wrapped-format";

function stored(key: string): string | null {
  try {
    return localStorage.getItem(key);
  } catch {
    return null;
  }
}

function store(key: string, value: string) {
  try {
    localStorage.setItem(key, value);
  } catch {
    // Then it only counts until the page is closed.
  }
}

// useVolume connects a volume from 0 to 100 with the music. It is remembered for the next visit. Exported videos
// always have the full volume.
export function useVolume(music: Music) {
  const volume = ref(Number(stored(VOLUME) ?? 100));
  if (!Number.isFinite(volume.value)) {
    volume.value = 100;
  }
  // What it goes back to after it was muted.
  let loud = volume.value || 100;
  watch(
    volume,
    (value) => {
      music.setVolume(value / 100);
      if (value > 0) {
        loud = value;
      }
      store(VOLUME, String(value));
    },
    { immediate: true },
  );
  const icon = computed(() => (volume.value === 0 ? "i-lucide-volume-x" : volume.value < 50 ? "i-lucide-volume-1" : "i-lucide-volume-2"));
  const toggleMute = () => {
    volume.value = volume.value ? 0 : loud;
  };
  return { volume, icon, toggleMute };
}

// useFormats lists the export formats this browser can create and remembers the choice.
export function useFormats() {
  const formats = ref<string[]>(["gif"]);
  const format = ref("gif");
  const items = computed(() => formats.value.map((value) => ({ value, label: FORMATS[value] ?? value })));
  async function detect(canvas: HTMLCanvasElement) {
    formats.value = await availableFormats(canvas);
    const last = stored(FORMAT);
    format.value = last && formats.value.includes(last) ? last : (formats.value[0] ?? "gif");
  }
  watch(format, (value) => store(FORMAT, value));
  return { formats, format, items, detect };
}

// languageItems are the languages of the slides for a select.
export const languageItems = Object.entries(LANGUAGES).map(([value, { label }]) => ({ value, label }));

// clock writes seconds as 1:05.
export const clock = (s: number, round = false) => `${Math.floor(s / 60)}:${String((round ? Math.round : Math.floor)(s % 60)).padStart(2, "0")}`;

// fetchJSON gets JSON from the backend. The URLs of the engine are absolute, so they go past the api helper.
export function fetchJSON<T>(url: string): Promise<T> {
  return $fetch<T>(url, { credentials: "same-origin", cache: "no-store" });
}

// fetchText gets a response as text, for saved projects that are imported as they are.
export function fetchText(url: string): Promise<string> {
  return $fetch<string>(url, { credentials: "same-origin", cache: "no-store", responseType: "text" });
}

// remembered and remember keep small things in the browser, like which saved version was seen.
export const remembered = stored;
export const remember = store;

// scorePerson rates how well a lower-case query matches a person's lower-case display name or username, -1 is no
// match. Names starting with the query come first, then names containing it, then names with its letters in order.
export function scorePerson(query: string, display: string, username: string): number {
  return Math.max(scoreField(query, display), scoreField(query, username));
}

function scoreField(query: string, value: string): number {
  if (!query) {
    return 0;
  }
  if (!value) {
    return -1;
  }
  if (value.startsWith(query)) {
    return 3000 - Math.min(value.length, 500);
  }
  const at = value.indexOf(query);
  if (at >= 0) {
    return 2000 - Math.min(at, 500);
  }
  let qi = 0;
  let first = -1;
  let gaps = 0;
  let prev = -1;
  for (let i = 0; i < value.length && qi < query.length; i++) {
    if (value.charCodeAt(i) === query.charCodeAt(qi)) {
      if (first < 0) {
        first = i;
      }
      if (prev >= 0 && i > prev + 1) {
        gaps += i - prev - 1;
      }
      prev = i;
      qi++;
    }
  }
  if (qi < query.length) {
    return -1;
  }
  return 1000 - gaps - first;
}

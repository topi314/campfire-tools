<script setup lang="ts">
// Player plays a saved Wrapped, in the gallery and on the page of a club. Nothing is stored, so the viewer's own
// drafts stay as they are.
import type { ShownWrapped, WrappedData, WrappedMemberStats, WrappedProject } from "~/types/wrapped";
import { download, exportStatus, exportVideo, Music, videoName } from "~/wrapped/engine/export.js";
import { LANGUAGES, loadLanguage } from "~/wrapped/engine/i18n.js";
import { Renderer } from "~/wrapped/engine/render.js";
import { buildSlides } from "~/wrapped/engine/slides.js";
import { dataURL, memberURL, unpackProject } from "~/wrapped/engine/store.js";
import { loadFont } from "~/wrapped/engine/themes.js";
import { clubWrappedURL } from "~/wrapped/engine/config.js";
import { fetchJSON, languageItems, useFormats } from "~/wrapped/playback";

const props = withDefaults(
  defineProps<{
    clubId: string;
    year: number;
    // name is the club's name for the file, when the Wrapped has no own one.
    name?: string;
    autoplay?: boolean;
    // maxHeight limits how tall the video is drawn.
    maxHeight?: string;
  }>(),
  { name: "", autoplay: false, maxHeight: "70dvh" },
);

const emit = defineEmits<{
  // loaded and language tell what is shown, for the numbers next to the video.
  loaded: [shown: ShownWrapped];
  exporting: [exporting: boolean];
}>();

const LANGUAGE = "campfire-wrapped-language";

const canvas = useTemplateRef<HTMLCanvasElement>("canvas");
const music = new Music();
const { format, items: formatItems, detect } = useFormats();

const loading = ref(true);
const failed = ref("");
const status = ref("");
const playing = ref(false);
const position = ref("");
const language = ref("en");
const progress = ref<number | null>(null);
const exporting = shallowRef<AbortController | null>(null);

let renderer: Renderer | null = null;
let shown: { data: WrappedData; project: WrappedProject } | null = null;
let photos = new Map<string, string>();
let time = 0;
let startedAt = 0;
let drawQueued = false;
let fileName = "";
// opened counts the opened Wrappeds, so a slow one that was replaced in the meantime doesn't start.
let opened = 0;
let exportDone: Promise<void> = Promise.resolve();

// chosenLanguage returns the language the viewer picked. It stays for other Wrappeds until the tab is closed.
function chosenLanguage(): string {
  try {
    const code = sessionStorage.getItem(LANGUAGE) ?? "";
    return LANGUAGES[code] ? code : "";
  } catch {
    return "";
  }
}

async function load() {
  reset();
  const current = ++opened;
  loading.value = true;
  failed.value = "";
  status.value = "";
  try {
    await exportDone;
    const base = clubWrappedURL(props.clubId);
    const unpacked = await unpackProject(await fetchJSON<unknown>(`${base}/saved?year=${props.year}`));
    const { project } = unpacked;
    const data = await fetchJSON<WrappedData>(dataURL(props.clubId, props.year, project));
    // Without their stats members are left out of the announcement, like in the editor.
    data.members = (
      await Promise.all(project.member.ids.map((id) => fetchJSON<WrappedMemberStats>(memberURL(props.clubId, data, id)).catch(() => null)))
    ).filter((m): m is WrappedMemberStats => !!m);
    project.language = chosenLanguage() || project.language;
    await loadLanguage(project.language);
    if (!canvas.value) {
      return;
    }
    const next = new Renderer(canvas.value, {
      resolveImage: (ref) => (ref.startsWith("photo-") ? photos.get(ref) || null : ref),
      onImageLoad: requestDraw,
    });
    const urls = new Map([...unpacked.photos].map(([id, blob]) => [id, URL.createObjectURL(blob)]));
    if (current !== opened) {
      urls.forEach((url) => URL.revokeObjectURL(url));
      return;
    }
    photos = urls;
    next.setSlides(buildSlides(data, project), project.theme, project.seconds, project.transitionSpeed, project.seed);
    const track = project.music.source === "track" && data.music.some((t) => t.url === project.music.track) ? project.music.track : null;
    await Promise.all([
      loadFont(project.theme.font),
      next.preload(),
      music.load(track, track).catch((e) => {
        console.info("Couldn't load the music", e);
        return music.load(null, null);
      }),
    ]);
    if (current !== opened) {
      return;
    }
    next.refresh();
    renderer = next;
    shown = { data, project };
    language.value = project.language;
    fileName = videoName(project.clubName || props.name || data.club.name, props.year);
    status.value = project.music.source === "custom" ? "This one uses an own music file, which isn't saved. It plays without sound." : "";
    loading.value = false;
    time = 0;
    emit("loaded", { data, project, slides: next.slides });
    if (props.autoplay) {
      play();
    } else {
      requestDraw();
    }
  } catch (e) {
    if (current === opened) {
      loading.value = false;
      failed.value = `Couldn't load this Wrapped: ${errorMessage(e)}`;
    }
  }
}

// reset stops and forgets the Wrapped that was open.
function reset() {
  opened++;
  exporting.value?.abort();
  pause();
  renderer = null;
  shown = null;
  photos.forEach((url) => URL.revokeObjectURL(url));
  photos = new Map();
}

// changeLanguage shows the Wrapped in another language. Nothing is saved for the club and it keeps playing.
async function changeLanguage(code: string) {
  language.value = code;
  try {
    sessionStorage.setItem(LANGUAGE, code);
  } catch {
    // Then it only counts for this Wrapped.
  }
  const current = opened;
  await loadLanguage(code);
  if (current !== opened || !shown || !renderer || exporting.value || language.value !== code) {
    return;
  }
  shown.project.language = code;
  renderer.setSlides(buildSlides(shown.data, shown.project), shown.project.theme, shown.project.seconds, shown.project.transitionSpeed, shown.project.seed);
  emit("loaded", { ...shown, slides: renderer.slides });
  requestDraw();
  if ((await loadFont(shown.project.theme.font)) && current === opened) {
    renderer.refresh();
    requestDraw();
  }
}

function requestDraw() {
  if (drawQueued || exporting.value) {
    return;
  }
  drawQueued = true;
  requestAnimationFrame(() => {
    drawQueued = false;
    if (renderer && !exporting.value) {
      paint();
    }
  });
}

function paint() {
  if (!renderer) {
    return;
  }
  renderer.drawFrame(time);
  const count = renderer.slides.length;
  position.value = count ? `${renderer.slideAt(time).index + 1} / ${count}` : "";
}

function tick() {
  if (!playing.value || !renderer) {
    return;
  }
  time = (performance.now() - startedAt) / 1000;
  if (time >= renderer.duration) {
    time = renderer.duration - 0.001;
    pause();
  }
  paint();
  if (playing.value) {
    requestAnimationFrame(tick);
  }
}

function play() {
  if (!renderer || playing.value || exporting.value || !renderer.slides.length) {
    requestDraw();
    return;
  }
  if (time >= renderer.duration - 0.05) {
    time = 0;
  }
  playing.value = true;
  startedAt = performance.now() - time * 1000;
  music.play(time, renderer.duration);
  requestAnimationFrame(tick);
}

function pause() {
  playing.value = false;
  music.stop();
}

const toggle = () => (playing.value ? pause() : play());

// playFrom plays from the start of a slide.
function playFrom(index: number) {
  if (!renderer?.slides.length || exporting.value) {
    return;
  }
  index = Math.max(0, Math.min(index, renderer.slides.length - 1));
  pause();
  time = index * renderer.seconds;
  play();
}

const step = (by: number) => renderer && playFrom(renderer.slideAt(time).index + by);

// startExport makes the video like the editor does.
async function startExport() {
  if (!renderer?.slides.length) {
    return;
  }
  pause();
  const current = opened;
  // It may already show another Wrapped when a canceled export ends.
  const tell = (text: string) => {
    if (current === opened) {
      status.value = text;
    }
  };
  exporting.value = new AbortController();
  emit("exporting", true);
  progress.value = 0;
  tell("Getting ready…");
  try {
    const result = await exportVideo(renderer, music, {
      signal: exporting.value.signal,
      format: format.value,
      onStart: (realTime) => tell(exportStatus(realTime)),
      onProgress: (p) => {
        progress.value = p;
      },
      onFinishing: () => {
        progress.value = 1;
        tell("Finishing the file…");
      },
    });
    if (result) {
      download(result.blob, `${fileName}.${result.ext}`);
      tell(`Done! It was downloaded as ${fileName}.${result.ext} (${(result.blob.size / 1024 / 1024).toFixed(1)} MB).`);
    } else {
      tell("Export canceled.");
    }
  } catch (e) {
    console.error(e);
    tell(`Export failed: ${errorMessage(e)}`);
  } finally {
    exporting.value = null;
    emit("exporting", false);
    progress.value = null;
    requestDraw();
  }
}

function onExport() {
  if (exporting.value) {
    exporting.value.abort();
  } else {
    exportDone = startExport();
  }
}

onMounted(() => {
  if (canvas.value) {
    detect(canvas.value);
  }
  load();
});

watch(() => [props.clubId, props.year], load);

onBeforeUnmount(() => {
  reset();
  music.dispose();
});

defineExpose({ playFrom });
</script>

<template>
  <div class="flex flex-col items-center gap-3">
    <div class="relative">
      <canvas
        ref="canvas"
        width="1080"
        height="1920"
        aria-label="Wrapped video"
        class="block h-auto w-auto max-w-full rounded-xl bg-black/80 shadow-lg ring ring-default"
        :class="{ 'cursor-pointer': !loading && !failed, 'opacity-0': loading || failed }"
        :style="{ maxHeight }"
        @click="toggle"
      />
      <div v-if="loading" class="absolute inset-0 flex flex-col items-center justify-center gap-3 rounded-xl bg-elevated">
        <UIcon name="i-lucide-loader-circle" class="size-8 animate-spin text-muted" />
        <span class="text-sm text-muted">Loading the Wrapped…</span>
      </div>
      <div v-else-if="failed" class="absolute inset-0 flex items-center justify-center rounded-xl bg-elevated p-6">
        <UAlert color="error" variant="subtle" icon="i-lucide-circle-alert" :title="failed" />
      </div>
    </div>

    <div v-if="!loading && !failed" class="flex w-full max-w-md flex-col gap-3">
      <div class="flex items-center justify-between gap-2">
        <span class="tabular min-w-12 text-sm text-muted">{{ position }}</span>
        <WrappedTransport
          :playing="playing"
          :disabled="!!exporting"
          @first="playFrom(0)"
          @prev="step(-1)"
          @toggle="toggle"
          @next="step(1)"
          @last="playFrom(Infinity)"
        />
        <WrappedVolume :music="music" />
      </div>
      <div class="flex flex-wrap items-center gap-2">
        <USelectMenu
          :model-value="language"
          :items="languageItems"
          value-key="value"
          icon="i-lucide-languages"
          :disabled="!!exporting"
          aria-label="Language of the video"
          class="min-w-40 flex-1"
          @update:model-value="changeLanguage"
        />
        <USelect v-model="format" :items="formatItems" :disabled="!!exporting" aria-label="Format of the export" class="min-w-40 flex-1" />
        <UButton
          :label="exporting ? 'Cancel' : 'Export'"
          :icon="exporting ? 'i-lucide-x' : 'i-lucide-download'"
          :color="exporting ? 'neutral' : 'primary'"
          :variant="exporting ? 'outline' : 'solid'"
          @click="onExport"
        />
      </div>
      <UProgress v-if="progress !== null" :model-value="progress * 100" :max="100" size="sm" />
      <p v-if="status" class="text-sm text-muted" role="status">{{ status }}</p>
    </div>
  </div>
</template>

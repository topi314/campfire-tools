<script setup lang="ts">
// Stage is the live preview of the editor with the buttons to play it, its language and the export.
import { useEditor } from "~/wrapped/editor";
import { languageItems } from "~/wrapped/playback";

const editor = useEditor();
const { project, playing, exporting, progress, status, positionText, formats, music, savingSlides } = editor;

const pngItems = [
  { label: "This slide", description: "The slide that is showing", icon: "i-lucide-image", onSelect: () => editor.downloadPNG() },
  { label: "All slides", description: "Every slide as a picture, in a ZIP", icon: "i-lucide-images", onSelect: () => editor.downloadAllPNGs() },
];

const canvas = useTemplateRef<HTMLCanvasElement>("canvas");
const miniCanvas = useTemplateRef<HTMLCanvasElement>("miniCanvas");
const miniBox = useTemplateRef<HTMLDivElement>("miniBox");

onMounted(() => {
  editor.canvas.value = canvas.value;
});

function setLanguage(code: string) {
  editor.update((p) => {
    p.language = code;
  });
}

// The small preview shows on phones while the big one is scrolled out of view.
const away = ref(false);
const closed = ref(false);
const narrow = useMediaQuery("(max-width: 1023px)");
const showMini = computed(() => away.value && narrow.value && !closed.value && editor.ready.value);

let observer: IntersectionObserver | undefined;
onMounted(() => {
  observer = new IntersectionObserver(
    ([entry]) => {
      away.value = (entry?.intersectionRatio ?? 1) < 0.35;
      if (!away.value) {
        closed.value = false;
      }
    },
    { threshold: [0, 0.35, 0.7] },
  );
  if (canvas.value) {
    observer.observe(canvas.value);
  }
});
onBeforeUnmount(() => observer?.disconnect());

watch(miniCanvas, (el) => {
  editor.mini.value = el ?? null;
  editor.requestDraw();
});

const toTop = () => canvas.value?.scrollIntoView({ behavior: "smooth", block: "center" });

// The small preview can be dragged around. It snaps to the nearest corner and stays there next time.
const CORNER = "campfire-wrapped-mini-corner";
const corner = useLocalStorage(CORNER, "bottom-right");
const cornerClass = computed(
  () =>
    ({
      "top-left": "top-4 left-4",
      "top-right": "top-4 right-4",
      "bottom-left": "bottom-4 left-4",
      "bottom-right": "bottom-4 right-4",
    })[corner.value] ?? "bottom-4 right-4",
);
const dragOffset = ref<{ x: number; y: number } | null>(null);
let drag: { id: number; x: number; y: number; moved: boolean } | null = null;

function onPointerDown(e: PointerEvent) {
  if (drag || e.button !== 0) {
    return;
  }
  // Grabbing it while it glides stops it.
  miniBox.value?.getAnimations().forEach((a) => a.cancel());
  drag = { id: e.pointerId, x: e.clientX, y: e.clientY, moved: false };
  (e.target as HTMLElement).setPointerCapture(e.pointerId);
}

function onPointerMove(e: PointerEvent) {
  if (!drag || e.pointerId !== drag.id) {
    return;
  }
  const dx = e.clientX - drag.x;
  const dy = e.clientY - drag.y;
  if (!drag.moved && Math.hypot(dx, dy) < 8) {
    return;
  }
  drag.moved = true;
  dragOffset.value = { x: dx, y: dy };
}

async function onPointerUp(e: PointerEvent) {
  if (!drag || e.pointerId !== drag.id) {
    return;
  }
  const { moved } = drag;
  drag = null;
  if (!moved) {
    if (e.type === "pointerup") {
      editor.toggle();
    }
    return;
  }
  const box = miniBox.value;
  if (!box) {
    return;
  }
  const from = box.getBoundingClientRect();
  const bottom = from.top + from.height / 2 > window.innerHeight / 2;
  const right = from.left + from.width / 2 > document.documentElement.clientWidth / 2;
  dragOffset.value = null;
  corner.value = `${bottom ? "bottom" : "top"}-${right ? "right" : "left"}`;
  await nextTick();
  // Glide from where it was dropped into the corner.
  const to = box.getBoundingClientRect();
  if (!window.matchMedia("(prefers-reduced-motion: reduce)").matches) {
    box.animate([{ transform: `translate(${from.left - to.left}px, ${from.top - to.top}px)` }, { transform: "none" }], {
      duration: 220,
      easing: "cubic-bezier(0.2, 0.9, 0.3, 1)",
    });
  }
}
</script>

<template>
  <section class="flex h-full min-h-0 flex-col gap-3">
    <div class="relative h-[74dvh] min-h-80 lg:h-auto lg:flex-1">
      <canvas
        ref="canvas"
        width="1080"
        height="1920"
        aria-label="Wrapped preview"
        class="absolute inset-0 m-auto block h-auto max-h-full w-auto max-w-full cursor-pointer rounded-xl bg-black shadow-xl ring ring-default"
        @click="editor.toggle()"
      />
      <div v-if="!editor.ready.value" class="absolute inset-0 m-auto flex aspect-[9/16] max-h-full flex-col items-center justify-center gap-3 rounded-xl bg-elevated">
        <UIcon name="i-lucide-loader-circle" class="size-8 animate-spin text-muted" />
        <span class="text-sm text-muted">Getting the preview ready…</span>
      </div>
    </div>

    <div class="mx-auto flex w-full max-w-xl flex-col gap-2">
      <div class="flex items-center justify-between gap-2">
        <span class="tabular min-w-24 text-xs text-muted">{{ positionText }}</span>
        <WrappedTransport
          :playing="playing"
          :disabled="!!exporting || !editor.ready.value"
          @first="editor.seek(0)"
          @prev="editor.step(-1)"
          @toggle="editor.toggle()"
          @next="editor.step(1)"
          @last="editor.seek(Infinity)"
        />
        <WrappedVolume :music="music" class="justify-end sm:min-w-24" />
      </div>

      <div class="flex flex-wrap items-center gap-2" data-tour="export">
        <USelectMenu
          :model-value="project.language"
          :items="languageItems"
          value-key="value"
          icon="i-lucide-languages"
          :disabled="!!exporting"
          aria-label="Language of the video"
          class="min-w-36 flex-1"
          @update:model-value="setLanguage"
        />
        <USelect v-model="formats.format.value" :items="formats.items.value" :disabled="!!exporting" aria-label="Format of the export" class="min-w-36 flex-1" />
        <div class="flex gap-2">
          <UButton
            :label="exporting ? 'Cancel' : 'Export'"
            :icon="exporting ? 'i-lucide-x' : 'i-lucide-download'"
            :color="exporting ? 'neutral' : 'primary'"
            :variant="exporting ? 'outline' : 'solid'"
            :disabled="!editor.ready.value"
            @click="editor.startExport()"
          />
          <UDropdownMenu :items="pngItems" :content="{ align: 'end' }">
            <UButton
              icon="i-lucide-image-down"
              label="PNG"
              trailing-icon="i-lucide-chevron-down"
              color="neutral"
              variant="outline"
              :loading="savingSlides"
              :disabled="!!exporting || !editor.ready.value"
            />
          </UDropdownMenu>
        </div>
      </div>
      <UProgress v-if="progress !== null" :model-value="progress * 100" :max="100" size="sm" />
      <p v-if="status" class="text-sm text-muted" role="status">{{ status }}</p>
    </div>

    <Teleport to="body">
      <div
        v-if="showMini"
        ref="miniBox"
        class="fixed z-40 w-40 touch-none overflow-hidden rounded-lg shadow-2xl ring ring-default sm:w-48"
        :class="cornerClass"
        :style="dragOffset ? { transform: `translate(${dragOffset.x}px, ${dragOffset.y}px)`, transition: 'none' } : undefined"
      >
        <canvas
          ref="miniCanvas"
          width="405"
          height="720"
          aria-hidden="true"
          class="block h-auto w-full cursor-grab bg-black"
          @pointerdown="onPointerDown"
          @pointermove="onPointerMove"
          @pointerup="onPointerUp"
          @pointercancel="onPointerUp"
        />
        <div class="absolute inset-x-0 bottom-0 flex justify-between bg-black/50 p-0.5">
          <UButton :icon="playing ? 'i-lucide-pause' : 'i-lucide-play'" :aria-label="playing ? 'Pause' : 'Play'" size="xs" color="neutral" variant="link" class="text-white" @click="editor.toggle()" />
          <UButton icon="i-lucide-maximize-2" aria-label="Back to the big preview" size="xs" color="neutral" variant="link" class="text-white" @click="toTop" />
          <UButton icon="i-lucide-x" aria-label="Hide the small preview" size="xs" color="neutral" variant="link" class="text-white" @click="closed = true" />
        </div>
      </div>
    </Teleport>
  </section>
</template>

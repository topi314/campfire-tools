<script setup lang="ts">
// Tour explains the editor step by step: a card next to a control explains it and waits until it was tried. Nothing is
// blocked while it is open, so every step can also be skipped or done in another order.
import { useEditor } from "~/wrapped/editor";

const open = defineModel<boolean>("open", { default: false });
const emit = defineEmits<{ tab: [tab: string] }>();

const editor = useEditor();
const { project, playing, entries } = editor;

interface Step {
  target: string;
  // tab is the tab of the settings the control is on.
  tab?: string;
  title: string;
  text: string;
  // tried returns something that changes once the step was tried. Steps without it only explain.
  tried?: () => unknown;
  // shown finishes the step as soon as it is true.
  shown?: () => boolean;
  done?: string;
}

// Saving is never asked for, because everyone with access to the tracker sees it.
const STEPS: Step[] = [
  {
    target: "[data-tour='play']",
    title: "Watch your year",
    text: "This is your club's video, already filled with its numbers. Press play to watch it.",
    shown: () => playing.value,
    done: "It keeps playing while you change things.",
  },
  {
    target: "[data-tour='random']",
    tab: "design",
    title: "Roll a new look",
    text: "Press Surprise me for a random design, colors and music.",
    tried: () => project.value.theme,
    done: "Roll again as often as you like. Undo brings the last look back.",
  },
  {
    target: "[data-tour='designs']",
    tab: "design",
    title: "Or pick a design",
    text: "Every design draws the slides in its own way. Choose one you like.",
    tried: () => project.value.theme.design,
    done: "Colors, font and transitions can be changed below.",
  },
  {
    target: "[data-tour='music']",
    tab: "music",
    title: "Set the mood",
    text: "Choose another track, or use your own music file.",
    tried: () => `${project.value.music.source}:${project.value.music.track}`,
    done: "Press play to hear it.",
  },
  {
    target: "[data-tour='slides']",
    tab: "slides",
    title: "Choose your slides",
    text: "Tick or untick a slide to add it to the video or leave it out. Click a name to see that slide, and the question mark to read how it's counted.",
    tried: () => entries.value.map((e) => (e.enabled ? e.id : "")).join(),
    done: "Drag slides or use the arrows to change their order. The gear opens the settings of a slide.",
  },
  {
    target: "[data-tour='member'], [data-tour='member-picked']",
    tab: "people",
    title: "Honor a trainer",
    text: "Search for a trainer and pick them as member of the year. They get their own slides with their numbers. With two or three trainers there is a podium.",
    shown: () => project.value.member.ids.length > 0,
    done: "You can add a personal message for them below.",
  },
  {
    target: "[data-tour='export']",
    title: "Take it with you",
    text: "Export makes the video in your browser and downloads it. PNG saves the slide that is showing, or all slides as pictures in a ZIP. Pick the language and the format next to it.",
  },
  {
    target: "[data-tour='save']",
    title: "Share it with your club",
    text: "Your draft stays in this browser until you save it for the club. Then everyone with access to the tracker can watch it, so only do that for your own club.",
  },
];

const index = ref(0);
const finished = ref(new Set<number>());
const card = useTemplateRef<HTMLElement>("card");
const place = ref<{ left: string; top: string } | null>(null);
const narrow = useMediaQuery("(max-width: 1023px)");
let target: HTMLElement | null = null;
let started: unknown;

const step = computed(() => STEPS[index.value]!);
const isDone = computed(() => finished.value.has(index.value));
const last = computed(() => index.value === STEPS.length - 1);

const visible = (selector: string) =>
  [...document.querySelectorAll<HTMLElement>(selector)].find((e) => e.getClientRects().length > 0) ?? null;

const HIGHLIGHT = ["outline-2", "outline-offset-4", "outline-primary", "rounded-md"];

function mark(element: HTMLElement | null) {
  if (element !== target) {
    target?.classList.remove(...HIGHLIGHT);
    element?.classList.add(...HIGHLIGHT);
    target = element;
  }
}

function finish() {
  if (!finished.value.has(index.value)) {
    finished.value = new Set([...finished.value, index.value]);
  }
}

// placeCard puts the card on the side of the control where it hides the least of it, of the preview and of what has
// the focus. On phones it is docked to the bottom.
function placeCard() {
  if (!open.value) {
    return;
  }
  mark(visible(step.value.target));
  const box = card.value;
  if (!target || !box || narrow.value) {
    place.value = null;
    return;
  }
  const gap = 14;
  const view = { width: document.documentElement.clientWidth, height: window.innerHeight };
  const a = target.getBoundingClientRect();
  const { width, height } = box.getBoundingClientRect();
  const clamp = (value: number, max: number) => Math.max(gap, Math.min(value, max - gap));
  const middle = (Math.max(a.top, 0) + Math.min(a.bottom, view.height)) / 2 - height / 2;
  const center = a.left + a.width / 2 - width / 2;
  const avoid: [DOMRect, number][] = [[a, 4]];
  const preview = editor.canvas.value?.getBoundingClientRect();
  if (preview) {
    avoid.push([preview, 1]);
  }
  const focused = document.activeElement;
  if (focused && focused !== document.body && !box.contains(focused)) {
    avoid.push([focused.getBoundingClientRect(), 4]);
  }
  const hidden = ({ x, y }: { x: number; y: number }) =>
    avoid.reduce(
      (sum, [r, weight]) =>
        sum + weight * Math.max(0, Math.min(x + width, r.right) - Math.max(x, r.left)) * Math.max(0, Math.min(y + height, r.bottom) - Math.max(y, r.top)),
      0,
    );
  const best = [
    [a.right + gap, middle],
    [a.left - gap - width, middle],
    [center, a.bottom + gap],
    [center, a.top - gap - height],
  ]
    .map(([x, y]) => ({ x: clamp(x!, view.width - width), y: clamp(y!, view.height - height) }))
    .reduce((least, spot) => (hidden(spot) < hidden(least) ? spot : least));
  place.value = { left: `${best.x}px`, top: `${best.y}px` };
}

let queued = false;
function follow() {
  if (!open.value || queued) {
    return;
  }
  queued = true;
  requestAnimationFrame(() => {
    queued = false;
    placeCard();
  });
}

async function show(next: number) {
  index.value = next;
  const s = step.value;
  started = s.tried?.();
  if (s.shown?.()) {
    finish();
  }
  if (s.tab) {
    emit("tab", s.tab);
  }
  await nextTick();
  await new Promise((resolve) => requestAnimationFrame(resolve));
  placeCard();
  const smooth = !window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  // Something taller than the window starts at its top.
  const tall = target && target.offsetHeight > window.innerHeight / 2;
  target?.scrollIntoView({ behavior: smooth ? "smooth" : "auto", block: tall ? "start" : "nearest" });
  follow();
}

watch(open, (value) => {
  if (value) {
    finished.value = new Set();
    show(0);
  } else {
    mark(null);
  }
});

// A step is done once what it asks for changed.
watch(
  () => {
    const s = step.value;
    return [s.tried?.(), s.shown?.()] as const;
  },
  ([tried, shown]) => {
    if (!open.value) {
      return;
    }
    if (shown || (step.value.tried && tried !== started)) {
      finish();
    }
    follow();
  },
);

useEventListener(window, "scroll", follow, { capture: true, passive: true });
useEventListener(window, "resize", follow);
useEventListener(document, "focusin", follow);
useEventListener(document, "click", follow, { capture: true });
onBeforeUnmount(() => mark(null));
</script>

<template>
  <Teleport to="body">
    <div
      v-if="open"
      ref="card"
      role="dialog"
      aria-labelledby="wrapped-tour-title"
      class="fixed z-50 w-[min(22rem,calc(100vw-1.5rem))] rounded-xl border bg-default p-4 shadow-2xl transition-[left,top] duration-200"
      :class="[
        !isDone && (step.tried || step.shown) ? 'border-primary' : 'border-default',
        place ? '' : 'inset-x-0 bottom-3 mx-auto',
      ]"
      :style="place ?? undefined"
      @keydown.esc="open = false"
    >
      <div class="mb-2 flex items-center justify-between">
        <span class="text-xs text-muted">{{ index + 1 }} of {{ STEPS.length }}</span>
        <UButton icon="i-lucide-x" size="xs" color="neutral" variant="ghost" aria-label="End the tour" @click="open = false" />
      </div>
      <h2 id="wrapped-tour-title" class="font-semibold">{{ step.title }}</h2>
      <p class="mt-1 text-sm text-muted">{{ step.text }}</p>
      <p v-if="isDone && step.done" class="mt-2 flex items-start gap-1.5 text-sm text-success" role="status">
        <UIcon name="i-lucide-check" class="mt-0.5 size-4 shrink-0" />
        {{ step.done }}
      </p>
      <div class="mt-4 flex justify-between gap-2">
        <UButton label="Back" color="neutral" variant="outline" size="sm" :disabled="index === 0" @click="show(index - 1)" />
        <UButton
          :label="last ? 'Finish' : (step.tried || step.shown) && !isDone ? 'Skip' : 'Next'"
          size="sm"
          :variant="(step.tried || step.shown) && !isDone && !last ? 'outline' : 'solid'"
          @click="last ? (open = false) : show(index + 1)"
        />
      </div>
    </div>
  </Teleport>
</template>

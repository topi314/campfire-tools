<script setup lang="ts">
import type { HandoutSessionLink } from "~/types/sessions";

// RewardsSessionQr shows the QR code of a session. A changing QR code loads its next link when the current one
// changes, with a bar that runs out until then.
const props = withDefaults(
  defineProps<{
    sessionId: number | string;
    // interval is how often the QR code changes, in seconds.
    interval: number;
    // staticQr is whether the QR code never changes. Switching it, or the interval, loads the new link right away.
    staticQr: boolean;
    size?: "md" | "lg" | "xl";
  }>(),
  { size: "lg" },
);

const emit = defineEmits<{ ready: [] }>();

const link = ref<HandoutSessionLink | null>(null);
const shown = ref<string | null>(null);
const failed = ref(false);
const now = useNow({ interval: 200 });

let timer: ReturnType<typeof setTimeout> | undefined;

// preload loads the picture before it is shown, so the QR code doesn't flicker when it changes.
function preload(src: string): Promise<void> {
  return new Promise((resolve) => {
    const img = new Image();
    img.onload = () => resolve();
    img.onerror = () => resolve();
    img.src = src;
  });
}

async function load() {
  clearTimeout(timer);
  try {
    const next = await api<HandoutSessionLink>(`/handout-sessions/${props.sessionId}/link`);
    await preload(next.qrUrl);
    link.value = next;
    const first = !shown.value;
    shown.value = next.qrUrl;
    // The picture is loaded already, so it shows right away, like for printing.
    if (first) nextTick(() => emit("ready"));
    failed.value = false;
    if (next.refreshAt) {
      // A little after the change, so the server is in the next window too. Never longer than a minute, for clocks
      // that are off.
      const wait = new Date(next.refreshAt).getTime() - Date.now() + 250;
      timer = setTimeout(load, Math.min(Math.max(wait, 1000), 60_000));
    }
  } catch {
    failed.value = true;
    timer = setTimeout(load, 3000);
  }
}

onMounted(load);
onBeforeUnmount(() => clearTimeout(timer));
watch(() => [props.sessionId, props.staticQr, props.interval], load);

// left is how much of the time until the next change is left, from 1 down to 0.
const left = computed(() => {
  if (!link.value?.refreshAt) return 1;
  const end = new Date(link.value.refreshAt).getTime();
  return Math.min(Math.max((end - now.value.getTime()) / (props.interval * 1000), 0), 1);
});

const sizes = { md: "size-48", lg: "size-56 sm:size-64", xl: "size-[min(55vh,80vw)]" };
</script>

<template>
  <div class="flex flex-col items-center gap-3">
    <div class="relative inline-flex rounded-xl bg-white p-3 shadow-sm ring-1 ring-default">
      <img v-if="shown" :src="shown" alt="QR code of the session" :class="sizes[size]" class="block" />
      <USkeleton v-else :class="sizes[size]" class="bg-neutral-200" />
      <div v-if="failed" class="absolute inset-0 flex items-center justify-center rounded-xl bg-white/80">
        <span class="flex items-center gap-2 text-sm text-neutral-700"><UIcon name="i-lucide-wifi-off" class="size-4" /> Reconnecting…</span>
      </div>
    </div>
    <div v-if="link?.refreshAt" class="h-1.5 w-full max-w-64 overflow-hidden rounded-full bg-elevated" aria-hidden="true">
      <div class="h-full rounded-full bg-primary transition-[width] duration-200 ease-linear" :style="{ width: `${left * 100}%` }" />
    </div>
    <slot :link="link" />
  </div>
</template>

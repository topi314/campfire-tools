<script setup lang="ts">
import type { ClubMemberCount } from "~/types/clubs";

// MemberCounts is a line of how many members a club had on each day. Unlike bars it doesn't start at 0, as a club
// changes by a few members a day.
const props = defineProps<{ counts: ClubMemberCount[] }>();

const HEIGHT = 200;
// Space for the line width and the dot at the edges.
const PAD = 6;

const plot = useTemplateRef<HTMLElement>("plot");
const { width } = useElementSize(plot);

const dayTime = (day: string) => Date.parse(`${day}T00:00:00Z`);
const first = computed(() => props.counts[0]!);
const last = computed(() => props.counts.at(-1)!);
const start = computed(() => dayTime(first.value.day));
const span = computed(() => dayTime(last.value.day) - start.value);

function dayText(time: number, year = true): string {
  return new Intl.DateTimeFormat(undefined, { day: "numeric", month: "short", year: year ? "numeric" : undefined, timeZone: "UTC" }).format(time);
}

// The lines across are round numbers around the smallest and biggest count.
const ticks = computed(() => {
  const members = props.counts.map((count) => count.members);
  const min = members.reduce((a, b) => Math.min(a, b));
  const max = members.reduce((a, b) => Math.max(a, b));
  const rough = Math.max((max - min) / 3, 1);
  const power = 10 ** Math.floor(Math.log10(rough));
  const step = power * [1, 2, 5, 10].find((n) => n * power >= rough)!;
  let from = Math.floor(min / step) * step;
  let to = Math.ceil(max / step) * step;
  if (from === to) {
    from = Math.max(from - step, 0);
    to += step;
  }
  const result: number[] = [];
  for (let value = to; value >= from; value -= step) result.push(value);
  return result;
});
const y = (members: number) => {
  const [to, from] = [ticks.value[0]!, ticks.value.at(-1)!];
  return PAD + ((to - members) / (to - from)) * (HEIGHT - 2 * PAD);
};

const points = computed(() =>
  props.counts.map((count) => ({
    ...count,
    x: PAD + ((dayTime(count.day) - start.value) / (span.value || 1)) * Math.max(width.value - 2 * PAD, 0),
    y: y(count.members),
  })),
);
const line = computed(() => points.value.map((point) => `${point.x},${point.y}`).join(" "));

// The first and last day, and the one between them when there is one.
const dayLabels = computed(() => {
  const days = span.value / 86_400_000;
  const times = days >= 2 ? [start.value, start.value + Math.round(days / 2) * 86_400_000, start.value + span.value] : [start.value, start.value + span.value];
  const year = new Date(times[0]!).getUTCFullYear() !== new Date(times.at(-1)!).getUTCFullYear();
  return times.map((time) => dayText(time, year));
});

const changeText = (change: number) => (change > 0 ? `+${change.toLocaleString()}` : change < 0 ? `−${Math.abs(change).toLocaleString()}` : "±0");

// The day under the pointer, or tapped on phones.
const picked = ref<number>();
watch(() => props.counts, () => (picked.value = undefined));
const pickedPoint = computed(() => (picked.value === undefined ? undefined : points.value[picked.value]));
const pickedText = computed(() => {
  const point = pickedPoint.value;
  if (!point) return "";
  const before = props.counts[picked.value! - 1];
  const change = before ? ` · ${changeText(point.members - before.members)} since ${dayText(dayTime(before.day), false)}` : "";
  return `${dayText(dayTime(point.day))}: ${point.members.toLocaleString()}${change}`;
});
function pick(event: PointerEvent) {
  const x = event.clientX - (event.currentTarget as HTMLElement).getBoundingClientRect().left;
  let nearest = 0;
  points.value.forEach((point, i) => {
    if (Math.abs(point.x - x) < Math.abs(points.value[nearest]!.x - x)) nearest = i;
  });
  picked.value = nearest;
}
</script>

<template>
  <div class="flex flex-col gap-2">
    <p class="flex flex-wrap items-baseline gap-x-2">
      <span class="text-2xl font-semibold text-highlighted tabular">{{ last.members.toLocaleString() }}</span>
      <span v-if="counts.length > 1" class="text-sm text-muted tabular">{{ changeText(last.members - first.members) }} since {{ dayText(start) }}</span>
    </p>
    <p v-if="counts.length === 1" class="text-sm text-muted">Kept since {{ dayText(start) }}. The graph starts with the second day.</p>
    <template v-else>
      <p class="min-h-4 text-right text-xs text-muted tabular" aria-live="polite">{{ pickedText }}</p>
      <div class="flex gap-2">
        <div class="relative text-xs text-dimmed tabular" :style="{ height: `${HEIGHT}px` }">
          <!-- The widest number gives the column its width. -->
          <span class="invisible">{{ ticks[0]!.toLocaleString() }}</span>
          <span v-for="tick in ticks" :key="tick" class="absolute right-0 -translate-y-1/2" :style="{ top: `${y(tick)}px` }">{{ tick.toLocaleString() }}</span>
        </div>
        <div class="min-w-0 flex-1">
          <div
            ref="plot"
            class="touch-pan-y"
            role="img"
            :aria-label="`Members of the club: ${first.members.toLocaleString()} on ${dayText(start)}, ${last.members.toLocaleString()} on ${dayText(dayTime(last.day))}`"
            @pointerdown="pick"
            @pointermove="pick"
            @pointerleave="$event.pointerType === 'mouse' && (picked = undefined)"
          >
            <svg :width="width" :height="HEIGHT" class="block overflow-visible">
              <line v-for="tick in ticks" :key="tick" x1="0" :x2="width" :y1="y(tick)" :y2="y(tick)" stroke="var(--ui-border)" stroke-dasharray="4 4" />
              <line v-if="pickedPoint" :x1="pickedPoint.x" :x2="pickedPoint.x" y1="0" :y2="HEIGHT" stroke="var(--ui-border-accented)" />
              <polyline :points="line" fill="none" stroke="var(--ui-primary)" stroke-width="2" stroke-linejoin="round" stroke-linecap="round" />
              <circle v-if="pickedPoint" :cx="pickedPoint.x" :cy="pickedPoint.y" r="5" fill="var(--ui-primary)" stroke="var(--ui-bg)" stroke-width="2" />
            </svg>
          </div>
          <div class="flex justify-between pt-1 text-[11px] text-muted">
            <span v-for="(label, i) in dayLabels" :key="i">{{ label }}</span>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

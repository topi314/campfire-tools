<script setup lang="ts">
// BarChart is a small bar chart drawn with plain elements. UChart needs @tanstack/charts, which isn't installed.
const props = withDefaults(
  defineProps<{
    data: Record<string, string | number>[];
    // The key of the label of each bar group.
    index: string;
    // The keys of a shorter label for the axis, and of what bar groups next to each other have in common, like the year.
    short?: string;
    group?: string;
    series: { key: string; label: string; class: string }[];
    height?: number;
    // Puts the series of a bar group on top of each other, for parts of a whole. The first one is at the bottom.
    stacked?: boolean;
  }>(),
  { height: 220 },
);

const max = computed(() => {
  let m = 0;
  for (const row of props.data) {
    const values = props.series.map((s) => Number(row[s.key]) || 0);
    m = Math.max(m, props.stacked ? values.reduce((sum, value) => sum + value, 0) : Math.max(...values));
  }
  return m || 1;
});

const bars = useTemplateRef<HTMLElement>("bars");
const { width } = useElementSize(bars);
const step = computed(() => (props.data.length ? width.value / props.data.length : 0));

// Text is measured to know how many labels fit. The font can still be loading at first.
const fontLoaded = ref(false);
onMounted(() => document.fonts.ready.then(() => (fontLoaded.value = true)));
const context = document.createElement("canvas").getContext("2d");
function widest(texts: string[]): number {
  if (!context || !bars.value) return 0;
  context.font = `11px ${getComputedStyle(bars.value).fontFamily}`;
  return Math.ceil(Math.max(0, ...texts.map((text) => context.measureText(text).width)));
}

// The groups, like the months of a year.
const groups = computed(() => {
  const result: { text: string; start: number; count: number }[] = [];
  if (!props.group) return result;
  props.data.forEach((row, i) => {
    const text = String(row[props.group!]);
    const last = result.at(-1);
    if (last?.text === text) last.count++;
    else result.push({ text, start: i, count: 1 });
  });
  return result;
});
const groupWidth = computed(() => (fontLoaded.value, width.value ? widest(groups.value.map((group) => group.text)) : 0));

// Every bar gets a label when they fit, or else every 2nd, 3rd and so on, so the same months are labeled each year.
const labels = computed(() => {
  const count = props.data.length;
  if (!count || !width.value) return [];
  const texts = props.data.map((row) => String(row[props.short ?? props.index]));
  const labelWidth = Math.min((fontLoaded.value, widest(texts)) + 2, width.value);
  // The last label moves to the left when it would stick out, and needs more space to the one before it.
  const needed = labelWidth <= step.value ? 1 : (labelWidth * 1.5 - step.value / 2 + 4) / step.value;
  const every = props.group ? ([1, 2, 3, 4, 6, 12].find((n) => n >= needed) ?? Math.ceil(needed / 12) * 12) : Math.ceil(needed);
  // Counted from the start of the second group, a year that starts with January.
  const from = groups.value[1]?.start ?? (props.group ? 0 : count - 1);
  return texts.flatMap((text, i) => {
    if ((i - from) % every) return [];
    const center = (i + 0.5) * step.value;
    return [{ text, center, style: { left: `${Math.min(center - labelWidth / 2, width.value - labelWidth)}px`, width: `${labelWidth}px` } }];
  });
});

function percent(value: unknown): string {
  return `${((Number(value) || 0) / max.value) * 100}%`;
}

// Phones have no hover, so a tap on a bar shows its numbers.
const picked = ref<number>();
watch(() => props.data, () => (picked.value = undefined));

function tooltip(row: Record<string, string | number>): string {
  return [String(row[props.index]), ...props.series.map((s) => `${s.label}: ${(Number(row[s.key]) || 0).toLocaleString()}`)].join("\n");
}
</script>

<template>
  <div class="flex flex-col gap-2">
    <div v-if="series.length > 1" class="flex flex-wrap justify-end gap-3 text-xs text-muted">
      <span v-for="s in series" :key="s.key" class="flex items-center gap-1.5">
        <span class="size-2.5 rounded-sm" :class="s.class" />
        {{ s.label }}
      </span>
    </div>
    <p class="min-h-4 text-right text-xs text-muted tabular" aria-live="polite">{{ picked !== undefined && data[picked] ? tooltip(data[picked]!).replace("\n", ": ").replaceAll("\n", " · ") : "" }}</p>
    <div class="flex gap-2">
      <div class="flex flex-col justify-between text-right text-xs text-dimmed tabular" :style="{ height: `${height - 20}px` }">
        <span>{{ max.toLocaleString() }}</span>
        <span>{{ Math.round(max / 2).toLocaleString() }}</span>
        <span>0</span>
      </div>
      <div class="flex min-w-0 flex-1 flex-col">
        <div
          ref="bars"
          class="relative flex items-end border-b border-default"
          :style="{ height: `${height - 20}px` }"
          role="img"
          :aria-label="series.map((s) => s.label).join(', ')"
        >
          <div class="pointer-events-none absolute inset-x-0 top-0 border-t border-dashed border-default" />
          <div class="pointer-events-none absolute inset-x-0 top-1/2 border-t border-dashed border-default" />
          <div v-for="g in groups.slice(1)" :key="g.start" class="pointer-events-none absolute inset-y-0 border-l border-default" :style="{ left: `${g.start * step}px` }" />
          <div
            v-for="(row, i) in data"
            :key="i"
            class="group relative flex h-full min-w-0 flex-1 rounded-t hover:bg-elevated/60"
            :class="[stacked ? 'flex-col-reverse items-center gap-0.5' : 'items-end justify-center gap-px', picked === i && 'bg-elevated']"
            :style="{ paddingInline: `${step * 0.14}px` }"
            :title="tooltip(row)"
            @click="picked = picked === i ? undefined : i"
          >
            <div
              v-for="s in series"
              :key="s.key"
              class="w-full max-w-8 rounded-t-sm transition-[height]"
              :class="s.class"
              :style="{ height: percent(row[s.key]) }"
            />
          </div>
        </div>
        <div class="relative h-5">
          <template v-for="label in labels" :key="label.center">
            <span class="absolute top-0 h-1 border-l border-accented" :style="{ left: `${label.center}px` }" />
            <span class="absolute truncate pt-1 text-center text-[11px] text-muted" :style="label.style">{{ label.text }}</span>
          </template>
        </div>
        <div v-if="groups.length" class="relative h-5 text-[11px] font-medium">
          <span
            v-for="g in groups"
            :key="g.start"
            class="absolute h-full overflow-hidden text-center whitespace-nowrap"
            :class="g.start > 0 && 'border-l border-accented'"
            :style="{ left: `${g.start * step}px`, width: `${g.count * step}px` }"
          >
            {{ g.count * step > groupWidth + 2 ? g.text : "" }}
          </span>
        </div>
      </div>
    </div>
  </div>
</template>

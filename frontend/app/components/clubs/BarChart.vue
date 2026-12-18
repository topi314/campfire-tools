<script setup lang="ts">
// BarChart is a small bar chart drawn with plain elements. UChart needs @tanstack/charts, which isn't installed.
const props = withDefaults(
  defineProps<{
    data: Record<string, string | number>[];
    // The key of the label of each bar group.
    index: string;
    series: { key: string; label: string; class: string }[];
    height?: number;
  }>(),
  { height: 220 },
);

const max = computed(() => {
  let m = 0;
  for (const row of props.data) for (const s of props.series) m = Math.max(m, Number(row[s.key]) || 0);
  return m || 1;
});

// Long ranges only label every few bars, so the labels don't overlap.
const labelEvery = computed(() => Math.max(1, Math.ceil(props.data.length / 12)));

function percent(value: unknown): string {
  return `${((Number(value) || 0) / max.value) * 100}%`;
}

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
    <div class="flex gap-2">
      <div class="flex flex-col justify-between pb-5 text-right text-xs text-dimmed tabular" :style="{ height: `${height}px` }">
        <span>{{ max.toLocaleString() }}</span>
        <span>{{ Math.round(max / 2).toLocaleString() }}</span>
        <span>0</span>
      </div>
      <div class="flex min-w-0 flex-1 flex-col">
        <div
          class="relative flex flex-1 items-end gap-[2px] border-b border-default sm:gap-1"
          :style="{ height: `${height - 20}px` }"
          role="img"
          :aria-label="series.map((s) => s.label).join(', ')"
        >
          <div class="pointer-events-none absolute inset-x-0 top-0 border-t border-dashed border-default" />
          <div class="pointer-events-none absolute inset-x-0 top-1/2 border-t border-dashed border-default" />
          <div
            v-for="(row, i) in data"
            :key="i"
            class="group relative flex h-full min-w-0 flex-1 items-end justify-center gap-px rounded-t hover:bg-elevated/60"
            :title="tooltip(row)"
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
        <div class="flex h-5 gap-[2px] sm:gap-1">
          <span v-for="(row, i) in data" :key="i" class="min-w-0 flex-1 truncate pt-1 text-center text-xs text-dimmed">
            {{ i % labelEvery === 0 ? row[index] : "" }}
          </span>
        </div>
      </div>
    </div>
  </div>
</template>

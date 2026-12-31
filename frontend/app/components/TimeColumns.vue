<script setup lang="ts">
import type { Time } from "@internationalized/date";

// TimeColumns picks a time of day from scrolling columns: hours (24-hour clock), minutes and, if wanted, seconds.
const model = defineModel<Time>({ required: true });
const props = withDefaults(
  defineProps<{
    // compact columns are shorter, for small screens.
    compact?: boolean;
    seconds?: boolean;
    // minuteStep thins out the minutes, like 5 for 00, 05, 10.
    minuteStep?: number;
  }>(),
  { compact: false, seconds: true, minuteStep: 1 },
);

const columns = computed(() => [
  { part: "hour" as const, label: "Hours", values: range(24, 1) },
  // A typed minute between the steps, like 59, is listed too, so the picked one always shows.
  { part: "minute" as const, label: "Minutes", values: [...new Set([...range(60, props.minuteStep), model.value.minute])].sort((a, b) => a - b) },
  ...(props.seconds ? [{ part: "second" as const, label: "Seconds", values: range(60, 1) }] : []),
]);

function range(count: number, step: number): number[] {
  return Array.from({ length: Math.ceil(count / step) }, (_, i) => i * step);
}

type Part = "hour" | "minute" | "second";

const pad = (n: number) => String(n).padStart(2, "0");

function pick(part: Part, value: number) {
  model.value = model.value.set({ [part]: value });
}

const lists = useTemplateRef<HTMLElement[]>("lists");

// The picked values scroll into view, at the start and when a preset or the field changes them.
function reveal(smooth: boolean) {
  for (const list of lists.value ?? []) {
    const selected = list.querySelector<HTMLElement>("[data-selected]");
    if (selected) list.scrollTo({ top: selected.offsetTop - list.clientHeight / 2 + selected.clientHeight / 2, behavior: smooth ? "smooth" : "instant" });
  }
}
onMounted(() => nextTick(() => reveal(false)));
watch(model, () => nextTick(() => reveal(true)));
</script>

<template>
  <div class="grid gap-1" :class="seconds ? 'grid-cols-3' : 'grid-cols-2'">
    <div v-for="column in columns" :key="column.part" class="flex flex-col gap-1">
      <span class="text-center text-xs text-muted">{{ column.label }}</span>
      <div ref="lists" role="listbox" :aria-label="column.label" :class="compact ? 'h-36' : 'h-60'" class="relative overflow-y-auto overscroll-contain rounded-md [scrollbar-width:none]">
        <button
          v-for="n in column.values"
          :key="n"
          type="button"
          role="option"
          :aria-selected="model[column.part] === n"
          :data-selected="model[column.part] === n ? '' : undefined"
          class="block w-full rounded-md py-1 text-center text-sm tabular-nums transition-colors hover:bg-elevated data-selected:bg-primary data-selected:font-semibold data-selected:text-inverted"
          @click="pick(column.part, n)"
        >
          {{ pad(n) }}
        </button>
      </div>
    </div>
  </div>
</template>

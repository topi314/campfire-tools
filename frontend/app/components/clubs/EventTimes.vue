<script setup lang="ts">
import type { EventTime } from "~/types/clubs";

// EventTimes is a heatmap of the average check-ins by weekday and hour an event started.
const props = defineProps<{ events: EventTime[] }>();

const { options, timeZone } = useTimeFormat();

// A slot needs this many events to be named the best, one lucky event says little.
const ENOUGH = 3;
const DAYS = ["Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"];
// 1 January 2024 was a Monday.
const dayName = (day: number, weekday: "short" | "long") => new Intl.DateTimeFormat(undefined, { weekday, timeZone: "UTC" }).format(new Date(Date.UTC(2024, 0, 1 + day)));

interface Slot {
  day: number;
  hour: number;
  events: number;
  average: number;
}

const slots = computed(() => {
  const parts = new Intl.DateTimeFormat("en-US", { ...options({}), weekday: "short", hour: "2-digit", hourCycle: "h23" });
  const sums = new Map<string, { day: number; hour: number; events: number; checkIns: number }>();
  for (const event of props.events) {
    const found = Object.fromEntries(parts.formatToParts(new Date(event.time)).map((part) => [part.type, part.value]));
    const day = DAYS.indexOf(found.weekday!);
    const hour = Number(found.hour);
    const key = `${day}-${hour}`;
    const sum = sums.get(key) ?? { day, hour, events: 0, checkIns: 0 };
    sum.events++;
    sum.checkIns += event.checkIns;
    sums.set(key, sum);
  }
  return new Map([...sums].map(([key, { day, hour, events, checkIns }]): [string, Slot] => [key, { day, hour, events, average: checkIns / events }]));
});
const all = computed(() => [...slots.value.values()]);
const max = computed(() => Math.max(1, ...all.value.map((slot) => slot.average)));
// Hours without any check-ins are left out, most clubs never meet at night.
const hours = computed(() => [...new Set(all.value.filter((slot) => slot.average > 0).map((slot) => slot.hour))].sort((a, b) => a - b));
const best = computed(() => all.value.filter((slot) => slot.events >= ENOUGH && slot.average > 0).sort((a, b) => b.average - a.average || b.events - a.events)[0]);

// The hour in the clock style of the user. The time is already in their zone, so it isn't moved again.
const { hourCycle } = new Intl.DateTimeFormat(undefined, options({ hour: "numeric" })).resolvedOptions();
function hourName(hour: number): string {
  return new Intl.DateTimeFormat(undefined, { hour: "numeric", minute: "2-digit", hourCycle: hourCycle as "h23", timeZone: "UTC" }).format(new Date(Date.UTC(2024, 0, 1, hour)));
}
const average = (slot: Slot) => slot.average.toLocaleString(undefined, { maximumFractionDigits: slot.average < 10 ? 1 : 0 });
const describe = (slot: Slot) => `${dayName(slot.day, "long")} ${hourName(slot.hour)}: ${average(slot)} check-ins on average, ${countLabel(slot.events, "event")}`;

const picked = ref<string>();
const shown = computed(() => slots.value.get(picked.value ?? "") ?? best.value);
</script>

<template>
  <div class="flex flex-col gap-3">
    <p class="min-h-10 text-sm sm:min-h-5" aria-live="polite">
      <template v-if="shown">
        <span class="font-medium">{{ shown === best ? "Best time" : "Picked" }}</span> · {{ describe(shown) }}
      </template>
      <span v-else class="text-muted">No time has {{ ENOUGH }} events yet. Pick a field to see its events.</span>
    </p>
    <div class="grid grid-cols-[auto_repeat(7,minmax(0,1fr))] gap-0.5 text-xs">
      <span />
      <span v-for="(_, day) in DAYS" :key="day" class="truncate pb-1 text-center text-muted">{{ dayName(day, "short") }}</span>
      <template v-for="hour in hours" :key="hour">
        <span class="self-center pr-2 text-right whitespace-nowrap text-dimmed tabular">{{ hourName(hour) }}</span>
        <template v-for="(_, day) in DAYS" :key="day">
          <button
            v-if="slots.get(`${day}-${hour}`)"
            type="button"
            class="relative h-7 overflow-hidden rounded-sm bg-elevated tabular focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-primary"
            :class="shown === slots.get(`${day}-${hour}`) && 'ring-2 ring-inverted'"
            :title="describe(slots.get(`${day}-${hour}`)!)"
            :aria-label="describe(slots.get(`${day}-${hour}`)!)"
            @click="picked = `${day}-${hour}`"
          >
            <span class="absolute inset-0 bg-primary" :style="{ opacity: 0.08 + 0.92 * (slots.get(`${day}-${hour}`)!.average / max) }" />
            <span class="relative" :class="slots.get(`${day}-${hour}`)!.average / max > 0.55 ? 'text-inverted font-medium' : 'text-default'">
              {{ Math.round(slots.get(`${day}-${hour}`)!.average).toLocaleString() }}
            </span>
          </button>
          <span v-else class="h-7 rounded-sm bg-elevated/30" />
        </template>
      </template>
    </div>
    <p class="text-xs text-dimmed">Average check-ins by when the event started, in your time zone ({{ timeZone.replaceAll("_", " ") }}). Hours without check-ins are left out.</p>
  </div>
</template>

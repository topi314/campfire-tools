<script setup lang="ts">
import { CalendarDate, CalendarDateTime, parseAbsolute, Time, today, toZoned } from "@internationalized/date";

// RewardsExpiryInput sets when the codes of a reward expire. Codes usually work until the end of a day in UTC, so that
// is all it asks for; a time and the user's own time zone are there when needed. The model is the ISO time, null when
// the codes don't expire.
const model = defineModel<string | null>({ required: true });

const END_OF_DAY = new Time(23, 59, 59);

const { timeZone, formatTime } = useTimeFormat();

type Zone = "utc" | "local";
const zone = ref<Zone>("utc");
const zoneName = computed(() => (zone.value === "utc" ? "UTC" : timeZone.value));
const zones = computed(() => [
  { label: "UTC", value: "utc" },
  { label: `Local (${timeZone.value})`, value: "local" },
]);

const date = shallowRef<CalendarDate | undefined>();
const time = shallowRef<Time>(END_OF_DAY);
// customTime is a time other than the end of the day.
const customTime = ref(false);

// load shows a stored expiry: the end of a day in UTC or local time as just that day, other times with their time.
function load(iso: string | null) {
  if (!iso) {
    date.value = undefined;
    return;
  }
  for (const [z, name] of [
    ["utc", "UTC"],
    ["local", timeZone.value],
  ] as const) {
    const wall = parseAbsolute(iso, name);
    if (wall.hour === 23 && wall.minute === 59 && wall.second === 59) {
      zone.value = z;
      date.value = new CalendarDate(wall.year, wall.month, wall.day);
      customTime.value = false;
      time.value = END_OF_DAY;
      return;
    }
  }
  const wall = parseAbsolute(iso, "UTC");
  zone.value = "utc";
  date.value = new CalendarDate(wall.year, wall.month, wall.day);
  customTime.value = true;
  time.value = new Time(wall.hour, wall.minute, wall.second);
}
load(model.value);

// The numbers on screen are read in the chosen zone; switching it moves the moment, which the line below shows.
watch([date, time, customTime, zoneName], () => {
  if (!date.value) {
    model.value = null;
    return;
  }
  const t = customTime.value ? time.value : END_OF_DAY;
  const { year, month, day } = date.value;
  model.value = toZoned(new CalendarDateTime(year, month, day, t.hour, t.minute, t.second), zoneName.value).toDate().toISOString();
});


function onDate(value: unknown) {
  date.value = value instanceof CalendarDate ? value : undefined;
}

function onTime(value: unknown) {
  if (value instanceof Time) time.value = value;
}

// The calendar picks a day and closes.
const calendarOpen = ref(false);
const calendarDay = computed({
  get: () => date.value,
  set: (value) => {
    if (!value) return;
    date.value = new CalendarDate(value.year, value.month, value.day);
    calendarOpen.value = false;
  },
});
const minDay = computed(() => today(zoneName.value));

const timeOpen = ref(false);
</script>

<template>
  <div class="flex flex-col gap-2">
    <div class="flex flex-wrap items-center gap-2">
      <DateTimeField :model-value="date" :placeholder="today(zoneName)" granularity="day" aria-label="Codes expire on" @update:model-value="onDate">
        <template #trailing>
          <UPopover v-model:open="calendarOpen">
            <UButton color="neutral" variant="link" size="sm" icon="i-lucide-calendar" aria-label="Pick a day" class="px-0" />
            <template #content>
              <UCalendar v-model="calendarDay" :min-value="minDay" class="p-2" />
            </template>
          </UPopover>
        </template>
      </DateTimeField>

      <DateTimeField v-if="customTime" :model-value="time" time granularity="second" aria-label="Time" @update:model-value="onTime">
        <template #trailing>
          <UPopover v-model:open="timeOpen">
            <UButton color="neutral" variant="link" size="sm" icon="i-lucide-clock" aria-label="Pick a time" class="px-0" />
            <template #content>
              <TimeColumns v-model="time" :minute-step="5" class="w-52 p-2" />
            </template>
          </UPopover>
        </template>
      </DateTimeField>
      <span v-else class="text-sm text-muted">end of day, <span class="tabular-nums text-default">23:59:59</span></span>

      <USelect v-model="zone" :items="zones" aria-label="Time zone" class="w-48" />
    </div>

    <div class="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs">
      <UButton
        :label="customTime ? 'Use the end of the day' : 'Set a time'"
        :icon="customTime ? 'i-lucide-calendar-check' : 'i-lucide-clock'"
        color="neutral"
        variant="link"
        size="xs"
        class="px-0"
        @click="customTime = !customTime"
      />
      <UButton v-if="date" label="Codes don't expire" icon="i-lucide-x" color="neutral" variant="link" size="xs" class="px-0" @click="date = undefined" />
    </div>

    <p v-if="model" class="text-xs text-muted">
      That is <span class="font-medium text-default">{{ formatTime(new Date(model), "precise") }}</span> your time.
    </p>
  </div>
</template>

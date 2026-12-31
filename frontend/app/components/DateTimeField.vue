<script setup lang="ts">
import type { CalendarDate, Time, ZonedDateTime } from "@internationalized/date";
import type { Component } from "vue";
import { DateFieldInput, DateFieldRoot, TimeFieldInput, TimeFieldRoot } from "reka-ui";

// DateTimeField is a typed date, date and time, or time, looking like the inputs of Nuxt UI. Unlike UInputDate it writes
// numbers with leading zeros (04/09/2027, 08:05:00) and always uses the 24-hour clock.
const props = withDefaults(
  defineProps<{
    // time is a time of day without a date.
    time?: boolean;
    // granularity is the smallest part to type: a date alone is "day".
    granularity?: "day" | "minute" | "second";
    placeholder?: ZonedDateTime | CalendarDate | Time;
    ariaLabel?: string;
  }>(),
  { time: false, granularity: "second", placeholder: undefined, ariaLabel: undefined },
);
const model = defineModel<ZonedDateTime | CalendarDate | Time | undefined>();

// The date and time roots take the same props, apart from the types of their values.
const root = computed<Component>(() => (props.time ? TimeFieldRoot : DateFieldRoot));
const input = computed(() => (props.time ? TimeFieldInput : DateFieldInput));

const padded = new Set(["day", "month", "hour", "minute", "second"]);

function content(part: string, value: string): string {
  const text = value.trim();
  return padded.has(part) && /^\d$/.test(text) ? `0${text}` : text;
}

function update(value: unknown) {
  model.value = (value ?? undefined) as ZonedDateTime | CalendarDate | Time | undefined;
}
</script>

<template>
  <component
    :is="root"
    v-slot="{ segments }"
    :model-value="model"
    :placeholder="placeholder"
    :granularity="granularity"
    :hour-cycle="24"
    hide-time-zone
    :aria-label="ariaLabel"
    class="group relative inline-flex items-center gap-0.5 rounded-md bg-default px-2.5 py-1.5 text-sm/5 text-highlighted ring ring-inset ring-accented outline-primary/25 transition-colors select-none has-focus-visible:outline-3 has-focus-visible:ring-primary"
    :class="$slots.trailing ? 'pe-9' : ''"
    @update:model-value="update"
  >
    <component
      :is="input"
      v-for="(segment, index) in segments"
      :key="`${segment.part}-${index}`"
      :part="segment.part"
      class="rounded-sm px-0.5 text-center tabular-nums outline-hidden data-[segment=literal]:px-0 transition-colors focus:bg-elevated data-placeholder:text-dimmed data-[segment=literal]:text-muted data-invalid:text-error"
    >
      {{ content(segment.part, segment.value) }}
    </component>
    <span v-if="$slots.trailing" class="absolute inset-y-0 end-0 flex items-center pe-2.5">
      <slot name="trailing" />
    </span>
  </component>
</template>

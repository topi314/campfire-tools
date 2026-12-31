<script setup lang="ts">
// LocalTime shows a time in the time zone and clock style of the user's settings, or of the device.
const props = withDefaults(
  defineProps<{
    value: string | null | undefined;
    // relative: "Today at 18:00"; date: "Mar 3, 2026"; datetime: "Mar 3, 2026, 18:00"; precise: "Mar 3, 2026, 18:00:00";
    // time: "18:00"
    format?: "relative" | "date" | "datetime" | "precise" | "time";
  }>(),
  { format: "datetime" },
);

const { formatTime } = useTimeFormat();

const date = computed(() => (props.value ? new Date(props.value) : null));
const valid = computed(() => !!date.value && !Number.isNaN(date.value.getTime()) && date.value.getFullYear() > 1);
const text = computed(() => (valid.value ? formatTime(date.value!, props.format) : "—"));
const title = computed(() => (valid.value ? formatTime(date.value!, "datetime") : undefined));
</script>

<template>
  <time :datetime="valid ? value! : undefined" :title="title">{{ text }}</time>
</template>

<script setup lang="ts">
import type { HandoutSessionStatus } from "~/types/sessions";

// RewardsSessionStatus says whether a session hasn't started yet, runs or is over.
const props = defineProps<{ status: HandoutSessionStatus }>();

const badges = {
  upcoming: { label: "Upcoming", color: "info", icon: "i-lucide-calendar-clock" },
  active: { label: "Running", color: "success", icon: "i-lucide-radio" },
  paused: { label: "Paused", color: "warning", icon: "i-lucide-pause" },
  ended: { label: "Ended", color: "neutral", icon: "i-lucide-circle-stop" },
} as const;

const badge = computed(() => badges[props.status]);
</script>

<template>
  <UBadge :label="badge.label" :color="badge.color" :icon="badge.icon" variant="subtle" />
</template>

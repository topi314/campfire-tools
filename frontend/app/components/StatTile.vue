<script setup lang="ts">
// StatTile is one number with a label, like on the overview of a club.
defineProps<{
  label: string;
  value: string | number;
  icon?: string;
  hint?: string;
}>();
</script>

<template>
  <UCard :ui="{ body: 'sm:p-4' }">
    <div class="flex items-start justify-between gap-2">
      <p class="text-sm text-muted">{{ label }}</p>
      <UIcon v-if="icon" :name="icon" class="size-4 text-dimmed" />
    </div>
    <p class="mt-1 text-2xl font-semibold tabular">{{ typeof value === "number" ? value.toLocaleString() : value }}</p>
    <p v-if="hint" class="mt-0.5 text-xs text-dimmed">{{ hint }}</p>
  </UCard>
</template>

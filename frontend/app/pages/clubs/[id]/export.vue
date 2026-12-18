<script setup lang="ts">
// The export tab of a club: download the RSVPs of events picked from the club as CSV.
definePageMeta({ auth: true });

const route = useRoute();
const clubId = computed(() => String(route.params.id));
const prefill = computed(() => (typeof route.query.event === "string" ? route.query.event : undefined));
</script>

<template>
  <div class="flex flex-col gap-6">
    <UCard>
      <template #header>
        <h2 class="font-semibold">Check-in export</h2>
        <p class="text-sm text-muted">Download who accepted and checked in to events of the club as CSV.</p>
      </template>
      <ToolsExportForm :key="clubId" :club-id="clubId" :event="prefill" />
    </UCard>
  </div>
</template>

<script setup lang="ts">
useHead({ title: "Export" });

const route = useRoute();
const prefill = computed(() => (typeof route.query.event === "string" ? route.query.event : undefined));
</script>

<template>
  <AppPage title="Export" icon="i-lucide-file-down" narrow>
    <UCard>
      <template #header>
        <h2 class="font-semibold">Check-in export</h2>
        <p class="text-sm text-muted">Download who accepted and checked in to events as CSV, for spreadsheets and other tools.</p>
      </template>
      <ToolsExportForm :event="prefill" />
    </UCard>
  </AppPage>
</template>

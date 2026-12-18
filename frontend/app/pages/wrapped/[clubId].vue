<script setup lang="ts">
import type { WrappedData } from "~/types/wrapped";

// The editor takes the whole window, without the sidebar.
definePageMeta({ auth: true, layout: false });

const route = useRoute();
const clubId = computed(() => String(route.params.clubId));
const year = computed(() => Number(route.query.year) || undefined);

const { data, error } = await useAsyncData(
  () => `wrapped-editor-${clubId.value}-${year.value ?? ""}`,
  () => api<WrappedData>(`/clubs/${encodeURIComponent(clubId.value)}/wrapped/data`, { query: { year: year.value, only_ca: "true" } }),
  { lazy: true, watch: [clubId, year] },
);

watch(
  error,
  (e) => {
    if (e && errorStatus(e) === 404) {
      showError({ statusCode: 404, statusMessage: "Club not found" });
    }
  },
  { immediate: true },
);

useHead({ title: () => (data.value ? `${data.value.club.name} - Wrapped ${data.value.year}` : "Wrapped") });
</script>

<template>
  <div>
    <WrappedEditor v-if="data" :key="`${data.club.id}-${data.year}`" :data="data" />
    <div v-else class="flex min-h-dvh items-center justify-center p-6">
      <div v-if="error" class="flex max-w-md flex-col items-center gap-4">
        <UAlert color="error" variant="subtle" icon="i-lucide-circle-alert" title="Could not load the club's numbers" :description="errorMessage(error)" />
        <UButton :to="`/clubs/${encodeURIComponent(clubId)}`" icon="i-lucide-arrow-left" label="Back to the club" color="neutral" variant="outline" />
      </div>
      <div v-else class="flex flex-col items-center gap-3 text-muted">
        <UIcon name="i-lucide-loader-circle" class="size-8 animate-spin" />
        <span class="text-sm">Counting the club's year…</span>
      </div>
    </div>
  </div>
</template>

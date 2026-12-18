<script setup lang="ts">
import type { ChecklistSummary } from "~/types/tools";

// The share link of a checklist. Opening it after login gives access to the checklist.
definePageMeta({ auth: true });
useHead({ title: "Open checklist" });

const route = useRoute();
const token = String(route.params.token);
const failure = ref("");

onMounted(async () => {
  try {
    const checklist = await api<ChecklistSummary>(`/checklists/${token}/join`, { method: "POST" });
    await navigateTo(`/checklists/${checklist.token}`, { replace: true });
  } catch (error) {
    failure.value = errorStatus(error) === 404 ? "This checklist doesn't exist anymore." : errorMessage(error);
  }
});
</script>

<template>
  <AppPage title="Checklist" icon="i-lucide-list-checks" narrow>
    <UEmpty
      v-if="failure"
      icon="i-lucide-list-x"
      title="Could not open the checklist"
      :description="failure"
      :actions="[{ label: 'Back to checklists', to: '/checklists', color: 'neutral', variant: 'outline' }]"
      class="py-16"
    />
    <div v-else class="flex flex-col items-center gap-3 py-16 text-muted">
      <UIcon name="i-lucide-loader-circle" class="size-8 animate-spin" />
      <p>Opening the checklist…</p>
    </div>
  </AppPage>
</template>

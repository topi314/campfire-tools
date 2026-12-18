<script setup lang="ts">
// The checklist tab of a club: create a checklist with events picked from the club.
definePageMeta({ auth: true });

const route = useRoute();
const clubId = computed(() => String(route.params.id));
</script>

<template>
  <div class="flex flex-col gap-6">
    <UCard>
      <template #header>
        <div class="flex flex-wrap items-start justify-between gap-2">
          <div>
            <h2 class="font-semibold">New checklist</h2>
            <p class="text-sm text-muted">Tick off who got their reward, together with your co-hosts.</p>
          </div>
          <UButton to="/checklists" label="All checklists" icon="i-lucide-list-checks" color="neutral" variant="outline" size="sm" />
        </div>
      </template>
      <ToolsChecklistForm :key="clubId" :club-id="clubId" />
    </UCard>
  </div>
</template>

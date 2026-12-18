<script setup lang="ts">
import type { ChecklistSummary } from "~/types/tools";

definePageMeta({ auth: true });
useHead({ title: "Checklists" });

const { data: checklists, status } = await useAsyncData("checklists", () => api<ChecklistSummary[]>("/checklists"), { default: () => [], lazy: true });
</script>

<template>
  <AppPage title="Checklists" icon="i-lucide-list-checks">
    <div class="grid items-start gap-6 xl:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
      <UCard>
        <template #header>
          <h2 class="font-semibold">New checklist</h2>
          <p class="text-sm text-muted">Tick off who got their reward, together with your co-hosts.</p>
        </template>
        <ToolsChecklistForm />
      </UCard>

      <UCard :ui="{ body: 'p-0 sm:p-0' }">
        <template #header>
          <div class="flex items-center justify-between">
            <h2 class="font-semibold">Your checklists</h2>
            <UBadge v-if="checklists.length" :label="String(checklists.length)" variant="subtle" color="neutral" />
          </div>
        </template>
        <div v-if="status === 'pending' && !checklists.length" class="flex flex-col gap-3 p-4">
          <USkeleton v-for="i in 4" :key="i" class="h-12 w-full" />
        </div>
        <UEmpty v-else-if="!checklists.length" icon="i-lucide-list-checks" title="No checklists yet" description="Your checklists and the ones shared with you show up here." class="py-10" />
        <ul v-else class="divide-y divide-default">
          <li v-for="checklist in checklists" :key="checklist.token">
            <NuxtLink :to="`/checklists/${checklist.token}`" class="flex items-center gap-3 px-4 py-3 transition hover:bg-elevated/50">
              <div class="min-w-0 flex-1">
                <p class="truncate font-medium">{{ checklist.title }}</p>
                <p class="text-xs text-muted"><LocalTime :value="checklist.createdAt" format="relative" /></p>
                <UProgress
                  :model-value="checklist.received"
                  :max="Math.max(checklist.total, 1)"
                  size="xs"
                  :color="checklist.total && checklist.received === checklist.total ? 'success' : 'primary'"
                  class="mt-2"
                />
              </div>
              <span class="shrink-0 text-sm tabular text-muted">
                <span class="font-medium text-default">{{ checklist.received }}</span> / {{ checklist.total }}
              </span>
              <UIcon name="i-lucide-chevron-right" class="text-dimmed" />
            </NuxtLink>
          </li>
        </ul>
      </UCard>
    </div>
  </AppPage>
</template>

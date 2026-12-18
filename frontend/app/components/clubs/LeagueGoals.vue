<script setup lang="ts">
import type { EventsFilterOptions, LeagueGoals } from "~/types/clubs";

// LeagueGoals shows how far a quarter got towards the old league goals. The quarter is in the URL.
const props = defineProps<{ clubId: string }>();

const route = useRoute();
const router = useRouter();
const { filter } = useEventsFilter();

const quarter = computed({
  get: () => (typeof route.query.quarter === "string" ? route.query.quarter : ""),
  set: (value: string) => router.replace({ query: { ...route.query, quarter: value || undefined } }),
});

// Like before, the goals follow the creator and the category of the filter, but not its dates.
const query = computed(() => ({
  quarter: quarter.value || undefined,
  creator: filter.value.creator || undefined,
  category: filter.value.category || undefined,
}));

const { data, pending, error } = useAsyncData(
  () => `club-league-goals-${props.clubId}`,
  () => api<LeagueGoals>(`/clubs/${props.clubId}/stats/league-goals`, { query: query.value }),
  { watch: [query], lazy: true },
);

const { data: options } = useAsyncData(() => `club-filters-${props.clubId}`, () => api<EventsFilterOptions>(`/clubs/${props.clubId}/filters`), {
  lazy: true,
});
const quarterItems = computed(() => options.value?.quarters.map((q) => ({ label: q.name, value: q.value })) ?? []);
const selected = computed({
  get: () => quarter.value || data.value?.quarter,
  set: (value: string | undefined) => (quarter.value = value ?? ""),
});
</script>

<template>
  <div class="flex flex-col gap-5">
    <UAlert v-if="error" color="error" variant="subtle" icon="i-lucide-circle-alert" title="Could not load the league goals" :description="errorMessage(error)" />

    <div class="flex flex-wrap items-end gap-4">
      <UFormField label="Quarter" size="sm">
        <USelect v-model="selected" :items="quarterItems" icon="i-lucide-calendar-range" class="w-36" />
      </UFormField>
      <div v-if="data" class="min-w-48 flex-1">
        <div class="mb-1 flex justify-between text-xs text-muted tabular">
          <span>Day {{ data.daysElapsed }} of {{ data.days }}</span>
          <span>{{ countLabel(data.daysRemaining, "day") }} left</span>
        </div>
        <UProgress :model-value="data.daysElapsedPercent" color="neutral" />
      </div>
    </div>

    <div v-if="pending && !data" class="flex flex-col gap-2">
      <USkeleton v-for="i in 5" :key="i" class="h-8" />
    </div>

    <template v-else-if="data">
      <div class="grid grid-cols-2 gap-3">
        <StatTile label="CA check-ins" :value="data.totalCheckIns" icon="i-lucide-map-pin-check" />
        <StatTile label="Projected by the end" :value="data.projectedCheckIns" icon="i-lucide-trending-up" />
      </div>

      <div class="overflow-x-auto">
        <table class="w-full text-sm">
          <thead class="border-b border-default text-left text-muted">
            <tr>
              <th class="py-2 pr-4 font-medium">League</th>
              <th class="py-2 pr-4 text-right font-medium">Goal</th>
              <th class="w-1/2 py-2 pr-4 font-medium">Progress</th>
              <th class="py-2 text-center font-medium">On track</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-default">
            <tr v-for="goal in data.goals" :key="goal.name">
              <td class="py-2 pr-4 whitespace-nowrap text-highlighted">{{ goal.name }}</td>
              <td class="py-2 pr-4 text-right tabular">{{ goal.goal.toLocaleString() }}</td>
              <td class="py-2 pr-4">
                <div class="flex items-center gap-2">
                  <UProgress :model-value="goal.progress" :color="goal.progress >= 100 ? 'success' : 'primary'" size="sm" class="flex-1" />
                  <span class="w-10 text-right text-xs text-muted tabular">{{ checkInRateText(goal.progress) }}</span>
                </div>
              </td>
              <td class="py-2 text-center">
                <UIcon
                  :name="goal.projection ? 'i-lucide-circle-check' : 'i-lucide-circle-minus'"
                  :class="goal.projection ? 'text-success' : 'text-dimmed'"
                  class="size-5"
                  :aria-label="goal.projection ? 'On track' : 'Not on track'"
                />
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <div v-if="data.biggestEvent" class="flex flex-col gap-2">
        <p class="text-sm text-muted">The biggest event of the quarter:</p>
        <NuxtLink :to="`/events/${data.biggestEvent.id}`" class="group flex items-center gap-3 rounded-md border border-default p-2 hover:bg-elevated/60">
          <ClubsEventCover :cover-photo-url="data.biggestEvent.coverPhotoUrl" :name="data.biggestEvent.name" />
          <span class="min-w-0 flex-1 truncate font-medium text-highlighted group-hover:text-primary">{{ data.biggestEvent.name }}</span>
          <span class="text-sm tabular">{{ countLabel(data.biggestEvent.checkIns, "check-in") }}</span>
        </NuxtLink>
        <UAlert
          v-if="data.biggestEvent.checkIns < data.minBiggestEventCheckIns"
          color="warning"
          variant="subtle"
          icon="i-lucide-triangle-alert"
          :title="`Great League and above need an event with at least ${data.minBiggestEventCheckIns} check-ins.`"
        />
      </div>
    </template>
  </div>
</template>

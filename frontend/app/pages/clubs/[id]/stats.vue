<script setup lang="ts">
import type { TableColumn } from "@nuxt/ui";
import type { ClubStats, DigitalCodes, EventCategoryStats } from "~/types/clubs";

definePageMeta({ auth: true });

const route = useRoute();
const router = useRouter();
const clubId = computed(() => String(route.params.id));
const club = inject(clubKey, ref(null));
useHead({ title: () => `Stats · ${club.value?.name ?? "Club"}` });

const { params, active } = useEventsFilter();

const { data: stats, pending, error, refresh } = await useAsyncData(
  () => `club-stats-${clubId.value}`,
  () => api<ClubStats>(`/clubs/${clubId.value}/stats`, { query: params.value }),
  { watch: [params], lazy: true },
);

// Digital codes don't follow the filter, so they load once.
const {
  data: codes,
  pending: codesPending,
  error: codesError,
} = await useAsyncData(() => `club-digital-codes-${clubId.value}`, () => api<DigitalCodes>(`/clubs/${clubId.value}/stats/digital-codes`), { lazy: true });

// Months without events are in the chart too, so gaps show.
const months = computed(() => {
  const list = stats.value?.months ?? [];
  if (!list.length) return [];
  const byMonth = new Map(list.map((m) => [m.month, m]));
  const [firstYear, firstMonth] = list[0]!.month.split("-").map(Number) as [number, number];
  const [lastYear, lastMonth] = list[list.length - 1]!.month.split("-").map(Number) as [number, number];
  const result: { label: string; accepted: number; checkIns: number; events: number }[] = [];
  let y = firstYear;
  let m = firstMonth;
  while (y < lastYear || (y === lastYear && m <= lastMonth)) {
    const key = `${y}-${String(m).padStart(2, "0")}`;
    const month = byMonth.get(key);
    result.push({ label: monthLabel(key), accepted: month?.accepted ?? 0, checkIns: month?.checkIns ?? 0, events: month?.events ?? 0 });
    m++;
    if (m > 12) {
      m = 1;
      y++;
    }
  }
  return result;
});

const categorySorting = ref<{ id: string; desc: boolean }[]>([]);
const categoryColumns: TableColumn<EventCategoryStats>[] = [
  { accessorKey: "name", header: clubsSortHeader("Category"), footer: "Total" },
  { accessorKey: "events", header: clubsSortHeader("Events", { align: "right", numeric: true }), meta: numberColumnMeta },
  { accessorKey: "accepted", header: clubsSortHeader("Accepted", { align: "right", numeric: true }), meta: { class: { th: "text-right hidden sm:table-cell", td: "text-right tabular hidden sm:table-cell" } } },
  { accessorKey: "checkIns", header: clubsSortHeader("Check-ins", { align: "right", numeric: true }), meta: numberColumnMeta },
  { accessorKey: "checkInRate", header: clubsSortHeader("Rate", { align: "right", numeric: true }), meta: { class: { th: "text-right hidden sm:table-cell", td: "text-right tabular hidden sm:table-cell" } } },
  { accessorKey: "totalCheckInRate", header: clubsSortHeader("Share", { numeric: true }), meta: { class: { th: "w-40", td: "w-40" } } },
];

// categoryLink shows the events of a category, with the rest of the filter.
function categoryLink(category: string) {
  return { path: `/clubs/${clubId.value}/events`, query: { ...params.value, category } };
}

const leagueOpen = computed({
  get: () => route.query.league === "open",
  set: (open: boolean) => router.replace({ query: { ...route.query, league: open ? "open" : undefined } }),
});
</script>

<template>
  <div class="flex flex-col gap-6">
    <ClubsEventFilters :club-id="clubId" />

    <UAlert v-if="error" color="error" variant="subtle" icon="i-lucide-circle-alert" title="Could not load the stats" :description="errorMessage(error)">
      <template #actions>
        <UButton label="Try again" color="error" variant="outline" size="sm" @click="refresh()" />
      </template>
    </UAlert>

    <div class="grid grid-cols-2 gap-3 lg:grid-cols-4">
      <template v-if="stats">
        <StatTile label="Events" :value="stats.total.events" icon="i-lucide-calendar" />
        <StatTile label="Check-ins" :value="stats.total.checkIns" icon="i-lucide-map-pin-check" />
        <StatTile label="Accepted" :value="stats.total.accepted" icon="i-lucide-user-check" />
        <StatTile label="Check-in rate" :value="checkInRateText(stats.total.checkInRate)" icon="i-lucide-percent" />
      </template>
      <template v-else>
        <USkeleton v-for="i in 4" :key="i" class="h-24 rounded-lg" />
      </template>
    </div>

    <UCard>
      <template #header>
        <h2 class="font-semibold">Check-ins per month</h2>
        <p class="text-sm text-muted">Everybody who accepted, and who of them checked in.</p>
      </template>
      <USkeleton v-if="!stats" class="h-64" />
      <UEmpty v-else-if="!months.length" icon="i-lucide-chart-line" title="No events found" :description="active ? 'Try another filter.' : undefined" variant="naked" />
      <ClubsBarChart
        v-else
        :data="months"
        index="label"
        :series="[
          { key: 'accepted', label: 'Accepted', class: 'bg-neutral-300 dark:bg-neutral-600' },
          { key: 'checkIns', label: 'Check-ins', class: 'bg-primary' },
        ]"
        :height="256"
      />
    </UCard>

    <UCard :ui="{ body: 'p-0 sm:p-0' }">
      <template #header>
        <h2 class="font-semibold">Event categories</h2>
        <p class="text-sm text-muted">Accepted and check-ins by kind of event. Share is the part of all check-ins.</p>
      </template>
      <UTable
        v-model:sorting="categorySorting"
        :data="stats?.categories ?? []"
        :columns="categoryColumns"
        :loading="pending"
        :ui="{ tfoot: 'bg-elevated', td: 'py-2' }"
      >
        <template #name-cell="{ row }">
          <NuxtLink :to="categoryLink(row.original.name)" class="font-medium text-highlighted hover:text-primary">
            {{ row.original.name }}
          </NuxtLink>
        </template>
        <template #checkInRate-cell="{ row }">{{ checkInRateText(row.original.checkInRate) }}</template>
        <template #totalCheckInRate-cell="{ row }">
          <div class="flex items-center gap-2">
            <UProgress :model-value="row.original.totalCheckInRate" size="sm" class="flex-1" />
            <span class="w-12 text-right text-xs text-muted tabular">{{ checkInRateText(row.original.totalCheckInRate) }}</span>
          </div>
        </template>
        <template #events-footer>
          <span class="font-semibold">{{ stats?.total.events.toLocaleString() }}</span>
        </template>
        <template #accepted-footer>
          <span class="font-semibold">{{ stats?.total.accepted.toLocaleString() }}</span>
        </template>
        <template #checkIns-footer>
          <span class="font-semibold">{{ stats?.total.checkIns.toLocaleString() }}</span>
        </template>
        <template #checkInRate-footer>
          <span class="font-semibold">{{ stats ? checkInRateText(stats.total.checkInRate) : "" }}</span>
        </template>
        <template #empty>
          <UEmpty icon="i-lucide-tags" title="No events found" :description="active ? 'Try another filter.' : undefined" variant="naked" />
        </template>
      </UTable>
    </UCard>

    <UCard :ui="{ body: 'p-0 sm:p-0' }">
      <template #header>
        <h2 class="font-semibold">Digital codes</h2>
        <p class="text-sm text-muted">
          The month is when the codes arrive. They are roughly 25% of the CA check-ins of the month before, at most 250. Not affected by the filter.
        </p>
      </template>
      <UAlert v-if="codesError" color="error" variant="subtle" icon="i-lucide-circle-alert" title="Could not load the digital codes" :description="errorMessage(codesError)" class="m-4" />
      <div v-else-if="codesPending && !codes" class="flex flex-col gap-2 p-4">
        <USkeleton v-for="i in 5" :key="i" class="h-8" />
      </div>
      <template v-else-if="codes">
        <div class="overflow-x-auto">
          <table class="w-full text-sm">
            <thead class="border-b border-default text-left text-muted">
              <tr>
                <th class="px-4 py-2.5 font-medium">Month</th>
                <th class="px-4 py-2.5 text-right font-medium">Check-ins</th>
                <th class="px-4 py-2.5 text-right font-medium">Codes</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-default">
              <tr v-for="month in codes.months" :key="month.date" :class="month.predictedCodes !== null ? 'bg-primary/5' : ''">
                <td class="px-4 py-2 whitespace-nowrap text-highlighted">
                  {{ monthLabel(month.date.slice(0, 7), "long") }}
                  <a v-if="month.noteMark" :href="`#digital-code-note-${month.noteMark}`" class="text-primary">
                    <sup>{{ month.noteMark }}</sup>
                  </a>
                  <UBadge v-if="month.predictedCodes !== null" label="So far" color="primary" variant="subtle" size="sm" class="ml-1" />
                </td>
                <td class="px-4 py-2 text-right tabular">
                  {{ month.checkIns.toLocaleString() }}
                  <span v-if="month.predictedCheckIns !== null" class="block text-xs text-muted">≈ {{ month.predictedCheckIns.toLocaleString() }} expected</span>
                </td>
                <td class="px-4 py-2 text-right tabular font-medium text-highlighted">
                  {{ month.codes.toLocaleString() }}
                  <span v-if="month.predictedCodes !== null" class="block text-xs font-normal text-muted">≈ {{ month.predictedCodes.toLocaleString() }} expected</span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <ol v-if="codes.notes.length" class="flex flex-col gap-1 border-t border-default px-4 py-3 text-xs text-muted">
          <li v-for="note in codes.notes" :id="`digital-code-note-${note.mark}`" :key="note.mark">
            <sup class="text-primary">{{ note.mark }}</sup> {{ note.text }}
          </li>
        </ol>
      </template>
    </UCard>

    <UCard :ui="{ body: leagueOpen ? undefined : 'hidden' }">
      <template #header>
        <button type="button" class="flex w-full items-center justify-between gap-2 text-left" :aria-expanded="leagueOpen" @click="leagueOpen = !leagueOpen">
          <div>
            <h2 class="font-semibold">Old league goals</h2>
            <p class="text-sm text-muted">Progress of a quarter towards the old league goals, counting CA events.</p>
          </div>
          <UIcon name="i-lucide-chevron-down" class="size-5 shrink-0 text-muted transition-transform" :class="leagueOpen ? 'rotate-180' : ''" />
        </button>
      </template>
      <ClubsLeagueGoals v-if="leagueOpen" :club-id="clubId" />
    </UCard>
  </div>
</template>

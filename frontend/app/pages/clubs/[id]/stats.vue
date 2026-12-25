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

// The months of the chart: the last 12 by default, all, or a range like "2025-01..2025-06". The dates of the filter go
// before it, then the chart has exactly those.
const LAST_12 = "last-12";
const ALL = "all";
const CUSTOM = "custom";

const monthKey = (date: Date) => `${date.getUTCFullYear()}-${String(date.getUTCMonth() + 1).padStart(2, "0")}`;
function addMonths(month: string, count: number): string {
  const [year, m] = month.split("-").map(Number) as [number, number];
  return monthKey(new Date(Date.UTC(year, m - 1 + count, 1)));
}
const thisMonth = monthKey(new Date());

const filteredByDate = computed(() => !!(params.value.from || params.value.to));
const firstMonth = computed(() => stats.value?.months[0]?.month ?? thisMonth);
// Planned events can be after this month.
const lastMonth = computed(() => {
  const last = stats.value?.months.at(-1)?.month ?? thisMonth;
  return last > thisMonth ? last : thisMonth;
});

const customRange = computed(() => {
  const [, from, to] = /^(\d{4}-(?:0[1-9]|1[0-2]))\.\.(\d{4}-(?:0[1-9]|1[0-2]))$/.exec(String(route.query.months ?? "")) ?? [];
  return from && to && from <= to ? { from, to } : null;
});
function setMonths(value: string | undefined) {
  router.replace({ query: { ...route.query, months: value } });
}
const last12 = computed(() => {
  const from = addMonths(thisMonth, -11);
  return { from: from > firstMonth.value ? from : firstMonth.value, to: lastMonth.value };
});
const range = computed({
  get: () => (customRange.value ? CUSTOM : route.query.months === ALL ? ALL : LAST_12),
  set: (value: string) => setMonths(value === ALL ? ALL : value === CUSTOM ? `${last12.value.from}..${last12.value.to}` : undefined),
});
const rangeItems = [
  { value: LAST_12, label: "Last 12 months" },
  { value: ALL, label: "All time" },
  { value: CUSTOM, label: "Custom range" },
];
// Newest first, that's what is picked most.
const monthItems = computed(() => {
  const items: { value: string; label: string }[] = [];
  for (let month = lastMonth.value; month >= firstMonth.value; month = addMonths(month, -1)) items.push({ value: month, label: monthLabel(month) });
  return items;
});
// A start after the end moves the end along, and the other way around.
const customFrom = computed({
  get: () => customRange.value?.from,
  set: (from) => from && setMonths(`${from}..${customRange.value && customRange.value.to > from ? customRange.value.to : from}`),
});
const customTo = computed({
  get: () => customRange.value?.to,
  set: (to) => to && setMonths(`${customRange.value && customRange.value.from < to ? customRange.value.from : to}..${to}`),
});

// Months without events are in the chart too, so gaps show.
const months = computed(() => {
  const list = stats.value?.months ?? [];
  if (!list.length) return [];
  let { from, to } = { from: firstMonth.value, to: list.at(-1)!.month };
  if (!filteredByDate.value && range.value === LAST_12) ({ from, to } = last12.value);
  if (!filteredByDate.value && customRange.value) {
    // Links can name any month, but there is nothing outside of the club's.
    from = customRange.value.from > firstMonth.value ? customRange.value.from : firstMonth.value;
    to = customRange.value.to < lastMonth.value ? customRange.value.to : lastMonth.value;
  }
  const byMonth = new Map(list.map((m) => [m.month, m]));
  const result: { label: string; short: string; year: string; accepted: number; checkIns: number; events: number }[] = [];
  for (let key = from; key <= to; key = addMonths(key, 1)) {
    const month = byMonth.get(key);
    result.push({ ...monthAxis(key), accepted: month?.accepted ?? 0, checkIns: month?.checkIns ?? 0, events: month?.events ?? 0 });
  }
  return result;
});
const hasMonths = computed(() => months.value.some((month) => month.events > 0));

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
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div>
            <h2 class="font-semibold">Check-ins per month</h2>
            <p class="text-sm text-muted">Everybody who accepted, and who of them checked in.{{ filteredByDate ? " Shows the dates of the filter." : "" }}</p>
          </div>
          <div v-if="stats?.months.length && !filteredByDate" class="flex w-full flex-wrap items-center gap-2 sm:w-auto">
            <USelect v-model="range" :items="rangeItems" size="sm" icon="i-lucide-calendar-range" aria-label="Months of the chart" class="w-full sm:w-44" />
            <div v-if="range === CUSTOM" class="flex w-full items-center gap-2 sm:w-auto">
              <USelect v-model="customFrom" :items="monthItems" size="sm" aria-label="First month" class="min-w-0 flex-1 sm:w-32" />
              <span class="text-sm text-muted">to</span>
              <USelect v-model="customTo" :items="monthItems" size="sm" aria-label="Last month" class="min-w-0 flex-1 sm:w-32" />
            </div>
          </div>
        </div>
      </template>
      <USkeleton v-if="!stats" class="h-64" />
      <UEmpty v-else-if="!stats.months.length" icon="i-lucide-chart-line" title="No events found" :description="active ? 'Try another filter.' : undefined" variant="naked" />
      <UEmpty
        v-else-if="!hasMonths"
        icon="i-lucide-chart-line"
        :title="range === LAST_12 ? 'No events in the last 12 months' : 'No events in these months'"
        :actions="[{ label: 'Show all time', color: 'neutral', variant: 'outline', onClick: () => setMonths(ALL) }]"
        variant="naked"
      />
      <ClubsBarChart
        v-else
        :data="months"
        index="label"
        short="short"
        group="year"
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

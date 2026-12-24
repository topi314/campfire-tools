<script setup lang="ts">
import type { TableColumn } from "@nuxt/ui";
import { getPaginationRowModel } from "@tanstack/vue-table";
import type { ClubEvents, TopEvent } from "~/types/clubs";

definePageMeta({ auth: true });

const route = useRoute();
const clubId = computed(() => String(route.params.id));
const club = inject(clubKey, ref(null));
useHead({ title: () => `Events · ${club.value?.name ?? "Club"}` });

const { params, active } = useEventsFilter();

const { data, pending, error, refresh } = await useAsyncData(
  () => `club-events-${clubId.value}`,
  () => api<ClubEvents>(`/clubs/${clubId.value}/events`, { query: params.value }),
  { watch: [params], lazy: true },
);

// The rank is by check-ins, the order the server sends.
const rows = computed(() => (data.value?.events ?? []).map((event, i) => ({ ...event, rank: i + 1 })));
type Row = TopEvent & { rank: number };

const { page, search, sorting } = useListState({ url: true, resetOn: () => JSON.stringify(params.value) });

const columns: TableColumn<Row>[] = [
  { accessorKey: "rank", header: "#", meta: { class: { th: "w-10", td: "text-muted tabular" } } },
  { accessorKey: "name", header: clubsSortHeader("Event"), footer: "Total" },
  { accessorKey: "time", header: clubsSortHeader("Date", { numeric: true }), meta: { class: { th: "hidden md:table-cell", td: "hidden md:table-cell whitespace-nowrap" } }, sortingFn: (a, b) => a.original.time.localeCompare(b.original.time) },
  { accessorKey: "accepted", header: clubsSortHeader("Accepted", { align: "right", numeric: true }), meta: { class: { th: "text-right hidden sm:table-cell", td: "text-right tabular hidden sm:table-cell" } } },
  { accessorKey: "checkIns", header: clubsSortHeader("Check-ins", { align: "right", numeric: true }), meta: numberColumnMeta },
  { accessorKey: "checkInRate", header: clubsSortHeader("Rate", { align: "right", numeric: true }), meta: numberColumnMeta },
];

const filtered = computed(() => {
  const q = search.value.trim().toLowerCase();
  return q ? rows.value.filter((e) => e.name.toLowerCase().includes(q) || e.category.toLowerCase().includes(q)) : rows.value;
});
const pagination = useTablePages(page, () => filtered.value.length);
</script>

<template>
  <div class="flex flex-col gap-6">
    <ClubsEventFilters :club-id="clubId" />

    <UAlert v-if="error" color="error" variant="subtle" icon="i-lucide-circle-alert" title="Could not load the events" :description="errorMessage(error)">
      <template #actions>
        <UButton label="Try again" color="error" variant="outline" size="sm" @click="refresh()" />
      </template>
    </UAlert>

    <div class="grid grid-cols-2 gap-3 lg:grid-cols-4">
      <template v-if="data">
        <StatTile label="Events" :value="data.totals.events" icon="i-lucide-calendar" />
        <StatTile label="Check-ins" :value="data.totals.checkIns" icon="i-lucide-map-pin-check" />
        <StatTile label="Accepted" :value="data.totals.accepted" icon="i-lucide-user-check" />
        <StatTile label="Check-in rate" :value="checkInRateText(data.totals.checkInRate)" icon="i-lucide-percent" />
      </template>
      <template v-else>
        <USkeleton v-for="i in 4" :key="i" class="h-24 rounded-lg" />
      </template>
    </div>

    <UCard :ui="{ body: 'p-0 sm:p-0' }">
      <template #header>
        <div class="flex flex-wrap items-center justify-between gap-3">
          <h2 class="font-semibold">Events <span v-if="data" class="text-muted font-normal tabular">({{ filtered.length.toLocaleString() }})</span></h2>
          <UInput v-model="search" icon="i-lucide-search" placeholder="Search events…" size="sm" class="w-full sm:w-64" />
        </div>
      </template>

      <UTable
        :key="page"
        v-model:sorting="sorting"
        v-model:pagination="pagination"
        :pagination-options="{ getPaginationRowModel: getPaginationRowModel(), autoResetPageIndex: false }"
        :data="filtered"
        :columns="columns"
        :loading="pending"
        sticky
        class="max-h-[70vh]"
        :ui="{ tfoot: 'bg-elevated', td: 'py-2' }"
      >
        <template #name-cell="{ row }">
          <NuxtLink :to="`/events/${row.original.id}`" class="group flex min-w-0 items-center gap-2.5">
            <ClubsEventCover :cover-photo-url="row.original.coverPhotoUrl" :club-avatar-url="row.original.clubAvatarUrl" :name="row.original.name" size="sm" />
            <div class="min-w-0">
              <div class="flex items-center gap-1">
                <span class="truncate font-medium text-highlighted group-hover:text-primary">{{ row.original.name }}</span>
                <ClubsCaBadge v-if="row.original.createdByCommunityAmbassador" />
              </div>
              <p class="truncate text-xs text-muted">
                <span class="md:hidden"><LocalTime :value="row.original.time" format="date" /> · </span>{{ row.original.category }}
              </p>
            </div>
          </NuxtLink>
        </template>
        <template #time-cell="{ row }">
          <LocalTime :value="row.original.time" format="date" />
        </template>
        <template #checkInRate-cell="{ row }">{{ checkInRateText(row.original.checkInRate) }}</template>
        <template #accepted-footer>
          <span class="font-semibold">{{ data?.totals.accepted.toLocaleString() }}</span>
        </template>
        <template #checkIns-footer>
          <span class="font-semibold">{{ data?.totals.checkIns.toLocaleString() }}</span>
        </template>
        <template #checkInRate-footer>
          <span class="font-semibold">{{ data ? checkInRateText(data.totals.checkInRate) : "" }}</span>
        </template>
        <template #empty>
          <UEmpty
            icon="i-lucide-calendar-x"
            :title="search ? 'No events match your search' : 'No events found'"
            :description="active ? 'Try another filter.' : 'Events of this club show up here once they are imported.'"
            variant="naked"
          />
        </template>
      </UTable>
      <ListPager v-model:page="page" :total="filtered.length" />
    </UCard>
  </div>
</template>

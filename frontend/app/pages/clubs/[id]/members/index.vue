<script setup lang="ts">
import type { TableColumn } from "@nuxt/ui";
import type { ClubMembers, TopMember } from "~/types/clubs";

definePageMeta({ auth: true });

const route = useRoute();
const clubId = computed(() => String(route.params.id));
const club = inject(clubKey, ref(null));
useHead({ title: () => `Members · ${club.value?.name ?? "Club"}` });

const { params, active } = useEventsFilter();

const { page, size, search, query, sorting, sort } = useListState({ url: true, resetOn: () => JSON.stringify(params.value) });
const request = computed(() => ({ ...params.value, page: page.value, size: size.value, q: query.value || undefined, sort: sort.value || undefined }));

const { data, pending, error, refresh } = await useAsyncData(
  () => `club-members-${clubId.value}`,
  () => api<ClubMembers>(`/clubs/${clubId.value}/members`, { query: request.value }),
  { watch: [request], lazy: true },
);
// The server sends another page when the one asked for doesn't exist.
watch(data, (value) => {
  if (value && !pending.value) page.value = value.page;
});

const columns: TableColumn<TopMember>[] = [
  { accessorKey: "rank", header: "#", meta: { class: { th: "w-10", td: "text-muted tabular" } } },
  {
    id: "name",
    accessorFn: (row) => (row.displayName || row.username).toLowerCase(),
    header: clubsSortHeader("Member"),
    footer: "Total",
  },
  { accessorKey: "accepted", header: clubsSortHeader("Accepted", { align: "right", numeric: true }), meta: numberColumnMeta },
  { id: "check-ins", accessorKey: "checkIns", header: clubsSortHeader("Check-ins", { align: "right", numeric: true }), meta: numberColumnMeta },
  { id: "rate", accessorKey: "checkInRate", header: clubsSortHeader("Rate", { align: "right", numeric: true }), meta: numberColumnMeta },
];
</script>

<template>
  <div class="flex flex-col gap-6">
    <ClubsEventFilters :club-id="clubId" />

    <UAlert v-if="error" color="error" variant="subtle" icon="i-lucide-circle-alert" title="Could not load the members" :description="errorMessage(error)">
      <template #actions>
        <UButton label="Try again" color="error" variant="outline" size="sm" @click="refresh()" />
      </template>
    </UAlert>

    <div class="grid grid-cols-2 gap-3 lg:grid-cols-4">
      <template v-if="data">
        <StatTile label="Members" :value="data.memberCount" icon="i-lucide-users" hint="Accepted at least one event" />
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
          <h2 class="font-semibold">Members <span v-if="data" class="text-muted font-normal tabular">({{ data.matches.toLocaleString() }})</span></h2>
          <UInput v-model="search" icon="i-lucide-search" placeholder="Search members…" size="sm" class="w-full sm:w-64" />
        </div>
      </template>

      <UTable
        :key="page"
        v-model:sorting="sorting"
        :sorting-options="{ manualSorting: true }"
        :data="data?.members ?? []"
        :columns="columns"
        :loading="pending"
        sticky
        class="max-h-[70vh]"
        :ui="{ tfoot: 'bg-elevated', td: 'py-2' }"
      >
        <template #name-cell="{ row }">
          <ClubsMemberLink :member="row.original" :club-id="clubId" />
        </template>
        <template #rate-cell="{ row }">{{ checkInRateText(row.original.checkInRate) }}</template>
        <template #accepted-footer>
          <span class="font-semibold">{{ data?.totals.accepted.toLocaleString() }}</span>
        </template>
        <template #check-ins-footer>
          <span class="font-semibold">{{ data?.totals.checkIns.toLocaleString() }}</span>
        </template>
        <template #rate-footer>
          <span class="font-semibold">{{ data ? checkInRateText(data.totals.checkInRate) : "" }}</span>
        </template>
        <template #empty>
          <UEmpty
            icon="i-lucide-users"
            :title="search ? 'No members match your search' : 'No members found'"
            :description="active ? 'Try another filter.' : 'Members show up here once they accept an event of this club.'"
            variant="naked"
          />
        </template>
      </UTable>
      <ListPager v-if="data" v-model:page="page" :total="data.matches" />
    </UCard>
  </div>
</template>

<script setup lang="ts">
import type { TableColumn } from "@nuxt/ui";
import type { ClubMembers, TopMember } from "~/types/clubs";

definePageMeta({ auth: true });

const route = useRoute();
const clubId = computed(() => String(route.params.id));
const club = inject(clubKey, ref(null));
useHead({ title: () => `Members · ${club.value?.name ?? "Club"}` });

const { params, active } = useEventsFilter();

const { data, pending, error, refresh } = await useAsyncData(
  () => `club-members-${clubId.value}`,
  () => api<ClubMembers>(`/clubs/${clubId.value}/members`, { query: params.value }),
  { watch: [params], lazy: true },
);

// The rank is by check-ins, the order the server sends.
const rows = computed(() => (data.value?.members ?? []).map((member, i) => ({ ...member, rank: i + 1 })));
type Row = TopMember & { rank: number };

const search = ref("");
const sorting = ref<{ id: string; desc: boolean }[]>([]);

const columns: TableColumn<Row>[] = [
  { accessorKey: "rank", header: "#", meta: { class: { th: "w-10", td: "text-muted tabular" } } },
  {
    id: "name",
    accessorFn: (row) => (row.displayName || row.username).toLowerCase(),
    header: clubsSortHeader("Member"),
    footer: "Total",
  },
  { accessorKey: "accepted", header: clubsSortHeader("Accepted", { align: "right", numeric: true }), meta: numberColumnMeta },
  { accessorKey: "checkIns", header: clubsSortHeader("Check-ins", { align: "right", numeric: true }), meta: numberColumnMeta },
  { accessorKey: "checkInRate", header: clubsSortHeader("Rate", { align: "right", numeric: true }), meta: numberColumnMeta },
];

const filtered = computed(() => {
  const q = search.value.trim();
  if (!q) return rows.value;
  return rows.value.filter((m) => m.id === q || scorePerson(q, m.displayName, m.username) >= 2000);
});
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
        <StatTile label="Members" :value="data.members.length" icon="i-lucide-users" hint="Accepted at least one event" />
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
          <h2 class="font-semibold">Members <span v-if="data" class="text-muted font-normal tabular">({{ filtered.length.toLocaleString() }})</span></h2>
          <UInput v-model="search" icon="i-lucide-search" placeholder="Search members…" size="sm" class="w-full sm:w-64" />
        </div>
      </template>

      <UTable
        v-model:sorting="sorting"
        :data="filtered"
        :columns="columns"
        :loading="pending"
        sticky
        class="max-h-[70vh]"
        :ui="{ tfoot: 'bg-elevated', td: 'py-2' }"
      >
        <template #name-cell="{ row }">
          <ClubsMemberLink :member="row.original" :club-id="clubId" />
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
            icon="i-lucide-users"
            :title="search ? 'No members match your search' : 'No members found'"
            :description="active ? 'Try another filter.' : 'Members show up here once they accept an event of this club.'"
            variant="naked"
          />
        </template>
      </UTable>
    </UCard>
  </div>
</template>

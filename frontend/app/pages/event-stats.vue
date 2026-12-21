<script setup lang="ts">
import type { EventStats, MetricGroup } from "~/types/members";

definePageMeta({ auth: true });
useHead({ title: "Event stats" });

const route = useRoute();
const router = useRouter();

function list(value: unknown): string[] {
  return (Array.isArray(value) ? value : [value]).filter((v): v is string => typeof v === "string" && v !== "");
}

// The selection is in the URL, so a comparison can be shared.
const eventKey = computed({
  get: () => (typeof route.query.event === "string" ? route.query.event : undefined),
  set: (value: string | undefined) => router.replace({ query: { ...route.query, event: value || undefined } }),
});
const clubIds = computed({
  get: () => list(route.query.club),
  set: (value: string[]) => router.replace({ query: { ...route.query, club: value.length ? value : undefined } }),
});

const query = computed(() => ({ event: eventKey.value, club: clubIds.value }));
const { data, pending, error, refresh } = await useAsyncData("event-stats", () => api<EventStats>("/event-stats", { query: query.value }), {
  watch: [query],
});

const eventItems = computed(() => data.value?.events.map((e) => ({ label: e.name, value: e.key, description: e.days.join(", ") })) ?? []);
const clubItems = computed(() => data.value?.clubs.map((c) => ({ label: c.name, value: c.id })) ?? []);

const result = computed(() => data.value?.result ?? null);

const chartData = computed(() =>
  (result.value?.combined.days ?? []).map((day) => ({ label: day.label, accepted: day.accepted.count, checkIns: day.checkIns.count })),
);

// The members behind a number open on the side.
const openGroup = ref<MetricGroup | null>(null);
const groupOpen = computed({
  get: () => !!openGroup.value,
  set: (open: boolean) => {
    if (!open) openGroup.value = null;
  },
});
const groupSearch = ref("");
const groupMembers = computed(() => {
  const members = openGroup.value?.members ?? [];
  const q = groupSearch.value.trim();
  return q ? members.filter((m) => scorePerson(q, m.displayName, m.username) >= 2000) : members;
});
function show(group: MetricGroup) {
  groupSearch.value = "";
  openGroup.value = group;
}

const whereSearch = ref("");
const whereOnlyMulti = ref(false);
const whereRows = computed(() => {
  const q = whereSearch.value.trim();
  return (result.value?.where ?? []).filter(
    (row) => (!whereOnlyMulti.value || row.multiClub) && (!q || scorePerson(q, row.member.displayName, row.member.username) >= 2000),
  );
});
</script>

<template>
  <AppPage title="Event stats" icon="i-lucide-chart-column">
    <UCard>
      <div class="flex flex-col gap-4 sm:flex-row sm:items-end">
        <UFormField label="Event" class="sm:w-80">
          <USelectMenu v-model="eventKey" :items="eventItems" value-key="value" placeholder="Pick an event" icon="i-lucide-calendar-days" class="w-full" />
        </UFormField>
        <UFormField label="Clubs" help="Pick one club, or more to compare them." class="flex-1">
          <USelectMenu
            v-model="clubIds"
            :items="clubItems"
            value-key="value"
            multiple
            placeholder="Pick clubs"
            icon="i-lucide-tent"
            :search-input="{ placeholder: 'Search clubs…' }"
            class="w-full"
          />
        </UFormField>
        <UButton v-if="clubIds.length" label="Clear" icon="i-lucide-x" color="neutral" variant="ghost" @click="clubIds = []" />
      </div>
    </UCard>

    <UAlert v-if="error" color="error" variant="subtle" icon="i-lucide-circle-alert" title="Could not load the event stats" :description="errorMessage(error)">
      <template #actions>
        <UButton label="Try again" color="error" variant="outline" size="sm" @click="refresh()" />
      </template>
    </UAlert>
    <UAlert v-for="message in data?.errors ?? []" :key="message" color="warning" variant="subtle" icon="i-lucide-triangle-alert" :title="message" />

    <UEmpty
      v-if="!result && !pending && !data?.errors.length"
      icon="i-lucide-chart-column"
      title="Compare a big event"
      description="Pick an event and at least one club to see who accepted and checked in on each day."
    />

    <div v-else-if="pending && !result" class="flex flex-col gap-3">
      <USkeleton class="h-64 rounded-lg" />
      <USkeleton class="h-40 rounded-lg" />
    </div>

    <template v-if="result">
      <div class="grid gap-6 lg:grid-cols-5">
        <UCard class="lg:col-span-3" :ui="{ body: 'p-0 sm:p-0' }">
          <template #header>
            <h2 class="font-semibold">
              {{ result.eventName }}
              <span class="font-normal text-muted">· {{ result.multiClub ? `${result.clubNames.length} clubs combined` : result.clubNames[0] }}</span>
            </h2>
            <p class="text-sm text-muted">Click a number to see the members.</p>
          </template>
          <table class="w-full text-sm">
            <thead class="border-b border-default text-left text-muted">
              <tr>
                <th class="px-4 py-2.5 font-medium">Day</th>
                <th class="px-4 py-2.5 text-right font-medium">Accepted</th>
                <th class="px-4 py-2.5 text-right font-medium">Check-ins</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-default">
              <tr v-for="day in result.combined.days" :key="day.label">
                <td class="px-4 py-1.5 text-highlighted">{{ day.label }}</td>
                <td class="px-4 py-1.5 text-right">
                  <UButton :label="day.accepted.count.toLocaleString()" variant="link" class="tabular" @click="show(day.accepted)" />
                </td>
                <td class="px-4 py-1.5 text-right">
                  <UButton :label="day.checkIns.count.toLocaleString()" variant="link" class="tabular" @click="show(day.checkIns)" />
                </td>
              </tr>
            </tbody>
            <tfoot class="border-t border-default bg-elevated/50 font-semibold">
              <tr>
                <td class="px-4 py-1.5">Overall, everybody once</td>
                <td class="px-4 py-1.5 text-right">
                  <UButton :label="result.combined.overall.accepted.count.toLocaleString()" variant="link" class="tabular font-semibold" @click="show(result.combined.overall.accepted)" />
                </td>
                <td class="px-4 py-1.5 text-right">
                  <UButton :label="result.combined.overall.checkIns.count.toLocaleString()" variant="link" class="tabular font-semibold" @click="show(result.combined.overall.checkIns)" />
                </td>
              </tr>
              <tr>
                <td class="px-4 py-1.5">Checked in on all days</td>
                <td />
                <td class="px-4 py-1.5 text-right">
                  <UButton :label="result.combined.attendedAll.count.toLocaleString()" variant="link" class="tabular font-semibold" @click="show(result.combined.attendedAll)" />
                </td>
              </tr>
            </tfoot>
          </table>
        </UCard>

        <UCard class="lg:col-span-2">
          <template #header>
            <h2 class="font-semibold">By day</h2>
          </template>
          <ClubsBarChart
            :data="chartData"
            index="label"
            :series="[
              { key: 'accepted', label: 'Accepted', class: 'bg-neutral-300 dark:bg-neutral-600' },
              { key: 'checkIns', label: 'Check-ins', class: 'bg-primary' },
            ]"
            :height="240"
          />
        </UCard>
      </div>

      <UCard v-if="result.multiClub && result.perClub" :ui="{ body: 'p-0 sm:p-0' }">
        <template #header>
          <h2 class="font-semibold">Check-ins per club</h2>
        </template>
        <div class="overflow-x-auto">
          <table class="w-full text-sm">
            <thead class="border-b border-default text-left text-muted">
              <tr>
                <th class="px-4 py-2.5 font-medium">Club</th>
                <th v-for="day in result.combined.days" :key="day.label" class="px-3 py-2.5 text-right font-medium whitespace-nowrap">{{ day.label }}</th>
                <th class="px-3 py-2.5 text-right font-medium">Overall</th>
                <th class="px-4 py-2.5 text-right font-medium whitespace-nowrap">All days</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-default">
              <tr v-for="club in result.perClub" :key="club.clubId">
                <td class="px-4 py-1.5">
                  <NuxtLink :to="`/clubs/${club.clubId}`" class="font-medium text-highlighted hover:text-primary">{{ club.name }}</NuxtLink>
                </td>
                <td v-for="day in club.days" :key="day.label" class="px-1 py-1.5 text-right">
                  <UButton :label="day.checkIns.count.toLocaleString()" variant="link" color="neutral" class="tabular" @click="show({ ...day.checkIns, title: `${club.name} · ${day.checkIns.title}` })" />
                </td>
                <td class="px-1 py-1.5 text-right">
                  <UButton :label="club.overall.checkIns.count.toLocaleString()" variant="link" color="neutral" class="tabular" @click="show({ ...club.overall.checkIns, title: `${club.name} · ${club.overall.checkIns.title}` })" />
                </td>
                <td class="px-3 py-1.5 text-right">
                  <UButton :label="club.attendedAll.count.toLocaleString()" variant="link" color="neutral" class="tabular" @click="show({ ...club.attendedAll, title: `${club.name} · ${club.attendedAll.title}` })" />
                </td>
              </tr>
            </tbody>
            <tfoot class="border-t border-default bg-elevated/50 font-semibold">
              <tr>
                <td class="px-4 py-1.5">Combined, everybody once</td>
                <td v-for="day in result.combined.days" :key="day.label" class="px-1 py-1.5 text-right">
                  <UButton :label="day.checkIns.count.toLocaleString()" variant="link" class="tabular font-semibold" @click="show(day.checkIns)" />
                </td>
                <td class="px-1 py-1.5 text-right">
                  <UButton :label="result.combined.overall.checkIns.count.toLocaleString()" variant="link" class="tabular font-semibold" @click="show(result.combined.overall.checkIns)" />
                </td>
                <td class="px-3 py-1.5 text-right">
                  <UButton :label="result.combined.attendedAll.count.toLocaleString()" variant="link" class="tabular font-semibold" @click="show(result.combined.attendedAll)" />
                </td>
              </tr>
            </tfoot>
          </table>
        </div>
      </UCard>

      <UCard v-if="result.multiClub" :ui="{ body: 'p-0 sm:p-0' }">
        <template #header>
          <div class="flex flex-wrap items-center justify-between gap-3">
            <div>
              <h2 class="font-semibold">Who checked in where <span class="font-normal text-muted tabular">({{ (result.where ?? []).length.toLocaleString() }})</span></h2>
              <p class="text-sm text-muted">Members who checked in at one of the clubs on any day.</p>
            </div>
            <div class="flex w-full flex-wrap items-center gap-3 sm:w-auto">
              <USwitch v-model="whereOnlyMulti" label="Only at more than one club" size="sm" />
              <UInput v-model="whereSearch" icon="i-lucide-search" placeholder="Search members…" size="sm" class="w-full sm:w-56" />
            </div>
          </div>
        </template>
        <div class="max-h-[70vh] overflow-auto">
          <table class="w-full text-sm">
            <thead class="sticky top-0 z-10 border-b border-default bg-default text-left text-muted">
              <tr>
                <th class="px-4 py-2.5 font-medium">Member</th>
                <th v-for="name in result.clubNames" :key="name" class="max-w-32 px-3 py-2.5 text-center font-medium">
                  <span class="line-clamp-2">{{ name }}</span>
                </th>
                <th class="px-4 py-2.5 text-right font-medium">Clubs</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-default">
              <tr v-for="row in whereRows" :key="row.member.id" :class="row.multiClub ? 'bg-primary/5' : ''">
                <td class="px-4 py-1.5"><ClubsMemberLink :member="row.member" compact /></td>
                <td v-for="(checked, i) in row.checkedIn" :key="i" class="px-3 py-1.5 text-center">
                  <UIcon v-if="checked" name="i-lucide-check" class="size-4 text-success" aria-label="Checked in" />
                </td>
                <td class="px-4 py-1.5 text-right tabular" :class="row.multiClub ? 'font-semibold text-primary' : ''">{{ row.clubCount }}</td>
              </tr>
              <tr v-if="!whereRows.length">
                <td :colspan="result.clubNames.length + 2" class="px-4 py-6 text-center text-muted">No check-ins found.</td>
              </tr>
            </tbody>
          </table>
        </div>
      </UCard>
    </template>

    <USlideover v-model:open="groupOpen" :title="openGroup?.title" :description="openGroup ? countLabel(openGroup.count, 'member') : undefined">
      <template #body>
        <div class="flex flex-col gap-3">
          <UInput v-model="groupSearch" icon="i-lucide-search" placeholder="Search members…" class="w-full" />
          <UEmpty v-if="!groupMembers.length" icon="i-lucide-users" title="No members" variant="naked" />
          <ul v-else class="flex flex-col gap-2.5">
            <li v-for="member in groupMembers" :key="member.id">
              <ClubsMemberLink :member="member" />
            </li>
          </ul>
        </div>
      </template>
    </USlideover>
  </AppPage>
</template>

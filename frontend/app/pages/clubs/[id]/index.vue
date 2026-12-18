<script setup lang="ts">
import type { ClubDetail, ClubOverview } from "~/types/clubs";

definePageMeta({ auth: true });

const route = useRoute();
const toast = useToast();
const { refresh: refreshPinned } = usePinnedClubs();
const club = inject(clubKey, ref(null));
const clubId = computed(() => String(route.params.id));

const { data: overview, pending, error, refresh } = await useAsyncData(
  () => `club-overview-${clubId.value}`,
  () => api<ClubOverview>(`/clubs/${clubId.value}/overview`),
  { lazy: true },
);

const latest = computed(() => overview.value?.events.slice(0, 6) ?? []);
const top = computed(() =>
  [...(overview.value?.events ?? [])].filter((e) => e.checkIns > 0).sort((a, b) => b.checkIns - a.checkIns || b.accepted - a.accepted).slice(0, 6),
);

// The check-ins of the last 12 months, also the months without events.
const months = computed(() => {
  const now = new Date();
  const result: { month: string; label: string; checkIns: number; events: number }[] = [];
  for (let i = 11; i >= 0; i--) {
    const date = new Date(now.getFullYear(), now.getMonth() - i, 1);
    const key = `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, "0")}`;
    result.push({ month: key, label: date.toLocaleDateString(undefined, { month: "short" }), checkIns: 0, events: 0 });
  }
  for (const event of overview.value?.events ?? []) {
    const date = new Date(event.time);
    const key = `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, "0")}`;
    const month = result.find((m) => m.month === key);
    if (month) {
      month.checkIns += event.checkIns;
      month.events++;
    }
  }
  return result;
});
const hasRecentCheckIns = computed(() => months.value.some((m) => m.checkIns > 0));

const saving = ref<"" | "pinned" | "autoEventImport">("");
async function save(field: "pinned" | "autoEventImport", value: boolean) {
  saving.value = field;
  try {
    club.value = await api<ClubDetail>(`/clubs/${clubId.value}`, { method: "PATCH", body: { [field]: value } });
    if (field === "pinned") await refreshPinned();
    toast.add({ title: "Settings saved", icon: "i-lucide-check", color: "success" });
  } catch (err) {
    toast.add({ title: "Could not save the settings", description: errorMessage(err), color: "error" });
  } finally {
    saving.value = "";
  }
}
</script>

<template>
  <div class="flex flex-col gap-6">
    <UAlert v-if="error" color="error" variant="subtle" icon="i-lucide-circle-alert" title="Could not load the overview" :description="errorMessage(error)">
      <template #actions>
        <UButton label="Try again" color="error" variant="outline" size="sm" @click="refresh()" />
      </template>
    </UAlert>

    <div class="grid grid-cols-2 gap-3 lg:grid-cols-4">
      <template v-if="overview">
        <StatTile label="Events" :value="overview.totals.events" icon="i-lucide-calendar" />
        <StatTile label="Check-ins" :value="overview.totals.checkIns" icon="i-lucide-map-pin-check" />
        <StatTile label="Accepted" :value="overview.totals.accepted" icon="i-lucide-user-check" hint="Said yes, with the ones who checked in" />
        <StatTile label="Check-in rate" :value="checkInRateText(overview.totals.checkInRate)" icon="i-lucide-percent" hint="Check-ins of everybody who accepted" />
      </template>
      <template v-else-if="pending">
        <USkeleton v-for="i in 4" :key="i" class="h-24 rounded-lg" />
      </template>
    </div>

    <div class="grid gap-6 lg:grid-cols-3">
      <UCard class="lg:col-span-2">
        <template #header>
          <div class="flex items-center justify-between gap-2">
            <div>
              <h2 class="font-semibold">Check-ins per month</h2>
              <p class="text-sm text-muted">The last 12 months</p>
            </div>
            <UButton label="More stats" trailing-icon="i-lucide-arrow-right" color="neutral" variant="ghost" size="sm" :to="`/clubs/${clubId}/stats`" />
          </div>
        </template>
        <USkeleton v-if="!overview" class="h-56" />
        <ClubsBarChart
          v-else-if="hasRecentCheckIns"
          :data="months"
          index="label"
          :series="[{ key: 'checkIns', label: 'Check-ins', class: 'bg-primary' }]"
          :height="224"
        />
        <UEmpty v-else icon="i-lucide-chart-column" title="No check-ins in the last 12 months" variant="naked" />
      </UCard>

      <UCard>
        <template #header>
          <h2 class="font-semibold">Details</h2>
        </template>
        <dl v-if="club" class="flex flex-col gap-3 text-sm">
          <div>
            <dt class="text-muted">Creator</dt>
            <dd class="mt-1">
              <ClubsMemberLink v-if="club.creator.id" :member="club.creator" :club-id="club.id" />
              <span v-else>—</span>
            </dd>
          </div>
          <div class="flex justify-between gap-2">
            <dt class="text-muted">Members</dt>
            <dd class="tabular">{{ club.members.toLocaleString() }}</dd>
          </div>
          <div v-if="club.address || club.mapUrl">
            <dt class="text-muted">{{ club.address ? "Address" : "Location" }}</dt>
            <dd class="mt-0.5">
              <ULink v-if="club.mapUrl" :to="club.mapUrl" target="_blank" class="inline-flex items-start gap-1 text-primary hover:underline">
                <UIcon name="i-lucide-map-pin" class="mt-0.5 size-4 shrink-0" />
                {{ club.address || "View on map" }}
              </ULink>
              <span v-else>{{ club.address }}</span>
            </dd>
          </div>
          <div class="flex justify-between gap-2">
            <dt class="text-muted">Imported</dt>
            <dd><LocalTime :value="club.importedAt" format="relative" /></dd>
          </div>
          <div v-if="club.lastAutoEventImportedAt && new Date(club.lastAutoEventImportedAt).getFullYear() > 1" class="flex justify-between gap-2">
            <dt class="text-muted">Last auto import</dt>
            <dd><LocalTime :value="club.lastAutoEventImportedAt" format="relative" /></dd>
          </div>
          <div class="flex justify-between gap-2">
            <dt class="text-muted">Club ID</dt>
            <dd class="flex min-w-0 items-center gap-1">
              <span class="truncate font-mono text-xs">{{ club.id }}</span>
              <CopyButton :value="club.id" size="xs" />
            </dd>
          </div>
        </dl>
      </UCard>
    </div>

    <div class="grid gap-6 lg:grid-cols-2">
      <UCard>
        <template #header>
          <div class="flex items-center justify-between gap-2">
            <h2 class="font-semibold">Latest events</h2>
            <UButton label="All events" trailing-icon="i-lucide-arrow-right" color="neutral" variant="ghost" size="sm" :to="{ path: `/clubs/${clubId}/events`, query: { sort: 'time' } }" />
          </div>
        </template>
        <div v-if="!overview" class="flex flex-col gap-3">
          <USkeleton v-for="i in 4" :key="i" class="h-10" />
        </div>
        <UEmpty v-else-if="!latest.length" icon="i-lucide-calendar-x" title="No events tracked yet" variant="naked" />
        <div v-else class="flex flex-col">
          <ClubsEventRow v-for="event in latest" :key="event.id" :event="event" />
        </div>
      </UCard>

      <UCard>
        <template #header>
          <div class="flex items-center justify-between gap-2">
            <h2 class="font-semibold">Most check-ins</h2>
            <UButton label="All events" trailing-icon="i-lucide-arrow-right" color="neutral" variant="ghost" size="sm" :to="`/clubs/${clubId}/events`" />
          </div>
        </template>
        <div v-if="!overview" class="flex flex-col gap-3">
          <USkeleton v-for="i in 4" :key="i" class="h-10" />
        </div>
        <UEmpty v-else-if="!top.length" icon="i-lucide-map-pin-off" title="No check-ins yet" variant="naked" />
        <div v-else class="flex flex-col">
          <ClubsEventRow v-for="event in top" :key="event.id" :event="event" />
        </div>
      </UCard>
    </div>

    <UCard v-if="club">
      <template #header>
        <h2 class="font-semibold">Settings</h2>
      </template>
      <div class="flex flex-col gap-4">
        <USwitch
          :model-value="club.pinned"
          :loading="saving === 'pinned'"
          label="Pinned"
          description="Keep this club at the top of your clubs and in the sidebar."
          @update:model-value="save('pinned', $event)"
        />
        <USwitch
          :model-value="club.autoEventImport"
          :loading="saving === 'autoEventImport'"
          label="Auto event import"
          description="Import new and updated events of this club regularly."
          @update:model-value="save('autoEventImport', $event)"
        />
      </div>
    </UCard>
  </div>
</template>

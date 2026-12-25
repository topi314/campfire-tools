<script setup lang="ts">
import type { MemberClubEvents, MemberDetail } from "~/types/members";

definePageMeta({ auth: true });

const route = useRoute();
const router = useRouter();
const memberId = computed(() => String(route.params.id));

const { data, error } = await useAsyncData(() => `member-${memberId.value}`, () => api<MemberDetail>(`/members/${memberId.value}`));

if (error.value) {
  const status = errorStatus(error.value);
  throw createError({ statusCode: status || 500, statusMessage: status === 404 ? "Member not found" : errorMessage(error.value), fatal: true });
}

const name = computed(() => data.value?.member.displayName || data.value?.member.username || memberId.value);
useHead({ title: () => name.value });

const tab = computed({
  get: () => (route.query.tab === "missed" ? "missed" : "checked-in"),
  set: (value: string) => router.replace({ query: { ...route.query, tab: value === "missed" ? value : undefined } }),
});
const tabs = computed(() => [
  { label: "Checked in", value: "checked-in", icon: "i-lucide-map-pin-check", badge: data.value?.totals.checkIns ?? 0 },
  { label: "Missed", value: "missed", icon: "i-lucide-map-pin-x", badge: data.value?.totals.missed ?? 0 },
]);

// The events of a club come newest first, so its first one is the latest.
const latest = (group: MemberClubEvents) => new Date(group.events[0]?.time ?? 0).getTime();
const byName = (a: MemberClubEvents, b: MemberClubEvents) => a.club.name.localeCompare(b.club.name, undefined, { sensitivity: "base", numeric: true });
const orders: Record<string, (a: MemberClubEvents, b: MemberClubEvents) => number> = {
  most: (a, b) => b.events.length - a.events.length,
  fewest: (a, b) => a.events.length - b.events.length,
  latest: (a, b) => latest(b) - latest(a),
  oldest: (a, b) => latest(a) - latest(b),
  name: byName,
  "-name": (a, b) => byName(b, a),
};
const sortItems = computed(() => {
  const what = tab.value === "missed" ? "missed" : "check-ins";
  return [
    { value: "most", label: `Most ${what}`, icon: "i-lucide-arrow-down-wide-narrow" },
    { value: "fewest", label: `Fewest ${what}`, icon: "i-lucide-arrow-up-narrow-wide" },
    { value: "latest", label: "Latest event first", icon: "i-lucide-calendar-arrow-down" },
    { value: "oldest", label: "Latest event last", icon: "i-lucide-calendar-arrow-up" },
    { value: "name", label: "Club name A–Z", icon: "i-lucide-arrow-down-a-z" },
    { value: "-name", label: "Club name Z–A", icon: "i-lucide-arrow-up-z-a" },
  ];
});
const sort = computed({
  get: () => (typeof route.query.sort === "string" && Object.hasOwn(orders, route.query.sort) ? route.query.sort : "most"),
  set: (value: string) => router.replace({ query: { ...route.query, sort: value === "most" ? undefined : value } }),
});
// Clubs that are equal are sorted by name.
const groups = computed(() =>
  [...((tab.value === "missed" ? data.value?.missed : data.value?.checkedIn) ?? [])].sort((a, b) => orders[sort.value]!(a, b) || byName(a, b)),
);

// A club with hundreds of events would push the other clubs far down, so each card starts with the latest ones.
const PREVIEW = 8;
const expanded = ref(new Set<string>());
function toggle(clubId: string) {
  const next = new Set(expanded.value);
  if (!next.delete(clubId)) next.add(clubId);
  expanded.value = next;
}
</script>

<template>
  <AppPage v-if="data" :title="name" icon="i-lucide-user">
    <template #leading>
      <UButton to="/members" icon="i-lucide-arrow-left" color="neutral" variant="ghost" aria-label="Back to members" />
    </template>

    <ClubsMemberHeader :member="data.member" :imported-at="data.member.importedAt" />

    <div class="grid grid-cols-2 gap-3 lg:grid-cols-4">
      <StatTile label="Check-ins" :value="data.totals.checkIns" icon="i-lucide-map-pin-check" />
      <StatTile label="Missed" :value="data.totals.missed" icon="i-lucide-map-pin-x" hint="Accepted, but didn't check in" />
      <StatTile label="Clubs" :value="data.totals.clubs ?? 0" icon="i-lucide-tent" />
      <StatTile label="Check-in rate" :value="checkInRateText(data.totals.checkInRate)" icon="i-lucide-percent" />
    </div>

    <div class="flex flex-wrap items-center justify-between gap-3">
      <UTabs v-model="tab" :items="tabs" :content="false" class="w-full sm:w-auto" />
      <USelect
        v-if="groups.length > 1"
        v-model="sort"
        :items="sortItems"
        :icon="sortItems.find((item) => item.value === sort)?.icon"
        aria-label="Sort the clubs"
        class="w-full sm:w-56"
      />
    </div>

    <UEmpty
      v-if="!groups.length"
      :icon="tab === 'missed' ? 'i-lucide-party-popper' : 'i-lucide-calendar-x'"
      :title="tab === 'missed' ? 'No missed events' : 'No check-ins yet'"
    />

    <!-- Two columns where each card keeps its own height: a long club doesn't leave a gap next to short ones. -->
    <div v-else class="gap-6 xl:columns-2">
      <UCard v-for="group in groups" :key="group.club.id" class="mb-6 break-inside-avoid">
        <template #header>
          <div class="flex items-center justify-between gap-3">
            <NuxtLink :to="`/clubs/${group.club.id}`" class="group flex min-w-0 items-center gap-2.5">
              <UAvatar :src="group.club.avatarUrl || '/default.png'" :alt="group.club.name" size="sm" />
              <span class="truncate font-semibold group-hover:text-primary">{{ group.club.name }}</span>
              <ClubsCaBadge v-if="group.club.createdByCommunityAmbassador" />
            </NuxtLink>
            <div class="flex shrink-0 items-center gap-2">
              <UBadge :label="countLabel(group.events.length, 'event')" color="neutral" variant="subtle" size="sm" />
              <UButton
                :to="`/clubs/${group.club.id}/members/${data.member.id}`"
                icon="i-lucide-arrow-right"
                color="neutral"
                variant="ghost"
                size="sm"
                :aria-label="`${name} in ${group.club.name}`"
              />
            </div>
          </div>
        </template>
        <div class="flex flex-col">
          <ClubsEventRow
            v-for="event in expanded.has(group.club.id) ? group.events : group.events.slice(0, PREVIEW)"
            :key="event.id"
            :event="event"
            category
            no-counts
          />
        </div>
        <template v-if="group.events.length > PREVIEW" #footer>
          <UButton
            :label="expanded.has(group.club.id) ? 'Show fewer' : `Show all ${group.events.length} events`"
            :trailing-icon="expanded.has(group.club.id) ? 'i-lucide-chevron-up' : 'i-lucide-chevron-down'"
            color="neutral"
            variant="ghost"
            size="sm"
            block
            @click="toggle(group.club.id)"
          />
        </template>
      </UCard>
    </div>
  </AppPage>
</template>

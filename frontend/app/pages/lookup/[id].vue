<script setup lang="ts">
import type { EventLookup, ToolMember } from "~/types/tools";

const route = useRoute();
const { user } = useAuth();

const id = computed(() => String(route.params.id));
const { data, error, status, refresh } = await useAsyncData(`lookup-${id.value}`, () => api<EventLookup>(`/lookup/${encodeURIComponent(id.value)}`));

useHead({ title: () => data.value?.event.name || "Event" });

const event = computed(() => data.value?.event);
const notFound = computed(() => !!error.value && errorStatus(error.value) === 404);

const eventStatus = computed(() => {
  if (!event.value) return null;
  const now = Date.now();
  const end = new Date(event.value.endTime).getTime();
  const start = new Date(event.value.time).getTime();
  if (event.value.finished || (new Date(event.value.endTime).getFullYear() > 1 && end <= now)) return { label: "Finished", color: "neutral" as const };
  if (new Date(event.value.time).getFullYear() > 1 && start > now) return { label: "Upcoming", color: "info" as const };
  return { label: "Running", color: "success" as const };
});

// Tracked clubs have their own export and raffle pages with the club's events.
const clubTools = computed(() => !!user.value && !!data.value?.club.tracked);
const exportTo = computed(() =>
  clubTools.value ? { path: `/clubs/${data.value!.club.id}`, query: { tool: "export", event: id.value } } : { path: "/export", query: { event: id.value } },
);
const raffleTo = computed(() =>
  clubTools.value ? { path: `/clubs/${data.value!.club.id}`, query: { tool: "raffle", event: id.value } } : { path: "/raffles", query: { event: id.value } },
);

const refreshing = ref(false);
async function reload() {
  refreshing.value = true;
  try {
    await refresh();
  } finally {
    refreshing.value = false;
  }
}

const query = ref("");
const sort = ref<"name" | "name-desc">("name");
const sortItems = [
  { label: "Name (A–Z)", value: "name" },
  { label: "Name (Z–A)", value: "name-desc" },
];

function arrange(members: ToolMember[]) {
  const q = query.value.trim();
  const list = q ? members.filter((member) => scorePerson(q, member.displayName, member.username) >= 0) : [...members];
  list.sort((a, b) => a.displayName.localeCompare(b.displayName, undefined, { sensitivity: "base" }));
  if (sort.value === "name-desc") list.reverse();
  return list;
}
const waiting = computed(() => arrange(data.value?.accepted ?? []));
const checkedIn = computed(() => arrange(data.value?.checkedIn ?? []));
</script>

<template>
  <AppPage :title="event?.name || 'Event'" icon="i-lucide-calendar">
    <template #leading>
      <UButton to="/lookup" icon="i-lucide-arrow-left" color="neutral" variant="ghost" aria-label="Back to the event lookup" />
    </template>
    <template v-if="event" #actions>
      <UButton icon="i-lucide-refresh-cw" color="neutral" variant="ghost" size="sm" aria-label="Refresh" :loading="refreshing" @click="reload" />
      <UButton :to="exportTo" label="Export" icon="i-lucide-file-down" color="neutral" variant="outline" size="sm" class="hidden sm:inline-flex" />
      <UButton :to="raffleTo" label="Raffle" icon="i-lucide-ticket" size="sm" />
    </template>

    <div v-if="status === 'pending' && !data" class="flex flex-col gap-4">
      <USkeleton class="h-40 w-full" />
      <div class="grid gap-4 sm:grid-cols-3">
        <USkeleton v-for="i in 3" :key="i" class="h-24" />
      </div>
    </div>

    <UEmpty
      v-else-if="notFound"
      icon="i-lucide-calendar-x"
      title="Event not found"
      description="Campfire doesn't know this event, or it's no longer available."
      :actions="[{ label: 'Look up another event', to: '/lookup', color: 'neutral', variant: 'outline' }]"
      class="py-16"
    />

    <UAlert v-else-if="error" color="error" variant="subtle" icon="i-lucide-circle-alert" title="Could not load the event" :description="errorMessage(error)">
      <template #actions>
        <UButton label="Try again" size="xs" color="neutral" variant="outline" @click="reload" />
      </template>
    </UAlert>

    <template v-else-if="data && event">
      <UCard>
        <div class="flex flex-col gap-5 sm:flex-row">
          <img :src="event.coverPhotoUrl || event.clubAvatarUrl || '/default.png'" alt="" class="size-24 shrink-0 rounded-xl object-cover sm:size-32" />
          <div class="flex min-w-0 flex-1 flex-col gap-3">
            <div>
              <div class="flex flex-wrap items-center gap-2">
                <h1 class="text-xl font-semibold">{{ event.name }}</h1>
                <img v-if="event.createdByCommunityAmbassador" src="/community-ambassador.png" alt="Community Ambassador" title="Community Ambassador" class="size-5" />
                <UBadge v-if="eventStatus" :label="eventStatus.label" :color="eventStatus.color" variant="subtle" />
              </div>
              <p v-if="event.campfireLiveEventName" class="text-sm text-muted">Part of {{ event.campfireLiveEventName }}</p>
            </div>

            <dl class="grid gap-x-6 gap-y-3 text-sm sm:grid-cols-2">
              <div>
                <dt class="text-muted">Club</dt>
                <dd class="mt-0.5 flex items-center gap-2">
                  <UAvatar :src="data.club.avatarUrl || '/default.png'" :alt="data.club.name" size="xs" />
                  <NuxtLink v-if="clubTools" :to="`/clubs/${data.club.id}`" class="truncate hover:underline">{{ data.club.name }}</NuxtLink>
                  <span v-else class="truncate" :title="data.club.id">{{ data.club.name }}</span>
                  <img v-if="data.club.createdByCommunityAmbassador" src="/community-ambassador.png" alt="Community Ambassador" title="Community Ambassador" class="size-4" />
                </dd>
              </div>
              <div>
                <dt class="text-muted">Creator</dt>
                <dd class="mt-0.5 flex items-center gap-2">
                  <UAvatar :src="event.creator.avatarUrl || '/default_avatar.png'" :alt="event.creator.displayName" size="xs" />
                  <NuxtLink v-if="user" :to="`/members/${event.creator.id}`" class="truncate hover:underline" :title="event.creator.username">{{ event.creator.displayName }}</NuxtLink>
                  <span v-else class="truncate" :title="event.creator.username">{{ event.creator.displayName }}</span>
                  <img v-if="event.creator.isCommunityAmbassador" src="/community-ambassador.png" alt="Community Ambassador" title="Community Ambassador" class="size-4" />
                </dd>
              </div>
              <div>
                <dt class="text-muted">Start</dt>
                <dd class="mt-0.5"><LocalTime :value="event.time" format="relative" /></dd>
              </div>
              <div>
                <dt class="text-muted">End</dt>
                <dd class="mt-0.5"><LocalTime :value="event.endTime" format="relative" /></dd>
              </div>
              <div v-if="event.address || event.mapUrl" class="sm:col-span-2">
                <dt class="text-muted">Place</dt>
                <dd class="mt-0.5">
                  <ULink v-if="event.mapUrl" :to="event.mapUrl" target="_blank" class="inline-flex items-center gap-1">
                    {{ event.address || "Open map" }} <UIcon name="i-lucide-external-link" class="size-3.5" />
                  </ULink>
                  <span v-else>{{ event.address }}</span>
                </dd>
              </div>
            </dl>
          </div>
        </div>
        <template v-if="event.details">
          <USeparator class="my-4" />
          <p class="text-sm whitespace-pre-line text-muted">{{ event.details }}</p>
        </template>
      </UCard>

      <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <StatTile label="Check-ins" :value="data.totalCheckIns" icon="i-lucide-map-pin-check" />
        <StatTile label="Accepted" :value="data.totalAccepted" icon="i-lucide-user-check" hint="Including check-ins" />
        <StatTile label="Check-in rate" :value="checkInRateText(data.checkInRate)" icon="i-lucide-percent" />
        <StatTile v-if="event.discordInterested > 0" label="Discord interested" :value="event.discordInterested" icon="i-lucide-message-circle" />
      </div>

      <div class="flex flex-col gap-2 sm:flex-row">
        <UInput v-model="query" icon="i-lucide-search" placeholder="Search people" class="flex-1" />
        <USelect v-model="sort" :items="sortItems" icon="i-lucide-arrow-down-a-z" class="sm:w-48" />
      </div>

      <div class="grid items-start gap-6 lg:grid-cols-2">
        <UCard v-for="group in [
          { title: 'Not checked in', icon: 'i-lucide-clock', members: waiting, total: data.accepted.length, empty: 'No one is waiting to check in.' },
          { title: 'Checked in', icon: 'i-lucide-map-pin-check', members: checkedIn, total: data.checkedIn.length, empty: 'No one has checked in.' },
        ]" :key="group.title" :ui="{ body: 'p-0 sm:p-0' }">
          <template #header>
            <div class="flex items-center justify-between">
              <h2 class="flex items-center gap-2 font-semibold"><UIcon :name="group.icon" class="text-muted" /> {{ group.title }}</h2>
              <UBadge :label="query.trim() ? `${group.members.length} of ${group.total}` : String(group.total)" variant="subtle" color="neutral" class="tabular" />
            </div>
          </template>
          <p v-if="!group.members.length" class="px-4 py-8 text-center text-sm text-muted">{{ query.trim() ? "No matching people." : group.empty }}</p>
          <ul v-else class="max-h-[36rem] divide-y divide-default overflow-y-auto">
            <li v-for="member in group.members" :key="member.id" class="px-4 py-2">
              <ToolsMemberLine :member="member" :link="!!user" />
            </li>
          </ul>
        </UCard>
      </div>
    </template>
  </AppPage>
</template>

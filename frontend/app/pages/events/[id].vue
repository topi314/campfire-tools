<script setup lang="ts">
import type { DropdownMenuItem, TableColumn } from "@nuxt/ui";
import type { CategoryOption, EventDetail, EventMembers, MemberWithCheckIns, RefreshedEvent } from "~/types/clubs";

definePageMeta({ auth: true });

const route = useRoute();
const toast = useToast();
const eventId = computed(() => String(route.params.id));

const { data, error, refresh } = await useAsyncData(() => `event-${eventId.value}`, () => api<EventDetail>(`/events/${eventId.value}`));

if (error.value) {
  const status = errorStatus(error.value);
  throw createError({ statusCode: status || 500, statusMessage: status === 404 ? "Event not found" : errorMessage(error.value), fatal: true });
}

const event = computed(() => data.value!.event);
const club = computed(() => data.value!.club);
useHead({ title: () => data.value?.event.name ?? "Event" });

const status = computed(() => eventStatusBadge[data.value?.status ?? "finished"]);

// Category
const categories = ref<CategoryOption[]>([]);
watch(
  () => data.value?.categories,
  (list) => (categories.value = [...(list ?? [])]),
  { immediate: true },
);
const savingCategory = ref(false);
const category = computed({
  get: () => event.value.category || undefined,
  set: (value: string | undefined) => {
    if (value) saveCategory(value);
  },
});

async function saveCategory(value: string) {
  if (value === event.value.category) return;
  savingCategory.value = true;
  try {
    const saved = await api<CategoryOption>(`/events/${eventId.value}/category`, { method: "PUT", body: { category: value } });
    if (!categories.value.some((c) => c.value === saved.value)) categories.value.push(saved);
    data.value!.event.category = saved.value;
    toast.add({ title: "Category saved", description: saved.label, icon: "i-lucide-check", color: "success" });
  } catch (err) {
    toast.add({ title: "Could not save the category", description: errorMessage(err), color: "error" });
  } finally {
    savingCategory.value = false;
  }
}

function createCategory(name: string) {
  const value = name.trim();
  if (value) saveCategory(value);
}

// Share link
const shareOpen = ref(false);
const shareLink = ref("");
const sharing = ref(false);
async function createShareLink() {
  sharing.value = true;
  try {
    const result = await api<{ url: string }>(`/events/${eventId.value}/share-link`, { method: "POST" });
    shareLink.value = result.url;
    shareOpen.value = true;
  } catch (err) {
    toast.add({ title: "Could not make a share link", description: errorMessage(err), color: "error" });
  } finally {
    sharing.value = false;
  }
}

// Refresh
const refreshing = ref(false);
async function refreshEvent() {
  refreshing.value = true;
  try {
    const result = await api<RefreshedEvent>(`/events/${eventId.value}/refresh`, { method: "POST" });
    if (result.deleted) {
      toast.add({ title: "Event deleted", description: "Campfire doesn't have this event anymore, so it was removed.", icon: "i-lucide-trash-2", color: "warning" });
      await navigateTo(`/clubs/${result.clubId}`, { replace: true });
      return;
    }
    await Promise.all([refresh(), refreshMembers()]);
    toast.add({ title: "Event refreshed", icon: "i-lucide-check", color: "success" });
  } catch (err) {
    toast.add({ title: "Could not refresh the event", description: errorMessage(err), color: "error" });
  } finally {
    refreshing.value = false;
  }
}

const moreItems = computed<DropdownMenuItem[]>(() => [
  { label: "Raffle", icon: "i-lucide-ticket", to: { path: `/clubs/${club.value.id}`, query: { tool: "raffle", event: eventId.value } } },
  { label: "Export", icon: "i-lucide-file-down", to: { path: `/clubs/${club.value.id}`, query: { tool: "export", event: eventId.value } } },
  { label: "Copy event ID", icon: "i-lucide-copy", onSelect: () => navigator.clipboard.writeText(eventId.value) },
]);

// Members
const memberTab = ref("checked-in");
const memberTabs = computed(() => {
  const { checkIns = 0, accepted = 0 } = data.value?.totals ?? {};
  return [
    { label: "Checked in", value: "checked-in", icon: "i-lucide-map-pin-check", badge: checkIns },
    { label: "Not checked in", value: "missed", icon: "i-lucide-map-pin-x", badge: accepted - checkIns },
  ];
});
const { page, size, search: memberSearch, query: memberQuery, sorting: memberSorting, sort: memberSort } = useListState({ resetOn: () => memberTab.value });
const memberRequest = computed(() => ({ status: memberTab.value, page: page.value, size: size.value, q: memberQuery.value || undefined, sort: memberSort.value || undefined }));
const {
  data: members,
  pending: membersPending,
  error: membersError,
  refresh: refreshMembers,
} = await useAsyncData(
  () => `event-members-${eventId.value}`,
  () => api<EventMembers>(`/events/${eventId.value}/members`, { query: memberRequest.value }),
  { watch: [memberRequest], lazy: true },
);
// After a refresh there can be fewer pages.
watch(members, (value) => {
  if (value && !membersPending.value) page.value = value.page;
});
const memberColumns: TableColumn<MemberWithCheckIns>[] = [
  { id: "name", accessorFn: (row) => (row.displayName || row.username).toLowerCase(), header: clubsSortHeader("Member") },
  {
    id: "check-ins",
    accessorKey: "checkIns",
    header: clubsSortHeader("Check-ins at the club", { align: "right", numeric: true }),
    meta: numberColumnMeta,
  },
];
</script>

<template>
  <AppPage v-if="data" :title="event.name" icon="i-lucide-calendar">
    <template #actions>
      <UButton icon="i-lucide-link" label="Share link" color="neutral" variant="outline" :loading="sharing" class="max-sm:[&>span:last-child]:hidden" @click="createShareLink" />
      <UTooltip v-if="!event.finished" text="Import the event from Campfire again">
        <UButton icon="i-lucide-refresh-cw" label="Refresh" color="neutral" variant="outline" :loading="refreshing" class="max-sm:[&>span:last-child]:hidden" @click="refreshEvent" />
      </UTooltip>
      <UDropdownMenu :items="moreItems" :content="{ align: 'end' }">
        <UButton icon="i-lucide-ellipsis-vertical" color="neutral" variant="ghost" aria-label="More" />
      </UDropdownMenu>
    </template>

    <UCard :ui="{ body: 'p-0 sm:p-0' }" class="overflow-hidden">
      <div class="flex flex-col sm:flex-row">
        <div class="relative aspect-video w-full shrink-0 bg-elevated sm:aspect-square sm:w-56">
          <img
            :src="event.coverPhotoUrl || club.avatarUrl || '/default.png'"
            alt=""
            class="absolute inset-0 size-full object-cover"
            loading="lazy"
          />
        </div>
        <div class="flex min-w-0 flex-1 flex-col gap-3 p-4 sm:p-6">
          <div class="flex flex-wrap items-center gap-2">
            <UBadge :label="status.label" :color="status.color" :icon="status.icon" variant="subtle" />
            <UBadge v-if="event.createdByCommunityAmbassador" color="primary" variant="subtle">
              <img src="/community-ambassador.png" alt="" class="size-3.5" />
              CA event
            </UBadge>
            <UBadge v-if="event.campfireLiveEventName" :label="event.campfireLiveEventName" icon="i-lucide-sparkles" color="neutral" variant="subtle" :title="event.campfireLiveEventId" />
          </div>
          <h1 class="text-xl font-semibold text-highlighted sm:text-2xl">{{ event.name }}</h1>
          <div class="flex flex-col gap-1.5 text-sm">
            <p class="flex items-center gap-2">
              <UIcon name="i-lucide-clock" class="size-4 shrink-0 text-muted" />
              <span>
                <LocalTime :value="event.time" format="relative" />
                <template v-if="new Date(event.endTime).getFullYear() > 1"> – <LocalTime :value="event.endTime" format="relative" /></template>
              </span>
            </p>
            <p v-if="event.address || event.mapUrl" class="flex items-start gap-2">
              <UIcon name="i-lucide-map-pin" class="mt-0.5 size-4 shrink-0 text-muted" />
              <ULink v-if="event.mapUrl" :to="event.mapUrl" target="_blank" class="text-primary hover:underline">{{ event.address || "View on map" }}</ULink>
              <span v-else>{{ event.address }}</span>
            </p>
            <div class="flex items-center gap-2">
              <UIcon name="i-lucide-tent" class="size-4 shrink-0 text-muted" />
              <NuxtLink :to="`/clubs/${club.id}`" class="flex min-w-0 items-center gap-1.5 hover:text-primary">
                <UAvatar :src="club.avatarUrl || '/default.png'" :alt="club.name" size="3xs" />
                <span class="truncate">{{ club.name }}</span>
              </NuxtLink>
            </div>
          </div>
        </div>
      </div>
    </UCard>

    <div class="grid grid-cols-2 gap-3" :class="event.discordInterested > 0 ? 'lg:grid-cols-4' : 'lg:grid-cols-3'">
      <StatTile label="Check-ins" :value="data.totals.checkIns" icon="i-lucide-map-pin-check" />
      <StatTile label="Accepted" :value="data.totals.accepted" icon="i-lucide-user-check" hint="With the ones who checked in" />
      <StatTile label="Check-in rate" :value="checkInRateText(data.totals.checkInRate)" icon="i-lucide-percent" />
      <StatTile v-if="event.discordInterested > 0" label="Interested on Discord" :value="event.discordInterested" icon="i-simple-icons-discord" />
    </div>

    <div class="grid gap-6 lg:grid-cols-3">
      <UCard class="lg:col-span-1">
        <template #header>
          <h2 class="font-semibold">Details</h2>
        </template>
        <dl class="flex flex-col gap-4 text-sm">
          <div>
            <dt class="mb-1 text-muted">Category</dt>
            <dd>
              <USelectMenu
                v-model="category"
                :items="categories"
                value-key="value"
                label-key="label"
                :loading="savingCategory"
                :search-input="{ placeholder: 'Search or type a new one…' }"
                :create-item="{ when: 'always', position: 'bottom' }"
                placeholder="Pick a category"
                icon="i-lucide-tag"
                class="w-full"
                @create="createCategory"
              />
              <p class="mt-1 text-xs text-dimmed">Type a name to make your own category.</p>
            </dd>
          </div>
          <div>
            <dt class="mb-1 text-muted">Creator</dt>
            <dd>
              <ClubsMemberLink v-if="event.creator.id" :member="event.creator" :club-id="club.id" />
              <span v-else>—</span>
            </dd>
          </div>
          <div class="flex justify-between gap-2">
            <dt class="text-muted">Imported</dt>
            <dd><LocalTime :value="event.importedAt" format="relative" /></dd>
          </div>
          <div class="flex justify-between gap-2">
            <dt class="text-muted">Event ID</dt>
            <dd class="flex min-w-0 items-center gap-1">
              <span class="truncate font-mono text-xs">{{ event.id }}</span>
              <CopyButton :value="event.id" size="xs" />
            </dd>
          </div>
          <div v-if="event.details">
            <dt class="mb-1 text-muted">Description</dt>
            <dd class="whitespace-pre-line break-words">{{ event.details }}</dd>
          </div>
        </dl>
      </UCard>

      <UCard class="lg:col-span-2" :ui="{ body: 'p-0 sm:p-0' }">
        <template #header>
          <div class="flex flex-wrap items-center justify-between gap-3">
            <UTabs v-model="memberTab" :items="memberTabs" :content="false" variant="link" />
            <UInput v-model="memberSearch" icon="i-lucide-search" placeholder="Search members…" size="sm" class="w-full sm:w-56" />
          </div>
        </template>
        <UAlert v-if="membersError" color="error" variant="subtle" icon="i-lucide-circle-alert" title="Could not load the members" :description="errorMessage(membersError)" class="m-4">
          <template #actions>
            <UButton label="Try again" color="error" variant="outline" size="sm" @click="refreshMembers()" />
          </template>
        </UAlert>
        <UTable
          v-else
          :key="`${memberTab}-${page}`"
          v-model:sorting="memberSorting"
          :sorting-options="{ manualSorting: true }"
          :data="members?.members ?? []"
          :columns="memberColumns"
          :loading="membersPending"
          sticky
          class="max-h-[70vh]"
          :ui="{ td: 'py-2' }"
        >
          <template #name-cell="{ row }">
            <ClubsMemberLink :member="row.original" :club-id="club.id" />
          </template>
          <template #empty>
            <div v-if="membersPending" class="py-6 text-center text-sm text-muted">Loading the members…</div>
            <UEmpty
              v-else
              :icon="memberTab === 'missed' ? 'i-lucide-party-popper' : 'i-lucide-map-pin-off'"
              :title="memberSearch ? 'No members match your search' : memberTab === 'missed' ? 'Nobody is missing' : 'Nobody checked in yet'"
              variant="naked"
            />
          </template>
        </UTable>
        <ListPager v-if="members && !membersError" v-model:page="page" :total="members.matches" />
      </UCard>
    </div>

    <UModal v-model:open="shareOpen" title="Share link" description="People can open the event in Campfire with this link.">
      <template #body>
        <div class="flex items-center gap-2">
          <UInput :model-value="shareLink" readonly class="flex-1" @focus="($event.target as HTMLInputElement).select()" />
          <CopyButton :value="shareLink" label="Copy" />
        </div>
      </template>
      <template #footer>
        <div class="flex w-full justify-end gap-2">
          <UButton label="Open" icon="i-lucide-external-link" color="neutral" variant="outline" :to="shareLink" target="_blank" />
          <UButton label="Done" @click="shareOpen = false" />
        </div>
      </template>
    </UModal>
  </AppPage>
</template>

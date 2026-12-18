<script setup lang="ts">
import type { NavigationMenuItem } from "@nuxt/ui";
import type { ClubTool } from "~/components/clubs/ToolModal.vue";
import type { ClubDetail } from "~/types/clubs";

definePageMeta({ auth: true });

const route = useRoute();
const toast = useToast();
const { refresh: refreshPinned } = usePinnedClubs();

const clubId = computed(() => String(route.params.id));

const { data: club, error } = await useAsyncData(() => `club-${clubId.value}`, () => api<ClubDetail>(`/clubs/${clubId.value}`));

if (error.value) {
  const status = errorStatus(error.value);
  throw createError({ statusCode: status || 500, statusMessage: status === 404 ? "Club not found" : errorMessage(error.value), fatal: true });
}

provide(clubKey, club);
useHead({ title: () => club.value?.name ?? "Club" });

// The filter of the stats, events and members stays when switching between them.
const filter = computed(() => eventsFilterQuery(route.query));

const tabs = computed<NavigationMenuItem[]>(() => {
  const base = `/clubs/${clubId.value}`;
  return [
    { label: "Overview", icon: "i-lucide-layout-dashboard", to: base, exact: true },
    { label: "Stats", icon: "i-lucide-chart-column", to: { path: `${base}/stats`, query: filter.value } },
    { label: "Events", icon: "i-lucide-calendar", to: { path: `${base}/events`, query: filter.value } },
    { label: "Members", icon: "i-lucide-users", to: { path: `${base}/members`, query: filter.value } },
    { label: "Wrapped", icon: "i-lucide-sparkles", to: `${base}/wrapped` },
  ];
});

// Raffle, checklist and export open in a modal over the current tab.
const toolButtons: { tool: ClubTool; label: string; icon: string }[] = [
  { tool: "raffle", label: "Raffle", icon: "i-lucide-ticket" },
  { tool: "checklist", label: "Checklist", icon: "i-lucide-list-checks" },
  { tool: "export", label: "Export", icon: "i-lucide-file-down" },
];
function openTool(tool: ClubTool) {
  navigateTo({ query: { ...route.query, tool } });
}

const pinning = ref(false);
async function togglePin() {
  if (!club.value) return;
  pinning.value = true;
  try {
    club.value = await api<ClubDetail>(`/clubs/${clubId.value}`, { method: "PATCH", body: { pinned: !club.value.pinned } });
    await refreshPinned();
    toast.add({ title: club.value.pinned ? "Club pinned" : "Club unpinned", icon: club.value.pinned ? "i-lucide-pin" : "i-lucide-pin-off", color: "success" });
  } catch (err) {
    toast.add({ title: "Could not change the pin", description: errorMessage(err), color: "error" });
  } finally {
    pinning.value = false;
  }
}

const refreshing = ref(false);
async function refreshClub() {
  refreshing.value = true;
  try {
    club.value = await api<ClubDetail>(`/clubs/${clubId.value}/refresh`, { method: "POST" });
    // The tabs show the new events too.
    await refreshNuxtData();
    toast.add({ title: "Club refreshed", description: "The club and its active events are up to date.", icon: "i-lucide-check", color: "success" });
  } catch (err) {
    toast.add({ title: "Could not refresh the club", description: errorMessage(err), color: "error" });
  } finally {
    refreshing.value = false;
  }
}
</script>

<template>
  <AppPage :title="club?.name ?? 'Club'" icon="i-lucide-tent" :tabs="tabs">
    <template #actions>
      <UFieldGroup>
        <UButton
          v-for="item in toolButtons"
          :key="item.tool"
          :icon="item.icon"
          :label="item.label"
          color="neutral"
          variant="outline"
          class="max-md:[&>span:last-child]:hidden"
          @click="openTool(item.tool)"
        />
      </UFieldGroup>
      <UTooltip :text="club?.pinned ? 'Unpin from the sidebar' : 'Pin to the sidebar'">
        <UButton
          :icon="club?.pinned ? 'i-lucide-pin-off' : 'i-lucide-pin'"
          :label="club?.pinned ? 'Unpin' : 'Pin'"
          color="neutral"
          variant="outline"
          :loading="pinning"
          class="max-sm:[&>span:last-child]:hidden"
          @click="togglePin"
        />
      </UTooltip>
      <UTooltip text="Import the club and its active events from Campfire again">
        <UButton icon="i-lucide-refresh-cw" label="Refresh" color="neutral" variant="outline" :loading="refreshing" class="max-sm:[&>span:last-child]:hidden" @click="refreshClub" />
      </UTooltip>
    </template>

    <div v-if="club" class="flex items-center gap-4">
      <UAvatar :src="club.avatarUrl || '/default.png'" :alt="club.name" size="3xl" class="ring-2 ring-default" />
      <div class="min-w-0">
        <div class="flex flex-wrap items-center gap-2">
          <h1 class="truncate text-xl font-semibold text-highlighted sm:text-2xl">{{ club.name }}</h1>
          <UBadge v-if="club.createdByCommunityAmbassador" color="primary" variant="subtle" size="sm">
            <img src="/community-ambassador.png" alt="" class="size-3.5" />
            Community Ambassador
          </UBadge>
          <UBadge v-if="club.pinned" icon="i-lucide-pin" label="Pinned" color="neutral" variant="subtle" size="sm" />
          <UTooltip v-if="club.unavailableAt" text="Campfire no longer returns this club, so auto import skips it. Importing the club again clears this.">
            <UBadge icon="i-lucide-triangle-alert" label="Unavailable" color="warning" variant="subtle" size="sm" />
          </UTooltip>
        </div>
        <p class="mt-0.5 text-sm text-muted">
          <span class="tabular">{{ countLabel(club.members, "member") }}</span>
          <template v-if="club.creator.id"> · by {{ club.creator.displayName || club.creator.username }}</template>
        </p>
      </div>
    </div>

    <NuxtPage />

    <ClubsToolModal :club-id="clubId" />
  </AppPage>
</template>

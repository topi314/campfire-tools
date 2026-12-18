<script setup lang="ts">
import type { ClubMemberDetail } from "~/types/clubs";

definePageMeta({ auth: true });

const route = useRoute();
const clubId = computed(() => String(route.params.id));
const memberId = computed(() => String(route.params.memberId));

const { data, error } = await useAsyncData(
  () => `club-member-${clubId.value}-${memberId.value}`,
  () => api<ClubMemberDetail>(`/clubs/${clubId.value}/members/${memberId.value}`),
);

if (error.value) {
  const status = errorStatus(error.value);
  throw createError({ statusCode: status || 500, statusMessage: status === 404 ? "Member not found" : errorMessage(error.value), fatal: true });
}

const name = computed(() => data.value?.member.displayName || data.value?.member.username || memberId.value);
useHead({ title: () => `${name.value} · ${data.value?.club.name ?? "Club"}` });

const tab = ref("checked-in");
const tabs = computed(() => [
  { label: "Checked in", value: "checked-in", icon: "i-lucide-map-pin-check", badge: data.value?.totals.checkIns ?? 0 },
  { label: "Missed", value: "missed", icon: "i-lucide-map-pin-x", badge: data.value?.totals.missed ?? 0 },
]);
const events = computed(() => (tab.value === "missed" ? data.value?.missed : data.value?.checkedIn) ?? []);
</script>

<template>
  <div v-if="data" class="flex flex-col gap-6">
    <div>
      <UButton :to="`/clubs/${clubId}/members`" icon="i-lucide-arrow-left" label="Members" color="neutral" variant="link" class="-ml-2.5 mb-1" />
      <ClubsMemberHeader :member="data.member" :imported-at="data.importedAt">
        <UButton :to="`/members/${data.member.id}`" label="All clubs" icon="i-lucide-globe" color="neutral" variant="outline" />
      </ClubsMemberHeader>
    </div>

    <div class="grid grid-cols-3 gap-3">
      <StatTile label="Check-ins" :value="data.totals.checkIns" icon="i-lucide-map-pin-check" />
      <StatTile label="Missed" :value="data.totals.missed" icon="i-lucide-map-pin-x" hint="Accepted, but didn't check in" />
      <StatTile label="Check-in rate" :value="checkInRateText(data.totals.checkInRate)" icon="i-lucide-percent" />
    </div>

    <UCard>
      <template #header>
        <UTabs v-model="tab" :items="tabs" :content="false" variant="link" class="-mb-px" />
      </template>
      <UEmpty
        v-if="!events.length"
        :icon="tab === 'missed' ? 'i-lucide-party-popper' : 'i-lucide-calendar-x'"
        :title="tab === 'missed' ? 'No missed events' : 'No check-ins at this club yet'"
        variant="naked"
      />
      <div v-else class="flex flex-col">
        <ClubsEventRow v-for="event in events" :key="event.id" :event="event" category no-counts />
      </div>
    </UCard>
  </div>
</template>

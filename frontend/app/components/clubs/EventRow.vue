<script setup lang="ts">
import type { Event } from "~/types/clubs";

// EventRow is an event in a list, with its date and numbers.
const props = defineProps<{
  event: Event;
  // Show the category below the name.
  category?: boolean;
  // Hide the check-ins, for lists of events of one member.
  noCounts?: boolean;
}>();

const status = computed(() => eventStatus(props.event));
</script>

<template>
  <NuxtLink :to="`/events/${event.id}`" class="group flex items-center gap-3 rounded-md px-2 py-2 -mx-2 hover:bg-elevated/60 transition-colors">
    <ClubsEventCover :cover-photo-url="event.coverPhotoUrl" :club-avatar-url="event.clubAvatarUrl" :name="event.name" />
    <div class="min-w-0 flex-1">
      <div class="flex items-center gap-1.5">
        <span class="truncate font-medium text-highlighted group-hover:text-primary">{{ event.name }}</span>
        <ClubsCaBadge v-if="event.createdByCommunityAmbassador" />
      </div>
      <p class="truncate text-xs text-muted">
        <LocalTime :value="event.time" format="date" />
        <template v-if="category && event.category"> · {{ event.category }}</template>
      </p>
    </div>
    <UBadge v-if="status !== 'finished'" :label="eventStatusBadge[status].label" :color="eventStatusBadge[status].color" variant="subtle" size="sm" />
    <div v-if="!noCounts" class="shrink-0 text-right text-sm tabular">
      <p class="font-medium text-highlighted">{{ event.checkIns.toLocaleString() }}</p>
      <p class="text-xs text-muted">of {{ event.accepted.toLocaleString() }}</p>
    </div>
  </NuxtLink>
</template>

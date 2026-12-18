<script setup lang="ts">
import type { ToolEvent } from "~/types/tools";

// EventsEditor lists the events of a raffle or checklist and adds more, pasted as links or picked from a club.
const props = defineProps<{
  events: ToolEvent[];
  // With a club, events can be picked from it.
  clubId?: string;
  // Adds the events; resolves to true when they were added.
  add: (change: { events: string; eventIds: string[] }) => Promise<boolean>;
  remove: (eventId: string) => Promise<void>;
  limit?: number;
}>();

const mode = ref(props.clubId ? "club" : "paste");
const pasted = ref("");
const picked = ref<string[]>([]);
const adding = ref(false);
const removing = ref<string | null>(null);

const modes = computed(() => [
  { label: "From the club", value: "club", icon: "i-lucide-tent" },
  { label: "Paste links", value: "paste", icon: "i-lucide-link" },
]);

const canAdd = computed(() => (mode.value === "club" ? picked.value.length > 0 : pasted.value.trim() !== ""));

async function submit() {
  adding.value = true;
  try {
    const ok = await props.add(mode.value === "club" ? { events: "", eventIds: picked.value } : { events: pasted.value, eventIds: [] });
    if (ok) {
      pasted.value = "";
      picked.value = [];
    }
  } finally {
    adding.value = false;
  }
}

async function removeEvent(id: string) {
  removing.value = id;
  try {
    await props.remove(id);
  } finally {
    removing.value = null;
  }
}
</script>

<template>
  <div class="flex flex-col gap-5">
    <section class="flex flex-col gap-2">
      <h3 class="text-sm font-medium">
        Events <span class="text-muted tabular">({{ events.length }}{{ limit ? ` of ${limit}` : "" }})</span>
      </h3>
      <UEmpty v-if="!events.length" icon="i-lucide-calendar-x" title="No events yet" size="sm" class="py-4" />
      <ul v-else class="divide-y divide-default rounded-lg border border-default">
        <li v-for="event in events" :key="event.id" class="flex items-center gap-3 px-3 py-2">
          <UAvatar :src="event.coverPhotoUrl || event.clubAvatarUrl || '/default.png'" :alt="event.name" size="sm" class="rounded-md" />
          <div class="min-w-0 flex-1">
            <NuxtLink :to="`/lookup/${event.id}`" class="block truncate text-sm font-medium hover:underline">{{ event.name }}</NuxtLink>
            <LocalTime :value="event.time" format="date" class="text-xs text-muted" />
          </div>
          <UButton
            icon="i-lucide-x"
            color="neutral"
            variant="ghost"
            size="sm"
            :aria-label="`Remove ${event.name}`"
            :loading="removing === event.id"
            @click="removeEvent(event.id)"
          />
        </li>
      </ul>
    </section>

    <section class="flex flex-col gap-3">
      <h3 class="text-sm font-medium">Add events</h3>
      <UTabs v-if="clubId" v-model="mode" :items="modes" :content="false" size="sm" />
      <ToolsEventPicker v-if="clubId && mode === 'club'" v-model="picked" :club-id="clubId" :exclude="events.map((e) => e.id)" />
      <UTextarea v-else v-model="pasted" :rows="3" autoresize placeholder="https://cmpf.re/…&#10;https://cmpf.re/…" class="w-full font-mono text-sm" />
      <div class="flex justify-end">
        <UButton label="Add events" icon="i-lucide-plus" :loading="adding" :disabled="!canAdd" @click="submit" />
      </div>
    </section>
  </div>
</template>

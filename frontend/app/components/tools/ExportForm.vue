<script setup lang="ts">
import type { ExportRequest } from "~/types/tools";

// ExportForm downloads who accepted and checked in to events as CSV, one file per event in a ZIP or all in one.
const props = defineProps<{
  clubId?: string;
  // An event to start with, like ?event= from the event lookup.
  event?: string;
}>();

const toast = useToast();

const fieldGroups = [
  {
    name: "Person",
    fields: [
      { value: "user_id", label: "User ID" },
      { value: "username", label: "Username" },
      { value: "display_name", label: "Display name" },
      { value: "rsvp_status", label: "RSVP status" },
    ],
  },
  {
    name: "Event",
    fields: [
      { value: "event_id", label: "Event ID" },
      { value: "event_name", label: "Event name" },
      { value: "event_url", label: "Event URL" },
      { value: "event_time", label: "Event time" },
      { value: "event_club_id", label: "Club ID" },
      { value: "event_discord_interested", label: "Discord interested" },
      { value: "event_created_by_community_ambassador", label: "Created by a CA" },
      { value: "event_campfire_live_event_id", label: "Campfire live event ID" },
      { value: "event_campfire_live_event_name", label: "Campfire live event name" },
    ],
  },
  {
    name: "Event creator",
    fields: [
      { value: "event_creator_user_id", label: "Creator user ID" },
      { value: "event_creator_username", label: "Creator username" },
      { value: "event_creator_display_name", label: "Creator display name" },
    ],
  },
];
const allFields = fieldGroups.flatMap((group) => group.fields.map((field) => field.value));
const defaultFields = ["user_id", "username", "display_name", "rsvp_status", "event_id", "event_name"];

const form = reactive({
  events: props.clubId ? "" : (props.event ?? ""),
  eventIds: [] as string[],
  fields: [...defaultFields],
  includeMissingMembers: true,
  combine: true,
});
const downloading = ref(false);

const canSubmit = computed(() => form.fields.length > 0 && (props.clubId ? form.eventIds.length > 0 : form.events.trim() !== ""));

function toggleField(value: string, on: boolean) {
  form.fields = on ? allFields.filter((field) => field === value || form.fields.includes(field)) : form.fields.filter((field) => field !== value);
}

async function submit() {
  downloading.value = true;
  const body: ExportRequest = {
    events: props.clubId ? "" : form.events,
    eventIds: props.clubId ? form.eventIds : [],
    fields: form.fields,
    includeMissingMembers: form.includeMissingMembers,
    combine: form.combine,
  };
  try {
    await download(props.clubId ? `/api/web/tools/clubs/${props.clubId}/export` : "/api/web/export", body);
    toast.add({ title: "Export downloaded", icon: "i-lucide-file-check", color: "success" });
  } catch (error) {
    toast.add({ title: "Could not export", description: errorMessage(error), color: "error" });
  } finally {
    downloading.value = false;
  }
}
</script>

<template>
  <form class="flex flex-col gap-6" @submit.prevent="submit">
    <UFormField v-if="clubId" label="Events" required>
      <ToolsEventPicker v-model="form.eventIds" :club-id="clubId" :preselect="event" />
    </UFormField>
    <UFormField v-else label="Event links" required help="One link per line, up to 50. Event ids work too.">
      <UTextarea v-model="form.events" :rows="4" autoresize placeholder="https://cmpf.re/…&#10;https://cmpf.re/…" class="w-full font-mono text-sm" autofocus />
    </UFormField>

    <div class="grid gap-4 sm:grid-cols-2">
      <USwitch v-model="form.combine" label="One file for all events" description="Off: a ZIP with one CSV per event." />
      <USwitch v-model="form.includeMissingMembers" label="Include people without a name" description="Campfire doesn't return names for some people." />
    </div>

    <UFormField label="Columns">
      <template #hint>
        <span class="flex gap-2">
          <UButton label="Default" size="xs" variant="link" color="neutral" @click="form.fields = [...defaultFields]" />
          <UButton label="All" size="xs" variant="link" color="neutral" @click="form.fields = [...allFields]" />
        </span>
      </template>
      <div class="grid gap-4 rounded-lg border border-default p-4 sm:grid-cols-3">
        <div v-for="group in fieldGroups" :key="group.name" class="flex flex-col gap-2">
          <p class="text-xs font-medium tracking-wide text-muted uppercase">{{ group.name }}</p>
          <UCheckbox
            v-for="field in group.fields"
            :key="field.value"
            :label="field.label"
            :model-value="form.fields.includes(field.value)"
            @update:model-value="toggleField(field.value, $event === true)"
          />
        </div>
      </div>
    </UFormField>

    <div class="flex justify-end">
      <UButton type="submit" label="Download" icon="i-lucide-download" :loading="downloading" :disabled="!canSubmit" size="lg" />
    </div>
  </form>
</template>

<script setup lang="ts">
import type { ChecklistSummary } from "~/types/tools";

// ChecklistForm creates a checklist with the people of some events. On a club page the events are picked from the
// club, otherwise people paste event links.
const props = defineProps<{ clubId?: string }>();

const toast = useToast();

const form = reactive({ title: "", events: "", eventIds: [] as string[], onlyCheckedIn: true });
const saving = ref(false);

async function submit() {
  saving.value = true;
  try {
    const checklist = await api<ChecklistSummary>("/checklists", {
      method: "POST",
      body: {
        title: form.title,
        events: props.clubId ? "" : form.events,
        eventIds: props.clubId ? form.eventIds : [],
        onlyCheckedIn: form.onlyCheckedIn,
      },
    });
    await navigateTo({ path: `/checklists/${checklist.token}`, query: props.clubId ? { club: props.clubId } : undefined });
  } catch (error) {
    toast.add({ title: "Could not create the checklist", description: errorMessage(error), color: "error" });
  } finally {
    saving.value = false;
  }
}
</script>

<template>
  <form class="flex flex-col gap-5" @submit.prevent="submit">
    <UFormField label="Name" required>
      <UInput v-model="form.title" placeholder="Sticker drop" maxlength="200" class="w-full" autofocus />
    </UFormField>

    <UFormField v-if="clubId" label="Events" help="Everyone who went to these events is on the list. You can add events later.">
      <ToolsEventPicker v-model="form.eventIds" :club-id="clubId" />
    </UFormField>
    <UFormField v-else label="Event links" help="One link per line, up to 50. You can add events later.">
      <UTextarea v-model="form.events" :rows="4" autoresize placeholder="https://cmpf.re/…&#10;https://cmpf.re/…" class="w-full font-mono text-sm" />
    </UFormField>

    <USwitch v-model="form.onlyCheckedIn" label="Only checked-in people" description="Off: people who accepted are on the list too." />

    <div class="flex justify-end">
      <UButton type="submit" label="Create checklist" icon="i-lucide-list-checks" :loading="saving" :disabled="!form.title.trim()" size="lg" />
    </div>
  </form>
</template>

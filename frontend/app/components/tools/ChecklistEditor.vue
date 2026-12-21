<script setup lang="ts">
import type { Checklist } from "~/types/tools";

// ChecklistEditor changes the name, settings and events of a checklist, in a panel beside the list.
const props = defineProps<{
  checklist: Checklist;
  clubId?: string;
}>();
const open = defineModel<boolean>("open", { default: false });
const emit = defineEmits<{ saved: [checklist: Checklist] }>();

const toast = useToast();

const form = reactive({ title: "", onlyCheckedIn: true });
const saving = ref(false);

watch(
  open,
  (value) => {
    if (!value) return;
    form.title = props.checklist.title;
    form.onlyCheckedIn = props.checklist.onlyCheckedIn;
  },
  { immediate: true },
);

const dirty = computed(() => form.title !== props.checklist.title || form.onlyCheckedIn !== props.checklist.onlyCheckedIn);

function saved(checklist: Checklist) {
  emit("saved", checklist);
  if (checklist.syncError) toast.add({ title: checklist.syncError, color: "warning", icon: "i-lucide-triangle-alert" });
}

async function save() {
  saving.value = true;
  try {
    saved(await api<Checklist>(`/checklists/${props.checklist.token}`, { method: "PATCH", body: form }));
    toast.add({ title: "Checklist saved", icon: "i-lucide-check", color: "success" });
  } catch (error) {
    toast.add({ title: "Could not save the checklist", description: errorMessage(error), color: "error" });
  } finally {
    saving.value = false;
  }
}

async function addEvents(change: { events: string; eventIds: string[] }) {
  try {
    saved(await api<Checklist>(`/checklists/${props.checklist.token}/events`, { method: "POST", body: change }));
    toast.add({ title: "Events added", icon: "i-lucide-check", color: "success" });
    return true;
  } catch (error) {
    toast.add({ title: "Could not add the events", description: errorMessage(error), color: "error" });
    return false;
  }
}

async function removeEvent(eventId: string) {
  try {
    saved(await api<Checklist>(`/checklists/${props.checklist.token}/events/remove`, { method: "POST", body: { eventIds: [eventId] } }));
  } catch (error) {
    toast.add({ title: "Could not remove the event", description: errorMessage(error), color: "error" });
  }
}
</script>

<template>
  <USlideover v-model:open="open" title="Edit checklist" :ui="{ content: 'sm:max-w-2xl' }">
    <template #body>
      <div class="flex flex-col gap-8">
        <form class="flex flex-col gap-4" @submit.prevent="save">
          <UFormField label="Name" required>
            <UInput v-model="form.title" maxlength="200" class="w-full" />
          </UFormField>
          <USwitch v-model="form.onlyCheckedIn" label="Only checked-in people" description="Off: people who accepted are on the list too." />
          <div class="flex justify-end">
            <UButton type="submit" label="Save" :loading="saving" :disabled="!dirty || !form.title.trim()" />
          </div>
        </form>

        <USeparator />

        <ToolsEventsEditor :events="checklist.events" :club-id="clubId" :add="addEvents" :remove="removeEvent" :limit="50" />
      </div>
    </template>
  </USlideover>
</template>

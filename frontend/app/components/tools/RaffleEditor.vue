<script setup lang="ts">
import type { RaffleDetail } from "~/types/tools";

// RaffleEditor changes the name, settings and events of a raffle, in a panel beside the winners.
const props = defineProps<{
  raffle: RaffleDetail;
  clubId?: string;
}>();
const open = defineModel<boolean>("open", { default: false });
const emit = defineEmits<{ saved: [raffle: RaffleDetail] }>();

const toast = useToast();

const form = reactive({ title: "", winnerCount: 1, onlyCheckedIn: true, singleEntry: true });
const saving = ref(false);

function reset() {
  form.title = props.raffle.title;
  form.winnerCount = props.raffle.winnerCount;
  form.onlyCheckedIn = props.raffle.onlyCheckedIn;
  form.singleEntry = props.raffle.singleEntry;
}
watch(open, (value) => value && reset(), { immediate: true });

const dirty = computed(
  () =>
    form.title !== props.raffle.title ||
    form.winnerCount !== props.raffle.winnerCount ||
    form.onlyCheckedIn !== props.raffle.onlyCheckedIn ||
    form.singleEntry !== props.raffle.singleEntry,
);

async function save() {
  saving.value = true;
  try {
    const raffle = await api<RaffleDetail>(`/raffles/${props.raffle.token}`, { method: "PATCH", body: form });
    emit("saved", raffle);
    toast.add({ title: "Raffle saved", icon: "i-lucide-check", color: "success" });
  } catch (error) {
    toast.add({ title: "Could not save the raffle", description: errorMessage(error), color: "error" });
  } finally {
    saving.value = false;
  }
}

async function addEvents(change: { events: string; eventIds: string[] }) {
  try {
    const raffle = await api<RaffleDetail>(`/raffles/${props.raffle.token}/events`, { method: "POST", body: change });
    emit("saved", raffle);
    toast.add({ title: "Events added", description: "Draw again to include their people.", icon: "i-lucide-check", color: "success" });
    return true;
  } catch (error) {
    toast.add({ title: "Could not add the events", description: errorMessage(error), color: "error" });
    return false;
  }
}

async function removeEvent(eventId: string) {
  try {
    const raffle = await api<RaffleDetail>(`/raffles/${props.raffle.token}/events/remove`, { method: "POST", body: { eventIds: [eventId] } });
    emit("saved", raffle);
  } catch (error) {
    toast.add({ title: "Could not remove the event", description: errorMessage(error), color: "error" });
  }
}
</script>

<template>
  <USlideover v-model:open="open" title="Edit raffle" description="Changes apply to the next draw." :ui="{ content: 'sm:max-w-2xl' }">
    <template #body>
      <div class="flex flex-col gap-8">
        <form class="flex flex-col gap-4" @submit.prevent="save">
          <UFormField label="Name" required>
            <UInput v-model="form.title" maxlength="200" class="w-full" />
          </UFormField>
          <UFormField label="Winners per draw">
            <UInputNumber v-model="form.winnerCount" :min="1" :max="1000" class="w-40" />
          </UFormField>
          <USwitch v-model="form.onlyCheckedIn" label="Only checked-in people" description="Off: people who accepted can win too." />
          <USwitch v-model="form.singleEntry" label="One entry per person" description="Off: one entry per event someone went to." />
          <div class="flex justify-end">
            <UButton type="submit" label="Save" :loading="saving" :disabled="!dirty || !form.title.trim()" />
          </div>
        </form>

        <USeparator />

        <ToolsEventsEditor :events="raffle.events" :club-id="clubId" :add="addEvents" :remove="removeEvent" :limit="50" />
      </div>
    </template>
  </USlideover>
</template>

<script setup lang="ts">
import type { Raffle } from "~/types/tools";

// RaffleForm creates a raffle and draws its first winners. On a club page the events are picked from the club,
// otherwise people paste event links.
const props = defineProps<{
  clubId?: string;
  // An event to start with, like ?event= from the event lookup.
  event?: string;
}>();

const toast = useToast();
const { user } = useAuth();

const form = reactive({
  title: "",
  events: props.clubId ? "" : (props.event ?? ""),
  eventIds: [] as string[],
  winnerCount: 1,
  onlyCheckedIn: true,
  singleEntry: true,
});
const saving = ref(false);

const canSubmit = computed(() => form.title.trim() !== "" && (props.clubId ? form.eventIds.length > 0 : form.events.trim() !== ""));

async function submit() {
  saving.value = true;
  try {
    const raffle = await api<Raffle>("/raffles", {
      method: "POST",
      body: {
        title: form.title,
        events: props.clubId ? "" : form.events,
        eventIds: props.clubId ? form.eventIds : [],
        winnerCount: form.winnerCount,
        onlyCheckedIn: form.onlyCheckedIn,
        singleEntry: form.singleEntry,
      },
    });
    await navigateTo({ path: `/raffles/${raffle.token}`, query: props.clubId ? { club: props.clubId } : undefined });
  } catch (error) {
    toast.add({ title: "Could not run the raffle", description: errorMessage(error), color: "error" });
  } finally {
    saving.value = false;
  }
}
</script>

<template>
  <form class="flex flex-col gap-5" @submit.prevent="submit">
    <UFormField label="Name" required>
      <UInput v-model="form.title" placeholder="Sticker raffle" maxlength="200" class="w-full" autofocus />
    </UFormField>

    <UFormField v-if="clubId" label="Events" required help="Everyone who went to one of these events can win.">
      <ToolsEventPicker v-model="form.eventIds" :club-id="clubId" :preselect="event" />
    </UFormField>
    <UFormField v-else label="Event links" required help="One link per line, up to 50. Event ids work too.">
      <UTextarea v-model="form.events" :rows="4" autoresize placeholder="https://cmpf.re/…&#10;https://cmpf.re/…" class="w-full font-mono text-sm" />
    </UFormField>

    <div class="grid gap-4 sm:grid-cols-3">
      <UFormField label="Winners">
        <UInputNumber v-model="form.winnerCount" :min="1" :max="1000" class="w-full" />
      </UFormField>
      <UFormField label="Who can win" help="Off: people who accepted can win too.">
        <USwitch v-model="form.onlyCheckedIn" label="Only checked-in people" />
      </UFormField>
      <UFormField label="Entries" help="Off: one entry per event someone went to.">
        <USwitch v-model="form.singleEntry" label="One entry per person" />
      </UFormField>
    </div>

    <UAlert
      v-if="!user"
      icon="i-lucide-globe"
      color="neutral"
      variant="subtle"
      title="This raffle will be public"
      description="Without login, everyone with the link can see and run it, and it won't show up in a list. Log in to keep raffles to yourself."
    />

    <div class="flex justify-end">
      <UButton type="submit" label="Draw winners" icon="i-lucide-dices" :loading="saving" :disabled="!canSubmit" size="lg" />
    </div>
  </form>
</template>

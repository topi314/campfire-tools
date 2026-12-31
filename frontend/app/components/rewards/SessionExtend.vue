<script setup lang="ts">
import type { DropdownMenuItem } from "@nuxt/ui";
import type { HandoutSession } from "~/types/sessions";

// RewardsSessionExtend lets a hand-out session run longer. An ended one opens again until the new end.
const props = defineProps<{ sessionId: number | string; ended?: boolean }>();
const emit = defineEmits<{ extended: [session: HandoutSession] }>();

const toast = useToast();
const busy = ref(false);

async function extend(minutes: number, label: string) {
  busy.value = true;
  try {
    const session = await api<HandoutSession>(`/handout-sessions/${props.sessionId}/extend`, { method: "POST", body: { minutes } });
    toast.add({ title: props.ended ? `Session open again for ${label}` : `Session extended by ${label}`, icon: "i-lucide-timer", color: "success" });
    emit("extended", session);
  } catch (error) {
    toast.add({ title: "Could not extend the session", description: errorMessage(error), color: "error" });
  } finally {
    busy.value = false;
  }
}

const items = computed<DropdownMenuItem[]>(() =>
  [
    { label: "15 minutes", minutes: 15 },
    { label: "30 minutes", minutes: 30 },
    { label: "1 hour", minutes: 60 },
    { label: "2 hours", minutes: 120 },
  ].map(({ label, minutes }) => ({ label: `+ ${label}`, onSelect: () => extend(minutes, label) })),
);
</script>

<template>
  <UDropdownMenu :items="items" :content="{ align: 'end' }">
    <UButton icon="i-lucide-timer" :label="ended ? 'Open again' : 'Extend'" color="neutral" variant="outline" :loading="busy" />
  </UDropdownMenu>
</template>

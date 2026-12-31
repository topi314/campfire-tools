<script setup lang="ts">
import type { HandoutSession } from "~/types/sessions";

// RewardsSessionPause pauses a hand-out session, so nobody can claim codes for a while, or lets it go on.
const props = defineProps<{ sessionId: number | string; paused: boolean }>();
const emit = defineEmits<{ changed: [session: HandoutSession] }>();

const toast = useToast();
const busy = ref(false);

async function toggle() {
  busy.value = true;
  try {
    const session = await api<HandoutSession>(`/handout-sessions/${props.sessionId}/${props.paused ? "resume" : "pause"}`, { method: "POST" });
    toast.add({ title: props.paused ? "Session goes on" : "Session paused", icon: props.paused ? "i-lucide-play" : "i-lucide-pause", color: "success" });
    emit("changed", session);
  } catch (error) {
    toast.add({ title: props.paused ? "Could not resume the session" : "Could not pause the session", description: errorMessage(error), color: "error" });
  } finally {
    busy.value = false;
  }
}
</script>

<template>
  <UButton
    :icon="paused ? 'i-lucide-play' : 'i-lucide-pause'"
    :label="paused ? 'Resume' : 'Pause'"
    :color="paused ? 'primary' : 'neutral'"
    :variant="paused ? 'solid' : 'outline'"
    :loading="busy"
    @click="toggle"
  />
</template>

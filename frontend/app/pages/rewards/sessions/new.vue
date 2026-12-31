<script setup lang="ts">
import type { HandoutSession } from "~/types/sessions";

definePageMeta({ auth: true });
useHead({ title: "New hand-out session" });

const toast = useToast();
const route = useRoute();

// "Start session" on a reward picks it already.
const presetReward = typeof route.query.reward === "string" && Number(route.query.reward) ? Number(route.query.reward) : undefined;
const saving = ref(false);

async function create(body: Record<string, unknown>) {
  saving.value = true;
  try {
    const session = await api<HandoutSession>("/handout-sessions", { method: "POST", body });
    toast.add({ title: "Session created", icon: "i-lucide-check", color: "success" });
    await navigateTo(`/rewards/sessions/${session.id}`);
  } catch (error) {
    toast.add({ title: "Could not create the session", description: errorMessage(error), color: "error" });
  } finally {
    saving.value = false;
  }
}
</script>

<template>
  <AppPage title="New hand-out session" icon="i-lucide-radio" narrow>
    <template #leading>
      <UButton to="/rewards/sessions" icon="i-lucide-arrow-left" color="neutral" variant="ghost" aria-label="Back to sessions" />
    </template>

    <RewardsSessionForm :preset-reward="presetReward" :saving="saving" submit-label="Create session" submit-icon="i-lucide-plus" cancel-to="/rewards/sessions" @submit="create" />
  </AppPage>
</template>

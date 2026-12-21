<script setup lang="ts">
import type { Raffle } from "~/types/tools";

// The share link of a raffle. Opening it after login gives access to the raffle.
definePageMeta({ auth: true });
useHead({ title: "Open raffle" });

const route = useRoute();
const token = String(route.params.token);
const failure = ref("");

onMounted(async () => {
  try {
    const raffle = await api<Raffle>(`/raffles/${token}/join`, { method: "POST" });
    await navigateTo(`/raffles/${raffle.token}`, { replace: true });
  } catch (error) {
    failure.value = errorStatus(error) === 404 ? "This raffle doesn't exist anymore." : errorMessage(error);
  }
});
</script>

<template>
  <AppPage title="Raffle" icon="i-lucide-ticket" narrow>
    <UEmpty
      v-if="failure"
      icon="i-lucide-ticket-x"
      title="Could not open the raffle"
      :description="failure"
      :actions="[{ label: 'Back to raffles', to: '/raffles', color: 'neutral', variant: 'outline' }]"
      class="py-16"
    />
    <div v-else class="flex flex-col items-center gap-3 py-16 text-muted">
      <UIcon name="i-lucide-loader-circle" class="size-8 animate-spin" />
      <p>Opening the raffle…</p>
    </div>
  </AppPage>
</template>

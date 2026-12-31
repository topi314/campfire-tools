<script setup lang="ts">
import type { HandoutSessionDetail } from "~/types/sessions";

definePageMeta({ auth: true });

const route = useRoute();
const id = computed(() => route.params.id as string);
const toast = useToast();

const { data } = await useAsyncData(`session-edit-${id.value}`, async () => {
  try {
    return await api<HandoutSessionDetail>(`/handout-sessions/${id.value}`);
  } catch (error) {
    const code = errorStatus(error);
    throw createError({ statusCode: code || 500, statusMessage: code === 404 ? "Session not found" : errorMessage(error), fatal: true });
  }
});

useHead({ title: () => `Edit ${data.value!.session.name}` });
const saving = ref(false);

async function save(body: Record<string, unknown>) {
  saving.value = true;
  try {
    await api(`/handout-sessions/${id.value}`, { method: "PATCH", body });
    toast.add({ title: "Session saved", icon: "i-lucide-check", color: "success" });
    await navigateTo(`/rewards/sessions/${id.value}`);
  } catch (error) {
    toast.add({ title: "Could not save the session", description: errorMessage(error), color: "error" });
  } finally {
    saving.value = false;
  }
}
</script>

<template>
  <AppPage :title="`Edit ${data!.session.name}`" icon="i-lucide-pencil" narrow>
    <template #leading>
      <UButton :to="`/rewards/sessions/${id}`" icon="i-lucide-arrow-left" color="neutral" variant="ghost" aria-label="Back to the session" />
    </template>

    <RewardsSessionForm :detail="data!" :saving="saving" submit-label="Save" submit-icon="i-lucide-check" :cancel-to="`/rewards/sessions/${id}`" @submit="save" />
  </AppPage>
</template>

<script setup lang="ts">
import type { Reward, RewardForm } from "~/types/rewards";

definePageMeta({ auth: true });
useHead({ title: "New reward" });

const toast = useToast();

const form = reactive<RewardForm>({ name: "", description: "", expiresAt: null, codes: "" });
const saving = ref(false);

async function create() {
  saving.value = true;
  try {
    const reward = await api<Reward>("/rewards", { method: "POST", body: form });
    toast.add({ title: "Reward created", description: `${reward.totalCodes.toLocaleString()} codes added.`, icon: "i-lucide-check", color: "success" });
    await navigateTo(`/rewards/${reward.id}`);
  } catch (error) {
    toast.add({ title: "Could not create the reward", description: errorMessage(error), color: "error" });
  } finally {
    saving.value = false;
  }
}
</script>

<template>
  <AppPage title="New reward" icon="i-lucide-gift" narrow>
    <template #leading>
      <UButton to="/rewards" icon="i-lucide-arrow-left" color="neutral" variant="ghost" aria-label="Back to rewards" />
    </template>

    <UCard>
      <form class="flex flex-col gap-5" @submit.prevent="create">
        <UFormField label="Name" required>
          <UInput v-model="form.name" placeholder="Community Day field research" class="w-full" required autofocus />
        </UFormField>

        <UFormField label="Description" hint="Optional">
          <UTextarea v-model="form.description" :rows="3" autoresize class="w-full" />
        </UFormField>

        <UFormField label="Codes expire" hint="Optional" help="Digital codes stop working after a while. Hand-out sessions skip rewards whose codes expired.">
          <RewardsExpiryInput v-model="form.expiresAt" />
        </UFormField>

        <UFormField label="Codes" required help="Paste the codes, one per line. Commas and spaces separate codes too. Codes that are already stored are skipped.">
          <RewardsCodesInput v-model="form.codes" />
        </UFormField>

        <div class="flex justify-end gap-2">
          <UButton to="/rewards" label="Cancel" color="neutral" variant="ghost" />
          <UButton type="submit" label="Create reward" icon="i-lucide-plus" :loading="saving" :disabled="!form.name.trim() || !form.codes.trim()" />
        </div>
      </form>
    </UCard>
  </AppPage>
</template>

<script setup lang="ts">
import type { Reward, RewardDetail, RewardForm } from "~/types/rewards";

definePageMeta({ auth: true });

const route = useRoute();
const id = computed(() => route.params.id as string);
const toast = useToast();
const confirm = useConfirm();

const { data } = await useAsyncData(`reward-edit-${id.value}`, async () => {
  try {
    // Only the reward is needed, so ask for the codes left, usually the shorter list.
    return await api<RewardDetail>(`/rewards/${id.value}`, { query: { filter: "unredeemed" } });
  } catch (error) {
    const status = errorStatus(error);
    throw createError({ statusCode: status || 500, statusMessage: status === 404 ? "Reward not found" : errorMessage(error), fatal: true });
  }
});

const reward = ref<Reward>(data.value!.reward);
useHead({ title: () => `Edit ${reward.value.name}` });

const form = reactive<RewardForm>({ name: reward.value.name, description: reward.value.description, expiresAt: reward.value.expiresAt, codes: "" });
const saving = ref(false);
const busy = ref(false);

async function save() {
  saving.value = true;
  try {
    const before = reward.value.totalCodes;
    reward.value = await api<Reward>(`/rewards/${id.value}`, { method: "PATCH", body: form });
    const added = reward.value.totalCodes - before;
    toast.add({
      title: "Reward saved",
      description: form.codes.trim() ? `${added.toLocaleString()} new ${added === 1 ? "code" : "codes"} added.` : undefined,
      icon: "i-lucide-check",
      color: "success",
    });
    await navigateTo(`/rewards/${id.value}`);
  } catch (error) {
    toast.add({ title: "Could not save the reward", description: errorMessage(error), color: "error" });
  } finally {
    saving.value = false;
  }
}

async function setArchived(archived: boolean) {
  busy.value = true;
  try {
    reward.value = await api<Reward>(`/rewards/${id.value}/${archived ? "archive" : "unarchive"}`, { method: "POST" });
    toast.add({ title: archived ? "Reward archived" : "Reward restored", icon: "i-lucide-check", color: "success" });
  } catch (error) {
    toast.add({ title: "Could not update the reward", description: errorMessage(error), color: "error" });
  } finally {
    busy.value = false;
  }
}

async function remove() {
  const ok = await confirm({
    title: `Delete ${reward.value.name}?`,
    description: `This deletes the reward and all its ${reward.value.totalCodes.toLocaleString()} codes. Reward links you already handed out stop working. This can't be undone.`,
    confirmLabel: "Delete reward",
    danger: true,
  });
  if (!ok) return;
  busy.value = true;
  try {
    await api(`/rewards/${id.value}`, { method: "DELETE" });
    toast.add({ title: "Reward deleted", icon: "i-lucide-trash-2", color: "success" });
    await navigateTo("/rewards");
  } catch (error) {
    toast.add({ title: "Could not delete the reward", description: errorMessage(error), color: "error" });
  } finally {
    busy.value = false;
  }
}
</script>

<template>
  <AppPage :title="`Edit ${reward.name}`" icon="i-lucide-pencil" narrow>
    <template #leading>
      <UButton :to="`/rewards/${id}`" icon="i-lucide-arrow-left" color="neutral" variant="ghost" aria-label="Back to the reward" />
    </template>

    <UCard>
      <template #header>
        <div class="flex flex-wrap items-center gap-2">
          <h2 class="font-semibold">Details</h2>
          <UBadge v-if="reward.archived" label="Archived" color="neutral" variant="subtle" icon="i-lucide-archive" />
          <span class="ms-auto text-sm text-muted tabular">{{ reward.redeemedCodes.toLocaleString() }} of {{ reward.totalCodes.toLocaleString() }} codes handed out</span>
        </div>
      </template>

      <form class="flex flex-col gap-5" @submit.prevent="save">
        <UFormField label="Name" required>
          <UInput v-model="form.name" class="w-full" required />
        </UFormField>

        <UFormField label="Description" hint="Optional">
          <UTextarea v-model="form.description" :rows="3" autoresize class="w-full" />
        </UFormField>

        <UFormField label="Codes expire" hint="Optional" help="Digital codes stop working after a while. Hand-out sessions skip rewards whose codes expired.">
          <RewardsExpiryInput v-model="form.expiresAt" />
        </UFormField>

        <UFormField label="Add codes" hint="Optional" help="Leave this empty to keep the codes as they are. New codes are added to the ones the reward already has.">
          <RewardsCodesInput v-model="form.codes" placeholder="New codes, one per line" />
        </UFormField>

        <div class="flex justify-end gap-2">
          <UButton :to="`/rewards/${id}`" label="Cancel" color="neutral" variant="ghost" />
          <UButton type="submit" label="Save" :loading="saving" :disabled="!form.name.trim()" />
        </div>
      </form>
    </UCard>

    <UCard :ui="{ root: 'ring-error/30' }">
      <template #header>
        <h2 class="font-semibold">Archive or delete</h2>
      </template>
      <div class="flex flex-col gap-4">
        <div class="flex flex-col sm:flex-row sm:items-center gap-3">
          <p class="flex-1 text-sm text-muted">
            <template v-if="reward.archived">This reward is archived. Restoring it puts it back on your list of rewards.</template>
            <template v-else>Archiving hides the reward from your list. Its codes and reward links keep working.</template>
          </p>
          <UButton
            v-if="reward.archived"
            label="Restore"
            icon="i-lucide-archive-restore"
            color="neutral"
            variant="outline"
            :loading="busy"
            @click="setArchived(false)"
          />
          <UButton v-else label="Archive" icon="i-lucide-archive" color="neutral" variant="outline" :loading="busy" @click="setArchived(true)" />
        </div>
        <USeparator />
        <div class="flex flex-col sm:flex-row sm:items-center gap-3">
          <p class="flex-1 text-sm text-muted">Deleting removes the reward and all its codes for good.</p>
          <UButton label="Delete reward" icon="i-lucide-trash-2" color="error" variant="soft" :disabled="busy" @click="remove" />
        </div>
      </div>
    </UCard>
  </AppPage>
</template>

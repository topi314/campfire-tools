<script setup lang="ts">
import type { RewardHandOut } from "~/types/rewards";

definePageMeta({ auth: true });

const route = useRoute();
const id = computed(() => route.params.id as string);
const toast = useToast();

const { data, refresh } = await useAsyncData(`reward-hand-out-${id.value}`, async () => {
  try {
    return await api<RewardHandOut>(`/rewards/${id.value}/hand-out`);
  } catch (error) {
    const code = errorStatus(error);
    throw createError({ statusCode: code || 500, statusMessage: code === 404 ? "Reward not found" : errorMessage(error), fatal: true });
  }
});

const reward = computed(() => data.value!.reward);
const code = computed(() => data.value!.code);
useHead({ title: () => `Hand out ${reward.value.name}` });

const marking = ref(false);

async function next() {
  if (!code.value) return;
  marking.value = true;
  try {
    await api(`/rewards/${id.value}/codes/${code.value.id}/mark-used`, { method: "POST" });
    await refresh();
  } catch (error) {
    toast.add({ title: "Could not mark the code as handed out", description: errorMessage(error), color: "error" });
  } finally {
    marking.value = false;
  }
}
</script>

<template>
  <AppPage :title="reward.name" icon="i-lucide-qr-code" narrow>
    <template #leading>
      <UButton :to="`/rewards/${id}`" icon="i-lucide-arrow-left" color="neutral" variant="ghost" aria-label="Back to the reward" />
    </template>

    <UCard class="mx-auto w-full max-w-lg" :ui="{ body: 'flex flex-col items-center gap-6 sm:p-8' }">
      <div class="flex w-full flex-col gap-1.5">
        <div class="flex items-baseline justify-between text-sm">
          <span class="text-muted">
            <span class="font-semibold text-default tabular">{{ reward.redeemedCodes.toLocaleString() }}</span> of
            <span class="tabular">{{ reward.totalCodes.toLocaleString() }}</span> handed out
          </span>
          <span class="text-muted tabular">{{ (reward.totalCodes - reward.redeemedCodes).toLocaleString() }} left</span>
        </div>
        <UProgress :model-value="reward.redeemedCodes" :max="Math.max(reward.totalCodes, 1)" :color="code ? 'primary' : 'success'" />
      </div>

      <template v-if="code">
        <RewardsQrCode :key="code.id" :src="code.qrurl" size="lg" />

        <div class="flex flex-col items-center gap-2">
          <p class="text-xs font-medium uppercase tracking-wider text-dimmed">Code</p>
          <div class="flex items-center gap-3">
            <span class="font-mono text-2xl sm:text-3xl font-bold tracking-wider break-all text-center">{{ code.code }}</span>
            <CopyButton :value="code.code" />
          </div>
          <div class="flex flex-wrap items-center justify-center gap-x-3 gap-y-1 text-sm text-muted">
            <span class="tabular">Link opened {{ code.visitedCount === 1 ? "once" : `${code.visitedCount.toLocaleString()} times` }}</span>
            <span aria-hidden="true">·</span>
            <a :href="code.rewardUrl" target="_blank" rel="noopener noreferrer" class="inline-flex items-center gap-1 hover:text-default underline-offset-2 hover:underline">
              Reward link <UIcon name="i-lucide-external-link" class="size-3.5" />
            </a>
            <CopyButton :value="code.rewardUrl" size="xs" label="Copy link" />
          </div>
        </div>

        <div class="flex w-full flex-col gap-2">
          <UButton
            label="Mark as handed out, next code"
            icon="i-lucide-circle-check"
            size="xl"
            block
            :loading="marking"
            @click="next"
          />
          <UButton :to="code.storeUrl" target="_blank" label="Open in the web store" icon="i-lucide-external-link" color="neutral" variant="outline" block>
            <template #leading>
              <img src="/webstore.png" alt="" class="size-5" />
            </template>
          </UButton>
        </div>

        <p class="text-center text-xs text-dimmed">
          Let them scan the QR code. It opens a page with the code and a button to redeem it in the web store.
        </p>
      </template>

      <UEmpty
        v-else
        icon="i-lucide-party-popper"
        title="All codes are handed out"
        description="Add more codes to keep handing out this reward."
        :actions="[
          { label: 'Add codes', icon: 'i-lucide-plus', to: `/rewards/${id}/edit` },
          { label: 'See the codes', color: 'neutral', variant: 'outline', to: `/rewards/${id}` },
        ]"
        variant="naked"
      />
    </UCard>
  </AppPage>
</template>

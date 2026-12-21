<script setup lang="ts">
import type { RedeemCode } from "~/types/rewards";

// The page behind the QR codes of rewards. People open it on their phones, so it stays short and big.
definePageMeta({ layout: "public" });
useHead({ title: "Redeem your reward" });

const route = useRoute();
const redeemCode = computed(() => (typeof route.query.code === "string" ? route.query.code : ""));

// Every look counts as a visit of the reward link, so it is loaded once and not refreshed.
const { data, status } = await useAsyncData(
  `redeem-${redeemCode.value}`,
  async () => {
    if (!redeemCode.value) return null;
    try {
      return await api<RedeemCode>("/redeem", { query: { code: redeemCode.value } });
    } catch (error) {
      if (errorStatus(error) === 404) return null;
      throw error;
    }
  },
  { lazy: true },
);
</script>

<template>
  <UCard class="w-full max-w-md" :ui="{ body: 'flex flex-col items-center gap-6 p-6 sm:p-8 text-center' }">
    <template v-if="status === 'pending'">
      <USkeleton class="size-14 rounded-full" />
      <USkeleton class="h-7 w-56" />
      <USkeleton class="h-16 w-full" />
      <USkeleton class="h-12 w-full" />
    </template>

    <template v-else-if="status === 'error'">
      <div class="flex size-14 items-center justify-center rounded-full bg-error/10">
        <UIcon name="i-lucide-cloud-off" class="size-7 text-error" />
      </div>
      <div class="flex flex-col gap-2">
        <h1 class="text-xl font-semibold">Something went wrong</h1>
        <p class="text-muted">Your reward can't be loaded right now. Please try again in a moment.</p>
      </div>
      <UButton label="Try again" icon="i-lucide-refresh-cw" color="neutral" variant="outline" @click="reloadNuxtApp()" />
    </template>

    <template v-else-if="data">
      <div class="flex size-14 items-center justify-center rounded-full bg-primary/10">
        <UIcon name="i-lucide-gift" class="size-7 text-primary" />
      </div>
      <div class="flex flex-col gap-2">
        <h1 class="text-2xl font-bold">Congratulations!</h1>
        <p class="text-muted">You've earned a reward code. Redeem it in the Pokémon GO Web Store to claim your reward.</p>
      </div>

      <div class="flex w-full flex-col gap-2">
        <p class="text-xs font-medium uppercase tracking-wider text-dimmed">Your code</p>
        <div class="flex items-center justify-center gap-3 rounded-lg bg-elevated px-4 py-4 ring-1 ring-default">
          <span class="font-mono text-2xl sm:text-3xl font-bold tracking-wider break-all select-all">{{ data.code }}</span>
          <CopyButton :value="data.code" />
        </div>
      </div>

      <div class="flex w-full flex-col gap-3">
        <UButton :to="data.storeUrl" target="_blank" size="xl" block label="Redeem in the Web Store">
          <template #leading>
            <img src="/webstore.png" alt="" class="size-6 rounded" />
          </template>
        </UButton>
        <p class="text-sm text-muted">The button opens the web store with your code already filled in. You can also copy the code and enter it yourself.</p>
      </div>
    </template>

    <template v-else>
      <div class="flex size-14 items-center justify-center rounded-full bg-warning/10">
        <UIcon name="i-lucide-ticket-x" class="size-7 text-warning" />
      </div>
      <div class="flex flex-col gap-2">
        <h1 class="text-xl font-semibold">This reward link doesn't work</h1>
        <p class="text-muted">
          Please check that you opened the whole link, or scan the QR code again. If it still doesn't work, ask your Community
          Ambassador for help.
        </p>
      </div>
    </template>
  </UCard>
</template>

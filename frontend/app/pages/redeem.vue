<script setup lang="ts">
import type { RedeemCode } from "~/types/rewards";

// The page behind the QR codes of rewards. People open it on their phones, so it stays short and big.
definePageMeta({ layout: "public" });
const { t } = useRedeemText();
useHead({ title: () => t("pageRedeem") });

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
  <div class="flex w-full max-w-md flex-col items-center gap-3">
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
          <h1 class="text-xl font-semibold">{{ t("wrongTitle") }}</h1>
          <p class="text-muted">{{ t("wrong") }}</p>
        </div>
        <UButton :label="t('tryAgain')" icon="i-lucide-refresh-cw" color="neutral" variant="outline" @click="reloadNuxtApp()" />
      </template>

      <template v-else-if="data">
        <div class="flex size-14 items-center justify-center rounded-full bg-primary/10">
          <UIcon name="i-lucide-gift" class="size-7 text-primary" />
        </div>
        <div class="flex flex-col gap-2">
          <h1 class="text-2xl font-bold">{{ t("congratulations") }}</h1>
          <p class="text-muted">{{ t("earnedOne") }}</p>
        </div>

        <RewardsRedeemGroup :label="t('yourCode')" :codes="[data]" />
      </template>

      <template v-else>
        <div class="flex size-14 items-center justify-center rounded-full bg-warning/10">
          <UIcon name="i-lucide-ticket-x" class="size-7 text-warning" />
        </div>
        <div class="flex flex-col gap-2">
          <h1 class="text-xl font-semibold">{{ t("badRedeemTitle") }}</h1>
          <p class="text-muted">{{ t("bad") }}</p>
        </div>
      </template>
    </UCard>
    <RewardsRedeemLanguage />
  </div>
</template>

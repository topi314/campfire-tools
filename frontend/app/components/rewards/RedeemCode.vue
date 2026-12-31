<script setup lang="ts">
// RewardsRedeemCode is one code on the pages people open from a QR code: the code to copy and the button that opens
// the web store with it filled in. The redeem page of single codes and the claim page of hand-out sessions both use it,
// so they look the same.
defineProps<{ code: string; storeUrl: string }>();

const { t } = useRedeemText();
</script>

<template>
  <div class="flex w-full flex-col gap-3">
    <div class="flex items-center justify-center gap-3 rounded-lg bg-elevated px-4 py-4 ring-1 ring-default">
      <span class="font-mono text-2xl sm:text-3xl font-bold tracking-wider break-all select-all" dir="ltr">{{ code }}</span>
      <CopyButton :value="code" :name="t('copy')" />
    </div>
    <UButton :to="storeUrl" target="_blank" size="xl" block :label="t('redeem')">
      <template #leading>
        <img src="/webstore.png" alt="" class="size-6 rounded" />
      </template>
    </UButton>
  </div>
</template>

<script setup lang="ts">
import type { RewardCode } from "~/types/rewards";

// RewardsCodeModal shows one code with its QR code and links, to hand it out without the hand-out page.
defineProps<{ code: RewardCode }>();
</script>

<template>
  <UModal title="Reward code" :description="code.redeemedAt ? 'This code is handed out already.' : 'Let them scan the QR code, or send them the reward link.'">
    <template #body>
      <div class="flex flex-col items-center gap-4">
        <RewardsQrCode :src="code.qrurl" />
        <div class="flex items-center gap-2">
          <span class="font-mono text-lg font-semibold tracking-wide break-all">{{ code.code }}</span>
          <CopyButton :value="code.code" />
        </div>
        <div class="flex w-full items-center gap-2">
          <UInput :model-value="code.rewardUrl" readonly class="flex-1" :ui="{ base: 'font-mono text-xs' }" aria-label="Reward link" />
          <CopyButton :value="code.rewardUrl" label="Copy link" />
        </div>
        <p class="text-sm text-muted tabular">
          Link opened {{ code.visitedCount === 1 ? "once" : `${code.visitedCount.toLocaleString()} times` }}
        </p>
      </div>
    </template>
  </UModal>
</template>

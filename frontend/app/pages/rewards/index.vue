<script setup lang="ts">
import type { Reward } from "~/types/rewards";

definePageMeta({ auth: true });
useHead({ title: "Rewards" });

const route = useRoute();
const tabs = useRewardsTabs();
const router = useRouter();

// The switch is kept in the URL, so going back from a reward keeps it.
const showArchived = computed({
  get: () => route.query.archived === "true",
  set: (value: boolean) => router.replace({ query: { ...route.query, archived: value ? "true" : undefined } }),
});

const {
  data: rewards,
  status,
  error,
} = await useAsyncData("rewards", () => api<Reward[]>("/rewards", { query: { archived: showArchived.value ? "true" : undefined } }), {
  default: () => [],
  watch: [showArchived],
  lazy: true,
});

function expired(reward: Reward): boolean {
  return !!reward.expiresAt && new Date(reward.expiresAt).getTime() <= Date.now();
}

function percent(reward: Reward): number {
  return reward.totalCodes ? Math.round((reward.redeemedCodes / reward.totalCodes) * 100) : 0;
}
</script>

<template>
  <AppPage title="Rewards" icon="i-lucide-gift" :tabs="tabs">
    <template #actions>
      <USwitch v-model="showArchived" label="Show archived" size="sm" />
      <UButton to="/rewards/new" icon="i-lucide-plus" label="New reward" />
    </template>

    <p class="text-sm text-muted max-w-2xl">
      Rewards hold digital codes, like web store offer codes, that you hand out to your club members. Each code gets its own
      link and QR code, which opens a page with the code ready to redeem.
    </p>

    <UAlert v-if="error" color="error" variant="subtle" icon="i-lucide-circle-alert" title="Could not load your rewards" :description="errorMessage(error)" />

    <div v-else-if="status === 'pending' && !rewards.length" class="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
      <USkeleton v-for="i in 3" :key="i" class="h-44 rounded-lg" />
    </div>

    <UEmpty
      v-else-if="!rewards.length"
      icon="i-lucide-gift"
      :title="showArchived ? 'No rewards yet' : 'No active rewards'"
      description="Create a reward and paste the codes you got, then hand them out one by one."
      :actions="[{ label: 'New reward', icon: 'i-lucide-plus', to: '/rewards/new' }]"
      variant="naked"
      class="py-12"
    />

    <div v-else class="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
      <UCard v-for="reward in rewards" :key="reward.id" :class="reward.archived ? 'opacity-70' : ''" :ui="{ body: 'flex flex-col gap-4 h-full' }">
        <div class="flex items-start justify-between gap-3">
          <div class="min-w-0">
            <NuxtLink :to="`/rewards/${reward.id}`" class="font-semibold hover:underline underline-offset-2 break-words">{{ reward.name }}</NuxtLink>
            <p v-if="reward.description" class="mt-1 text-sm text-muted line-clamp-2">{{ reward.description }}</p>
          </div>
          <div class="flex shrink-0 items-start gap-1">
            <div class="flex flex-col items-end gap-1">
              <UBadge v-if="reward.archived" label="Archived" color="neutral" variant="subtle" icon="i-lucide-archive" />
              <UBadge v-if="expired(reward)" label="Expired" color="error" variant="subtle" icon="i-lucide-calendar-x" />
              <UBadge v-else-if="reward.expiresAt" color="neutral" variant="subtle" icon="i-lucide-calendar-clock">
                Expires&nbsp;<LocalTime :value="reward.expiresAt" format="precise" />
              </UBadge>
            </div>
            <UButton
              :to="`/rewards/${reward.id}/edit`"
              icon="i-lucide-pencil"
              color="neutral"
              variant="ghost"
              size="sm"
              square
              :aria-label="`Edit ${reward.name}`"
              class="-me-2 -mt-1"
            />
          </div>
        </div>

        <div class="mt-auto flex flex-col gap-1.5">
          <div class="flex items-baseline justify-between text-sm">
            <span class="text-muted">
              <span class="font-medium text-default tabular">{{ reward.redeemedCodes }}</span> of
              <span class="tabular">{{ reward.totalCodes }}</span> handed out
            </span>
            <span class="text-xs text-dimmed tabular">{{ percent(reward) }}%</span>
          </div>
          <UProgress :model-value="reward.redeemedCodes" :max="Math.max(reward.totalCodes, 1)" size="sm" :color="reward.redeemedCodes >= reward.totalCodes && reward.totalCodes > 0 ? 'success' : 'primary'" />
        </div>

        <div class="flex gap-2">
          <UButton
            :to="`/rewards/${reward.id}/hand-out`"
            icon="i-lucide-qr-code"
            label="Hand out"
            :disabled="reward.redeemedCodes >= reward.totalCodes"
            class="flex-1 justify-center"
          />
          <UButton :to="`/rewards/${reward.id}`" icon="i-lucide-list" label="Codes" color="neutral" variant="outline" class="flex-1 justify-center" />
        </div>
      </UCard>
    </div>
  </AppPage>
</template>

<script setup lang="ts">
import type { HandoutSession } from "~/types/sessions";

definePageMeta({ auth: true });
useHead({ title: "Hand-out sessions" });

const tabs = useRewardsTabs();

const { data: sessions, status, error } = await useAsyncData("sessions", () => api<HandoutSession[]>("/handout-sessions"), { default: () => [], lazy: true });
</script>

<template>
  <AppPage title="Rewards" icon="i-lucide-gift" :tabs="tabs">
    <template #actions>
      <UButton to="/rewards/sessions/new" icon="i-lucide-plus" label="New session" />
    </template>

    <p class="text-sm text-muted max-w-2xl">
      A hand-out session gives codes of your rewards to everyone who scans its QR code, a few codes of each reward per
      person, until they run out. The QR code changes every few seconds, so a photo of it stops working soon. Or keep it
      the same and print it.
    </p>

    <UAlert v-if="error" color="error" variant="subtle" icon="i-lucide-circle-alert" title="Could not load your sessions" :description="errorMessage(error)" />

    <div v-else-if="status === 'pending' && !sessions.length" class="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
      <USkeleton v-for="i in 3" :key="i" class="h-36 rounded-lg" />
    </div>

    <UEmpty
      v-else-if="!sessions.length"
      icon="i-lucide-qr-code"
      title="No hand-out sessions yet"
      description="Start a session, pick the rewards to hand out and show its QR code at your event."
      :actions="[{ label: 'New session', icon: 'i-lucide-plus', to: '/rewards/sessions/new' }]"
      variant="naked"
      class="py-12"
    />

    <div v-else class="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
      <UCard v-for="session in sessions" :key="session.id" :class="session.status === 'ended' ? 'opacity-70' : ''" :ui="{ body: 'flex flex-col gap-3 h-full' }">
        <div class="flex items-start justify-between gap-3">
          <NuxtLink :to="`/rewards/sessions/${session.id}`" class="font-semibold hover:underline underline-offset-2 break-words">{{ session.name }}</NuxtLink>
          <RewardsSessionStatus :status="session.status" class="shrink-0" />
        </div>
        <dl class="grid grid-cols-[auto_1fr] gap-x-3 gap-y-1 text-sm">
          <dt class="text-muted">{{ session.status === "upcoming" ? "Starts" : "Started" }}</dt>
          <dd><LocalTime :value="session.startsAt" format="relative" /></dd>
          <dt class="text-muted">{{ session.status === "ended" ? "Ended" : "Ends" }}</dt>
          <dd><LocalTime :value="session.endsAt" format="relative" /></dd>
          <dt class="text-muted">Claimed by</dt>
          <dd class="tabular">{{ session.claims === 1 ? "1 person" : `${session.claims.toLocaleString()} people` }}</dd>
        </dl>
        <div class="mt-auto flex gap-2">
          <UButton
            v-if="session.status !== 'ended'"
            :to="`/rewards/sessions/${session.id}/present`"
            target="_blank"
            icon="i-lucide-presentation"
            label="Present"
            class="flex-1 justify-center"
          />
          <UButton :to="`/rewards/sessions/${session.id}`" icon="i-lucide-list" label="Details" color="neutral" variant="outline" class="flex-1 justify-center" />
        </div>
      </UCard>
    </div>
  </AppPage>
</template>

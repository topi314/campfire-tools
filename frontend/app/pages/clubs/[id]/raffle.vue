<script setup lang="ts">
// The raffle tab of a club: run a raffle with events picked from the club.
definePageMeta({ auth: true });

const route = useRoute();
const clubId = computed(() => String(route.params.id));
const prefill = computed(() => (typeof route.query.event === "string" ? route.query.event : undefined));
</script>

<template>
  <div class="flex flex-col gap-6">
    <UCard>
      <template #header>
        <div class="flex flex-wrap items-start justify-between gap-2">
          <div>
            <h2 class="font-semibold">New raffle</h2>
            <p class="text-sm text-muted">Pick events of the club and draw winners from the people who went.</p>
          </div>
          <div class="flex gap-2">
            <UButton to="/raffles" label="All raffles" icon="i-lucide-ticket" color="neutral" variant="outline" size="sm" />
            <UButton to="/raffles/blocked" label="Blocked members" icon="i-lucide-user-x" color="neutral" variant="outline" size="sm" />
          </div>
        </div>
      </template>
      <ToolsRaffleForm :key="clubId" :club-id="clubId" :event="prefill" />
    </UCard>
  </div>
</template>

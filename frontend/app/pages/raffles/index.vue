<script setup lang="ts">
import type { Raffle } from "~/types/tools";

useHead({ title: "Raffles" });

const route = useRoute();
const { user } = useAuth();

const { data: raffles, status } = await useAsyncData("raffles", () => api<Raffle[]>("/raffles"), { default: () => [], lazy: true });

const { page, search } = useListState();
const filtered = computed(() => {
  const q = search.value.trim().toLowerCase();
  return q ? raffles.value.filter((raffle) => raffle.title?.toLowerCase().includes(q) || String(raffle.id) === q.replace(/^#/, "")) : raffles.value;
});
const shown = computed(() => filtered.value.slice((page.value - 1) * LIST_PAGE_SIZE, page.value * LIST_PAGE_SIZE));

const prefill = computed(() => (typeof route.query.event === "string" ? route.query.event : undefined));
</script>

<template>
  <AppPage title="Raffles" icon="i-lucide-ticket">
    <template #actions>
      <UButton v-if="user" to="/raffles/blocked" label="Blocked members" icon="i-lucide-user-x" color="neutral" variant="outline" />
    </template>

    <div class="grid items-start gap-6 xl:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
      <UCard>
        <template #header>
          <h2 class="font-semibold">New raffle</h2>
          <p class="text-sm text-muted">Draw winners from the people who went to your events.</p>
        </template>
        <ToolsRaffleForm :event="prefill" />
      </UCard>

      <UCard :ui="{ body: 'p-0 sm:p-0' }">
        <template #header>
          <div class="flex flex-wrap items-center justify-between gap-3">
            <h2 class="flex items-center gap-2 font-semibold">
              Your raffles
              <UBadge v-if="raffles.length" :label="filtered.length.toLocaleString()" variant="subtle" color="neutral" />
            </h2>
            <UInput v-if="raffles.length" v-model="search" icon="i-lucide-search" placeholder="Search raffles…" size="sm" class="w-full sm:w-56" />
          </div>
        </template>

        <UEmpty
          v-if="!user"
          icon="i-lucide-lock"
          title="Log in to keep your raffles"
          description="Raffles you make while logged in show up here, and you can share them with your co-hosts."
          :actions="[{ label: 'Log in', icon: 'i-simple-icons-discord', to: { path: '/login', query: { rd: '/raffles' } } }]"
          class="py-10"
        />
        <div v-else-if="status === 'pending' && !raffles.length" class="flex flex-col gap-3 p-4">
          <USkeleton v-for="i in 4" :key="i" class="h-12 w-full" />
        </div>
        <UEmpty v-else-if="!raffles.length" icon="i-lucide-ticket" title="No raffles yet" description="Your raffles and the ones shared with you show up here." class="py-10" />
        <UEmpty v-else-if="!filtered.length" icon="i-lucide-search-x" title="No raffles match your search" class="py-10" />
        <ul v-else class="divide-y divide-default">
          <li v-for="raffle in shown" :key="raffle.token">
            <NuxtLink :to="`/raffles/${raffle.token}`" class="flex items-center gap-3 px-4 py-3 transition hover:bg-elevated/50">
              <div class="flex size-9 shrink-0 items-center justify-center rounded-lg bg-primary/10 text-primary">
                <UIcon name="i-lucide-ticket" class="size-4" />
              </div>
              <div class="min-w-0 flex-1">
                <p class="truncate font-medium">{{ raffle.title || `#${raffle.id}` }}</p>
                <p class="text-xs text-muted">
                  <LocalTime :value="raffle.createdAt" format="relative" />
                  · {{ raffle.eventCount }} {{ raffle.eventCount === 1 ? "event" : "events" }} · {{ raffle.winnerCount }}
                  {{ raffle.winnerCount === 1 ? "winner" : "winners" }}
                </p>
              </div>
              <UIcon name="i-lucide-chevron-right" class="text-dimmed" />
            </NuxtLink>
          </li>
        </ul>
        <ListPager v-model:page="page" :total="filtered.length" />
      </UCard>
    </div>
  </AppPage>
</template>

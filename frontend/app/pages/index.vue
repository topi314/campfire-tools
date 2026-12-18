<script setup lang="ts">
useHead({ title: "Campfire Tools" });

const { user } = useAuth();
const { tools, tracker } = useNavigation();
const { clubs: pinned } = usePinnedClubs();

const descriptions: Record<string, string> = {
  "/raffles": "Draw winners from the people who checked in to your events.",
  "/checklists": "Tick off who got their reward, together with your co-hosts.",
  "/export": "Download who accepted and checked in as CSV.",
  "/lookup": "See who accepted and checked in to any event.",
  "/clubs": "Stats, events and members of the clubs you track.",
  "/members": "Find a member and the events they went to.",
  "/event-stats": "Compare check-ins of big events across clubs.",
  "/rewards": "Hand out digital codes and see which were redeemed.",
  "/wrapped": "Make a year in review for your club.",
};
</script>

<template>
  <AppPage title="Home" icon="i-lucide-house">
    <div>
      <h1 class="text-2xl font-semibold">{{ user ? `Hi ${user.displayName}` : "Welcome to Campfire Tools" }}</h1>
      <p class="text-muted mt-1">Tools for Campfire club organizers.</p>
    </div>

    <section v-if="pinned.length" class="flex flex-col gap-3">
      <h2 class="text-sm font-medium text-muted">Pinned clubs</h2>
      <div class="grid gap-3 sm:grid-cols-2 xl:grid-cols-3">
        <UCard v-for="club in pinned" :key="club.id" as="article" class="hover:ring-primary/50 transition">
          <NuxtLink :to="`/clubs/${club.id}`" class="flex items-center gap-3">
            <UAvatar :src="club.avatarUrl || undefined" :alt="club.name" size="lg" />
            <span class="font-medium truncate">{{ club.name }}</span>
            <UIcon name="i-lucide-chevron-right" class="ml-auto text-dimmed" />
          </NuxtLink>
        </UCard>
      </div>
    </section>

    <section v-for="group in [{ name: 'Tools', items: tools }, { name: 'Tracker', items: tracker }]" :key="group.name" class="flex flex-col gap-3">
      <template v-if="group.items.length">
        <h2 class="text-sm font-medium text-muted">{{ group.name }}</h2>
        <div class="grid gap-3 sm:grid-cols-2 xl:grid-cols-3">
          <NuxtLink v-for="item in group.items" :key="String(item.to)" :to="item.to" class="group">
            <UCard class="h-full transition group-hover:ring-primary/50">
              <div class="flex gap-3">
                <div class="flex size-10 shrink-0 items-center justify-center rounded-lg bg-primary/10 text-primary">
                  <UIcon :name="item.icon!" class="size-5" />
                </div>
                <div>
                  <p class="font-medium">{{ item.label }}</p>
                  <p class="text-sm text-muted">{{ descriptions[String(item.to)] }}</p>
                </div>
              </div>
            </UCard>
          </NuxtLink>
        </div>
      </template>
    </section>

    <UAlert
      v-if="!user"
      icon="i-lucide-lock"
      color="neutral"
      variant="subtle"
      title="More with login"
      description="Log in with Discord to track clubs, see stats, hand out rewards and make a Wrapped."
    />
  </AppPage>
</template>

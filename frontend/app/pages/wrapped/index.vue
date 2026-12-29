<script setup lang="ts">
import type { WrappedGallery, WrappedGalleryItem } from "~/types/wrapped";

definePageMeta({ auth: true });
useHead({ title: "Wrapped" });

const { data, status, error } = await useAsyncData("wrapped-gallery", () => api<WrappedGallery>("/wrapped"), {
  default: () => ({ clubs: [], saved: [] }),
  lazy: true,
});

const clubItems = computed(() =>
  data.value.clubs.map((club) => ({
    value: club.id,
    label: club.name,
    avatar: { src: club.avatarUrl || "/default.png", alt: club.name },
    // Pinned clubs come first.
    icon: club.pinned ? "i-lucide-pin" : undefined,
  })),
);
const picked = ref<string>();
watch(
  () => data.value.clubs,
  (clubs) => {
    if (!picked.value && clubs[0]?.pinned) {
      picked.value = clubs[0].id;
    }
  },
  { immediate: true },
);

// The gallery shows one year, the current one unless the URL picks another.
const route = useRoute();
const router = useRouter();
const currentYear = new Date().getFullYear();
const year = computed({
  get: () => Number(route.query.year) || currentYear,
  set: (value: number) => router.replace({ query: { ...route.query, year: value === currentYear ? undefined : String(value) } }),
});
const yearItems = computed(() =>
  [...new Set([currentYear, year.value, ...data.value.saved.map((saved) => saved.year)])].sort((a, b) => b - a).map((y) => ({ value: y, label: String(y) })),
);
const shown = computed(() => data.value.saved.filter((saved) => saved.year === year.value));

const watching = ref<WrappedGalleryItem | null>(null);
const exporting = ref(false);
const open = computed({
  get: () => !!watching.value,
  set: (value: boolean) => {
    if (!value) {
      watching.value = null;
    }
  },
});
</script>

<template>
  <AppPage title="Wrapped" icon="i-lucide-sparkles">
    <p class="max-w-2xl text-sm text-muted">Turn a club's year into a video, or watch what others have made.</p>

    <UAlert v-if="error" color="error" variant="subtle" icon="i-lucide-circle-alert" title="Could not load the Wrappeds" :description="errorMessage(error)" />

    <template v-else>
      <UCard>
        <template #header>
          <div class="flex items-center gap-2">
            <UIcon name="i-lucide-wand-sparkles" class="size-5 text-primary" />
            <h2 class="font-semibold">Make one for your club</h2>
          </div>
        </template>
        <USkeleton v-if="status === 'pending' && !data.clubs.length" class="h-9 w-full max-w-md" />
        <UEmpty
          v-else-if="!data.clubs.length"
          icon="i-lucide-tent"
          title="No clubs with events yet"
          description="Import a club first, then make a Wrapped of its year."
          :actions="[{ label: 'Import a club', icon: 'i-lucide-plus', to: '/clubs/import' }]"
          variant="naked"
        />
        <form v-else class="flex max-w-xl flex-col gap-2 sm:flex-row" @submit.prevent="picked && navigateTo(`/wrapped/${picked}`)">
          <USelectMenu
            v-model="picked"
            :items="clubItems"
            value-key="value"
            placeholder="Pick your club…"
            aria-label="Club"
            class="flex-1"
            :search-input="{ placeholder: 'Search clubs…' }"
          />
          <UButton type="submit" label="Open editor" trailing-icon="i-lucide-arrow-right" :disabled="!picked" />
        </form>
      </UCard>

      <section class="flex flex-col gap-3">
        <div class="flex items-center justify-between gap-2">
          <h2 class="flex items-center gap-2 font-semibold">
            Gallery
            <UBadge v-if="shown.length" :label="String(shown.length)" color="neutral" variant="subtle" />
          </h2>
          <USelect v-model="year" :items="yearItems" size="sm" icon="i-lucide-calendar" aria-label="Year" class="w-28" />
        </div>

        <div v-if="status === 'pending' && !data.saved.length" class="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-4 xl:grid-cols-6">
          <USkeleton v-for="i in 6" :key="i" class="aspect-[9/16] rounded-xl" />
        </div>

        <UEmpty
          v-else-if="!shown.length"
          icon="i-lucide-clapperboard"
          :title="`Nothing saved for ${year} yet`"
          description="When a club saves its Wrapped, everyone with access to the tracker can watch it here."
          variant="naked"
          class="py-8"
        />

        <ul v-else class="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-4 xl:grid-cols-6">
          <li v-for="saved in shown" :key="`${saved.clubId}-${saved.year}`">
            <button
              type="button"
              class="group flex w-full flex-col gap-2 text-left"
              :aria-label="`Watch ${saved.clubName} ${saved.year}`"
              @click="watching = saved"
            >
              <span class="relative block aspect-[9/16] w-full overflow-hidden rounded-xl bg-elevated ring ring-default transition group-hover:ring-primary">
                <img v-if="saved.posterUrl" :src="saved.posterUrl" alt="" loading="lazy" class="size-full object-cover transition group-hover:scale-[1.02]" />
                <span v-else class="flex size-full items-center justify-center">
                  <UAvatar :src="saved.avatarUrl || '/default.png'" :alt="saved.clubName" size="3xl" />
                </span>
                <span class="absolute inset-0 flex items-center justify-center bg-black/0 transition group-hover:bg-black/30">
                  <span class="flex size-12 items-center justify-center rounded-full bg-black/60 text-white opacity-80 transition group-hover:scale-110 group-hover:opacity-100">
                    <UIcon name="i-lucide-play" class="size-6" />
                  </span>
                </span>
              </span>
              <span class="min-w-0">
                <span class="block truncate font-medium">{{ saved.clubName }}</span>
                <span class="block truncate text-xs text-muted">{{ saved.year }}{{ saved.savedBy ? ` · by ${saved.savedBy}` : "" }}</span>
              </span>
            </button>
          </li>
        </ul>
      </section>
    </template>

    <UModal
      v-model:open="open"
      :title="watching ? `${watching.clubName} ${watching.year}` : ''"
      :dismissible="!exporting"
      :ui="{ content: 'sm:max-w-xl', body: 'p-3 sm:p-4' }"
    >
      <template #description>
        <NuxtLink v-if="watching" :to="`/clubs/${watching.clubId}/wrapped?year=${watching.year}`" class="text-sm text-primary hover:underline">
          Open on the club's page
        </NuxtLink>
      </template>
      <template #body>
        <WrappedPlayer
          v-if="watching"
          :club-id="watching.clubId"
          :year="watching.year"
          :name="watching.clubName"
          autoplay
          max-height="min(60dvh, 720px)"
          @exporting="exporting = $event"
        />
      </template>
    </UModal>
  </AppPage>
</template>

<script setup lang="ts">
import type { ShownWrapped, WrappedInfo } from "~/types/wrapped";
import { remember } from "~/wrapped/playback";

definePageMeta({ auth: true });

const route = useRoute();
const router = useRouter();
const confirm = useConfirm();
const clubId = computed(() => String(route.params.id));

const year = computed({
  get: () => Number(route.query.year) || undefined,
  set: (value?: number) => router.replace({ query: { ...route.query, year: value ? String(value) : undefined } }),
});

const { data: info, status, error } = await useAsyncData(
  () => `club-wrapped-${clubId.value}-${year.value ?? ""}`,
  () => api<WrappedInfo>(`/clubs/${encodeURIComponent(clubId.value)}/wrapped/info`, { query: { year: year.value } }),
  { lazy: true, watch: [clubId, year] },
);

watch(error, (e) => {
  if (e && errorStatus(e) === 404) {
    showError({ statusCode: 404, statusMessage: "Club not found" });
  }
});

useHead({ title: () => (info.value ? `${info.value.club.name} - Wrapped ${info.value.year}` : "Wrapped") });

const yearItems = computed(() => (info.value?.years ?? []).map((y) => ({ value: y, label: String(y) })));
const editorURL = computed(() => `/wrapped/${encodeURIComponent(clubId.value)}?year=${info.value?.year ?? ""}`);

const shown = shallowRef<ShownWrapped | null>(null);
const player = useTemplateRef<{ playFrom: (index: number) => void }>("player");
watch(info, () => {
  shown.value = null;
});

// edit asks first, because saving replaces the Wrapped of the club for everyone.
async function edit() {
  if (!info.value) {
    return;
  }
  const ok = await confirm({
    title: `Is ${info.value.club.name} your club?`,
    description: "Please only edit the Wrapped of your own club. There is just one per year, so saving it replaces this version for everyone.",
    confirmLabel: "Yes, edit it",
  });
  if (!ok) {
    return;
  }
  // The editor doesn't have to ask the same again.
  remember(`campfire-wrapped-own-club:${info.value.club.id}`, "yes");
  await navigateTo(editorURL.value);
}

function play(index: number) {
  player.value?.playFrom(index);
  window.scrollTo({ top: 0, behavior: "smooth" });
}
</script>

<template>
  <div class="flex flex-col gap-6">
    <UAlert v-if="error && errorStatus(error) !== 404" color="error" variant="subtle" icon="i-lucide-circle-alert" title="Could not load the Wrapped" :description="errorMessage(error)" />

    <template v-else-if="info">
      <div class="flex flex-wrap items-center gap-3">
        <div class="min-w-0 flex-1">
          <h2 class="text-lg font-semibold">Wrapped {{ info.year }}</h2>
          <p v-if="info.saved" class="text-sm text-muted">Saved by {{ info.saved.mine ? "you" : info.saved.savedBy }} on <LocalTime :value="info.saved.savedAt" format="date" /></p>
          <p v-else class="text-sm text-muted">Turn the club's year into a video to watch and share.</p>
        </div>
        <USelect
          :model-value="info.year"
          :items="yearItems"
          aria-label="Year"
          icon="i-lucide-calendar"
          class="w-32"
          @update:model-value="(value) => (year = Number(value))"
        />
        <UButton v-if="info.saved" icon="i-lucide-pencil" label="Edit" color="neutral" variant="outline" @click="edit" />
      </div>

      <div v-if="info.saved" class="grid items-start gap-6 lg:grid-cols-[auto_minmax(0,1fr)]">
        <WrappedPlayer
          ref="player"
          :key="`${info.club.id}-${info.year}-${info.saved.version}`"
          :club-id="info.club.id"
          :year="info.year"
          :name="info.club.name"
          max-height="min(72dvh, 800px)"
          class="lg:sticky lg:top-4"
          @loaded="shown = $event"
        />
        <WrappedStats v-if="shown" :project="shown.project" :slides="shown.slides" @play="play" />
        <div v-else class="grid gap-3 sm:grid-cols-2">
          <USkeleton v-for="i in 4" :key="i" class="h-40 rounded-lg" />
        </div>
      </div>

      <UEmpty
        v-else
        icon="i-lucide-sparkles"
        :title="`No Wrapped for ${info.year} yet`"
        description="Make a video of the club's year with its numbers, best events and most loyal trainers. Your draft stays in your browser until you save it for the club."
        :actions="[{ label: 'Create Wrapped', icon: 'i-lucide-wand-sparkles', to: editorURL }]"
        class="py-12"
      />
    </template>

    <div v-else-if="status === 'pending'" class="flex flex-col gap-4">
      <USkeleton class="h-10 w-64" />
      <USkeleton class="aspect-[9/16] w-72 rounded-xl" />
    </div>
  </div>
</template>

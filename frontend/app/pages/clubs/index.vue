<script setup lang="ts">
import type { ClubListItem } from "~/types/clubs";

definePageMeta({ auth: true });
useHead({ title: "Clubs" });

const route = useRoute();
const router = useRouter();

// Not awaited, so the page shows at once with placeholders instead of waiting for all clubs.
const { data: clubs, pending, error, refresh } = useAsyncData("clubs", () => api<ClubListItem[]>("/clubs"), { default: () => [], lazy: true });

const search = ref(typeof route.query.q === "string" ? route.query.q : "");
const sort = computed({
  get: () => (route.query.sort === "events" ? "events" : "name"),
  set: (value: string) => router.replace({ query: { ...route.query, sort: value === "name" ? undefined : value } }),
});
watchDebounced(search, (q) => router.replace({ query: { ...route.query, q: q || undefined } }), { debounce: 300 });

const sortItems = [
  { label: "Name", value: "name", icon: "i-lucide-arrow-down-a-z" },
  { label: "Most events", value: "events", icon: "i-lucide-arrow-down-wide-narrow" },
];

// Which clubs to show by their import state. Kept in the URL like the sort.
type Show = "all" | "auto" | "no-auto" | "unavailable";
const show = computed<Show>({
  get: () => (["auto", "no-auto", "unavailable"].includes(String(route.query.show)) ? (route.query.show as Show) : "all"),
  set: (value) => router.replace({ query: { ...route.query, show: value === "all" ? undefined : value } }),
});
const matchesShow = (club: ClubListItem, value: Show) =>
  value === "all" ||
  (value === "unavailable" && !!club.unavailableAt) ||
  (value === "auto" && club.autoEventImport && !club.unavailableAt) ||
  (value === "no-auto" && !club.autoEventImport);
const showItems = computed(() =>
  (
    [
      { label: "All clubs", value: "all", icon: "i-lucide-tent" },
      { label: "Auto import on", value: "auto", icon: "i-lucide-refresh-cw" },
      { label: "No auto import", value: "no-auto", icon: "i-lucide-refresh-cw-off" },
      { label: "Unavailable", value: "unavailable", icon: "i-lucide-triangle-alert" },
    ] as const
  ).map((item) => ({ ...item, label: `${item.label} (${clubs.value.filter((club) => matchesShow(club, item.value)).length})` })),
);

// The countries of the clubs' locations, by their codes, with "none" for clubs without one. None picked shows all.
// Kept in the URL like the sort, as "DE,AT". The map leaves out "none", as clubs without a location aren't on it.
const countries = computed<string[]>({
  get: () => {
    const picked = typeof route.query.country === "string" ? route.query.country.split(",").filter(Boolean) : [];
    return view.value === "map" ? picked.filter((value) => value !== "none") : picked;
  },
  set: (value) => router.replace({ query: { ...route.query, country: value?.length ? value.join(",") : undefined } }),
});
const matchesCountry = (club: ClubListItem, values: string[]) => !values.length || values.includes(club.country || "none");
const countryItems = computed(() => {
  const counts = new Map<string, { label: string; count: number }>();
  for (const club of clubs.value) {
    if (!club.country && view.value === "map") continue;
    const key = club.country || "none";
    const entry = counts.get(key) ?? { label: club.country ? `${countryFlag(club.country)} ${countryName(club)}` : "No location", count: 0 };
    entry.count++;
    counts.set(key, entry);
  }
  return [...counts]
    .sort(([a, x], [b, y]) => Number(a === "none") - Number(b === "none") || x.label.replace(/^\S+ /, "").localeCompare(y.label.replace(/^\S+ /, "")))
    .map(([value, { label, count }]) => ({ label: `${label} (${count})`, name: label, value }));
});
// The picked countries on the select: the one by name, more by their count.
const countriesLabel = computed(() => {
  if (countries.value.length !== 1) return countLabel(countries.value.length, "country", "countries");
  return countryItems.value.find((item) => item.value === countries.value[0])?.name ?? countries.value[0];
});

// Only the clubs of Community Ambassadors. Kept in the URL like the sort.
const ambassadorsOnly = computed({
  get: () => route.query.ca === "1",
  set: (value: boolean) => router.replace({ query: { ...route.query, ca: value ? "1" : undefined } }),
});
const ambassadorClubs = computed(() => clubs.value.filter((club) => club.createdByCommunityAmbassador).length);

// The clubs show as cards or on a map. Kept in the URL like the sort.
const view = computed({
  get: () => (route.query.view === "map" ? "map" : "list"),
  set: (value: string) => router.replace({ query: { ...route.query, view: value === "map" ? value : undefined } }),
});
const viewItems = [
  { label: "List", value: "list", icon: "i-lucide-layout-grid" },
  { label: "Map", value: "map", icon: "i-lucide-map" },
];

const filtered = computed(() => {
  const q = search.value.trim().toLowerCase();
  const list = clubs.value.filter(
    (club) => matchesShow(club, show.value) &&
      matchesCountry(club, countries.value) &&
      (!ambassadorsOnly.value || club.createdByCommunityAmbassador) && (!q || club.name.toLowerCase().includes(q) || club.id === q),
  );
  return list.sort((a, b) => (sort.value === "events" ? b.events - a.events : 0) || compareClubNames(a.name, b.name));
});
// Pins come from the shared list, so pinning here or in the sidebar shows everywhere at once, in the user's order.
const { clubs: pinnedClubs, isPinned, setPinned } = usePinnedClubs();
const pinned = computed(() => {
  const order = pinnedClubs.value.map((club) => club.id);
  return filtered.value.filter((club) => isPinned(club.id)).sort((a, b) => order.indexOf(a.id) - order.indexOf(b.id));
});
const others = computed(() => filtered.value.filter((club) => !isPinned(club.id)));

// The cards of all clubs render a batch per frame after the first ones, so the page shows at once instead of after
// drawing hundreds of cards.
const FIRST_CARDS = 48;
const CARDS_PER_FRAME = 120;
const renderLimit = ref(FIRST_CARDS);
const shownOthers = computed(() => (others.value.length > renderLimit.value ? others.value.slice(0, renderLimit.value) : others.value));
function renderMore() {
  requestAnimationFrame(() =>
    setTimeout(() => {
      if (renderLimit.value >= others.value.length) return;
      renderLimit.value += CARDS_PER_FRAME;
      renderMore();
    }),
  );
}
watch(
  () => others.value.length > renderLimit.value,
  (more) => more && renderMore(),
  { immediate: true },
);

// The jump bar: the first club of each letter in "All clubs" gets an anchor. Letters only make sense sorted by name.
const LETTERS = ["#", ..."ABCDEFGHIJKLMNOPQRSTUVWXYZ"];
const firstOfLetter = computed(() => {
  const first = new Map<string, string>();
  if (sort.value !== "name" || view.value === "map") return first;
  for (const club of others.value) {
    const letter = clubLetter(club.name);
    if (!first.has(letter)) first.set(letter, club.id);
  }
  return first;
});
const anchorOf = computed(() => new Map([...firstOfLetter.value].map(([letter, id]) => [id, letter])));
async function jumpTo(letter: string) {
  // A letter far down may not be drawn yet.
  if (renderLimit.value < others.value.length) {
    renderLimit.value = others.value.length;
    await nextTick();
  }
  const card = document.getElementById(`letter-${letter === "#" ? "num" : letter}`);
  if (!card) return;
  card.scrollIntoView({ behavior: "smooth", block: "start" });
  // Cards off screen only hold their place with an estimated height (content-visibility), so the scroll can end a bit
  // off when the real heights differ, like with a bigger font. Once it ends, the card is put in place.
  document.addEventListener("scrollend", () => card.scrollIntoView({ block: "start" }), { capture: true, once: true });
}

const pinning = ref<string | null>(null);
async function togglePin(clubId: string) {
  pinning.value = clubId;
  await setPinned(clubId, !isPinned(clubId));
  pinning.value = null;
}
</script>

<template>
  <AppPage title="Clubs" icon="i-lucide-tent" :fill="view === 'map'">
    <template #actions>
      <UButton label="Import events" icon="i-lucide-calendar-plus" color="neutral" variant="outline" to="/events/import" class="hidden sm:inline-flex" />
      <UButton label="Import club" icon="i-lucide-plus" to="/clubs/import" />
    </template>

    <!-- On phones the search shares a row with the view, and the other filters go two to a row. From sm on they all
         flow in one row. -->
    <div class="flex flex-wrap items-center gap-2 sm:gap-3">
      <UInput v-model="search" icon="i-lucide-search" placeholder="Search clubs…" class="min-w-0 flex-1 sm:min-w-48" :ui="{ trailing: 'pe-1' }">
        <template v-if="search" #trailing>
          <UButton icon="i-lucide-x" color="neutral" variant="link" size="sm" aria-label="Clear search" @click="search = ''" />
        </template>
      </UInput>
      <UTabs
        v-model="view"
        :items="viewItems"
        :content="false"
        size="sm"
        class="w-auto sm:order-last"
        :ui="{ label: 'hidden sm:inline' }"
        aria-label="View"
      />
      <div class="grid w-full grid-cols-2 gap-2 sm:contents">
        <USelect v-if="view === 'list'" v-model="sort" :items="sortItems" class="w-full sm:w-40" aria-label="Sort clubs" />
        <USelect v-model="show" :items="showItems" class="w-full sm:w-52" aria-label="Show clubs" />
        <USelectMenu
          v-model="countries"
          :items="countryItems"
          value-key="value"
          multiple
          placeholder="All countries"
          icon="i-lucide-globe"
          :search-input="{ placeholder: 'Search countries…' }"
          clear
          class="w-full sm:w-52"
          aria-label="Countries"
        >
          <template v-if="countries.length" #default>
            <span class="truncate">{{ countriesLabel }}</span>
          </template>
        </USelectMenu>
        <UTooltip text="Only the clubs of Community Ambassadors">
          <UButton
            :label="`CA clubs (${ambassadorClubs.toLocaleString()})`"
            :avatar="{ src: '/community-ambassador.png', alt: '', size: '2xs', ui: { root: 'bg-transparent rounded-none' } }"
            :color="ambassadorsOnly ? 'primary' : 'neutral'"
            :variant="ambassadorsOnly ? 'soft' : 'outline'"
            :aria-pressed="ambassadorsOnly"
            class="w-full sm:w-auto"
            :class="view === 'map' && 'col-span-2'"
            @click="ambassadorsOnly = !ambassadorsOnly"
          />
        </UTooltip>
      </div>
    </div>

    <nav
      v-if="firstOfLetter.size > 1"
      aria-label="Jump to a letter"
      class="sticky -top-4 z-10 -mx-4 -my-2 flex overflow-x-auto border-b border-default bg-default/95 px-4 py-2 backdrop-blur [scrollbar-width:none] sm:-top-6 sm:-mx-6 sm:flex-wrap sm:justify-center sm:overflow-visible sm:px-6"
    >
      <UButton
        v-for="letter in LETTERS"
        :key="letter"
        :label="letter"
        color="neutral"
        variant="ghost"
        size="xs"
        class="w-6 justify-center px-0 font-semibold"
        :disabled="!firstOfLetter.has(letter)"
        @click="jumpTo(letter)"
      />
    </nav>

    <UAlert v-if="error" color="error" variant="subtle" icon="i-lucide-circle-alert" title="Could not load the clubs" :description="errorMessage(error)">
      <template #actions>
        <UButton label="Try again" color="error" variant="outline" size="sm" @click="refresh()" />
      </template>
    </UAlert>

    <div v-else-if="pending && !clubs.length" class="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-3">
      <USkeleton v-for="i in 9" :key="i" class="h-18 rounded-lg" />
    </div>

    <UEmpty
      v-else-if="!clubs.length"
      icon="i-lucide-tent"
      title="No clubs yet"
      description="Import a club with its invite link to start tracking its events."
      :actions="[{ label: 'Import club', icon: 'i-lucide-plus', to: '/clubs/import' }]"
    />

    <UEmpty v-else-if="!filtered.length" icon="i-lucide-search-x" title="No clubs found" :description="search.trim() ? `No club matches “${search}” here.` : 'No club matches this filter.'" />

    <ClubsMap v-else-if="view === 'map'" :clubs="filtered" />

    <template v-else>
      <section v-for="group in [{ name: 'Pinned', icon: 'i-lucide-pin', items: pinned }, { name: pinned.length ? 'All clubs' : '', icon: '', items: shownOthers }]" :key="group.name" class="flex flex-col gap-3">
        <template v-if="group.items.length">
          <h2 v-if="group.name" class="flex items-center gap-1.5 text-sm font-medium text-muted">
            <UIcon v-if="group.icon" :name="group.icon" class="size-4" />
            {{ group.name }}
          </h2>
          <div class="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-3">
            <NuxtLink
              v-for="club in group.items"
              :id="!isPinned(club.id) && anchorOf.has(club.id) ? `letter-${anchorOf.get(club.id) === '#' ? 'num' : anchorOf.get(club.id)}` : undefined"
              :key="club.id"
              :to="`/clubs/${club.id}`"
              class="group scroll-mt-14 [contain-intrinsic-size:auto_70px] [content-visibility:auto]"
            >
              <!-- Plain elements in the look of UCard, UAvatar and UTooltip: with hundreds of clubs, the components took
                   seconds to render. A border instead of UCard's ring, which content-visibility would cut off. -->
              <div
                class="h-full rounded-lg border border-default bg-default p-3 transition group-hover:border-primary/50"
                :class="club.unavailableAt ? 'opacity-70' : ''"
              >
                <div class="flex items-center gap-3">
                  <img
                    :src="club.avatarUrl || '/default.png'"
                    alt=""
                    loading="lazy"
                    decoding="async"
                    class="size-10 shrink-0 rounded-full bg-elevated object-cover"
                    @error="($event.target as HTMLImageElement).src = '/default.png'"
                  />
                  <div class="min-w-0 flex-1">
                    <div class="flex items-center gap-1.5">
                      <span class="truncate font-medium text-highlighted">{{ club.name }}</span>
                      <img
                        v-if="club.createdByCommunityAmbassador"
                        src="/community-ambassador.png"
                        alt="Community Ambassador"
                        title="Community Ambassador"
                        class="inline-block size-4 shrink-0 align-text-bottom"
                      />
                    </div>
                    <p class="truncate text-sm text-muted tabular">
                      {{ countLabel(club.events, "event") }}
                      <template v-if="club.country">
                        · <span :title="countryName(club)">{{ countryFlag(club.country) }} {{ countryName(club) }}</span>
                      </template>
                    </p>
                  </div>
                  <button
                    type="button"
                    :title="isPinned(club.id) ? 'Unpin' : 'Pin to the sidebar'"
                    :aria-label="isPinned(club.id) ? `Unpin ${club.name}` : `Pin ${club.name}`"
                    :disabled="pinning === club.id"
                    class="order-last flex size-8 shrink-0 items-center justify-center rounded-md text-muted opacity-0 transition hover:bg-elevated hover:text-highlighted focus-visible:opacity-100 group-hover:opacity-100 pointer-coarse:opacity-100"
                    :class="isPinned(club.id) && 'text-primary opacity-100 hover:text-primary'"
                    @click.prevent.stop="togglePin(club.id)"
                  >
                    <UIcon :name="pinning === club.id ? 'i-lucide-loader-circle' : 'i-lucide-pin'" class="size-4" :class="pinning === club.id && 'animate-spin'" />
                  </button>
                  <UTooltip
                    v-if="club.unavailableAt"
                    text="Campfire no longer returns this club, so auto import skips it. Importing the club again clears this."
                  >
                    <UBadge label="Unavailable" color="warning" variant="subtle" icon="i-lucide-triangle-alert" size="sm" />
                  </UTooltip>
                  <span
                    v-else-if="!club.autoEventImport"
                    title="No auto import: new events are only imported when someone imports or refreshes them."
                    class="flex shrink-0"
                  >
                    <UIcon name="i-lucide-refresh-cw-off" class="size-4 text-dimmed" aria-label="No auto import" />
                  </span>
                </div>
              </div>
            </NuxtLink>
          </div>
        </template>
      </section>
    </template>
  </AppPage>
</template>

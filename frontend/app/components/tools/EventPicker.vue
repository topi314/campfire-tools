<script setup lang="ts">
import type { ToolClubEvents, ToolEvent } from "~/types/tools";

// EventPicker picks events of a club, for raffles, checklists and the export. It filters by name, dates, quarter,
// creator and category, and selects all shown events at once.
const props = defineProps<{
  clubId: string;
  // Events that are already used, like the events of a raffle; they are left out.
  exclude?: string[];
  // An event to select once the events are loaded, like ?event= from the event lookup.
  preselect?: string;
}>();

const selected = defineModel<string[]>({ default: () => [] });

const { data, status, error, refresh } = await useAsyncData(
  () => `tool-club-events-${props.clubId}`,
  () => api<ToolClubEvents>(`/clubs/${props.clubId}/event-options`),
  { lazy: true },
);

const ALL = "all";
const search = ref("");
const from = ref("");
const to = ref("");
const quarter = ref(ALL);
const onlyCA = ref(false);
const creator = ref(ALL);
const category = ref(ALL);

// Quarters of this year and the two before, newest first.
const quarters = computed(() => {
  const now = new Date();
  const items: { label: string; value: string }[] = [{ label: "Any time", value: ALL }];
  for (let year = now.getFullYear(); year >= now.getFullYear() - 2; year--) {
    for (let q = 4; q >= 1; q--) {
      if (year === now.getFullYear() && (q - 1) * 3 > now.getMonth()) continue;
      items.push({ label: `Q${q} ${year}`, value: `${year}-${q}` });
    }
  }
  return items;
});

function pad(n: number) {
  return String(n).padStart(2, "0");
}

watch(quarter, (value) => {
  if (value === ALL) {
    from.value = "";
    to.value = "";
    return;
  }
  const [year, q] = value.split("-").map(Number) as [number, number];
  const startMonth = (q - 1) * 3 + 1;
  const endDay = new Date(year, startMonth + 2, 0).getDate();
  from.value = `${year}-${pad(startMonth)}-01`;
  to.value = `${year}-${pad(startMonth + 2)}-${pad(endDay)}`;
});

const creatorItems = computed(() => [
  { label: "All creators", value: ALL },
  ...(data.value?.creators ?? []).map((member) => ({ label: member.displayName || member.username, value: member.id })),
]);
const categoryItems = computed(() => [{ label: "All categories", value: ALL }, ...(data.value?.categories ?? [])]);
const categoryLabels = computed(() => Object.fromEntries((data.value?.categories ?? []).map((c) => [c.value, c.label])));

const available = computed<ToolEvent[]>(() => {
  const exclude = new Set(props.exclude ?? []);
  return (data.value?.events ?? []).filter((event) => !exclude.has(event.id));
});

const shown = computed(() => {
  const query = search.value.trim().toLowerCase();
  const fromTime = from.value ? new Date(`${from.value}T00:00:00`).getTime() : null;
  const toTime = to.value ? new Date(`${to.value}T23:59:59`).getTime() : null;
  return available.value.filter((event) => {
    if (query && !event.name.toLowerCase().includes(query) && event.id !== query) return false;
    const time = new Date(event.time).getTime();
    if (fromTime !== null && time < fromTime) return false;
    if (toTime !== null && time > toTime) return false;
    if (onlyCA.value && !event.createdByCommunityAmbassador) return false;
    if (creator.value !== ALL && event.creator.id !== creator.value) return false;
    if (category.value !== ALL && event.category !== category.value) return false;
    return true;
  });
});

const selectedSet = computed(() => new Set(selected.value));
const allShownSelected = computed(() => shown.value.length > 0 && shown.value.every((event) => selectedSet.value.has(event.id)));
const filtered = computed(
  () => !!search.value || !!from.value || !!to.value || onlyCA.value || creator.value !== ALL || category.value !== ALL,
);

function toggle(id: string, on: boolean) {
  if (on) {
    if (!selectedSet.value.has(id)) selected.value = [...selected.value, id];
  } else {
    selected.value = selected.value.filter((value) => value !== id);
  }
}

function toggleShown() {
  if (allShownSelected.value) {
    const shownIds = new Set(shown.value.map((event) => event.id));
    selected.value = selected.value.filter((id) => !shownIds.has(id));
  } else {
    const next = new Set(selected.value);
    for (const event of shown.value) next.add(event.id);
    selected.value = [...next];
  }
}

function resetFilters() {
  search.value = "";
  quarter.value = ALL;
  from.value = "";
  to.value = "";
  onlyCA.value = false;
  creator.value = ALL;
  category.value = ALL;
}

// Selected events that the filters hide still count, so say how many.
const hiddenSelected = computed(() => {
  const shownIds = new Set(shown.value.map((event) => event.id));
  return selected.value.filter((id) => !shownIds.has(id)).length;
});

watch(
  data,
  (value) => {
    if (value && props.preselect && value.events.some((event) => event.id === props.preselect) && !selectedSet.value.has(props.preselect)) {
      selected.value = [...selected.value, props.preselect];
    }
  },
  { immediate: true },
);
</script>

<template>
  <div class="flex flex-col gap-3">
    <div class="grid gap-2 sm:grid-cols-2 lg:grid-cols-3">
      <UInput v-model="search" icon="i-lucide-search" placeholder="Search events" class="sm:col-span-2 lg:col-span-1" />
      <USelect v-model="quarter" :items="quarters" icon="i-lucide-calendar-range" />
      <div class="flex gap-2">
        <UInput v-model="from" type="date" aria-label="From" class="min-w-0 flex-1" />
        <UInput v-model="to" type="date" aria-label="To" class="min-w-0 flex-1" />
      </div>
      <USelect v-model="creator" :items="creatorItems" icon="i-lucide-user" />
      <USelect v-model="category" :items="categoryItems" icon="i-lucide-tag" />
      <div class="flex items-center justify-between gap-2">
        <USwitch v-model="onlyCA" label="Only CA events" />
        <UButton v-if="filtered" label="Reset" variant="link" color="neutral" size="sm" @click="resetFilters" />
      </div>
    </div>

    <div class="flex flex-wrap items-center justify-between gap-2 text-sm">
      <span class="text-muted">
        <span class="tabular font-medium text-default">{{ selected.length }}</span> selected
        <template v-if="hiddenSelected"> ({{ hiddenSelected }} hidden by filters)</template>
        · {{ shown.length }} of {{ available.length }} shown
      </span>
      <div class="flex gap-1">
        <UButton
          :label="allShownSelected ? 'Unselect shown' : 'Select shown'"
          :icon="allShownSelected ? 'i-lucide-square-minus' : 'i-lucide-check-check'"
          size="sm"
          variant="soft"
          :disabled="!shown.length"
          @click="toggleShown"
        />
        <UButton v-if="selected.length" label="Clear" size="sm" variant="ghost" color="neutral" @click="selected = []" />
      </div>
    </div>

    <div class="max-h-[28rem] overflow-y-auto rounded-lg border border-default">
      <div v-if="status === 'pending' && !data" class="flex flex-col gap-2 p-3">
        <USkeleton v-for="i in 5" :key="i" class="h-10 w-full" />
      </div>
      <UAlert v-else-if="error" color="error" variant="subtle" icon="i-lucide-circle-alert" :title="errorMessage(error)" class="m-3">
        <template #actions>
          <UButton label="Try again" size="xs" color="neutral" variant="outline" @click="refresh()" />
        </template>
      </UAlert>
      <UEmpty
        v-else-if="!shown.length"
        icon="i-lucide-calendar-x"
        :title="available.length ? 'No events match the filters' : 'This club has no events yet'"
        class="py-8"
      />
      <ul v-else class="divide-y divide-default">
        <li v-for="event in shown" :key="event.id">
          <label class="flex cursor-pointer items-center gap-3 px-3 py-2 hover:bg-elevated/50" :class="{ 'bg-primary/5': selectedSet.has(event.id) }">
            <UCheckbox :model-value="selectedSet.has(event.id)" @update:model-value="toggle(event.id, $event === true)" />
            <UAvatar :src="event.coverPhotoUrl || event.clubAvatarUrl || '/default.png'" :alt="event.name" size="md" class="rounded-md" />
            <span class="min-w-0 flex-1">
              <span class="flex items-center gap-1 font-medium">
                <span class="truncate">{{ event.name }}</span>
                <img v-if="event.createdByCommunityAmbassador" src="/community-ambassador.png" alt="Community Ambassador" title="Community Ambassador" class="size-4 shrink-0" />
              </span>
              <span class="flex flex-wrap items-center gap-x-2 text-xs text-muted">
                <LocalTime :value="event.time" format="date" />
                <UBadge v-if="event.category" :label="categoryLabels[event.category] ?? event.category" size="sm" variant="subtle" color="neutral" />
              </span>
            </span>
            <span class="shrink-0 text-right text-xs text-muted">
              <span class="block tabular font-medium text-default">{{ event.checkIns }}</span>
              check-ins
            </span>
          </label>
        </li>
      </ul>
    </div>
  </div>
</template>

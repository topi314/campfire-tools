<script setup lang="ts">
import type { EventsFilterOptions } from "~/types/clubs";

// EventFilters narrows the stats, events and members of a club down to some events. Its state is in the URL.
const props = defineProps<{ clubId: string }>();

const { filter, active, update, reset } = useEventsFilter();

const { data: options, pending } = useAsyncData(
  () => `club-filters-${props.clubId}`,
  () => api<EventsFilterOptions>(`/clubs/${props.clubId}/filters`),
  { lazy: true },
);

// The quarter is only a shortcut for the dates, so it shows when the dates are exactly a quarter.
const quarter = computed({
  get: () => options.value?.quarters.find((q) => q.from === filter.value.from && q.to === filter.value.to)?.value,
  set: (value: string | undefined) => {
    const q = options.value?.quarters.find((item) => item.value === value);
    if (q) update({ from: q.from, to: q.to });
  },
});

const quarterItems = computed(() => options.value?.quarters.map((q) => ({ label: q.name, value: q.value })) ?? []);

const creatorItems = computed(() =>
  (options.value?.creators ?? []).map((creator) => ({
    label: creator.displayName || creator.username,
    description: creator.username && creator.username !== creator.displayName ? `@${creator.username}` : undefined,
    value: creator.id,
    avatar: { src: creator.avatarUrl || "/default_avatar.png", alt: creator.displayName },
  })),
);

const categoryItems = computed(() => options.value?.categories.map((c) => ({ label: c.label, value: c.value })) ?? []);

const creator = computed({
  get: () => filter.value.creator || undefined,
  set: (value: string | undefined) => update({ creator: value ?? "" }),
});

const category = computed({
  get: () => filter.value.category || undefined,
  set: (value: string | undefined) => update({ category: value ?? "" }),
});

function setFrom(value: string) {
  // The end can't be before the start.
  const to = filter.value.to && value && filter.value.to < value ? value : filter.value.to;
  update({ from: value, to });
}

function setTo(value: string) {
  const from = filter.value.from && value && filter.value.from > value ? value : filter.value.from;
  update({ from, to: value });
}
</script>

<template>
  <div class="flex flex-wrap items-end gap-x-3 gap-y-3 rounded-lg border border-default bg-elevated/30 p-3">
    <UFormField label="Quarter" size="sm" class="w-full sm:w-36">
      <USelect
        v-model="quarter"
        :items="quarterItems"
        placeholder="Pick a quarter"
        icon="i-lucide-calendar-range"
        :loading="pending && !options"
        class="w-full"
      />
    </UFormField>

    <div class="flex w-full gap-2 sm:w-auto">
      <UFormField label="From" size="sm" class="flex-1">
        <UInput type="date" :model-value="filter.from" :max="filter.to || undefined" class="w-full sm:w-38" @update:model-value="setFrom(String($event ?? ''))" />
      </UFormField>
      <UFormField label="To" size="sm" class="flex-1">
        <UInput type="date" :model-value="filter.to" :min="filter.from || undefined" class="w-full sm:w-38" @update:model-value="setTo(String($event ?? ''))" />
      </UFormField>
    </div>

    <UFormField label="Event creator" size="sm" class="w-full sm:w-52">
      <USelectMenu
        v-model="creator"
        :items="creatorItems"
        value-key="value"
        placeholder="Everybody"
        icon="i-lucide-user"
        :search-input="{ placeholder: 'Search creators…' }"
        clear
        class="w-full"
      />
    </UFormField>

    <UFormField label="Category" size="sm" class="w-full sm:w-48">
      <USelectMenu
        v-model="category"
        :items="categoryItems"
        value-key="value"
        placeholder="All categories"
        icon="i-lucide-tag"
        :search-input="{ placeholder: 'Search categories…' }"
        clear
        class="w-full"
      />
    </UFormField>

    <USwitch
      :model-value="filter.ca"
      label="Only CA events"
      description="Made by Community Ambassadors"
      size="sm"
      class="pb-0.5"
      @update:model-value="update({ ca: $event })"
    />

    <UButton v-if="active" label="Clear filter" icon="i-lucide-x" color="neutral" variant="ghost" size="sm" class="sm:ml-auto" @click="reset" />
  </div>
</template>

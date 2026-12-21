<script setup lang="ts">
// PersonPicker searches the trainers of the year by display name or username.
import type { WrappedCandidate } from "~/types/wrapped";
import { useEditor } from "~/wrapped/editor";

const props = defineProps<{
  people: WrappedCandidate[];
  // empty is the text when nobody matches.
  empty: string;
  placeholder?: string;
}>();

const emit = defineEmits<{ pick: [person: WrappedCandidate] }>();

const editor = useEditor();
const search = ref("");
// The field keeps the id of who was picked as its text, so every pick starts with a fresh one.
const picks = ref(0);

const items = computed(() =>
  editor.searchPeople(props.people, search.value).map((c) => ({
    value: c.id,
    label: c.name,
    description: c.username,
    avatar: { src: c.avatarURL || "/default_avatar.png", alt: c.name },
    detail: c.checkIns ? `#${editor.memberRank(c)} · ${c.checkIns} ${c.checkIns === 1 ? "check-in" : "check-ins"}` : "only RSVPs",
  })),
);

function pick(id: unknown) {
  const person = props.people.find((c) => c.id === id);
  search.value = "";
  if (person) {
    emit("pick", person);
    picks.value++;
  }
}
</script>

<template>
  <UInputMenu
    :key="picks"
    v-model:search-term="search"
    :model-value="undefined"
    :items="items"
    value-key="value"
    ignore-filter
    open-on-focus
    open-on-click
    icon="i-lucide-search"
    :placeholder="placeholder ?? 'Display name or username'"
    class="w-full"
    @update:model-value="pick"
  >
    <template #item-trailing="{ item }">
      <span class="text-xs text-muted tabular">{{ item.detail }}</span>
    </template>
    <template #empty>
      <span class="text-sm text-muted">{{ empty }}</span>
    </template>
  </UInputMenu>
</template>

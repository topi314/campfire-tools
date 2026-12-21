<script setup lang="ts">
import type { ClubSummary } from "~/types/clubs";

// PinnedClubsNav lists the pinned clubs in the sidebar. They can be dragged into another order by their handle and
// unpinned with the button next to them. In the collapsed sidebar only their pictures show.
defineProps<{ collapsed?: boolean }>();

const route = useRoute();
const { clubs, setPinned, reorder } = usePinnedClubs();

const list = ref<HTMLElement>();
// While dragging, the list shows this order; it is saved when the drag ends.
const draft = ref<ClubSummary[] | null>(null);
const dragging = ref<string | null>(null);
const shown = computed(() => draft.value ?? clubs.value);

function active(club: ClubSummary) {
  return route.path === `/clubs/${club.id}` || route.path.startsWith(`/clubs/${club.id}/`);
}

function startDrag(event: PointerEvent, club: ClubSummary) {
  if (event.button !== 0) return;
  event.preventDefault();
  draft.value = [...clubs.value];
  dragging.value = club.id;
  window.addEventListener("pointermove", onMove);
  window.addEventListener("pointerup", endDrag, { once: true });
  window.addEventListener("pointercancel", cancelDrag, { once: true });
}

// The dragged club goes after every other row whose middle is above the pointer.
function onMove(event: PointerEvent) {
  if (!draft.value || !list.value || !dragging.value) return;
  const others = [...list.value.querySelectorAll<HTMLElement>("[data-club]")].filter((row) => row.dataset.club !== dragging.value);
  const position = others.filter((row) => {
    const box = row.getBoundingClientRect();
    return box.top + box.height / 2 < event.clientY;
  }).length;
  const moved = draft.value.find((club) => club.id === dragging.value)!;
  const next = draft.value.filter((club) => club.id !== dragging.value);
  next.splice(position, 0, moved);
  if (next.some((club, i) => club.id !== draft.value![i]!.id)) draft.value = next;
}

function stopListening() {
  window.removeEventListener("pointermove", onMove);
  window.removeEventListener("pointerup", endDrag);
  window.removeEventListener("pointercancel", cancelDrag);
}

function endDrag() {
  stopListening();
  const next = draft.value;
  const changed = next && next.some((club, i) => club.id !== clubs.value[i]?.id);
  draft.value = null;
  dragging.value = null;
  if (next && changed) reorder(next);
}

function cancelDrag() {
  stopListening();
  draft.value = null;
  dragging.value = null;
}

onBeforeUnmount(stopListening);
</script>

<template>
  <div v-if="shown.length" class="flex flex-col gap-0.5">
    <p v-if="!collapsed" class="px-2.5 pb-1 pt-2 text-xs font-medium text-dimmed">Pinned clubs</p>

    <template v-if="collapsed">
      <UTooltip v-for="club in shown" :key="club.id" :text="club.name" :content="{ side: 'right' }">
        <ULink :to="`/clubs/${club.id}`" class="flex justify-center rounded-md p-1.5 hover:bg-elevated" :class="active(club) && 'bg-elevated'">
          <UAvatar :src="club.avatarUrl || undefined" :alt="club.name" size="2xs" />
        </ULink>
      </UTooltip>
    </template>

    <ul v-else ref="list" class="flex flex-col gap-0.5" :class="dragging && 'select-none'">
      <li
        v-for="club in shown"
        :key="club.id"
        :data-club="club.id"
        class="group relative flex items-center rounded-md text-sm transition-colors"
        :class="[active(club) ? 'bg-elevated text-highlighted' : 'text-muted hover:bg-elevated/50 hover:text-default', dragging === club.id && 'bg-elevated shadow-sm ring ring-default']"
      >
        <span
          class="flex h-8 w-5 shrink-0 cursor-grab touch-none items-center justify-center text-dimmed opacity-0 group-hover:opacity-100 pointer-coarse:opacity-100"
          :class="dragging === club.id && 'cursor-grabbing opacity-100'"
          aria-hidden="true"
          @pointerdown="startDrag($event, club)"
        >
          <UIcon name="i-lucide-grip-vertical" class="size-3.5" />
        </span>
        <NuxtLink :to="`/clubs/${club.id}`" class="flex min-w-0 flex-1 items-center gap-2 py-1.5 pr-1" draggable="false">
          <UAvatar :src="club.avatarUrl || undefined" :alt="club.name" size="2xs" />
          <span class="truncate">{{ club.name }}</span>
        </NuxtLink>
        <UTooltip text="Unpin">
          <UButton
            icon="i-lucide-pin-off"
            color="neutral"
            variant="ghost"
            size="xs"
            square
            :aria-label="`Unpin ${club.name}`"
            class="mr-0.5 opacity-0 group-hover:opacity-100 focus-visible:opacity-100 pointer-coarse:opacity-100"
            @click="setPinned(club.id, false)"
          />
        </UTooltip>
      </li>
    </ul>
  </div>
</template>

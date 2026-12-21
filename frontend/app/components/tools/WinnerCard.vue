<script setup lang="ts">
import type { DropdownMenuItem } from "@nuxt/ui";
import type { Winner } from "~/types/tools";

// WinnerCard shows one winner of a raffle with the buttons to confirm them, undo that, or block them.
const props = defineProps<{
  winner: Winner;
  canBlock: boolean;
  blocked: boolean;
  // The action that runs right now for this winner, to show it loading.
  busy?: "confirm" | "unconfirm" | "block" | null;
  compact?: boolean;
}>();
const emit = defineEmits<{ confirm: []; unconfirm: []; block: [] }>();

const { user } = useAuth();

const menu = computed<DropdownMenuItem[][]>(() => {
  const items: DropdownMenuItem[][] = [];
  if (user.value) items.push([{ label: "Open profile", icon: "i-lucide-user", to: `/members/${props.winner.id}` }]);
  if (props.winner.confirmed) items.push([{ label: "Undo confirmation", icon: "i-lucide-undo-2", onSelect: () => emit("unconfirm") }]);
  if (props.canBlock && !props.blocked) {
    items.push([{ label: "Block from my raffles", icon: "i-lucide-user-x", color: "error", onSelect: () => emit("block") }]);
  }
  return items;
});
</script>

<template>
  <UCard
    :ui="{ body: compact ? 'p-3 sm:p-3' : 'p-4 sm:p-5' }"
    class="transition"
    :class="winner.confirmed ? 'ring-success/60 bg-success/5' : ''"
  >
    <div class="flex items-center gap-4" :class="compact ? '' : 'sm:flex-col sm:text-center'">
      <div class="relative shrink-0">
        <UAvatar :src="winner.avatarUrl || '/default_avatar.png'" :alt="winner.displayName" :size="compact ? 'lg' : '3xl'" />
        <span
          v-if="winner.confirmed"
          class="absolute -right-1 -bottom-1 flex size-6 items-center justify-center rounded-full bg-success text-inverted ring-2 ring-(--ui-bg)"
        >
          <UIcon name="i-lucide-check" class="size-4" />
        </span>
      </div>

      <div class="min-w-0 flex-1" :class="compact ? '' : 'sm:w-full'">
        <p class="flex items-center gap-1 font-semibold" :class="compact ? '' : 'sm:justify-center sm:text-lg'">
          <span class="truncate" :title="winner.displayName">{{ winner.displayName }}</span>
          <img v-if="winner.isCommunityAmbassador" src="/community-ambassador.png" alt="Community Ambassador" title="Community Ambassador" class="size-4 shrink-0" />
        </p>
        <p v-if="winner.username" class="truncate text-sm text-muted">@{{ winner.username }}</p>
        <div class="mt-1 flex flex-wrap items-center gap-1.5" :class="compact ? '' : 'sm:justify-center'">
          <UBadge :label="`${winner.checkIns} ${winner.checkIns === 1 ? 'check-in' : 'check-ins'}`" icon="i-lucide-map-pin-check" color="neutral" variant="subtle" size="sm" class="tabular" />
          <UBadge v-if="winner.previous" label="Earlier draw" icon="i-lucide-history" color="neutral" variant="outline" size="sm" />
          <UBadge v-if="blocked" label="Blocked" icon="i-lucide-user-x" color="error" variant="subtle" size="sm" />
        </div>
        <p v-if="winner.confirmed" class="mt-1.5 text-xs text-muted">
          Confirmed<template v-if="winner.hasMarker"> by {{ winner.marker.displayName || winner.marker.username }}</template>
          <template v-if="winner.hasConfirmedAt"> · <LocalTime :value="winner.confirmedAt" format="relative" /></template>
        </p>
      </div>

      <div class="flex shrink-0 items-center gap-1" :class="compact ? '' : 'sm:w-full sm:justify-center'">
        <UButton
          v-if="!winner.confirmed && !winner.previous"
          label="Confirm"
          icon="i-lucide-check"
          color="success"
          :size="compact ? 'sm' : 'lg'"
          :loading="busy === 'confirm'"
          :class="compact ? '' : 'sm:flex-1 sm:justify-center'"
          @click="emit('confirm')"
        />
        <UButton
          v-else-if="winner.confirmed && compact"
          icon="i-lucide-undo-2"
          color="neutral"
          variant="ghost"
          size="sm"
          aria-label="Undo confirmation"
          :loading="busy === 'unconfirm'"
          @click="emit('unconfirm')"
        />
        <UDropdownMenu v-if="menu.length" :items="menu" :content="{ align: 'end' }">
          <UButton icon="i-lucide-ellipsis-vertical" color="neutral" variant="ghost" :size="compact ? 'sm' : 'md'" aria-label="More" :loading="busy === 'block' || (!compact && busy === 'unconfirm')" />
        </UDropdownMenu>
      </div>
    </div>
  </UCard>
</template>

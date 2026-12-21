<script setup lang="ts">
import type { Member } from "~/types/clubs";

// MemberHeader is the profile at the top of a member page. The default slot holds actions.
const props = defineProps<{ member: Member; importedAt?: string }>();

const name = computed(() => props.member.displayName || props.member.username || props.member.id);
</script>

<template>
  <UCard>
    <div class="flex flex-col gap-4 sm:flex-row sm:items-center">
      <div class="flex min-w-0 flex-1 items-center gap-4">
        <UAvatar :src="member.avatarUrl || '/default_avatar.png'" :alt="name" size="3xl" class="ring-2 ring-default" />
        <div class="min-w-0">
          <div class="flex flex-wrap items-center gap-2">
            <h1 class="truncate text-xl font-semibold text-highlighted">{{ name }}</h1>
            <UBadge v-if="member.isCommunityAmbassador" color="primary" variant="subtle" size="sm">
              <img src="/community-ambassador.png" alt="" class="size-3.5" />
              Community Ambassador
            </UBadge>
          </div>
          <p v-if="member.username" class="truncate text-sm text-muted">@{{ member.username }}</p>
          <div class="mt-1 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-muted">
            <span class="flex min-w-0 items-center gap-1">
              ID <span class="truncate font-mono">{{ member.id }}</span>
              <CopyButton :value="member.id" size="xs" />
            </span>
            <span v-if="importedAt">Imported <LocalTime :value="importedAt" format="relative" /></span>
          </div>
        </div>
      </div>
      <div v-if="$slots.default" class="flex shrink-0 gap-2">
        <slot />
      </div>
    </div>
  </UCard>
</template>

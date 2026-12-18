<script setup lang="ts">
import type { ToolMember } from "~/types/tools";

// MemberLine is a member with avatar and names in a list row. With link, the name opens their profile.
defineProps<{ member: ToolMember; link?: boolean; size?: "sm" | "md" | "lg" }>();

const NuxtLink = resolveComponent("NuxtLink");
</script>

<template>
  <component :is="link ? NuxtLink : 'div'" :to="link ? `/members/${member.id}` : undefined" class="flex min-h-9 min-w-0 flex-1 items-center gap-3" :title="member.id">
    <UAvatar :src="member.avatarUrl || '/default_avatar.png'" :alt="member.displayName" :size="size ?? 'md'" />
    <div class="min-w-0">
      <p class="flex items-center gap-1 text-sm font-medium">
        <span class="truncate" :class="link ? 'hover:underline' : ''">{{ member.displayName }}</span>
        <img v-if="member.isCommunityAmbassador" src="/community-ambassador.png" alt="Community Ambassador" title="Community Ambassador" class="size-4 shrink-0" />
      </p>
      <p v-if="member.username" class="truncate text-xs text-muted">@{{ member.username }}</p>
    </div>
  </component>
</template>

<script setup lang="ts">
import type { Member } from "~/types/clubs";

// MemberLink is a member with avatar and names, linking to their page in a club or to their profile.
const props = defineProps<{
  member: Member;
  // With a club, the link goes to the member's page of that club.
  clubId?: string;
  // Hide the username below the name.
  compact?: boolean;
}>();

const to = computed(() => (props.clubId ? `/clubs/${props.clubId}/members/${props.member.id}` : `/members/${props.member.id}`));
const name = computed(() => props.member.displayName || props.member.username || props.member.id);
</script>

<template>
  <!-- Rows without a username line keep the height of the ones with it, so lists stay even. -->
  <NuxtLink :to="to" class="group flex min-w-0 items-center gap-2.5" :class="!compact && 'min-h-9'" :title="member.username ? `@${member.username}` : member.id">
    <UAvatar :src="member.avatarUrl || '/default_avatar.png'" :alt="name" :size="compact ? 'xs' : 'sm'" />
    <div class="min-w-0">
      <div class="flex items-center gap-1">
        <span class="truncate font-medium text-highlighted group-hover:text-primary">{{ name }}</span>
        <ClubsCaBadge v-if="member.isCommunityAmbassador" />
      </div>
      <p v-if="!compact && member.username && member.username !== name" class="truncate text-xs text-muted">@{{ member.username }}</p>
    </div>
  </NuxtLink>
</template>

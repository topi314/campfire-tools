<script setup lang="ts">
// EventCover is the cover photo of an event, or the avatar of its club when it has none.
defineProps<{ coverPhotoUrl?: string; clubAvatarUrl?: string; name: string; size?: "sm" | "md" | "lg" }>();
</script>

<template>
  <UAvatar
    :src="coverPhotoUrl || clubAvatarUrl || '/default.png'"
    :alt="name"
    :size="size ?? 'md'"
    :ui="{ root: 'rounded-md', image: 'rounded-md object-cover' }"
  />
</template>

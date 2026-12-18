<script setup lang="ts">
// CaBadge marks clubs, events and members of Community Ambassadors.
withDefaults(defineProps<{ size?: "sm" | "md" }>(), { size: "sm" });
</script>

<template>
  <UTooltip text="Community Ambassador">
    <img
      src="/community-ambassador.png"
      alt="Community Ambassador"
      :class="size === 'md' ? 'size-5' : 'size-4'"
      class="inline-block shrink-0 align-text-bottom"
    />
  </UTooltip>
</template>

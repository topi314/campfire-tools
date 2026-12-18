<script setup lang="ts">
// RewardsQrCode is the QR code of a reward link. The image is transparent, so it sits on white to scan in dark mode too.
defineProps<{ src: string; size?: "md" | "lg" }>();
</script>

<template>
  <div class="inline-flex rounded-xl bg-white p-3 shadow-sm ring-1 ring-default">
    <img :src="src" alt="QR code of the reward link" :class="size === 'lg' ? 'size-56 sm:size-64' : 'size-48'" class="block" />
  </div>
</template>

<script setup lang="ts">
import type { Music } from "~/wrapped/engine/export.js";
import { useVolume } from "~/wrapped/playback";

// Volume changes how loud the music of the preview is. Exported videos keep the full volume.
const props = defineProps<{ music: Music }>();

const { volume, icon, toggleMute } = useVolume(props.music);
</script>

<template>
  <UTooltip text="Only for listening, exported videos keep the full volume">
    <div class="flex items-center gap-1.5">
      <UButton :icon="icon" color="neutral" variant="ghost" :aria-label="volume ? 'Mute' : 'Unmute'" @click="toggleMute" />
      <USlider v-model="volume" :min="0" :max="100" size="sm" class="hidden w-20 sm:flex" aria-label="Volume" />
    </div>
  </UTooltip>
</template>

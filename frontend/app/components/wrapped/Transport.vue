<script setup lang="ts">
// Transport are the buttons that move through the slides of a Wrapped.
defineProps<{
  playing: boolean;
  disabled?: boolean;
}>();

const emit = defineEmits<{
  first: [];
  prev: [];
  toggle: [];
  next: [];
  last: [];
}>();
</script>

<template>
  <div class="flex items-center gap-1">
    <UTooltip text="First slide">
      <UButton icon="i-lucide-skip-back" color="neutral" variant="ghost" aria-label="First slide" :disabled="disabled" @click="emit('first')" />
    </UTooltip>
    <UTooltip text="Previous slide">
      <UButton icon="i-lucide-chevron-left" color="neutral" variant="ghost" aria-label="Previous slide" :disabled="disabled" @click="emit('prev')" />
    </UTooltip>
    <UButton
      :icon="playing ? 'i-lucide-pause' : 'i-lucide-play'"
      :aria-label="playing ? 'Pause' : 'Play'"
      size="lg"
      class="rounded-full"
      data-tour="play"
      :disabled="disabled"
      @click="emit('toggle')"
    />
    <UTooltip text="Next slide">
      <UButton icon="i-lucide-chevron-right" color="neutral" variant="ghost" aria-label="Next slide" :disabled="disabled" @click="emit('next')" />
    </UTooltip>
    <UTooltip text="Last slide">
      <UButton icon="i-lucide-skip-forward" color="neutral" variant="ghost" aria-label="Last slide" :disabled="disabled" @click="emit('last')" />
    </UTooltip>
  </div>
</template>

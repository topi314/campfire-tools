<script setup lang="ts">
import type { NuxtError } from "#app";

const props = defineProps<{ error: NuxtError }>();

const title = computed(() => (props.error.statusCode === 404 ? "Page not found" : props.error.statusCode === 403 ? "No access" : "Something went wrong"));
</script>

<template>
  <UApp>
    <div class="min-h-dvh flex items-center justify-center p-4">
      <UEmpty
        :icon="error.statusCode === 404 ? 'i-lucide-map-pin-off' : 'i-lucide-triangle-alert'"
        :title="title"
        :description="error.statusMessage || error.message"
        :actions="[{ label: 'Back home', icon: 'i-lucide-house', onClick: () => clearError({ redirect: '/' }) }]"
      />
    </div>
  </UApp>
</template>

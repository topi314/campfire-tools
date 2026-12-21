<script setup lang="ts">
// ApidocsCodeBlock is a block of code, like an example request or response, with a copy button.
defineProps<{ code: string; label?: string }>();
</script>

<template>
  <div class="relative overflow-hidden rounded-lg bg-elevated/60 ring-1 ring-default">
    <div v-if="label" class="flex items-center justify-between gap-2 border-b border-default px-3 py-1.5">
      <span class="text-xs font-medium text-muted">{{ label }}</span>
      <CopyButton :value="code" size="xs" />
    </div>
    <CopyButton v-else :value="code" size="xs" class="absolute right-2 top-2" />
    <pre class="overflow-x-auto p-3 text-[13px] leading-relaxed font-mono"><code>{{ code }}</code></pre>
  </div>
</template>

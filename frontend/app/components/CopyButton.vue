<script setup lang="ts">
// CopyButton copies text, like a share link or a reward code, and confirms it with a check mark. Without a label it is
// just the icon; name tells screen readers what it copies then.
const props = withDefaults(defineProps<{ value: string; label?: string; name?: string; size?: "xs" | "sm" | "md" | "lg" }>(), { size: "sm" });

const { copy, copied } = useClipboard({ copiedDuring: 1500 });
</script>

<template>
  <UButton
    :icon="copied ? 'i-lucide-check' : 'i-lucide-copy'"
    :label="label ? (copied ? 'Copied' : label) : undefined"
    :color="copied ? 'success' : 'neutral'"
    variant="outline"
    :size="size"
    :aria-label="label ?? name ?? 'Copy'"
    @click="copy(props.value)"
  />
</template>

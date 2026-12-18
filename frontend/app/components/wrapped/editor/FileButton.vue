<script setup lang="ts">
// FileButton is a button that lets the user pick files from their device.
const props = withDefaults(
  defineProps<{
    label?: string;
    icon?: string;
    accept?: string;
    multiple?: boolean;
    disabled?: boolean;
    size?: "xs" | "sm" | "md";
    variant?: "outline" | "soft" | "ghost" | "link";
  }>(),
  { label: undefined, icon: "i-lucide-image-plus", accept: "image/*", size: "sm", variant: "outline" },
);

const emit = defineEmits<{ files: [files: File[]] }>();

const input = useTemplateRef<HTMLInputElement>("input");

function picked() {
  const files = [...(input.value?.files ?? [])];
  if (input.value) {
    input.value.value = "";
  }
  if (files.length) {
    emit("files", props.multiple ? files : files.slice(0, 1));
  }
}
</script>

<template>
  <span class="inline-flex">
    <UButton :label="label" :icon="icon" :size="size" color="neutral" :variant="variant" :disabled="disabled" @click="input?.click()" />
    <input ref="input" type="file" :accept="accept" :multiple="multiple" hidden @change="picked" />
  </span>
</template>

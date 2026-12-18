<script setup lang="ts">
// RewardsCodesInput is the text area to paste codes into, one per line. Codes can also come from a text file.
const model = defineModel<string>({ required: true });

defineProps<{ placeholder?: string }>();

const toast = useToast();
const fileInput = useTemplateRef<HTMLInputElement>("file");

// The backend splits codes the same way: new lines, commas, semicolons, spaces and tabs.
const count = computed(() => model.value.split(/[\n\r,; \t]+/).filter(Boolean).length);

async function loadFile(event: Event) {
  const input = event.target as HTMLInputElement;
  const file = input.files?.[0];
  input.value = "";
  if (!file) return;
  try {
    const text = await file.text();
    model.value = model.value.trim() ? `${model.value.trimEnd()}\n${text}` : text;
  } catch {
    toast.add({ title: "Could not read the file", color: "error" });
  }
}
</script>

<template>
  <div class="flex flex-col gap-2">
    <UTextarea v-model="model" :rows="8" autoresize :maxrows="16" :placeholder="placeholder ?? 'One code per line'" class="w-full" :ui="{ base: 'font-mono text-sm' }" />
    <div class="flex items-center justify-between gap-2">
      <span class="text-sm text-muted tabular">{{ count === 1 ? "1 code" : `${count.toLocaleString()} codes` }}</span>
      <UButton icon="i-lucide-file-up" label="Load from file" color="neutral" variant="ghost" size="sm" @click="fileInput?.click()" />
      <input ref="file" type="file" accept=".txt,.csv,text/plain,text/csv" class="hidden" @change="loadFile" />
    </div>
  </div>
</template>

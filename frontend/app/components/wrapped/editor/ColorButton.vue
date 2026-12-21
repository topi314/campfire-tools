<script setup lang="ts">
// ColorButton shows one color of the theme and opens a picker for it. Changes show right away, and the whole change
// is one step to undo.
import { useEditor } from "~/wrapped/editor";
import { COLOR_KEYS } from "~/wrapped/engine/themes.js";
import { swatchColors } from "~/wrapped/engine/designs/palettes.js";

const props = defineProps<{
  colorKey: string;
  label: string;
}>();

const editor = useEditor();
const { project } = editor;

const open = ref(false);
const color = computed(() => String(project.value.theme[props.colorKey] ?? "#000000"));
const hex = ref(color.value);
const note = computed(() => editor.colorNote(props.colorKey, color.value));
const canPick = import.meta.client && "EyeDropper" in window;

let before: ReturnType<typeof editor.beginColor> | null = null;
let start = "";

watch(open, (value) => {
  if (value) {
    before = editor.beginColor();
    start = color.value;
    hex.value = color.value;
  } else if (before) {
    editor.endColor(before, color.value !== start);
    before = null;
  }
});

// Ready colors: those of the theme, of the design and black and white.
const swatches = computed(() => [
  ...new Set([...COLOR_KEYS.map(([k]) => String(project.value.theme[k])), ...swatchColors(project.value.theme.design, {}), "#ffffff", "#1c1c1c"]),
]);

function set(value: string | undefined) {
  if (!value || value.toLowerCase() === color.value.toLowerCase()) {
    return;
  }
  const next = value.toLowerCase();
  hex.value = next;
  editor.update((p) => {
    p.theme[props.colorKey] = next;
  });
}

// parseHex accepts colors with or without #, short or long, and returns them in full or null.
function parseHex(text: string): string | null {
  const match = text.trim().match(/^#?([0-9a-f]{3}|[0-9a-f]{6})$/i);
  if (!match) {
    return null;
  }
  const value = match[1]!.length === 3 ? [...match[1]!].map((c) => c + c).join("") : match[1]!;
  return `#${value.toLowerCase()}`;
}

function onHex(text: string) {
  hex.value = text;
  const parsed = parseHex(text);
  if (parsed) {
    set(parsed);
  }
}

async function pickFromScreen() {
  try {
    const result = await new (window as unknown as { EyeDropper: new () => { open: () => Promise<{ sRGBHex: string }> } }).EyeDropper().open();
    set(result.sRGBHex);
  } catch {
    // Canceled.
  }
}
</script>

<template>
  <UPopover v-model:open="open" :content="{ side: 'bottom', align: 'start' }">
    <button
      type="button"
      class="flex w-full items-center gap-2 rounded-md border border-default px-2 py-1.5 text-left text-sm hover:bg-elevated"
      :aria-label="`${label}: ${color}`"
    >
      <span class="size-5 shrink-0 rounded ring ring-default" :style="{ backgroundColor: color }" />
      <span class="min-w-0 flex-1 truncate">{{ label }}</span>
      <span class="font-mono text-xs text-dimmed">{{ color }}</span>
    </button>
    <template #content>
      <div class="flex w-64 flex-col gap-3 p-3" role="dialog" :aria-label="`Color: ${label}`">
        <UColorPicker :model-value="color" size="sm" class="self-center" @update:model-value="set" />
        <div class="flex items-center gap-2">
          <span class="size-8 shrink-0 rounded ring ring-default" :style="{ backgroundColor: color }" />
          <UInput :model-value="hex" :maxlength="7" aria-label="Hex color" class="flex-1 font-mono" spellcheck="false" autocomplete="off" @update:model-value="(v) => onHex(String(v))" />
          <UButton v-if="canPick" icon="i-lucide-pipette" color="neutral" variant="outline" aria-label="Pick a color from the screen" @click="pickFromScreen" />
        </div>
        <div class="flex flex-wrap gap-1.5">
          <button
            v-for="swatch in swatches"
            :key="swatch"
            type="button"
            class="size-6 rounded ring ring-default transition hover:scale-110"
            :class="{ 'ring-2 ring-primary': swatch.toLowerCase() === color.toLowerCase() }"
            :style="{ backgroundColor: swatch }"
            :aria-label="swatch"
            @click="set(swatch)"
          />
        </div>
        <p v-if="note" class="flex items-center gap-1.5 text-xs text-warning">
          <UIcon name="i-lucide-triangle-alert" class="size-4 shrink-0" />
          {{ note }}
        </p>
      </div>
    </template>
  </UPopover>
</template>

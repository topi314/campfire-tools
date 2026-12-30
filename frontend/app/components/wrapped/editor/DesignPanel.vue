<script setup lang="ts">
// DesignPanel changes the look of the video: design, colors, font, transitions and timing.
import { useEditor } from "~/wrapped/editor";
import { CREATURE_ENTER, CREATURE_MOVES, LOGO, PICTURES, transitionItems } from "~/wrapped/options";
import { DESIGN_INFO, swatchColors } from "~/wrapped/engine/designs/palettes.js";
import { COLOR_KEYS, FONTS, TOGGLE_KEYS } from "~/wrapped/engine/themes.js";

const editor = useEditor();
const { project, data, canUndo } = editor;

const CUSTOM = "custom";

// The editor changes the project in place. Without a copy the theme stays the same object, and nothing below updates.
const theme = computed(() => ({ ...project.value.theme }));
const info = computed(() => DESIGN_INFO[theme.value.design] ?? DESIGN_INFO.glow!);
const designs = computed(() =>
  Object.entries(DESIGN_INFO).map(([key, d]) => ({ key, label: d.label, colors: swatchColors(key, theme.value) })),
);
const customColors = computed(() => COLOR_KEYS.some(([k]) => theme.value[k] !== info.value.presets[theme.value.preset]?.[k]));
const presetItems = computed(() => [
  ...(customColors.value ? [{ value: CUSTOM, label: "Custom colors", disabled: true }] : []),
  ...Object.entries(info.value.presets).map(([value, p]) => ({ value, label: p.label })),
]);
const fontItems = Object.entries(FONTS).map(([value, f]) => ({ value, label: f.label }));
const allTransitions = transitionItems();
const toggles = computed(() => TOGGLE_KEYS.filter(([k]) => info.value.toggles.includes(k)));

function setClubName(value: string) {
  editor.update((p) => {
    p.clubName = value.trim();
  });
}
</script>

<template>
  <div class="flex flex-col gap-6">
    <div class="grid grid-cols-2 gap-2" data-tour="random">
      <UButton label="Surprise me" icon="i-lucide-dices" color="primary" variant="soft" block @click="editor.surprise()" />
      <UButton label="Random colors" icon="i-lucide-palette" color="neutral" variant="outline" block @click="editor.randomizeColors()" />
      <UButton label="Undo" icon="i-lucide-undo-2" color="neutral" variant="outline" block :disabled="!canUndo" @click="editor.undo()" />
      <UTooltip text="Start over with the default look, music, slides and settings">
        <UButton label="Reset" icon="i-lucide-rotate-ccw" color="neutral" variant="outline" block @click="editor.resetAll()" />
      </UTooltip>
    </div>

    <UFormField label="Club name" hint="As it shows in the video">
      <UInput :model-value="project.clubName" :placeholder="data.club.name" :maxlength="80" class="w-full" @update:model-value="(v) => setClubName(String(v))" />
    </UFormField>

    <section class="flex flex-col gap-2">
      <h3 class="text-sm font-medium">Design</h3>
      <div class="grid grid-cols-2 gap-2 sm:grid-cols-3" role="radiogroup" aria-label="Design" data-tour="designs">
        <button
          v-for="d in designs"
          :key="d.key"
          type="button"
          role="radio"
          :aria-checked="d.key === theme.design"
          class="flex flex-col gap-1.5 rounded-lg border p-2 text-left text-sm transition hover:border-primary/60"
          :class="d.key === theme.design ? 'border-primary bg-primary/5 ring-1 ring-primary' : 'border-default'"
          @click="d.key !== theme.design && editor.selectDesign(d.key)"
        >
          <span class="flex h-6 overflow-hidden rounded">
            <span v-for="(c, i) in d.colors" :key="i" class="flex-1" :style="{ backgroundColor: c }" />
          </span>
          <span class="truncate" :class="{ 'font-medium text-primary': d.key === theme.design }">{{ d.label }}</span>
        </button>
      </div>
    </section>

    <div class="grid gap-4 sm:grid-cols-2">
      <UFormField label="Color preset">
        <USelect
          :model-value="customColors ? CUSTOM : theme.preset"
          :items="presetItems"
          class="w-full"
          @update:model-value="(v) => v !== CUSTOM && editor.selectPreset(String(v))"
        />
      </UFormField>
      <UFormField v-if="!info.fixedFont" label="Font">
        <USelect :model-value="theme.font" :items="fontItems" class="w-full" @update:model-value="(v) => editor.setTheme('font', String(v))" />
      </UFormField>
      <template v-if="theme.design === 'creatures'">
        <UFormField label="Creatures on the slides">
          <USelect :model-value="theme.creatureMoves" :items="CREATURE_MOVES" class="w-full" @update:model-value="(v) => editor.setTheme('creatureMoves', String(v))" />
        </UFormField>
        <UFormField label="Creatures come in">
          <USelect :model-value="theme.creatureEnter" :items="CREATURE_ENTER" class="w-full" @update:model-value="(v) => editor.setTheme('creatureEnter', String(v))" />
        </UFormField>
      </template>
      <UFormField label="Club logo">
        <USelect :model-value="theme.logo" :items="LOGO" class="w-full" @update:model-value="(v) => editor.setTheme('logo', String(v))" />
      </UFormField>
      <UFormField label="Avatars">
        <USelect :model-value="theme.pictures" :items="PICTURES" class="w-full" @update:model-value="(v) => editor.setTheme('pictures', String(v))" />
      </UFormField>
    </div>

    <section class="flex flex-col gap-4">
      <h3 class="text-sm font-medium">Timing and transitions</h3>
      <UFormField :label="`Seconds per slide: ${project.seconds}`">
        <USlider
          :model-value="project.seconds"
          :min="3"
          :max="10"
          :step="1"
          aria-label="Seconds per slide"
          @update:model-value="(v) => editor.update((p) => (p.seconds = Number(v)))"
        />
      </UFormField>
      <div class="flex items-end gap-2">
        <UFormField label="Transitions" class="flex-1">
          <USelect :model-value="theme.transition" :items="allTransitions" class="w-full" @update:model-value="(v) => editor.setTheme('transition', String(v))" />
        </UFormField>
        <UTooltip v-if="editor.isMix(theme.transition)" text="Every project mixes the transitions in its own order. This gives it a new one">
          <UButton label="Shuffle" icon="i-lucide-shuffle" color="neutral" variant="outline" @click="editor.shuffle()" />
        </UTooltip>
      </div>
      <UFormField :label="`Transition speed: ${project.transitionSpeed}×`">
        <USlider
          :model-value="project.transitionSpeed"
          :min="0.5"
          :max="2"
          :step="0.1"
          aria-label="Transition speed"
          @update:model-value="(v) => editor.update((p) => (p.transitionSpeed = Number(v)))"
          @change="editor.showNextTransition()"
        />
      </UFormField>
    </section>

    <section v-if="theme.element !== 'all'" class="flex flex-col gap-2">
      <h3 class="text-sm font-medium">Colors</h3>
      <p class="text-xs text-muted">These come from the color preset. Change any of them to make your own.</p>
      <div class="grid grid-cols-2 gap-2">
        <WrappedEditorColorButton v-for="[k, label] in COLOR_KEYS" :key="k" :color-key="k" :label="label" />
      </div>
    </section>

    <section v-else class="flex flex-col gap-2">
      <h3 class="text-sm font-medium">Colors</h3>
      <p class="text-xs text-muted">The other slides keep the colors of their element.</p>
      <WrappedEditorColorButton color-key="background" label="Background of the first slide" />
    </section>

    <section v-if="toggles.length" class="flex flex-col gap-2">
      <USwitch
        v-for="[k, label] in toggles"
        :key="k"
        :model-value="!!theme[k]"
        :label="label"
        @update:model-value="(v) => editor.setTheme(k, v)"
      />
    </section>
  </div>
</template>

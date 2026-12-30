<script setup lang="ts">
// SlideItem is one slide in the list of the editor: whether it is in the video, its place, and its settings.
import type { WrappedCatalogEntry } from "~/types/wrapped";
import { useEditor } from "~/wrapped/editor";
import { slideHelp } from "~/wrapped/help";
import { DEFAULT, INTRO_ELEMENTS, slideTransitionItems } from "~/wrapped/options";
import { DESIGN_INFO } from "~/wrapped/engine/designs/palettes.js";
import { statChoices } from "~/wrapped/engine/slides.js";
import { MAX_FAREWELL, MAX_TITLE, TOP_COUNTS } from "~/wrapped/engine/store.js";

const props = defineProps<{
  entry: WrappedCatalogEntry;
  index: number;
  count: number;
}>();

const emit = defineEmits<{
  dragstart: [id: string];
  people: [];
}>();

const editor = useEditor();
const { project, data, slides, photoURLs, currentID } = editor;

const expanded = ref(false);
const dropAt = ref<"before" | "after" | null>(null);
const dragging = ref(false);
// Text can only be selected while the slide itself can't be dragged.
const draggable = ref(true);

const id = computed(() => props.entry.id);
const first = computed(() => slides.value.findIndex((s) => s.id === id.value));
const editable = computed(() => first.value >= 0 && !props.entry.custom);
const slide = computed(() => slides.value.findLast((s) => s.id === id.value));
const choices = computed(() => statChoices(id.value, data.value));
const canPhoto = computed(() => props.entry.available && props.entry.kind !== "photo");
const hasSettings = computed(
  () => editable.value || canPhoto.value || props.entry.custom || first.value > 0 || id.value === "fireworks" || (hasElements.value && first.value >= 0),
);
const current = computed(() => currentID.value === id.value);

const headerPhoto = computed(() => project.value.headerPhotos[id.value]);
const background = computed(() => project.value.backgrounds[id.value]);
watchEffect(() => {
  for (const photo of [headerPhoto.value, background.value]) {
    if (photo) {
      editor.loadPhoto(photo);
    }
  }
});

const transitionItems = computed(() => slideTransitionItems(editor.defaultTransitionLabel(first.value)));
// The evolutions designs let every slide have an element of its own.
const hasElements = computed(() => !!DESIGN_INFO[project.value.theme.design]?.elements);
const elementItems = computed(() => [
  { value: DEFAULT, label: project.value.theme.element === "all" ? "Taking turns" : "Like the other slides" },
  ...INTRO_ELEMENTS,
]);
const topCountItems = TOP_COUNTS.map((n) => ({ value: n, label: `Top ${n}` }));

const shownStats = computed(() => choices.value.filter(([k]) => !project.value.hidden[id.value]?.[k]));

function show() {
  editor.seekSlide(id.value);
}

function setEnabled(value: boolean | "indeterminate") {
  editor.update((p) => {
    p.enabled[id.value] = value === true;
  });
}

function setTitle(value: string) {
  editor.update((p) => {
    if (value.trim()) {
      p.titles[id.value] = value;
    } else {
      delete p.titles[id.value];
    }
  });
  show();
}

function setFarewell(value: string) {
  editor.update((p) => {
    p.farewell = value;
  });
  show();
}

function setStat(k: string, shown: boolean | "indeterminate") {
  editor.update((p) => {
    p.hidden[id.value] = { ...p.hidden[id.value], [k]: shown !== true };
  });
  show();
}

function setTransition(value: string) {
  editor.update((p) => {
    if (value && value !== DEFAULT) {
      p.transitions[id.value] = value;
    } else {
      delete p.transitions[id.value];
    }
  });
  editor.showTransition(first.value);
}

function setElement(value: string) {
  editor.update((p) => {
    if (value && value !== DEFAULT) {
      p.elements[id.value] = value;
    } else {
      delete p.elements[id.value];
    }
  });
  show();
}

function onDragStart(e: DragEvent) {
  e.dataTransfer?.setData("text/plain", id.value);
  if (e.dataTransfer) {
    e.dataTransfer.effectAllowed = "move";
  }
  dragging.value = true;
  emit("dragstart", id.value);
}

function onDragOver(e: DragEvent) {
  e.preventDefault();
  const rect = (e.currentTarget as HTMLElement).getBoundingClientRect();
  dropAt.value = e.clientY < rect.top + rect.height / 2 ? "before" : "after";
}

function onDrop(e: DragEvent) {
  e.preventDefault();
  const after = dropAt.value === "after";
  dropAt.value = null;
  editor.drop(e.dataTransfer?.getData("text/plain") ?? "", id.value, after);
}
</script>

<template>
  <li
    :draggable="draggable"
    class="relative rounded-lg border bg-default transition"
    :class="[
      current ? 'border-primary/60 ring-1 ring-primary/30' : 'border-default',
      dragging ? 'opacity-50' : '',
      !entry.available ? 'opacity-70' : '',
    ]"
    @dragstart="onDragStart"
    @dragend="dragging = false"
    @dragover="onDragOver"
    @dragleave="dropAt = null"
    @drop="onDrop"
  >
    <span v-if="dropAt" class="pointer-events-none absolute inset-x-1 h-0.5 rounded bg-primary" :class="dropAt === 'before' ? '-top-1' : '-bottom-1'" />

    <div class="flex items-center gap-2 px-2 py-1.5">
      <UIcon name="i-lucide-grip-vertical" class="size-4 shrink-0 cursor-grab text-dimmed" title="Drag to reorder" />
      <UCheckbox :model-value="entry.enabled" :disabled="!entry.available" :aria-label="`Include ${entry.label}`" @update:model-value="setEnabled" />
      <div class="flex min-w-0 flex-1 flex-col">
        <div class="flex min-w-0 items-center gap-1">
          <button type="button" class="truncate text-left text-sm font-medium hover:text-primary" :class="{ 'text-primary': current }" @click="editor.seekSlide(id)">
            {{ entry.label }}
          </button>
          <UPopover :content="{ side: 'top' }">
            <UButton icon="i-lucide-circle-help" size="xs" color="neutral" variant="link" :aria-label="`What is ${entry.label}?`" class="shrink-0 p-0.5" />
            <template #content>
              <div class="max-w-72 p-3 text-sm">
                <p class="font-medium">{{ entry.label }}</p>
                <p class="mt-1 text-muted">{{ slideHelp(entry) }}</p>
              </div>
            </template>
          </UPopover>
          <UBadge v-if="entry.custom" :label="editor.CUSTOM_KINDS[entry.kind ?? ''] || 'Custom'" size="sm" color="primary" variant="subtle" class="shrink-0" />
          <UBadge v-if="entry.sensitive && entry.available" :label="project.anonymous[id] ? 'Anonymous' : 'Names members'" size="sm" :color="project.anonymous[id] ? 'neutral' : 'warning'" variant="subtle" class="shrink-0" />
        </div>
        <span v-if="!entry.available" class="text-xs text-muted">{{ entry.note || `No data for ${data.year}` }}</span>
        <UButton
          v-if="id === 'member' && !entry.available"
          label="Pick under People"
          icon="i-lucide-users"
          size="xs"
          variant="link"
          class="self-start px-0"
          @click="emit('people')"
        />
      </div>
      <div class="flex shrink-0 items-center">
        <UButton icon="i-lucide-arrow-up" size="xs" color="neutral" variant="ghost" aria-label="Move up" :disabled="index === 0" @click="editor.move(id, -1)" />
        <UButton icon="i-lucide-arrow-down" size="xs" color="neutral" variant="ghost" aria-label="Move down" :disabled="index === count - 1" @click="editor.move(id, 1)" />
        <UButton
          v-if="hasSettings"
          :icon="expanded ? 'i-lucide-chevron-up' : 'i-lucide-settings-2'"
          size="xs"
          :color="expanded ? 'primary' : 'neutral'"
          variant="ghost"
          :aria-label="`Settings of ${entry.label}`"
          :aria-expanded="expanded"
          @click="expanded = !expanded"
        />
      </div>
    </div>

    <div v-if="expanded" class="flex flex-col gap-3 border-t border-default p-3" @pointerenter="draggable = false" @pointerleave="draggable = true">
      <div v-if="entry.sensitive && entry.available" class="flex items-center justify-between gap-3">
        <span class="text-sm text-warning">Names members publicly.</span>
        <USwitch :model-value="!!project.anonymous[id]" label="Anonymous" size="sm" @update:model-value="(v) => editor.update((p) => (p.anonymous[id] = v))" />
      </div>

      <div v-if="id === 'member'" class="flex flex-wrap items-center justify-between gap-2">
        <span class="text-sm text-muted">Who it is, their message and their numbers are under People.</span>
        <UButton label="Edit under People" icon="i-lucide-users" size="sm" color="neutral" variant="outline" @click="emit('people')" />
      </div>

      <UFormField v-if="editable" label="Title" hint="Empty for the normal one" size="sm">
        <UInput :model-value="project.titles[id] || ''" :placeholder="slide?.defaultTitle || ''" :maxlength="MAX_TITLE" class="w-full" @focus="show" @update:model-value="(v) => setTitle(String(v))" />
      </UFormField>

      <UFormField v-if="editable && id === 'fireworks'" label="Text below" size="sm">
        <UTextarea
          :model-value="project.farewell"
          placeholder="e.g. Happy New Year!"
          :maxlength="MAX_FAREWELL"
          :rows="2"
          autoresize
          class="w-full"
          @focus="show"
          @update:model-value="(v) => setFarewell(String(v))"
        />
      </UFormField>

      <fieldset v-if="editable && choices.length" class="flex flex-col gap-1.5">
        <legend class="mb-1 text-sm font-medium">Stats on this slide</legend>
        <div class="grid grid-cols-2 gap-1.5">
          <UCheckbox
            v-for="[k, label] in choices"
            :key="k"
            :model-value="!project.hidden[id]?.[k]"
            :label="label"
            size="sm"
            :disabled="shownStats.length === 1 && !project.hidden[id]?.[k]"
            @update:model-value="(v) => setStat(k, v)"
          />
        </div>
      </fieldset>

      <UFormField v-if="id === 'topTrainers' && entry.available" label="How many trainers" hint="Ten per slide" size="sm">
        <USelect :model-value="project.topCount" :items="topCountItems" class="w-full" @update:model-value="(v) => editor.update((p) => (p.topCount = Number(v)))" />
      </UFormField>

      <UFormField v-if="hasElements && first >= 0" label="Eeveelution" size="sm">
        <USelect :model-value="project.elements[id] || DEFAULT" :items="elementItems" class="w-full" @update:model-value="(v) => setElement(String(v))" />
      </UFormField>

      <UFormField v-if="first > 0" label="Transition into this slide" size="sm">
        <USelect :model-value="project.transitions[id] || DEFAULT" :items="transitionItems" class="w-full" @update:model-value="(v) => setTransition(String(v))" />
      </UFormField>

      <div v-if="canPhoto || id === 'fireworks'" class="flex flex-wrap items-center gap-2">
        <template v-if="canPhoto">
          <template v-if="headerPhoto">
            <img v-if="photoURLs.get(headerPhoto)" :src="photoURLs.get(headerPhoto)" alt="" class="size-10 rounded object-cover ring ring-default" />
            <UButton label="Remove photo" icon="i-lucide-image-off" size="sm" color="neutral" variant="outline" @click="editor.removeSlidePhoto(id, 'headerPhotos')" />
          </template>
          <WrappedEditorFileButton
            v-else
            :label="['intro', 'member'].includes(id) ? 'Photo instead of avatar' : 'Add photo'"
            @files="(files) => editor.addSlidePhoto(id, 'headerPhotos', files[0]!)"
          />
        </template>
        <template v-if="id === 'fireworks'">
          <template v-if="background">
            <img v-if="photoURLs.get(background)" :src="photoURLs.get(background)" alt="" class="size-10 rounded object-cover ring ring-default" />
            <UButton label="Remove background" icon="i-lucide-image-off" size="sm" color="neutral" variant="outline" @click="editor.removeSlidePhoto(id, 'backgrounds')" />
          </template>
          <WrappedEditorFileButton v-else label="Own background" icon="i-lucide-wallpaper" @files="(files) => editor.addSlidePhoto(id, 'backgrounds', files[0]!)" />
        </template>
      </div>

      <div v-if="entry.custom" class="flex gap-2">
        <UButton label="Edit" icon="i-lucide-pencil" size="sm" color="neutral" variant="outline" @click="editor.openDialog(project.custom[id]!.kind, id)" />
        <UButton label="Delete" icon="i-lucide-trash-2" size="sm" color="error" variant="soft" @click="editor.deleteCustom(entry)" />
      </div>
    </div>
  </li>
</template>

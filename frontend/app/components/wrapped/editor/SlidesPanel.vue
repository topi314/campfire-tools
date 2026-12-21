<script setup lang="ts">
// SlidesPanel lists the slides of the video: which are in it, their order and their settings, and adds own ones.
import { useEditor } from "~/wrapped/editor";

const emit = defineEmits<{ people: [] }>();

const editor = useEditor();
const { project, entries, onlyCAInfo, onlyCADisabled } = editor;

const included = computed(() => entries.value.filter((e) => e.enabled).length);
</script>

<template>
  <div class="flex flex-col gap-4">
    <div class="flex items-start justify-between gap-3">
      <p class="text-sm text-muted">Tick what to include, drag or use the arrows to reorder, click a name to preview it.</p>
      <UTooltip text="Back to the default selection and order. Your own slides and photos stay">
        <UButton label="Default slides" icon="i-lucide-list-restart" size="sm" color="neutral" variant="outline" class="shrink-0" @click="editor.resetSlides()" />
      </UTooltip>
    </div>

    <div class="flex flex-col gap-1 rounded-lg bg-elevated/50 p-3">
      <USwitch
        :model-value="project.onlyCA && !onlyCADisabled"
        :disabled="onlyCADisabled"
        label="Only Community Ambassador events"
        @update:model-value="(v) => editor.setOnlyCA(v)"
      />
      <span v-if="onlyCAInfo" class="ps-11 text-xs text-muted" role="status">{{ onlyCAInfo }}</span>
    </div>

    <div class="flex items-center justify-between text-xs text-muted">
      <span>{{ included }} of {{ entries.length }} slides in the video</span>
    </div>

    <ol class="flex flex-col gap-1.5" data-tour="slides">
      <WrappedEditorSlideItem v-for="(entry, i) in entries" :key="entry.id" :entry="entry" :index="i" :count="entries.length" @people="emit('people')" />
    </ol>

    <div class="flex flex-wrap items-center gap-2">
      <span class="text-sm font-medium">Add a slide</span>
      <UButton label="Ranked list" icon="i-lucide-list-ordered" size="sm" color="neutral" variant="outline" @click="editor.openDialog('list')" />
      <UButton label="Text / quotes" icon="i-lucide-quote" size="sm" color="neutral" variant="outline" @click="editor.openDialog('text')" />
      <UButton label="Photos" icon="i-lucide-images" size="sm" color="neutral" variant="outline" @click="editor.openDialog('photo')" />
    </div>
  </div>
</template>

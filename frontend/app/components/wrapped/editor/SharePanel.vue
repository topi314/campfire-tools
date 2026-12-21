<script setup lang="ts">
// SharePanel saves the Wrapped for the club, so everyone can watch it, and keeps the project as a file.
import { useEditor } from "~/wrapped/editor";

const editor = useEditor();
const { data, savedInfo, savedStatus, savedBusy } = editor;

const watchURL = computed(() => `/clubs/${encodeURIComponent(data.value.club.id)}/wrapped?year=${data.value.year}`);
</script>

<template>
  <div class="flex flex-col gap-8">
    <section class="flex flex-col gap-3">
      <h3 class="flex items-center gap-2 font-medium"><UIcon name="i-lucide-share-2" class="size-4 text-primary" /> Save for the club</h3>
      <UAlert
        color="warning"
        variant="subtle"
        icon="i-lucide-triangle-alert"
        description="Please only save a Wrapped for your own club. Every club has just one per year, and everyone with access to the tracker can watch it."
      />
      <p class="text-sm text-muted">{{ savedInfo }}</p>
      <div class="flex flex-wrap gap-2">
        <UButton label="Save for the club" icon="i-lucide-cloud-upload" :loading="savedBusy" @click="editor.saveForClub()" />
        <template v-if="data.saved">
          <UButton label="Watch saved version" icon="i-lucide-play" color="neutral" variant="outline" :to="watchURL" />
          <UButton label="Load saved version" icon="i-lucide-cloud-download" color="neutral" variant="outline" :disabled="savedBusy" @click="editor.loadSaved()" />
          <UButton label="Remove saved version" icon="i-lucide-trash-2" color="error" variant="soft" :disabled="savedBusy" @click="editor.removeSaved()" />
        </template>
      </div>
      <UProgress v-if="savedBusy" size="sm" aria-label="Saving or loading" />
      <p v-if="savedStatus" class="text-sm text-muted" role="status">{{ savedStatus }}</p>
    </section>

    <USeparator />

    <section class="flex flex-col gap-3">
      <h3 class="flex items-center gap-2 font-medium"><UIcon name="i-lucide-file-json" class="size-4 text-primary" /> Project file</h3>
      <p class="text-sm text-muted">
        Until you save it for the club, your draft stays in this browser. You can also keep it as a file, to continue on another device. An own
        music file is never included.
      </p>
      <div class="flex flex-wrap gap-2">
        <UButton label="Export project" icon="i-lucide-file-down" color="neutral" variant="outline" @click="editor.exportProjectFile()" />
        <WrappedEditorFileButton
          label="Import project"
          icon="i-lucide-file-up"
          accept="application/json,.json"
          size="md"
          @files="(files) => editor.importProjectFile(files[0]!)"
        />
      </div>
    </section>
  </div>
</template>

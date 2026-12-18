<script setup lang="ts">
// MusicPanel picks the music of the video: a ready track, an own file or none.
import { useEditor } from "~/wrapped/editor";

const editor = useEditor();
const { project, data, musicStatus } = editor;

const items = computed(() => [
  { value: "none", label: "No music", icon: "i-lucide-volume-x" },
  ...data.value.music.map((track) => ({ value: `track:${track.url}`, label: track.name, icon: "i-lucide-music" })),
  { value: "custom", label: "Your own track…", icon: "i-lucide-upload" },
]);

const value = computed(() => {
  const { music } = project.value;
  if (music.source === "track" && data.value.music.some((t) => t.url === music.track)) {
    return `track:${music.track}`;
  }
  return music.source === "custom" ? "custom" : "none";
});
</script>

<template>
  <div class="flex flex-col gap-4">
    <UFormField label="Track" :help="musicStatus || undefined">
      <USelect :model-value="value" :items="items" class="w-full" data-tour="music" @update:model-value="(v) => editor.setTrack(String(v))" />
    </UFormField>
    <UFormField v-if="value === 'custom'" label="Your track">
      <WrappedEditorFileButton label="Pick an audio file" icon="i-lucide-file-audio" accept="audio/*" @files="(files) => editor.setMusicFile(files[0]!)" />
    </UFormField>
    <UAlert
      color="neutral"
      variant="subtle"
      icon="i-lucide-info"
      description="Your own tracks stay in this browser and are only mixed into the video. Only use music you're allowed to share."
    />
  </div>
</template>

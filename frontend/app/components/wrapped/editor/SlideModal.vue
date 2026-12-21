<script setup lang="ts">
// SlideModal creates and changes an own slide: a ranked list, a text or photos.
import type { SlideDialog } from "~/wrapped/editor";
import { useEditor } from "~/wrapped/editor";
import { MAX_LINES } from "~/wrapped/engine/slides.js";

const editor = useEditor();

// On wide screens the slide is edited in a panel over the sidebar, so the preview next to it stays visible. On small
// screens the sidebar is below the preview, so it's a dialog there.
const wide = useMediaQuery("(min-width: 1024px)");
const [DefineBody, ReuseBody] = createReusableTemplate();
const [DefineFooter, ReuseFooter] = createReusableTemplate();
onKeyStroke("Escape", (event) => {
  if (wide.value && form.value) {
    event.preventDefault();
    close(false);
  }
});
const { dialog, photoURLs } = editor;

// form is the slide while it is changed. It only goes into the project on save.
const form = ref<SlideDialog | null>(null);
const titleError = ref("");
const lineList = useTemplateRef<HTMLOListElement>("lineList");

watch(dialog, (value) => {
  form.value = value ? structuredClone(value) : null;
  titleError.value = "";
});

const open = computed({
  get: () => !!form.value,
  set: (value: boolean) => {
    if (!value) {
      close(false);
    }
  },
});

const title = computed(() => (form.value ? `${form.value.id ? "Edit" : "New"} slide: ${editor.CUSTOM_KINDS[form.value.kind]}` : ""));

function close(saveIt: boolean) {
  const state = form.value;
  if (saveIt && state && state.kind !== "photo" && !state.title.trim()) {
    titleError.value = "Give the slide a title";
    return;
  }
  form.value = null;
  editor.closeDialog(state ? toRaw(state) : null, saveIt);
}

async function focusLine(index: number) {
  await nextTick();
  lineList.value?.querySelectorAll<HTMLInputElement>("input[data-name]")[index]?.focus();
}

function addLine() {
  if (form.value && form.value.lines.length < MAX_LINES) {
    form.value.lines.push({ name: "", detail: "" });
  }
  focusLine((form.value?.lines.length ?? 1) - 1);
}

// Enter goes to the next line instead of saving the slide.
function onLineEnter(index: number) {
  if (!form.value) {
    return;
  }
  if (index < form.value.lines.length - 1) {
    focusLine(index + 1);
  } else {
    addLine();
  }
}

async function addPhotos(files: File[]) {
  if (form.value) {
    const state = form.value;
    const photos = { photos: [...state.photos], added: [...state.added] } as SlideDialog;
    await editor.addDialogPhotos(photos, files);
    if (form.value === state) {
      state.photos = photos.photos;
      state.added = photos.added;
    }
  }
}
</script>

<template>
  <DefineBody>
      <form v-if="form" id="wrapped-slide-form" class="flex flex-col gap-4" @submit.prevent="close(true)">
        <UFormField label="Title" :required="form.kind !== 'photo'" :error="titleError || undefined">
          <UInput v-model="form.title" :maxlength="80" autofocus class="w-full" @update:model-value="titleError = ''" />
        </UFormField>

        <template v-if="form.kind === 'list'">
          <div class="flex flex-col gap-2">
            <div class="grid grid-cols-[1fr_1fr_auto] gap-2 text-xs font-medium text-muted" aria-hidden="true">
              <span>Name</span>
              <span>Detail (optional)</span>
              <span class="w-8" />
            </div>
            <ol ref="lineList" class="flex flex-col gap-2">
              <li v-for="(line, i) in form.lines" :key="i" class="grid grid-cols-[1fr_1fr_auto] gap-2">
                <UInput v-model="line.name" :maxlength="60" placeholder="Solgaleo" aria-label="Name" data-name @keydown.enter.prevent="onLineEnter(i)" />
                <UInput v-model="line.detail" :maxlength="60" placeholder="54 votes" aria-label="Detail" @keydown.enter.prevent="onLineEnter(i)" />
                <UButton icon="i-lucide-x" color="neutral" variant="ghost" aria-label="Remove line" @click="form.lines.splice(i, 1)" />
              </li>
            </ol>
            <UButton v-if="form.lines.length < MAX_LINES" label="Add line" icon="i-lucide-plus" size="sm" color="neutral" variant="outline" class="self-start" @click="addLine" />
          </div>
          <UCheckbox v-model="form.ranks" label="Number the lines (#1, #2, …)" />
        </template>

        <UFormField v-if="form.kind === 'text'" label="Text" hint="Leave an empty line between paragraphs or quotes">
          <UTextarea v-model="form.text" :rows="10" autoresize class="w-full" />
        </UFormField>

        <template v-if="form.kind === 'photo'">
          <UFormField label="Caption">
            <UInput v-model="form.caption" :maxlength="160" class="w-full" />
          </UFormField>
          <div class="flex flex-col gap-2">
            <span class="text-sm font-medium">Photos (up to 4)</span>
            <div class="grid grid-cols-4 gap-2">
              <figure v-for="(photo, i) in form.photos" :key="photo" class="relative">
                <img :src="photoURLs.get(photo) || ''" alt="" class="aspect-square w-full rounded-md bg-elevated object-cover" />
                <UButton
                  icon="i-lucide-x"
                  size="xs"
                  color="neutral"
                  variant="solid"
                  aria-label="Remove photo"
                  class="absolute end-1 top-1 rounded-full"
                  @click="form.photos.splice(i, 1)"
                />
              </figure>
            </div>
            <WrappedEditorFileButton v-if="form.photos.length < 4" label="Add photos" multiple @files="addPhotos" />
          </div>
        </template>
      </form>
  </DefineBody>
  <DefineFooter>
      <div class="flex w-full justify-end gap-2">
        <UButton label="Cancel" color="neutral" variant="outline" @click="close(false)" />
        <UButton label="Save" type="submit" form="wrapped-slide-form" />
      </div>
  </DefineFooter>

  <section v-if="wide && form" role="dialog" :aria-label="title" class="absolute inset-0 z-30 flex flex-col bg-default">
    <header class="flex items-center justify-between gap-2 border-b border-default px-4 py-3">
      <h2 class="font-semibold text-highlighted">{{ title }}</h2>
      <UButton icon="i-lucide-x" color="neutral" variant="ghost" aria-label="Close" @click="close(false)" />
    </header>
    <div class="scroll-list min-h-0 flex-1 p-4">
      <ReuseBody />
    </div>
    <footer class="border-t border-default px-4 py-3">
      <ReuseFooter />
    </footer>
  </section>

  <UModal v-else-if="!wide" v-model:open="open" :title="title" :ui="{ content: 'sm:max-w-xl' }">
    <template #body>
      <ReuseBody />
    </template>
    <template #footer>
      <ReuseFooter />
    </template>
  </UModal>
</template>

<script setup lang="ts">
// Editor makes a club's Wrapped: the settings on one side, the live preview on the other. Drafts stay in this browser
// until they are saved for the club.
import type { TabsItem } from "@nuxt/ui";
import type { WrappedData } from "~/types/wrapped";
import { createEditor, EDITOR } from "~/wrapped/editor";
import { remember, remembered } from "~/wrapped/playback";

const props = defineProps<{ data: WrappedData }>();

// The editor changes the numbers in place, so it gets its own copy.
const editor = createEditor(structuredClone(toRaw(props.data)));
provide(EDITOR, editor);

const { data, savedBusy, exporting } = editor;

const tab = ref("slides");
const tabs: TabsItem[] = [
  { label: "Slides", icon: "i-lucide-layers", value: "slides" },
  { label: "Design", icon: "i-lucide-palette", value: "design" },
  { label: "Music", icon: "i-lucide-music", value: "music" },
  { label: "People", icon: "i-lucide-users", value: "people" },
  { label: "Share", icon: "i-lucide-share-2", value: "share" },
];

// openPeople shows the People tab from its top, where the member of the year is picked.
const peoplePanel = useTemplateRef<HTMLElement>("people-panel");
async function openPeople() {
  tab.value = "people";
  await nextTick();
  peoplePanel.value?.scrollIntoView({ block: "start" });
}

const yearItems = computed(() => (data.value.years ?? [data.value.year]).map((y) => ({ value: y, label: String(y) })));
const backURL = computed(() => `/clubs/${encodeURIComponent(data.value.club.id)}/wrapped?year=${data.value.year}`);

// The tour button stands out until the tour was opened once.
const TOUR_SEEN = "campfire-wrapped-tour-seen";
const touring = ref(false);
const tourSeen = ref(true);
function toggleTour() {
  touring.value = !touring.value;
  tourSeen.value = true;
  remember(TOUR_SEEN, "1");
}

function changeYear(value: unknown) {
  navigateTo({ path: `/wrapped/${encodeURIComponent(data.value.club.id)}`, query: { year: String(value) } });
}

onMounted(() => {
  tourSeen.value = !!remembered(TOUR_SEEN);
  editor.init().catch((e) => {
    console.error(e);
    editor.status.value = `Wrapped failed to load: ${errorMessage(e)}`;
  });
});
onBeforeUnmount(() => editor.dispose());

// Leaving during an export would throw the video away.
onBeforeRouteLeave(() => {
  if (exporting.value) {
    return window.confirm("The video isn't done yet. Leave anyway?");
  }
});
useEventListener(window, "beforeunload", (e: BeforeUnloadEvent) => {
  if (exporting.value) {
    e.preventDefault();
  }
});
</script>

<template>
  <div class="flex min-h-dvh flex-col bg-default lg:h-dvh">
    <header class="sticky top-0 z-30 flex items-center gap-2 border-b border-default bg-default/95 px-3 py-2 backdrop-blur sm:px-4">
      <UTooltip text="Back to the club">
        <UButton :to="backURL" icon="i-lucide-arrow-left" color="neutral" variant="ghost" aria-label="Back to the club" />
      </UTooltip>
      <UAvatar :src="data.club.avatarURL || '/default.png'" :alt="data.club.name" size="sm" class="hidden sm:inline-flex" />
      <div class="flex min-w-0 flex-col leading-tight">
        <span class="truncate text-sm font-semibold">{{ data.club.name }}</span>
        <span class="text-xs text-muted">Wrapped editor</span>
      </div>
      <USelect :model-value="data.year" :items="yearItems" size="sm" class="w-24" aria-label="Year" @update:model-value="changeYear" />
      <div class="ms-auto flex items-center gap-1 sm:gap-2">
        <UButton
          icon="i-lucide-graduation-cap"
          :label="touring ? 'End tour' : 'Tour'"
          :color="tourSeen ? 'neutral' : 'primary'"
          :variant="tourSeen ? 'ghost' : 'soft'"
          class="hidden sm:inline-flex"
          @click="toggleTour"
        />
        <UButton icon="i-lucide-graduation-cap" :color="tourSeen ? 'neutral' : 'primary'" variant="ghost" aria-label="Take the tour" class="sm:hidden" @click="toggleTour" />
        <UColorModeButton />
        <UButton
          icon="i-lucide-cloud-upload"
          label="Save for the club"
          :loading="savedBusy"
          data-tour="save"
          class="hidden sm:inline-flex"
          @click="editor.saveForClub()"
        />
        <UButton icon="i-lucide-cloud-upload" :loading="savedBusy" aria-label="Save for the club" data-tour="save" class="sm:hidden" @click="editor.saveForClub()" />
      </div>
    </header>

    <div class="flex flex-1 flex-col lg:min-h-0 lg:flex-row">
      <aside class="relative order-2 flex flex-col border-default lg:order-1 lg:w-[28rem] lg:shrink-0 lg:border-e xl:w-[32rem]">
        <UTabs
          v-model="tab"
          :items="tabs"
          :content="false"
          variant="link"
          class="sticky top-[53px] z-20 bg-default lg:static"
          :ui="{ list: 'px-2 overflow-x-auto overflow-y-hidden', trigger: 'grow sm:grow-0 lg:grow', label: 'hidden sm:inline lg:hidden xl:inline' }"
        />
        <div class="scroll-list flex-1 p-4 lg:min-h-0">
          <WrappedEditorSlidesPanel v-show="tab === 'slides'" @people="openPeople" />
          <WrappedEditorDesignPanel v-show="tab === 'design'" />
          <WrappedEditorMusicPanel v-show="tab === 'music'" />
          <div v-show="tab === 'people'" ref="people-panel" class="scroll-mt-32 lg:scroll-mt-4">
            <WrappedEditorPeoplePanel />
          </div>
          <WrappedEditorSharePanel v-show="tab === 'share'" />
        </div>
        <WrappedEditorSlideModal />
      </aside>

      <main class="order-1 bg-muted/40 p-3 sm:p-4 lg:order-2 lg:min-h-0 lg:flex-1">
        <WrappedEditorStage />
      </main>
    </div>

    <WrappedEditorTour v-model:open="touring" @tab="tab = $event" />
  </div>
</template>

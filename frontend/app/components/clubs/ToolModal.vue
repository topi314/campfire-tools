<script setup lang="ts">
// ToolModal runs a raffle, a checklist or an export with events of the club. Which one is open is in the URL
// (?tool=raffle&event=…), so other pages can link straight to a raffle or an export of an event.
export type ClubTool = "raffle" | "checklist" | "export";

const props = defineProps<{ clubId: string }>();

const route = useRoute();
const router = useRouter();

const tools: Record<ClubTool, { title: string; description: string; links: { label: string; icon: string; to: string }[] }> = {
  raffle: {
    title: "New raffle",
    description: "Pick events of the club and draw winners from the people who went.",
    links: [
      { label: "All raffles", icon: "i-lucide-ticket", to: "/raffles" },
      { label: "Blocked members", icon: "i-lucide-user-x", to: "/raffles/blocked" },
    ],
  },
  checklist: {
    title: "New checklist",
    description: "Tick off who got their reward, together with your co-hosts.",
    links: [{ label: "All checklists", icon: "i-lucide-list-checks", to: "/checklists" }],
  },
  export: {
    title: "Check-in export",
    description: "Download who accepted and checked in to events of the club as CSV.",
    links: [],
  },
};

const tool = computed(() => {
  const value = route.query.tool;
  return typeof value === "string" && value in tools ? (value as ClubTool) : null;
});
const prefill = computed(() => (typeof route.query.event === "string" ? route.query.event : undefined));

const open = computed({
  get: () => tool.value !== null,
  set: (value: boolean) => {
    if (value) return;
    const { tool: _tool, event: _event, ...query } = route.query;
    router.replace({ query });
  },
});
</script>

<template>
  <UModal
    v-model:open="open"
    :title="tool ? tools[tool].title : ''"
    :description="tool ? tools[tool].description : ''"
    scrollable
    :ui="{ content: 'sm:max-w-3xl', footer: 'justify-start' }"
  >
    <template #body>
      <ToolsRaffleForm v-if="tool === 'raffle'" :key="`raffle-${props.clubId}`" :club-id="props.clubId" :event="prefill" />
      <ToolsChecklistForm v-else-if="tool === 'checklist'" :key="`checklist-${props.clubId}`" :club-id="props.clubId" />
      <ToolsExportForm v-else-if="tool === 'export'" :key="`export-${props.clubId}`" :club-id="props.clubId" :event="prefill" />
    </template>
    <template v-if="tool && tools[tool].links.length" #footer>
      <UButton v-for="link in tools[tool].links" :key="link.to" :to="link.to" :label="link.label" :icon="link.icon" color="neutral" variant="ghost" size="sm" />
    </template>
  </UModal>
</template>

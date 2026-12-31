<script setup lang="ts">
import type { DropdownMenuItem, TableColumn } from "@nuxt/ui";
import type { Column, SortingState } from "@tanstack/vue-table";
import type { Reward, RewardCode, RewardCodeFilter, RewardDetail } from "~/types/rewards";
import { RewardsCodeModal } from "#components";

definePageMeta({ auth: true });

const route = useRoute();
const router = useRouter();
const id = computed(() => route.params.id as string);
const toast = useToast();
const confirm = useConfirm();
const overlay = useOverlay();
const codeModal = overlay.create(RewardsCodeModal);
const { copy } = useClipboard();

const filters: { label: string; value: RewardCodeFilter; icon: string }[] = [
  { label: "All", value: "all", icon: "i-lucide-list" },
  { label: "Left", value: "unredeemed", icon: "i-lucide-circle-dashed" },
  { label: "Handed out", value: "redeemed", icon: "i-lucide-circle-check" },
];

// The filter is kept in the URL, so a reload or going back keeps it.
const filter = computed<RewardCodeFilter>({
  get: () => (filters.some((f) => f.value === route.query.filter) ? (route.query.filter as RewardCodeFilter) : "all"),
  set: (value) => router.replace({ query: { ...route.query, filter: value === "all" ? undefined : value } }),
});

const { data, status, refresh } = await useAsyncData(
  `reward-${id.value}`,
  async () => {
    try {
      return await api<RewardDetail>(`/rewards/${id.value}`, { query: { filter: filter.value } });
    } catch (error) {
      const code = errorStatus(error);
      throw createError({ statusCode: code || 500, statusMessage: code === 404 ? "Reward not found" : errorMessage(error), fatal: true });
    }
  },
  { watch: [filter] },
);

const reward = computed<Reward>(() => data.value!.reward);
const codes = computed<RewardCode[]>(() => data.value?.codes ?? []);
const left = computed(() => reward.value.totalCodes - reward.value.redeemedCodes);
useHead({ title: () => reward.value.name });

const sorting = ref<SortingState>([]);

const UButton = resolveComponent("UButton");

function sortHeader(label: string) {
  return ({ column }: { column: Column<RewardCode> }) => {
    const sorted = column.getIsSorted();
    return h(UButton, {
      label,
      color: "neutral",
      variant: "ghost",
      size: "sm",
      class: "-mx-2.5",
      trailingIcon: sorted === "asc" ? "i-lucide-arrow-up" : sorted === "desc" ? "i-lucide-arrow-down" : "i-lucide-arrow-up-down",
      onClick: () => column.toggleSorting(sorted === "asc"),
    });
  };
}

const columns: TableColumn<RewardCode>[] = [
  { accessorKey: "code", header: sortHeader("Code") },
  { accessorKey: "visitedCount", header: sortHeader("Link visits"), meta: { class: { td: "tabular" } } },
  { accessorKey: "redeemedAt", header: sortHeader("Handed out"), sortUndefined: "last" },
  { accessorKey: "importedAt", header: sortHeader("Added") },
  { id: "actions", header: "", meta: { class: { td: "text-right", th: "w-px" } } },
];

const busy = ref<number | null>(null);

async function setRedeemed(code: RewardCode, redeemed: boolean) {
  busy.value = code.id;
  try {
    await api<RewardCode>(`/rewards/${id.value}/codes/${code.id}/${redeemed ? "mark-used" : "mark-unused"}`, { method: "POST" });
    toast.add({ title: redeemed ? "Marked as handed out" : "Marked as not handed out", icon: "i-lucide-check", color: "success" });
    await refresh();
  } catch (error) {
    toast.add({ title: "Could not update the code", description: errorMessage(error), color: "error" });
  } finally {
    busy.value = null;
  }
}

async function removeCode(code: RewardCode) {
  const ok = await confirm({
    title: "Delete this code?",
    description: `${code.code} and its reward link are deleted. Someone who already has the link can't open the code anymore. This can't be undone.`,
    confirmLabel: "Delete code",
    danger: true,
  });
  if (!ok) return;
  busy.value = code.id;
  try {
    await api(`/rewards/${id.value}/codes/${code.id}`, { method: "DELETE" });
    toast.add({ title: "Code deleted", icon: "i-lucide-trash-2", color: "success" });
    await refresh();
  } catch (error) {
    toast.add({ title: "Could not delete the code", description: errorMessage(error), color: "error" });
  } finally {
    busy.value = null;
  }
}

async function copyText(text: string, what: string) {
  await copy(text);
  toast.add({ title: `${what} copied`, icon: "i-lucide-copy", color: "success", duration: 1500 });
}

function actions(code: RewardCode): DropdownMenuItem[][] {
  return [
    [
      { label: "Show QR code", icon: "i-lucide-qr-code", onSelect: () => codeModal.open({ code }) },
      { label: "Copy code", icon: "i-lucide-copy", onSelect: () => copyText(code.code, "Code") },
      { label: "Copy reward link", icon: "i-lucide-link", onSelect: () => copyText(code.rewardUrl, "Reward link") },
      { label: "Open in the web store", icon: "i-lucide-external-link", to: code.storeUrl, target: "_blank" },
    ],
    [
      code.redeemedAt
        ? { label: "Mark as not handed out", icon: "i-lucide-undo-2", onSelect: () => setRedeemed(code, false) }
        : { label: "Mark as handed out", icon: "i-lucide-circle-check", onSelect: () => setRedeemed(code, true) },
    ],
    [{ label: "Delete code", icon: "i-lucide-trash-2", color: "error", onSelect: () => removeCode(code) }],
  ];
}

const emptyText = computed(() => {
  if (filter.value === "redeemed") return "No code is handed out yet.";
  if (filter.value === "unredeemed") return "Every code is handed out.";
  return "This reward has no codes yet.";
});
</script>

<template>
  <AppPage :title="reward.name" icon="i-lucide-gift">
    <template #leading>
      <UButton to="/rewards" icon="i-lucide-arrow-left" color="neutral" variant="ghost" aria-label="Back to rewards" />
    </template>
    <template #actions>
      <UButton :to="`/rewards/${id}/edit`" icon="i-lucide-pencil" label="Edit" color="neutral" variant="outline" class="hidden sm:inline-flex" />
      <UButton :to="`/rewards/${id}/edit`" icon="i-lucide-pencil" color="neutral" variant="outline" aria-label="Edit" class="sm:hidden" />
      <UButton
        :to="`/rewards/sessions/new?reward=${id}`"
        icon="i-lucide-radio"
        label="Start session"
        color="neutral"
        variant="outline"
        :disabled="left <= 0"
        class="hidden sm:inline-flex"
      />
      <UButton :to="`/rewards/sessions/new?reward=${id}`" icon="i-lucide-radio" color="neutral" variant="outline" aria-label="Start session" :disabled="left <= 0" class="sm:hidden" />
      <UButton :to="`/rewards/${id}/hand-out`" icon="i-lucide-qr-code" label="Hand out" :disabled="left <= 0" />
    </template>

    <div class="flex flex-col gap-4">
      <div v-if="reward.archived || reward.description" class="flex flex-col gap-3">
        <UAlert
          v-if="reward.archived"
          color="neutral"
          variant="subtle"
          icon="i-lucide-archive"
          title="This reward is archived"
          description="It's hidden from your list of rewards. Its codes and reward links still work."
        />
        <p v-if="reward.description" class="text-sm text-muted whitespace-pre-line max-w-3xl">{{ reward.description }}</p>
      </div>

      <div class="grid grid-cols-3 gap-3 sm:gap-4">
        <StatTile label="Codes" :value="reward.totalCodes" icon="i-lucide-ticket" />
        <StatTile label="Handed out" :value="reward.redeemedCodes" icon="i-lucide-circle-check" />
        <StatTile label="Left" :value="left" icon="i-lucide-circle-dashed" />
      </div>
      <UProgress :model-value="reward.redeemedCodes" :max="Math.max(reward.totalCodes, 1)" size="sm" :color="left <= 0 && reward.totalCodes > 0 ? 'success' : 'primary'" />
    </div>

    <UCard :ui="{ body: 'p-0 sm:p-0' }">
      <template #header>
        <div class="flex flex-wrap items-center justify-between gap-3">
          <h2 class="font-semibold">Codes</h2>
          <UTabs v-model="filter" :items="filters" :content="false" size="sm" class="w-full sm:w-auto" />
        </div>
      </template>

      <UTable
        v-model:sorting="sorting"
        :data="codes"
        :columns="columns"
        :loading="status === 'pending'"
        :empty="emptyText"
        sticky
        class="max-h-[70vh]"
      >
        <template #code-cell="{ row }">
          <span class="font-mono font-medium">{{ row.original.code }}</span>
        </template>

        <template #redeemedAt-cell="{ row }">
          <div v-if="row.original.redeemedAt" class="flex items-center gap-2">
            <UAvatar
              v-if="row.original.redeemedBy"
              :src="row.original.redeemedBy.avatarUrl || '/default_avatar.png'"
              :alt="row.original.redeemedBy.displayName"
              size="2xs"
            />
            <div class="flex flex-col leading-tight">
              <LocalTime :value="row.original.redeemedAt" format="relative" class="text-sm" />
              <span v-if="row.original.redeemedBy" class="text-xs text-muted">{{ row.original.redeemedBy.displayName }}</span>
            </div>
          </div>
          <span v-else class="text-sm text-dimmed">Not yet</span>
        </template>

        <template #importedAt-cell="{ row }">
          <div class="flex items-center gap-2">
            <UAvatar :src="row.original.importedBy.avatarUrl || '/default_avatar.png'" :alt="row.original.importedBy.displayName" size="2xs" />
            <div class="flex flex-col leading-tight">
              <LocalTime :value="row.original.importedAt" format="date" class="text-sm" />
              <span class="text-xs text-muted">{{ row.original.importedBy.displayName }}</span>
            </div>
          </div>
        </template>

        <template #actions-cell="{ row }">
          <UDropdownMenu :items="actions(row.original)" :content="{ align: 'end' }">
            <UButton icon="i-lucide-ellipsis-vertical" color="neutral" variant="ghost" size="sm" :loading="busy === row.original.id" aria-label="Actions" />
          </UDropdownMenu>
        </template>
      </UTable>
    </UCard>
  </AppPage>
</template>

<script setup lang="ts">
import type { TableColumn } from "@nuxt/ui";
import { getPaginationRowModel } from "@tanstack/vue-table";
import type { ClubImportJob, ClubImportStatus } from "~/types/clubs";

definePageMeta({ auth: true });
useHead({ title: "Import club" });

const route = useRoute();
const toast = useToast();
const { admin } = useAuth();

const club = ref(typeof route.query.club === "string" ? route.query.club : "");
const importing = ref(false);
const failure = ref("");

const { data: jobs, pending, error, refresh } = await useAsyncData("club-imports", () => api<ClubImportJob[]>("/club-imports"), { default: () => [] });

// Jobs run in the background, so the list updates while one is waiting.
const running = computed(() => jobs.value.some((job) => job.status === "pending"));
usePolling(() => {
  if (running.value) refresh();
}, 5000);

async function submit() {
  importing.value = true;
  failure.value = "";
  try {
    const job = await api<ClubImportJob>("/club-imports", { method: "POST", body: { club: club.value } });
    toast.add({
      title: `Importing ${job.club.name}`,
      description: "Its events and members are imported in the background. This can take a while.",
      icon: "i-lucide-check",
      color: "success",
    });
    club.value = "";
    await refresh();
  } catch (err) {
    failure.value = errorMessage(err);
  } finally {
    importing.value = false;
  }
}

const retrying = ref<number | null>(null);

async function retry(job: ClubImportJob) {
  retrying.value = job.id;
  try {
    await api(`/club-imports/${job.id}/retry`, { method: "POST" });
    toast.add({ title: `Importing ${job.club.name} again`, icon: "i-lucide-check", color: "success" });
  } catch (err) {
    toast.add({ title: "Could not retry the import", description: errorMessage(err), icon: "i-lucide-circle-alert", color: "error" });
  } finally {
    retrying.value = null;
  }
  await refresh();
}

const statusBadge: Record<ClubImportStatus, { label: string; color: "warning" | "success" | "error"; icon: string }> = {
  pending: { label: "Pending", color: "warning", icon: "i-lucide-loader" },
  completed: { label: "Done", color: "success", icon: "i-lucide-check" },
  failed: { label: "Failed", color: "error", icon: "i-lucide-x" },
};

const { page, search, sorting } = useListState();
const filtered = computed(() => {
  const q = search.value.trim().toLowerCase();
  if (!q) return jobs.value;
  return jobs.value.filter((job) => job.club.name.toLowerCase().includes(q) || job.club.id === q || statusBadge[job.status]?.label.toLowerCase() === q);
});
const pagination = useTablePages(page, () => filtered.value.length);
const columns = computed<TableColumn<ClubImportJob>[]>(() => [
  { accessorKey: "id", header: clubsSortHeader("#", { numeric: true }), meta: { class: { td: "text-muted tabular" } } },
  { id: "club", accessorFn: (row) => row.club.name.toLowerCase(), header: clubsSortHeader("Club") },
  { accessorKey: "status", header: clubsSortHeader("Status") },
  { accessorKey: "createdAt", header: clubsSortHeader("Started", { numeric: true }), meta: { class: { th: "hidden sm:table-cell", td: "hidden sm:table-cell whitespace-nowrap" } } },
  { accessorKey: "completedAt", header: clubsSortHeader("Finished", { numeric: true }), meta: { class: { th: "hidden md:table-cell", td: "hidden md:table-cell whitespace-nowrap" } } },
  { accessorKey: "lastTriedAt", header: clubsSortHeader("Last try", { numeric: true }), meta: { class: { th: "hidden lg:table-cell", td: "hidden lg:table-cell whitespace-nowrap" } } },
  ...(admin.value ? [{ accessorKey: "error", header: "Error", meta: { class: { td: "max-w-80 text-xs text-error whitespace-normal break-words" } } } as TableColumn<ClubImportJob>] : []),
]);
</script>

<template>
  <AppPage title="Import club" icon="i-lucide-tent">
    <template #leading>
      <UButton to="/clubs" icon="i-lucide-arrow-left" color="neutral" variant="ghost" aria-label="Back to clubs" />
    </template>

    <UCard class="mx-auto w-full max-w-3xl">
      <template #header>
        <h2 class="font-semibold">Campfire club</h2>
        <p class="text-sm text-muted">
          Paste the invite of a club (“Join Campfire! https://campfire.onelink.me/…”) or its ID. All its events and members are imported in the
          background.
        </p>
      </template>
      <form class="flex flex-col gap-4" @submit.prevent="submit">
        <UFormField label="Club invite or ID" :error="failure || undefined">
          <UTextarea v-model="club" :rows="3" autoresize placeholder="Join Campfire! https://campfire.onelink.me/…" class="w-full" required />
        </UFormField>
        <div class="flex justify-end">
          <UButton type="submit" label="Import club" icon="i-lucide-download" :loading="importing" :disabled="!club.trim()" />
        </div>
      </form>
    </UCard>

    <UCard :ui="{ body: 'p-0 sm:p-0' }">
      <template #header>
        <div class="flex flex-wrap items-center gap-2">
          <div class="min-w-0 flex-1">
            <h2 class="font-semibold">Import jobs <span class="text-muted font-normal tabular">({{ filtered.length.toLocaleString() }})</span></h2>
            <p class="text-sm text-muted">Clubs that were imported, newest first.</p>
          </div>
          <UInput v-model="search" icon="i-lucide-search" placeholder="Search club or status…" size="sm" class="order-last w-full sm:order-none sm:w-64" />
          <UButton icon="i-lucide-refresh-cw" color="neutral" variant="ghost" aria-label="Reload" :loading="pending" @click="refresh()" />
        </div>
      </template>
      <UAlert v-if="error" color="error" variant="subtle" icon="i-lucide-circle-alert" title="Could not load the import jobs" :description="errorMessage(error)" class="m-4" />
      <UTable
        v-else
        :key="page"
        v-model:sorting="sorting"
        v-model:pagination="pagination"
        :pagination-options="{ getPaginationRowModel: getPaginationRowModel(), autoResetPageIndex: false }"
        :data="filtered"
        :columns="columns"
        :loading="pending && !jobs.length"
        sticky
        class="max-h-[60vh]"
        :ui="{ td: 'py-2' }"
      >
        <template #club-cell="{ row }">
          <NuxtLink :to="`/clubs/${row.original.club.id}`" class="group flex min-w-0 items-center gap-2">
            <UAvatar :src="row.original.club.avatarUrl || '/default.png'" :alt="row.original.club.name" size="xs" />
            <span class="truncate font-medium text-highlighted group-hover:text-primary">{{ row.original.club.name }}</span>
          </NuxtLink>
        </template>
        <template #status-cell="{ row }">
          <div class="flex items-center gap-2">
            <UBadge
              :label="statusBadge[row.original.status]?.label ?? row.original.status"
              :color="statusBadge[row.original.status]?.color ?? 'neutral'"
              :icon="statusBadge[row.original.status]?.icon"
              :ui="{ leadingIcon: row.original.status === 'pending' ? 'animate-spin' : '' }"
              variant="subtle"
              size="sm"
            />
            <UButton
              v-if="row.original.status === 'failed'"
              label="Retry"
              icon="i-lucide-rotate-cw"
              color="neutral"
              variant="outline"
              size="xs"
              :aria-label="`Retry the import of ${row.original.club.name}`"
              :loading="retrying === row.original.id"
              :disabled="retrying !== null"
              @click="retry(row.original)"
            />
          </div>
        </template>
        <template #createdAt-cell="{ row }"><LocalTime :value="row.original.createdAt" format="relative" /></template>
        <template #completedAt-cell="{ row }"><LocalTime :value="row.original.completedAt" format="relative" /></template>
        <template #lastTriedAt-cell="{ row }"><LocalTime :value="row.original.lastTriedAt" format="relative" /></template>
        <template #empty>
          <UEmpty icon="i-lucide-inbox" :title="search ? 'No imports match your search' : 'No imports yet'" variant="naked" />
        </template>
      </UTable>
      <ListPager v-model:page="page" :total="filtered.length" />
    </UCard>
  </AppPage>
</template>

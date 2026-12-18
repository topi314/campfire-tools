<script setup lang="ts">
import type { TableColumn } from "@nuxt/ui";
import type { Column, SortingState } from "@tanstack/vue-table";
import type { WhitelistedUser } from "~/types/admin";

// AdminWhitelist lists the Discord users who can log in without being on one of the configured Discord servers.
defineProps<{ users: WhitelistedUser[] }>();
const emit = defineEmits<{ changed: [] }>();

const toast = useToast();
const confirm = useConfirm();

const form = reactive({ userId: "", note: "" });
const adding = ref(false);
const busy = ref<string | null>(null);

const validId = computed(() => /^\d+$/.test(form.userId.trim()));

async function add() {
  adding.value = true;
  try {
    await api("/admin/whitelist", { method: "POST", body: form });
    toast.add({ title: `Whitelisted ${form.userId.trim()}`, icon: "i-lucide-check", color: "success" });
    form.userId = "";
    form.note = "";
    emit("changed");
  } catch (error) {
    toast.add({ title: "Could not add the user", description: errorMessage(error), color: "error" });
  } finally {
    adding.value = false;
  }
}

function name(user: WhitelistedUser): string {
  return user.username ? user.displayName || user.username : user.id;
}

async function remove(user: WhitelistedUser) {
  const ok = await confirm({
    title: `Remove ${name(user)} from the whitelist?`,
    description: "They can't log in anymore, unless they are on one of the configured Discord servers.",
    confirmLabel: "Remove",
    danger: true,
  });
  if (!ok) return;
  busy.value = user.id;
  try {
    await api(`/admin/whitelist/${encodeURIComponent(user.id)}`, { method: "DELETE" });
    toast.add({ title: `Removed ${name(user)} from the whitelist`, icon: "i-lucide-check", color: "success" });
    emit("changed");
  } catch (error) {
    toast.add({ title: "Could not remove the user", description: errorMessage(error), color: "error" });
  } finally {
    busy.value = null;
  }
}

const sorting = ref<SortingState>([]);
const UButton = resolveComponent("UButton");

function sortHeader(label: string) {
  return ({ column }: { column: Column<WhitelistedUser> }) => {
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

const columns: TableColumn<WhitelistedUser>[] = [
  { id: "user", accessorFn: (u) => name(u).toLowerCase(), header: sortHeader("User") },
  { accessorKey: "id", header: "Discord ID" },
  { accessorKey: "note", header: "Note" },
  { accessorKey: "addedAt", header: sortHeader("Added") },
  { id: "actions", header: "", meta: { class: { td: "text-right" } } },
];
</script>

<template>
  <div class="flex flex-col gap-4">
    <p class="text-sm text-muted">Whitelisted Discord users can log in without being a member of one of the configured Discord servers.</p>

    <UCard>
      <form class="grid gap-3 sm:grid-cols-[1fr_1fr_auto] sm:items-start" @submit.prevent="add">
        <UFormField label="Discord user ID" :error="form.userId.trim() && !validId ? 'Only digits' : undefined">
          <UInput v-model="form.userId" placeholder="123456789012345678" inputmode="numeric" class="w-full" :ui="{ base: 'font-mono' }" required />
        </UFormField>
        <UFormField label="Note" hint="Optional">
          <UInput v-model="form.note" placeholder="Who is this?" class="w-full" />
        </UFormField>
        <UButton type="submit" label="Add" icon="i-lucide-user-plus" :loading="adding" :disabled="!validId" class="sm:mt-6" />
      </form>
    </UCard>

    <UCard :ui="{ body: 'p-0 sm:p-0' }">
      <UTable v-model:sorting="sorting" :data="users" :columns="columns" empty="No whitelisted users yet.">
        <template #user-cell="{ row }">
          <div class="flex items-center gap-3">
            <UAvatar :src="row.original.avatarUrl || '/default_avatar.png'" :alt="name(row.original)" size="sm" />
            <div v-if="row.original.username" class="flex flex-col leading-tight min-w-0">
              <span class="font-medium truncate">{{ row.original.displayName || row.original.username }}</span>
              <span class="text-xs text-muted truncate">@{{ row.original.username }}</span>
            </div>
            <span v-else class="text-muted italic">Not logged in yet</span>
          </div>
        </template>
        <template #id-cell="{ row }">
          <div class="flex items-center gap-1">
            <code class="font-mono text-sm">{{ row.original.id }}</code>
            <CopyButton :value="row.original.id" size="xs" />
          </div>
        </template>
        <template #note-cell="{ row }">
          <span class="text-sm">{{ row.original.note || "—" }}</span>
        </template>
        <template #addedAt-cell="{ row }">
          <div class="flex flex-col leading-tight">
            <LocalTime :value="row.original.addedAt" format="relative" class="text-sm" />
            <span v-if="row.original.addedByName" class="text-xs text-muted">by {{ row.original.addedByName }}</span>
          </div>
        </template>
        <template #actions-cell="{ row }">
          <UButton
            icon="i-lucide-user-minus"
            label="Remove"
            color="error"
            variant="soft"
            size="sm"
            :loading="busy === row.original.id"
            @click="remove(row.original)"
          />
        </template>
      </UTable>
    </UCard>
  </div>
</template>

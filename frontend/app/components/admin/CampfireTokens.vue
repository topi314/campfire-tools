<script setup lang="ts">
import type { TableColumn } from "@nuxt/ui";
import type { CampfireToken } from "~/types/admin";

// AdminCampfireTokens lists the Campfire logins the backend uses to talk to Campfire, and adds new ones.
defineProps<{ tokens: CampfireToken[] }>();
const emit = defineEmits<{ changed: [] }>();

const toast = useToast();

const token = ref("");
const adding = ref(false);

async function add() {
  adding.value = true;
  try {
    await api("/admin/campfire-tokens", { method: "POST", body: { token: token.value } });
    toast.add({ title: "Token added", icon: "i-lucide-check", color: "success" });
    token.value = "";
    emit("changed");
  } catch (error) {
    toast.add({ title: "Could not add the token", description: errorMessage(error), color: "error" });
  } finally {
    adding.value = false;
  }
}

const now = useNow({ interval: 60_000 });
const expired = (t: CampfireToken) => new Date(t.expiresAt).getTime() <= now.value.getTime();

const columns: TableColumn<CampfireToken>[] = [
  { accessorKey: "id", header: "ID", meta: { class: { td: "tabular text-muted" } } },
  { accessorKey: "email", header: "Email" },
  { accessorKey: "expiresAt", header: "Expires" },
  { accessorKey: "token", header: "Token" },
];
</script>

<template>
  <div class="flex flex-col gap-4">
    <p class="text-sm text-muted">The backend uses these Campfire logins to load clubs and events. It takes the next one that hasn't expired yet.</p>

    <UCard>
      <form class="flex flex-col gap-3" @submit.prevent="add">
        <UFormField label="New token" help="The JWT of a Campfire login. Its email and expiry are read from the token.">
          <UTextarea v-model="token" :rows="2" autoresize placeholder="ey…" class="w-full" :ui="{ base: 'font-mono text-xs break-all' }" />
        </UFormField>
        <div class="flex justify-end">
          <UButton type="submit" label="Add token" icon="i-lucide-plus" :loading="adding" :disabled="!token.trim()" />
        </div>
      </form>
    </UCard>

    <UCard :ui="{ body: 'p-0 sm:p-0' }">
      <UTable :data="tokens" :columns="columns" empty="No tokens yet.">
        <template #email-cell="{ row }">
          <span class="font-medium">{{ row.original.email || "—" }}</span>
        </template>
        <template #expiresAt-cell="{ row }">
          <div class="flex items-center gap-2 whitespace-nowrap">
            <LocalTime :value="row.original.expiresAt" format="relative" />
            <UBadge v-if="expired(row.original)" label="Expired" color="neutral" variant="subtle" size="sm" />
          </div>
        </template>
        <template #token-cell="{ row }">
          <div class="flex items-center gap-1">
            <code class="font-mono text-xs text-muted truncate max-w-48 sm:max-w-xs">{{ row.original.token }}</code>
            <CopyButton :value="row.original.token" size="xs" />
          </div>
        </template>
      </UTable>
    </UCard>
  </div>
</template>

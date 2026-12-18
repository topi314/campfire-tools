<script setup lang="ts">
import type { TableColumn } from "@nuxt/ui";
import type { Column, ExpandedState, SortingState } from "@tanstack/vue-table";
import type { APIToken, NewAPIToken } from "~/types/admin";

// AdminApiTokens manages the tokens of the public API: create, regenerate, revoke, and see how much each is used.
const props = defineProps<{ tokens: APIToken[]; requireToken: boolean }>();
const emit = defineEmits<{ changed: [] }>();

const toast = useToast();
const confirm = useConfirm();

const showRevoked = ref(false);
const revokedCount = computed(() => props.tokens.filter((t) => t.revokedAt).length);
const shown = computed(() => (showRevoked.value ? props.tokens : props.tokens.filter((t) => !t.revokedAt)));

const comment = ref("");
const creating = ref(false);
const busy = ref<number | null>(null);

// newToken is shown once, right after it was created or regenerated. It can't be loaded again.
const newToken = ref<{ token: string; comment: string } | null>(null);

async function create() {
  creating.value = true;
  try {
    const res = await api<NewAPIToken>("/admin/api-tokens", { method: "POST", body: { comment: comment.value } });
    newToken.value = { token: res.token, comment: comment.value.trim() };
    comment.value = "";
    emit("changed");
  } catch (error) {
    toast.add({ title: "Could not create the token", description: errorMessage(error), color: "error" });
  } finally {
    creating.value = false;
  }
}

async function regenerate(token: APIToken) {
  const ok = await confirm({
    title: `Regenerate the token for ${token.comment}?`,
    description: "The old token stops working right away. Its usage counts stay.",
    confirmLabel: "Regenerate",
    danger: true,
  });
  if (!ok) return;
  busy.value = token.id;
  try {
    const res = await api<NewAPIToken>(`/admin/api-tokens/${token.id}/regenerate`, { method: "POST" });
    newToken.value = { token: res.token, comment: token.comment };
    emit("changed");
  } catch (error) {
    toast.add({ title: "Could not regenerate the token", description: errorMessage(error), color: "error" });
  } finally {
    busy.value = null;
  }
}

async function revoke(token: APIToken) {
  const ok = await confirm({
    title: `Revoke the token for ${token.comment}?`,
    description: "Requests with this token fail right away. This can't be undone.",
    confirmLabel: "Revoke",
    danger: true,
  });
  if (!ok) return;
  busy.value = token.id;
  try {
    await api(`/admin/api-tokens/${token.id}/revoke`, { method: "POST" });
    toast.add({ title: "Token revoked", icon: "i-lucide-check", color: "success" });
    emit("changed");
  } catch (error) {
    toast.add({ title: "Could not revoke the token", description: errorMessage(error), color: "error" });
  } finally {
    busy.value = null;
  }
}

const sorting = ref<SortingState>([]);
const expanded = ref<ExpandedState>({});

const UButton = resolveComponent("UButton");

function sortHeader(label: string) {
  return ({ column }: { column: Column<APIToken> }) => {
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

const columns: TableColumn<APIToken>[] = [
  { id: "expand", header: "", meta: { class: { th: "w-px" } } },
  { accessorKey: "comment", header: sortHeader("Comment") },
  { accessorKey: "prefix", header: "Token" },
  { accessorKey: "createdAt", header: sortHeader("Created") },
  { accessorKey: "requests", header: sortHeader("Requests"), meta: { class: { td: "tabular" } } },
  { accessorKey: "lastUsedAt", header: sortHeader("Last used") },
  { id: "actions", header: "", meta: { class: { td: "text-right" } } },
];
</script>

<template>
  <div class="flex flex-col gap-4">
    <UAlert
      :color="requireToken ? 'neutral' : 'warning'"
      variant="subtle"
      :icon="requireToken ? 'i-lucide-lock' : 'i-lucide-lock-open'"
      :title="requireToken ? 'The API requires a token' : 'The API still works without a token'"
    >
      <template #description>
        Tokens are for the <NuxtLink to="/api-docs" class="underline underline-offset-2">public API</NuxtLink>.
        <template v-if="requireToken">Requests without a token are rejected.</template>
        <template v-else>Requests without a token are allowed until <code class="font-mono">api.require_token</code> is turned on in the config.</template>
      </template>
    </UAlert>

    <UAlert
      v-if="newToken"
      color="success"
      variant="subtle"
      icon="i-lucide-key-round"
      :title="`New token for ${newToken.comment}`"
      close
      @update:open="newToken = null"
    >
      <template #description>
        <p>Copy it now. It won't be shown again.</p>
        <div class="mt-2 flex items-center gap-2">
          <code class="flex-1 min-w-0 break-all rounded-md bg-default px-2 py-1.5 font-mono text-sm text-default ring-1 ring-default">{{ newToken.token }}</code>
          <CopyButton :value="newToken.token" label="Copy" />
        </div>
      </template>
    </UAlert>

    <UCard>
      <form class="flex flex-col sm:flex-row gap-3 sm:items-end" @submit.prevent="create">
        <UFormField label="New token" help="Who gets this token and what for? You'll see it in the list later." class="flex-1">
          <UInput v-model="comment" placeholder="Club website of Example Club" class="w-full" required />
        </UFormField>
        <UButton type="submit" label="Create token" icon="i-lucide-plus" :loading="creating" :disabled="!comment.trim()" class="sm:mb-6" />
      </form>
    </UCard>

    <UCard :ui="{ body: 'p-0 sm:p-0' }">
      <template #header>
        <div class="flex flex-wrap items-center justify-between gap-3">
          <h2 class="font-semibold">Tokens</h2>
          <USwitch v-if="revokedCount" v-model="showRevoked" :label="`Show revoked (${revokedCount})`" size="sm" />
        </div>
      </template>

      <UTable v-model:sorting="sorting" v-model:expanded="expanded" :data="shown" :columns="columns" empty="No API tokens yet.">
        <template #expand-cell="{ row }">
          <UButton
            v-if="row.original.usage.length"
            :icon="row.getIsExpanded() ? 'i-lucide-chevron-down' : 'i-lucide-chevron-right'"
            color="neutral"
            variant="ghost"
            size="xs"
            :aria-label="row.getIsExpanded() ? 'Hide usage by endpoint' : 'Show usage by endpoint'"
            @click="row.toggleExpanded()"
          />
        </template>
        <template #comment-cell="{ row }">
          <div class="flex items-center gap-2" :class="row.original.revokedAt ? 'text-muted' : ''">
            <span class="font-medium">{{ row.original.comment }}</span>
            <UBadge v-if="row.original.revokedAt" label="Revoked" color="error" variant="subtle" size="sm" />
          </div>
        </template>
        <template #prefix-cell="{ row }">
          <code class="font-mono text-sm text-muted">{{ row.original.prefix }}…</code>
        </template>
        <template #createdAt-cell="{ row }">
          <LocalTime :value="row.original.createdAt" format="relative" />
        </template>
        <template #requests-cell="{ row }">
          {{ row.original.requests.toLocaleString() }}
        </template>
        <template #lastUsedAt-cell="{ row }">
          <LocalTime v-if="row.original.lastUsedAt" :value="row.original.lastUsedAt" format="relative" />
          <span v-else class="text-dimmed italic">Never</span>
        </template>
        <template #actions-cell="{ row }">
          <span v-if="row.original.revokedAt" class="text-sm text-muted whitespace-nowrap">
            Revoked <LocalTime :value="row.original.revokedAt" format="relative" />
          </span>
          <div v-else class="flex justify-end gap-2">
            <UButton label="Regenerate" icon="i-lucide-refresh-cw" color="neutral" variant="outline" size="sm" :loading="busy === row.original.id" @click="regenerate(row.original)" />
            <UButton label="Revoke" icon="i-lucide-ban" color="error" variant="soft" size="sm" :disabled="busy === row.original.id" @click="revoke(row.original)" />
          </div>
        </template>

        <template #expanded="{ row }">
          <div class="rounded-md bg-elevated/50 p-3">
            <p class="mb-2 text-xs font-medium uppercase tracking-wider text-dimmed">Usage by endpoint</p>
            <table class="w-full text-sm">
              <thead class="text-left text-muted">
                <tr>
                  <th class="py-1 pe-4 font-medium">Endpoint</th>
                  <th class="py-1 pe-4 font-medium text-right">Requests</th>
                  <th class="py-1 font-medium">Last used</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="usage in row.original.usage" :key="usage.path" class="border-t border-default">
                  <td class="py-1.5 pe-4"><code class="font-mono">{{ usage.path }}</code></td>
                  <td class="py-1.5 pe-4 text-right tabular">{{ usage.count.toLocaleString() }}</td>
                  <td class="py-1.5"><LocalTime :value="usage.lastUsedAt" format="relative" /></td>
                </tr>
              </tbody>
            </table>
          </div>
        </template>
      </UTable>
    </UCard>
  </div>
</template>

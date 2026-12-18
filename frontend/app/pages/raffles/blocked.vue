<script setup lang="ts">
import type { BlockedMember, BlockSearch } from "~/types/tools";

definePageMeta({ auth: true });
useHead({ title: "Blocked members" });

const toast = useToast();
const confirm = useConfirm();
const { user } = useAuth();

const { data: blocked, status } = await useAsyncData("raffle-blocklist", () => api<BlockedMember[]>("/raffle-blocklist"), { default: () => [] });

const query = ref("");
const debounced = refDebounced(query, 400);
const results = ref<BlockSearch | null>(null);
const searching = ref(false);
const busy = ref<string | null>(null);

watch(debounced, async (value) => {
  const q = value.trim();
  if (q.length < 2) {
    results.value = null;
    return;
  }
  searching.value = true;
  try {
    const found = await api<BlockSearch>("/raffle-blocklist/search", { query: { q } });
    // An older search may answer after a newer one.
    if (debounced.value.trim() === q) results.value = found;
  } catch (error) {
    toast.add({ title: "Search failed", description: errorMessage(error), color: "error" });
  } finally {
    searching.value = false;
  }
});

const blockedIds = computed(() => new Set(blocked.value.map((member) => member.id)));

async function block(member: BlockedMember) {
  const ok = await confirm({
    title: `Block ${member.displayName}?`,
    description: "They can't win any of your raffles anymore.",
    confirmLabel: "Block",
    danger: true,
  });
  if (!ok) return;
  busy.value = member.id;
  try {
    blocked.value = await api<BlockedMember[]>("/raffle-blocklist", { method: "POST", body: { memberId: member.id } });
    toast.add({ title: `${member.displayName} is blocked`, icon: "i-lucide-user-x", color: "success" });
  } catch (error) {
    toast.add({ title: "Could not block", description: errorMessage(error), color: "error" });
  } finally {
    busy.value = null;
  }
}

async function unblock(member: BlockedMember) {
  busy.value = member.id;
  try {
    blocked.value = await api<BlockedMember[]>(`/raffle-blocklist/${member.id}`, { method: "DELETE" });
    toast.add({ title: `${member.displayName} is unblocked`, icon: "i-lucide-user-check", color: "success" });
  } catch (error) {
    toast.add({ title: "Could not unblock", description: errorMessage(error), color: "error" });
  } finally {
    busy.value = null;
  }
}
</script>

<template>
  <AppPage title="Blocked members" icon="i-lucide-user-x">
    <template #leading>
      <UButton to="/raffles" icon="i-lucide-arrow-left" color="neutral" variant="ghost" aria-label="Back to raffles" />
    </template>

    <p class="text-muted">Members on this list can't win any of your raffles. Raffles shared with you use the list of their owner.</p>

    <div class="grid items-start gap-6 lg:grid-cols-2">
      <UCard :ui="{ body: 'p-0 sm:p-0' }">
        <template #header>
          <div class="flex items-center justify-between">
            <h2 class="font-semibold">Blocked</h2>
            <UBadge :label="String(blocked.length)" variant="subtle" color="neutral" class="tabular" />
          </div>
        </template>
        <div v-if="status === 'pending' && !blocked.length" class="flex flex-col gap-3 p-4">
          <USkeleton v-for="i in 3" :key="i" class="h-10 w-full" />
        </div>
        <UEmpty v-else-if="!blocked.length" icon="i-lucide-shield-check" title="Nobody is blocked" description="Search for a member to block them from your raffles." class="py-10" />
        <ul v-else class="divide-y divide-default">
          <li v-for="member in blocked" :key="member.id" class="flex items-center gap-3 px-4 py-2.5">
            <ToolsMemberLine :member="member" :link="!!user" />
            <UButton label="Unblock" size="sm" color="neutral" variant="outline" :loading="busy === member.id" @click="unblock(member)" />
          </li>
        </ul>
      </UCard>

      <UCard :ui="{ body: 'p-0 sm:p-0' }">
        <template #header>
          <h2 class="mb-3 font-semibold">Add a member</h2>
          <UInput
            v-model="query"
            icon="i-lucide-search"
            placeholder="Username, display name or member id"
            :loading="searching"
            class="w-full"
            autofocus
          />
        </template>
        <UEmpty
          v-if="query.trim().length < 2"
          icon="i-lucide-search"
          :title="query.trim() ? 'Type at least 2 characters' : 'Search for a member'"
          size="sm"
          class="py-8"
        />
        <template v-else-if="results">
          <UEmpty v-if="!results.members.length" icon="i-lucide-user-round-search" :title="`No members found for “${debounced.trim()}”`" size="sm" class="py-8" />
          <template v-else>
            <p class="px-4 pt-3 text-xs text-muted">
              {{ results.members.length }} {{ results.members.length === 1 ? "result" : "results" }}{{ results.limited ? " (only the first 100)" : "" }}
            </p>
            <ul class="divide-y divide-default">
              <li v-for="member in results.members" :key="member.id" class="flex items-center gap-3 px-4 py-2.5">
                <ToolsMemberLine :member="member" :link="!!user" />
                <UBadge v-if="blockedIds.has(member.id)" label="Blocked" color="error" variant="subtle" />
                <UButton v-else label="Block" icon="i-lucide-user-x" size="sm" color="error" variant="soft" :loading="busy === member.id" @click="block(member)" />
              </li>
            </ul>
          </template>
        </template>
        <div v-else class="flex flex-col gap-3 p-4">
          <USkeleton v-for="i in 3" :key="i" class="h-10 w-full" />
        </div>
      </UCard>
    </div>
  </AppPage>
</template>

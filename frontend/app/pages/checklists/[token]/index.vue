<script setup lang="ts">
import type { Checklist, ChecklistPerson } from "~/types/tools";

definePageMeta({ auth: true });

const route = useRoute();
const toast = useToast();

const token = computed(() => String(route.params.token));
// Checklists made on a club page remember the club, so more events can be picked from it.
const clubId = computed(() => (typeof route.query.club === "string" ? route.query.club : undefined));

const { data: checklist, error, status, refresh } = await useAsyncData(`checklist-${token.value}`, () => api<Checklist>(`/checklists/${token.value}`));

useHead({ title: () => checklist.value?.title || "Checklist" });

const notFound = computed(() => !!error.value && errorStatus(error.value) === 404);

// Toggles that wait for the server. Polling waits for them, so it doesn't undo what people just tapped.
const pending = ref(new Set<string>());

async function poll() {
  if (!checklist.value || pending.value.size) return;
  try {
    const fresh = await api<Checklist>(`/checklists/${token.value}`);
    if (!pending.value.size) checklist.value = fresh;
  } catch {
    // The next poll tries again.
  }
}
usePolling(poll, 5000);

const reloading = ref(false);
async function reload() {
  reloading.value = true;
  try {
    await refresh();
  } finally {
    reloading.value = false;
  }
}

async function toggle(person: ChecklistPerson) {
  if (!checklist.value) return;
  const id = person.member.id;
  const received = !person.received;
  // Show the change right away; the answer of the server replaces it.
  const current = checklist.value;
  checklist.value = {
    ...current,
    received: current.received + (received ? 1 : -1),
    people: current.people.map((p) =>
      p.member.id === id ? { ...p, received, receivedAt: received ? new Date().toISOString() : null, marker: received ? p.marker : null } : p,
    ),
  };
  pending.value.add(id);
  try {
    const fresh = await api<Checklist>(`/checklists/${token.value}/entries/${id}`, { method: "POST", body: { received } });
    pending.value.delete(id);
    if (!pending.value.size) checklist.value = fresh;
  } catch (err) {
    pending.value.delete(id);
    if (errorStatus(err) === 409) {
      toast.add({ title: errorMessage(err), icon: "i-lucide-info", color: "warning" });
    } else {
      toast.add({ title: `Could not update ${person.member.displayName}`, description: errorMessage(err), color: "error" });
    }
    await refresh();
  }
}

const query = ref("");
const receivedOpen = ref(false);

// People in the order of the server, or by how well they match the search.
function arrange(people: ChecklistPerson[]): ChecklistPerson[] {
  const q = query.value.trim();
  if (!q) return people;
  return people
    .map((person, index) => ({ person, index, score: scorePerson(q, person.member.displayName, person.member.username) }))
    .filter((row) => row.score >= 0)
    .sort((a, b) => b.score - a.score || a.index - b.index)
    .map((row) => row.person);
}

const waiting = computed(() => arrange(checklist.value?.people.filter((person) => !person.received) ?? []));
const done = computed(() => arrange(checklist.value?.people.filter((person) => person.received) ?? []));
const searching = computed(() => query.value.trim() !== "");
// While searching, matching people who already received something are shown too.
const showDone = computed(() => (searching.value ? done.value.length > 0 : receivedOpen.value));

const shareURL = computed(() => (import.meta.client ? `${location.origin}/checklists/${token.value}/join` : ""));
const editing = ref(false);
const backTo = computed(() => (clubId.value ? `/clubs/${clubId.value}/checklist` : "/checklists"));
const progress = computed(() => (checklist.value && checklist.value.total ? Math.round((checklist.value.received / checklist.value.total) * 100) : 0));
</script>

<template>
  <AppPage :title="checklist?.title || 'Checklist'" icon="i-lucide-list-checks">
    <template #leading>
      <UButton :to="backTo" icon="i-lucide-arrow-left" color="neutral" variant="ghost" aria-label="Back" />
    </template>
    <template v-if="checklist" #actions>
      <UButton icon="i-lucide-refresh-cw" color="neutral" variant="ghost" size="sm" aria-label="Reload" :loading="reloading" @click="reload" />
      <UTooltip text="Copy a link that gives co-hosts access after they log in">
        <CopyButton :value="shareURL" label="Share" />
      </UTooltip>
      <UButton label="Edit" icon="i-lucide-pencil" color="neutral" variant="outline" size="sm" class="hidden sm:inline-flex" @click="editing = true" />
      <UButton icon="i-lucide-pencil" color="neutral" variant="outline" size="sm" class="sm:hidden" aria-label="Edit" @click="editing = true" />
    </template>

    <div v-if="status === 'pending' && !checklist" class="flex flex-col gap-3">
      <USkeleton class="h-20 w-full" />
      <USkeleton v-for="i in 6" :key="i" class="h-14 w-full" />
    </div>

    <UEmpty
      v-else-if="notFound"
      icon="i-lucide-list-x"
      title="Checklist not found"
      description="It doesn't exist, or you don't have access. Ask a co-host for the share link."
      :actions="[{ label: 'Back to checklists', to: '/checklists', color: 'neutral', variant: 'outline' }]"
      class="py-16"
    />

    <UAlert v-else-if="error" color="error" variant="subtle" icon="i-lucide-circle-alert" title="Could not load the checklist" :description="errorMessage(error)" />

    <div v-else-if="checklist" class="mx-auto flex w-full max-w-3xl flex-col gap-6">
      <UAlert v-if="checklist.syncError" color="warning" variant="subtle" icon="i-lucide-triangle-alert" :title="checklist.syncError" description="The list may miss people who joined the events recently." />

      <UCard>
        <div class="flex items-end justify-between gap-4">
          <div>
            <p class="text-sm text-muted">Received</p>
            <p class="text-3xl font-semibold tabular">
              {{ checklist.received }} <span class="text-lg font-normal text-muted">/ {{ checklist.total }}</span>
            </p>
          </div>
          <p class="text-sm tabular text-muted">{{ progress }}%</p>
        </div>
        <UProgress :model-value="checklist.received" :max="Math.max(checklist.total, 1)" :color="checklist.total && checklist.received === checklist.total ? 'success' : 'primary'" class="mt-3" />
      </UCard>

      <UEmpty
        v-if="!checklist.people.length"
        icon="i-lucide-users-round"
        title="No one on this checklist yet"
        description="People show up here once they check in to the events."
        :actions="[{ label: 'Add events', icon: 'i-lucide-plus', onClick: () => (editing = true) }]"
        variant="outline"
        class="py-10"
      />

      <template v-else>
        <UInput v-model="query" icon="i-lucide-search" placeholder="Search by display name or username" size="lg" class="w-full" autocomplete="off" :spellcheck="false">
          <template v-if="query" #trailing>
            <UButton icon="i-lucide-x" color="neutral" variant="link" size="sm" aria-label="Clear search" @click="query = ''" />
          </template>
        </UInput>

        <section class="flex flex-col gap-2">
          <p v-if="searching && !waiting.length && !done.length" class="py-6 text-center text-muted">No matching people.</p>
          <p v-else-if="!searching && !waiting.length" class="flex items-center justify-center gap-2 py-6 text-success">
            <UIcon name="i-lucide-party-popper" class="size-5" /> Everyone received it. No one left.
          </p>
          <ul v-if="waiting.length" class="divide-y divide-default overflow-hidden rounded-lg border border-default">
            <li v-for="person in waiting" :key="person.member.id" class="flex items-center gap-3 px-3 py-2.5">
              <ToolsMemberLine :member="person.member" size="lg" />
              <UBadge v-if="person.checkIns" :label="`${person.checkIns}×`" :title="`${person.checkIns} check-ins`" color="neutral" variant="subtle" class="tabular" />
              <UButton
                icon="i-lucide-check"
                size="xl"
                color="neutral"
                variant="outline"
                square
                :aria-label="`Mark ${person.member.displayName} as received`"
                class="rounded-full"
                @click="toggle(person)"
              />
            </li>
          </ul>
        </section>

        <section v-if="checklist.received" class="flex flex-col gap-2">
          <UButton
            :label="`Received (${searching ? done.length : checklist.received})`"
            :trailing-icon="showDone ? 'i-lucide-chevron-up' : 'i-lucide-chevron-down'"
            color="neutral"
            variant="ghost"
            class="self-start"
            :disabled="searching"
            @click="receivedOpen = !receivedOpen"
          />
          <ul v-if="showDone" class="divide-y divide-default overflow-hidden rounded-lg border border-default">
            <li v-for="person in done" :key="person.member.id" class="flex items-center gap-3 bg-success/5 px-3 py-2.5">
              <ToolsMemberLine :member="person.member" size="lg" />
              <span class="hidden text-right text-xs text-muted sm:block">
                <template v-if="person.marker">{{ person.marker.displayName || person.marker.username }}<br /></template>
                <LocalTime v-if="person.receivedAt" :value="person.receivedAt" format="relative" />
              </span>
              <UButton
                icon="i-lucide-check"
                size="xl"
                color="success"
                square
                :aria-label="`Unmark ${person.member.displayName}`"
                :title="person.marker ? `Marked by ${person.marker.displayName || person.marker.username}` : 'Unmark'"
                class="rounded-full"
                @click="toggle(person)"
              />
            </li>
          </ul>
        </section>
      </template>

      <UCard>
        <template #header>
          <h2 class="font-semibold">Details</h2>
        </template>
        <dl class="grid gap-x-6 gap-y-4 text-sm sm:grid-cols-2">
          <div>
            <dt class="text-muted">Created</dt>
            <dd><LocalTime :value="checklist.createdAt" format="relative" /></dd>
          </div>
          <div>
            <dt class="text-muted">Who is on the list</dt>
            <dd>{{ checklist.onlyCheckedIn ? "Checked-in people" : "Checked-in and accepted people" }}</dd>
          </div>
          <div class="sm:col-span-2">
            <dt class="mb-1 text-muted">Access</dt>
            <dd class="flex flex-wrap gap-2">
              <UUser
                v-for="u in checklist.users"
                :key="u.id"
                :name="u.displayName || u.username"
                :avatar="{ src: u.avatarUrl || '/default_avatar.png', alt: u.displayName }"
                size="sm"
                class="rounded-full bg-elevated/50 py-1 pr-3 pl-1"
              />
            </dd>
          </div>
          <div class="sm:col-span-2">
            <dt class="mb-1 flex items-center justify-between text-muted">
              Events ({{ checklist.events.length }})
              <UButton label="Edit" size="xs" variant="link" @click="editing = true" />
            </dt>
            <dd>
              <ul v-if="checklist.events.length" class="flex flex-col gap-1">
                <li v-for="event in checklist.events" :key="event.id" class="flex items-center gap-2">
                  <UAvatar :src="event.coverPhotoUrl || event.clubAvatarUrl || '/default.png'" :alt="event.name" size="2xs" class="rounded" />
                  <NuxtLink :to="`/lookup/${event.id}`" class="truncate hover:underline">{{ event.name }}</NuxtLink>
                  <LocalTime :value="event.time" format="date" class="shrink-0 text-xs text-dimmed" />
                </li>
              </ul>
              <span v-else>None</span>
            </dd>
          </div>
        </dl>
      </UCard>

      <ToolsChecklistEditor v-model:open="editing" :checklist="checklist" :club-id="clubId" @saved="checklist = $event" />
    </div>
  </AppPage>
</template>

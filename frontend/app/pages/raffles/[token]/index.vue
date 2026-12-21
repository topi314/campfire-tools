<script setup lang="ts">
import type { RaffleDetail, RaffleLive, Winner } from "~/types/tools";

const route = useRoute();
const toast = useToast();
const confirm = useConfirm();
const { user } = useAuth();

const token = computed(() => String(route.params.token));
// Raffles made on a club page remember the club, so more events can be picked from it.
const clubId = computed(() => (typeof route.query.club === "string" ? route.query.club : undefined));

const { data: raffle, error, status } = await useAsyncData(`raffle-${token.value}`, () => api<RaffleDetail>(`/raffles/${token.value}`));

useHead({ title: () => raffle.value?.title || "Raffle" });

const notFound = computed(() => !!error.value && errorStatus(error.value) === 404);

const busy = ref(new Map<string, "confirm" | "unconfirm" | "block">());

function applyLive(live: RaffleLive) {
  if (raffle.value) raffle.value = { ...raffle.value, ...live };
}

// Co-hosts confirm winners at the same time, so keep the winners fresh.
async function poll() {
  if (!raffle.value || busy.value.size) return;
  try {
    applyLive(await api<RaffleLive>(`/raffles/${token.value}/winners`));
  } catch {
    // The next poll tries again.
  }
}
usePolling(poll, 5000);

const blockedIds = computed(() => new Set(raffle.value?.blockedMembers.map((member) => member.id) ?? []));

async function act(winner: Pick<Winner, "id" | "displayName">, action: "confirm" | "unconfirm" | "block" | "unblock") {
  if (action === "block") {
    const ok = await confirm({
      title: `Block ${winner.displayName}?`,
      description: "They can't win any of your raffles anymore and are removed as a winner here. You can unblock them later.",
      confirmLabel: "Block",
      danger: true,
    });
    if (!ok) return;
  }
  const path = action === "confirm" || action === "unconfirm" ? `winners/${winner.id}/${action}` : `${action}/${winner.id}`;
  if (action !== "unblock") busy.value.set(winner.id, action);
  try {
    applyLive(await api<RaffleLive>(`/raffles/${token.value}/${path}`, { method: "POST" }));
  } catch (err) {
    if (errorStatus(err) === 409) {
      toast.add({ title: errorMessage(err), icon: "i-lucide-info", color: "warning" });
    } else {
      toast.add({ title: "Something went wrong", description: errorMessage(err), color: "error" });
    }
    await poll();
  } finally {
    busy.value.delete(winner.id);
  }
}

const rerunning = ref(false);
// Drawing again replaces the winners who aren't confirmed; confirmed ones stay. It's what people do on the spot, so
// it doesn't ask first.
async function rerun() {
  rerunning.value = true;
  try {
    applyLive(await api<RaffleLive>(`/raffles/${token.value}/draw`, { method: "POST" }));
    toast.add({ title: "New winners drawn", icon: "i-lucide-dices", color: "success" });
  } catch (err) {
    toast.add({ title: "Could not draw again", description: errorMessage(err), color: "error" });
  } finally {
    rerunning.value = false;
  }
}

const editing = ref(false);

// Public raffles are shared by their own link. Others are shared by a link that gives access after login.
const shareURL = computed(() => {
  if (!import.meta.client || !raffle.value) return "";
  return raffle.value.public ? `${location.origin}/raffles/${token.value}` : `${location.origin}/raffles/${token.value}/join`;
});

const pastOpen = ref(false);
const blockedOpen = ref(false);

const backTo = computed(() => (clubId.value ? `/clubs/${clubId.value}/raffle` : "/raffles"));
</script>

<template>
  <AppPage :title="raffle?.title || 'Raffle'" icon="i-lucide-ticket">
    <template #leading>
      <UButton :to="backTo" icon="i-lucide-arrow-left" color="neutral" variant="ghost" aria-label="Back" />
    </template>
    <template v-if="raffle" #actions>
      <UTooltip :text="raffle.public ? 'Copy the link to this raffle' : 'Copy a link that gives co-hosts access after they log in'">
        <CopyButton :value="shareURL" label="Share" />
      </UTooltip>
      <UButton label="Edit" icon="i-lucide-pencil" color="neutral" variant="outline" size="sm" class="hidden sm:inline-flex" @click="editing = true" />
      <UButton icon="i-lucide-pencil" color="neutral" variant="outline" size="sm" class="sm:hidden" aria-label="Edit" @click="editing = true" />
      <UTooltip text="Replaces the winners who aren't confirmed. Confirmed winners stay.">
        <UButton label="Draw again" icon="i-lucide-refresh-cw" size="sm" :loading="rerunning" @click="rerun" />
      </UTooltip>
    </template>

    <div v-if="status === 'pending' && !raffle" class="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
      <USkeleton v-for="i in 3" :key="i" class="h-56 w-full" />
    </div>

    <UEmpty
      v-else-if="notFound"
      icon="i-lucide-ticket-x"
      title="Raffle not found"
      :description="
        user
          ? 'It doesn\'t exist, or you don\'t have access. Ask its owner for the share link.'
          : 'It doesn\'t exist, or it belongs to someone. Log in if you have access to it.'
      "
      :actions="
        user
          ? [{ label: 'Back to raffles', to: '/raffles', color: 'neutral', variant: 'outline' }]
          : [{ label: 'Log in', icon: 'i-simple-icons-discord', to: { path: '/login', query: { rd: route.fullPath } } }]
      "
      class="py-16"
    />

    <UAlert v-else-if="error" color="error" variant="subtle" icon="i-lucide-circle-alert" title="Could not load the raffle" :description="errorMessage(error)" />

    <template v-else-if="raffle">
      <section class="flex flex-col gap-3">
        <div class="flex items-center justify-between gap-2">
          <h2 class="text-lg font-semibold">
            Winners
            <span class="text-sm font-normal text-muted tabular">({{ raffle.winners.filter((w) => w.confirmed).length }} of {{ raffle.winners.length }} confirmed)</span>
          </h2>
          <span class="flex items-center gap-1.5 text-xs text-dimmed"><span class="size-2 animate-pulse rounded-full bg-success" /> Live</span>
        </div>

        <div v-if="raffle.winners.length" class="grid gap-4 sm:grid-cols-2 xl:grid-cols-3 2xl:grid-cols-4">
          <ToolsWinnerCard
            v-for="winner in raffle.winners"
            :key="winner.id"
            :winner="winner"
            :can-block="raffle.canBlock"
            :blocked="blockedIds.has(winner.id)"
            :busy="busy.get(winner.id)"
            @confirm="act(winner, 'confirm')"
            @unconfirm="act(winner, 'unconfirm')"
            @block="act(winner, 'block')"
          />
        </div>
        <UEmpty
          v-else
          icon="i-lucide-users-round"
          :title="raffle.pastWinners.length ? 'No current winners' : 'No eligible winners found'"
          :description="
            raffle.pastWinners.length
              ? 'Draw again to pick more winners.'
              : 'Nobody who went to these events can win yet. Try again later, or add events.'
          "
          :actions="[{ label: 'Draw again', icon: 'i-lucide-refresh-cw', loading: rerunning, onClick: rerun }]"
          variant="outline"
          class="py-10"
        />
      </section>

      <UCollapsible v-if="raffle.pastWinners.length" v-model:open="pastOpen" class="flex flex-col gap-3">
        <UButton
          :label="`Earlier winners (${raffle.pastWinners.length})`"
          :trailing-icon="pastOpen ? 'i-lucide-chevron-up' : 'i-lucide-chevron-down'"
          color="neutral"
          variant="ghost"
          class="self-start"
        />
        <template #content>
          <p class="mb-3 text-sm text-muted">Confirmed winners of earlier draws. They can't win this raffle again unless you undo their confirmation.</p>
          <div class="grid gap-2 md:grid-cols-2 xl:grid-cols-3">
            <ToolsWinnerCard
              v-for="winner in raffle.pastWinners"
              :key="winner.id"
              :winner="winner"
              :can-block="raffle.canBlock"
              :blocked="blockedIds.has(winner.id)"
              :busy="busy.get(winner.id)"
              compact
              @unconfirm="act(winner, 'unconfirm')"
              @block="act(winner, 'block')"
            />
          </div>
        </template>
      </UCollapsible>

      <UCollapsible v-if="raffle.blockedMembers.length" v-model:open="blockedOpen" class="flex flex-col gap-3">
        <UButton
          :label="`Blocked members (${raffle.blockedMembers.length})`"
          :trailing-icon="blockedOpen ? 'i-lucide-chevron-up' : 'i-lucide-chevron-down'"
          color="neutral"
          variant="ghost"
          class="self-start"
        />
        <template #content>
          <p class="mb-3 text-sm text-muted">
            They can't win any raffle of the owner.
            <NuxtLink v-if="raffle.canBlock" to="/raffles/blocked" class="text-primary hover:underline">Manage the list</NuxtLink>
          </p>
          <ul class="grid gap-2 md:grid-cols-2 xl:grid-cols-3">
            <li v-for="member in raffle.blockedMembers" :key="member.id" class="flex items-center gap-3 rounded-lg border border-default px-3 py-2">
              <UAvatar :src="member.avatarUrl || '/default_avatar.png'" :alt="member.displayName" size="md" />
              <div class="min-w-0 flex-1">
                <p class="truncate text-sm font-medium">{{ member.displayName }}</p>
                <p v-if="member.username" class="truncate text-xs text-muted">@{{ member.username }}</p>
              </div>
              <UButton v-if="raffle.canBlock" label="Unblock" size="xs" color="neutral" variant="outline" @click="act(member, 'unblock')" />
            </li>
          </ul>
        </template>
      </UCollapsible>

      <UCard>
        <template #header>
          <h2 class="font-semibold">Details</h2>
        </template>
        <dl class="grid gap-x-6 gap-y-4 text-sm sm:grid-cols-2 lg:grid-cols-4">
          <div>
            <dt class="text-muted">Created</dt>
            <dd><LocalTime :value="raffle.createdAt" format="relative" /></dd>
          </div>
          <div>
            <dt class="text-muted">Winners per draw</dt>
            <dd class="tabular">{{ raffle.winnerCount }}</dd>
          </div>
          <div>
            <dt class="text-muted">Who can win</dt>
            <dd>{{ raffle.onlyCheckedIn ? "Checked-in people" : "Checked-in and accepted people" }}</dd>
          </div>
          <div>
            <dt class="text-muted">Entries</dt>
            <dd>{{ raffle.singleEntry ? "One per person" : "One per event" }}</dd>
          </div>
          <div class="sm:col-span-2 lg:col-span-4">
            <dt class="mb-1 text-muted">Access</dt>
            <dd>
              <span v-if="raffle.public" class="flex items-center gap-1.5"><UIcon name="i-lucide-globe" /> Everyone with the link</span>
              <div v-else class="flex flex-wrap gap-2">
                <UUser
                  v-for="u in raffle.users"
                  :key="u.id"
                  :name="u.displayName || u.username"
                  :avatar="{ src: u.avatarUrl || '/default_avatar.png', alt: u.displayName }"
                  size="sm"
                  class="rounded-full bg-elevated/50 py-1 pr-3 pl-1"
                />
              </div>
            </dd>
          </div>
          <div class="sm:col-span-2 lg:col-span-4">
            <dt class="mb-1 flex items-center justify-between text-muted">
              Events ({{ raffle.events.length }})
              <UButton label="Edit" size="xs" variant="link" @click="editing = true" />
            </dt>
            <dd>
              <ul v-if="raffle.events.length" class="flex flex-col gap-1">
                <li v-for="event in raffle.events" :key="event.id" class="flex items-center gap-2">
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

      <ToolsRaffleEditor v-model:open="editing" :raffle="raffle" :club-id="clubId" @saved="raffle = $event" />
    </template>
  </AppPage>
</template>

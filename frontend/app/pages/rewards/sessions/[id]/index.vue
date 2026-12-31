<script setup lang="ts">
import type { HandoutSession, HandoutSessionDetail } from "~/types/sessions";

definePageMeta({ auth: true });

const route = useRoute();
const id = computed(() => route.params.id as string);
const toast = useToast();
const confirm = useConfirm();

const { data, refresh } = await useAsyncData(`session-${id.value}`, async () => {
  try {
    return await api<HandoutSessionDetail>(`/handout-sessions/${id.value}`);
  } catch (error) {
    const code = errorStatus(error);
    throw createError({ statusCode: code || 500, statusMessage: code === 404 ? "Session not found" : errorMessage(error), fatal: true });
  }
});

const session = computed<HandoutSession>(() => data.value!.session);
const rewards = computed(() => data.value!.rewards);
const claims = computed(() => data.value!.claims);
useHead({ title: () => session.value.name });

// New claims show up while the session runs.
usePolling(() => {
  if (session.value.status !== "ended") refresh();
});

// The status changes at the start and the end without anyone doing something.
const now = useNow({ interval: 1000 });
watch(now, () => {
  const time = now.value.getTime();
  const { status, startsAt, endsAt } = session.value;
  if ((status === "upcoming" && time >= new Date(startsAt).getTime()) || ((status === "active" || status === "paused") && time >= new Date(endsAt).getTime())) {
    refresh();
  }
});

const busy = ref(false);

async function stop() {
  const ok = await confirm({
    title: `Stop ${session.value.name}?`,
    description: "Nobody can claim codes anymore. People who got codes already can still see them.",
    confirmLabel: "Stop session",
    danger: true,
  });
  if (!ok) return;
  busy.value = true;
  try {
    await api(`/handout-sessions/${id.value}/stop`, { method: "POST" });
    await refresh();
    toast.add({ title: "Session stopped", icon: "i-lucide-circle-stop", color: "success" });
  } catch (error) {
    toast.add({ title: "Could not stop the session", description: errorMessage(error), color: "error" });
  } finally {
    busy.value = false;
  }
}

async function remove() {
  const ok = await confirm({
    title: `Delete ${session.value.name}?`,
    description: "Its QR code stops working and people can't see their codes on the claim page anymore. The codes stay handed out. This can't be undone.",
    confirmLabel: "Delete session",
    danger: true,
  });
  if (!ok) return;
  busy.value = true;
  try {
    await api(`/handout-sessions/${id.value}`, { method: "DELETE" });
    toast.add({ title: "Session deleted", icon: "i-lucide-trash-2", color: "success" });
    await navigateTo("/rewards/sessions");
  } catch (error) {
    toast.add({ title: "Could not delete the session", description: errorMessage(error), color: "error" });
  } finally {
    busy.value = false;
  }
}

const codesLeft = computed(() => rewards.value.filter((r) => !r.expired && !r.unavailable).reduce((sum, r) => sum + r.codesLeft, 0));
</script>

<template>
  <AppPage :title="session.name" icon="i-lucide-qr-code">
    <template #leading>
      <UButton to="/rewards/sessions" icon="i-lucide-arrow-left" color="neutral" variant="ghost" aria-label="Back to sessions" />
    </template>
    <template #actions>
      <UButton :to="`/rewards/sessions/${id}/edit`" icon="i-lucide-pencil" label="Edit" color="neutral" variant="outline" class="hidden sm:inline-flex" />
      <UButton :to="`/rewards/sessions/${id}/edit`" icon="i-lucide-pencil" color="neutral" variant="outline" aria-label="Edit" class="sm:hidden" />
      <RewardsSessionPause v-if="session.status !== 'ended'" :session-id="id" :paused="session.status === 'paused'" @changed="refresh()" />
      <RewardsSessionExtend :session-id="id" :ended="session.status === 'ended'" @extended="refresh()" />
      <UButton v-if="session.status !== 'ended'" icon="i-lucide-circle-stop" label="Stop" color="error" variant="soft" :loading="busy" @click="stop" />
      <UButton v-else icon="i-lucide-trash-2" label="Delete" color="error" variant="soft" :loading="busy" @click="remove" />
    </template>

    <div class="grid gap-4 lg:grid-cols-[auto_1fr]">
      <UCard :ui="{ body: 'flex flex-col gap-4 sm:p-6' }" class="lg:w-96 lg:self-start">
        <div class="flex w-full items-center justify-between gap-2">
          <RewardsSessionStatus :status="session.status" />
          <span class="text-sm text-muted">
            <template v-if="session.status === 'upcoming'">Starts <LocalTime :value="session.startsAt" format="relative" /></template>
            <template v-else-if="session.status === 'active'">Ends <LocalTime :value="session.endsAt" format="relative" /></template>
            <template v-else-if="session.status === 'paused'">Paused <LocalTime :value="session.pausedAt" format="relative" /></template>
            <template v-else>Ended <LocalTime :value="session.endsAt" format="relative" /></template>
          </span>
        </div>

        <!-- The QR code only shows in present mode, on the screen people scan it from. -->
        <template v-if="session.status !== 'ended'">
          <UButton :to="`/rewards/sessions/${id}/present`" target="_blank" icon="i-lucide-presentation" label="Present QR code" size="lg" block />
          <UButton
            v-if="session.staticQr"
            :to="`/rewards/sessions/${id}/print`"
            target="_blank"
            icon="i-lucide-printer"
            label="Print QR code"
            color="neutral"
            variant="outline"
            block
          />
          <p v-if="!session.staticQr" class="text-xs text-dimmed">
            The QR code changes every {{ session.qrInterval }} seconds, each link works for {{ session.qrValid }} seconds. Show it
            on a screen; a printed one stops working.
          </p>
          <div v-if="data!.staticUrl" class="flex w-full items-center gap-2">
            <UInput :model-value="data!.staticUrl" readonly class="flex-1" :ui="{ base: 'font-mono text-xs' }" aria-label="Claim link" />
            <CopyButton :value="data!.staticUrl" name="Copy link" />
          </div>
        </template>
        <p v-else class="text-sm text-muted">This session is over, its QR code doesn't work anymore. Open it again to keep handing out codes.</p>

        <USeparator />
        <dl class="grid w-full grid-cols-[auto_1fr] gap-x-3 gap-y-1 text-sm">
          <template v-if="data!.event">
            <dt class="text-muted">Event</dt>
            <dd class="flex flex-col items-end min-w-0">
              <NuxtLink :to="`/events/${data!.event.id}`" class="truncate max-w-full hover:underline underline-offset-2">{{ data!.event.name }}</NuxtLink>
              <span v-if="session.followEvent" class="text-xs text-muted">Times follow the event</span>
            </dd>
          </template>
          <template v-if="data!.club">
            <dt class="text-muted">Club</dt>
            <dd class="flex items-center justify-end gap-1.5 min-w-0">
              <UAvatar :src="data!.club.avatarUrl || '/default.png'" :alt="data!.club.name" size="3xs" />
              <NuxtLink :to="`/clubs/${data!.club.id}`" class="truncate hover:underline underline-offset-2">{{ data!.club.name }}</NuxtLink>
            </dd>
          </template>
          <dt class="text-muted">Starts</dt>
          <dd class="text-right"><LocalTime :value="session.startsAt" /></dd>
          <dt class="text-muted">Ends</dt>
          <dd class="text-right"><LocalTime :value="session.endsAt" /></dd>
          <dt class="text-muted">Trainername</dt>
          <dd class="text-right">{{ { no: "Not asked", optional: "Optional", required: "Required" }[session.askName] }}</dd>
          <dt class="text-muted">Max per network</dt>
          <dd class="text-right tabular">{{ session.maxPerAddress || "No limit" }}</dd>
          <dt class="text-muted">Recognizes by</dt>
          <dd class="text-right">{{ { both: "Device and fingerprint", device: "Device, fingerprint as fallback", fingerprint: "Fingerprint only" }[session.recognize] }}</dd>
          <dt class="text-muted">QR code</dt>
          <dd class="text-right">{{ session.staticQr ? "Static" : "Changing" }}</dd>
        </dl>
      </UCard>

      <div class="flex min-w-0 flex-col gap-4">
        <div class="grid gap-4 sm:grid-cols-2">
          <StatTile label="Claimed by" :value="session.claims.toLocaleString()" icon="i-lucide-users" />
          <StatTile label="Codes left" :value="codesLeft.toLocaleString()" icon="i-lucide-ticket" />
        </div>

        <UCard>
          <template #header>
            <h2 class="font-semibold">Rewards</h2>
          </template>
          <ul class="flex flex-col divide-y divide-default">
            <li v-for="reward in rewards" :key="reward.id" class="flex flex-wrap items-center gap-x-3 gap-y-1 py-2 first:pt-0 last:pb-0">
              <NuxtLink :to="`/rewards/${reward.id}`" class="font-medium hover:underline underline-offset-2">{{ reward.name }}</NuxtLink>
              <UBadge v-if="reward.expired" label="Expired" color="error" variant="subtle" size="sm" />
              <UBadge
                v-else-if="reward.unavailable"
                label="Unavailable"
                color="neutral"
                variant="subtle"
                size="sm"
                title="Archived, or not shared with the creator of this session anymore. Nobody gets its codes."
              />
              <UBadge v-else-if="!reward.codesLeft" label="No codes left" color="warning" variant="subtle" size="sm" />
              <span class="ms-auto text-sm text-muted tabular">{{ reward.codesPerPerson }} per person · {{ reward.codesClaimed.toLocaleString() }} claimed · {{ reward.codesLeft.toLocaleString() }} left</span>
            </li>
          </ul>
        </UCard>

        <UCard :ui="{ body: claims.length ? 'p-0 sm:p-0' : undefined }">
          <template #header>
            <h2 class="font-semibold">Claims</h2>
          </template>
          <UEmpty v-if="!claims.length" icon="i-lucide-users" title="Nobody claimed codes yet" variant="naked" size="sm" />
          <ul v-else class="flex flex-col divide-y divide-default">
            <li v-for="claim in claims" :key="claim.id" class="flex flex-col gap-1.5 px-4 py-3 sm:px-6">
              <div class="flex items-baseline justify-between gap-3">
                <span :class="claim.username ? 'font-medium' : 'text-muted italic'">{{ claim.username || "No name" }}</span>
                <LocalTime :value="claim.createdAt" format="relative" class="text-xs text-muted" />
              </div>
              <div class="flex flex-wrap gap-1.5">
                <UBadge v-for="code in claim.codes" :key="code.code" color="neutral" variant="outline" class="font-mono" :title="code.rewardName">
                  {{ code.code }}
                </UBadge>
              </div>
            </li>
          </ul>
        </UCard>
      </div>
    </div>
  </AppPage>
</template>

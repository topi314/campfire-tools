<script setup lang="ts">
import type { HandoutSessionDetail } from "~/types/sessions";

// The QR code of a session big, to show on a screen at the event or to print, with how it goes below.
definePageMeta({ auth: true, layout: "public" });

const route = useRoute();
const id = computed(() => route.params.id as string);

const { data, refresh } = await useAsyncData(`session-present-${id.value}`, async () => {
  try {
    return await api<HandoutSessionDetail>(`/handout-sessions/${id.value}`);
  } catch (error) {
    const code = errorStatus(error);
    throw createError({ statusCode: code || 500, statusMessage: code === 404 ? "Session not found" : errorMessage(error), fatal: true });
  }
});

const session = computed(() => data.value!.session);
useHead({ title: () => session.value.name });

// The page notices new claims and when the session starts, ends or is stopped.
usePolling(refresh, 5_000);
const now = useNow({ interval: 1000 });
watch(now, () => {
  const time = now.value.getTime();
  const { status, startsAt, endsAt } = session.value;
  if ((status === "upcoming" && time >= new Date(startsAt).getTime()) || ((status === "active" || status === "paused") && time >= new Date(endsAt).getTime())) {
    refresh();
  }
});

const showQr = computed(() => session.value.status === "active" || (session.value.status === "upcoming" && session.value.staticQr));
const { isFullscreen, toggle } = useFullscreen();

// The stats can be hidden when the audience shouldn't see them; the choice is kept for the next time.
const showStats = useLocalStorage("campfire-tools-present-stats", true);

const rewards = computed(() => data.value!.rewards.filter((r) => !r.expired && !r.unavailable));
const codesLeft = computed(() => rewards.value.reduce((sum, r) => sum + r.codesLeft, 0));

// timeLeft is how long until the session ends, or starts while it is upcoming: "1 h 05 min", "4 min", "30 s".
const timeLeft = computed(() => {
  const { status, startsAt, endsAt } = session.value;
  const target = new Date(status === "upcoming" ? startsAt : endsAt).getTime();
  const seconds = Math.max(0, Math.round((target - now.value.getTime()) / 1000));
  const hours = Math.floor(seconds / 3600);
  const minutes = Math.floor((seconds % 3600) / 60);
  if (hours >= 24) return `${Math.floor(hours / 24)} d ${hours % 24} h`;
  if (hours) return `${hours} h ${String(minutes).padStart(2, "0")} min`;
  if (minutes) return `${minutes} min`;
  return `${seconds} s`;
});

const tiles = computed(() => [
  { label: "Claimed", value: session.value.claims.toLocaleString(), warn: false },
  { label: "Codes left", value: codesLeft.value.toLocaleString(), warn: codesLeft.value === 0 },
  { label: session.value.status === "upcoming" ? "Starts in" : "Time left", value: timeLeft.value, warn: false },
]);
</script>

<template>
  <div class="flex w-full flex-col items-center gap-5 text-center">
    <h1 class="text-3xl sm:text-5xl font-bold">{{ session.name }}</h1>

    <template v-if="showQr">
      <p class="text-lg sm:text-2xl text-muted">Scan the QR code to get your codes</p>
      <RewardsSessionQr :session-id="id" :interval="session.qrInterval" :static-qr="session.staticQr" size="xl" />
    </template>
    <UEmpty
      v-else-if="session.status === 'paused'"
      icon="i-lucide-pause"
      title="Paused"
      description="Codes are handed out again in a moment."
      variant="naked"
      size="xl"
    />
    <UEmpty
      v-else-if="session.status === 'upcoming'"
      icon="i-lucide-calendar-clock"
      title="Starting soon"
      variant="naked"
      size="xl"
    >
      <template #description>The QR code shows up <LocalTime :value="session.startsAt" format="relative" />.</template>
    </UEmpty>
    <UEmpty v-else icon="i-lucide-party-popper" title="This session is over" description="Thanks for coming!" variant="naked" size="xl" />

    <div v-if="showStats && session.status !== 'ended'" class="flex w-full max-w-3xl flex-col gap-3 print:hidden">
      <div class="grid grid-cols-3 gap-3">
        <div v-for="tile in tiles" :key="tile.label" class="rounded-lg bg-elevated/60 px-3 py-2 ring-1 ring-default">
          <p class="text-xs sm:text-sm text-muted">{{ tile.label }}</p>
          <p class="text-2xl sm:text-3xl font-bold tabular-nums" :class="tile.warn ? 'text-error' : ''">{{ tile.value }}</p>
        </div>
      </div>
      <div v-if="rewards.length > 1" class="flex flex-wrap justify-center gap-2">
        <UBadge v-for="reward in rewards" :key="reward.id" color="neutral" variant="subtle" size="lg">
          {{ reward.name }} · <span class="tabular-nums">{{ reward.codesLeft.toLocaleString() }}</span> left
        </UBadge>
      </div>
    </div>

    <div class="flex gap-2 print:hidden">
      <UButton :icon="isFullscreen ? 'i-lucide-minimize' : 'i-lucide-maximize'" :label="isFullscreen ? 'Exit full screen' : 'Full screen'" color="neutral" variant="outline" @click="toggle" />
      <RewardsSessionPause v-if="session.status !== 'ended'" :session-id="id" :paused="session.status === 'paused'" @changed="refresh()" />
      <RewardsSessionExtend :session-id="id" :ended="session.status === 'ended'" @extended="refresh()" />
      <UButton
        v-if="session.status !== 'ended'"
        :icon="showStats ? 'i-lucide-eye-off' : 'i-lucide-chart-no-axes-column'"
        :label="showStats ? 'Hide stats' : 'Show stats'"
        color="neutral"
        variant="outline"
        @click="showStats = !showStats"
      />
      <UButton v-if="session.staticQr && showQr" icon="i-lucide-printer" label="Print" color="neutral" variant="outline" :to="`/rewards/sessions/${id}/print`" target="_blank" />
    </div>
  </div>
</template>

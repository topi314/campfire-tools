<script setup lang="ts">
import type { ClubSummary } from "~/types/clubs";
import type { Reward } from "~/types/rewards";
import type { HandoutSessionDetail, HandoutSessionForm } from "~/types/sessions";
import type { ToolClubEvents } from "~/types/tools";

// RewardsSessionForm creates a hand-out session, or edits the one in detail. It sends the body to submit; the page
// saves it. A new session runs for a duration from its start, an edited one has a start and an end.
const props = defineProps<{
  detail?: HandoutSessionDetail;
  // presetReward is a reward to pick at the start, like from "Start session" on a reward.
  presetReward?: number;
  saving: boolean;
  submitLabel: string;
  submitIcon: string;
  cancelTo: string;
}>();
const emit = defineEmits<{ submit: [body: Record<string, unknown>] }>();

const editing = computed(() => !!props.detail);
const session = computed(() => props.detail?.session);

// Archived rewards come too, for the ones a session has already; new picks are only from the others.
const { data: rewards, status } = await useAsyncData("session-rewards", () => api<Reward[]>("/rewards", { query: { archived: "true" } }), {
  default: () => [],
  lazy: true,
});

function codesLeftText(left: number): string {
  return left === 1 ? "1 code left" : `${left.toLocaleString()} codes left`;
}

function expired(reward: Reward): boolean {
  return !!reward.expiresAt && new Date(reward.expiresAt).getTime() <= Date.now();
}

// Rewards with codes left that didn't expire can be handed out. The ones a session has already stay, to remove them.
const usable = computed(() =>
  rewards.value.filter(
    (reward) => (!reward.archived && !expired(reward) && reward.redeemedCodes < reward.totalCodes) || props.detail?.rewards.some((r) => r.id === reward.id),
  ),
);

// Rewards of the session that aren't on the list anymore, like one that isn't shared with the user now. They are
// listed too, so they can be unticked; the session can't be saved with them.
const unreachable = computed(() =>
  status.value === "success" ? (props.detail?.rewards ?? []).filter((reward) => !rewards.value.some((r) => r.id === reward.id)) : [],
);

// The clubs to pick from, the pinned ones first.
const { data: clubs, status: clubsStatus } = await useAsyncData("session-clubs", () => api<ClubSummary[]>("/clubs"), { default: () => [], lazy: true });
const clubItems = computed(() => [
  { label: "No club", value: "none", icon: "i-lucide-circle-off" },
  ...clubs.value.map((club) => ({ label: club.name, value: club.id, avatar: { src: club.avatarUrl || "/default.png", alt: club.name } })),
]);

const recognizeItems = [
  {
    label: "Device and fingerprint",
    value: "both",
    description: "Clearing the browser, a private window or a made-up tag don't get anyone more codes. The strictest.",
  },
  {
    label: "Device, fingerprint as fallback",
    value: "device",
    description: "Each browser counts by its own tag; the fingerprint only for private windows. Identical phones on the same Wi-Fi can't be mixed up.",
  },
  {
    label: "Fingerprint only",
    value: "fingerprint",
    description: "Only the traits of the device and its network count, not what the browser kept.",
  },
];

const askNameItems = [
  { label: "No", value: "no" },
  { label: "Optional", value: "optional" },
  { label: "Required", value: "required" },
];

const durations = [
  { label: "15 minutes", value: 15 },
  { label: "30 minutes", value: 30 },
  { label: "1 hour", value: 60 },
  { label: "2 hours", value: 120 },
  { label: "4 hours", value: 240 },
  { label: "8 hours", value: 480 },
  { label: "1 day", value: 1440 },
  { label: "3 days", value: 4320 },
  { label: "7 days", value: 10080 },
];

const qrModes = [
  { label: "Changing", value: "changing", description: "A new link every few seconds, so photos of the QR code stop working soon. Show it on a screen." },
  { label: "Static", value: "static", description: "The QR code never changes, so it can be printed or shared. Anyone with it can claim codes." },
];

const form = reactive<HandoutSessionForm>(
  props.detail
    ? {
        name: props.detail.session.name,
        clubId: props.detail.session.clubId ?? "",
        askName: props.detail.session.askName,
        maxPerAddress: props.detail.session.maxPerAddress,
        recognize: props.detail.session.recognize,
        eventId: props.detail.session.eventId ?? "",
        followEvent: props.detail.session.followEvent,
        rewards: props.detail.rewards.map((r) => ({ rewardId: r.id, codesPerPerson: r.codesPerPerson })),
        startsAt: null,
        duration: 60,
        staticQr: props.detail.session.staticQr,
        qrInterval: props.detail.session.qrInterval,
        qrValid: props.detail.session.qrValid,
      }
    : {
        name: "",
        clubId: "",
        askName: "optional",
        maxPerAddress: 20,
        recognize: "both",
        eventId: "",
        followEvent: true,
        rewards: props.presetReward ? [{ rewardId: props.presetReward, codesPerPerson: 1 }] : [],
        startsAt: null,
        duration: 60,
        staticQr: false,
        qrInterval: 10,
        qrValid: 120,
      },
);

// A new session starts with the first pinned club, like the other forms, until the user picks one themselves.
const { clubs: pinnedClubs } = usePinnedClubs();
let clubDefaulted = !!props.detail;
watch(
  () => pinnedClubs.value[0]?.id,
  (first) => {
    if (clubDefaulted || !first) return;
    clubDefaulted = true;
    if (!form.clubId && !form.eventId) form.clubId = first;
  },
  { immediate: true },
);

// The menu can't have an empty value, so no club is "none" there.
const clubChoice = computed({
  get: () => form.clubId || "none",
  set: (value: string) => (form.clubId = value === "none" ? "" : value),
});

// The events of the club that haven't ended, the next first. The event of the session stays on the list, so it shows.
const { formatTime } = useTimeFormat();
const { data: clubEvents, status: eventsStatus } = await useAsyncData(
  () => `session-club-events-${form.clubId}`,
  async () => (form.clubId ? (await api<ToolClubEvents>(`/clubs/${form.clubId}/event-options`)).events : []),
  { default: () => [], lazy: true, watch: [() => form.clubId] },
);
const upcomingEvents = computed(() => {
  const now = Date.now();
  const list = clubEvents.value
    .filter((event) => new Date(event.endTime).getTime() > now || event.id === form.eventId)
    .map((event) => ({ id: event.id, name: event.name, time: event.time, endTime: event.endTime, coverPhotoUrl: event.coverPhotoUrl }));
  const current = props.detail?.event;
  if (current && current.id === form.eventId && !list.some((event) => event.id === current.id)) list.push({ ...current, coverPhotoUrl: "" });
  return list.sort((a, b) => new Date(a.time).getTime() - new Date(b.time).getTime());
});
const eventItems = computed(() => [
  { label: "No event", value: "none", icon: "i-lucide-circle-off" },
  ...upcomingEvents.value.map((event) => ({
    label: event.name,
    value: event.id,
    suffix: formatTime(new Date(event.time), "datetime"),
    // The cover photo of the event, like the pictures of the clubs in the club menu.
    ...(event.coverPhotoUrl ? { avatar: { src: event.coverPhotoUrl, alt: event.name } } : { icon: "i-lucide-calendar" }),
  })),
]);
const event = computed(() => upcomingEvents.value.find((e) => e.id === form.eventId) ?? null);
// The menu can't have an empty value, so no event is "none" there. Picking one names the session after it if it has
// no name yet.
const eventChoice = computed({
  get: () => form.eventId || "none",
  set: (value: string) => {
    form.eventId = value === "none" ? "" : value;
    if (event.value && !form.name.trim()) form.name = event.value.name;
  },
});
// Another club has other events.
watch(
  () => form.clubId,
  (now, before) => {
    if (before !== undefined && now !== before) form.eventId = "";
  },
);
// With an event to follow, its times are the session's and the inputs for them go.
const followingEvent = computed(() => !!form.eventId && form.followEvent);

const qrMode = computed({
  get: () => (form.staticQr ? "static" : "changing"),
  set: (value: string) => (form.staticQr = value === "static"),
});
// A printed QR code stops working when the session switches to the changing one.
const leavingStatic = computed(() => !!session.value?.staticQr && !form.staticQr);

// A new session starts right away, or at the time of the input on this device.
const startLater = ref(false);
// The start and the end as datetime-local inputs on this device. Editing shows both; a new session only the start.
const startsAt = ref(dateTimeInputValue(session.value ? new Date(session.value.startsAt) : new Date(Date.now() + 60 * 60 * 1000)));
const endsAt = ref(session.value ? dateTimeInputValue(new Date(session.value.endsAt)) : "");
// The inputs only have minutes, the stored times have seconds. An end that wasn't touched is sent as stored, so saving
// doesn't move it, or fail on an ended session.
const initialEndsAt = endsAt.value;
const initialStartsAt = startsAt.value;
// The start only moves until the session started.
const startLocked = computed(() => !!session.value && session.value.status !== "upcoming");

function picked(id: number) {
  return form.rewards.find((r) => r.rewardId === id);
}

function toggleReward(id: number, on: boolean | "indeterminate") {
  form.rewards = form.rewards.filter((r) => r.rewardId !== id);
  if (on === true) form.rewards.push({ rewardId: id, codesPerPerson: 1 });
}

const valid = computed(
  () =>
    (form.name.trim() || form.eventId) &&
    form.rewards.length &&
    form.rewards.every((r) => r.codesPerPerson >= 1) &&
    (followingEvent.value || (editing.value ? startsAt.value && endsAt.value : !startLater.value || startsAt.value)),
);

function submit() {
  form.followEvent = followingEvent.value;
  if (editing.value) {
    emit("submit", {
      ...form,
      startsAt: startLocked.value || startsAt.value === initialStartsAt ? session.value!.startsAt : new Date(startsAt.value).toISOString(),
      endsAt: endsAt.value === initialEndsAt ? session.value!.endsAt : new Date(endsAt.value).toISOString(),
    });
    return;
  }
  emit("submit", { ...form, startsAt: startLater.value && startsAt.value ? new Date(startsAt.value).toISOString() : null });
}
</script>

<template>
  <form class="flex flex-col gap-4" @submit.prevent="submit">
    <UCard :ui="{ body: 'flex flex-col gap-5' }">
      <UFormField
        label="Name"
        :required="!form.eventId"
        :hint="form.eventId ? 'Optional' : undefined"
        :help="form.eventId ? 'People see it when they scan the QR code. Leave it empty to use the name of the event.' : 'People see it when they scan the QR code.'"
      >
        <UInput v-model="form.name" :placeholder="event?.name || 'Community Day meetup'" class="w-full" :required="!form.eventId" :autofocus="!editing" />
      </UFormField>

      <UFormField label="Club" hint="Optional" help="Its picture goes in the middle of the QR code, ours without a club.">
        <USelectMenu
          v-model="clubChoice"
          :items="clubItems"
          value-key="value"
          :loading="clubsStatus === 'pending'"
          placeholder="No club"
          :search-input="{ placeholder: 'Search clubs…' }"
          virtualize
          class="w-full sm:w-80"
        />
      </UFormField>

      <UFormField
        v-if="form.clubId"
        label="Event"
        hint="Optional"
        help="The event of the club the codes are for. Picking one takes its times, and its name when the session has none."
      >
        <div class="flex flex-col gap-3">
          <USelectMenu
            v-model="eventChoice"
            :items="eventItems"
            value-key="value"
            :loading="eventsStatus === 'pending'"
            placeholder="No event"
            :search-input="{ placeholder: 'Search events…' }"
            class="w-full sm:w-96"
          >
            <template #item-trailing="{ item }">
              <span v-if="'suffix' in item" class="text-xs text-muted">{{ item.suffix }}</span>
            </template>
          </USelectMenu>
          <USwitch
            v-if="form.eventId"
            v-model="form.followEvent"
            label="Follow the event's times"
            description="The session starts and ends with the event, also when its times change in Campfire. Extending or stopping the session ends this."
          />
        </div>
      </UFormField>

      <UFormField label="Ask for Trainername" help="Shown with each claim, so you know who got which codes.">
        <UTabs v-model="form.askName" :items="askNameItems" :content="false" size="sm" class="w-full sm:w-80" />
      </UFormField>

      <UFormField
        label="Max per network"
        help="How many people on the same internet connection can get codes, so nobody collects more by switching browsers. On mobile data everyone has their own; raise it for venue Wi-Fi. 0 for no limit."
      >
        <UInputNumber v-model="form.maxPerAddress" :min="0" :max="10000" class="w-32" />
      </UFormField>

      <UFormField label="Recognize people by" help="How the claim page knows someone got codes already, to show them the same ones instead of new ones.">
        <URadioGroup v-model="form.recognize" :items="recognizeItems" />
      </UFormField>

      <UFormField
        label="Rewards"
        required
        :help="
          editing
            ? 'Changes count for the people who claim from now on. Codes people got already stay theirs.'
            : 'Each person gets codes of every reward you pick, as many as you set for it.'
        "
      >
        <div v-if="status === 'pending' && !rewards.length" class="flex flex-col gap-2">
          <USkeleton v-for="i in 3" :key="i" class="h-6 w-64" />
        </div>
        <UEmpty
          v-else-if="!usable.length && !unreachable.length"
          icon="i-lucide-gift"
          title="No rewards with codes left"
          description="Create a reward or add codes to one first."
          :actions="[{ label: 'Rewards', icon: 'i-lucide-gift', to: '/rewards' }]"
          variant="naked"
          size="sm"
        />
        <div v-else class="flex flex-col divide-y divide-default">
          <div v-for="reward in usable" :key="reward.id" class="flex flex-wrap items-center justify-between gap-x-4 gap-y-2 py-2.5 first:pt-0 last:pb-0">
            <UCheckbox :id="`session-reward-${reward.id}`" :model-value="!!picked(reward.id)" :label="reward.name" @update:model-value="toggleReward(reward.id, $event)">
              <template #description>
                <span class="tabular">{{ codesLeftText(reward.totalCodes - reward.redeemedCodes) }}</span>
                <template v-if="reward.expiresAt"> · {{ expired(reward) ? "expired" : "expires" }} <LocalTime :value="reward.expiresAt" format="precise" /></template>
                <template v-if="reward.archived"> · archived, nobody gets its codes</template>
              </template>
            </UCheckbox>
            <div v-if="picked(reward.id)" class="flex items-center gap-2 ms-6 sm:ms-0">
              <UInputNumber v-model="picked(reward.id)!.codesPerPerson" :min="1" :max="100" size="sm" class="w-28" :aria-label="`Codes of ${reward.name} per person`" />
              <span class="text-sm text-muted">per person</span>
            </div>
          </div>
          <div v-for="reward in unreachable" :key="reward.id" class="flex items-center py-2.5 last:pb-0">
            <UCheckbox
              :id="`session-reward-${reward.id}`"
              :model-value="!!picked(reward.id)"
              :label="reward.name"
              description="No longer shared with you. Untick it to save."
              :ui="{ description: 'text-warning' }"
              @update:model-value="toggleReward(reward.id, $event)"
            />
          </div>
        </div>
      </UFormField>
    </UCard>

    <UCard :ui="{ body: 'flex flex-col gap-5' }">
      <div v-if="followingEvent && event" class="flex flex-col gap-1 text-sm">
        <span class="font-medium">Times of the event</span>
        <span class="text-muted">
          <LocalTime :value="event.time" /> – <LocalTime :value="event.endTime" />
        </span>
      </div>
      <template v-else-if="editing">
        <div class="grid gap-5 sm:grid-cols-2">
          <UFormField label="Starts" :help="startLocked ? 'It started already.' : undefined">
            <UInput v-model="startsAt" type="datetime-local" class="w-full" :disabled="startLocked" required />
          </UFormField>
          <UFormField label="Ends" help="After this, nobody can claim codes anymore. At most 7 days after the start.">
            <UInput v-model="endsAt" type="datetime-local" class="w-full" required />
          </UFormField>
        </div>
      </template>
      <template v-else>
        <UFormField label="Start">
          <div class="flex flex-col gap-3">
            <USwitch v-model="startLater" label="Start later" description="Create it now to print its QR code, people can claim codes once it started." />
            <UInput v-if="startLater" v-model="startsAt" type="datetime-local" class="w-full sm:w-64" required />
          </div>
        </UFormField>

        <UFormField label="Runs for" required help="After this, nobody can claim codes anymore. You can stop it earlier.">
          <USelect v-model="form.duration" :items="durations" class="w-full sm:w-48" />
        </UFormField>
      </template>
    </UCard>

    <UCard :ui="{ body: 'flex flex-col gap-5' }">
      <UFormField label="QR code">
        <URadioGroup v-model="qrMode" :items="qrModes" />
      </UFormField>

      <UAlert
        v-if="leavingStatic"
        color="warning"
        variant="subtle"
        icon="i-lucide-triangle-alert"
        title="Printed QR codes stop working"
        description="The QR code of this session is static now. After the switch, only the changing one in present mode works."
      />

      <div v-if="!form.staticQr" class="grid gap-5 sm:grid-cols-2">
        <UFormField label="Changes every" help="Seconds until the QR code shows a new link.">
          <UInputNumber v-model="form.qrInterval" :min="5" :max="300" :step="5" class="w-32" />
        </UFormField>
        <UFormField label="Links work for" help="Seconds a link works after it was shown, time to load the page.">
          <UInputNumber v-model="form.qrValid" :min="form.qrInterval" :max="3600" :step="10" class="w-32" />
        </UFormField>
      </div>
    </UCard>

    <div class="flex justify-end gap-2">
      <UButton :to="cancelTo" label="Cancel" color="neutral" variant="ghost" />
      <UButton type="submit" :label="submitLabel" :icon="submitIcon" :loading="saving" :disabled="!valid" />
    </div>
  </form>
</template>

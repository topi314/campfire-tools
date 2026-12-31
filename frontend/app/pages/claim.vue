<script setup lang="ts">
import en from "~/lang/redeem/en";
import type { Claim } from "~/types/sessions";

// The page behind the QR codes of hand-out sessions. People open it on their phones, so it stays short and big.
definePageMeta({ layout: "public" });
const { t, formatDateTime } = useRedeemText();
useHead({ title: () => t("pageClaim") });

// The device tag tells the session who got codes already. The server keeps it in a cookie too, so it survives when
// one of them is cleared.
const TAG_KEY = "campfire-tools-device-tag";

const route = useRoute();
// code is the session's token, with the signature of the moment the changing QR code showed it.
const code = computed(() => (typeof route.query.code === "string" ? route.query.code : ""));

const data = ref<Claim | null>(null);
const state = ref<"loading" | "ready" | "missing" | "error">("loading");
const username = ref("");
// visit is the stamp the status of the link gave; a claim brings it along.
const visit = ref("");
const claiming = ref(false);
const claimError = ref("");

function readTag(): string {
  try {
    return localStorage.getItem(TAG_KEY) ?? "";
  } catch {
    return "";
  }
}

// The Trainername is kept on the device too, so the next session doesn't ask for it again.
const NAME_KEY = "campfire-tools-trainername";

function readName(): string {
  try {
    return localStorage.getItem(NAME_KEY) ?? "";
  } catch {
    return "";
  }
}

function keepName(name: string) {
  try {
    localStorage.setItem(NAME_KEY, name);
  } catch {
    // Storage is blocked; the server still knows it by the device tag.
  }
}

function keepTag(tag: string) {
  try {
    if (tag) localStorage.setItem(TAG_KEY, tag);
  } catch {
    // Storage is blocked, the cookie has to do.
  }
}

// fingerprint lists traits of the device that a private window keeps, so people who come back in one, or with cleared
// storage, get the codes they got before instead of new ones. Pixel data of canvases is left out on purpose: Safari and
// Firefox blur it in private windows.
function fingerprint(): string {
  const nav = navigator as Navigator & { deviceMemory?: number };
  const locale = Intl.DateTimeFormat().resolvedOptions();
  return JSON.stringify([
    screen.width,
    screen.height,
    screen.availWidth,
    screen.availHeight,
    screen.colorDepth,
    window.devicePixelRatio,
    locale.timeZone,
    locale.locale,
    locale.calendar,
    locale.numberingSystem,
    nav.hardwareConcurrency ?? 0,
    nav.deviceMemory ?? 0,
    nav.maxTouchPoints ?? 0,
    nav.platform,
    nav.vendor,
    nav.languages?.join(",") ?? nav.language,
    graphics(),
    fonts(),
  ]);
}

// graphics is the graphics chip the browser reports, the same in a private window.
function graphics(): string {
  try {
    const gl = document.createElement("canvas").getContext("webgl");
    if (!gl) return "";
    const info = gl.getExtension("WEBGL_debug_renderer_info");
    return info ? `${gl.getParameter(info.UNMASKED_VENDOR_WEBGL)}|${gl.getParameter(info.UNMASKED_RENDERER_WEBGL)}` : `${gl.getParameter(gl.VENDOR)}|${gl.getParameter(gl.RENDERER)}`;
  } catch {
    return "";
  }
}

// fonts tells which of a few common fonts the device has, by the width of a text in them. Widths of text aren't blurred
// like pixels.
function fonts(): string {
  try {
    const context = document.createElement("canvas").getContext("2d");
    if (!context) return "";
    const text = "mmmmmmmmmmlli10";
    const width = (font: string) => {
      context.font = `72px ${font}`;
      return Math.round(context.measureText(text).width);
    };
    return ["Arial", "Helvetica Neue", "Roboto", "Segoe UI", "Noto Sans", "SF Pro Text", "Samsung Sans", "Calibri", "Courier New", "Georgia"]
      .map((font) => width(`"${font}", monospace`))
      .join(",");
  } catch {
    return "";
  }
}

function body() {
  return { tag: readTag(), fingerprint: fingerprint(), username: username.value, visit: visit.value };
}

async function load() {
  if (!code.value) {
    state.value = "missing";
    return;
  }
  state.value = "loading";
  try {
    data.value = await api<Claim>(`/claim/${encodeURIComponent(code.value)}/status`, { method: "POST", body: body() });
    keepTag(data.value.tag);
    visit.value = data.value.visit;
    // Without a name to ask for, or with the one the device gave before, there is nothing to tap: the codes come right
    // away. The page keeps loading until then.
    const { claim: got, linkValid, session, knownName } = data.value;
    const name = readName() || knownName;
    if (!got && linkValid && session.status === "active" && (session.askName === "no" || name)) {
      if (session.askName !== "no") username.value = name;
      await claim();
    }
    state.value = "ready";
  } catch (error) {
    state.value = errorStatus(error) === 404 ? "missing" : "error";
  }
}

// claimErrorText is the error of a claim in the language of the page: the server names its text with key.
function claimErrorText(error: unknown): string {
  const key = ((error as { data?: { key?: unknown } } | undefined)?.data?.key ?? "") as string;
  return key in en ? t(key as RedeemTextKey) : t("errFailed");
}

async function claim() {
  claiming.value = true;
  claimError.value = "";
  try {
    data.value = await api<Claim>(`/claim/${encodeURIComponent(code.value)}`, { method: "POST", body: body() });
    keepTag(data.value.tag);
    if (data.value.claim?.username) keepName(data.value.claim.username);
  } catch (error) {
    claimError.value = claimErrorText(error);
  } finally {
    claiming.value = false;
  }
}

onMounted(load);

const session = computed(() => data.value?.session);
const codes = computed(() => data.value?.claim?.codes ?? []);
// The codes of one reward are shown together, under its name.
const groups = computed(() => {
  const byReward = new Map<string, { name: string; codes: { code: string; storeUrl: string }[] }>();
  for (const code of codes.value) {
    const group = byReward.get(code.reward.name) ?? { name: code.reward.name, codes: [] };
    group.codes.push({ code: code.code, storeUrl: code.storeUrl });
    byReward.set(code.reward.name, group);
  }
  return [...byReward.values()];
});
</script>

<template>
  <div class="flex w-full max-w-md flex-col items-center gap-3">
    <UCard class="w-full max-w-md" :ui="{ body: 'flex flex-col items-center gap-6 p-6 sm:p-8 text-center' }">
      <template v-if="state === 'loading'">
        <USkeleton class="size-14 rounded-full" />
        <USkeleton class="h-7 w-56" />
        <USkeleton class="h-16 w-full" />
        <USkeleton class="h-12 w-full" />
      </template>

      <template v-else-if="state === 'missing'">
        <div class="flex size-14 items-center justify-center rounded-full bg-error/10">
          <UIcon name="i-lucide-link-2-off" class="size-7 text-error" />
        </div>
        <div class="flex flex-col gap-2">
          <h1 class="text-xl font-semibold">{{ t("badClaimTitle") }}</h1>
          <p class="text-muted">{{ t("bad") }}</p>
        </div>
      </template>

      <template v-else-if="state === 'error' || !session">
        <div class="flex size-14 items-center justify-center rounded-full bg-error/10">
          <UIcon name="i-lucide-cloud-off" class="size-7 text-error" />
        </div>
        <div class="flex flex-col gap-2">
          <h1 class="text-xl font-semibold">{{ t("wrongTitle") }}</h1>
          <p class="text-muted">{{ t("wrong") }}</p>
        </div>
        <UButton :label="t('tryAgain')" icon="i-lucide-refresh-cw" color="neutral" variant="outline" @click="load" />
      </template>

      <!-- They got their codes: the same ones every time they come back. -->
      <template v-else-if="data?.claim">
        <div class="flex size-14 items-center justify-center rounded-full bg-primary/10">
          <UIcon name="i-lucide-gift" class="size-7 text-primary" />
        </div>
        <div class="flex flex-col gap-2">
          <h1 class="text-2xl font-bold">{{ data.claim.username ? t("congratulationsName", { name: data.claim.username }) : t("congratulations") }}</h1>
          <p class="text-muted">{{ t(codes.length === 1 ? "earnedOneAt" : "earnedAt", { session: session.name }) }}</p>
        </div>

        <RewardsRedeemGroup v-for="group in groups" :key="group.name" :label="group.name" :codes="group.codes" />

        <p class="text-xs text-dimmed">{{ t("sameCodes") }}</p>
      </template>

      <template v-else-if="session.status === 'upcoming'">
        <div class="flex size-14 items-center justify-center rounded-full bg-info/10">
          <UIcon name="i-lucide-calendar-clock" class="size-7 text-info" />
        </div>
        <div class="flex flex-col gap-2">
          <h1 class="text-xl font-semibold">{{ t("soonTitle", { session: session.name }) }}</h1>
          <p class="text-muted">{{ t("soon", { time: formatDateTime(session.startsAt) }) }}</p>
        </div>
        <UButton :label="t('checkAgain')" icon="i-lucide-refresh-cw" color="neutral" variant="outline" @click="load" />
      </template>

      <template v-else-if="session.status === 'paused'">
        <div class="flex size-14 items-center justify-center rounded-full bg-warning/10">
          <UIcon name="i-lucide-pause" class="size-7 text-warning" />
        </div>
        <div class="flex flex-col gap-2">
          <h1 class="text-xl font-semibold">{{ t("pausedTitle", { session: session.name }) }}</h1>
          <p class="text-muted">{{ t("paused") }}</p>
        </div>
        <UButton :label="t('checkAgain')" icon="i-lucide-refresh-cw" color="neutral" variant="outline" @click="load" />
      </template>

      <template v-else-if="session.status === 'ended'">
        <div class="flex size-14 items-center justify-center rounded-full bg-elevated">
          <UIcon name="i-lucide-circle-stop" class="size-7 text-muted" />
        </div>
        <div class="flex flex-col gap-2">
          <h1 class="text-xl font-semibold">{{ t("overTitle", { session: session.name }) }}</h1>
          <p class="text-muted">{{ t("over") }}</p>
        </div>
      </template>

      <template v-else-if="!data?.linkValid">
        <div class="flex size-14 items-center justify-center rounded-full bg-warning/10">
          <UIcon name="i-lucide-scan-line" class="size-7 text-warning" />
        </div>
        <div class="flex flex-col gap-2">
          <h1 class="text-xl font-semibold">{{ t("expiredTitle") }}</h1>
          <p class="text-muted">{{ t("expired", { session: session.name }) }}</p>
        </div>
      </template>

      <template v-else>
        <div class="flex size-14 items-center justify-center rounded-full bg-primary/10">
          <UIcon name="i-lucide-gift" class="size-7 text-primary" />
        </div>
        <div class="flex flex-col gap-2">
          <h1 class="text-2xl font-bold">{{ session.name }}</h1>
          <p class="text-muted">{{ t("youGet") }}</p>
          <ul class="flex flex-col gap-1">
            <li v-for="reward in session.rewards" :key="reward.name" class="font-medium">
              <span class="tabular-nums text-primary">{{ reward.codesPerPerson ?? 1 }}×</span> {{ reward.name }}
            </li>
          </ul>
        </div>

        <form class="flex w-full flex-col gap-3" @submit.prevent="claim">
          <UFormField
            v-if="session.askName !== 'no'"
            :label="t('trainerName')"
            :hint="session.askName === 'optional' ? t('optional') : undefined"
            :required="session.askName === 'required'"
            class="text-left"
          >
            <UInput
              v-model="username"
  :placeholder="t('trainerNamePlaceholder')"
              maxlength="100"
              size="lg"
              class="w-full"
              autocomplete="nickname"
              :required="session.askName === 'required'"
            />
          </UFormField>
          <UButton
            type="submit"
  :label="t('getCodes')"
            icon="i-lucide-gift"
            size="xl"
            block
            :loading="claiming"
            :disabled="session.askName === 'required' && !username.trim()"
          />
          <UAlert v-if="claimError" color="error" variant="subtle" icon="i-lucide-circle-alert" :description="claimError" />
        </form>
      </template>
    </UCard>
    <RewardsRedeemLanguage />
  </div>
</template>

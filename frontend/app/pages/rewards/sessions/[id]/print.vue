<script setup lang="ts">
import type { HandoutSessionDetail, HandoutSessionLink } from "~/types/sessions";

// The printable poster of a session with a static QR code: an A4 page with the club, the name, the QR code, its link,
// what people get and when. It prints by itself once the QR code is there; the buttons on screen don't print.
definePageMeta({ auth: true, layout: false });

const route = useRoute();
const id = computed(() => route.params.id as string);

const { data } = await useAsyncData(`session-print-${id.value}`, async () => {
  try {
    const [detail, link] = await Promise.all([
      api<HandoutSessionDetail>(`/handout-sessions/${id.value}`),
      api<HandoutSessionLink>(`/handout-sessions/${id.value}/link`),
    ]);
    return { detail, link };
  } catch (error) {
    const code = errorStatus(error);
    throw createError({ statusCode: code || 500, statusMessage: code === 404 ? "Session not found" : errorMessage(error), fatal: true });
  }
});

const detail = computed(() => data.value!.detail);
const session = computed(() => detail.value.session);
const rewards = computed(() => detail.value.rewards.filter((r) => !r.expired && !r.unavailable));
useHead({
  title: () => `${session.value.name} – QR code`,
  // No margins, so browsers print no title, link or date in the corners; the poster keeps its own. It is in the head
  // only while this page is open, so other pages of the website keep printing as before. Firefox doesn't know named
  // pages, so it has to be the plain @page.
  style: [{ key: "poster-page", innerHTML: "@page { size: A4; margin: 0; }" }],
});

const { formatTime } = useTimeFormat();
// When the session runs, with the day once when it starts and ends on the same one.
const when = computed(() => {
  const start = new Date(session.value.startsAt);
  const end = new Date(session.value.endsAt);
  if (formatTime(start, "date") === formatTime(end, "date")) {
    return `${formatTime(start, "date")}, ${formatTime(start, "time")} – ${formatTime(end, "time")}`;
  }
  return `${formatTime(start, "datetime")} – ${formatTime(end, "datetime")}`;
});

function printPage() {
  window.print();
}

// The picture of the QR code has to be there before printing.
const printed = ref(false);
function onQrLoad() {
  if (printed.value || !session.value.staticQr) return;
  printed.value = true;
  setTimeout(printPage, 150);
}
</script>

<template>
  <div class="min-h-dvh bg-neutral-200 py-8 print:min-h-0 print:bg-white print:p-0">
    <div class="mx-auto mb-4 flex w-[210mm] max-w-full justify-between gap-2 px-2 print:hidden">
      <UButton :to="`/rewards/sessions/${id}`" icon="i-lucide-arrow-left" label="Back" color="neutral" variant="ghost" />
      <UButton icon="i-lucide-printer" label="Print" :disabled="!session.staticQr" @click="printPage" />
    </div>

    <UAlert
      v-if="!session.staticQr"
      class="mx-auto mb-4 w-[210mm] max-w-full print:hidden"
      color="warning"
      variant="subtle"
      icon="i-lucide-triangle-alert"
      title="This session has a changing QR code"
      description="A printed one would stop working after a few minutes. Switch the session to a static QR code to print it."
    />

    <!-- The poster has fixed colours, so it looks the same printed whatever the theme of the website. -->
    <article
      v-else
      class="poster mx-auto flex h-[297mm] w-[210mm] flex-col items-center bg-white px-[18mm] py-[16mm] text-center text-neutral-900 shadow-xl print:shadow-none"
    >
      <header class="flex items-center gap-3">
        <template v-if="detail.club">
          <img :src="detail.club.avatarUrl || '/default.png'" alt="" class="size-12 rounded-full object-cover" />
          <span class="text-xl font-semibold">{{ detail.club.name }}</span>
        </template>
        <template v-else>
          <img src="/favicon.svg" alt="" class="size-10" />
          <span class="text-xl font-semibold">Campfire Tools</span>
        </template>
      </header>

      <h1 class="mt-[12mm] text-[34pt] leading-tight font-bold break-words">{{ session.name }}</h1>
      <p class="mt-[3mm] text-[16pt] text-neutral-600">Scan the QR code to get your codes</p>

      <img :src="data!.link.qrUrl" alt="QR code" class="mt-[9mm] size-[118mm]" @load="onQrLoad" />

      <p class="mt-[4mm] font-mono text-[11pt] text-neutral-600 break-all">{{ data!.link.url }}</p>

      <section v-if="rewards.length" class="mt-[9mm] flex flex-col items-center gap-[3mm]">
        <p class="text-[11pt] font-medium tracking-wider text-neutral-500 uppercase">Everyone gets</p>
        <ul class="flex flex-wrap justify-center gap-[3mm]">
          <li v-for="reward in rewards" :key="reward.id" class="rounded-full border border-neutral-300 px-[5mm] py-[1.5mm] text-[13pt]">
            <span class="font-bold tabular-nums">{{ reward.codesPerPerson }}×</span> {{ reward.name }}
          </li>
        </ul>
      </section>

      <footer class="mt-auto flex w-full items-end justify-between gap-4 border-t border-neutral-200 pt-[4mm] text-[10pt] text-neutral-500">
        <span class="text-left">{{ when }}</span>
        <span v-if="detail.club" class="flex items-center gap-1.5"><img src="/favicon.svg" alt="" class="size-4" /> Campfire Tools</span>
      </footer>
    </article>
  </div>
</template>

<style>
@media print {
  html,
  body {
    background: white !important;
    margin: 0 !important;
  }
  /* A hair shorter than the page, so rounding never pushes anything onto a second one. */
  .poster {
    height: 296mm !important;
    overflow: hidden;
    break-inside: avoid;
    break-after: avoid;
    -webkit-print-color-adjust: exact;
    print-color-adjust: exact;
  }
}
</style>

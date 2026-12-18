<script setup lang="ts">
// Stats shows what the slides of a saved Wrapped say as normal text, next to the video. A click on a title plays its
// slide.
import type { WrappedProject, WrappedSlide } from "~/types/wrapped";
import { titleCase } from "~/wrapped/engine/draw.js";
import { direction, language, monthLetters, number, plural, t } from "~/wrapped/engine/i18n.js";

const props = defineProps<{
  project: WrappedProject;
  slides: WrappedSlide[];
}>();

const emit = defineEmits<{ play: [index: number] }>();

// Slides that only make sense in the video.
const ONLY_VIDEO = ["intro", "text", "photo", "teaser", "place", "summary"];
// The general numbers come first, the rest has the order of the video.
const FIRST = ["stats", "growth"];
const KINDS = ["stats", "growth", "months", "newbies", "ranked", "podium", "member"];
// The colors of the medals for first, second and third place.
const MEDALS = ["text-amber-400", "text-zinc-400", "text-orange-600"];

// The slides are built by the engine, so their fields are only known by kind.
// eslint-disable-next-line @typescript-eslint/no-explicit-any
type Card = Record<string, any> & { id: string; kind: string; index: number };

// readable turns the capitals of the slides into normal text.
const readable = (text: unknown) => {
  const str = String(text ?? "");
  return str === str.toUpperCase() ? titleCase(str) : str;
};

// merge puts slides that belong together into one, like the parts of a long ranking.
function merge(slides: WrappedSlide[]): Card[] {
  const cards = new Map<string, Card & { parts: WrappedSlide[] }>();
  slides.forEach((slide, index) => {
    if (ONLY_VIDEO.includes(slide.kind) || !KINDS.includes(slide.kind)) {
      return;
    }
    const card = cards.get(slide.id);
    if (!card) {
      cards.set(slide.id, { ...slide, index, parts: [slide] });
      return;
    }
    card.parts.push(slide);
  });
  return [...cards.values()].map((card) => {
    // Rankings count down in the video.
    const parts = card.parts.toSorted((a, b) => Number(a.first || 0) - Number(b.first || 0));
    // Which part it was doesn't matter anymore.
    return parts.length > 1 ? { ...card, subtitle: card.wholeSubtitle, items: parts.flatMap((part) => part.items as unknown[]) } : card;
  });
}

const cards = computed(() => {
  const rank = (card: Card) => (FIRST.includes(card.id) ? FIRST.indexOf(card.id) : FIRST.length);
  return merge(props.slides)
    .filter((card) => !(card.id in props.project.custom))
    .sort((a, b) => rank(a) - rank(b) || a.index - b.index);
});

// The language only changes together with the slides.
const lang = computed(() => (props.slides, language()));
const dir = computed(() => (props.slides, direction(t("events"))));

function monthBars(card: Card) {
  const months = card.months as number[];
  const most = Math.max(...months, 1);
  const letters = (card.letters as string[] | undefined) || monthLetters();
  return months.map((value, i) => ({
    height: `${Math.max((value / most) * 100, 2)}%`,
    best: [card.best].flat().includes(i),
    letter: letters[i],
    title: `${number(value)} ${readable(plural(value, card.unit || "checkIn"))}`,
  }));
}
</script>

<template>
  <div :lang="lang" :dir="dir" class="grid grid-cols-[repeat(auto-fill,minmax(15rem,1fr))] gap-3" aria-label="Numbers of the year">
    <UCard v-for="card in cards" :key="card.id" :ui="{ body: 'flex flex-col gap-3 p-4 sm:p-4' }">
      <button type="button" class="flex items-center gap-2 text-left font-semibold hover:text-primary" title="Play this slide" @click="emit('play', card.index)">
        <UIcon name="i-lucide-circle-play" class="size-4 shrink-0 text-dimmed" />
        <span>{{ readable(card.title) }}</span>
      </button>

      <dl v-if="card.kind === 'stats'" class="flex flex-col gap-1.5 text-sm">
        <div v-for="([label, value], i) in card.rows" :key="i" class="flex justify-between gap-3">
          <dt class="text-muted">{{ readable(label) }}</dt>
          <dd class="tabular font-medium">{{ value }}</dd>
        </div>
      </dl>

      <dl v-else-if="card.kind === 'growth'" class="flex flex-col gap-1.5 text-sm">
        <div v-for="(row, i) in card.rows" :key="i" class="flex justify-between gap-3">
          <dt class="text-muted">{{ readable(row.label) }}</dt>
          <dd class="flex items-baseline gap-2">
            <bdi dir="ltr" class="tabular font-medium" :class="row.pct >= 0 ? 'text-success' : 'text-error'">{{ `${row.pct >= 0 ? "+" : "-"}${Math.abs(row.pct)}%` }}</bdi>
            <span class="tabular text-xs text-dimmed">{{ row.from }} → {{ row.to }}</span>
          </dd>
        </div>
      </dl>

      <template v-else-if="card.kind === 'months'">
        <p class="text-sm">
          <strong>{{ readable(card.highlight) }}</strong>
          <span class="ms-1 text-muted">{{ readable(card.sub) }}</span>
        </p>
        <div class="grid h-28 items-end gap-1" :style="{ gridTemplateColumns: `repeat(${card.months.length}, 1fr)` }">
          <div v-for="(bar, i) in monthBars(card)" :key="i" class="flex h-full flex-col items-center gap-1">
            <div class="flex w-full flex-1 items-end">
              <span class="w-full rounded-t" :class="bar.best ? 'bg-primary' : 'bg-accented'" :style="{ height: bar.height }" :title="bar.title" />
            </div>
            <span class="text-xs text-dimmed">{{ bar.letter }}</span>
          </div>
        </div>
      </template>

      <template v-else-if="card.kind === 'newbies'">
        <div class="flex justify-between gap-3 text-sm">
          <span class="text-muted">{{ readable(card.numberLabel) }}</span>
          <span class="tabular font-medium">{{ number(card.number) + (card.suffix || "") }}</span>
        </div>
        <p v-if="card.sub" class="text-xs text-muted">{{ readable(card.sub) }}</p>
      </template>

      <p v-if="card.kind === 'ranked' && card.subtitle" class="text-xs text-muted">{{ readable(card.subtitle) }}</p>

      <component
        :is="card.kind === 'ranked' && card.ranks === false ? 'ul' : 'ol'"
        v-if="(card.kind === 'ranked' || card.kind === 'newbies') && card.items?.length"
        class="flex flex-col gap-1.5 text-sm"
      >
        <li v-for="(item, i) in card.items" :key="i" class="flex items-center justify-between gap-3">
          <span class="flex min-w-0 items-center gap-2">
            <span v-if="!(card.kind === 'ranked' && card.ranks === false)" class="tabular w-5 shrink-0 text-right text-xs text-dimmed">{{ Number(i) + 1 }}</span>
            <UAvatar v-if="item.image" :src="item.image" size="xs" loading="lazy" />
            <span class="truncate">
              {{ item.label }}
              <span v-if="item.value && item.unit && !item.onlyCheckIns" class="text-xs text-muted">{{ readable(item.unit) }}</span>
            </span>
          </span>
          <strong class="tabular shrink-0">{{ item.value || "" }}</strong>
        </li>
      </component>

      <template v-else-if="card.kind === 'podium'">
        <p v-if="card.message" class="text-sm">{{ card.message }}</p>
        <div v-for="(member, place) in card.members" :key="place" class="flex flex-col gap-1.5">
          <div class="flex items-center gap-2">
            <UIcon name="i-lucide-medal" :class="MEDALS[Number(place)]" class="size-5" />
            <UAvatar :src="member.avatar" size="sm" />
            <strong>{{ member.name }}</strong>
          </div>
          <dl class="flex flex-col gap-1 text-sm">
            <template v-for="(stat, i) in card.stats" :key="i">
              <div v-if="stat.values[place]" class="flex justify-between gap-3">
                <dt class="text-muted">{{ readable(stat.label) }}</dt>
                <dd class="tabular font-medium">{{ stat.values[place] }}</dd>
              </div>
            </template>
          </dl>
        </div>
      </template>

      <template v-else-if="card.kind === 'member'">
        <div class="flex items-center gap-2">
          <UAvatar :src="card.avatar" size="md" />
          <strong>{{ card.name }}</strong>
        </div>
        <p v-if="card.message" class="text-sm">{{ card.message }}</p>
        <dl class="flex flex-col gap-1 text-sm">
          <div v-for="(stat, i) in card.stats" :key="i" class="flex justify-between gap-3">
            <dt class="text-muted">{{ readable(stat.label) }}</dt>
            <dd class="tabular font-medium">{{ stat.value }}</dd>
          </div>
        </dl>
      </template>
    </UCard>
  </div>
</template>

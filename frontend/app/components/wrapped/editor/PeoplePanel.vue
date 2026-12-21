<script setup lang="ts">
// PeoplePanel picks the members of the year and the trainers who are left out of all numbers.
import type { WrappedCandidate } from "~/types/wrapped";
import { useEditor } from "~/wrapped/editor";
import { PLACES, REVEAL } from "~/wrapped/options";
import { MEMBER_STATS } from "~/wrapped/engine/slides.js";
import { MAX_MEMBERS } from "~/wrapped/engine/store.js";

const editor = useEditor();
const { project, data, memberStatus, excludedStatus, calculating } = editor;

const MEDALS = ["text-amber-400", "text-zinc-400", "text-orange-600"];

// The editor changes the project in place. Without a copy the member stays the same object, and nothing below updates.
const member = computed(() => ({ ...project.value.member }));
const picked = computed(() =>
  member.value.ids.map((id) => ({
    id,
    // Somebody who isn't in the numbers anymore can still be removed.
    person: data.value.candidates.find((c) => c.id === id) ?? ({ id, name: "Not in these numbers", checkIns: 0 } as WrappedCandidate),
    place: member.value.places[id] ?? 0,
  })),
);
const memberPeople = computed(() => data.value.candidates.filter((c) => c.checkIns > 0 && !member.value.ids.includes(c.id)));
const excludedPeople = computed(() => data.value.candidates.filter((c) => !project.value.excluded.some((m) => m.id === c.id)));

// The message is kept as typed, the project gets it without spaces around.
const message = ref(member.value.message);
watch(
  () => member.value.message,
  (value) => {
    if (value !== message.value.trim()) {
      message.value = value;
    }
  },
);
function setMessage(value: string) {
  message.value = value;
  editor.update((p) => {
    p.member.message = value.trim();
  });
}

function setStat(key: string, shown: boolean | "indeterminate") {
  editor.update((p) => {
    p.member.hidden[key] = shown !== true;
  });
  editor.showMember();
}

function setReveal(value: string) {
  editor.update((p) => {
    p.member.reveal = value === "design" ? "design" : "spotlight";
  });
  editor.playReveal();
}

function rankText(c: WrappedCandidate) {
  return c.checkIns ? `#${editor.memberRank(c)} · ${c.checkIns} ${c.checkIns === 1 ? "check-in" : "check-ins"}` : "only RSVPs";
}
</script>

<template>
  <div class="flex flex-col gap-8">
    <section class="flex flex-col gap-3">
      <div>
        <h3 class="flex items-center gap-2 font-medium"><UIcon name="i-lucide-trophy" class="size-4 text-primary" /> Member of the year</h3>
        <p class="text-sm text-muted">Pick up to three trainers. They get their own slides with their numbers, and with more than one there is a podium.</p>
      </div>

      <ol v-if="picked.length" class="flex flex-col gap-1.5" aria-label="Picked trainers" data-tour="member-picked">
        <li v-for="({ id, person, place }, i) in picked" :key="id" class="flex flex-wrap items-center gap-2 rounded-lg border border-default p-2">
          <UIcon name="i-lucide-medal" class="size-5 shrink-0" :class="MEDALS[place]" />
          <UAvatar :src="person.avatarURL || '/default_avatar.png'" :alt="person.name" size="sm" />
          <div class="flex min-w-0 flex-1 flex-col">
            <span class="truncate text-sm font-medium">{{ person.name }}</span>
            <span class="truncate text-xs text-muted">{{ person.username ? `${person.username} · ` : "" }}{{ rankText(person) }}</span>
          </div>
          <div class="flex items-center gap-1">
            <USelect
              v-if="picked.length > 1"
              :model-value="place"
              :items="PLACES"
              size="sm"
              class="w-28"
              :aria-label="`Place of ${person.name}`"
              @update:model-value="(v) => editor.setMemberPlace(id, Number(v))"
            />
            <UTooltip v-if="i > 0" text="One place up">
              <UButton icon="i-lucide-arrow-up" size="sm" color="neutral" variant="ghost" :aria-label="`Move ${person.name} one place up`" @click="editor.moveMemberUp(i)" />
            </UTooltip>
            <UButton
              icon="i-lucide-x"
              size="sm"
              color="neutral"
              variant="ghost"
              :aria-label="`Remove ${person.name}`"
              @click="editor.setMembers(member.ids.filter((other) => other !== id))"
            />
          </div>
        </li>
      </ol>

      <UFormField v-if="member.ids.length < MAX_MEMBERS" :label="member.ids.length ? `Add another trainer (up to ${MAX_MEMBERS})` : 'Trainer'" data-tour="member">
        <WrappedEditorPersonPicker
          :people="memberPeople"
          :empty="`No trainer with this name checked in during ${data.year}.`"
          @pick="(c) => editor.setMembers([...member.ids, c.id])"
        />
      </UFormField>
      <p v-if="memberStatus" class="text-sm text-muted" role="status">{{ memberStatus }}</p>

      <UFormField label="Personal message" hint="Optional">
        <UTextarea
          :model-value="message"
          :rows="2"
          :maxlength="160"
          autoresize
          placeholder="Thanks for always being there for the new players!"
          class="w-full"
          @focus="editor.showMember()"
          @update:model-value="(v) => setMessage(String(v))"
        />
      </UFormField>
      <UFormField label="Reveal">
        <USelect :model-value="member.reveal" :items="REVEAL" class="w-full" @update:model-value="(v) => setReveal(String(v))" />
      </UFormField>
      <fieldset class="flex flex-col gap-1.5">
        <legend class="mb-1 text-sm font-medium">Numbers on their slides</legend>
        <div class="grid grid-cols-2 gap-1.5">
          <UCheckbox
            v-for="[key, label] in MEMBER_STATS"
            :key="key"
            :model-value="!member.hidden[key]"
            :label="label"
            size="sm"
            @update:model-value="(v) => setStat(key, v)"
          />
        </div>
      </fieldset>
    </section>

    <USeparator />

    <section class="flex flex-col gap-3">
      <div>
        <h3 class="flex items-center gap-2 font-medium">
          <UIcon name="i-lucide-user-x" class="size-4 text-primary" /> Leave out trainers
          <UBadge v-if="project.excluded.length" :label="String(project.excluded.length)" size="sm" color="neutral" variant="subtle" />
        </h3>
        <p class="text-sm text-muted">For second accounts, for example. They count nowhere: not in the lists, the totals or the check-ins of a meet.</p>
      </div>
      <WrappedEditorPersonPicker
        :people="excludedPeople"
        :empty="`No trainer with this name in ${data.year}.`"
        @pick="(c) => editor.setExcluded([...project.excluded, { id: c.id, name: c.name }])"
      />
      <ul v-if="project.excluded.length" class="flex flex-col gap-1">
        <li v-for="m in project.excluded" :key="m.id" class="flex items-center justify-between gap-2 rounded-md px-2 py-1 hover:bg-elevated/50">
          <span class="truncate text-sm">{{ m.name }}</span>
          <UButton
            label="Count again"
            size="xs"
            color="neutral"
            variant="outline"
            @click="editor.setExcluded(project.excluded.filter((other) => other.id !== m.id))"
          />
        </li>
      </ul>
      <p v-if="calculating" class="flex items-center gap-1.5 text-sm text-muted" role="status">
        <UIcon name="i-lucide-loader-circle" class="size-4 animate-spin" /> Calculating…
      </p>
      <p v-else-if="excludedStatus" class="text-sm text-error" role="status">{{ excludedStatus }}</p>
    </section>
  </div>
</template>

<script setup lang="ts">
import type { EventLookup } from "~/types/tools";

useHead({ title: "Event lookup" });

const route = useRoute();
const input = ref(typeof route.query.event === "string" ? route.query.event : "");
const looking = ref(false);
const failure = ref("");

async function lookUp() {
  let value = input.value.trim();
  if (!value) return;
  failure.value = "";
  // Plain ids open the event page right away; links are resolved first.
  if (/^[\w-]+$/.test(value)) {
    await navigateTo(`/lookup/${encodeURIComponent(value)}`);
    return;
  }
  if (!/^https?:\/\//i.test(value)) value = `https://${value}`;
  looking.value = true;
  try {
    const result = await api<EventLookup>("/lookup", { query: { event: value } });
    await navigateTo(`/lookup/${result.event.id}`);
  } catch (error) {
    failure.value = errorMessage(error);
  } finally {
    looking.value = false;
  }
}
</script>

<template>
  <AppPage title="Event lookup" icon="i-lucide-search" narrow>
    <UCard>
      <template #header>
        <h2 class="font-semibold">Look up an event</h2>
        <p class="text-sm text-muted">See who accepted and checked in to any Campfire event. No login needed.</p>
      </template>
      <form class="flex flex-col gap-3 sm:flex-row sm:items-start" @submit.prevent="lookUp">
        <UFormField :error="failure || undefined" class="flex-1">
          <UInput v-model="input" icon="i-lucide-link" placeholder="https://cmpf.re/… or an event id" size="lg" class="w-full" autofocus />
        </UFormField>
        <UButton type="submit" label="Show" icon="i-lucide-arrow-right" trailing size="lg" :loading="looking" :disabled="!input.trim()" />
      </form>
    </UCard>
  </AppPage>
</template>

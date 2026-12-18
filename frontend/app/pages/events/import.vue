<script setup lang="ts">
import type { EventImportResult } from "~/types/clubs";

definePageMeta({ auth: true });
useHead({ title: "Import events" });

const route = useRoute();
const toast = useToast();

const events = ref(typeof route.query.events === "string" ? route.query.events : "");
const importing = ref(false);
const failure = ref("");
const result = ref<EventImportResult | null>(null);

const count = computed(() => events.value.split(/[\s,;]+/).filter(Boolean).length);

async function submit() {
  importing.value = true;
  failure.value = "";
  result.value = null;
  try {
    result.value = await api<EventImportResult>("/events/import", { method: "POST", body: { events: events.value } });
    toast.add({ title: `${countLabel(result.value.imported, "event")} imported`, icon: "i-lucide-check", color: "success" });
    events.value = "";
  } catch (err) {
    failure.value = errorMessage(err);
  } finally {
    importing.value = false;
  }
}
</script>

<template>
  <AppPage title="Import events" icon="i-lucide-calendar-plus" narrow>
    <template #leading>
      <UButton to="/clubs" icon="i-lucide-arrow-left" color="neutral" variant="ghost" aria-label="Back to clubs" />
    </template>

    <UCard>
      <template #header>
        <h2 class="font-semibold">Campfire events</h2>
        <p class="text-sm text-muted">
          Paste the links or IDs of up to 50 events, one per line. Their club and members are imported with them, and events that are already
          tracked are updated.
        </p>
      </template>

      <form class="flex flex-col gap-4" @submit.prevent="submit">
        <UFormField label="Event links" :hint="count ? countLabel(count, 'event') : undefined" :error="failure ? true : undefined">
          <UTextarea v-model="events" :rows="8" autoresize :maxrows="20" placeholder="https://cmpf.re/…&#10;https://cmpf.re/…" class="w-full font-mono text-sm" required />
        </UFormField>

        <UAlert v-if="failure" color="error" variant="subtle" icon="i-lucide-circle-alert" title="Nothing was imported" :description="failure" class="whitespace-pre-line" />

        <UAlert
          v-if="result"
          color="success"
          variant="subtle"
          icon="i-lucide-circle-check"
          :title="`${countLabel(result.imported, 'event')} imported`"
          :description="result.warnings.join('\n') || undefined"
          class="whitespace-pre-line"
        />

        <div class="flex justify-end">
          <UButton type="submit" label="Import" icon="i-lucide-download" :loading="importing" :disabled="!count" />
        </div>
      </form>
    </UCard>
  </AppPage>
</template>

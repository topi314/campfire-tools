<script setup lang="ts">
import type { EventResync } from "~/types/admin";

// AdminEvents fixes outdated event categories and runs the event resync, which imports meetups that are missing.
const props = defineProps<{ outdatedCategories: number; resync: EventResync }>();
const emit = defineEmits<{ changed: [] }>();

const toast = useToast();
const confirm = useConfirm();

const fixing = ref(false);
const resyncBusy = ref(false);

// The resync runs in the background, so its progress is polled while it runs.
const status = ref<EventResync>(props.resync);
watch(
  () => props.resync,
  (value) => (status.value = value),
);

usePolling(async () => {
  if (!status.value.running) return;
  try {
    const next = await api<EventResync>("/admin/event-resync");
    const finished = status.value.running && !next.running;
    status.value = next;
    if (finished) emit("changed");
  } catch {
    // The next poll tries again.
  }
}, 3000);

async function fixCategories() {
  const ok = await confirm({
    title: `Update the category of ${props.outdatedCategories.toLocaleString()} events?`,
    description: "Categories that were picked by hand stay as they are.",
    confirmLabel: "Update categories",
  });
  if (!ok) return;
  fixing.value = true;
  try {
    const res = await api<{ updated: number }>("/admin/event-categories/fix", { method: "POST" });
    toast.add({ title: `Updated the category of ${res.updated.toLocaleString()} events`, icon: "i-lucide-check", color: "success" });
    emit("changed");
  } catch (error) {
    toast.add({ title: "Could not update the categories", description: errorMessage(error), color: "error" });
  } finally {
    fixing.value = false;
  }
}

async function startResync() {
  const ok = await confirm({
    title: "Start the event resync?",
    description: "It goes through all clubs with auto import on, one after another, and can take a long time.",
    confirmLabel: "Start resync",
  });
  if (!ok) return;
  resyncBusy.value = true;
  try {
    status.value = await api<EventResync>("/admin/event-resync", { method: "POST" });
    toast.add({ title: "Event resync started", icon: "i-lucide-check", color: "success" });
  } catch (error) {
    toast.add({ title: "Could not start the resync", description: errorMessage(error), color: "error" });
  } finally {
    resyncBusy.value = false;
  }
}

async function stopResync() {
  const ok = await confirm({
    title: "Stop the event resync?",
    description: "It stops after the club it is working on. Events imported so far stay.",
    confirmLabel: "Stop resync",
    danger: true,
  });
  if (!ok) return;
  resyncBusy.value = true;
  try {
    status.value = await api<EventResync>("/admin/event-resync/stop", { method: "POST" });
  } catch (error) {
    toast.add({ title: "Could not stop the resync", description: errorMessage(error), color: "error" });
  } finally {
    resyncBusy.value = false;
  }
}

const stats = computed(() => [
  { label: "Clubs", value: `${status.value.clubsDone.toLocaleString()} / ${status.value.clubs.toLocaleString()}`, icon: "i-lucide-tent" },
  { label: "Meetups checked", value: status.value.checked, icon: "i-lucide-search-check" },
  { label: "Missing", value: status.value.missing, icon: "i-lucide-circle-help" },
  { label: "Imported", value: status.value.imported, icon: "i-lucide-download" },
  { label: "Failed", value: status.value.failed, icon: "i-lucide-circle-x" },
]);
</script>

<template>
  <div class="flex flex-col gap-4">
    <UCard>
      <template #header>
        <div class="flex items-center gap-2">
          <UIcon name="i-lucide-tags" class="size-5 text-muted" />
          <h2 class="font-semibold">Event categories</h2>
        </div>
      </template>
      <div class="flex flex-col sm:flex-row sm:items-center gap-4">
        <p class="flex-1 text-sm text-muted">
          <template v-if="outdatedCategories">
            <span class="font-semibold text-default tabular">{{ outdatedCategories.toLocaleString() }}</span>
            {{ outdatedCategories === 1 ? "event is" : "events are" }} stored with an outdated category: their Campfire live event was
            linked after the import, or their category is new. Categories picked by hand stay.
          </template>
          <template v-else>The categories of all events are up to date.</template>
        </p>
        <UButton label="Update categories" icon="i-lucide-wand-sparkles" :loading="fixing" :disabled="!outdatedCategories" @click="fixCategories" />
      </div>
    </UCard>

    <UCard>
      <template #header>
        <div class="flex flex-wrap items-center gap-2">
          <UIcon name="i-lucide-calendar-sync" class="size-5 text-muted" />
          <h2 class="font-semibold">Event resync</h2>
          <UBadge v-if="status.running" :label="status.stopping ? 'Stopping' : 'Running'" :color="status.stopping ? 'warning' : 'primary'" variant="subtle" class="ms-auto" />
        </div>
      </template>

      <div class="flex flex-col gap-4">
        <p class="text-sm text-muted">
          Goes through all clubs with auto import on, one after another, slowly, and imports every past and upcoming meetup that isn't
          stored yet.
        </p>

        <template v-if="status.running || status.startedAt">
          <div class="flex flex-col gap-1.5">
            <div class="flex flex-wrap items-baseline justify-between gap-2 text-sm">
              <span v-if="status.running" class="text-muted">
                <template v-if="status.stopping">Stopping…</template>
                <template v-else>
                  Running since <LocalTime :value="status.startedAt" format="relative" /><template v-if="status.currentClub">, now at <span class="font-medium text-default">{{ status.currentClub }}</span></template>
                </template>
              </span>
              <span v-else class="text-muted">Last resync finished <LocalTime :value="status.finishedAt" format="relative" /></span>
            </div>
            <UProgress
              :model-value="status.clubsDone"
              :max="Math.max(status.clubs, 1)"
              size="sm"
              :color="status.running ? 'primary' : 'success'"
              :animation="status.running ? 'carousel' : undefined"
            />
          </div>

          <div class="grid grid-cols-2 sm:grid-cols-5 gap-3">
            <StatTile v-for="stat in stats" :key="stat.label" :label="stat.label" :value="stat.value" :icon="stat.icon" />
          </div>
        </template>

        <UAlert v-if="status.lastError" color="error" variant="subtle" icon="i-lucide-circle-alert" title="Last error" :description="status.lastError" />

        <div class="flex justify-end">
          <UButton
            v-if="status.running"
            label="Stop resync"
            icon="i-lucide-square"
            color="error"
            variant="soft"
            :loading="resyncBusy"
            :disabled="status.stopping"
            @click="stopResync"
          />
          <UButton v-else label="Start resync" icon="i-lucide-play" :loading="resyncBusy" @click="startResync" />
        </div>
      </div>
    </UCard>
  </div>
</template>

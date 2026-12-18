<script setup lang="ts">
import type { ClubDetail } from "~/types/clubs";

// The settings tab of a club. Pinning lives in the top bar of the club, so this is about the club itself.
definePageMeta({ auth: true });

const route = useRoute();
const toast = useToast();
const club = inject(clubKey, ref(null));
const clubId = computed(() => String(route.params.id));

const saving = ref(false);
async function setAutoEventImport(value: boolean) {
  saving.value = true;
  try {
    club.value = await api<ClubDetail>(`/clubs/${clubId.value}`, { method: "PATCH", body: { autoEventImport: value } });
    toast.add({ title: value ? "Auto event import is on" : "Auto event import is off", icon: "i-lucide-check", color: "success" });
  } catch (err) {
    toast.add({ title: "Could not save the setting", description: errorMessage(err), color: "error" });
  } finally {
    saving.value = false;
  }
}
</script>

<template>
  <div class="flex max-w-3xl flex-col gap-6">
    <UCard v-if="club">
      <template #header>
        <h2 class="font-semibold">Event import</h2>
        <p class="text-sm text-muted">How new events of this club get into the tracker.</p>
      </template>
      <div class="flex flex-col gap-4">
        <USwitch
          :model-value="club.autoEventImport"
          :loading="saving"
          label="Auto event import"
          description="Import new and updated events of this club regularly. Without it, events only come in when someone imports or refreshes them."
          @update:model-value="setAutoEventImport"
        />
        <p v-if="club.autoEventImport" class="text-sm text-muted">
          Last auto import: <LocalTime :value="club.lastAutoEventImportedAt" format="relative" />
        </p>
        <UAlert
          v-if="club.unavailableAt"
          color="warning"
          variant="subtle"
          icon="i-lucide-triangle-alert"
          title="Campfire no longer returns this club"
          description="Auto import skips it until the club is imported again."
        />
      </div>
    </UCard>
  </div>
</template>

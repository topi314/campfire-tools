<script setup lang="ts">
import type { HourCycle, Settings, Theme, TimeZoneGroup } from "~/types/me";

definePageMeta({ auth: true });
useHead({ title: "Settings" });

const toast = useToast();
const { user, settings, setSettings } = useAuth();

const { data: zoneGroups } = await useAsyncData("timezones", () => api<TimeZoneGroup[]>("/settings/timezones"), { default: () => [] });

const form = reactive<Settings>({ ...settings.value });

// Selects can't have an empty value, which means "like this device" in the settings.
const DEVICE = "device";
const timezone = computed({
  get: () => form.timezone || DEVICE,
  set: (value: string) => (form.timezone = value === DEVICE ? "" : value),
});
const hourCycle = computed({
  get: () => form.hourCycle || DEVICE,
  set: (value: string) => (form.hourCycle = value === DEVICE ? "" : (value as HourCycle)),
});
const saving = ref(false);

const zoneItems = computed(() => [
  [{ label: "Like this device", value: DEVICE }],
  ...zoneGroups.value.map((group) => group.zones.map((zone) => ({ label: group.name === zone.label ? zone.label : `${zone.label} (${group.name})`, value: zone.id }))),
]);

const hourItems: { label: string; value: HourCycle | typeof DEVICE }[] = [
  { label: "Like this device", value: DEVICE },
  { label: "24-hour (18:00)", value: "h23" },
  { label: "12-hour (6:00 PM)", value: "h12" },
];

const themeItems: { label: string; value: Theme; icon: string }[] = [
  { label: "System", value: "system", icon: "i-lucide-monitor" },
  { label: "Light", value: "light", icon: "i-lucide-sun" },
  { label: "Dark", value: "dark", icon: "i-lucide-moon" },
];

const dirty = computed(() => JSON.stringify(form) !== JSON.stringify(settings.value));

// The preview shows the settings in the form before they are saved.
const { formatTime } = useTimeFormat(() => form);
const preview = computed(() => formatTime(new Date(), "datetime"));

async function save() {
  saving.value = true;
  try {
    const saved = await api<Settings>("/settings", { method: "PUT", body: form });
    setSettings(saved);
    toast.add({ title: "Settings saved", icon: "i-lucide-check", color: "success" });
  } catch (error) {
    toast.add({ title: "Could not save settings", description: errorMessage(error), color: "error" });
  } finally {
    saving.value = false;
  }
}
</script>

<template>
  <AppPage title="Settings" icon="i-lucide-settings" narrow>
    <UCard>
      <div class="flex items-center gap-4">
        <UAvatar :src="user?.avatarUrl || '/default_avatar.png'" :alt="user?.displayName" size="xl" />
        <div class="min-w-0">
          <p class="font-semibold truncate">{{ user?.displayName }}</p>
          <p class="text-sm text-muted truncate">@{{ user?.username }}</p>
        </div>
      </div>
    </UCard>

    <UCard>
      <template #header>
        <h2 class="font-semibold">Display</h2>
        <p class="text-sm text-muted">Saved with your account, so they apply on all your devices.</p>
      </template>

      <form class="flex flex-col gap-5" @submit.prevent="save">
        <UFormField label="Theme">
          <div class="flex gap-2">
            <UButton
              v-for="item in themeItems"
              :key="item.value"
              :label="item.label"
              :icon="item.icon"
              :variant="form.theme === item.value ? 'solid' : 'outline'"
              :color="form.theme === item.value ? 'primary' : 'neutral'"
              @click="form.theme = item.value"
            />
          </div>
        </UFormField>

        <UFormField label="Time zone" help="Times of events are shown in this time zone.">
          <USelectMenu v-model="timezone" :items="zoneItems" value-key="value" class="w-full sm:w-72" :search-input="{ placeholder: 'Search time zones…' }" />
        </UFormField>

        <UFormField label="Clock">
          <USelect v-model="hourCycle" :items="hourItems" class="w-full sm:w-72" />
        </UFormField>

        <p class="text-sm text-muted">
          Right now: <span class="font-medium text-default tabular">{{ preview }}</span>
        </p>

        <div class="flex justify-end">
          <UButton type="submit" label="Save" :loading="saving" :disabled="!dirty" />
        </div>
      </form>
    </UCard>
  </AppPage>
</template>

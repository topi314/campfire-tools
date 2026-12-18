<script setup lang="ts">
import type { TabsItem } from "@nuxt/ui";
import type { Admin } from "~/types/admin";

definePageMeta({ admin: true });
useHead({ title: "Admin" });

const route = useRoute();
const router = useRouter();

const { data, error, refresh } = await useAsyncData("admin", () => api<Admin>("/admin"));

const activeTokens = computed(() => data.value?.apiTokens.filter((t) => !t.revokedAt).length ?? 0);

const tabs = computed<TabsItem[]>(() => [
  { label: "API tokens", icon: "i-lucide-key-round", value: "api-tokens", slot: "api-tokens" as const, badge: activeTokens.value || undefined },
  { label: "Whitelist", icon: "i-lucide-user-check", value: "whitelist", slot: "whitelist" as const, badge: data.value?.whitelist.length || undefined },
  { label: "Events", icon: "i-lucide-calendar-sync", value: "events", slot: "events" as const, badge: data.value?.outdatedCategories || undefined },
  { label: "Campfire tokens", icon: "i-lucide-flame", value: "campfire-tokens", slot: "campfire-tokens" as const },
]);

// The open tab is kept in the URL, so a reload stays on it.
const tab = computed({
  get: () => (tabs.value.some((t) => t.value === route.query.tab) ? (route.query.tab as string) : "api-tokens"),
  set: (value: string | number) => router.replace({ query: { ...route.query, tab: value === "api-tokens" ? undefined : String(value) } }),
});
</script>

<template>
  <AppPage title="Admin" icon="i-lucide-shield">
    <UAlert v-if="error || !data" color="error" variant="subtle" icon="i-lucide-circle-alert" title="Could not load the admin page" :description="errorMessage(error)" />

    <UTabs v-else v-model="tab" :items="tabs" variant="link" class="w-full" :ui="{ list: 'overflow-x-auto overflow-y-hidden', content: 'pt-4' }">
      <template #api-tokens>
        <AdminApiTokens :tokens="data.apiTokens" :require-token="data.apiRequireToken" @changed="refresh" />
      </template>
      <template #whitelist>
        <AdminWhitelist :users="data.whitelist" @changed="refresh" />
      </template>
      <template #events>
        <AdminEvents :outdated-categories="data.outdatedCategories" :resync="data.resync" @changed="refresh" />
      </template>
      <template #campfire-tokens>
        <AdminCampfireTokens :tokens="data.campfireTokens" @changed="refresh" />
      </template>
    </UTabs>
  </AppPage>
</template>

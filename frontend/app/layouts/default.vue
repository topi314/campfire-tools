<script setup lang="ts">
import type { DropdownMenuItem } from "@nuxt/ui";
import type { ClubSummary } from "~/types/clubs";

const route = useRoute();
const isDev = import.meta.dev;
const colorMode = useColorMode();
const { user, logout } = useAuth();
const { tools, tracker, more } = useNavigation();
const { clubs: pinned, refresh: refreshPinned } = usePinnedClubs();

const sidebarOpen = ref(false);
const collapsed = ref(false);

watch(user, () => refreshPinned(), { immediate: true });

const pinnedItems = computed(() =>
  pinned.value.map((club) => ({
    label: club.name,
    avatar: { src: club.avatarUrl || undefined, alt: club.name, size: "2xs" as const },
    to: `/clubs/${club.id}`,
  })),
);

// All clubs for the search, A to Z. They load the first time the search opens.
const searchOpen = ref(false);
const searchTerm = ref("");
const allClubs = ref<ClubSummary[] | null>(null);
const loadingClubs = ref(false);
watch(searchOpen, async (open) => {
  if (!open || allClubs.value || loadingClubs.value || !user.value) return;
  loadingClubs.value = true;
  try {
    allClubs.value = await api<ClubSummary[]>("/clubs");
  } catch {
    allClubs.value = null;
  } finally {
    loadingClubs.value = false;
  }
});
const clubItems = computed(() =>
  allClubs.value
    ? allClubs.value
        .filter((club) => !pinned.value.some((p) => p.id === club.id))
        .sort((a, b) => compareClubNames(a.name, b.name))
        .map((club) => ({
          label: club.name,
          avatar: { src: club.avatarUrl || undefined, alt: club.name, size: "2xs" as const },
          to: `/clubs/${club.id}`,
        }))
    : [],
);

const searchGroups = computed(() => [
  {
    id: "pages",
    label: "Go to",
    items: [...tools.value, ...tracker.value, ...more.value].map((item) => ({ label: String(item.label), icon: item.icon, to: item.to })),
  },
  {
    id: "pinned",
    label: "Pinned clubs",
    items: pinnedItems.value,
  },
  {
    id: "clubs",
    label: "All clubs",
    items: clubItems.value,
  },
]);

const themeItems = computed(() =>
  (["system", "light", "dark"] as const).map((mode) => ({
    label: mode[0]!.toUpperCase() + mode.slice(1),
    icon: mode === "system" ? "i-lucide-monitor" : mode === "light" ? "i-lucide-sun" : "i-lucide-moon",
    type: "checkbox" as const,
    checked: colorMode.preference === mode,
    onSelect: (e: Event) => {
      e.preventDefault();
      colorMode.preference = mode;
    },
  })),
);

const userItems = computed<DropdownMenuItem[][]>(() => [
  [{ type: "label", label: user.value?.displayName, avatar: { src: user.value?.avatarUrl || "/default_avatar.png" } }],
  [
    { label: "Settings", icon: "i-lucide-settings", to: "/settings" },
    { label: "Theme", icon: "i-lucide-palette", children: themeItems.value },
  ],
  [{ label: "Log out", icon: "i-lucide-log-out", onSelect: () => logout() }],
]);
</script>

<template>
  <UDashboardGroup unit="rem" storage="local" storage-key="campfire-tools-dashboard">
    <UDashboardSidebar
      id="main"
      v-model:open="sidebarOpen"
      v-model:collapsed="collapsed"
      collapsible
      resizable
      :default-size="15"
      :min-size="12"
      :max-size="22"
      class="bg-elevated/25"
      :ui="{ footer: 'lg:border-t lg:border-default' }"
    >
      <template #header="{ collapsed: isCollapsed }">
        <NuxtLink to="/" class="flex items-center gap-2 min-w-0">
          <img src="/favicon.svg" alt="" class="size-7 shrink-0" />
          <span v-if="!isCollapsed" class="font-semibold truncate">Campfire Tools</span>
        </NuxtLink>
      </template>

      <template #default="{ collapsed: isCollapsed }">
        <UDashboardSearchButton :collapsed="isCollapsed" class="bg-transparent ring-default" />

        <UNavigationMenu :collapsed="isCollapsed" :items="[{ label: 'Home', icon: 'i-lucide-house', to: '/' }]" orientation="vertical" tooltip />

        <PinnedClubsNav :collapsed="isCollapsed" />

        <p v-if="!isCollapsed" class="px-2.5 pt-2 text-xs font-medium text-dimmed">Tools</p>
        <UNavigationMenu :collapsed="isCollapsed" :items="tools" orientation="vertical" tooltip />

        <template v-if="tracker.length">
          <p v-if="!isCollapsed" class="px-2.5 pt-2 text-xs font-medium text-dimmed">Tracker</p>
          <UNavigationMenu :collapsed="isCollapsed" :items="tracker" orientation="vertical" tooltip />
        </template>

        <UNavigationMenu :collapsed="isCollapsed" :items="more" orientation="vertical" tooltip class="mt-auto" />
      </template>

      <template #footer="{ collapsed: isCollapsed }">
        <UDropdownMenu v-if="user" :items="userItems" :content="{ align: 'center', collisionPadding: 12 }" :ui="{ content: 'w-(--reka-dropdown-menu-trigger-width) min-w-48' }">
          <UButton
            :avatar="{ src: user.avatarUrl || '/default_avatar.png', alt: user.displayName }"
            :label="isCollapsed ? undefined : user.displayName"
            :trailing-icon="isCollapsed ? undefined : 'i-lucide-chevrons-up-down'"
            color="neutral"
            variant="ghost"
            block
            :square="isCollapsed"
            class="data-[state=open]:bg-elevated"
            :ui="{ trailingIcon: 'text-dimmed' }"
          />
        </UDropdownMenu>
        <div v-else class="flex w-full flex-col gap-2">
          <UButton
            :to="loginURL(route.fullPath)"
            external
            icon="i-simple-icons-discord"
            :label="isCollapsed ? undefined : 'Log in with Discord'"
            color="primary"
            variant="soft"
            block
            :square="isCollapsed"
          />
          <!-- Only on the dev server; the backend answers it when built with -tags dev and dev = true. -->
          <UButton
            v-if="isDev"
            :to="`/auth/dev-login?rd=${encodeURIComponent(route.fullPath)}`"
            external
            icon="i-lucide-wrench"
            :label="isCollapsed ? undefined : 'Dev login'"
            color="neutral"
            variant="outline"
            block
            :square="isCollapsed"
          />
        </div>
      </template>
    </UDashboardSidebar>

    <UDashboardSearch
      v-model:open="searchOpen"
      v-model:search-term="searchTerm"
      :groups="searchGroups"
      :loading="loadingClubs"
      :fuse="{ resultLimit: 1000 }"
      virtualize
      placeholder="Jump to a page or club…"
    />

    <slot />
  </UDashboardGroup>
</template>

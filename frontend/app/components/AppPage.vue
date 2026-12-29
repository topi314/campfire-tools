<script setup lang="ts">
import type { NavigationMenuItem } from "@nuxt/ui";

// AppPage is the frame of every page: a top bar with the title and actions, optional tabs, and the scrolling body.
defineProps<{
  title: string;
  icon?: string;
  // Tabs under the top bar, like the sections of a club.
  tabs?: NavigationMenuItem[];
  // A narrower body for forms and single things.
  narrow?: boolean;
  // A body exactly as tall as the screen leaves room for, so a child with flex-1 fills it without scrolling, like a map.
  fill?: boolean;
}>();
</script>

<template>
  <UDashboardPanel :id="title">
    <template #header>
      <UDashboardNavbar :title="title" :icon="icon" :ui="{ title: 'truncate' }">
        <template #leading>
          <UDashboardSidebarCollapse />
          <slot name="leading" />
        </template>
        <template #right>
          <slot name="actions" />
        </template>
      </UDashboardNavbar>
      <UDashboardToolbar v-if="tabs?.length" class="overflow-x-auto overflow-y-hidden">
        <UNavigationMenu :items="tabs" highlight class="-mx-1 flex-1" />
      </UDashboardToolbar>
      <slot name="toolbar" />
    </template>

    <template #body>
      <div :class="[narrow ? 'mx-auto w-full max-w-3xl' : 'w-full', fill && 'min-h-0 flex-1']" class="flex flex-col gap-6">
        <slot />
      </div>
    </template>
  </UDashboardPanel>
</template>

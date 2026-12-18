<script setup lang="ts">
definePageMeta({ layout: "public" });

const route = useRoute();
const { user } = useAuth();
const isDev = import.meta.dev;
const back = computed(() => {
  const rd = typeof route.query.rd === "string" ? route.query.rd : "/";
  return rd.startsWith("/") && !rd.startsWith("//") ? rd : "/";
});

// Logged-in visitors have nothing to do here.
watchEffect(() => {
  if (user.value) navigateTo(back.value, { replace: true });
});
</script>

<template>
  <UCard class="w-full max-w-sm" :ui="{ body: 'flex flex-col items-center gap-5 text-center sm:p-8' }">
    <img src="/campfire-tools-mini.png" alt="" class="size-14 rounded-xl" />
    <div>
      <h1 class="text-xl font-semibold">Log in to Campfire Tools</h1>
      <p class="mt-1 text-sm text-muted">The tracker is for members of the supported Discord servers.</p>
    </div>
    <UButton :to="loginURL(back)" external icon="i-simple-icons-discord" size="lg" block label="Log in with Discord" />
    <UButton
      v-if="isDev"
      :to="`/auth/dev-login?rd=${encodeURIComponent(back)}`"
      external
      icon="i-lucide-wrench"
      color="neutral"
      variant="outline"
      block
      label="Dev login (backend with -tags dev)"
    />
    <UButton to="/" variant="link" color="neutral" label="Continue without login" />
  </UCard>
</template>

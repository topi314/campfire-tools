<script setup lang="ts">
import type { MemberSearch } from "~/types/members";

definePageMeta({ auth: true });
useHead({ title: "Members" });

const route = useRoute();
const router = useRouter();

const search = ref(typeof route.query.q === "string" ? route.query.q : "");
// The search waits for a short pause in typing, and keeps its text in the URL.
const query = refDebounced(
  computed(() => search.value.trim()),
  350,
);
watch(query, (q) => router.replace({ query: { ...route.query, q: q || undefined } }));

const tooShort = computed(() => query.value.length < 2);

const { data, pending, error } = await useAsyncData(
  "member-search",
  () => (tooShort.value ? Promise.resolve<MemberSearch>({ members: [], limit: 100 }) : api<MemberSearch>("/members", { query: { q: query.value } })),
  { watch: [query] },
);
</script>

<template>
  <AppPage title="Members" icon="i-lucide-users" narrow>
    <UInput
      v-model="search"
      icon="i-lucide-search"
      placeholder="Username, display name or member ID"
      size="xl"
      autofocus
      :loading="pending && !tooShort"
      class="w-full"
      :ui="{ trailing: 'pe-1' }"
    >
      <template v-if="search" #trailing>
        <UButton icon="i-lucide-x" color="neutral" variant="link" aria-label="Clear search" @click="search = ''" />
      </template>
    </UInput>

    <UAlert v-if="error" color="error" variant="subtle" icon="i-lucide-circle-alert" title="Could not search" :description="errorMessage(error)" />

    <UEmpty
      v-else-if="tooShort"
      icon="i-lucide-user-search"
      title="Find a member"
      :description="query.length === 1 ? 'Type at least 2 characters.' : 'Search by username, display name or member ID to see the events they went to.'"
    />

    <UEmpty v-else-if="data && !data.members.length && !pending" icon="i-lucide-search-x" title="No members found" :description="`Nobody matches “${query}”.`" />

    <template v-else-if="data">
      <p class="text-sm text-muted tabular">
        {{ countLabel(data.members.length, "result") }}
        <template v-if="data.members.length >= data.limit"> · only the first {{ data.limit }} are shown, try a longer search</template>
      </p>
      <UCard :ui="{ body: 'p-0 sm:p-0' }">
        <ul class="divide-y divide-default">
          <li v-for="member in data.members" :key="member.id">
            <NuxtLink :to="`/members/${member.id}`" class="group flex items-center gap-3 px-4 py-2.5 hover:bg-elevated/60">
              <UAvatar :src="member.avatarUrl || '/default_avatar.png'" :alt="member.displayName" />
              <div class="min-w-0 flex-1">
                <div class="flex items-center gap-1">
                  <span class="truncate font-medium text-highlighted group-hover:text-primary">{{ member.displayName || member.username }}</span>
                  <ClubsCaBadge v-if="member.isCommunityAmbassador" />
                </div>
                <p v-if="member.username" class="truncate text-xs text-muted">@{{ member.username }}</p>
              </div>
              <UIcon name="i-lucide-chevron-right" class="size-4 text-dimmed" />
            </NuxtLink>
          </li>
        </ul>
      </UCard>
    </template>
  </AppPage>
</template>

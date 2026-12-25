<script setup lang="ts">
// ListPager is the footer of a long list: which rows are shown, how many are on a page, and the buttons to the other pages.
const props = defineProps<{ total: number }>();
const page = defineModel<number>("page", { required: true });

const size = usePageSize();
const sizes = PAGE_SIZES.map((value) => ({ value, label: String(value) }));

const from = computed(() => (page.value - 1) * size.value + 1);
const to = computed(() => Math.min(page.value * size.value, props.total));

// On phones everything has to fit in one row, so there are only the arrows. The shown rows tell where you are.
const narrow = useMediaQuery("(max-width: 639px)");
</script>

<template>
  <div v-if="total > PAGE_SIZES[0]!" class="flex items-center justify-between gap-2 border-t border-default px-3 py-2 sm:px-4">
    <div class="flex min-w-0 items-center gap-1 text-xs text-muted sm:text-sm">
      <USelect v-model="size" :items="sizes" size="sm" variant="ghost" class="shrink-0" :content="{ align: 'start' }" aria-label="Rows per page" title="Rows per page" />
      <span class="hidden whitespace-nowrap lg:inline">per page ·</span>
      <p class="truncate tabular">
        {{ from.toLocaleString() }}–{{ to.toLocaleString() }}<span class="hidden sm:inline"> of {{ total.toLocaleString() }}</span>
      </p>
    </div>
    <UPagination
      v-if="total > size"
      v-model:page="page"
      :total="total"
      :items-per-page="size"
      :sibling-count="narrow ? 0 : 1"
      :show-edges="!narrow"
      size="sm"
      class="shrink-0"
      :ui="{ item: 'hidden sm:block', ellipsis: 'hidden sm:block' }"
    />
  </div>
</template>

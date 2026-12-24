<script setup lang="ts">
// ListPager is the footer of a long list: which rows are shown, and the buttons to the other pages.
const props = defineProps<{ total: number }>();
const page = defineModel<number>("page", { required: true });

const from = computed(() => (page.value - 1) * LIST_PAGE_SIZE + 1);
const to = computed(() => Math.min(page.value * LIST_PAGE_SIZE, props.total));

// On phones only the current page fits between the arrows.
const narrow = useMediaQuery("(max-width: 639px)");
</script>

<template>
  <div v-if="total > LIST_PAGE_SIZE" class="flex flex-wrap items-center justify-between gap-3 border-t border-default px-4 py-3">
    <p class="text-sm text-muted tabular">{{ from.toLocaleString() }}–{{ to.toLocaleString() }} of {{ total.toLocaleString() }}</p>
    <UPagination v-model:page="page" :total="total" :items-per-page="LIST_PAGE_SIZE" :sibling-count="narrow ? 0 : 1" :show-edges="!narrow" size="sm" />
  </div>
</template>

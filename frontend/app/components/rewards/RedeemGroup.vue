<script setup lang="ts">
// RewardsRedeemGroup is the codes of one reward under its name.
const props = defineProps<{ label: string; codes: { code: string; storeUrl: string }[] }>();

// The count is a number with ×, which reads the same in every language.
const title = computed(() => (props.codes.length > 1 ? `${props.label} · ${props.codes.length}×` : props.label));
</script>

<template>
  <section class="flex w-full flex-col gap-2">
    <p class="text-xs font-medium uppercase tracking-wider text-dimmed">{{ title }}</p>
    <div class="flex flex-col gap-4">
      <RewardsRedeemCode v-for="code in codes" :key="code.code" :code="code.code" :store-url="code.storeUrl" />
    </div>
  </section>
</template>

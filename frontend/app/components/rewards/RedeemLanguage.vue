<script setup lang="ts">
import type { RedeemLanguage } from "~/lang/redeem/languages";

// RewardsRedeemLanguage picks the language of the pages behind the QR codes of rewards. It starts with the one of the
// browser; a choice is kept on the device.
const { t, language, setLanguage, languageItems } = useRedeemText();

const choice = computed({
  get: () => language.value,
  set: (value: RedeemLanguage) => setLanguage(value),
});
</script>

<template>
  <USelectMenu
    v-model="choice"
    :items="languageItems"
    value-key="value"
    icon="i-lucide-languages"
    color="neutral"
    variant="ghost"
    size="sm"
    :search-input="false"
    :aria-label="t('language')"
    :content="{ align: 'center' }"
    class="w-auto"
  />
</template>

<template>
  <span class="nv-logo" :class="{ 'nv-logo--compact': compact }">
    <span class="nv-logo__mark" aria-hidden="true">
      <svg viewBox="0 0 48 48" focusable="false">
        <path
          class="nv-logo__cloud"
          d="M15.2 35.5h19.1a9.2 9.2 0 0 0 1.1-18.3A13.1 13.1 0 0 0 10.2 20a8 8 0 0 0 5 15.5Z"
        />
        <path
          class="nv-logo__box"
          d="M17.5 25.5h13.2a2 2 0 0 1 2 2v9H15.5v-9a2 2 0 0 1 2-2Z"
        />
      </svg>
    </span>
    <span v-if="!compact" class="nv-logo__copy">
      <strong>{{ name }}</strong>
      <small v-if="tagline">{{ tagline }}</small>
    </span>
  </span>
</template>

<script setup lang="ts">
import { name as brandName } from "@/utils/constants";

withDefaults(
  defineProps<{
    compact?: boolean;
    tagline?: string;
    name?: string;
  }>(),
  { compact: false, tagline: "", name: brandName }
);
</script>

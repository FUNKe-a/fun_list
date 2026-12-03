<script setup>
// <ArrowIcon direction="left" /> or <ArrowIcon direction="right" />
// Sized in em, so it's as big as the text around it, and drawn in
// currentColor, so it's the same colour as that text.
defineProps({
  direction: { type: String, default: 'right' },
})
</script>

<template>
  <svg
    class="arrow-icon"
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    stroke-width="2"
    stroke-linecap="round"
    stroke-linejoin="round"
  >
    <!-- shaft, then the two sides of the head -->
    <path v-if="direction === 'left'" d="M19 12H5 M11 6l-6 6 6 6" />
    <path v-else d="M5 12h14 M13 6l6 6-6 6" />
  </svg>
</template>

<style scoped>
.arrow-icon {
  display: inline-block;
  width: 1em;
  height: 1em;
  vertical-align: -0.15em;   /* sit on the text's baseline like a character would */
  flex-shrink: 0;
}
</style>

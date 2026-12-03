<script setup>
import { computed } from 'vue'
import { toYear } from '../utils/format'
import InfoCard from './InfoCard.vue'

const props = defineProps({
  media: { type: Object, required: true },
})

const year = computed(() => toYear(props.media.released_at))
</script>

<template>
  <InfoCard
    :to="`/media/${media.media_id}`"
    :title="media.title"
    :subtitle="year"
    :text="media.synopsis ?? ''"
  />
</template>

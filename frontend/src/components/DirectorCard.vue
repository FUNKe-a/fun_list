<script setup>
import { computed } from 'vue'
import { toYear } from '../utils/format'
import InfoCard from './InfoCard.vue'

const props = defineProps({
  director: { type: Object, required: true },
})

// "1946 –" while alive, "1899 – 1980" if they've died, nothing if unknown
const lifespan = computed(() => {
  const born = toYear(props.director.date_of_birth)
  const died = toYear(props.director.date_of_death)
  if (!born && !died) return ''
  return `${born || '?'} – ${died}`
})
</script>

<template>
  <InfoCard
    :to="`/directors/${director.director_id}`"
    :title="director.name"
    :subtitle="lifespan"
    :text="director.biography ?? ''"
  />
</template>

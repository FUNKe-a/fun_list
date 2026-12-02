<script setup>
import { computed } from 'vue'
import { toYear } from '../utils/format'

const props = defineProps({
  media: { type: Object, required: true },
})

const year = computed(() => toYear(props.media.released_at))

// Placeholder "poster": the title's first letter
const initial = computed(() => props.media.title?.trim()[0]?.toUpperCase() ?? '?')
</script>

<template>
  <RouterLink :to="`/media/${media.media_id}`" class="card">
    <div class="poster" aria-hidden="true">{{ initial }}</div>

    <div class="info">
      <h3 class="title">{{ media.title }}</h3>
      <p v-if="year" class="year">{{ year }}</p>
      <p v-if="media.synopsis" class="synopsis">{{ media.synopsis }}</p>
    </div>
  </RouterLink>
</template>

<style scoped>
.card {
  display: flex;
  flex-direction: column;
  overflow: hidden;
  background: var(--surface, #1f1f1f);
  border: 1px solid rgba(255, 255, 255, 0.06);
  border-radius: var(--radius, 8px);
  color: var(--text, #f5f5f5);
  text-decoration: none;
  transition: transform 0.15s, border-color 0.15s;
}

.card:hover {
  transform: translateY(-3px);
  border-color: rgba(255, 255, 255, 0.18);
}

.poster {
  aspect-ratio: 2 / 3;            /* standard movie poster shape */
  display: grid;
  place-items: center;
  font-size: 3rem;
  font-weight: 800;
  color: var(--accent, #f5c518);
  background: linear-gradient(160deg, #2a2a2a, #161616);
}

.info {
  padding: 0.75rem;
}

.title {
  margin: 0;
  font-size: 1rem;
  line-height: 1.3;
}

.year {
  margin: 0.2rem 0 0;
  font-size: 0.85rem;
  opacity: 0.6;
}

.synopsis {
  margin: 0.5rem 0 0;
  font-size: 0.85rem;
  opacity: 0.75;
  /* cut off after 3 lines with "…" */
  display: -webkit-box;
  -webkit-line-clamp: 3;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
</style>

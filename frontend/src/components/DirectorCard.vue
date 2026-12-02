<script setup>
import { computed } from 'vue'
import { toYear, initials } from '../utils/format'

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
  <RouterLink :to="`/directors/${director.director_id}`" class="card">
    <div class="avatar" aria-hidden="true">{{ initials(director.name) }}</div>

    <div class="info">
      <h3 class="name">{{ director.name }}</h3>
      <p v-if="lifespan" class="lifespan">{{ lifespan }}</p>
      <p v-if="director.biography" class="bio">{{ director.biography }}</p>
    </div>
  </RouterLink>
</template>

<style scoped>
.card {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 1.25rem 1rem;
  text-align: center;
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

.avatar {
  width: 88px;
  aspect-ratio: 1;
  border-radius: 50%;
  display: grid;
  place-items: center;
  font-size: 1.8rem;
  font-weight: 800;
  color: var(--accent, #f5c518);
  background: linear-gradient(160deg, #2a2a2a, #161616);
  border: 1px solid rgba(255, 255, 255, 0.08);
}

.info {
  margin-top: 0.85rem;
  width: 100%;
}

.name {
  margin: 0;
  font-size: 1rem;
  line-height: 1.3;
}

.lifespan {
  margin: 0.2rem 0 0;
  font-size: 0.85rem;
  opacity: 0.6;
}

.bio {
  margin: 0.5rem 0 0;
  font-size: 0.85rem;
  opacity: 0.75;
  text-align: left;
  /* cut off after 3 lines with "…" */
  display: -webkit-box;
  -webkit-line-clamp: 3;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
</style>

<script setup>
import { usePerRow, useRowPager } from '../composables/useRowPager'
import MediaCard from '../components/MediaCard.vue'
import DirectorCard from '../components/DirectorCard.vue'

const perRow = usePerRow()
const media = useRowPager('/api/media', perRow)
const directors = useRowPager('/api/directors', perRow)

// Rendered with v-for so both rows share one template
const rows = [
  { key: 'media', title: 'Media', to: '/media', list: media, card: MediaCard, prop: 'media', id: 'media_id' },
  { key: 'directors', title: 'Directors', to: '/directors', list: directors, card: DirectorCard, prop: 'director', id: 'director_id' },
]
</script>

<template>
  <section class="home-page">
    <section v-for="row in rows" :key="row.key" class="row" :aria-labelledby="`${row.key}-heading`">
      <header class="row-header">
        <h2 :id="`${row.key}-heading`">
          <RouterLink :to="row.to">{{ row.title }}</RouterLink>
        </h2>
        <span v-if="row.list.total.value" class="count">{{ row.list.total.value }}</span>

        <div class="controls">
          <RouterLink :to="row.to" class="see-all">See all</RouterLink>
          <button
            class="arrow"
            :disabled="row.list.page.value <= 1 || row.list.loading.value"
            :aria-label="`Previous ${row.title.toLowerCase()}`"
            @click="row.list.prev"
          >
            ←
          </button>
          <button
            class="arrow"
            :disabled="row.list.page.value >= row.list.totalPages.value || row.list.loading.value"
            :aria-label="`Next ${row.title.toLowerCase()}`"
            @click="row.list.next"
          >
            →
          </button>
        </div>
      </header>

      <div v-if="row.list.error.value" class="message">
        <p>{{ row.list.error.value }}</p>
        <button class="arrow retry" @click="row.list.reload">Try again</button>
      </div>

      <p v-else-if="row.list.loading.value && !row.list.items.value.length" class="message">Loading…</p>

      <p v-else-if="!row.list.items.value.length" class="message">Nothing here yet.</p>

      <!-- one row; the old cards stay (dimmed) while the next ones load -->
      <div
        v-else
        class="grid"
        :class="{ dimmed: row.list.loading.value }"
        :style="{ '--per-row': perRow }"
      >
        <component
          :is="row.card"
          v-for="item in row.list.items.value"
          :key="item[row.id]"
          v-bind="{ [row.prop]: item }"
        />
      </div>
    </section>
  </section>
</template>

<style scoped>
.home-page {
  max-width: 1200px;
  margin: 0 auto;
  padding: 1.5rem;
}

.row + .row {
  margin-top: 2.5rem;
}

.row-header {
  display: flex;
  align-items: center;
  gap: 0.6rem;
  margin-bottom: 1rem;
}

.row-header h2 {
  margin: 0;
  font-size: 1.5rem;
}

.row-header h2 a {
  color: var(--text, #f5f5f5);
  text-decoration: none;
}

.row-header h2 a:hover {
  color: var(--accent, #f5c518);
}

.count {
  opacity: 0.5;
}

.controls {
  display: flex;
  align-items: center;
  gap: 0.4rem;
  margin-left: auto;
}

.see-all {
  margin-right: 0.4rem;
  font-size: 0.9rem;
  text-decoration: none;
  white-space: nowrap;
}

.see-all:hover {
  text-decoration: underline;
}

.arrow {
  min-width: 2.5rem;
  padding: 0.4rem 0.6rem;
  border: 1px solid rgba(255, 255, 255, 0.15);
  border-radius: var(--radius, 8px);
  background: transparent;
  color: var(--text, #f5f5f5);
  font: inherit;
  font-size: 1.05rem;
  line-height: 1.2;
  cursor: pointer;
}

.arrow:hover:not(:disabled) {
  background: rgba(255, 255, 255, 0.06);
}

.arrow:disabled {
  opacity: 0.3;
  cursor: default;
}

.retry {
  font-size: 0.95rem;
}

/* Exactly one row: as many equal columns as cards per page */
.grid {
  display: grid;
  grid-template-columns: repeat(var(--per-row), minmax(0, 1fr));
  gap: 1rem;
  transition: opacity 0.15s;
}

.grid.dimmed {
  opacity: 0.5;
  pointer-events: none;
}

.message {
  padding: 2.5rem 0;
  text-align: center;
  opacity: 0.8;
}

@media (max-width: 520px) {
  .home-page {
    padding: 1rem;
  }

  .row + .row {
    margin-top: 2rem;
  }

  .row-header h2 {
    font-size: 1.3rem;
  }

  .grid {
    gap: 0.75rem;
  }
}
</style>

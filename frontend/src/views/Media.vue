<script setup>
import ArrowIcon from '../components/ArrowIcon.vue'
import { isStaff } from '../composables/auth'
import { usePagedList } from '../composables/usePagedList'
import MediaCard from '../components/MediaCard.vue'

const { items, total, page, totalPages, loading, error, goTo, reload } =
  usePagedList('/api/media', 24)   // 24 divides nicely into 2, 3, 4, 6 and 8 columns
</script>

<template>
  <section class="media-page">
    <header class="page-header">
      <h1>Media</h1>
      <span v-if="total" class="count">{{ total }} titles</span>
      <RouterLink v-if="isStaff" to="/media/new" class="staff-link primary add">+ Add media</RouterLink>
    </header>

    <div v-if="error" class="message">
      <p>{{ error }}</p>
      <button class="pager-button" @click="reload">Try again</button>
    </div>

    <p v-else-if="loading && !items.length" class="message">Loading…</p>

    <p v-else-if="!items.length" class="message">No media yet.</p>

    <template v-else>
      <!-- keep showing the old page (dimmed) while the next one loads -->
      <div class="grid" :class="{ dimmed: loading }">
        <MediaCard v-for="item in items" :key="item.media_id" :media="item" />
      </div>

      <nav v-if="totalPages > 1" class="pager">
        <button class="pager-button" :disabled="page <= 1" @click="goTo(page - 1)"><ArrowIcon direction="left" /> Prev</button>
        <span>Page {{ page }} of {{ totalPages }}</span>
        <button class="pager-button" :disabled="page >= totalPages" @click="goTo(page + 1)">Next <ArrowIcon direction="right" /></button>
      </nav>
    </template>
  </section>
</template>

<style scoped>
.media-page {
  max-width: 1200px;
  margin: 0 auto;
  padding: 1.5rem;
}

.page-header {
  display: flex;
  align-items: baseline;
  gap: 0.75rem;
  margin-bottom: 1.25rem;
}

.page-header h1 {
  margin: 0;
}

.add {
  margin-left: auto;
  align-self: center;
}

.count {
  opacity: 0.6;
}

/* As many 160px+ columns as fit: ~2 on phones, 6–7 on wide screens */
.grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(160px, 1fr));
  gap: 1rem;
  transition: opacity 0.15s;
}

.grid.dimmed {
  opacity: 0.5;
  pointer-events: none;
}

.pager {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 1rem;
  margin-top: 2rem;
}

.pager-button {
  padding: 0.5rem 0.9rem;
  border: 1px solid rgba(255, 255, 255, 0.15);
  border-radius: var(--radius, 8px);
  background: transparent;
  color: var(--text, #f5f5f5);
  font: inherit;
  cursor: pointer;
}

.pager-button:hover:not(:disabled) {
  background: rgba(255, 255, 255, 0.06);
}

.pager-button:disabled {
  opacity: 0.35;
  cursor: default;
}

.message {
  padding: 3rem 0;
  text-align: center;
  opacity: 0.8;
}

@media (max-width: 500px) {
  .media-page {
    padding: 1rem;
  }

  .grid {
    grid-template-columns: repeat(auto-fill, minmax(130px, 1fr));
    gap: 0.75rem;
  }
}
</style>

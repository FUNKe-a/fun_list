<script setup>
// The card used for both media and directors, so they're always the same
// size: a title (up to 2 lines), a subtitle line, and text (up to 3 lines).
// Space for all of it is reserved even when it's shorter or missing, so
// every card in a grid is exactly the same height.
defineProps({
  to: { type: String, required: true },
  title: { type: String, required: true },
  subtitle: { type: [String, Number], default: '' },
  text: { type: String, default: '' },
})
</script>

<template>
  <RouterLink :to="to" class="card">
    <h3 class="title">{{ title }}</h3>
    <p class="subtitle">{{ subtitle || ' ' }}</p>
    <p class="text">{{ text }}</p>
  </RouterLink>
</template>

<style scoped>
.card {
  display: flex;
  flex-direction: column;
  padding: 0.75rem;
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

/* Cut off with "…" after N lines, and always take up N lines */
.title,
.text {
  display: -webkit-box;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.title {
  margin: 0;
  font-size: 1rem;
  line-height: 1.3;
  -webkit-line-clamp: 2;
  min-height: calc(2 * 1.3em);
}

.subtitle {
  margin: 0.2rem 0 0;
  font-size: 0.85rem;
  line-height: 1.5;
  opacity: 0.6;
}

.text {
  margin: 0.5rem 0 0;
  font-size: 0.85rem;
  line-height: 1.5;
  opacity: 0.75;
  -webkit-line-clamp: 3;
  min-height: calc(3 * 1.5em);
}
</style>

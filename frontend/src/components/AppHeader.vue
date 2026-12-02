<template>
  <header class="app-header">
    <RouterLink to="/" class="logo">MovieRank</RouterLink>

    <nav class="tabs">
      <RouterLink to="/media" class="tab">Media</RouterLink>
      <RouterLink to="/directors" class="tab">Directors</RouterLink>
    </nav>
  </header>
</template>

<style scoped>
.app-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  padding: 0.75rem 1.5rem;
  background: var(--surface, #1f1f1f);
  border-bottom: 1px solid rgba(255, 255, 255, 0.08);
  position: sticky;
  top: 0;
  z-index: 10;
}

.logo {
  font-size: 1.4rem;
  font-weight: 800;
  color: var(--accent, #f5c518);
  text-decoration: none;
  letter-spacing: -0.02em;
}

.tabs {
  display: flex;
  gap: 0.25rem;
}

.tab {
  padding: 0.5rem 1rem;
  border-radius: var(--radius, 8px);
  color: var(--text, #f5f5f5);
  text-decoration: none;
  font-weight: 500;
  opacity: 0.7;
  transition: opacity 0.15s, background 0.15s;
}

.tab:hover {
  opacity: 1;
  background: rgba(255, 255, 255, 0.06);
}

/* Vue Router adds this class to the link that matches the current page */
.tab.router-link-active {
  opacity: 1;
  background: rgba(255, 255, 255, 0.1);
  color: var(--accent, #f5c518);
}

/* phones: stack logo above tabs */
@media (max-width: 500px) {
  .app-header {
    flex-direction: column;
    padding: 0.75rem 1rem;
  }

  .tabs {
    width: 100%;
  }

  .tab {
    flex: 1;
    text-align: center;
  }
}
</style>

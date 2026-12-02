<script setup>
import { ref, watch, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { user, checked, isLoggedIn, logout } from '../composables/auth'

const route = useRoute()
const router = useRouter()

const menuOpen = ref(false)
const menuRef = ref(null)   // template ref to the menu wrapper

function toggleMenu() {
  menuOpen.value = !menuOpen.value
}

function closeMenu() {
  menuOpen.value = false
}

// Close when clicking anywhere outside the menu
function onClickOutside(e) {
  if (menuRef.value && !menuRef.value.contains(e.target)) closeMenu()
}

// Close on Escape
function onKeydown(e) {
  if (e.key === 'Escape') closeMenu()
}

onMounted(() => {
  document.addEventListener('click', onClickOutside)
  document.addEventListener('keydown', onKeydown)
})

onUnmounted(() => {
  document.removeEventListener('click', onClickOutside)
  document.removeEventListener('keydown', onKeydown)
})

// Close when navigating to another page (e.g. clicking "Profile")
watch(() => route.fullPath, closeMenu)

async function handleLogout() {
  closeMenu()
  await logout()
  router.push('/')
}
</script>

<template>
  <header class="app-header">
    <RouterLink to="/" class="logo">FunList</RouterLink>

    <nav class="tabs">
      <RouterLink to="/media" class="tab">Media</RouterLink>
      <RouterLink to="/directors" class="tab">Directors</RouterLink>
      <RouterLink v-if="user?.role === 'admin'" to="/users" class="tab">Users</RouterLink>
    </nav>

    <!-- show nothing until we know if they're logged in (no flicker) -->
    <div v-if="checked" class="account">
      <div v-if="isLoggedIn" ref="menuRef" class="user-menu">
        <button
          class="account-button"
          aria-haspopup="menu"
          :aria-expanded="menuOpen"
          @click="toggleMenu"
        >
          {{ user.username }}
          <span class="caret" :class="{ open: menuOpen }">▾</span>
        </button>

        <div v-if="menuOpen" class="dropdown" role="menu">
          <RouterLink to="/profile" class="dropdown-item" role="menuitem">Profile</RouterLink>
          <button class="dropdown-item" role="menuitem" @click="handleLogout">Log out</button>
        </div>
      </div>

      <RouterLink v-else to="/login" class="account-button">Log in</RouterLink>
    </div>
  </header>
</template>

<style scoped>
.app-header {
  display: flex;
  align-items: center;
  gap: 1.5rem;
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

.account {
  margin-left: auto;   /* push to the right edge */
}

.user-menu {
  position: relative;  /* dropdown positions itself relative to this */
}

.account-button {
  display: flex;
  align-items: center;
  gap: 0.4rem;
  padding: 0.5rem 0.9rem;
  border: 1px solid rgba(255, 255, 255, 0.15);
  border-radius: var(--radius, 8px);
  background: transparent;
  color: var(--text, #f5f5f5);
  font: inherit;
  font-weight: 500;
  text-decoration: none;
  cursor: pointer;
}

.account-button:hover {
  background: rgba(255, 255, 255, 0.06);
}

.caret {
  font-size: 0.8em;
  transition: transform 0.15s;
}

.caret.open {
  transform: rotate(180deg);
}

.dropdown {
  position: absolute;
  top: calc(100% + 0.4rem);
  right: 0;
  min-width: 160px;
  display: flex;
  flex-direction: column;
  padding: 0.35rem;
  background: var(--surface, #1f1f1f);
  border: 1px solid rgba(255, 255, 255, 0.1);
  border-radius: var(--radius, 8px);
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.4);
}

.dropdown-item {
  display: block;
  width: 100%;
  padding: 0.55rem 0.75rem;
  border: none;
  border-radius: calc(var(--radius, 8px) - 2px);
  background: none;
  color: var(--text, #f5f5f5);
  font: inherit;
  text-align: left;
  text-decoration: none;
  cursor: pointer;
}

.dropdown-item:hover {
  background: rgba(255, 255, 255, 0.08);
}

@media (max-width: 500px) {
  .app-header {
    flex-wrap: wrap;
    gap: 0.75rem;
    padding: 0.75rem 1rem;
  }

  .tabs {
    order: 3;
    width: 100%;
  }

  .tab {
    flex: 1;
    text-align: center;
  }
}
</style>

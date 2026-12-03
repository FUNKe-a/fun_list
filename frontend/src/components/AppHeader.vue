<script setup>
import { ref, watch, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { user, checked, isLoggedIn, logout } from '../composables/auth'

const route = useRoute()
const router = useRouter()

// Desktop: the account dropdown. Phones: the whole menu panel.
// Only one of the two is ever visible, depending on the screen width.
const menuOpen = ref(false)
const mobileOpen = ref(false)
const menuRef = ref(null)   // template ref to the desktop account menu

function toggleMenu() {
  menuOpen.value = !menuOpen.value
}

function toggleMobile() {
  mobileOpen.value = !mobileOpen.value
}

function closeMenus() {
  menuOpen.value = false
  mobileOpen.value = false
}

// Close the desktop dropdown when clicking anywhere outside it
function onClickOutside(e) {
  if (menuRef.value && !menuRef.value.contains(e.target)) menuOpen.value = false
}

// Close on Escape
function onKeydown(e) {
  if (e.key === 'Escape') closeMenus()
}

// If the window grows past the phone breakpoint, don't leave the panel open
const desktop = window.matchMedia('(min-width: 641px)')
function onBreakpoint(e) {
  if (e.matches) mobileOpen.value = false
}

onMounted(() => {
  document.addEventListener('click', onClickOutside)
  document.addEventListener('keydown', onKeydown)
  desktop.addEventListener('change', onBreakpoint)
})

onUnmounted(() => {
  document.removeEventListener('click', onClickOutside)
  document.removeEventListener('keydown', onKeydown)
  desktop.removeEventListener('change', onBreakpoint)
})

// Close when navigating to another page (e.g. clicking "Profile")
watch(() => route.fullPath, closeMenus)

async function handleLogout() {
  closeMenus()
  await logout()
  router.push('/')
}
</script>

<template>
  <header class="app-header">
    <RouterLink to="/" class="logo">FunList</RouterLink>

    <!-- ─── Desktop ─── -->
    <nav class="tabs" aria-label="Main">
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
          <span class="username">{{ user.username }}</span>
          <span class="caret" :class="{ open: menuOpen }">▾</span>
        </button>

        <div v-if="menuOpen" class="dropdown" role="menu">
          <RouterLink to="/profile" class="dropdown-item" role="menuitem">Profile</RouterLink>
          <button class="dropdown-item" role="menuitem" @click="handleLogout">Log out</button>
        </div>
      </div>

      <RouterLink v-else to="/login" class="account-button">Log in</RouterLink>
    </div>

    <!-- ─── Phones ─── -->
    <button
      class="menu-toggle"
      :aria-expanded="mobileOpen"
      aria-controls="mobile-menu"
      :aria-label="mobileOpen ? 'Close menu' : 'Open menu'"
      @click="toggleMobile"
    >
      <svg
        class="icon"
        :class="{ open: mobileOpen }"
        viewBox="0 0 24 24"
        width="24"
        height="24"
        aria-hidden="true"
      >
        <line x1="4" y1="6" x2="20" y2="6" />
        <line x1="4" y1="12" x2="20" y2="12" />
        <line x1="4" y1="18" x2="20" y2="18" />
      </svg>
    </button>

    <div v-if="mobileOpen" class="backdrop" aria-hidden="true" @click="closeMenus" />

    <div v-if="mobileOpen" id="mobile-menu" class="mobile-menu">
      <nav class="mobile-links" aria-label="Main">
        <RouterLink to="/media" class="mobile-link">Media</RouterLink>
        <RouterLink to="/directors" class="mobile-link">Directors</RouterLink>
        <RouterLink v-if="user?.role === 'admin'" to="/users" class="mobile-link">Users</RouterLink>
      </nav>

      <div v-if="checked" class="mobile-account">
        <template v-if="isLoggedIn">
          <p class="signed-in">
            Signed in as <strong>{{ user.username }}</strong>
          </p>
          <RouterLink to="/profile" class="mobile-link">Profile</RouterLink>
          <button class="mobile-link" @click="handleLogout">Log out</button>
        </template>
        <template v-else>
          <RouterLink to="/login" class="mobile-link">Log in</RouterLink>
          <RouterLink to="/register" class="mobile-link">Sign up</RouterLink>
        </template>
      </div>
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

/* A very long username can't push the header wider than the screen */
.username {
  max-width: 14rem;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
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

/* ─── Phone menu (hidden on desktop) ─── */

.menu-toggle,
.mobile-menu,
.backdrop {
  display: none;
}

@media (max-width: 640px) {
  .app-header {
    padding: 0.5rem 0.5rem 0.5rem 1rem;
    gap: 0.5rem;
  }

  .tabs,
  .account {
    display: none;
  }

  /* Hamburger: 44px square so it's an easy tap target */
  .menu-toggle {
    display: grid;
    place-items: center;
    width: 44px;
    height: 44px;
    margin-left: auto;
    padding: 0;
    border: none;
    border-radius: var(--radius, 8px);
    background: transparent;
    color: var(--text, #f5f5f5);
    cursor: pointer;
  }

  .menu-toggle:hover,
  .menu-toggle[aria-expanded='true'] {
    background: rgba(255, 255, 255, 0.08);
  }

  /* ☰ drawn as three SVG lines, in the text colour */
  .icon line {
    stroke: currentColor;
    stroke-width: 2;
    stroke-linecap: round;
    /* rotate around the middle of the 24×24 icon, not the SVG's top-left */
    transform-box: view-box;
    transform-origin: center;
    transition: transform 0.2s, opacity 0.2s;
  }

  /* ☰ turns into ✕: the outer lines move to the middle (translateY runs
     first, it's the right-most) and then rotate; the middle one fades out */
  .icon.open line:nth-child(1) { transform: rotate(45deg) translateY(6px); }
  .icon.open line:nth-child(2) { opacity: 0; }
  .icon.open line:nth-child(3) { transform: rotate(-45deg) translateY(-6px); }

  /* Dims the page behind the menu; tapping it closes the menu */
  .backdrop {
    display: block;
    position: absolute;
    top: 100%;
    left: 0;
    right: 0;
    height: 100vh;
    background: rgba(0, 0, 0, 0.5);
  }

  .mobile-menu {
    display: block;
    position: absolute;
    top: 100%;
    left: 0;
    right: 0;
    max-height: calc(100vh - 100%);
    overflow-y: auto;
    padding: 0.5rem;
    background: var(--surface, #1f1f1f);
    border-bottom: 1px solid rgba(255, 255, 255, 0.08);
    box-shadow: 0 12px 24px rgba(0, 0, 0, 0.4);
  }

  .mobile-links,
  .mobile-account {
    display: flex;
    flex-direction: column;
  }

  .mobile-account {
    margin-top: 0.5rem;
    padding-top: 0.5rem;
    border-top: 1px solid rgba(255, 255, 255, 0.08);
  }

  .mobile-link {
    display: block;
    width: 100%;
    padding: 0.8rem 0.75rem;
    border: none;
    border-radius: var(--radius, 8px);
    background: none;
    color: var(--text, #f5f5f5);
    font: inherit;
    font-weight: 500;
    text-align: left;
    text-decoration: none;
    cursor: pointer;
  }

  .mobile-link:hover {
    background: rgba(255, 255, 255, 0.06);
  }

  .mobile-link.router-link-active {
    background: rgba(255, 255, 255, 0.1);
    color: var(--accent, #f5c518);
  }

  .signed-in {
    margin: 0;
    padding: 0.5rem 0.75rem;
    font-size: 0.85rem;
    opacity: 0.6;
    overflow-wrap: anywhere;
  }
}
</style>

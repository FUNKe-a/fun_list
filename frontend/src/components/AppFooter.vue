<script setup>
import { user, checked, isLoggedIn } from '../composables/auth'

const year = new Date().getFullYear()
</script>

<template>
  <footer class="app-footer">
    <div class="inner">
      <div class="brand">
        <RouterLink to="/" class="logo">FunList</RouterLink>
        <p class="tagline">Rate and review films, and find out who made them.</p>
      </div>

      <nav class="links" aria-label="Footer">
        <div class="group">
          <h2>Browse</h2>
          <RouterLink to="/media">Media</RouterLink>
          <RouterLink to="/directors">Directors</RouterLink>
        </div>

        <!-- same as the header: wait until we know who's logged in -->
        <div v-if="checked" class="group">
          <h2>Account</h2>
          <template v-if="isLoggedIn">
            <RouterLink to="/profile">Profile</RouterLink>
            <RouterLink v-if="user.role === 'admin'" to="/users">Users</RouterLink>
          </template>
          <template v-else>
            <RouterLink to="/login">Log in</RouterLink>
            <RouterLink to="/register">Sign up</RouterLink>
          </template>
        </div>
      </nav>
    </div>

    <p class="copyright">© {{ year }} FunList</p>
  </footer>
</template>

<style scoped>
.app-footer {
  margin-top: 4rem;
  padding: 2.5rem 1.5rem 1.5rem;
  background: var(--surface, #1f1f1f);
  border-top: 1px solid rgba(255, 255, 255, 0.08);
}

.inner {
  display: flex;
  justify-content: space-between;
  gap: 2rem;
  max-width: 1200px;
  margin: 0 auto;
}

.logo {
  font-size: 1.25rem;
  font-weight: 800;
  color: var(--accent, #f5c518);
  text-decoration: none;
  letter-spacing: -0.02em;
}

.tagline {
  max-width: 22rem;
  margin: 0.4rem 0 0;
  font-size: 0.9rem;
  opacity: 0.6;
}

.links {
  display: flex;
  gap: 4rem;
}

.group {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}

.group h2 {
  margin: 0 0 0.25rem;
  font-size: 0.75rem;
  font-weight: 600;
  letter-spacing: 0.06em;
  text-transform: uppercase;
  opacity: 0.5;
}

.group a {
  color: var(--text, #f5f5f5);
  font-size: 0.95rem;
  text-decoration: none;
  opacity: 0.8;
}

.group a:hover {
  color: var(--accent, #f5c518);
  opacity: 1;
}

.copyright {
  max-width: 1200px;
  margin: 2rem auto 0;
  padding-top: 1.25rem;
  border-top: 1px solid rgba(255, 255, 255, 0.06);
  font-size: 0.85rem;
  opacity: 0.5;
}

@media (max-width: 640px) {
  .app-footer {
    margin-top: 3rem;
    padding: 2rem 1rem 1.25rem;
  }

  .inner {
    flex-direction: column;
    gap: 1.75rem;
  }

  /* two link columns side by side still fit on a phone */
  .links {
    gap: 3rem;
  }

  /* bigger tap targets */
  .group a {
    padding: 0.2rem 0;
  }
}
</style>

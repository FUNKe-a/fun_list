<script setup>
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { login } from '../composables/auth'

const route = useRoute()
const router = useRouter()

const username = ref('')
const password = ref('')
const error = ref('')
const loading = ref(false)

async function submit() {
  error.value = ''
  loading.value = true
  try {
    await login(username.value, password.value)

    const redirect = route.query.redirect
    router.push(typeof redirect === 'string' && redirect.startsWith('/') ? redirect : '/')
  } catch (e) {
    error.value = e.message
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="auth-page">
    <form class="auth-card" @submit.prevent="submit">
      <h1>Log in</h1>

      <p v-if="error" class="error" role="alert">{{ error }}</p>

      <label class="field">
        <span>Username</span>
        <input v-model="username" autocomplete="username" required>
      </label>

      <label class="field">
        <span>Password</span>
        <input v-model="password" type="password" autocomplete="current-password" required>
      </label>

      <button class="submit" :disabled="loading">
        {{ loading ? 'Logging in…' : 'Log in' }}
      </button>

      <p class="switch">
        No account?
        <RouterLink :to="{ path: '/register', query: route.query }">Sign up</RouterLink>
      </p>
    </form>
  </div>
</template>

<style scoped>
.auth-page {
  display: flex;
  justify-content: center;
  padding: 4rem 1rem;
}

.auth-card {
  width: 100%;
  max-width: 340px;
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

h1 {
  margin: 0;
  font-size: 1.6rem;
}

.field {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
  font-size: 0.9rem;
}

.field span {
  opacity: 0.8;
}

input {
  padding: 0.65rem 0.8rem;
  border: 1px solid rgba(255, 255, 255, 0.15);
  border-radius: var(--radius, 8px);
  background: rgba(255, 255, 255, 0.03);
  color: var(--text, #f5f5f5);
  font: inherit;
  transition: border-color 0.15s, background 0.15s;
}

input:hover {
  border-color: rgba(255, 255, 255, 0.25);
}

input:focus {
  outline: none;
  border-color: var(--accent, #f5c518);
  background: rgba(255, 255, 255, 0.05);
}

.submit {
  margin-top: 0.5rem;
  padding: 0.75rem;
  border: none;
  border-radius: var(--radius, 8px);
  background: var(--accent, #f5c518);
  color: #111;
  font: inherit;
  font-weight: 700;
  cursor: pointer;
  transition: filter 0.15s;
}

.submit:hover:not(:disabled) {
  filter: brightness(1.08);
}

.submit:disabled {
  opacity: 0.6;
  cursor: default;
}

.error {
  margin: 0;
  padding: 0.6rem 0.8rem;
  border-radius: var(--radius, 8px);
  background: rgba(255, 90, 90, 0.12);
  border: 1px solid rgba(255, 90, 90, 0.3);
  color: #ff8a8a;
  font-size: 0.9rem;
}

.switch {
  margin: 0.25rem 0 0;
  text-align: center;
  font-size: 0.9rem;
  opacity: 0.8;
}

.switch a {
  color: var(--accent, #f5c518);
  font-weight: 600;
  text-decoration: none;
}

.switch a:hover {
  text-decoration: underline;
}
</style>

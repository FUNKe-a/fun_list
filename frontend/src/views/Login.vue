<script setup>
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { login } from '../composables/auth'

const route = useRoute()
const router = useRouter()

const username = ref('')
const password = ref('')
const error = ref('')

async function submit() {
  error.value = ''
  try {
    await login(username.value, password.value)

    const redirect = route.query.redirect
    router.push(typeof redirect === 'string' && redirect.startsWith('/') ? redirect : '/')
  } catch (e) {
    error.value = e.message
  }
}
</script>

<template>
  <h2>Login</h2>
  <p v-if="error">{{ error }}</p>
  <form @submit.prevent="submit">
    <input v-model="username" placeholder="username">
    <input v-model="password" placeholder="password">
    <button>Login</button>
  </form>
  <RouterLink :to="{ path: '/register', query: route.query }">Sign up</RouterLink>
</template>

<style scoped>
</style>

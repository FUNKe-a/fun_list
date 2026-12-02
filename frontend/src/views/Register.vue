<script setup>
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { register } from '../composables/auth'

const route = useRoute()
const router = useRouter()

const username = ref('')
const password = ref('')
const email = ref('')
const error = ref('')

async function submit() {
  error.value = ''
  try {
    await register(username.value, password.value, email.value)

    const redirect = route.query.redirect
    router.push(typeof redirect === 'string' && redirect.startsWith('/') ? redirect : '/')
  } catch (e) {
    error.value = e.message
  }
}
</script>

<template>
  <h2>Register</h2>
  <p v-if="error">{{ error }}</p>
  <form @submit.prevent="submit">
    <input v-model="username" placeholder="username">
    <input v-model="email" placeholder="email">
    <input v-model="password" placeholder="password">
    <button>Register</button>
  </form>
  <RouterLink :to="{ path: '/login', query: route.query }">Log in</RouterLink>
</template>

<style scoped>
</style>

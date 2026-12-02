<script setup>
import { ref } from 'vue'
import { login } from '../composables/auth'

const username = ref('')
const password = ref('')
</script>

<template>
  <h2>Login</h2>
  <form @submit.prevent="login(username, password)">
    <input v-model="username" placeholder="username">
    <input v-model="password" placeholder="password">
    <button>Login</button>
  </form>
</template>

<style scoped>
</style>

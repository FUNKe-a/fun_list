<script setup>
import { ref } from 'vue'
import { register } from '../composables/auth'

const username = ref('')
const password = ref('')
const email = ref('')
</script>

<template>
  <h2>Register</h2>
  <form @submit.prevent="register(username, password, email)">
    <input v-model="username" placeholder="username">
    <input v-model="email" placeholder="email">
    <input v-model="password" placeholder="password">
    <button>Login</button>
  </form>
</template>

<style scoped>
</style>

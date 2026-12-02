import { ref, computed } from 'vue'

export const user = ref(null)
export const checked = ref(false)
export const isLoggedIn = computed(() => user.value !== null)

export async function fetchUser() {
  try {
    const res = await fetch('/api/me', { credentials: 'include' })
    user.value = res.ok ? await res.json() : null
  } catch {
    user.value = null
  } finally {
    checked.value = true
  }
}

export async function login(username, password) {
  let res
  try {
    res = await fetch('/api/login', {
      method: 'POST',
      credentials: 'include',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ username, password}),
    })
    } catch {
      throw new Error('Could not reach the server')
    }

    if (!res.ok) {
      throw new Error(res.status === 401 ? 'Wrong username or password' : 'Login failed')
    }

    await fetchUser()
}

import { ref, computed } from 'vue'

export const user = ref(null)
export const checked = ref(false)
export const isLoggedIn = computed(() => user.value !== null)

export async function fetchUser() {
  try {
    const res = await fetch('/api/auth/me', { credentials: 'include' })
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
    res = await fetch('/api/auth/login', {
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

export async function register(username, password, email = '') {
  const body = { username, password }
  if (email.trim()) body.email = email.trim()

  let res
  try {
    res = await fetch('/api/auth/register', {
      method: 'POST',
      credentials: 'include',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body),
    })
  } catch {
    throw new Error('Could not reach the server')
  }

  if (!res.ok) {
    if (res.status === 409) throw new Error('That username or email is already taken')

    const data = await res.json().catch(() => null)
    throw new Error(data?.message || 'Registration failed')
  }

  await login(username, password)
}

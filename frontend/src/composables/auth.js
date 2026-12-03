import { ref, computed } from 'vue'

export const user = ref(null)
export const checked = ref(false)
export const isLoggedIn = computed(() => user.value !== null)

let refreshPromise = null

function refreshSession() {
  if (!refreshPromise) {
    refreshPromise = fetch('/api/auth/refresh', { method: 'POST', credentials: 'include' })
      .then((res) => res.ok)
      .catch(() => false)
      .finally(() => { refreshPromise = null })
  }
  return refreshPromise
}

export async function apiFetch(url, options = {}) {
  const opts = { credentials: 'include', ...options }

  let res = await fetch(url, opts)

  if (res.status === 401) {
    if (await refreshSession()) {
      res = await fetch(url, opts)
    } else {
      user.value = null
    }
  }

  return res
}

export async function fetchUser() {
  try {
    const res = await apiFetch('/api/auth/me')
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
      body: JSON.stringify({ username, password }),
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

export async function logout() {
  try {
    await fetch('/api/auth/logout', { method: 'POST', credentials: 'include' })
  } finally {
    user.value = null
  }
}

// Moderators and admins can add, edit and delete media and directors
export const isStaff = computed(() => ['moderator', 'admin'].includes(user.value?.role))

// Pull a readable message out of an error response
// (works with {"errors": [...]}, {"message": "..."} or {"error": "..."}).
export async function errorMessage(res, fallback) {
  const data = await res.json().catch(() => null)
  if (Array.isArray(data?.errors)) return data.errors.join(' ')
  return data?.message || data?.error || fallback
}

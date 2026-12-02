<script setup>
import { ref, onMounted } from 'vue'
import { apiFetch, errorMessage } from '../composables/auth'
import { usePagedList } from '../composables/usePagedList'
import { formatDate, initials } from '../utils/format'

// ─── Account ───────────────────────────────────────────────────

const profile = ref(null)
const loadError = ref('')

onMounted(async () => {
  try {
    const res = await apiFetch('/api/me')
    if (!res.ok) throw new Error(await errorMessage(res, 'Failed to load your profile.'))
    profile.value = await res.json()
  } catch (e) {
    loadError.value = e.message
  }
})

// ─── My reviews ────────────────────────────────────────────────

const {
  items: reviews,
  total,
  page,
  totalPages,
  loading: reviewsLoading,
  error: reviewsError,
  goTo,
  reload,
} = usePagedList('/api/me/comments', 10, { scrollToTop: false })

// ─── Change password ───────────────────────────────────────────

const currentPassword = ref('')
const newPassword = ref('')
const confirmPassword = ref('')
const pwSaving = ref(false)
const pwError = ref('')
const pwDone = ref(false)

async function changePassword() {
  pwError.value = ''
  pwDone.value = false
  if (newPassword.value !== confirmPassword.value) {
    pwError.value = "The new passwords don't match."
    return
  }

  pwSaving.value = true
  try {
    const res = await apiFetch('/api/me/password', {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        current_password: currentPassword.value,
        new_password: newPassword.value,
      }),
    })
    if (!res.ok) throw new Error(await errorMessage(res, 'Failed to change password.'))
    currentPassword.value = ''
    newPassword.value = ''
    confirmPassword.value = ''
    pwDone.value = true
  } catch (e) {
    pwError.value = e.message
  } finally {
    pwSaving.value = false
  }
}
</script>

<template>
  <section class="profile-page">
    <p v-if="loadError" class="message">{{ loadError }}</p>

    <p v-else-if="!profile" class="message">Loading…</p>

    <template v-else>
      <!-- ─── Account ─── -->
      <div class="hero">
        <div class="avatar" aria-hidden="true">{{ initials(profile.username) }}</div>
        <div>
          <h1>
            {{ profile.username }}
            <span class="role" :class="profile.role">{{ profile.role }}</span>
          </h1>
          <p class="email">{{ profile.email || 'No email set' }}</p>
        </div>
      </div>

      <div class="columns">
        <!-- ─── My reviews ─── -->
        <section class="panel reviews">
          <h2>
            My reviews
            <span v-if="total" class="count">{{ total }}</span>
          </h2>

          <div v-if="reviewsError" class="hint">
            <p class="error">{{ reviewsError }}</p>
            <button class="button" @click="reload">Try again</button>
          </div>

          <p v-else-if="reviewsLoading && !reviews.length" class="hint">Loading…</p>

          <p v-else-if="!reviews.length" class="hint">
            You haven't reviewed anything yet. <RouterLink to="/media">Find something to review.</RouterLink>
          </p>

          <template v-else>
            <ul class="review-list" :class="{ dimmed: reviewsLoading }">
              <li v-for="r in reviews" :key="r.comment_id" class="review">
                <div class="review-head">
                  <RouterLink :to="`/media/${r.media_id}`" class="title">{{ r.media_title }}</RouterLink>
                  <span class="score">★ {{ r.rating }}/10</span>
                  <span class="date">{{ formatDate(r.created_at) }}</span>
                </div>
                <p class="review-body">{{ r.content }}</p>
              </li>
            </ul>

            <nav v-if="totalPages > 1" class="pager" aria-label="Review pages">
              <button class="button arrow" :disabled="page <= 1" aria-label="Previous page" @click="goTo(page - 1)">←</button>
              <span>{{ page }} / {{ totalPages }}</span>
              <button class="button arrow" :disabled="page >= totalPages" aria-label="Next page" @click="goTo(page + 1)">→</button>
            </nav>
          </template>
        </section>

        <!-- ─── Change password ─── -->
        <section class="panel">
          <h2>Change password</h2>
          <form class="password-form" @submit.prevent="changePassword">
            <label class="field">
              <span>Current password</span>
              <input v-model="currentPassword" type="password" autocomplete="current-password" required />
            </label>
            <label class="field">
              <span>New password</span>
              <input v-model="newPassword" type="password" autocomplete="new-password" minlength="8" maxlength="72" required />
            </label>
            <label class="field">
              <span>Repeat new password</span>
              <input v-model="confirmPassword" type="password" autocomplete="new-password" required />
            </label>

            <p v-if="pwError" class="error" role="alert">{{ pwError }}</p>
            <p v-if="pwDone" class="success" role="status">
              Password changed. You've been logged out on your other devices.
            </p>

            <button class="save" :disabled="pwSaving">
              {{ pwSaving ? 'Saving…' : 'Change password' }}
            </button>
          </form>
        </section>
      </div>
    </template>
  </section>
</template>

<style scoped>
.profile-page {
  max-width: 1000px;
  margin: 0 auto;
  padding: 1.5rem;
}

/* ─── Account ─── */

.hero {
  display: flex;
  align-items: center;
  gap: 1.25rem;
  margin-bottom: 2rem;
}

.avatar {
  display: grid;
  place-items: center;
  flex-shrink: 0;
  width: 88px;
  height: 88px;
  border-radius: 50%;
  border: 1px solid rgba(255, 255, 255, 0.08);
  background: linear-gradient(145deg, #2a2a2a, #1a1a1a);
  color: var(--accent, #f5c518);
  font-size: 2rem;
  font-weight: 800;
}

h1 {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 0.6rem;
  margin: 0;
  font-size: 1.8rem;
  word-break: break-word;
}

.role {
  padding: 0.15rem 0.55rem;
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.08);
  font-size: 0.75rem;
  font-weight: 600;
  letter-spacing: 0.04em;
  text-transform: uppercase;
  opacity: 0.85;
}

.role.moderator {
  background: rgba(120, 180, 255, 0.15);
  color: #9cc8ff;
}

.role.admin {
  background: rgba(245, 197, 24, 0.15);
  color: var(--accent, #f5c518);
}

.email {
  margin: 0.25rem 0 0;
  opacity: 0.6;
  word-break: break-all;
}

/* ─── Two columns: reviews | password ─── */

.columns {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 300px;
  gap: 2rem;
  align-items: start;
}

.panel h2 {
  display: flex;
  align-items: baseline;
  gap: 0.6rem;
  margin: 0 0 1rem;
  font-size: 1.3rem;
}

.count {
  font-size: 0.9rem;
  font-weight: 400;
  opacity: 0.5;
}

/* ─── Reviews ─── */

.review-list {
  list-style: none;
  margin: 0;
  padding: 0;
  transition: opacity 0.15s;
}

.review-list.dimmed {
  opacity: 0.5;
}

.review {
  padding: 1rem 0;
  border-top: 1px solid rgba(255, 255, 255, 0.08);
}

.review-head {
  display: flex;
  align-items: baseline;
  flex-wrap: wrap;
  gap: 0.75rem;
}

.title {
  font-weight: 700;
  text-decoration: none;
}

.title:hover {
  text-decoration: underline;
}

.score {
  color: var(--accent, #f5c518);
  font-weight: 600;
}

.date {
  font-size: 0.85rem;
  opacity: 0.5;
}

.review-body {
  margin: 0.4rem 0 0;
  line-height: 1.55;
  white-space: pre-wrap;
}

.pager {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 1rem;
  margin-top: 1.25rem;
}

.button {
  padding: 0.5rem 0.9rem;
  border: 1px solid rgba(255, 255, 255, 0.15);
  border-radius: var(--radius, 8px);
  background: transparent;
  color: var(--text, #f5f5f5);
  font: inherit;
  cursor: pointer;
}

.button:hover:not(:disabled) {
  background: rgba(255, 255, 255, 0.06);
}

.button:disabled {
  opacity: 0.35;
  cursor: default;
}

.arrow {
  min-width: 2.75rem;
  font-size: 1.1rem;
  line-height: 1.2;
}

/* ─── Password ─── */

.password-form {
  display: flex;
  flex-direction: column;
  gap: 0.9rem;
  padding: 1.25rem;
  border: 1px solid rgba(255, 255, 255, 0.08);
  border-radius: var(--radius, 8px);
  background: var(--surface, #1f1f1f);
}

.field {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
}

.field > span {
  font-size: 0.85rem;
  font-weight: 600;
}

.field input {
  width: 100%;
  padding: 0.55rem 0.75rem;
  border: 1px solid rgba(255, 255, 255, 0.15);
  border-radius: var(--radius, 8px);
  background: var(--bg, #141414);
  color: var(--text, #f5f5f5);
  font: inherit;
}

.field input:focus {
  outline: 2px solid var(--accent, #f5c518);
  outline-offset: -1px;
}

.save {
  padding: 0.6rem 1.2rem;
  border: none;
  border-radius: var(--radius, 8px);
  background: var(--accent, #f5c518);
  color: #111;
  font: inherit;
  font-weight: 700;
  cursor: pointer;
}

.save:disabled {
  opacity: 0.6;
  cursor: default;
}

.error {
  margin: 0;
  color: #ff8a8a;
  font-size: 0.9rem;
}

.success {
  margin: 0;
  color: #7ddc9a;
  font-size: 0.9rem;
}

.hint {
  opacity: 0.7;
}

.message {
  padding: 3rem 0;
  text-align: center;
  opacity: 0.8;
}

@media (max-width: 760px) {
  .columns {
    grid-template-columns: minmax(0, 1fr);
  }
}

@media (max-width: 500px) {
  .profile-page {
    padding: 1rem;
  }

  .avatar {
    width: 64px;
    height: 64px;
    font-size: 1.5rem;
  }

  h1 {
    font-size: 1.4rem;
  }
}
</style>

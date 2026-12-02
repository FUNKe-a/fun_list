<script setup>
import { ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { apiFetch, user } from '../composables/auth'
import { usePagedList } from '../composables/usePagedList'

const route = useRoute()
const router = useRouter()

const ROLES = ['user', 'moderator', 'admin']

// The search lives in the URL (?q=…) like the page number, so refresh/back work
const { items, total, page, totalPages, loading, error, goTo, reload } = usePagedList(
  () => (route.query.q ? `/api/users?q=${encodeURIComponent(route.query.q)}` : '/api/users'),
  20,
)

const search = ref(route.query.q ?? '')
watch(() => route.query.q, (q) => { search.value = q ?? '' })

function submitSearch() {
  const q = search.value.trim()
  // New search → back to page 1
  router.push({ query: q ? { q } : {} })
}

// Per-row state, keyed by user_id
const saving = ref({})
const rowError = ref({})

async function changeRole(u, select) {
  const role = select.value
  if (role === u.role) return
  if (role === 'admin' && !confirm(`Make ${u.username} an admin? They'll be able to change everyone's role.`)) {
    select.value = u.role   // put the <select> back
    return
  }

  saving.value = { ...saving.value, [u.user_id]: true }
  rowError.value = { ...rowError.value, [u.user_id]: '' }
  try {
    const res = await apiFetch(`/api/users/${u.user_id}/role`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ role }),
    })
    if (!res.ok) {
      const data = await res.json().catch(() => null)
      throw new Error(data?.errors?.join(' ') || data?.error || 'Failed to change role.')
    }
    const updated = await res.json()
    u.role = updated.role
  } catch (e) {
    rowError.value = { ...rowError.value, [u.user_id]: e.message }
    select.value = u.role   // put the <select> back
  } finally {
    saving.value = { ...saving.value, [u.user_id]: false }
  }
}

async function deleteUser(u) {
  if (!confirm(`Delete ${u.username}? Their reviews will be deleted too. This can't be undone.`)) return

  saving.value = { ...saving.value, [u.user_id]: true }
  rowError.value = { ...rowError.value, [u.user_id]: '' }
  try {
    const res = await apiFetch(`/api/users/${u.user_id}`, { method: 'DELETE' })
    if (!res.ok) {
      const data = await res.json().catch(() => null)
      throw new Error(data?.error || 'Failed to delete user.')
    }
    // Reload so the page fills back up (and steps back if it's now empty)
    if (items.value.length === 1 && page.value > 1) goTo(page.value - 1)
    else await reload()
  } catch (e) {
    rowError.value = { ...rowError.value, [u.user_id]: e.message }
  } finally {
    saving.value = { ...saving.value, [u.user_id]: false }
  }
}

// Why a row can't be deleted, or '' if it can
function deleteBlocked(u) {
  if (u.user_id === user.value?.id) return "You can't delete yourself"
  if (u.role === 'admin') return 'Change their role first to delete an admin'
  return ''
}
</script>

<template>
  <section class="admin-page">
    <header class="page-header">
      <h1>Admin</h1>
      <span v-if="total" class="count">{{ total }} users</span>
    </header>

    <p class="hint">
      Moderators can add, edit and delete media and directors, and delete any review.
      Admins can also change roles and delete users here.
      A new role takes effect within about 10 minutes.
    </p>

    <form class="search" role="search" @submit.prevent="submitSearch">
      <input
        v-model="search"
        type="search"
        placeholder="Search by username or email"
        aria-label="Search users"
      />
      <button class="button" type="submit">Search</button>
    </form>

    <div v-if="error" class="message">
      <p>{{ error }}</p>
      <button class="button" @click="reload">Try again</button>
    </div>

    <p v-else-if="loading && !items.length" class="message">Loading…</p>

    <p v-else-if="!items.length" class="message">No users found.</p>

    <template v-else>
      <div class="table-wrap" :class="{ dimmed: loading }">
        <table>
          <thead>
            <tr>
              <th scope="col" class="id">ID</th>
              <th scope="col">Username</th>
              <th scope="col" class="email">Email</th>
              <th scope="col">Role</th>
              <th scope="col"><span class="visually-hidden">Actions</span></th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="u in items" :key="u.user_id">
              <td class="id">{{ u.user_id }}</td>
              <td>
                {{ u.username }}
                <span v-if="u.user_id === user?.id" class="you">(you)</span>
                <span v-if="u.email" class="email-inline">{{ u.email }}</span>
              </td>
              <td class="email">{{ u.email || '—' }}</td>
              <td>
                <select
                  :value="u.role"
                  :disabled="u.user_id === user?.id || saving[u.user_id]"
                  :title="u.user_id === user?.id ? 'You can\'t change your own role' : ''"
                  :aria-label="`Role for ${u.username}`"
                  @change="changeRole(u, $event.target)"
                >
                  <option v-for="r in ROLES" :key="r" :value="r">{{ r }}</option>
                </select>
                <p v-if="rowError[u.user_id]" class="error">{{ rowError[u.user_id] }}</p>
              </td>
              <td class="actions">
                <button
                  class="danger"
                  :disabled="!!deleteBlocked(u) || saving[u.user_id]"
                  :title="deleteBlocked(u)"
                  :aria-label="`Delete ${u.username}`"
                  @click="deleteUser(u)"
                >
                  Delete
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <nav v-if="totalPages > 1" class="pager" aria-label="Pagination">
        <button class="button" :disabled="page <= 1" @click="goTo(page - 1)">← Prev</button>
        <span>Page {{ page }} of {{ totalPages }}</span>
        <button class="button" :disabled="page >= totalPages" @click="goTo(page + 1)">Next →</button>
      </nav>
    </template>
  </section>
</template>

<style scoped>
.admin-page {
  max-width: 1000px;
  margin: 0 auto;
  padding: 1.5rem;
}

.page-header {
  display: flex;
  align-items: baseline;
  gap: 0.75rem;
  margin-bottom: 0.5rem;
}

.page-header h1 {
  margin: 0;
}

.count,
.hint {
  opacity: 0.6;
}

.hint {
  margin: 0 0 1.25rem;
  font-size: 0.9rem;
}

.search {
  display: flex;
  gap: 0.5rem;
  margin-bottom: 1.25rem;
}

.search input {
  flex: 1;
  min-width: 0;
  padding: 0.5rem 0.75rem;
  border: 1px solid rgba(255, 255, 255, 0.15);
  border-radius: var(--radius, 8px);
  background: var(--surface, #1f1f1f);
  color: var(--text, #f5f5f5);
  font: inherit;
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

.table-wrap {
  overflow-x: auto;   /* table scrolls by itself on narrow screens, not the page */
  border: 1px solid rgba(255, 255, 255, 0.08);
  border-radius: var(--radius, 8px);
  transition: opacity 0.15s;
}

.table-wrap.dimmed {
  opacity: 0.5;
  pointer-events: none;
}

table {
  width: 100%;
  border-collapse: collapse;
}

th,
td {
  padding: 0.6rem 0.9rem;
  text-align: left;
  vertical-align: top;
  border-bottom: 1px solid rgba(255, 255, 255, 0.06);
}

tbody tr:last-child td {
  border-bottom: none;
}

th {
  font-size: 0.8rem;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.04em;
  opacity: 0.6;
  background: var(--surface, #1f1f1f);
}

.id {
  opacity: 0.5;
  font-variant-numeric: tabular-nums;
}

.email {
  opacity: 0.8;
  word-break: break-all;
}

.email-inline {
  display: none;
}

.you {
  opacity: 0.5;
  font-size: 0.85em;
}

select {
  padding: 0.3rem 0.5rem;
  border: 1px solid rgba(255, 255, 255, 0.15);
  border-radius: calc(var(--radius, 8px) - 2px);
  background: var(--surface, #1f1f1f);
  color: var(--text, #f5f5f5);
  font: inherit;
}

select:disabled {
  opacity: 0.5;
}

.actions {
  text-align: right;
}

.danger {
  padding: 0.3rem 0.7rem;
  border: 1px solid rgba(255, 107, 107, 0.4);
  border-radius: calc(var(--radius, 8px) - 2px);
  background: transparent;
  color: #ff6b6b;
  font: inherit;
  font-size: 0.9rem;
  cursor: pointer;
}

.danger:hover:not(:disabled) {
  background: rgba(255, 107, 107, 0.1);
}

.danger:disabled {
  opacity: 0.3;
  cursor: default;
}

.visually-hidden {
  position: absolute;
  width: 1px;
  height: 1px;
  overflow: hidden;
  clip: rect(0 0 0 0);
  white-space: nowrap;
}

.error {
  margin: 0.3rem 0 0;
  color: #ff6b6b;
  font-size: 0.85rem;
}

.pager {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 1rem;
  margin-top: 1.5rem;
}

.message {
  padding: 3rem 0;
  text-align: center;
  opacity: 0.8;
}

@media (max-width: 500px) {
  .admin-page {
    padding: 1rem;
  }

  th,
  td {
    padding: 0.5rem 0.6rem;
  }
}

/* No room for an email column: show it under the username instead */
@media (max-width: 600px) {
  .id,
  .email {
    display: none;
  }

  .email-inline {
    display: block;
    font-size: 0.8rem;
    opacity: 0.6;
    word-break: break-all;
  }
}
</style>

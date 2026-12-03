<script setup>
// The list of reviews, used on a media page and on the profile page.
// It shows each review and handles editing and deleting them itself; after
// a change it emits "changed" so the page can reload its current page.
//
// mine:      every review in the list belongs to the logged-in user (the
//            profile page), so they're all editable without checking user_id
// showMedia: show which title each review is about instead of who wrote it
import { ref } from 'vue'
import { apiFetch, user, isLoggedIn, isStaff, errorMessage } from '../composables/auth'
import { formatDate } from '../utils/format'

const props = defineProps({
  comments: { type: Array, required: true },
  loading: { type: Boolean, default: false },
  mine: { type: Boolean, default: false },
  showMedia: { type: Boolean, default: false },
})

const emit = defineEmits(['changed'])

const actionError = ref('')

function isOwn(comment) {
  return isLoggedIn.value && (props.mine || comment.user_id === user.value.id)
}

// You can edit your own reviews; moderators and admins can also delete anyone's
const canEdit = (c) => isOwn(c)
const canDelete = (c) => isOwn(c) || isStaff.value

function commentUrl(c) {
  return `/api/media/${c.media_id}/comments/${c.comment_id}`
}

// ─── Editing (one review at a time, in place) ──────────────────

const editingId = ref(null)
const editContent = ref('')
const editRating = ref(8)
const editSaving = ref(false)
const editError = ref('')

function startEdit(c) {
  editingId.value = c.comment_id
  editContent.value = c.content
  editRating.value = c.rating
  editError.value = ''
}

function cancelEdit() {
  editingId.value = null
}

async function saveEdit(c) {
  editSaving.value = true
  editError.value = ''
  try {
    const res = await apiFetch(commentUrl(c), {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ content: editContent.value, rating: editRating.value }),
    })
    if (!res.ok) throw new Error(await errorMessage(res, 'Failed to save review.'))
    editingId.value = null
    emit('changed')
  } catch (e) {
    editError.value = e.message
  } finally {
    editSaving.value = false
  }
}

// ─── Deleting ──────────────────────────────────────────────────

async function deleteComment(c) {
  if (!confirm('Delete this review?')) return
  actionError.value = ''
  const res = await apiFetch(commentUrl(c), { method: 'DELETE' })
  if (!res.ok) {
    actionError.value = await errorMessage(res, 'Failed to delete review.')
    return
  }
  if (editingId.value === c.comment_id) editingId.value = null
  emit('changed')
}
</script>

<template>
  <p v-if="actionError" class="error">{{ actionError }}</p>

  <!-- dimmed while the next/previous page loads -->
  <ul class="review-list" :class="{ dimmed: loading }">
    <li v-for="c in comments" :key="c.comment_id" class="review">
      <div class="review-head">
        <RouterLink v-if="showMedia" :to="`/media/${c.media_id}`" class="media-title">
          {{ c.media_title }}
        </RouterLink>
        <strong v-else>{{ c.username }}</strong>
        <span class="score">★ {{ c.rating }}/10</span>
        <span class="date">{{ formatDate(c.created_at) }}</span>
        <span class="review-actions">
          <button
            v-if="canEdit(c) && editingId !== c.comment_id"
            class="link-button"
            @click="startEdit(c)"
          >
            Edit
          </button>
          <button v-if="canDelete(c)" class="link-button danger" @click="deleteComment(c)">
            Delete
          </button>
        </span>
      </div>

      <form v-if="editingId === c.comment_id" class="edit-form" @submit.prevent="saveEdit(c)">
        <textarea v-model="editContent" rows="3" maxlength="2000" required />
        <div class="form-row">
          <label class="rating-select">
            Rating
            <select v-model.number="editRating">
              <option v-for="n in 10" :key="n" :value="n">{{ n }}</option>
            </select>
            / 10
          </label>
          <span class="edit-buttons">
            <button type="button" class="link-button" @click="cancelEdit">Cancel</button>
            <button class="submit" :disabled="editSaving">
              {{ editSaving ? 'Saving…' : 'Save' }}
            </button>
          </span>
        </div>
        <p v-if="editError" class="error">{{ editError }}</p>
      </form>
      <p v-else class="review-body">{{ c.content }}</p>
    </li>
  </ul>
</template>

<style scoped>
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
  gap: 0.75rem;
  flex-wrap: wrap;
}

.media-title {
  font-weight: 700;
  color: var(--text, #f5f5f5);
  text-decoration: none;
}

.media-title:hover {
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

.review-actions {
  display: flex;
  gap: 0.9rem;
  margin-left: auto;
}

.review-body {
  margin: 0.4rem 0 0;
  line-height: 1.55;
  white-space: pre-wrap;
}

/* ─── Edit form ─── */

.edit-form {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
  margin-top: 0.6rem;
}

textarea,
select {
  padding: 0.65rem 0.8rem;
  border: 1px solid rgba(255, 255, 255, 0.15);
  border-radius: var(--radius, 8px);
  background: rgba(255, 255, 255, 0.03);
  color: var(--text, #f5f5f5);
  font: inherit;
}

textarea {
  resize: vertical;
}

select {
  padding: 0.35rem 0.5rem;
}

textarea:focus,
select:focus {
  outline: none;
  border-color: var(--accent, #f5c518);
}

.form-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  flex-wrap: wrap;
}

.rating-select {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.edit-buttons {
  display: flex;
  align-items: center;
  gap: 1rem;
}

.submit {
  padding: 0.6rem 1.2rem;
  border: none;
  border-radius: var(--radius, 8px);
  background: var(--accent, #f5c518);
  color: #111;
  font: inherit;
  font-weight: 700;
  cursor: pointer;
}

.submit:disabled {
  opacity: 0.6;
  cursor: default;
}

.link-button {
  padding: 0;
  border: none;
  background: none;
  color: var(--text, #f5f5f5);
  font: inherit;
  font-size: 0.85rem;
  opacity: 0.5;
  cursor: pointer;
}

.link-button:hover {
  opacity: 1;
}

.link-button.danger:hover {
  color: #ff8a8a;
}

.error {
  margin: 0.5rem 0;
  color: #ff8a8a;
  font-size: 0.9rem;
}
</style>

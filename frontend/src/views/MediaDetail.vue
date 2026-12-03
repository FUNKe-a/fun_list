<script setup>
import ArrowIcon from '../components/ArrowIcon.vue'
import { ref, computed, watch } from 'vue'
import { useRoute } from 'vue-router'
import { apiFetch, user, isLoggedIn } from '../composables/auth'
import { toYear, formatDate } from '../utils/format'
import StaffDeleteButton from '../components/StaffDeleteButton.vue'

const route = useRoute()

// ─── State ─────────────────────────────────────────────────────

const media = ref(null)
const director = ref(null)
const loading = ref(true)
const error = ref('')

const COMMENTS_PER_PAGE = 5

const comments = ref([])            // only the current page's reviews
const commentsLoading = ref(false)
const commentsError = ref('')

// The backend pages with a "before" cursor ("reviews older than id X"), not page numbers.
// cursors[i] is the "before" value for page i+1. Page 1 is always 0 (= newest).
// Remembering them is what makes the "back" arrow possible.
const cursors = ref([0])
const pageIndex = ref(0)
const hasNext = ref(false)

const newContent = ref('')
const newRating = ref(8)
const posting = ref(false)
const postError = ref('')

const year = computed(() => toYear(media.value?.released_at))
const initial = computed(() => media.value?.title?.trim()[0]?.toUpperCase() ?? '?')
const hasPrev = computed(() => pageIndex.value > 0)
const isStaff = computed(() => ['moderator', 'admin'].includes(user.value?.role))

function canEdit(comment) {
  return isLoggedIn.value && comment.user_id === user.value.id
}

function canDelete(comment) {
  return isLoggedIn.value && (isStaff.value || comment.username === user.value.username)
}

// Pull a readable message out of an error response
// (works with {"errors": [...]}, {"message": "..."} or {"error": "..."}).
async function errorMessage(res, fallback) {
  const data = await res.json().catch(() => null)
  if (Array.isArray(data?.errors)) return data.errors.join(' ')
  return data?.message || data?.error || fallback
}

// ─── Loading ───────────────────────────────────────────────────

// Bumped on every load, so answers for something we've already left get ignored
let latest = 0           // media loads
let latestComments = 0   // review-page loads

async function load(id) {
  const requestId = ++latest
  latestComments++       // any reviews still loading belong to the previous title: ignore them
  loading.value = true
  error.value = ''
  media.value = null
  director.value = null
  comments.value = []
  resetCommentPaging()

  try {
    const res = await apiFetch(`/api/media/${id}`)
    if (requestId !== latest) return
    if (res.status === 404 || res.status === 400) throw new Error("This title doesn't exist.")
    if (!res.ok) throw new Error(await errorMessage(res, 'Failed to load.'))
    const data = await res.json()
    if (requestId !== latest) return
    media.value = data
  } catch (e) {
    if (requestId === latest) error.value = e.message
    return
  } finally {
    if (requestId === latest) loading.value = false
  }

  // Director + first page of reviews load in parallel; the page is already visible
  loadDirector(media.value.director_id, requestId)
  loadComments()
}

async function loadDirector(directorId, requestId) {
  try {
    const res = await apiFetch(`/api/directors/${directorId}`)
    if (!res.ok) return
    const data = await res.json()
    if (requestId === latest) director.value = data
  } catch {
    // not critical: the page just won't show "Directed by"
  }
}

function resetCommentPaging() {
  cursors.value = [0]
  pageIndex.value = 0
  hasNext.value = false
}

// Loads the page at pageIndex and REPLACES the list with it.
async function loadComments() {
  const requestId = ++latestComments
  const mediaId = media.value.media_id
  commentsLoading.value = true
  commentsError.value = ''

  try {
    const before = cursors.value[pageIndex.value]

    // Ask for ONE extra review. If it comes back, there's definitely a next page.
    // (The backend's own next_before only means "this page was full", which
    // gives an empty last page when the count is an exact multiple of 5.)
    const res = await apiFetch(
      `/api/media/${mediaId}/comments?before=${before}&page_size=${COMMENTS_PER_PAGE + 1}`,
    )
    if (!res.ok) throw new Error(await errorMessage(res, 'Failed to load reviews.'))
    const data = await res.json()
    if (requestId !== latestComments) return   // user already clicked elsewhere

    const rows = data.comments ?? []

    // This page is now empty (e.g. you deleted its last review) → go back one
    if (rows.length === 0 && pageIndex.value > 0) {
      pageIndex.value--
      cursors.value = cursors.value.slice(0, pageIndex.value + 1)
      return loadComments()
    }

    hasNext.value = rows.length > COMMENTS_PER_PAGE
    comments.value = rows.slice(0, COMMENTS_PER_PAGE)
  } catch (e) {
    if (requestId === latestComments) commentsError.value = e.message
  } finally {
    if (requestId === latestComments) commentsLoading.value = false
  }
}

function nextPage() {
  if (!hasNext.value || commentsLoading.value) return

  // Next page = everything older than the last review currently shown
  const lastShown = comments.value[comments.value.length - 1].comment_id
  cursors.value = [...cursors.value.slice(0, pageIndex.value + 1), lastShown]
  pageIndex.value++
  loadComments()
}

function prevPage() {
  if (!hasPrev.value || commentsLoading.value) return
  pageIndex.value--
  loadComments()
}

// Load now, and again when going from /media/1 to /media/2
// (Vue reuses the same component, so this won't re-run on its own)
watch(() => route.params.id, (id) => { if (id) load(id) }, { immediate: true })

// ─── Actions ───────────────────────────────────────────────────

async function postComment() {
  postError.value = ''
  posting.value = true
  try {
    const res = await apiFetch(`/api/media/${media.value.media_id}/comments`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        content: newContent.value,
        rating: newRating.value,
      }),
    })
    if (!res.ok) throw new Error(await errorMessage(res, 'Failed to post review.'))
    newContent.value = ''

    // Newest reviews are on page 1, so jump there to show it
    resetCommentPaging()
    await loadComments()
  } catch (e) {
    postError.value = e.message
  } finally {
    posting.value = false
  }
}

// ─── Editing your own review (one at a time, in place) ─────────

const editingId = ref(null)
const editContent = ref('')
const editRating = ref(8)
const editSaving = ref(false)
const editError = ref('')

function startEdit(comment) {
  editingId.value = comment.comment_id
  editContent.value = comment.content
  editRating.value = comment.rating
  editError.value = ''
}

function cancelEdit() {
  editingId.value = null
}

async function saveEdit(comment) {
  editSaving.value = true
  editError.value = ''
  try {
    const res = await apiFetch(`/api/media/${comment.media_id}/comments/${comment.comment_id}`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ content: editContent.value, rating: editRating.value }),
    })
    if (!res.ok) throw new Error(await errorMessage(res, 'Failed to save review.'))
    const updated = await res.json()
    comment.content = updated.content
    comment.rating = updated.rating
    editingId.value = null
  } catch (e) {
    editError.value = e.message
  } finally {
    editSaving.value = false
  }
}

async function deleteComment(comment) {
  if (!confirm('Delete this review?')) return
  const res = await apiFetch(
    `/api/media/${comment.media_id}/comments/${comment.comment_id}`,
    { method: 'DELETE' },
  )
  if (!res.ok) {
    commentsError.value = await errorMessage(res, 'Failed to delete review.')
    return
  }

  // Reload this page so it fills back up to 5 (steps back by itself if it's now empty)
  await loadComments()
}
</script>

<template>
  <section class="detail-page">
    <p v-if="loading" class="message">Loading…</p>

    <div v-else-if="error" class="message">
      <p>{{ error }}</p>
      <RouterLink to="/media"><ArrowIcon direction="left" /> Back to all media</RouterLink>
    </div>

    <template v-else-if="media">
      <div class="top-bar">
        <RouterLink to="/media" class="back"><ArrowIcon direction="left" /> All media</RouterLink>
        <div class="staff-actions">
          <RouterLink v-if="isStaff" :to="`/media/${media.media_id}/edit`" class="staff-link">Edit</RouterLink>
          <StaffDeleteButton
            :url="`/api/media/${media.media_id}`"
            :confirm-text="`Delete “${media.title}”? All of its reviews will be deleted too. This can't be undone.`"
            redirect="/media"
          />
        </div>
      </div>

      <!-- ─── Top: poster + info ─── -->
      <div class="hero">
        <div class="poster placeholder">{{ initial }}</div>

        <div class="details">
          <h1>
            {{ media.title }}
            <span v-if="year" class="year">({{ year }})</span>
          </h1>

          <p v-if="director" class="director">
            Directed by
            <RouterLink :to="`/directors/${director.director_id}`">{{ director.name }}</RouterLink>
          </p>

          <p v-if="media.synopsis" class="synopsis">{{ media.synopsis }}</p>
        </div>
      </div>

      <!-- ─── Reviews ─── -->
      <section class="reviews">
        <h2>Reviews</h2>

        <form v-if="isLoggedIn" class="review-form" @submit.prevent="postComment">
          <textarea
            v-model="newContent"
            rows="3"
            maxlength="2000"
            placeholder="What did you think?"
            required
          />
          <div class="form-row">
            <label class="rating-select">
              Rating
              <select v-model.number="newRating">
                <option v-for="n in 10" :key="n" :value="n">{{ n }}</option>
              </select>
              / 10
            </label>
            <button class="submit" :disabled="posting">
              {{ posting ? 'Posting…' : 'Post review' }}
            </button>
          </div>
          <p v-if="postError" class="error">{{ postError }}</p>
        </form>

        <p v-else class="hint">
          <RouterLink :to="{ path: '/login', query: { redirect: route.fullPath } }">Log in</RouterLink>
          to leave a review.
        </p>

        <p v-if="!commentsLoading && !comments.length && !commentsError" class="hint">
          No reviews yet.
        </p>

        <!-- dimmed while the next/previous page loads -->
        <ul class="review-list" :class="{ dimmed: commentsLoading }">
          <li v-for="c in comments" :key="c.comment_id" class="review">
            <div class="review-head">
              <strong>{{ c.username }}</strong>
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
                <button v-if="canDelete(c)" class="link-button danger" @click="deleteComment(c)">Delete</button>
              </span>
            </div>

            <form
              v-if="editingId === c.comment_id"
              class="review-form edit"
              @submit.prevent="saveEdit(c)"
            >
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

        <p v-if="commentsError" class="error">
          {{ commentsError }}
          <button class="link-button retry" @click="loadComments()">Retry</button>
        </p>

        <nav v-if="hasPrev || hasNext" class="pager">
          <button
            class="arrow"
            :disabled="!hasPrev || commentsLoading"
            @click="prevPage"
          ><ArrowIcon direction="left" /></button>
          <span>Page {{ pageIndex + 1 }}</span>
          <button
            class="arrow"
            :disabled="!hasNext || commentsLoading"
            @click="nextPage"
          ><ArrowIcon direction="right" /></button>
        </nav>
      </section>
    </template>
  </section>
</template>

<style scoped>
.detail-page {
  max-width: 960px;
  margin: 0 auto;
  padding: 1.5rem;
}

.message {
  padding: 3rem 0;
  text-align: center;
  opacity: 0.8;
}

/* Back link on the left, staff-only Delete on the right */
.top-bar {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 1rem;
  margin-bottom: 1.25rem;
}

.back {
  display: inline-block;
  color: var(--text, #f5f5f5);
  opacity: 0.6;
  text-decoration: none;
}

.back:hover {
  opacity: 1;
}

/* ─── Hero ─── */

.hero {
  display: grid;
  grid-template-columns: 240px 1fr;
  gap: 2rem;
  align-items: start;
}

.poster {
  width: 100%;
  aspect-ratio: 2 / 3;
  border-radius: var(--radius, 8px);
}

.placeholder {
  display: grid;
  place-items: center;
  font-size: 4rem;
  font-weight: 800;
  color: var(--accent, #f5c518);
  background: linear-gradient(160deg, #2a2a2a, #161616);
}

h1 {
  margin: 0;
  font-size: 2rem;
  line-height: 1.2;
}

.year {
  font-weight: 400;
  opacity: 0.55;
}

.director {
  margin: 0.5rem 0 0;
  opacity: 0.85;
}

.director a {
  color: var(--accent, #f5c518);
  text-decoration: none;
}

.director a:hover {
  text-decoration: underline;
}

.synopsis {
  margin: 1.25rem 0 0;
  line-height: 1.65;
  opacity: 0.9;
  white-space: pre-wrap;   /* keep line breaks from the database */
}

/* ─── Reviews ─── */

.reviews {
  margin-top: 3rem;
}

.reviews h2 {
  margin: 0 0 1rem;
  font-size: 1.3rem;
}

.review-form {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
  margin-bottom: 1.5rem;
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

textarea:focus,
select:focus {
  outline: none;
  border-color: var(--accent, #f5c518);
}

select {
  padding: 0.35rem 0.5rem;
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

.review-form.edit {
  margin: 0.6rem 0 0;
}

.edit-buttons {
  display: flex;
  align-items: center;
  gap: 1rem;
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

.review-body {
  margin: 0.4rem 0 0;
  line-height: 1.55;
  white-space: pre-wrap;
}

.hint {
  opacity: 0.7;
}

.hint a {
  color: var(--accent, #f5c518);
}

.error {
  margin: 0;
  color: #ff8a8a;
  font-size: 0.9rem;
}

.retry {
  margin-left: 0.5rem;
  color: var(--accent, #f5c518);
  opacity: 1;
}

/* ─── Pager ─── */

.pager {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 1rem;
  margin-top: 1rem;
  padding-top: 1rem;
  border-top: 1px solid rgba(255, 255, 255, 0.08);
}

.arrow {
  width: 2.4rem;
  height: 2.4rem;
  display: grid;
  place-items: center;
  border: 1px solid rgba(255, 255, 255, 0.15);
  border-radius: 50%;
  background: transparent;
  color: var(--text, #f5f5f5);
  font: inherit;
  font-size: 1.1rem;
  cursor: pointer;
}

.arrow:hover:not(:disabled) {
  background: rgba(255, 255, 255, 0.06);
}

.arrow:disabled {
  opacity: 0.3;
  cursor: default;
}

/* ─── Phones: stack poster above info ─── */

@media (max-width: 640px) {
  .detail-page {
    padding: 1rem;
  }

  .hero {
    grid-template-columns: 1fr;
    gap: 1.25rem;
  }

  .poster {
    max-width: 200px;
  }

  h1 {
    font-size: 1.6rem;
  }
}
</style>

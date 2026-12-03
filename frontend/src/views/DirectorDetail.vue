<script setup>
import ArrowIcon from '../components/ArrowIcon.vue'
import { ref, computed, watch, nextTick } from 'vue'
import { useRoute } from 'vue-router'
import { apiFetch, isStaff } from '../composables/auth'
import { usePagedList } from '../composables/usePagedList'
import { toYear, initials } from '../utils/format'
import MediaCard from '../components/MediaCard.vue'
import StaffDeleteButton from '../components/StaffDeleteButton.vue'

const route = useRoute()

// ─── Director info ─────────────────────────────────────────────

const director = ref(null)
const loading = ref(true)
const error = ref('')

// "1946 –" while alive, "1899 – 1980" if they've died, nothing if unknown
const lifespan = computed(() => {
  if (!director.value) return ''
  const born = toYear(director.value.date_of_birth)
  const died = toYear(director.value.date_of_death)
  if (!born && !died) return ''
  return `${born || '?'} – ${died}`
})

// Bumped on every load, so answers for a director we've already left get ignored
let latest = 0

async function loadDirector(id) {
  const requestId = ++latest
  loading.value = true
  error.value = ''
  director.value = null

  try {
    const res = await apiFetch(`/api/directors/${id}`)
    if (requestId !== latest) return
    if (res.status === 404 || res.status === 400) throw new Error("This director doesn't exist.")
    if (!res.ok) throw new Error('Failed to load director.')
    const data = await res.json()
    if (requestId === latest) director.value = data
  } catch (e) {
    if (requestId === latest) error.value = e.message
  } finally {
    if (requestId === latest) loading.value = false
  }
}

// Load now, and again when going from /directors/1 to /directors/2
watch(() => route.params.id, (id) => { if (id) loadDirector(id) }, { immediate: true })

// ─── Filmography (paged, 12 per page: fills 6, 4, 3 and 2 columns evenly) ───

const filmography = ref(null)   // template ref, to scroll back to the grid on page change

const {
  items: media,
  total,
  page,
  totalPages,
  loading: mediaLoading,
  error: mediaError,
  goTo,
  reload: reloadMedia,
} = usePagedList(() => `/api/directors/${route.params.id}/media`, 12, { scrollToTop: false })

async function changePage(p) {
  goTo(p)
  await nextTick()
  filmography.value?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}
</script>

<template>
  <section class="detail-page">
    <p v-if="loading" class="message">Loading…</p>

    <div v-else-if="error" class="message">
      <p>{{ error }}</p>
      <RouterLink to="/directors"><ArrowIcon direction="left" /> Back to all directors</RouterLink>
    </div>

    <template v-else-if="director">
      <div class="top-bar">
        <RouterLink to="/directors" class="back"><ArrowIcon direction="left" /> All directors</RouterLink>
        <div class="staff-actions">
          <RouterLink v-if="isStaff" :to="`/directors/${director.director_id}/edit`" class="staff-link">Edit</RouterLink>
          <StaffDeleteButton
            :url="`/api/directors/${director.director_id}`"
            :confirm-text="`Delete ${director.name}? This can't be undone.`"
            redirect="/directors"
          />
        </div>
      </div>

      <!-- ─── Top: avatar + info ─── -->
      <div class="hero">
        <div class="avatar">{{ initials(director.name) }}</div>

        <div class="details">
          <h1>{{ director.name }}</h1>
          <p v-if="lifespan" class="lifespan">{{ lifespan }}</p>
          <p v-if="director.biography" class="bio">{{ director.biography }}</p>
        </div>
      </div>

      <!-- ─── Filmography ─── -->
      <section ref="filmography" class="filmography">
        <h2>
          Filmography
          <span v-if="total" class="count">{{ total }}</span>
          <RouterLink
            v-if="isStaff"
            :to="{ path: '/media/new', query: { director_id: director.director_id } }"
            class="staff-link add-media"
          >
            + Add media
          </RouterLink>
        </h2>

        <div v-if="mediaError" class="hint">
          <p class="error">{{ mediaError }}</p>
          <button class="pager-button" @click="reloadMedia">Try again</button>
        </div>

        <p v-else-if="mediaLoading && !media.length" class="hint">Loading…</p>

        <p v-else-if="!media.length" class="hint">No media for this director yet.</p>

        <template v-else>
          <!-- keep showing the old page (dimmed) while the next one loads -->
          <div class="grid" :class="{ dimmed: mediaLoading }">
            <MediaCard v-for="item in media" :key="item.media_id" :media="item" />
          </div>

          <nav v-if="totalPages > 1" class="pager">
            <button class="pager-button" :disabled="page <= 1" @click="changePage(page - 1)"><ArrowIcon direction="left" /> Prev</button>
            <span>Page {{ page }} of {{ totalPages }}</span>
            <button class="pager-button" :disabled="page >= totalPages" @click="changePage(page + 1)">Next <ArrowIcon direction="right" /></button>
          </nav>
        </template>
      </section>
    </template>
  </section>
</template>

<style scoped>
.detail-page {
  max-width: 1200px;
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
  grid-template-columns: 160px 1fr;
  gap: 2rem;
  align-items: start;
}

.avatar {
  width: 160px;
  aspect-ratio: 1;
  border-radius: 50%;
  display: grid;
  place-items: center;
  font-size: 3rem;
  font-weight: 800;
  color: var(--accent, #f5c518);
  background: linear-gradient(160deg, #2a2a2a, #161616);
  border: 1px solid rgba(255, 255, 255, 0.08);
}

h1 {
  margin: 0;
  font-size: 2rem;
  line-height: 1.2;
}

.lifespan {
  margin: 0.35rem 0 0;
  opacity: 0.6;
}

.bio {
  margin: 1.25rem 0 0;
  max-width: 70ch;          /* keep long bios readable */
  line-height: 1.65;
  opacity: 0.9;
  white-space: pre-wrap;
}

/* ─── Filmography ─── */

.filmography {
  margin-top: 3rem;
  scroll-margin-top: 5rem;   /* when scrolled to, stop below the sticky header */
}

.filmography h2 {
  display: flex;
  align-items: baseline;
  gap: 0.6rem;
  margin: 0 0 1rem;
  font-size: 1.3rem;
}

.add-media {
  margin-left: auto;
  font-weight: 500;
}

.count {
  font-size: 1rem;
  font-weight: 400;
  opacity: 0.5;
}

.grid {
  display: grid;
  grid-template-columns: repeat(6, 1fr);
  gap: 1rem;
  transition: opacity 0.15s;
}

.grid.dimmed {
  opacity: 0.5;
  pointer-events: none;
}

.pager {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 1rem;
  margin-top: 1.5rem;
}

.pager-button {
  padding: 0.5rem 0.9rem;
  border: 1px solid rgba(255, 255, 255, 0.15);
  border-radius: var(--radius, 8px);
  background: transparent;
  color: var(--text, #f5f5f5);
  font: inherit;
  cursor: pointer;
}

.pager-button:hover:not(:disabled) {
  background: rgba(255, 255, 255, 0.06);
}

.pager-button:disabled {
  opacity: 0.35;
  cursor: default;
}

.hint {
  opacity: 0.7;
}

.error {
  margin: 0 0 0.75rem;
  color: #ff8a8a;
}

@media (max-width: 1000px) {
  .grid { grid-template-columns: repeat(4, 1fr); }
}

@media (max-width: 700px) {
  .grid { grid-template-columns: repeat(3, 1fr); }

  .hero {
    grid-template-columns: 1fr;
    justify-items: center;
    text-align: center;
    gap: 1.25rem;
  }

  .avatar {
    width: 120px;
    font-size: 2.4rem;
  }

  .bio {
    text-align: left;
  }
}

@media (max-width: 500px) {
  .detail-page { padding: 1rem; }

  .grid {
    grid-template-columns: repeat(2, 1fr);
    gap: 0.75rem;
  }

  h1 { font-size: 1.6rem; }
}
</style>

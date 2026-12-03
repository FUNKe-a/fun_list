<script setup>
import ArrowIcon from '../components/ArrowIcon.vue'
import { ref, computed, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { apiFetch, errorMessage } from '../composables/auth'
import { toDateInput, fromDateInput } from '../utils/format'

// /media/new → add, /media/:id/edit → edit
const route = useRoute()
const router = useRouter()
const editId = computed(() => route.params.id ?? null)

const title = ref('')
const directorId = ref('')
const releasedAt = ref('')   // "YYYY-MM-DD"
const synopsis = ref('')

const directors = ref([])
const loading = ref(true)
const loadError = ref('')
const saving = ref(false)
const error = ref('')

// The backend pages directors at most 100 at a time; get them all for the dropdown
async function loadAllDirectors() {
  const all = []
  for (let page = 1; ; page++) {
    const res = await apiFetch(`/api/directors?page=${page}&page_size=100`)
    if (!res.ok) throw new Error('Failed to load directors.')
    const data = await res.json()
    all.push(...data.items)
    if (all.length >= data.total || !data.items.length) break
  }
  return all.sort((a, b) => a.name.localeCompare(b.name))
}

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    const [dirs, media] = await Promise.all([
      loadAllDirectors(),
      editId.value ? apiFetch(`/api/media/${editId.value}`) : null,
    ])
    directors.value = dirs

    if (media) {
      if (!media.ok) throw new Error(media.status === 404 ? "This title doesn't exist." : 'Failed to load media.')
      const m = await media.json()
      title.value = m.title
      directorId.value = m.director_id
      releasedAt.value = toDateInput(m.released_at)
      synopsis.value = m.synopsis ?? ''
    } else {
      title.value = ''
      // "Add media" from a director's page pre-selects that director
      directorId.value = route.query.director_id ? Number(route.query.director_id) : ''
      releasedAt.value = ''
      synopsis.value = ''
    }
  } catch (e) {
    loadError.value = e.message
  } finally {
    loading.value = false
  }
}

watch(editId, load, { immediate: true })

async function save() {
  saving.value = true
  error.value = ''
  try {
    const res = await apiFetch(editId.value ? `/api/media/${editId.value}` : '/api/media', {
      method: editId.value ? 'PUT' : 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        title: title.value,
        director_id: Number(directorId.value) || 0,
        released_at: fromDateInput(releasedAt.value),
        synopsis: synopsis.value.trim() || null,
      }),
    })
    if (!res.ok) throw new Error(await errorMessage(res, 'Failed to save.'))
    const saved = await res.json()
    router.push(`/media/${saved.media_id}`)
  } catch (e) {
    error.value = e.message
  } finally {
    saving.value = false
  }
}

const backTo = computed(() => (editId.value ? `/media/${editId.value}` : '/media'))
</script>

<template>
  <section class="edit-page">
    <RouterLink :to="backTo" class="back"><ArrowIcon direction="left" /> Back</RouterLink>
    <h1>{{ editId ? 'Edit media' : 'Add media' }}</h1>

    <p v-if="loading" class="message">Loading…</p>

    <div v-else-if="loadError" class="message">
      <p>{{ loadError }}</p>
      <RouterLink to="/media"><ArrowIcon direction="left" /> Back to all media</RouterLink>
    </div>

    <form v-else class="edit-form" @submit.prevent="save">
      <p v-if="error" class="error">{{ error }}</p>

      <label class="field">
        <span>Title</span>
        <input v-model="title" required maxlength="300" />
      </label>

      <div class="row">
        <label class="field">
          <span>Director</span>
          <select v-model="directorId" required>
            <option value="" disabled>Choose a director…</option>
            <option v-for="d in directors" :key="d.director_id" :value="d.director_id">
              {{ d.name }}
            </option>
          </select>
        </label>

        <label class="field">
          <span>Release date <span class="optional">(optional)</span></span>
          <input v-model="releasedAt" type="date" />
        </label>
      </div>

      <p v-if="!directors.length" class="hint">
        There are no directors yet. <RouterLink to="/directors/new">Add one first.</RouterLink>
      </p>

      <label class="field">
        <span>Synopsis <span class="optional">(optional)</span></span>
        <textarea v-model="synopsis" rows="5" />
      </label>

      <div class="actions">
        <button class="save" :disabled="saving">
          {{ saving ? 'Saving…' : editId ? 'Save changes' : 'Add media' }}
        </button>
        <RouterLink :to="backTo" class="cancel">Cancel</RouterLink>
      </div>
    </form>
  </section>
</template>

<script setup>
import ArrowIcon from '../components/ArrowIcon.vue'
import { ref, computed, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { apiFetch, errorMessage } from '../composables/auth'
import { toDateInput, fromDateInput } from '../utils/format'

// /directors/new → add, /directors/:id/edit → edit
const route = useRoute()
const router = useRouter()
const editId = computed(() => route.params.id ?? null)

const name = ref('')
const born = ref('')   // "YYYY-MM-DD"
const died = ref('')
const biography = ref('')

const loading = ref(false)
const loadError = ref('')
const saving = ref(false)
const error = ref('')

async function load() {
  name.value = ''
  born.value = ''
  died.value = ''
  biography.value = ''
  loadError.value = ''
  if (!editId.value) return

  loading.value = true
  try {
    const res = await apiFetch(`/api/directors/${editId.value}`)
    if (!res.ok) throw new Error(res.status === 404 ? "This director doesn't exist." : 'Failed to load director.')
    const d = await res.json()
    name.value = d.name
    born.value = toDateInput(d.date_of_birth)
    died.value = toDateInput(d.date_of_death)
    biography.value = d.biography ?? ''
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
    const res = await apiFetch(editId.value ? `/api/directors/${editId.value}` : '/api/directors', {
      method: editId.value ? 'PUT' : 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        name: name.value,
        date_of_birth: fromDateInput(born.value),
        date_of_death: fromDateInput(died.value),
        biography: biography.value.trim() || null,
      }),
    })
    if (!res.ok) throw new Error(await errorMessage(res, 'Failed to save.'))
    const saved = await res.json()
    router.push(`/directors/${saved.director_id}`)
  } catch (e) {
    error.value = e.message
  } finally {
    saving.value = false
  }
}

const backTo = computed(() => (editId.value ? `/directors/${editId.value}` : '/directors'))
</script>

<template>
  <section class="edit-page">
    <RouterLink :to="backTo" class="back"><ArrowIcon direction="left" /> Back</RouterLink>
    <h1>{{ editId ? 'Edit director' : 'Add director' }}</h1>

    <p v-if="loading" class="message">Loading…</p>

    <div v-else-if="loadError" class="message">
      <p>{{ loadError }}</p>
      <RouterLink to="/directors"><ArrowIcon direction="left" /> Back to all directors</RouterLink>
    </div>

    <form v-else class="edit-form" @submit.prevent="save">
      <p v-if="error" class="error">{{ error }}</p>

      <label class="field">
        <span>Name</span>
        <input v-model="name" required maxlength="200" />
      </label>

      <div class="row">
        <label class="field">
          <span>Born <span class="optional">(optional)</span></span>
          <input v-model="born" type="date" />
        </label>

        <label class="field">
          <span>Died <span class="optional">(optional)</span></span>
          <input v-model="died" type="date" :min="born || undefined" />
        </label>
      </div>

      <label class="field">
        <span>Biography <span class="optional">(optional)</span></span>
        <textarea v-model="biography" rows="6" />
      </label>

      <div class="actions">
        <button class="save" :disabled="saving">
          {{ saving ? 'Saving…' : editId ? 'Save changes' : 'Add director' }}
        </button>
        <RouterLink :to="backTo" class="cancel">Cancel</RouterLink>
      </div>
    </form>
  </section>
</template>

<script setup>
import { ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import { apiFetch, user } from '../composables/auth'

// A "Delete" button only moderators and admins see. Asks first, sends
// DELETE to `url`, then goes to `redirect`. Shows the server's error
// (e.g. "director still has media") if it refuses.
const props = defineProps({
  url: { type: String, required: true },
  confirmText: { type: String, required: true },
  redirect: { type: String, required: true },
})

const router = useRouter()
const isStaff = computed(() => ['moderator', 'admin'].includes(user.value?.role))
const deleting = ref(false)
const error = ref('')

async function remove() {
  if (!confirm(props.confirmText)) return
  deleting.value = true
  error.value = ''
  try {
    const res = await apiFetch(props.url, { method: 'DELETE' })
    if (!res.ok) {
      const data = await res.json().catch(() => null)
      throw new Error(data?.error || 'Failed to delete.')
    }
    router.push(props.redirect)
  } catch (e) {
    error.value = e.message
  } finally {
    deleting.value = false
  }
}
</script>

<template>
  <div v-if="isStaff" class="staff-delete">
    <button class="danger" :disabled="deleting" @click="remove">
      {{ deleting ? 'Deleting…' : 'Delete' }}
    </button>
    <p v-if="error" class="error" role="alert">{{ error }}</p>
  </div>
</template>

<style scoped>
.staff-delete {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 0.35rem;
}

.danger {
  padding: 0.4rem 0.9rem;
  border: 1px solid rgba(255, 107, 107, 0.4);
  border-radius: var(--radius, 8px);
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
  opacity: 0.5;
  cursor: default;
}

.error {
  margin: 0;
  max-width: 22rem;
  color: #ff8a8a;
  font-size: 0.85rem;
  text-align: right;
}
</style>

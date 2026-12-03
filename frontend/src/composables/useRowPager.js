import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { apiFetch } from './auth'

// How many cards fit in one row at the current screen width.
// Shared by every row on the page, so they always line up.
const BREAKPOINTS = [
  { query: '(min-width: 1100px)', count: 6 },
  { query: '(min-width: 800px)', count: 4 },
  { query: '(min-width: 520px)', count: 3 },
]

export function usePerRow() {
  const perRow = ref(2)
  const lists = BREAKPOINTS.map((b) => ({ ...b, mql: window.matchMedia(b.query) }))

  function update() {
    perRow.value = lists.find((b) => b.mql.matches)?.count ?? 2
  }

  update()
  onMounted(() => lists.forEach((b) => b.mql.addEventListener('change', update)))
  onUnmounted(() => lists.forEach((b) => b.mql.removeEventListener('change', update)))
  return perRow
}

// One row of a list, paged with arrows. Unlike usePagedList, the page lives
// in the component (not ?page= in the URL), so several rows can sit on one page.
// Backend shape: GET {endpoint}?page=1&page_size=N → { items: [...], total: N }
export function useRowPager(endpoint, perRow) {
  const items = ref([])
  const total = ref(0)
  const page = ref(1)
  const loading = ref(false)
  const error = ref('')

  const totalPages = computed(() => Math.max(1, Math.ceil(total.value / perRow.value)))

  let latest = 0

  async function load() {
    const requestId = ++latest
    loading.value = true
    error.value = ''
    try {
      const res = await apiFetch(`${endpoint}?page=${page.value}&page_size=${perRow.value}`)
      if (!res.ok) throw new Error(`Failed to load (${res.status})`)
      const data = await res.json()
      if (requestId !== latest) return   // a newer request is on its way
      items.value = data.items
      total.value = data.total
    } catch (e) {
      if (requestId === latest) error.value = e.message
    } finally {
      if (requestId === latest) loading.value = false
    }
  }

  function prev() {
    if (page.value > 1) page.value--
  }

  function next() {
    if (page.value < totalPages.value) page.value++
  }

  // When the row gets wider or narrower, stay near the same items:
  // keep the first card that was showing on screen.
  watch(perRow, (now, before) => {
    const firstIndex = (page.value - 1) * before
    page.value = Math.floor(firstIndex / now) + 1
  })

  watch([page, perRow], load, { immediate: true })

  return { items, total, page, totalPages, loading, error, prev, next, reload: load }
}

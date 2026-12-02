import { ref, computed, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { apiFetch } from './auth'

// Loads one page of a list from the backend.
// Backend shape: GET {endpoint}?page=1&page_size=20 → { items: [...], total: N }
//
// endpoint: a string ('/api/media') or a function returning one
//           (() => `/api/directors/${route.params.id}/media`) when it depends on the URL.
// options.scrollToTop: scroll the window up after changing page (default true).
export function usePagedList(endpoint, pageSize = 20, { scrollToTop = true } = {}) {
  const route = useRoute()
  const router = useRouter()

  // The route this list belongs to. Used below so that leaving the page
  // (which changes route.params / route.query too) doesn't fire a pointless request.
  const ownRoute = route.matched[route.matched.length - 1]

  const items = ref([])
  const total = ref(0)
  const loading = ref(false)
  const error = ref('')

  const url = computed(() => (typeof endpoint === 'function' ? endpoint() : endpoint))

  // The page number lives in the URL (?page=2), so refresh/back/links work
  const page = computed(() => Math.max(1, Number(route.query.page) || 1))
  const totalPages = computed(() => Math.max(1, Math.ceil(total.value / pageSize)))

  let latestRequest = 0

  async function load() {
    const requestId = ++latestRequest
    loading.value = true
    error.value = ''

    try {
      const sep = url.value.includes('?') ? '&' : '?'   // endpoint may already have ?q=…
      const res = await apiFetch(`${url.value}${sep}page=${page.value}&page_size=${pageSize}`)
      if (!res.ok) throw new Error(`Failed to load (${res.status})`)
      const data = await res.json()

      // If the user clicked to another page meanwhile, ignore this older answer
      if (requestId !== latestRequest) return

      items.value = data.items
      total.value = data.total
    } catch (e) {
      if (requestId === latestRequest) error.value = e.message
    } finally {
      if (requestId === latestRequest) loading.value = false
    }
  }

  function goTo(p) {
    router.push({ query: { ...route.query, page: p } })
    if (scrollToTop) window.scrollTo({ top: 0, behavior: 'smooth' })
  }

  // Load now, and again whenever the endpoint or ?page= changes
  watch(
    [url, page],
    ([newUrl], [oldUrl] = []) => {
      if (!route.matched.includes(ownRoute) || !newUrl) return   // we're leaving this page
      if (oldUrl && newUrl !== oldUrl) {
        // A different list entirely (e.g. another director): don't show the old one meanwhile
        items.value = []
        total.value = 0
      }
      load()
    },
    { immediate: true },
  )

  return { items, total, page, totalPages, loading, error, goTo, reload: load }
}

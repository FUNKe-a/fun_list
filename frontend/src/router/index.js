import { createRouter, createWebHistory } from 'vue-router'
import { checked, isLoggedIn, fetchUser } from '../composables/auth'

import HomeView from '../views/Home.vue'
import MediaView from '../views/Media.vue'
import DirectorsView from '../views/Directors.vue'
import LoginView from '../views/Login.vue'
import RegisterView from '../views/Register.vue'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    { path: '/', name: 'home', component: HomeView },
    { path: '/media', name: 'media', component: MediaView },
    { path: '/directors', name: 'directors', component: DirectorsView },
    { path: '/login', name: 'login', component: LoginView },
    { path: '/register', name: 'register', component: RegisterView },
  ],
})

router.beforeEach(async (to) => {
  if (!checked.value) await fetchUser()

  if (to.meta.requiresAuth && !isLoggedIn.value) {
    return { path: '/login', query: { redirect: to.fullPath } }
  }

  if ((to.path === '/login' || to.path === '/register') && isLoggedIn.value) {
    return '/'
  }
})
export default router

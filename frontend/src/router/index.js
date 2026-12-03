import { createRouter, createWebHistory } from 'vue-router'
import { user, checked, isLoggedIn, fetchUser } from '../composables/auth'

import HomeView from '../views/Home.vue'
import MediaView from '../views/Media.vue'
import MediaDetailView from '../views/MediaDetail.vue'
import DirectorsView from '../views/Directors.vue'
import DirectorDetailView from '../views/DirectorDetail.vue'
import LoginView from '../views/Login.vue'
import RegisterView from '../views/Register.vue'
import UsersView from '../views/Users.vue'
import ProfileView from '../views/Profile.vue'
import MediaFormView from '../views/MediaForm.vue'
import DirectorFormView from '../views/DirectorForm.vue'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    { path: '/', name: 'home', component: HomeView },
    { path: '/media', name: 'media', component: MediaView },
    { path: '/media/new', component: MediaFormView, meta: { roles: ['moderator', 'admin'] } },
    { path: '/media/:id', component: MediaDetailView },
    { path: '/media/:id/edit', component: MediaFormView, meta: { roles: ['moderator', 'admin'] } },
    { path: '/directors', name: 'directors', component: DirectorsView },
    { path: '/directors/new', component: DirectorFormView, meta: { roles: ['moderator', 'admin'] } },
    { path: '/directors/:id', component: DirectorDetailView },
    { path: '/directors/:id/edit', component: DirectorFormView, meta: { roles: ['moderator', 'admin'] } },
    { path: '/login', name: 'login', component: LoginView },
    { path: '/register', name: 'register', component: RegisterView },
    { path: '/profile', name: 'profile', component: ProfileView, meta: { requiresAuth: true } },
    { path: '/users', name: 'users', component: UsersView, meta: { roles: ['admin'] } },
  ],
})

router.beforeEach(async (to) => {
  const needsLogin = to.meta.requiresAuth || to.meta.roles

  if (!checked.value || needsLogin) await fetchUser()

  if (needsLogin && !isLoggedIn.value) {
    return { path: '/login', query: { redirect: to.fullPath } }
  }

  if (to.meta.roles && !to.meta.roles.includes(user.value.role)) {
    return '/'
  }

  if ((to.path === '/login' || to.path === '/register') && isLoggedIn.value) {
    return '/'
  }
})
export default router

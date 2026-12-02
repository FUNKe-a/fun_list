import { createRouter, createWebHistory } from 'vue-router'
import HomeView from '../views/Home.vue'
import MediaView from '../views/Media.vue'
import DirectorsView from '../views/Directors.vue'
import LoginView from '../views/Login.vue'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    { path: '/', name: 'home', component: HomeView },
    { path: '/media', name: 'media', component: MediaView },
    { path: '/directors', name: 'directors', component: DirectorsView },
    { path: '/login', name: 'login', component: LoginView },
  ],
})

export default router

import { createRouter, createWebHistory } from 'vue-router'
import { useAuth } from '@/composables/useAuth'
import { shouldShowInstall } from '@/composables/usePwaInstall'

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', redirect: '/home' },
    { path: '/install', component: () => import('@/views/InstallView.vue') },
    { path: '/login', component: () => import('@/views/LoginView.vue') },
    {
      path: '/',
      component: () => import('@/components/AppShell.vue'),
      children: [
        { path: 'home', component: () => import('@/views/HomeView.vue') },
        { path: 'notifications', component: () => import('@/views/NotificationsView.vue') },
        { path: 'profile', component: () => import('@/views/ProfileView.vue') },
      ],
    },
    { path: '/:pathMatch(.*)*', redirect: '/home' },
  ],
})

let validated = false
router.beforeEach(async (to) => {
  const auth = useAuth()
  if (!auth.token.value) {
    if (to.path === '/install') return true
    if (to.path === '/login') return true
    return shouldShowInstall() ? '/install' : '/login'
  }
  if (!validated) {
    validated = true
    if (!(await auth.validate())) return '/login'
  }
  // Already logged in: skip install/login.
  return to.path === '/login' || to.path === '/install' ? '/home' : true
})

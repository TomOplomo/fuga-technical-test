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
        { path: 'candidates', component: () => import('@/views/CandidatesView.vue'), meta: { fill: true } },
        { path: 'candidates/new', component: () => import('@/views/CandidateFormView.vue'), meta: { hrOnly: true } },
        { path: 'candidates/:id', component: () => import('@/views/CandidateView.vue') },
        { path: 'candidates/:id/edit', component: () => import('@/views/CandidateFormView.vue'), meta: { hrOnly: true } },
        { path: 'planning', component: () => import('@/views/PlanningView.vue') },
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
  if (to.path === '/login' || to.path === '/install') return '/home'
  // Mirrors the API rules (the API refuses anyway): managers only read candidates.
  if (to.meta.hrOnly && auth.user.value?.role !== 'hr') return '/home'
  return true
})

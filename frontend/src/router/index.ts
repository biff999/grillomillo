import { createRouter, createWebHistory } from 'vue-router'
import { useAuthController } from '@/controllers/auth'
import LoginView from '@/views/login/LoginView.vue'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/login',
      name: 'login',
      component: LoginView,
    },
    {
      path: '/setup-account/:token',
      name: 'setup-account',
      component: () => import('@/views/login/SetupAccountView.vue'),
    },
    {
      path: '/forgot-password',
      name: 'forgot-password',
      component: () => import('@/views/login/ForgotPasswordView.vue'),
    },
    {
      path: '/reset-password/:token',
      name: 'reset-password',
      component: () => import('@/views/login/ResetPasswordView.vue'),
    },
    {
      path: '/',
      name: 'home',
      component: () => import('@/views/calendar/CalendarView.vue'),
      meta: { requiresAuth: true },
    },
    {
      path: '/calendar',
      name: 'calendar',
      component: () => import('@/views/calendar/CalendarView.vue'),
      meta: { requiresAuth: true },
    },
    {
      path: '/gallery',
      name: 'gallery',
      component: () => import('@/views/gallery/GalleryView.vue'),
      meta: { requiresAuth: true },
    },
    {
      path: '/voting',
      name: 'voting',
      component: () => import('@/views/tasting/VotingView.vue'),
      meta: { requiresAuth: true },
    },
    {
      path: '/voting/:id',
      name: 'tasting-detail',
      component: () => import('@/views/tasting/TastingDetailView.vue'),
      meta: { requiresAuth: true },
    },
    {
      path: '/rules',
      name: 'rules',
      component: () => import('@/views/rules/RulesView.vue'),
      meta: { requiresAuth: true },
    },
    {
      path: '/meiern',
      name: 'meiern',
      component: () => import('@/views/meiern/MeiernView.vue'),
      meta: { requiresAuth: true },
    },
    {
      path: '/account',
      name: 'account',
      component: () => import('@/views/account/AccountView.vue'),
      meta: { requiresAuth: true },
    },
    {
      path: '/members',
      name: 'members',
      component: () => import('@/views/members/MembersView.vue'),
      meta: { requiresAuth: true, requiresAdmin: true },
    },
    {
      path: '/backups',
      name: 'backups',
      component: () => import('@/views/backup/BackupView.vue'),
      meta: { requiresAuth: true, requiresAdmin: true },
    },
  ],
})

router.beforeEach(async (to) => {
  const auth = useAuthController()
  if (to.meta.requiresAuth && !auth.isAuthenticated) {
    return { name: 'login' }
  }
  // On a page reload the user isn't loaded yet; the role is needed for admin routes.
  if (to.meta.requiresAdmin && auth.isAuthenticated && !auth.user) {
    await auth.fetchMe()
  }
  if (to.meta.requiresAdmin && !auth.isAdmin) {
    return { name: 'home' }
  }
  if (to.name === 'login' && auth.isAuthenticated) {
    return { name: 'home' }
  }
})

export default router

import { ref, computed } from 'vue'
import { api } from '@/api'
import type { User } from '@/api'
import { defineController, resetControllers } from './defineController'

const TOKEN_KEY = 'token'

export const useAuthController = defineController(
  () => {
    const token = ref(localStorage.getItem(TOKEN_KEY) || '')
    const user = ref<User | null>(null)

    const isAuthenticated = computed(() => !!token.value)
    const isAdmin = computed(() => user.value?.role === 'admin')
    const isScribbler = computed(() => user.value?.role === 'scribbler')

    function authenticate(session: { token: string; user: User }) {
      token.value = session.token
      user.value = session.user
      localStorage.setItem(TOKEN_KEY, session.token)
    }

    function setUser(updated: User) {
      user.value = updated
    }

    async function login(email: string, password: string) {
      authenticate(await api.auth.login(email, password))
    }

    async function setupAccount(token: string, name: string, password: string) {
      authenticate(await api.auth.setupAccount(token, name, password))
    }

    async function forgotPassword(email: string) {
      await api.auth.forgotPassword(email)
    }

    async function resetPassword(token: string, password: string) {
      await api.auth.resetPassword(token, password)
    }

    /** Reloads the current user. Logs out if the token is no longer valid. */
    async function fetchMe() {
      if (!token.value) return
      try {
        setUser(await api.auth.me())
      } catch {
        logout()
      }
    }

    async function updateProfile(profile: { name: string; birthday: string | null }) {
      setUser(await api.auth.updateMe(profile))
    }

    function logout() {
      token.value = ''
      user.value = null
      localStorage.removeItem(TOKEN_KEY)
      // The token is gone, so every other controller's data is stale.
      resetControllers()
    }

    return { token, user, isAuthenticated, isAdmin, isScribbler, login, setupAccount, forgotPassword, resetPassword, fetchMe, updateProfile, setUser, logout }
  },
  { persistent: true },
)
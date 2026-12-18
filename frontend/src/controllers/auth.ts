import { ref, computed } from 'vue'
import { api } from '@/api'
import type { User } from '@/api'
import { defineController, resetControllers } from './defineController'

export const useAuthController = defineController(
  () => {
    // The session itself is an HttpOnly cookie; a loaded user means it is valid.
    const user = ref<User | null>(null)

    const isAuthenticated = computed(() => !!user.value)
    const isAdmin = computed(() => user.value?.role === 'admin')
    const isScribbler = computed(() => user.value?.role === 'scribbler')

    function setUser(updated: User) {
      user.value = updated
    }

    async function login(email: string, password: string) {
      setUser(await api.auth.login(email, password))
    }

    async function setupAccount(token: string, name: string, password: string) {
      setUser(await api.auth.setupAccount(token, name, password))
    }

    async function forgotPassword(email: string) {
      await api.auth.forgotPassword(email)
    }

    async function resetPassword(token: string, password: string) {
      await api.auth.resetPassword(token, password)
    }

    /** Reloads the current user. Clears the session if the cookie is missing or no longer valid. */
    async function fetchMe() {
      try {
        setUser(await api.auth.me())
      } catch {
        clearSession()
      }
    }

    let restoring: Promise<void> | null = null

    /** Loads the user from an existing session cookie, once per page load. */
    function restoreSession() {
      restoring ??= fetchMe()
      return restoring
    }

    async function updateProfile(profile: { name: string; birthday: string | null }) {
      setUser(await api.auth.updateMe(profile))
    }

    function clearSession() {
      if (!user.value) return
      user.value = null
      // The user is gone, so every other controller's data is stale.
      resetControllers()
    }

    /** Deletes the session cookie. Never throws: locally the user is logged out either way. */
    async function logout() {
      clearSession()
      try {
        await api.auth.logout()
      } catch {
        // Offline or server error: the cookie stays, but expires on its own.
      }
    }

    return { user, isAuthenticated, isAdmin, isScribbler, login, setupAccount, forgotPassword, resetPassword, fetchMe, restoreSession, updateProfile, setUser, logout }
  },
  { persistent: true },
)

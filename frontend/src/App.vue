<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount, watch } from 'vue'
import { useDisplay, useTheme } from 'vuetify'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import AppLogo from '@/components/AppLogo.vue'
import { disablePush, syncPushSubscription } from '@/push'

const auth = useAuthStore()
const router = useRouter()
const { mdAndUp } = useDisplay()
const theme = useTheme()
const drawer = ref(true)

type ThemeChoice = 'light' | 'dark' | 'system'
const themeChoice = ref<ThemeChoice>((localStorage.getItem('theme') as ThemeChoice) || 'system')

const systemDarkQuery = window.matchMedia('(prefers-color-scheme: dark)')

function resolveTheme(choice: ThemeChoice): string {
  if (choice === 'system') {
    return systemDarkQuery.matches ? 'dark' : 'light'
  }
  return choice
}

function applyTheme() {
  theme.global.name.value = resolveTheme(themeChoice.value)
}

function onSystemThemeChange() {
  if (themeChoice.value === 'system') applyTheme()
}

function cycleTheme() {
  const order: ThemeChoice[] = ['system', 'light', 'dark']
  const idx = order.indexOf(themeChoice.value)
  themeChoice.value = order[(idx + 1) % order.length]!
  if (themeChoice.value === 'system') {
    localStorage.removeItem('theme')
  } else {
    localStorage.setItem('theme', themeChoice.value)
  }
  applyTheme()
}

const themeIcon = computed(() => {
  switch (themeChoice.value) {
    case 'light': return 'mdi-white-balance-sunny'
    case 'dark': return 'mdi-moon-waning-crescent'
    default: return 'mdi-theme-light-dark'
  }
})

const themeLabel = computed(() => {
  switch (themeChoice.value) {
    case 'light': return 'Hell'
    case 'dark': return 'Dunkel'
    default: return 'System'
  }
})

systemDarkQuery.addEventListener('change', onSystemThemeChange)

onMounted(async () => {
  applyTheme()
  await auth.fetchMe()
  if (auth.isAuthenticated) syncPushSubscription(auth.token).catch(() => {})
})

onBeforeUnmount(() => {
  systemDarkQuery.removeEventListener('change', onSystemThemeChange)
})

const navItems = computed(() => {
  const items = [
    { title: 'Kalender', to: '/calendar', icon: 'mdi-calendar' },
    { title: 'Galerie', to: '/gallery', icon: 'mdi-image-multiple' },
    { title: 'Tastings', to: '/voting', icon: 'mdi-glass-wine' },
    { title: 'Statuten', to: '/rules', icon: 'mdi-book-open-variant' },
  ]
  if (auth.isAdmin) {
    items.push({ title: 'Mitglieder', to: '/members', icon: 'mdi-account-group' })
    items.push({ title: 'Backups', to: '/backups', icon: 'mdi-cloud-upload' })
  }
  items.push({ title: 'Konto', to: '/account', icon: 'mdi-account-cog' })
  return items
})

function onNavClick() {
  if (!mdAndUp.value) {
    drawer.value = false
  }
}

async function handleLogout() {
  // Stop this device from receiving the member's notifications (shared devices).
  await disablePush(auth.token).catch(() => {})
  auth.logout()
  router.push('/login')
}
</script>

<template>
  <v-app>
    <template v-if="auth.isAuthenticated">
      <v-app-bar v-if="!mdAndUp" color="secondary" density="compact">
        <v-app-bar-nav-icon @click="drawer = !drawer" />
        <AppLogo :height="28" class="ml-1" />
        <v-app-bar-title class="ml-2 font-weight-bold">Grillomillo</v-app-bar-title>
      </v-app-bar>

      <v-navigation-drawer v-model="drawer" color="secondary" :permanent="mdAndUp">
        <template v-if="mdAndUp">
          <div class="d-flex align-center pa-4 pb-2">
            <AppLogo :height="36" />
            <span class="text-h6 font-weight-bold ml-3">Grillomillo</span>
          </div>

          <v-divider class="my-2 mx-4" />
        </template>
        <div v-else class="pt-2" />

        <v-list nav density="compact">
          <v-list-item
            v-for="item in navItems"
            :key="item.to"
            :to="item.to"
            :prepend-icon="item.icon"
            :title="item.title"
            @click="onNavClick"
          />
        </v-list>

        <template #append>
          <div class="pa-4 d-flex flex-column ga-2">
            <v-btn
              block
              variant="text"
              :prepend-icon="themeIcon"
              @click="cycleTheme"
            >
              {{ themeLabel }}
            </v-btn>
            <v-btn
              block
              variant="outlined"
              prepend-icon="mdi-logout"
              @click="handleLogout"
            >
              Abmelden
            </v-btn>
          </div>
        </template>
      </v-navigation-drawer>
    </template>

    <v-main>
      <v-container fluid class="pa-4 pa-md-6">
        <RouterView />
      </v-container>
    </v-main>
  </v-app>
</template>

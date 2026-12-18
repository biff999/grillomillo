<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import { useDisplay } from 'vuetify'
import { useAuthController } from '@/controllers/auth'
import AppLogo from '@/components/AppLogo.vue'
import AppSnackbar from '@/components/AppSnackbar.vue'
import UserAvatar from '@/components/UserAvatar.vue'
import { useThemeChoice } from '@/composables/useThemeChoice'

const auth = useAuthController()
const { mdAndUp } = useDisplay()
const drawer = ref(true)

const { follow: followTheme } = useThemeChoice()
let stopFollowingTheme: (() => void) | undefined

onMounted(() => {
  stopFollowingTheme = followTheme()
  auth.fetchMe()
})

onBeforeUnmount(() => stopFollowingTheme?.())

const navItems = computed(() => {
  const items = [
    { title: 'Kalender', to: '/calendar', icon: 'mdi-calendar' },
    { title: 'Galerie', to: '/gallery', icon: 'mdi-image-multiple' },
    { title: 'Tastings', to: '/voting', icon: 'mdi-glass-wine' },
    { title: 'Statuten', to: '/rules', icon: 'mdi-book-open-variant' },
    { title: 'Meiern', to: '/meiern', icon: 'mdi-dice-multiple' },
  ]
  if (auth.isAdmin) {
    items.push({ title: 'Mitglieder', to: '/members', icon: 'mdi-account-group' })
    items.push({ title: 'Backups', to: '/backups', icon: 'mdi-cloud-upload' })
  }
  return items
})

function onNavClick() {
  if (!mdAndUp.value) {
    drawer.value = false
  }
}

</script>

<template>
  <v-app>
    <template v-if="auth.isAuthenticated">
      <v-app-bar v-if="!mdAndUp" color="brand" density="compact">
        <v-app-bar-nav-icon @click="drawer = !drawer" />
        <AppLogo :height="28" class="ml-1" />
        <v-app-bar-title class="ml-2 font-weight-bold">Grillomillo</v-app-bar-title>
      </v-app-bar>

      <v-navigation-drawer v-model="drawer" color="brand" :permanent="mdAndUp">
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
          <v-list v-if="auth.user" nav density="compact">
            <v-list-item to="/account" :title="auth.user.name" :subtitle="auth.user.email" @click="onNavClick">
              <template #prepend>
                <UserAvatar :name="auth.user.name" :avatar="auth.user.avatar" :size="32" class="mr-3" />
              </template>
            </v-list-item>
          </v-list>
        </template>
      </v-navigation-drawer>
    </template>

    <v-main>
      <v-container fluid class="pa-4 pa-md-6">
        <RouterView />
      </v-container>
    </v-main>

    <AppSnackbar />
  </v-app>
</template>

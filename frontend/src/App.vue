<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useDisplay } from 'vuetify'
import { useAuthStore } from '@/stores/auth'
import logoUrl from '@/assets/logo.svg'

const auth = useAuthStore()
const { mdAndUp } = useDisplay()
const drawer = ref(true)

onMounted(() => {
  auth.fetchMe()
})

const navItems = [
  { title: 'Kalender', to: '/calendar', icon: 'mdi-calendar' },
  { title: 'Galerie', to: '/gallery', icon: 'mdi-image-multiple' },
  { title: 'Tastings', to: '/voting', icon: 'mdi-glass-wine' },
  { title: 'Regeln', to: '/rules', icon: 'mdi-book-open-variant' },
  { title: 'Mitglieder', to: '/members', icon: 'mdi-account-group' },
  { title: 'Konto', to: '/account', icon: 'mdi-account-cog' },
]

function onNavClick() {
  if (!mdAndUp.value) {
    drawer.value = false
  }
}
</script>

<template>
  <v-app>
    <template v-if="auth.isAuthenticated">
      <v-app-bar v-if="!mdAndUp" color="secondary" density="compact">
        <v-app-bar-nav-icon @click="drawer = !drawer" />
        <img :src="logoUrl" alt="Grillomillo" class="topbar-logo ml-1" />
        <v-app-bar-title class="ml-2 font-weight-bold">Grillomillo</v-app-bar-title>
      </v-app-bar>

      <v-navigation-drawer v-model="drawer" color="secondary" :permanent="mdAndUp">
        <template v-if="mdAndUp">
          <div class="d-flex align-center pa-4 pb-2">
            <img :src="logoUrl" alt="Grillomillo" class="sidebar-logo" />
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
          <div class="pa-4">
            <v-btn
              block
              variant="outlined"
              prepend-icon="mdi-logout"
              @click="auth.logout()"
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

<style scoped>
.topbar-logo {
  height: 28px;
  width: auto;
  border-radius: 4px;
  object-fit: contain;
  flex-shrink: 0;
}

.sidebar-logo {
  height: 36px;
  width: auto;
  border-radius: 6px;
  flex-shrink: 0;
}
</style>

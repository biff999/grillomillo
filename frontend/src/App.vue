<script setup lang="ts">
import { onMounted } from 'vue'
import { RouterLink, RouterView } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()

onMounted(() => {
  auth.fetchMe()
})
</script>

<template>
  <div class="app">
    <nav v-if="auth.isAuthenticated" class="sidebar">
      <h1 class="logo">Grillomillo</h1>
      <RouterLink to="/calendar">Calendar</RouterLink>
      <RouterLink to="/gallery">Gallery</RouterLink>
      <RouterLink to="/voting">Tastings</RouterLink>
      <RouterLink to="/rules">Rules</RouterLink>
      <RouterLink to="/members">Members</RouterLink>
      <button class="logout" @click="auth.logout()">Logout</button>
    </nav>
    <main :class="{ 'with-sidebar': auth.isAuthenticated }">
      <RouterView />
    </main>
  </div>
</template>

<style scoped>
.app {
  display: flex;
  min-height: 100vh;
}

.sidebar {
  width: 220px;
  background: #1a1a2e;
  color: #fff;
  display: flex;
  flex-direction: column;
  padding: 1.5rem 1rem;
  gap: 0.25rem;
}

.logo {
  font-size: 1.4rem;
  margin-bottom: 1.5rem;
  padding-bottom: 1rem;
  border-bottom: 1px solid rgba(255, 255, 255, 0.1);
}

.sidebar a {
  color: rgba(255, 255, 255, 0.7);
  text-decoration: none;
  padding: 0.6rem 0.75rem;
  border-radius: 6px;
  transition: background 0.2s;
}

.sidebar a:hover,
.sidebar a.router-link-active {
  background: rgba(255, 255, 255, 0.1);
  color: #fff;
}

.logout {
  margin-top: auto;
  background: none;
  border: 1px solid rgba(255, 255, 255, 0.2);
  color: rgba(255, 255, 255, 0.7);
  padding: 0.6rem;
  border-radius: 6px;
  cursor: pointer;
}

.logout:hover {
  background: rgba(255, 255, 255, 0.1);
  color: #fff;
}

main {
  flex: 1;
  padding: 2rem;
}
</style>

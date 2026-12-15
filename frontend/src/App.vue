<script setup lang="ts">
import { onMounted } from 'vue'
import { RouterLink, RouterView } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import logoUrl from '@/assets/logo.svg'

const auth = useAuthStore()

onMounted(() => {
  auth.fetchMe()
})
</script>

<template>
  <div class="app">
    <nav v-if="auth.isAuthenticated" class="sidebar">
      <div class="brand">
        <img :src="logoUrl" alt="Grillomillo" class="logo" />
        <span class="brand-name">Grillomillo</span>
      </div>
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
  width: var(--sidebar-width);
  background: var(--color-sidebar-bg);
  color: var(--color-sidebar-text);
  display: flex;
  flex-direction: column;
  padding: var(--space-xl) var(--space-lg);
  gap: var(--space-xs);
}

.brand {
  display: flex;
  align-items: center;
  gap: var(--space-md);
  margin-bottom: var(--space-xl);
  padding-bottom: var(--space-lg);
  border-bottom: 1px solid var(--color-border);
}

.logo {
  height: var(--logo-height);
  width: auto;
}

.brand-name {
  font-size: var(--font-size-xl);
  font-weight: var(--font-weight-bold);
  color: var(--color-sidebar-text-active);
}

.sidebar a {
  color: var(--color-sidebar-text);
  text-decoration: none;
  padding: var(--space-md) var(--space-md);
  border-radius: var(--radius-md);
  transition: background 0.2s;
}

.sidebar a:hover,
.sidebar a.router-link-active {
  background: var(--color-sidebar-hover);
  color: var(--color-sidebar-text-active);
}

.logout {
  margin-top: auto;
  background: none;
  border: 1px solid var(--color-border);
  color: var(--color-sidebar-text);
  padding: var(--space-md);
  border-radius: var(--radius-md);
  cursor: pointer;
  font-family: var(--font-family);
  font-size: var(--font-size-base);
}

.logout:hover {
  background: var(--color-sidebar-hover);
  color: var(--color-sidebar-text-active);
}

main {
  flex: 1;
  padding: var(--space-2xl);
}
</style>

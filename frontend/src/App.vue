<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { RouterLink, RouterView } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import logoUrl from '@/assets/logo.svg'

const auth = useAuthStore()
const menuOpen = ref(false)

onMounted(() => {
  auth.fetchMe()
})

function closeMenu() {
  menuOpen.value = false
}
</script>

<template>
  <div class="app">
    <!-- Mobile top bar -->
    <header v-if="auth.isAuthenticated" class="topbar">
      <div class="topbar-brand">
        <img :src="logoUrl" alt="Grillomillo" class="topbar-logo" />
        <span class="topbar-name">Grillomillo</span>
      </div>
      <button class="menu-toggle" @click="menuOpen = !menuOpen" aria-label="Menü öffnen">
        <span class="hamburger" :class="{ open: menuOpen }"></span>
      </button>
    </header>

    <!-- Mobile slide-out menu -->
    <div v-if="auth.isAuthenticated && menuOpen" class="overlay" @click="closeMenu"></div>

    <!-- Sidebar / mobile drawer -->
    <nav v-if="auth.isAuthenticated" class="sidebar" :class="{ open: menuOpen }">
      <div class="brand">
        <img :src="logoUrl" alt="Grillomillo" class="logo" />
        <span class="brand-name">Grillomillo</span>
      </div>
      <RouterLink to="/calendar" @click="closeMenu">Kalender</RouterLink>
      <RouterLink to="/gallery" @click="closeMenu">Galerie</RouterLink>
      <RouterLink to="/voting" @click="closeMenu">Verkostungen</RouterLink>
      <RouterLink to="/rules" @click="closeMenu">Regeln</RouterLink>
      <RouterLink to="/members" @click="closeMenu">Mitglieder</RouterLink>
      <RouterLink to="/account" @click="closeMenu">Konto</RouterLink>
      <button class="logout" @click="auth.logout()">Abmelden</button>
    </nav>

    <main>
      <RouterView />
    </main>
  </div>
</template>

<style scoped>
/* ---- Mobile first ---- */

.app {
  display: flex;
  flex-direction: column;
  min-height: 100vh;
}

/* Top bar (mobile only) */
.topbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: var(--space-md) var(--space-lg);
  background: var(--color-sidebar-bg);
}

.topbar-brand {
  display: flex;
  align-items: center;
  gap: var(--space-sm);
}

.topbar-logo {
  height: 32px;
  width: auto;
  border-radius: var(--radius-sm);
}

.topbar-name {
  font-size: var(--font-size-lg);
  font-weight: var(--font-weight-bold);
  color: var(--color-sidebar-text-active);
}

.menu-toggle {
  background: none;
  border: none;
  padding: var(--space-sm);
  cursor: pointer;
}

.hamburger {
  display: block;
  width: 24px;
  height: 2px;
  background: var(--color-sidebar-text-active);
  position: relative;
  transition: background 0.2s;
}

.hamburger::before,
.hamburger::after {
  content: '';
  position: absolute;
  left: 0;
  width: 24px;
  height: 2px;
  background: var(--color-sidebar-text-active);
  transition: transform 0.2s;
}

.hamburger::before {
  top: -7px;
}

.hamburger::after {
  top: 7px;
}

.hamburger.open {
  background: transparent;
}

.hamburger.open::before {
  top: 0;
  transform: rotate(45deg);
}

.hamburger.open::after {
  top: 0;
  transform: rotate(-45deg);
}

/* Overlay */
.overlay {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.5);
  z-index: 10;
}

/* Sidebar: hidden on mobile, slides in as drawer */
.sidebar {
  position: fixed;
  top: 0;
  left: 0;
  width: 280px;
  height: 100vh;
  background: var(--color-sidebar-bg);
  color: var(--color-sidebar-text);
  display: flex;
  flex-direction: column;
  padding: var(--space-xl) var(--space-lg);
  gap: var(--space-xs);
  transform: translateX(-100%);
  transition: transform 0.25s ease;
  z-index: 20;
  overflow-y: auto;
}

.sidebar.open {
  transform: translateX(0);
}

.brand {
  display: flex;
  align-items: center;
  gap: var(--space-md);
  margin-bottom: var(--space-xl);
  padding-bottom: var(--space-lg);
  border-bottom: 1px solid var(--color-border);
  min-width: 0;
}

.logo {
  height: 36px;
  width: auto;
  border-radius: var(--radius-md);
  flex-shrink: 0;
}

.brand-name {
  font-size: var(--font-size-base);
  font-weight: var(--font-weight-bold);
  color: var(--color-sidebar-text-active);
}

.sidebar a {
  color: var(--color-sidebar-text);
  text-decoration: none;
  padding: var(--space-md);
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
  padding: var(--space-lg);
}

/* ---- Tablet and up (768px) ---- */
@media (min-width: 768px) {
  .app {
    flex-direction: row;
  }

  .topbar {
    display: none;
  }

  .overlay {
    display: none;
  }

  .sidebar {
    position: static;
    width: var(--sidebar-width);
    height: auto;
    min-height: 100vh;
    transform: none;
    transition: none;
  }

  main {
    padding: var(--space-2xl);
  }
}
</style>

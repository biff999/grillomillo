import 'vuetify/styles'
import '@mdi/font/css/materialdesignicons.css'
import { createVuetify } from 'vuetify'
import { md3 } from 'vuetify/blueprints'
import { de } from 'vuetify/locale'
import * as components from 'vuetify/components'
import * as directives from 'vuetify/directives'

function getInitialTheme(): string {
  const stored = localStorage.getItem('theme')
  if (stored === 'light' || stored === 'dark') return stored
  return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
}

export default createVuetify({
  blueprint: md3,
  components,
  directives,
  locale: {
    locale: 'de',
    messages: { de },
  },
  theme: {
    defaultTheme: getInitialTheme(),
    themes: {
      dark: {
        dark: true,
        colors: {
          background: '#0d0d1a',
          surface: '#161625',
          'surface-variant': '#1e1e32',
          primary: '#c8102e',
          'primary-darken-1': '#a30d25',
          secondary: '#1b1464',
          'secondary-darken-1': '#120d45',
          error: '#ef4444',
          success: '#2ecc71',
          'on-background': '#f0f0f5',
          'on-surface': '#f0f0f5',
          'on-primary': '#ffffff',
          'on-secondary': '#ffffff',
        },
      },
      light: {
        dark: false,
        colors: {
          background: '#f5f5fa',
          surface: '#ffffff',
          'surface-variant': '#eeeef4',
          primary: '#c8102e',
          'primary-darken-1': '#a30d25',
          secondary: '#1b1464',
          'secondary-darken-1': '#120d45',
          error: '#d32f2f',
          success: '#2e7d32',
          'on-background': '#1a1a2e',
          'on-surface': '#1a1a2e',
          'on-primary': '#ffffff',
          'on-secondary': '#ffffff',
        },
      },
    },
  },
  defaults: {
    VBtn: {
      variant: 'flat',
    },
    VCard: {
      variant: 'elevated',
    },
    // Drawer is secondary-colored; primary buttons would be red on navy.
    VNavigationDrawer: {
      VBtn: {
        color: null,
      },
    },
    VTextField: {
      density: 'comfortable',
    },
    VSelect: {
      density: 'comfortable',
    },
    VTextarea: {
      density: 'comfortable',
    },
    VSwitch: {
      inset: 'material',
      color: 'primary',
    },
  },
})

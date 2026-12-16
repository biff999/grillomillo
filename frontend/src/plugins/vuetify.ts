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
          // Dark mode uses lighter shades of the brand colors so they stay
          // readable as text on the dark background (MD3 tone ~80).
          primary: '#9fa4ff',
          secondary: '#ff6b7a',
          brand: '#1b1464',
          error: '#ffb4ab',
          success: '#2ecc71',
          'on-background': '#f0f0f5',
          'on-surface': '#f0f0f5',
          'on-primary': '#1a1a2e',
          'on-secondary': '#1a1a2e',
          'on-brand': '#ffffff',
          'on-error': '#690005',
        },
      },
      light: {
        dark: false,
        colors: {
          background: '#f5f5fa',
          surface: '#ffffff',
          'surface-variant': '#eeeef4',
          primary: '#3a3ab8',
          secondary: '#c8102e',
          brand: '#1b1464',
          error: '#b3261e',
          success: '#2e7d32',
          'on-background': '#1a1a2e',
          'on-surface': '#1a1a2e',
          'on-primary': '#ffffff',
          'on-secondary': '#ffffff',
          'on-brand': '#ffffff',
          'on-error': '#ffffff',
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
    // Drawer is brand navy; primary buttons would be blue on navy.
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

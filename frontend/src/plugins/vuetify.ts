import 'vuetify/styles'
import '@mdi/font/css/materialdesignicons.css'
import { createVuetify } from 'vuetify'
import * as components from 'vuetify/components'
import * as directives from 'vuetify/directives'

export default createVuetify({
  components,
  directives,
  theme: {
    defaultTheme: 'dark',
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
    },
  },
  defaults: {
    VBtn: {
      variant: 'flat',
      rounded: 'md',
    },
    VCard: {
      rounded: 'lg',
      variant: 'elevated',
    },
    VTextField: {
      variant: 'outlined',
      density: 'comfortable',
    },
    VSelect: {
      variant: 'outlined',
      density: 'comfortable',
    },
  },
})

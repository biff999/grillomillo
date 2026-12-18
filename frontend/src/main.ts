import './assets/main.css'
import { createApp } from 'vue'
import { configureHttp } from '@/api'
import vuetify from './plugins/vuetify'
import App from './App.vue'
import router from './router'
import { useAuthController } from '@/controllers/auth'

const app = createApp(App)

const auth = useAuthController()

// Every request carries the token; an expired or invalid one logs the user out.
configureHttp({
  getToken: () => auth.token,
  onUnauthorized: () => {
    auth.logout()
    void router.push({ name: 'login' })
  },
})

app.use(router)
app.use(vuetify)

app.mount('#app')

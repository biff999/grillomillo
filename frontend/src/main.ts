import './assets/main.css'
import { createApp } from 'vue'
import { configureHttp } from '@/api'
import vuetify from './plugins/vuetify'
import App from './App.vue'
import router from './router'
import { useAuthController } from '@/controllers/auth'

const app = createApp(App)

const auth = useAuthController()

// A 401 while logged in means the session expired: log out. (A 401 while logged
// out, e.g. wrong password or no session on startup, needs no reaction.)
configureHttp({
  onUnauthorized: () => {
    if (!auth.isAuthenticated) return
    void auth.logout()
    void router.push({ name: 'login' })
  },
})

app.use(router)
app.use(vuetify)

app.mount('#app')

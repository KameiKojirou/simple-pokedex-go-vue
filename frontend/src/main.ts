import { createApp } from 'vue'
import { createPinia } from 'pinia'
import { createRouter, createWebHistory } from 'vue-router'
import AboutView from './views/AboutView.vue'
import PokedexView from './views/PokedexView.vue'
import PokemonView from './views/PokemonView.vue'
import NotFoundView from './views/NotFoundView.vue'

import App from './App.vue'
const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/',
      name: 'home',
      component: PokedexView
    },
    {
      path: '/about',
      name: 'about',
      component: AboutView
    },
    {
      path: '/name/:name',
      name: 'pokemon',
      component: PokemonView
    },
    {
      path: '/:pathMatch(.*)*',
      name: '404',
      component: NotFoundView
    }

  ],
})

export default router

const app = createApp(App)

app.use(createPinia())
app.use(router)

app.mount('#app')

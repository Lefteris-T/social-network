import { defineRouter } from '#q-app'
import {
  createMemoryHistory,
  createRouter,
  createWebHashHistory,
  createWebHistory,
} from 'vue-router'

import routes from './routes.js'
import { useSessionStore } from '@/stores/session.js'

// The only pages a logged-out user may open (#7).
const AUTH_PAGES = ['/login', '/register']

/*
 * If not building with SSR mode, you can
 * directly export the Router instantiation;
 *
 * The function below can be async too; either use
 * async/await or return a Promise which resolves
 * with the Router instance.
 */

export default defineRouter(({ store }) => {
  const createHistory = import.meta.env.QUASAR_SERVER
    ? createMemoryHistory
    : (import.meta.env.QUASAR_VUE_ROUTER_MODE === 'history' ? createWebHistory : createWebHashHistory)

  const Router = createRouter({
    scrollBehavior: () => ({ left: 0, top: 0 }),
    routes,

    // Leave this as is and make changes in quasar.conf.js instead!
    // quasar.conf.js -> build -> vueRouterMode
    // quasar.conf.js -> build -> publicPath
    history: createHistory(import.meta.env.QUASAR_VUE_ROUTER_BASE)
  })

  // #7 auth: ask the server once who is logged in, then guard every page.
  Router.beforeEach(async (to) => {
    const session = useSessionStore(store)
    if (!session.loaded) {
      await session.load()
    }

    const authPage = AUTH_PAGES.includes(to.path)
    if (!session.user && !authPage) {
      return '/login'
    }
    if (session.user && authPage) {
      return '/'
    }
  })

  return Router
})

import { defineStore } from 'pinia'
import { api, wsClose, wsConnect } from '@/api.js'

export const useSessionStore = defineStore('session', {
  state: () => ({
    user: null,
    loaded: false,
    unreadChats: 0,
    unreadNotifications: 0,
  }),

  actions: {
    /** Ask the server who is logged in. Opens the WebSocket when someone is. */
    async load () {
      const res = await api.get('/api/me')
      this.user = res.ok ? res.data : null
      this.loaded = true

      if (this.user) {
        wsConnect()
      }
    },

    /** End this browser's session, then reload the app at /login (clears every store). */
    async logout () {
      await api.post('/api/logout')
      wsClose()
      window.location.replace('/login')
    },
  },
})

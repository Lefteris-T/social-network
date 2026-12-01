// @Author kchatzian

import { defineStore } from 'pinia'

export const useSessionStore = defineStore('session', {
  state: () => ({
    user: null,
    unreadChats: 0,
    unreadNotifications: 0,
  }),
})

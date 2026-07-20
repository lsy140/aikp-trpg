import { defineStore } from 'pinia'
import { login as loginApi, register as registerApi, getMe } from '../utils/api'

export const useAuthStore = defineStore('auth', {
  state: () => ({
    token: localStorage.getItem('token') || '',
    user: JSON.parse(localStorage.getItem('user') || 'null'),
  }),

  getters: {
    isLoggedIn: (state) => !!state.token,
  },

  actions: {
    async register({ email, password, nickname }) {
      const res = await registerApi({ email, password, nickname })
      return res.data
    },

    async login({ email, password }) {
      const res = await loginApi({ email, password })
      const { token, user } = res.data.data
      this.token = token
      this.user = user
      localStorage.setItem('token', token)
      localStorage.setItem('user', JSON.stringify(user))
      return res.data
    },

    async fetchUser() {
      try {
        const res = await getMe()
        this.user = res.data.data
        localStorage.setItem('user', JSON.stringify(this.user))
      } catch {
        this.logout()
      }
    },

    logout() {
      this.token = ''
      this.user = null
      localStorage.removeItem('token')
      localStorage.removeItem('user')
    },
  },
})

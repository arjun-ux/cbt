import { defineStore } from 'pinia'
import { authApi } from '@/api/auth'

export const useAuthStore = defineStore('auth', {
  state: () => ({
    user: JSON.parse(localStorage.getItem('cbt_user') || 'null'),
    token: localStorage.getItem('cbt_token') || null,
    isLoading: false,
    error: null
  }),

  getters: {
    isAuthenticated: (state) => !!state.token && !!state.user,
    roles: (state) => state.user?.roles || (state.user?.role ? [state.user.role] : []),
    role: (state) => state.user?.roles?.[0] || state.user?.role || '',
    isSuperAdmin: (state) => (state.user?.roles || []).includes('super_admin') || state.user?.role === 'super_admin',
    isTeacher: (state) => (state.user?.roles || []).includes('teacher') || state.user?.role === 'teacher',
    isStudent: (state) => (state.user?.roles || []).includes('student') || state.user?.role === 'student',
    permissions: (state) => state.user?.permissions || [],
    hasPermission: (state) => (perm) => state.user?.permissions?.includes(perm) || false,
    hasRole: (state) => (r) => (state.user?.roles || []).includes(r) || state.user?.role === r,
    hasAnyRole: (state) => (allowedRoles) => {
      const userRoles = state.user?.roles || (state.user?.role ? [state.user.role] : [])
      return allowedRoles.some((r) => userRoles.includes(r))
    }
  },

  actions: {
    async login(identifier, password) {
      this.isLoading = true
      this.error = null
      try {
        const response = await authApi.login(identifier, password)
        const data = response.data.data
        this.token = data.token
        this.user = data.user
        localStorage.setItem('cbt_token', data.token)
        localStorage.setItem('cbt_user', JSON.stringify(data.user))
        return { success: true, user: data.user }
      } catch (err) {
        const retryAfter = Number(err.response?.headers?.['retry-after'])
        let message = err.response?.data?.message || 'Gagal masuk ke sistem. Silakan periksa kredensial Anda.'
        if (err.response?.status === 429 && Number.isFinite(retryAfter) && retryAfter > 0) {
          message = `Terlalu banyak percobaan masuk yang gagal. Silakan tunggu ${Math.ceil(retryAfter)} detik sebelum mencoba lagi.`
        }
        this.error = message
        return { success: false, message }
      } finally {
        this.isLoading = false
      }
    },

    async fetchUser() {
      if (!this.token) return null
      try {
        const response = await authApi.getMe()
        const user = response.data.data
        this.user = user
        localStorage.setItem('cbt_user', JSON.stringify(user))
        return user
      } catch (err) {
        this.logout()
        return null
      }
    },

    logout() {
      authApi.logout()
      this.user = null
      this.token = null
      this.error = null
      localStorage.removeItem('cbt_token')
      localStorage.removeItem('cbt_user')
    }
  }
})

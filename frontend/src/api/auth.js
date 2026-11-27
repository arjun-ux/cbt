import apiClient from './client'

export const authApi = {
  login(identifier, password) {
    return apiClient.post('/auth/login', { identifier, password })
  },
  getMe() {
    return apiClient.get('/auth/me')
  },
  logout() {
    return apiClient.post('/auth/logout').catch(() => {})
  }
}

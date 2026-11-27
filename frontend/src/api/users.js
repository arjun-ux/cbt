import apiClient from './client'

export const usersApi = {
  getUsers(params = {}) {
    return apiClient.get('/users', { params })
  },
  getUser(id) {
    return apiClient.get(`/users/${id}`)
  },
  createUser(payload) {
    return apiClient.post('/users', payload)
  },
  updateUser(id, payload) {
    return apiClient.put(`/users/${id}`, payload)
  },
  deleteUser(id) {
    return apiClient.delete(`/users/${id}`)
  },
  batchDelete(userIds) {
    return apiClient.post('/users/batch-delete', { user_ids: userIds })
  },
  batchUpdateStatus(userIds, status) {
    return apiClient.post('/users/batch-status', { user_ids: userIds, status })
  },
  validateImport(formData) {
    return apiClient.post('/users/import/validate', formData, {
      headers: {
        'Content-Type': 'multipart/form-data'
      }
    })
  },
  executeImport(payload) {
    return apiClient.post('/users/import/execute', payload)
  },
  downloadTemplate(role) {
    return apiClient.get(`/users/import/template?role=${role}`, {
      responseType: 'blob'
    })
  }
}

import apiClient from './client'

export const dashboardApi = {
  getAdminStats() {
    return apiClient.get('/dashboard/admin')
  },
  getTeacherStats() {
    return apiClient.get('/dashboard/teacher')
  },
  getStudentStats() {
    return apiClient.get('/dashboard/student')
  }
}

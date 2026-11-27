import apiClient from './client'

export const coursesApi = {
  // Manajemen Kursus
  getCourses(params = {}) {
    return apiClient.get('/courses', { params })
  },
  getCourse(id) {
    return apiClient.get(`/courses/${id}`)
  },
  createCourse(payload) {
    return apiClient.post('/courses', payload)
  },
  updateCourse(id, payload) {
    return apiClient.put(`/courses/${id}`, payload)
  },
  deleteCourse(id) {
    return apiClient.delete(`/courses/${id}`)
  },
  syncEnrollments(id) {
    return apiClient.post(`/courses/${id}/sync-enrollments`)
  },

  // Silabus: Bab & Materi Pembelajaran
  createSection(courseId, payload) {
    return apiClient.post(`/courses/${courseId}/sections`, payload)
  },
  updateSection(sectionId, payload) {
    return apiClient.put(`/courses/sections/${sectionId}`, payload)
  },
  deleteSection(sectionId) {
    return apiClient.delete(`/courses/sections/${sectionId}`)
  },
  createLesson(sectionId, payload) {
    return apiClient.post(`/courses/sections/${sectionId}/lessons`, payload)
  },
  updateLesson(lessonId, payload) {
    return apiClient.put(`/courses/lessons/${lessonId}`, payload)
  },
  getLesson(lessonId) {
    return apiClient.get(`/courses/lessons/${lessonId}`)
  },
  deleteLesson(lessonId) {
    return apiClient.delete(`/courses/lessons/${lessonId}`)
  }
}

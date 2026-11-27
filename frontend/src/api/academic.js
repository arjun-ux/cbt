import apiClient from './client'

export const academicApi = {
  // Tahun Ajaran & Semester
  getAcademicYears() {
    return apiClient.get('/academic/years')
  },
  createAcademicYear(payload) {
    return apiClient.post('/academic/years', payload)
  },
  activateAcademicYear(id) {
    return apiClient.put(`/academic/years/${id}/activate`)
  },
  activateSemester(id) {
    return apiClient.put(`/academic/semesters/${id}/activate`)
  },

  // Program Sekolah / Departemen
  getDepartments() {
    return apiClient.get('/academic/departments')
  },
  createDepartment(payload) {
    return apiClient.post('/academic/programs', payload)
  },
  updateDepartment(id, payload) {
    return apiClient.put(`/academic/departments/${id}`, payload)
  },

  // Rombongan Belajar (Classes)
  getClasses(params = {}) {
    return apiClient.get('/academic/classes', { params })
  },
  getClass(id) {
    return apiClient.get(`/academic/classes/${id}`)
  },
  createClass(payload) {
    return apiClient.post('/academic/classes', payload)
  },
  updateClass(id, payload) {
    return apiClient.put(`/academic/classes/${id}`, payload)
  },
  deleteClass(id) {
    return apiClient.delete(`/academic/classes/${id}`)
  },
  getTeachers() {
    return apiClient.get('/academic/teachers')
  },
  getClassStudents(classId) {
    return apiClient.get(`/academic/classes/${classId}/students`)
  },
  getAvailableStudents(classId) {
    return apiClient.get(`/academic/classes/${classId}/available-students`)
  },
  enrollStudents(classId, studentIds) {
    return apiClient.post(`/academic/classes/${classId}/students`, { student_ids: studentIds })
  },
  removeStudentFromClass(classId, studentId) {
    return apiClient.delete(`/academic/classes/${classId}/students/${studentId}`)
  },

  // Mata Pelajaran (Subjects)
  getSubjects() {
    return apiClient.get('/academic/subjects')
  },
  createSubject(payload) {
    return apiClient.post('/academic/subjects', payload)
  },
  updateSubject(id, payload) {
    return apiClient.put(`/academic/subjects/${id}`, payload)
  },
  deleteSubject(id) {
    return apiClient.delete(`/academic/subjects/${id}`)
  },

  // Mesin Kenaikan Kelas & Kelulusan SMP (Promotion Engine)
  getPromotionCandidates(classId) {
    return apiClient.get(`/academic/promotions/candidates?class_id=${classId}`)
  },
  executePromotion(payload) {
    return apiClient.post('/academic/promotions/execute', payload)
  },
  getPromotionHistory(params = {}) {
    return apiClient.get('/academic/promotions/history', { params })
  }
}

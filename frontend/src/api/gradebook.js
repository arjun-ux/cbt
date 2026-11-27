import apiClient from './client'

export const gradebookApi = {
  // Mendapatkan daftar kursus/rombel untuk dropdown filter buku nilai
  getSelectorCourses: (params) => apiClient.get('/gradebook/courses', { params }),

  // Mendapatkan ringkasan ledger nilai lengkap satu kursus
  getCourseOverview: (courseId) => apiClient.get(`/gradebook/courses/${courseId}/overview`),

  // Memperbarui pengaturan KKM, bobot formatif/sumatif, dan status kunci buku nilai
  updateCourseSettings: (courseId, data) => apiClient.put(`/gradebook/courses/${courseId}/settings`, data),

  // Menambahkan kolom komponen nilai baru (manual / kuis / tugas / praktik)
  createGradeItem: (data) => apiClient.post('/gradebook/items', data),

  // Memperbarui informasi komponen nilai
  updateGradeItem: (itemId, data) => apiClient.put(`/gradebook/items/${itemId}`, data),

  // Menghapus komponen nilai beserta seluruh nilainya
  deleteGradeItem: (itemId) => apiClient.delete(`/gradebook/items/${itemId}`),

  // Menyimpan perubahan nilai siswa secara batch (inline editing)
  batchSaveGrades: (data) => apiClient.post('/gradebook/grades/batch', data),

  // Mendapatkan daftar ujian CBT yang dapat ditarik nilainya ke buku nilai
  getAvailableCBT: (courseId) => apiClient.get(`/gradebook/courses/${courseId}/available-cbt`),

  // Menarik nilai ujian CBT ke dalam komponen buku nilai
  syncCBT: (courseId, data) => apiClient.post(`/gradebook/courses/${courseId}/sync-cbt`, data),

  // Mendapatkan daftar tugas kursus yang dapat ditarik nilainya ke buku nilai
  getAvailableAssignments: (courseId) => apiClient.get(`/gradebook/courses/${courseId}/available-assignments`),

  // Menarik nilai tugas kursus ke dalam komponen buku nilai
  syncAssignment: (courseId, data) => apiClient.post(`/gradebook/courses/${courseId}/sync-assignment`, data),

  // Menjalankan normalisasi katrol nilai (Score Curve Normalization)
  curveGrades: (data) => apiClient.post('/gradebook/curve', data)
}

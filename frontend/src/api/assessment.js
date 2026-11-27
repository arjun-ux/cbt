import apiClient from './client'

export const assessmentApi = {
  // ==========================================
  // BANK SOAL (QUESTION BANKS)
  // ==========================================
  getQuestionBanks(params = {}) {
    return apiClient.get('/question-banks', { params })
  },

  getQuestionBank(id) {
    return apiClient.get(`/question-banks/${id}`)
  },

  createQuestionBank(data) {
    return apiClient.post('/question-banks', data)
  },

  updateQuestionBank(id, data) {
    return apiClient.put(`/question-banks/${id}`, data)
  },

  deleteQuestionBank(id) {
    return apiClient.delete(`/question-banks/${id}`)
  },

  updateQuestionBankStatus(id, status) {
    return apiClient.patch(`/question-banks/${id}/status`, { status })
  },

  // ==========================================
  // BUTIR SOAL (QUESTIONS)
  // ==========================================
  getQuestion(id) {
    return apiClient.get(`/questions/${id}`)
  },

  createQuestion(bankId, data) {
    return apiClient.post(`/question-banks/${bankId}/questions`, data)
  },

  updateQuestion(id, data) {
    return apiClient.put(`/questions/${id}`, data)
  },

  deleteQuestion(id) {
    return apiClient.delete(`/questions/${id}`)
  },

  // ==========================================
  // TUGAS (ASSIGNMENTS)
  // ==========================================
  getAssignmentsByCourse(courseId) {
    return apiClient.get(`/courses/${courseId}/assignments`)
  },

  getAssignment(id) {
    return apiClient.get(`/assignments/${id}`)
  },

  createAssignment(courseId, data) {
    return apiClient.post(`/courses/${courseId}/assignments`, data)
  },

  updateAssignment(id, data) {
    return apiClient.put(`/assignments/${id}`, data)
  },

  deleteAssignment(id) {
    return apiClient.delete(`/assignments/${id}`)
  },

  getSubmissions(assignmentId) {
    return apiClient.get(`/assignments/${assignmentId}/submissions`)
  },

  gradeSubmission(submissionId, data) {
    return apiClient.put(`/assignments/submissions/${submissionId}/grade`, data)
  },

  // ==========================================
  // KUIS (QUIZZES)
  // ==========================================
  getQuizzesByCourse(courseId) {
    return apiClient.get(`/courses/${courseId}/quizzes`)
  },

  getQuiz(id) {
    return apiClient.get(`/quizzes/${id}`)
  },

  createQuiz(courseId, data) {
    return apiClient.post(`/courses/${courseId}/quizzes`, data)
  },

  updateQuiz(id, data) {
    return apiClient.put(`/quizzes/${id}`, data)
  },

  deleteQuiz(id) {
    return apiClient.delete(`/quizzes/${id}`)
  },

  addQuizQuestion(quizId, data) {
    return apiClient.post(`/quizzes/${quizId}/questions`, data)
  },

  removeQuizQuestion(quizId, questionId) {
    return apiClient.delete(`/quizzes/${quizId}/questions/${questionId}`)
  },

  // ==========================================
  // IMPOR & EKSPOR SOAL (FASE 5B)
  // ==========================================
  downloadQuestionTemplate() {
    return apiClient.get('/question-banks/import-template', {
      responseType: 'blob'
    })
  },

  validateQuestionImport(bankId, formData) {
    return apiClient.post(`/question-banks/${bankId}/import/validate`, formData, {
      headers: {
        'Content-Type': 'multipart/form-data'
      }
    })
  },

  executeQuestionImport(bankId, payload) {
    return apiClient.post(`/question-banks/${bankId}/import/execute`, payload)
  },

  exportQuestionBank(bankId) {
    return apiClient.get(`/question-banks/${bankId}/export`, {
      responseType: 'blob'
    })
  }
}

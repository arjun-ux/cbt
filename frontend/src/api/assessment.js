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

import apiClient from './client'

export const examCenterApi = {
  // ==========================================
  // 1. MASTER RUANG UJIAN (EXAM ROOMS)
  // ==========================================
  getRooms() {
    return apiClient.get('/exam-center/rooms')
  },

  getRoom(id) {
    return apiClient.get(`/exam-center/rooms/${id}`)
  },

  createRoom(data) {
    return apiClient.post('/exam-center/rooms', data)
  },

  updateRoom(id, data) {
    return apiClient.put(`/exam-center/rooms/${id}`, data)
  },

  deleteRoom(id) {
    return apiClient.delete(`/exam-center/rooms/${id}`)
  },

  // ==========================================
  // 2. MASTER SESI UJIAN (EXAM SESSIONS)
  // ==========================================
  getSessions() {
    return apiClient.get('/exam-center/sessions')
  },

  getSession(id) {
    return apiClient.get(`/exam-center/sessions/${id}`)
  },

  createSession(data) {
    return apiClient.post('/exam-center/sessions', data)
  },

  updateSession(id, data) {
    return apiClient.put(`/exam-center/sessions/${id}`, data)
  },

  deleteSession(id) {
    return apiClient.delete(`/exam-center/sessions/${id}`)
  },

  // ==========================================
  // 3. INDUK EVENT UJIAN SEKOLAH (EXAM EVENTS)
  // ==========================================
  getEvents(params = {}) {
    return apiClient.get('/exam-center/events', { params })
  },

  getEvent(id) {
    return apiClient.get(`/exam-center/events/${id}`)
  },

  createEvent(data) {
    return apiClient.post('/exam-center/events', data)
  },

  updateEvent(id, data) {
    return apiClient.put(`/exam-center/events/${id}`, data)
  },

  deleteEvent(id) {
    return apiClient.delete(`/exam-center/events/${id}`)
  },

  // ==========================================
  // 4. PLOTTING KURSI & SILANG ROMBEL (ALLOCATIONS)
  // ==========================================
  getEventAllocations(eventId, params = {}) {
    return apiClient.get(`/exam-center/events/${eventId}/allocations`, { params })
  },

  clearEventAllocations(eventId) {
    return apiClient.delete(`/exam-center/events/${eventId}/allocations`)
  },

  getUnallocatedStudents(eventId, params = {}) {
    return apiClient.get(`/exam-center/events/${eventId}/unallocated-students`, { params })
  },

  manualAllocate(eventId, data) {
    return apiClient.post(`/exam-center/events/${eventId}/allocations/manual`, data)
  },

  updateAllocation(eventId, allocationId, data) {
    return apiClient.put(`/exam-center/events/${eventId}/allocations/${allocationId}`, data)
  },

  deleteAllocation(eventId, allocationId) {
    return apiClient.delete(`/exam-center/events/${eventId}/allocations/${allocationId}`)
  },

  // ==========================================
  // 5. JADWAL MATA PELAJARAN (EXAM SCHEDULES)
  // ==========================================
  getAllSchedules(params = {}) {
    return apiClient.get('/exam-center/schedules', { params })
  },

  getSchedules(eventId) {
    if (!eventId) {
      return apiClient.get('/exam-center/schedules')
    }
    return apiClient.get(`/exam-center/events/${eventId}/schedules`)
  },

  createSchedule(eventId, data) {
    if (!eventId) {
      return apiClient.post('/exam-center/schedules', data)
    }
    return apiClient.post(`/exam-center/events/${eventId}/schedules`, data)
  },

  updateSchedule(scheduleId, data) {
    return apiClient.put(`/exam-center/schedules/${scheduleId}`, data)
  },

  deleteSchedule(scheduleId) {
    return apiClient.delete(`/exam-center/schedules/${scheduleId}`)
  },

  // ==========================================
  // 6. KONTROL RUANGAN, PENGAWAS & TOKEN
  // ==========================================
  getEventScheduleRooms(eventId) {
    return apiClient.get(`/exam-center/events/${eventId}/schedule-rooms`)
  },

  getScheduleRooms(scheduleId) {
    return apiClient.get(`/exam-center/schedules/${scheduleId}/rooms`)
  },

  assignProctor(scheduleId, data) {
    return apiClient.post(`/exam-center/schedules/${scheduleId}/proctors`, data)
  },

  updateScheduleRoomProctor(scheduleRoomId, teacherId) {
    return apiClient.put(`/exam-center/schedule-rooms/${scheduleRoomId}/proctor`, { teacher_id: teacherId })
  },

  batchAssignProctors(scheduleRoomIds, teacherId) {
    return apiClient.post('/exam-center/schedule-rooms/batch-proctors', {
      schedule_room_ids: scheduleRoomIds,
      teacher_id: teacherId
    })
  },

  releaseRoomToken(scheduleRoomId) {
    return apiClient.post(`/exam-center/schedule-rooms/${scheduleRoomId}/release-token`)
  },

  // ==========================================
  // 7. KONSOL PENGAWAS RUANG (TEACHER PROCTOR CONSOLE)
  // ==========================================
  getMyProctorAssignments(params = {}) {
    return apiClient.get('/exam-center/proctor/assignments', { params })
  },

  getProctorConsoleData(scheduleRoomId) {
    return apiClient.get(`/exam-center/proctor/console/${scheduleRoomId}`)
  },

  updateStudentAttendance(attemptId, data) {
    return apiClient.put(`/exam-center/proctor/attempts/${attemptId}/attendance`, data)
  },

  proctorResetAction(attemptId, data) {
    return apiClient.post(`/exam-center/proctor/attempts/${attemptId}/reset`, data)
  },

  bulkUnlockProctorAttempts(data) {
    return apiClient.post('/exam-center/proctor/attempts/bulk-unlock', data)
  },

  submitBAP(scheduleRoomId, data) {
    return apiClient.post(`/exam-center/proctor/console/${scheduleRoomId}/submit-bap`, data)
  },

  // ==========================================
  // 8. PORTAL SISWA: UJIAN AKTIF & VALIDASI TOKEN
  // ==========================================
  getStudentActiveExams() {
    return apiClient.get('/exam-center/student/active-exams')
  },

  enterExamWithToken(scheduleId, data) {
    return apiClient.post(`/exam-center/student/schedules/${scheduleId}/enter`, data)
  },

  // ==========================================
  // 8b. LEMBAR PENGERJAAN UJIAN SISWA (CBT WORKSPACE)
  // ==========================================
  getExamSheet(attemptId) {
    return apiClient.get(`/exam-center/student/attempts/${attemptId}/sheet`)
  },

  syncExamAnswersBatch(attemptId, data) {
    return apiClient.post(`/exam-center/student/attempts/${attemptId}/sync-batch`, data)
  },

  finishExam(attemptId, data) {
    return apiClient.post(`/exam-center/student/attempts/${attemptId}/finish`, data)
  },

  reportExamViolationLock(attemptId, data) {
    return apiClient.post(`/exam-center/student/attempts/${attemptId}/lock-violation`, data)
  },

  // ==========================================
  // 9. DOKUMEN CETAK RESMI (PRINT STUDIO)
  // ==========================================
  getPrintCards(eventId) {
    return apiClient.get(`/exam-center/events/${eventId}/print/cards`)
  },

  getPrintLabels(eventId) {
    return apiClient.get(`/exam-center/events/${eventId}/print/labels`)
  },

  getPrintAttendance(scheduleId, params = {}) {
    return apiClient.get(`/exam-center/schedules/${scheduleId}/print/attendance`, { params })
  },

  getPrintBAP(scheduleId, params = {}) {
    return apiClient.get(`/exam-center/schedules/${scheduleId}/print/bap`, { params })
  },

  // ==========================================
  // 10. PENILAIAN & KOREKSI UJIAN (GRADING)
  // ==========================================
  getGradingStudents(scheduleId, params = {}) {
    return apiClient.get(`/exam-center/grading/schedules/${scheduleId}/students`, { params })
  },

  getStudentEssayDetail(attemptId) {
    return apiClient.get(`/exam-center/grading/attempts/${attemptId}/essay-detail`)
  },

  getStudentMCAnswers(attemptId) {
    return apiClient.get(`/exam-center/grading/attempts/${attemptId}/mc-detail`)
  },

  saveStudentEssayGrade(attemptId, data) {
    return apiClient.put(`/exam-center/grading/attempts/${attemptId}/essay-grade`, data)
  },

  recapScheduleGrades(scheduleId) {
    return apiClient.post(`/exam-center/grading/schedules/${scheduleId}/recap-grades`)
  },

  // ==========================================
  // 11. MONITORING UJIAN ADMIN (COMMAND CENTER)
  // ==========================================
  getEventMonitoring(eventId, params = {}) {
    return apiClient.get(`/exam-center/events/${eventId}/monitoring`, { params })
  },

  getScheduleMonitoring(scheduleId, params = {}) {
    return apiClient.get(`/exam-center/schedules/${scheduleId}/monitoring`, { params })
  },

  releaseAllScheduleTokens(scheduleId) {
    return apiClient.post(`/exam-center/schedules/${scheduleId}/release-all-tokens`)
  },

  completeSchedule(scheduleId) {
    return apiClient.post(`/exam-center/schedules/${scheduleId}/complete`)
  },

  releaseAllEventTokens(eventId) {
    return apiClient.post(`/exam-center/events/${eventId}/release-all-tokens`)
  }
}



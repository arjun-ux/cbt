<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import AdminLayout from '@/layouts/AdminLayout.vue'
import TeacherLayout from '@/layouts/TeacherLayout.vue'
import BaseModal from '@/components/common/BaseModal.vue'
import OfficialKopSurat from '@/components/common/OfficialKopSurat.vue'
import { examCenterApi } from '@/api/examCenter'
import { academicApi } from '@/api/academic'
import { settingsApi } from '@/api/settings'
import { useToastStore } from '@/stores/toast'
import { renderMathAndText } from '@/utils/mathRenderer'
import {
  Users,
  CheckCircle2,
  CheckCheck,
  AlertCircle,
  BookOpen,
  Search,
  Download,
  Edit3,
  HelpCircle,
  Volume2,
  Eye,
  ChevronLeft,
  ChevronRight,
  Printer,
  ArrowLeft,
  FileText,
  Lock,
  Sparkles,
  Award
} from 'lucide-vue-next'

const route = useRoute()
const router = useRouter()
const toastStore = useToastStore()
const authStore = useAuthStore()

const isTeacherPortal = computed(() => authStore.isTeacher)
const currentLayout = computed(() => (isTeacherPortal.value ? TeacherLayout : AdminLayout))

// State Filter Utama
const eventsList = ref([])
const selectedEventId = ref(route.query.event_id || '')
const eventClasses = ref([])
const allClasses = ref([])
const selectedClassId = ref('')
const schedulesList = ref([])
const selectedScheduleId = ref('')

// Status Memuat Data
const isLoadingEvents = ref(true)
const isLoadingSchedules = ref(false)
const isLoadingGrading = ref(false)
const isSavingGrade = ref(false)
const errorMessage = ref('')

// Opsi kelas penilaian: target event digabung dengan kelas yang benar-benar punya jadwal,
// bersumber dari master classes agar kelas baru seperti 7B tidak tertinggal.
const classOptions = computed(() => {
  const normalizeName = (name) => String(name || '').trim().toLowerCase()
  const targetIds = new Set()
  const targetNames = new Set()
  for (const sch of schedulesList.value) {
    for (const id of sch.target_class_ids || []) targetIds.add(id)
    for (const name of sch.target_class_names || []) targetNames.add(normalizeName(name))
  }

  const merged = new Map()
  for (const cls of eventClasses.value) merged.set(cls.id, cls)
  for (const cls of allClasses.value) {
    const inEvent = eventClasses.value.some(c => c.id === cls.id)
    const inSchedule = targetIds.has(cls.id) || targetNames.has(normalizeName(cls.name))
    if (inEvent || inSchedule) merged.set(cls.id, cls)
  }

  return [...merged.values()].sort((a, b) => {
    const gradeA = Number(a.grade_level || 0)
    const gradeB = Number(b.grade_level || 0)
    if (gradeA !== gradeB) return gradeA - gradeB
    return String(a.name || '').localeCompare(String(b.name || ''), 'id')
  })
})

// Data Rekap Penilaian
const gradingData = ref(null)
const students = ref([])
const summaryStats = ref({
  total_students: 0,
  submitted_count: 0,
  in_progress_count: 0,
  not_started_count: 0,
  needs_grading_count: 0,
  graded_count: 0,
  passed_count: 0,
  failed_count: 0,
  average_score: 0,
  highest_score: 0,
  lowest_score: 0
})

// Filter Tabel & Pencarian
const searchQuery = ref('')

// State Halaman Koreksi Esai Workspace & Font Ramah Guru
const isGradingModalOpen = ref(false)
const isLoadingEssayDetail = ref(false)
const activeAttemptId = ref(null)
const activeStudentEssay = ref(null)
const essayScoresDraft = ref([])
const correctionNotesDraft = ref('')
const gradingFontSize = ref('large') // 'normal' | 'large' | 'xl'

// State Profil Sekolah & Dokumen Cetak Leger Resmi
const schoolProfile = ref(null)
const showPrintLegerModal = ref(false)

const isGradingWorkspaceActive = computed(() => {
  return isGradingModalOpen.value && !!activeAttemptId.value
})

const questionPromptFontClass = computed(() => {
  if (gradingFontSize.value === 'xl') return 'text-xl leading-relaxed'
  if (gradingFontSize.value === 'large') return 'text-lg leading-relaxed'
  return 'text-base leading-normal'
})

const studentAnswerFontClass = computed(() => {
  if (gradingFontSize.value === 'xl') return 'text-xl leading-loose font-medium'
  if (gradingFontSize.value === 'large') return 'text-lg leading-relaxed font-medium'
  return 'text-base leading-normal'
})

const guideKeyFontClass = computed(() => {
  if (gradingFontSize.value === 'xl') return 'text-base leading-relaxed'
  if (gradingFontSize.value === 'large') return 'text-sm leading-relaxed'
  return 'text-xs leading-normal'
})

// Inisialisasi: Ambil Daftar Event
const initPage = async () => {
  isLoadingEvents.value = true
  errorMessage.value = ''
  try {
    const [eventsRes, profileRes, classesRes] = await Promise.all([
      examCenterApi.getEvents(),
      settingsApi.getSettings().catch(() => ({ data: { data: null } })),
      academicApi.getClasses().catch(() => ({ data: { data: [] } }))
    ])

    eventsList.value = eventsRes.data?.data || []
    schoolProfile.value = profileRes.data?.data || null
    allClasses.value = classesRes.data?.data || []

    if (!selectedEventId.value && eventsList.value.length > 0) {
      const activeEvent = eventsList.value.find(e => e.status === 'ongoing' || e.status === 'active' || e.status === 'ready')
      selectedEventId.value = String(activeEvent ? activeEvent.id : eventsList.value[0].id)
    }

    if (selectedEventId.value) {
      updateQueryParams()
      await loadEventMaster(selectedEventId.value)
    }
  } catch (err) {
    console.error('Gagal menginisialisasi modul penilaian:', err)
    errorMessage.value = 'Gagal memuat kegiatan ujian sekolah. Silakan muat ulang halaman.'
  } finally {
    isLoadingEvents.value = false
  }
}

// Memuat Detail Event (Daftar Kelas yang Berpartisipasi & Jadwal Ujian)
const loadEventMaster = async (eventId) => {
  if (!eventId) return
  isLoadingSchedules.value = true
  try {
    const [eventDetailRes, schedulesRes] = await Promise.all([
      examCenterApi.getEvent(eventId),
      examCenterApi.getSchedules(eventId)
    ])

    const ev = eventDetailRes.data?.data
    eventClasses.value = ev?.target_classes || []
    schedulesList.value = schedulesRes.data?.data || []

    // Pastikan kelas terpilih masih tersedia di opsi penilaian
    const isClassValid = classOptions.value.some(c => c.id === selectedClassId.value)
    if (!isClassValid) {
      selectedClassId.value = classOptions.value.length > 0 ? classOptions.value[0].id : ''
    }

    // Untuk Guru: prioritaskan kelas yang memiliki jadwal ujian milik guru tersebut
    if (isTeacherPortal.value && schedulesList.value.length > 0) {
      const myTeacherId = authStore.user?.teacher_profile?.id || authStore.user?.teacher_id
      const myUserId = authStore.user?.id
      const myFullName = authStore.user?.full_name?.toLowerCase().trim()

      const teacherSchedules = schedulesList.value.filter(s => {
        if (s.status === 'draft') return false
        if (myTeacherId && s.bank_soal_teacher_id && s.bank_soal_teacher_id === myTeacherId) return true
        if (myUserId && s.bank_soal_teacher_user_id && s.bank_soal_teacher_user_id === myUserId) return true
        if (myUserId && s.bank_soal_created_by_user_id && s.bank_soal_created_by_user_id === myUserId) return true
        if (myFullName && s.bank_soal_teacher_name && s.bank_soal_teacher_name.toLowerCase().trim() === myFullName) return true
        return false
      })

      if (teacherSchedules.length > 0) {
        const matchedClass = classOptions.value.find(cls =>
          teacherSchedules.some(s =>
            !s.target_class_ids || s.target_class_ids.length === 0 || s.target_class_ids.includes(cls.id) ||
            (s.target_class_names && s.target_class_names.some(cn => cn.trim().toLowerCase() === cls.name.trim().toLowerCase()))
          )
        )
        if (matchedClass) {
          selectedClassId.value = matchedClass.id
        }
      }
    }

    syncSelectedSchedule()

    // Selalu pastikan data penilaian dimuat saat master event & jadwal siap
    if (selectedScheduleId.value) {
      await loadGradingData()
    }
  } catch (err) {
    console.error('Gagal memuat master event ujian:', err)
    toastStore.error('Gagal Memuat Data', 'Tidak dapat mengambil kelas dan jadwal mata pelajaran untuk kegiatan ini.')
  } finally {
    isLoadingSchedules.value = false
  }
}

// Jadwal yang Relevan untuk Kelas Terpilih
const availableSchedulesForClass = computed(() => {
  // Data penilaian ujian dapat diakses untuk jadwal yang siap, berlangsung, maupun yang sudah selesai (bukan draft kosong)
  let validList = schedulesList.value.filter(s => s.status !== 'draft')

  // Jika diakses oleh Guru, hanya tampilkan jadwal untuk mapel / bank soal miliknya
  if (isTeacherPortal.value) {
    const myTeacherId = authStore.user?.teacher_profile?.id || authStore.user?.teacher_id
    const myUserId = authStore.user?.id
    const myFullName = authStore.user?.full_name?.toLowerCase().trim()

    validList = validList.filter(s => {
      // 1. Cocokkan ID Profil Guru pada Bank Soal
      if (myTeacherId && s.bank_soal_teacher_id && s.bank_soal_teacher_id === myTeacherId) return true
      // 2. Cocokkan User ID Akun Guru pada Bank Soal
      if (myUserId && s.bank_soal_teacher_user_id && s.bank_soal_teacher_user_id === myUserId) return true
      // 3. Cocokkan Pembuat Bank Soal
      if (myUserId && s.bank_soal_created_by_user_id && s.bank_soal_created_by_user_id === myUserId) return true
      // 4. Cocokkan Nama Lengkap Guru pada Bank Soal
      if (myFullName && s.bank_soal_teacher_name && s.bank_soal_teacher_name.toLowerCase().trim() === myFullName) return true
      return false
    })
  }

  if (validList.length === 0) return []

  if (!selectedClassId.value) {
    const seenSubjects = new Set()
    return validList.filter(s => {
      const key = s.subject_id || s.subject_name
      if (seenSubjects.has(key)) return false
      seenSubjects.add(key)
      return true
    })
  }

  const selectedClass = classOptions.value.find(c => c.id === selectedClassId.value)
  if (!selectedClass) return validList

  const targetNorm = selectedClass.name.trim().toLowerCase()
  const filtered = validList.filter(s => {
    if (s.target_class_ids && Array.isArray(s.target_class_ids) && s.target_class_ids.length > 0) {
      if (s.target_class_ids.includes(selectedClassId.value)) return true
    }
    if (s.target_class_names && Array.isArray(s.target_class_names) && s.target_class_names.length > 0) {
      if (s.target_class_names.some(cn => cn.trim().toLowerCase() === targetNorm)) return true
    }
    // Jika jadwal berlaku ke semua rombel event
    if ((!s.target_class_ids || s.target_class_ids.length === 0) &&
        (!s.target_class_names || s.target_class_names.length === 0)) {
      return true
    }
    return false
  })

  // Deduplikasi per mata pelajaran: setiap kelas hanya menampilkan 1 jadwal per mapel
  const uniqueSchedules = []
  const seen = new Set()
  for (const s of filtered) {
    const key = s.subject_id || s.subject_name
    if (!seen.has(key)) {
      seen.add(key)
      uniqueSchedules.push(s)
    }
  }

  return uniqueSchedules
})

// Sinkronisasi Otomatis Jadwal yang Dipilih Sesuai Kelas
const syncSelectedSchedule = () => {
  const currentList = availableSchedulesForClass.value
  if (currentList.length === 0) {
    selectedScheduleId.value = ''
    gradingData.value = null
    students.value = []
    return
  }

  const isScheduleValid = currentList.some(s => s.id === selectedScheduleId.value)
  if (!isScheduleValid) {
    selectedScheduleId.value = currentList[0].id
  }
}

// Memuat Nilai Siswa Sesuai Jadwal dan Kelas
const loadGradingData = async () => {
  if (!selectedScheduleId.value) {
    gradingData.value = null
    students.value = []
    return
  }

  isLoadingGrading.value = true
  errorMessage.value = ''
  try {
    const params = {}
    if (selectedClassId.value) {
      params.class_id = selectedClassId.value
    }

    const res = await examCenterApi.getGradingStudents(selectedScheduleId.value, params)
    const data = res.data?.data
    if (data) {
      gradingData.value = data.schedule || null
      summaryStats.value = data.summary || {
        total_students: 0,
        submitted_count: 0,
        in_progress_count: 0,
        not_started_count: 0,
        needs_grading_count: 0,
        graded_count: 0,
        passed_count: 0,
        failed_count: 0,
        average_score: 0,
        highest_score: 0,
        lowest_score: 0
      }
      students.value = data.students || []
    } else {
      students.value = []
    }
  } catch (err) {
    console.error('Gagal memuat nilai siswa:', err)
    errorMessage.value = 'Gagal mengambil data penilaian pengerjaan siswa.'
  } finally {
    isLoadingGrading.value = false
  }
}

// Sinkronisasi Query URL Bersih (Hanya mempertahankan event_id jika ada)
const updateQueryParams = () => {
  const query = {}
  if (selectedEventId.value) {
    query.event_id = selectedEventId.value
  }
  router.replace({ query })
}

// Watchers Sinkronisasi Filter
watch(selectedEventId, async (newVal, oldVal) => {
  if (!newVal || newVal === oldVal) return
  selectedClassId.value = ''
  selectedScheduleId.value = ''
  updateQueryParams()
  await loadEventMaster(newVal)
})

watch(selectedClassId, async (newVal, oldVal) => {
  if (!newVal || newVal === oldVal) return
  syncSelectedSchedule()
  if (selectedScheduleId.value) {
    await loadGradingData()
  }
})

watch(selectedScheduleId, async (newVal, oldVal) => {
  if (!newVal || newVal === oldVal) return
  await loadGradingData()
})

// Jadwal Aktif
const currentSchedule = computed(() => {
  return schedulesList.value.find(s => s.id === selectedScheduleId.value) || gradingData.value || null
})

// Status Rekap Nilai Telah Disahkan
const isScheduleRecapitulated = computed(() => {
  return !!(
    gradingData.value?.is_grades_recapitulated ||
    currentSchedule.value?.is_grades_recapitulated ||
    activeStudentEssay.value?.is_grades_recapitulated
  )
})

// Pejabat Pengesah Rekap Nilai Resmi
const currentScheduleRecapOfficer = computed(() => {
  return gradingData.value?.recapitulated_by_user_name ||
         currentSchedule.value?.recapitulated_by_user_name ||
         'Admin Akademik'
})

// Format Waktu Pengesahan Lengkap
const currentScheduleRecapDateFormatted = computed(() => {
  const dateStr = gradingData.value?.grades_recapitulated_at || currentSchedule.value?.grades_recapitulated_at
  if (!dateStr) return '-'
  try {
    const d = new Date(dateStr)
    return d.toLocaleDateString('id-ID', {
      weekday: 'long',
      day: 'numeric',
      month: 'long',
      year: 'numeric',
      hour: '2-digit',
      minute: '2-digit'
    }) + ' WIB'
  } catch {
    return dateStr
  }
})

const openPrintLegerModal = () => {
  showPrintLegerModal.value = true
}

const executePrintLeger = () => {
  window.print()
}

// Bobot PG dan Esai untuk Label Kolom
const mcWeightLabel = computed(() => {
  const sched = currentSchedule.value
  if (!sched || sched.mc_weight === undefined || sched.mc_weight === null) return 100
  return Number(sched.mc_weight)
})

const essayWeightLabel = computed(() => {
  const sched = currentSchedule.value
  if (!sched || sched.essay_weight === undefined || sched.essay_weight === null) return 0
  return Number(sched.essay_weight)
})

// Status Ada Soal Esai pada Jadwal Terpilih (Akurat tanpa menyamakan butir PG)
const hasEssayQuestions = computed(() => {
  const sched = currentSchedule.value
  if (!sched) return false
  if (sched.bank_soal_essay_questions !== undefined && sched.bank_soal_essay_questions > 0) return true
  if (sched.essay_weight !== undefined && sched.essay_weight > 0) return true
  if (students.value && students.value.some(s => s.essay_status && s.essay_status !== 'no_essay')) return true
  return false
})

// Filter Siswa Sesuai Pencarian Nama
const filteredStudents = computed(() => {
  let list = students.value || []
  if (searchQuery.value.trim()) {
    const q = searchQuery.value.trim().toLowerCase()
    list = list.filter(s => s.student_name && s.student_name.toLowerCase().includes(q))
  }
  return list
})

// Indeks Siswa yang Sedang Dikoreksi
const currentStudentIndex = computed(() => {
  if (!activeAttemptId.value) return -1
  return filteredStudents.value.findIndex(s => s.attempt_id === activeAttemptId.value)
})

const hasPrevStudent = computed(() => {
  return currentStudentIndex.value > 0
})

const hasNextStudent = computed(() => {
  return currentStudentIndex.value >= 0 && currentStudentIndex.value < filteredStudents.value.length - 1
})

const navigateToStudent = async (direction) => {
  if (direction === 'prev' && hasPrevStudent.value) {
    const prev = filteredStudents.value[currentStudentIndex.value - 1]
    await openEssayGradingModal(prev.attempt_id)
  } else if (direction === 'next' && hasNextStudent.value) {
    const next = filteredStudents.value[currentStudentIndex.value + 1]
    await openEssayGradingModal(next.attempt_id)
  }
}

// Buka Modal Koreksi Esai Siswa
const openEssayGradingModal = async (attemptId) => {
  activeAttemptId.value = attemptId
  isGradingModalOpen.value = true
  isLoadingEssayDetail.value = true
  correctionNotesDraft.value = ''
  essayScoresDraft.value = []

  try {
    const res = await examCenterApi.getStudentEssayDetail(attemptId)
    const data = res.data?.data
    activeStudentEssay.value = data

    if (data && data.questions) {
      essayScoresDraft.value = data.questions.map(q => ({
        question_id: q.question_id,
        score: typeof q.score === 'number' ? q.score : 0,
        feedback: q.feedback || ''
      }))
    }
    correctionNotesDraft.value = data?.notes || ''
  } catch (err) {
    console.error('Gagal memuat detail jawaban esai:', err)
    toastStore.error('Gagal Memuat Soal', 'Tidak dapat mengambil lembar jawaban esai siswa.')
    isGradingModalOpen.value = false
  } finally {
    isLoadingEssayDetail.value = false
  }
}

// Tutup Modal Koreksi
const closeGradingModal = () => {
  isGradingModalOpen.value = false
  activeAttemptId.value = null
  activeStudentEssay.value = null
  essayScoresDraft.value = []
}

// State Lembar Jawaban Pilihan Ganda (read-only, koreksi PG tetap otomatis)
const isMCDetailOpen = ref(false)
const isLoadingMCDetail = ref(false)
const activeMCAttemptId = ref(null)
const activeMCStudent = ref(null)
const mcAnswers = ref([])

const mcAnswerStats = computed(() => {
  const list = mcAnswers.value || []
  return {
    total: list.length,
    correct: list.filter(q => q.is_correct).length,
    incorrect: list.filter(q => !q.is_correct && !!q.selected_key).length,
    unanswered: list.filter(q => !q.selected_key).length
  }
})

const openMCAnswerModal = async (attemptId, student) => {
  activeMCAttemptId.value = attemptId
  activeMCStudent.value = student
  mcAnswers.value = []
  isMCDetailOpen.value = true
  isLoadingMCDetail.value = true

  try {
    const res = await examCenterApi.getStudentMCAnswers(attemptId)
    mcAnswers.value = res.data?.data?.mc_questions || []
  } catch (err) {
    console.error('Gagal memuat jawaban pilihan ganda:', err)
    toastStore.error('Gagal Memuat Soal', 'Tidak dapat mengambil lembar jawaban pilihan ganda siswa.')
    isMCDetailOpen.value = false
  } finally {
    isLoadingMCDetail.value = false
  }
}

const closeMCAnswerModal = () => {
  isMCDetailOpen.value = false
  activeMCAttemptId.value = null
  activeMCStudent.value = null
  mcAnswers.value = []
}

const formatMCQuestionSnippet = (prompt) => {
  if (!prompt || typeof prompt !== 'string') return ''
  return prompt
    .replace(/!\[[^\]]*\]\([^)]+\)/g, '[Gambar]')
    .replace(/<img\s+[^>]*>/gi, '[Gambar]')
    .replace(/\$\$([\s\S]+?)\$\$/g, (_, formula) => `$${formula.trim()}$`)
    .replace(/^#{1,3}\s+/gm, '')
    .replace(/\s*\n+\s*/g, ' ')
    .trim()
}

// Hitung Rata-Rata Skor Esai Draft
const liveAverageEssayScore = computed(() => {
  if (!essayScoresDraft.value.length) return 0
  const sum = essayScoresDraft.value.reduce((acc, curr) => acc + (Number(curr.score) || 0), 0)
  return Math.round((sum / essayScoresDraft.value.length) * 100) / 100
})

// Hitung Simulasi Nilai Akhir Draft
const liveCalculatedFinalScore = computed(() => {
  if (!activeStudentEssay.value) return 0
  const mcScore = activeStudentEssay.value.mc_score || 0
  const mcWeight = activeStudentEssay.value.mc_weight || 0
  const essayWeight = activeStudentEssay.value.essay_weight || 0
  const essayScore = liveAverageEssayScore.value

  const finalCalc = (mcScore * mcWeight / 100) + (essayScore * essayWeight / 100)
  return Math.min(100, Math.round(finalCalc * 100) / 100)
})

// Simpan Hasil Koreksi Esai Siswa
const saveEssayGrade = async (stayOrNext = 'stay') => {
  if (!activeAttemptId.value) return
  if (isScheduleRecapitulated.value) {
    toastStore.error('Penilaian Terkunci', 'Nilai ujian pada jadwal ini telah resmi disahkan dan tidak dapat diubah lagi.')
    return
  }
  isSavingGrade.value = true

  try {
    const payload = {
      scores: essayScoresDraft.value,
      notes: correctionNotesDraft.value ? correctionNotesDraft.value : null
    }

    const res = await examCenterApi.saveStudentEssayGrade(activeAttemptId.value, payload)
    toastStore.success('Nilai Disimpan', 'Koreksi esai siswa berhasil disimpan.')

    const updatedData = res.data?.data
    if (updatedData) {
      const idx = students.value.findIndex(s => s.attempt_id === activeAttemptId.value)
      if (idx !== -1) {
        students.value[idx].essay_score = updatedData.essay_score
        students.value[idx].final_score = updatedData.final_score
        students.value[idx].is_passed = updatedData.is_passed
        students.value[idx].essay_status = updatedData.essay_status
      }
    }

    if (stayOrNext === 'next' && hasNextStudent.value) {
      const nextStudent = filteredStudents.value[currentStudentIndex.value + 1]
      await openEssayGradingModal(nextStudent.attempt_id)
    } else {
      closeGradingModal()
      await loadGradingData()
    }
  } catch (err) {
    console.error('Gagal menyimpan nilai esai:', err)
    toastStore.error('Gagal Menyimpan', 'Terjadi kesalahan saat menyimpan nilai koreksi esai.')
  } finally {
    isSavingGrade.value = false
  }
}

// Beri Nilai Instan Cepat pada Butir Soal (0, 25, 50, 75, 100)
const setQuickScore = (index, val) => {
  if (essayScoresDraft.value[index]) {
    essayScoresDraft.value[index].score = val
  }
}

// Ekspor Data Nilai ke Format CSV
const handleExportCSV = () => {
  if (!students.value.length) {
    toastStore.error('Ekspor Gagal', 'Tidak ada data nilai yang dapat diekspor.')
    return
  }

  const sched = currentSchedule.value
  const schedName = sched?.subject_name || 'Ujian'
  const selectedClassName = classOptions.value.find(c => c.id === selectedClassId.value)?.name || '-'

  const headers = ['No', 'Nama Siswa', 'Status Sesi', 'Nilai PG', 'Nilai Esai', 'Nilai Akhir']
  const rows = filteredStudents.value.map((s, idx) => [
    idx + 1,
    `"${(s.student_name || '').replace(/"/g, '""')}"`,
    s.attempt_status === 'submitted' ? 'Selesai' : s.attempt_status === 'in_progress' ? 'Mengerjakan' : 'Belum Mulai',
    s.mc_score.toFixed(2),
    s.essay_score.toFixed(2),
    s.final_score.toFixed(2)
  ])

  const csvContent = '\uFEFF' + [
    `# Rekap Nilai Ujian - Kelas ${selectedClassName} - Mapel ${schedName}`,
    headers.join(','),
    ...rows.map(r => r.join(','))
  ].join('\r\n')

  const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' })
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.setAttribute('download', `rekap-nilai-${selectedClassName}-${schedName}.csv`)
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
  URL.revokeObjectURL(url)

  toastStore.success('Ekspor Selesai', 'Berkas rekap nilai CSV berhasil diunduh.')
}

// Helper Nama Kelas Terpilih
const selectedClassName = computed(() => {
  return classOptions.value.find(c => c.id === selectedClassId.value)?.name || 'Semua Rombel'
})

// Helper Resolusi Media Gambar/Audio
const resolveMediaUrl = (url) => {
  if (!url || typeof url !== 'string') return ''
  let clean = url.trim().replace(/\\/g, '/')
  if (clean.startsWith('http://') || clean.startsWith('https://') || clean.startsWith('data:') || clean.startsWith('blob:')) {
    return clean
  }
  if (!clean.startsWith('/')) {
    clean = '/' + clean
  }
  return clean
}

const isAudioUrl = (url) => {
  if (!url) return false
  return /\.(mp3|wav|ogg|m4a|aac)(\?.*)?$/i.test(url)
}

// Rekapitulasi Resmi Nilai Ujian
const isRecapping = ref(false)
const isRecapModalOpen = ref(false)

const formatRecapDate = (dateStr) => {
  if (!dateStr) return '-'
  try {
    const d = new Date(dateStr)
    return d.toLocaleDateString('id-ID', {
      day: 'numeric',
      month: 'short',
      year: 'numeric'
    })
  } catch {
    return dateStr
  }
}

const openRecapModal = () => {
  if (!selectedScheduleId.value) return
  isRecapModalOpen.value = true
}

const closeRecapModal = () => {
  if (isRecapping.value) return
  isRecapModalOpen.value = false
}

const executeRecapGrades = async () => {
  if (!selectedScheduleId.value) return

  if (summaryStats.value.submitted_count === 0) {
    toastStore.error(
      'Belum Ada Pengumpulan',
      'Belum ada siswa yang mengumpulkan lembar ujian pada jadwal ini. Rekap nilai hanya dapat disahkan jika minimal terdapat 1 siswa yang telah selesai.'
    )
    return
  }

  if (summaryStats.value.needs_grading_count > 0) {
    toastStore.error(
      'Koreksi Belum Lengkap',
      `Masih ada ${summaryStats.value.needs_grading_count} jawaban esai siswa yang belum dikoreksi. Harap selesaikan penilaian esai terlebih dahulu.`
    )
    return
  }

  isRecapping.value = true
  try {
    await examCenterApi.recapScheduleGrades(selectedScheduleId.value)
    toastStore.success('Rekapitulasi Berhasil', 'Rekapitulasi nilai ujian resmi disahkan.')
    isRecapModalOpen.value = false
    await loadGradingData()
    if (selectedEventId.value) {
      const res = await examCenterApi.getSchedules(selectedEventId.value)
      schedulesList.value = res.data?.data || []
    }
  } catch (err) {
    console.error('Gagal mengesahkan rekap nilai:', err)
    const errDetail = err.response?.data?.message || 'Terjadi kesalahan saat mengesahkan rekap nilai.'
    toastStore.error('Gagal Rekap Nilai', errDetail)
  } finally {
    isRecapping.value = false
  }
}

onMounted(async () => {
  if (authStore.isAuthenticated && authStore.isTeacher && !authStore.user?.teacher_profile) {
    try {
      await authStore.fetchUser()
    } catch (e) {
      console.warn('Gagal memuat profil guru terbaru:', e)
    }
  }
  initPage()
})
</script>

<template>
  <component :is="currentLayout">
    <div class="space-y-5">

      <!-- ============================================================= -->
      <!-- 1. HEADER HALAMAN (STANDAR USERSVIEW / ACADEMICVIEW)          -->
      <!-- ============================================================= -->
      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pb-2 border-b border-brand-border">
        <div>
          <h2 class="text-xl font-bold text-brand-dark">Penilaian Ujian</h2>
          <p class="text-xs text-brand-muted mt-0.5">
            Rekapitulasi hasil penilaian pengerjaan siswa dan koreksi jawaban esai per kegiatan dan kelas.
          </p>
        </div>

        <div class="flex items-center gap-2">
          <!-- Tombol / Status Sahkan Rekap Nilai -->
          <div v-if="selectedScheduleId && (gradingData || currentSchedule)" class="flex items-center">
            <div
              v-if="gradingData?.is_grades_recapitulated || currentSchedule?.is_grades_recapitulated"
              class="inline-flex items-center gap-1.5 px-3 py-2 rounded-md bg-emerald-50 border border-emerald-200 text-xs font-semibold text-emerald-700 shadow-xs"
              :title="`Rekap nilai telah disahkan pada ${formatRecapDate(gradingData?.grades_recapitulated_at || currentSchedule?.grades_recapitulated_at)}`"
            >
              <CheckCircle2 class="w-3.5 h-3.5 text-emerald-600" />
              <span>Nilai Sudah Direkap</span>
            </div>
            <button
              v-else
              type="button"
              @click="openRecapModal"
              :disabled="isLoadingGrading || isRecapping || summaryStats.submitted_count === 0"
              class="inline-flex items-center gap-1.5 px-3 py-2 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primary/90 transition-colors cursor-pointer shadow-xs disabled:opacity-50"
              title="Sahkan rekapitulasi nilai ujian untuk mengunci hasil akhir dan mengizinkan pengelolaan jadwal"
            >
              <CheckCheck class="w-3.5 h-3.5" />
              <span>Sahkan Rekap Nilai</span>
            </button>
          </div>

          <!-- Tombol Cetak Leger Resmi (Hanya Tampil Jika Rekap Disahkan) -->
          <button
            v-if="isScheduleRecapitulated"
            type="button"
            @click="openPrintLegerModal"
            :disabled="isLoadingGrading || students.length === 0"
            class="inline-flex items-center gap-1.5 px-3 py-2 rounded-md bg-emerald-700 text-white text-xs font-semibold hover:bg-emerald-800 transition-colors cursor-pointer shadow-xs disabled:opacity-50"
            title="Cetak Leger Rekap Nilai Resmi dengan Kop Surat Sekolah"
          >
            <Printer class="w-3.5 h-3.5" />
            <span>Cetak Leger</span>
          </button>

          <button
            type="button"
            @click="handleExportCSV"
            :disabled="isLoadingGrading || students.length === 0"
            class="inline-flex items-center gap-1.5 px-3 py-2 rounded-md border border-brand-border bg-white text-xs font-semibold text-brand-dark hover:bg-brand-cream transition-colors cursor-pointer shadow-xs disabled:opacity-50"
            title="Unduh rekapitulasi nilai siswa ke format CSV"
          >
            <Download class="w-3.5 h-3.5 text-brand-muted" />
            <span>Ekspor CSV</span>
          </button>
        </div>
      </div>

      <!-- ============================================================= -->
      <!-- BANNER OTORITATIF RESMI JIKA REKAP NILAI TELAH DISAHKAN      -->
      <!-- ============================================================= -->
      <div
        v-if="isScheduleRecapitulated"
        class="p-4 sm:p-5 rounded-xl border border-emerald-300 bg-gradient-to-r from-emerald-50/90 via-emerald-50/50 to-teal-50/70 shadow-xs flex flex-col md:flex-row md:items-center justify-between gap-4"
      >
        <div class="flex items-start sm:items-center gap-3.5">
          <div class="w-10 h-10 rounded-xl bg-emerald-100 text-emerald-800 border border-emerald-300 flex items-center justify-center shrink-0 shadow-2xs">
            <CheckCheck class="w-5 h-5" />
          </div>
          <div>
            <div class="flex flex-wrap items-center gap-2">
              <h3 class="text-sm sm:text-base font-bold text-emerald-950">
                Rekapitulasi Nilai Resmi Telah Disahkan
              </h3>
              <span class="px-2.5 py-0.5 rounded-full text-[10px] font-black uppercase tracking-wider bg-emerald-200/80 text-emerald-900 border border-emerald-300">
                Terkunci Permanen (Read-Only)
              </span>
            </div>
            <p class="text-xs text-emerald-900/90 mt-0.5 leading-relaxed">
              Disahkan oleh <strong>{{ currentScheduleRecapOfficer }}</strong> pada {{ currentScheduleRecapDateFormatted }}. Seluruh nilai pengerjaan siswa pada jadwal ini telah dibukukan secara resmi dan terlindungi dari manipulasi.
            </p>
          </div>
        </div>

        <div class="flex items-center gap-2.5 shrink-0">
          <button
            type="button"
            @click="openPrintLegerModal"
            class="inline-flex items-center gap-1.5 px-4 py-2.5 rounded-lg bg-emerald-700 hover:bg-emerald-800 text-white text-xs font-bold transition-all cursor-pointer shadow-xs"
          >
            <Printer class="w-4 h-4" />
            <span>Cetak Leger Resmi</span>
          </button>
        </div>
      </div>

      <!-- ============================================================= -->
      <!-- 2. KARTU STATISTIK RINGKASAN (STANDAR USERSVIEW)              -->
      <!-- ============================================================= -->
      <div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Total Siswa</span>
            <Users class="w-4 h-4 text-brand-primary" />
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">{{ summaryStats.total_students }}</p>
        </div>

        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Sudah Selesai</span>
            <CheckCircle2 class="w-4 h-4 text-emerald-600" />
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">{{ summaryStats.submitted_count }}</p>
        </div>

        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Perlu Koreksi</span>
            <AlertCircle class="w-4 h-4 text-amber-600" />
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">{{ summaryStats.needs_grading_count }}</p>
        </div>

        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Rata-Rata Nilai</span>
            <BookOpen class="w-4 h-4 text-brand-primary" />
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">{{ summaryStats.average_score.toFixed(1) }}</p>
        </div>
      </div>

      <!-- ============================================================= -->
      <!-- 3. CONTAINER DATATABLE DENGAN TOOLBAR FILTER TERPADU          -->
      <!-- ============================================================= -->
      <div class="bg-brand-surface rounded-lg border border-brand-border overflow-hidden shadow-xs">
        
        <!-- Toolbar Kontrol: Filter Dropdowns & Pencarian Siswa -->
        <div class="p-3.5 border-b border-brand-border flex flex-col md:flex-row md:items-center justify-between gap-3 bg-brand-cream/30 text-xs">
          
          <div class="flex flex-wrap items-center gap-3">
            <!-- Filter 1: Kegiatan Ujian -->
            <div class="flex items-center gap-1.5 text-brand-muted">
              <span>Ujian:</span>
              <select
                v-model="selectedEventId"
                :disabled="isLoadingEvents || eventsList.length === 0"
                class="px-2.5 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none cursor-pointer"
              >
                <option v-for="ev in eventsList" :key="ev.id" :value="ev.id">
                  {{ ev.title }}
                </option>
              </select>
            </div>

            <!-- Filter 2: Rombel / Kelas (Target Event + Kelas yang Memiliki Jadwal) -->
            <div class="flex items-center gap-1.5 text-brand-muted">
              <span>Kelas:</span>
              <select
                v-model="selectedClassId"
                :disabled="isLoadingEvents || classOptions.length === 0"
                class="px-2.5 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none cursor-pointer"
              >
                <option v-for="cls in classOptions" :key="cls.id" :value="cls.id">
                  Kelas {{ cls.name }}
                </option>
              </select>
            </div>

            <!-- Filter 3: Mata Pelajaran (Hanya Mapel yang Diujikan pada Kelas Terpilih) -->
            <div class="flex items-center gap-1.5 text-brand-muted">
              <span>Mapel:</span>
              <select
                v-model="selectedScheduleId"
                :disabled="isLoadingSchedules || availableSchedulesForClass.length === 0"
                class="px-2.5 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none cursor-pointer"
              >
                <option v-if="availableSchedulesForClass.length === 0" value="">
                  Belum ada jadwal ujian untuk kelas ini
                </option>
                <option
                  v-for="sch in availableSchedulesForClass"
                  :key="sch.id"
                  :value="sch.id"
                >
                  {{ sch.subject_name }} {{ sch.status === 'completed' ? '(Selesai)' : '' }}
                </option>
              </select>
            </div>
          </div>

          <!-- Input Pencarian Cepat Nama Siswa -->
          <div class="relative w-full md:w-60">
            <span class="absolute inset-y-0 left-0 flex items-center pl-2.5 text-brand-muted pointer-events-none">
              <Search class="w-3.5 h-3.5" />
            </span>
            <input
              type="text"
              v-model="searchQuery"
              placeholder="Cari nama siswa..."
              class="w-full pl-8 pr-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none placeholder:text-brand-muted/70"
            />
          </div>

        </div>

        <!-- State 1: Memuat Data (Loading State) -->
        <div v-if="isLoadingGrading" class="p-12 text-center">
          <div class="inline-block animate-spin w-7 h-7 border-2 border-brand-primary border-t-transparent rounded-full mb-2"></div>
          <p class="text-xs font-semibold text-brand-dark">Memuat penilaian siswa...</p>
        </div>

        <!-- State 2: Terjadi Galat (Error State) -->
        <div v-else-if="errorMessage" class="p-8 text-center bg-rose-50/50">
          <AlertCircle class="w-7 h-7 text-rose-600 mx-auto mb-2" />
          <p class="text-xs font-bold text-rose-800">{{ errorMessage }}</p>
          <button
            type="button"
            @click="loadGradingData"
            class="mt-2.5 px-3 py-1.5 rounded bg-rose-700 text-white text-xs font-semibold hover:bg-rose-800 transition-colors cursor-pointer"
          >
            Coba Lagi
          </button>
        </div>

        <!-- State 3: Belum Ada Jadwal / Data Kosong -->
        <div v-else-if="filteredStudents.length === 0" class="p-12 text-center text-brand-muted">
          <Users class="w-8 h-8 text-brand-muted/60 mx-auto mb-2" />
          <p class="text-xs font-semibold text-brand-dark">
            {{ availableSchedulesForClass.length === 0 ? 'Belum Ada Jadwal Ujian' : 'Tidak Ada Data Siswa' }}
          </p>
          <p class="text-[11px] text-brand-muted mt-0.5 max-w-md mx-auto">
            {{ availableSchedulesForClass.length === 0
              ? 'Belum ada jadwal mata pelajaran ujian untuk rombel kelas ini.'
              : (searchQuery ? 'Tidak ada siswa yang sesuai dengan pencarian.' : 'Belum ada pengerjaan ujian untuk rombel dan mapel ini.') }}
          </p>
        </div>

        <!-- State 4: Tabel Penilaian Ringkas Sesuai Kebutuhan -->
        <div v-else class="overflow-x-auto w-full">
          <table class="w-full text-left text-xs border-collapse">
            <thead class="bg-brand-cream/70 border-b border-brand-border text-brand-muted text-[11px] font-bold whitespace-nowrap">
              <tr>
                <th class="p-3 w-12 text-center">No</th>
                <th class="p-3">Nama Siswa</th>
                <th class="p-3 text-center">Status Sesi</th>
                <th class="p-3 text-right">
                  <span>Nilai PG</span>
                  <span class="text-[10px] text-brand-muted font-normal ml-1">({{ mcWeightLabel }}%)</span>
                </th>
                <th class="p-3 text-right">
                  <span>Nilai Esai</span>
                  <span class="text-[10px] text-brand-muted font-normal ml-1">({{ essayWeightLabel }}%)</span>
                </th>
                <th class="p-3 text-right font-bold">Nilai Akhir</th>
                <th class="p-3 text-center w-48">Aksi</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-brand-border">
              <tr
                v-for="(st, idx) in filteredStudents"
                :key="st.attempt_id"
                class="hover:bg-brand-cream/30 transition-colors"
              >
                <!-- Nomor Urut -->
                <td class="p-3 text-center text-brand-muted font-mono">
                  {{ idx + 1 }}
                </td>

                <!-- Nama Siswa -->
                <td class="p-3 font-semibold text-brand-dark">
                  {{ st.student_name }}
                </td>

                <!-- Status Sesi -->
                <td class="p-3 text-center">
                  <span
                    v-if="st.attempt_status === 'submitted'"
                    class="inline-flex items-center gap-1 px-2 py-0.5 rounded text-[11px] font-medium bg-emerald-50 text-emerald-800 border border-emerald-200"
                  >
                    Selesai
                  </span>
                  <span
                    v-else-if="st.attempt_status === 'in_progress'"
                    class="inline-flex items-center gap-1 px-2 py-0.5 rounded text-[11px] font-medium bg-amber-50 text-amber-800 border border-amber-200"
                  >
                    Mengerjakan
                  </span>
                  <span
                    v-else
                    class="inline-flex items-center gap-1 px-2 py-0.5 rounded text-[11px] font-medium bg-brand-cream text-brand-dark border border-brand-border"
                  >
                    Belum Mulai
                  </span>
                </td>

                <!-- Nilai PG -->
                <td class="p-3 text-right font-mono text-brand-dark">
                  {{ st.attempt_status === 'not_started' ? '-' : st.mc_score.toFixed(1) }}
                </td>

                <!-- Nilai Esai -->
                <td class="p-3 text-right font-mono text-brand-dark">
                  {{ (hasEssayQuestions && st.attempt_status !== 'not_started') ? st.essay_score.toFixed(1) : '-' }}
                </td>

                <!-- Nilai Akhir -->
                <td class="p-3 text-right font-mono font-bold text-brand-dark">
                  {{ st.attempt_status === 'not_started' ? '-' : st.final_score.toFixed(1) }}
                </td>

                <!-- Aksi: Lihat PG & Koreksi Esai -->
                <td class="p-3 text-center">
                  <div class="flex items-center justify-center gap-1.5">
                    <button
                      v-if="st.attempt_status !== 'not_started'"
                      type="button"
                      @click="openMCAnswerModal(st.attempt_id, st)"
                      class="inline-flex items-center gap-1 px-2 py-1 rounded border border-blue-200 bg-blue-50 text-xs font-semibold text-blue-800 hover:bg-blue-100 transition-colors cursor-pointer shadow-xs"
                      title="Lihat nomor soal PG yang benar/salah dan jawaban siswa"
                    >
                      <Eye class="w-3 h-3 text-blue-700" />
                      <span>PG</span>
                    </button>
                    <button
                      v-if="hasEssayQuestions && st.attempt_status !== 'not_started'"
                      type="button"
                      @click="openEssayGradingModal(st.attempt_id)"
                      class="inline-flex items-center gap-1 px-2 py-1 rounded border border-brand-border bg-white text-xs font-semibold text-brand-dark hover:bg-brand-cream transition-colors cursor-pointer shadow-xs"
                      :title="isScheduleRecapitulated ? 'Lihat lembar jawaban esai (mode baca)' : 'Koreksi jawaban esai siswa'"
                    >
                      <component :is="isScheduleRecapitulated ? Eye : Edit3" class="w-3 h-3 text-brand-muted" />
                      <span>{{ isScheduleRecapitulated ? 'Lihat' : 'Koreksi' }}</span>
                    </button>
                    <span v-if="st.attempt_status === 'not_started'" class="text-brand-muted text-[11px]">-</span>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

      </div>

      <!-- ============================================================= -->
      <!-- 4. MODAL KOREKSI ESAI ULTRA-LEBAR & RAMAH MATA GURU           -->
      <!-- ============================================================= -->
      <BaseModal
        :isOpen="isGradingModalOpen"
        :title="(isScheduleRecapitulated ? 'Lembar Jawaban: ' : 'Lembar Koreksi: ') + (activeStudentEssay?.student_name || 'Siswa')"
        :subtitle="(activeStudentEssay?.subject_name || '') + ' - ' + (activeStudentEssay?.class_name || '-') + (activeStudentEssay?.seat_number ? ` • Meja #${activeStudentEssay.seat_number}` : '')"
        maxWidth="max-w-7xl"
        @close="closeGradingModal"
      >
        <div class="space-y-5">
          <!-- Toolbar Atas Modal: Ukuran Huruf Ramah Guru & Navigasi Cepat Siswa -->
          <div class="p-3 rounded-xl bg-brand-cream/40 border border-brand-border flex flex-col sm:flex-row sm:items-center justify-between gap-3 text-xs">
            <div class="flex items-center gap-3">
              <!-- Switcher Ukuran Font -->
              <div class="flex items-center border border-brand-border rounded-lg overflow-hidden bg-white shadow-2xs">
                <span class="px-2.5 py-1 text-[11px] text-brand-muted font-bold bg-brand-cream/50">Ukuran Font:</span>
                <button
                  type="button"
                  @click="gradingFontSize = 'normal'"
                  class="px-3 py-1 font-bold transition-colors cursor-pointer"
                  :class="gradingFontSize === 'normal' ? 'bg-brand-primary text-white' : 'text-brand-dark hover:bg-brand-cream'"
                  title="Ukuran Font Standar (14px)"
                >
                  A
                </button>
                <button
                  type="button"
                  @click="gradingFontSize = 'large'"
                  class="px-3 py-1 font-bold transition-colors cursor-pointer"
                  :class="gradingFontSize === 'large' ? 'bg-brand-primary text-white' : 'text-brand-dark hover:bg-brand-cream'"
                  title="Ukuran Font Besar (16px) - Ramah Mata Guru"
                >
                  A+
                </button>
                <button
                  type="button"
                  @click="gradingFontSize = 'xl'"
                  class="px-3 py-1 font-bold transition-colors cursor-pointer"
                  :class="gradingFontSize === 'xl' ? 'bg-brand-primary text-white' : 'text-brand-dark hover:bg-brand-cream'"
                  title="Ukuran Font Sangat Besar (18px)"
                >
                  A++
                </button>
              </div>

              <span v-if="isScheduleRecapitulated" class="px-2.5 py-1 rounded-full text-[10px] font-bold bg-slate-200 text-slate-800 border border-slate-300">
                Mode Read-Only (Disahkan)
              </span>
            </div>

            <!-- Navigasi Siswa Sebelumnya / Berikutnya -->
            <div class="flex items-center gap-1.5 self-end sm:self-auto">
              <button
                type="button"
                @click="navigateToStudent('prev')"
                :disabled="!hasPrevStudent"
                class="inline-flex items-center gap-1 px-3 py-1.5 rounded-lg border border-brand-border bg-white text-xs font-semibold text-brand-dark hover:bg-brand-cream transition-colors cursor-pointer disabled:opacity-40 disabled:cursor-not-allowed shadow-2xs"
                title="Siswa Sebelumnya"
              >
                <ChevronLeft class="w-4 h-4" />
                <span>Sebelumnya</span>
              </button>

              <span class="text-xs font-bold text-brand-dark px-2.5 py-1.5 rounded-lg bg-white border border-brand-border shadow-2xs">
                {{ currentStudentIndex + 1 }} / {{ filteredStudents.length }}
              </span>

              <button
                type="button"
                @click="navigateToStudent('next')"
                :disabled="!hasNextStudent"
                class="inline-flex items-center gap-1 px-3 py-1.5 rounded-lg border border-brand-border bg-white text-xs font-semibold text-brand-dark hover:bg-brand-cream transition-colors cursor-pointer disabled:opacity-40 disabled:cursor-not-allowed shadow-2xs"
                title="Siswa Berikutnya"
              >
                <span>Berikutnya</span>
                <ChevronRight class="w-4 h-4" />
              </button>
            </div>
          </div>

          <!-- Loading -->
          <div v-if="isLoadingEssayDetail" class="py-16 text-center">
            <div class="inline-block animate-spin w-8 h-8 border-3 border-brand-primary border-t-transparent rounded-full mb-3"></div>
            <p class="text-xs font-bold text-brand-dark">Memuat lembar pengerjaan esai...</p>
          </div>

          <!-- Kosong -->
          <div v-else-if="!activeStudentEssay?.questions?.length" class="py-12 text-center text-brand-muted space-y-1">
            <p class="text-sm font-bold text-brand-dark">Tidak Ditemukan Butir Soal Esai</p>
            <p class="text-xs text-brand-muted">Jadwal ujian ini tidak memiliki butir esai pada bank soal.</p>
          </div>

          <!-- Lembar Koreksi Esai Siswa -->
          <div v-else class="space-y-5">
            <!-- Banner Mode Baca jika Rekapitulasi Nilai Telah Disahkan -->
            <div
              v-if="isScheduleRecapitulated"
              class="p-4 rounded-xl bg-slate-50 border border-slate-300 text-slate-800 text-xs flex items-start gap-3 shadow-2xs"
            >
              <Lock class="w-5 h-5 text-slate-600 shrink-0 mt-0.5" />
              <div class="space-y-0.5 leading-relaxed">
                <strong class="font-bold text-sm text-slate-900">Rekapitulasi Nilai Telah Disahkan (Mode Baca Saja)</strong>
                <p class="text-xs text-slate-700">
                  Nilai ujian pada jadwal ini telah resmi disahkan dan dikunci. Lembar jawaban siswa ditampilkan hanya untuk arsip dan verifikasi (read-only), skor tidak dapat diubah kembali demi menjaga integritas nilai.
                </p>
              </div>
            </div>

            <!-- Peringatan jika Bobot Esai pada Jadwal = 0% -->
            <div
              v-else-if="(Number(activeStudentEssay?.essay_weight) || 0) === 0"
              class="p-4 rounded-xl bg-amber-50 border border-amber-300 text-amber-950 text-xs flex items-start gap-3 shadow-2xs"
            >
              <AlertCircle class="w-5 h-5 text-amber-600 shrink-0 mt-0.5" />
              <div class="space-y-0.5 leading-relaxed">
                <strong class="font-bold text-sm text-amber-900">Perhatian: Bobot Esai Jadwal Ini 0%</strong>
                <p class="text-xs text-amber-800/90">
                  Nilai koreksi esai tidak akan menambah Nilai Akhir siswa karena pembobotan esai pada jadwal ujian ini diatur 0%.
                </p>
              </div>
            </div>

            <!-- Kartu Ringkasan Nilai Siswa (Live Calculation Card) -->
            <div class="grid grid-cols-2 sm:grid-cols-4 gap-3 bg-brand-cream/30 p-3.5 rounded-xl border border-brand-border">
              <div class="p-3 rounded-lg bg-blue-50/70 border border-blue-200">
                <span class="text-[11px] font-semibold text-blue-800 block">Nilai PG</span>
                <div class="flex items-baseline gap-1 mt-1">
                  <span class="text-xl font-black text-blue-950 font-mono">{{ (activeStudentEssay?.mc_score || 0).toFixed(1) }}</span>
                  <span class="text-[11px] text-blue-700">({{ activeStudentEssay?.mc_weight || 0 }}%)</span>
                </div>
              </div>

              <div class="p-3 rounded-lg bg-purple-50/70 border border-purple-200">
                <span class="text-[11px] font-semibold text-purple-800 block">Rata-Rata Esai</span>
                <div class="flex items-baseline gap-1 mt-1">
                  <span class="text-xl font-black text-purple-950 font-mono">{{ liveAverageEssayScore.toFixed(1) }}</span>
                  <span class="text-[11px] text-purple-700">({{ activeStudentEssay?.essay_weight || 0 }}%)</span>
                </div>
              </div>

              <div class="p-3 rounded-lg bg-emerald-50/70 border border-emerald-200">
                <span class="text-[11px] font-semibold text-emerald-800 block">Nilai Akhir (Live)</span>
                <div class="flex items-baseline gap-1 mt-1">
                  <span class="text-xl font-black text-emerald-950 font-mono">{{ liveCalculatedFinalScore.toFixed(1) }}</span>
                  <span class="text-[11px] text-emerald-700">/ 100</span>
                </div>
              </div>

              <div class="p-3 rounded-lg bg-white border border-brand-border">
                <span class="text-[11px] font-semibold text-brand-muted block">Status KKM ({{ currentSchedule?.passing_grade || 75 }})</span>
                <div class="mt-1">
                  <span
                    class="px-2.5 py-0.5 rounded text-xs font-bold uppercase"
                    :class="liveCalculatedFinalScore >= (currentSchedule?.passing_grade || 75)
                      ? 'bg-emerald-100 text-emerald-800 border border-emerald-300'
                      : 'bg-rose-100 text-rose-800 border border-rose-300'"
                  >
                    {{ liveCalculatedFinalScore >= (currentSchedule?.passing_grade || 75) ? 'Tuntas' : 'Belum Tuntas' }}
                  </span>
                </div>
              </div>
            </div>

            <!-- Daftar Soal Esai -->
            <div
              v-for="(q, qIdx) in (activeStudentEssay?.questions || [])"
              :key="q.question_id"
              class="border-2 border-brand-border/80 rounded-2xl p-5 sm:p-6 space-y-4 bg-white shadow-2xs"
            >
              <!-- Nomor & Soal -->
              <div>
                <div class="flex items-center justify-between pb-2 border-b border-brand-border/60">
                  <span class="text-xs font-bold text-brand-primary uppercase tracking-wider">
                    Butir Soal Esai #{{ qIdx + 1 }}
                  </span>
                  <span class="font-mono font-bold text-xs text-brand-dark bg-brand-cream px-2 py-0.5 rounded border border-brand-border">
                    Skor: {{ essayScoresDraft[qIdx]?.score ?? 0 }} / 100
                  </span>
                </div>
                <div
                  class="font-medium text-brand-dark mt-2.5 leading-relaxed"
                  :class="questionPromptFontClass"
                  dir="auto"
                  v-html="renderMathAndText(q.prompt)"
                ></div>

                <!-- Media Stimulus Soal jika ada -->
                <div v-if="q.media_url" class="mt-3 p-3 rounded-xl bg-brand-cream/30 border border-brand-border">
                  <audio
                    v-if="q.media_type === 'audio' || isAudioUrl(q.media_url)"
                    :src="resolveMediaUrl(q.media_url)"
                    controls
                    class="w-full max-w-md h-10"
                  ></audio>
                  <img
                    v-else
                    :src="resolveMediaUrl(q.media_url)"
                    alt="Media Soal"
                    class="max-h-64 rounded-lg border border-brand-border object-contain bg-white p-2 shadow-2xs"
                  />
                </div>
              </div>

              <!-- Rubrik Acuan Guru -->
              <div v-if="q.explanation" class="bg-blue-50/80 border-2 border-blue-200/80 rounded-xl p-4 text-xs sm:text-sm">
                <div class="flex items-center gap-1.5 font-bold text-blue-900 mb-1">
                  <HelpCircle class="w-4 h-4 text-blue-700" />
                  <span>Kunci Jawaban / Rubrik Acuan Guru:</span>
                </div>
                <div
                  class="text-blue-950 leading-relaxed"
                  :class="guideKeyFontClass"
                  dir="auto"
                  v-html="renderMathAndText(q.explanation)"
                ></div>
              </div>

              <!-- Jawaban Tertulis Siswa -->
              <div class="space-y-1.5">
                <div class="flex items-center justify-between">
                  <span class="text-xs font-bold uppercase tracking-wider text-brand-muted">
                    Jawaban Tertulis Siswa:
                  </span>
                  <span v-if="!q.student_answer" class="text-xs font-semibold text-rose-700 italic">
                    (Siswa tidak menjawab butir ini)
                  </span>
                </div>
                <div
                  class="p-4 sm:p-5 rounded-xl border-2 leading-relaxed"
                  :class="[
                    studentAnswerFontClass,
                    q.student_answer
                      ? 'bg-brand-cream/25 border-brand-border text-brand-dark'
                      : 'bg-rose-50/40 border-rose-200 text-rose-800 italic'
                  ]"
                  dir="auto"
                  v-html="q.student_answer ? renderMathAndText(q.student_answer) : 'Siswa tidak mengisi jawaban pada butir ini.'"
                ></div>
              </div>

              <!-- Input Skor & Tombol Cepat -->
              <div class="pt-3 border-t border-brand-border flex flex-col sm:flex-row sm:items-center justify-between gap-3">
                <!-- Pilihan Skor Cepat -->
                <div v-if="!isScheduleRecapitulated" class="flex flex-wrap items-center gap-2">
                  <span class="text-xs font-bold text-brand-muted">Skor Cepat:</span>
                  <div class="flex items-center gap-1.5">
                    <button
                      v-for="quick in [0, 25, 50, 75, 100]"
                      :key="quick"
                      type="button"
                      @click="setQuickScore(qIdx, quick)"
                      class="px-3 py-1.5 rounded-lg text-xs font-bold border transition-all cursor-pointer shadow-2xs"
                      :class="essayScoresDraft[qIdx]?.score === quick
                        ? 'bg-brand-primary text-white border-brand-primary ring-2 ring-brand-primary/30'
                        : 'bg-white border-brand-border text-brand-dark hover:bg-brand-cream'"
                    >
                      {{ quick }}
                    </button>
                  </div>
                </div>
                <div v-else class="text-xs text-brand-muted italic flex items-center gap-1.5">
                  <Lock class="w-3.5 h-3.5" />
                  <span>Skor butir telah dikunci permanen</span>
                </div>

                <!-- Input Skor Manual -->
                <div class="flex items-center gap-2.5">
                  <span class="text-xs font-bold text-brand-dark">Nilai Butir:</span>
                  <input
                    v-if="essayScoresDraft[qIdx]"
                    v-model.number="essayScoresDraft[qIdx].score"
                    type="number"
                    min="0"
                    max="100"
                    :disabled="isScheduleRecapitulated"
                    class="w-20 px-3 py-1.5 rounded-lg border-2 border-brand-border text-center font-mono font-bold text-sm text-brand-dark focus:ring-2 focus:ring-brand-primary focus:outline-none"
                    :class="isScheduleRecapitulated ? 'bg-brand-cream/60 cursor-not-allowed opacity-90' : 'bg-white'"
                  />
                </div>
              </div>

              <!-- Feedback / Catatan Butir -->
              <div v-if="essayScoresDraft[qIdx]">
                <input
                  v-model="essayScoresDraft[qIdx].feedback"
                  type="text"
                  :disabled="isScheduleRecapitulated"
                  :placeholder="isScheduleRecapitulated ? 'Tidak ada catatan koreksi butir' : 'Catatan atau masukan guru untuk butir ini (opsional)...'"
                  class="w-full px-3 py-2 rounded-lg border border-brand-border text-xs text-brand-dark placeholder:text-brand-muted/70 focus:ring-2 focus:ring-brand-primary focus:outline-none bg-white"
                  :class="isScheduleRecapitulated ? 'bg-brand-cream/60 cursor-not-allowed opacity-90' : ''"
                />
              </div>
            </div>

            <!-- Catatan Umum -->
            <div class="border-2 border-brand-border/80 rounded-2xl p-4 bg-white space-y-2">
              <label class="block text-xs font-bold text-brand-dark uppercase tracking-wider">
                Catatan Evaluasi Guru Keseluruhan:
              </label>
              <textarea
                v-model="correctionNotesDraft"
                rows="2"
                :disabled="isScheduleRecapitulated"
                :placeholder="isScheduleRecapitulated ? 'Tidak ada catatan keseluruhan' : 'Tuliskan catatan apresiasi atau evaluasi umum untuk lembar siswa ini...'"
                class="w-full p-2.5 rounded-lg border border-brand-border text-xs text-brand-dark placeholder:text-brand-muted/70 focus:ring-2 focus:ring-brand-primary focus:outline-none bg-white"
                :class="isScheduleRecapitulated ? 'bg-brand-cream/60 cursor-not-allowed opacity-90' : ''"
              ></textarea>
            </div>
          </div>
        </div>

        <!-- Footer Modal -->
        <template #footer>
          <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 w-full">
            <div class="flex items-center gap-2.5 text-xs text-brand-dark flex-wrap">
              <span>Rata-Rata Esai: <strong class="font-mono text-brand-primary text-sm">{{ liveAverageEssayScore.toFixed(1) }}</strong></span>
              <span class="text-brand-muted">•</span>
              <span class="text-brand-muted">
                Bobot: <strong class="font-mono text-brand-dark">{{ activeStudentEssay?.mc_weight || 0 }}% PG / {{ activeStudentEssay?.essay_weight || 0 }}% Esai</strong>
              </span>
              <span class="text-brand-muted">•</span>
              <span>Nilai Akhir: <strong class="font-mono text-emerald-800 text-sm">{{ liveCalculatedFinalScore.toFixed(1) }}</strong></span>
            </div>

            <!-- Jika Rekap Telah Disahkan: Tombol Tutup & Navigasi Antar Siswa -->
            <div v-if="isScheduleRecapitulated" class="flex items-center gap-2">
              <button
                type="button"
                @click="closeGradingModal"
                class="px-5 py-2 rounded-lg bg-brand-primary text-white text-xs font-bold hover:bg-brand-primaryDark transition-colors cursor-pointer shadow-xs"
              >
                Tutup
              </button>
            </div>

            <!-- Jika Rekap Belum Disahkan: Tombol Simpan Nilai Aktif -->
            <div v-else class="flex items-center gap-2.5">
              <button
                type="button"
                @click="closeGradingModal"
                class="px-4 py-2 rounded-lg border border-brand-border bg-white text-xs font-semibold text-brand-dark hover:bg-brand-cream transition-colors cursor-pointer"
              >
                Batal
              </button>

              <button
                type="button"
                @click="saveEssayGrade('stay')"
                :disabled="isSavingGrade"
                class="px-4 py-2 rounded-lg bg-brand-primary text-white text-xs font-bold hover:bg-brand-primaryDark transition-colors cursor-pointer shadow-xs disabled:opacity-50"
              >
                {{ isSavingGrade ? 'Menyimpan...' : 'Simpan Nilai' }}
              </button>

              <button
                v-if="hasNextStudent"
                type="button"
                @click="saveEssayGrade('next')"
                :disabled="isSavingGrade"
                class="inline-flex items-center gap-1.5 px-4 py-2 rounded-lg bg-emerald-700 text-white text-xs font-bold hover:bg-emerald-800 transition-colors cursor-pointer shadow-xs disabled:opacity-50"
                title="Simpan nilai dan lanjutkan ke siswa berikutnya"
              >
                <span>Simpan & Siswa Berikutnya</span>
                <ChevronRight class="w-4 h-4" />
              </button>
            </div>
          </div>
        </template>
      </BaseModal>

      <!-- ============================================================= -->
      <!-- 4b. LEMBAR JAWABAN PILIHAN GANDA (READ-ONLY)                   -->
      <!-- ============================================================= -->
      <BaseModal
        :isOpen="isMCDetailOpen"
        :title="'Lembar Jawaban PG: ' + (activeMCStudent?.student_name || 'Siswa')"
        :subtitle="(activeMCStudent?.subject_name || currentSchedule?.subject_name || '') +
          ' - ' + (activeMCStudent?.class_name || selectedClassName || '-') +
          (activeMCStudent?.seat_number ? ` • Meja #${activeMCStudent.seat_number}` : '')"
        maxWidth="max-w-5xl"
        @close="closeMCAnswerModal"
      >
        <div class="space-y-4">
          <div class="p-3 rounded-xl bg-blue-50/70 border border-blue-200 text-xs text-blue-900 flex items-start gap-2.5">
            <Eye class="w-4 h-4 shrink-0 mt-0.5 text-blue-700" />
            <p>
              Penilaian pilihan ganda dilakukan otomatis saat siswa mengumpulkan ujian.
              Daftar butir diurutkan sesuai urutan bank soal untuk memudahkan pemeriksaan cuplikan soal, jawaban siswa, dan kunci jawaban.
            </p>
          </div>

          <div v-if="isLoadingMCDetail" class="py-14 text-center">
            <div class="inline-block animate-spin w-7 h-7 border-3 border-brand-primary border-t-transparent rounded-full mb-3"></div>
            <p class="text-xs font-bold text-brand-dark">Memuat lembar jawaban PG...</p>
          </div>

          <div v-else-if="!mcAnswers.length" class="py-12 text-center text-brand-muted space-y-1">
            <p class="text-sm font-bold text-brand-dark">Tidak Ada Butir Pilihan Ganda</p>
            <p class="text-xs text-brand-muted">Jadwal ini tidak memiliki soal pilihan ganda pada bank soal yang digunakan.</p>
          </div>

          <div v-else class="space-y-4">
            <div class="grid grid-cols-2 sm:grid-cols-4 gap-2.5">
              <div class="p-3 rounded-lg bg-white border border-brand-border">
                <span class="text-[11px] font-semibold text-brand-muted block">Total Butir</span>
                <span class="text-lg font-black text-brand-dark font-mono">{{ mcAnswerStats.total }}</span>
              </div>
              <div class="p-3 rounded-lg bg-emerald-50 border border-emerald-200">
                <span class="text-[11px] font-semibold text-emerald-800 block">Benar</span>
                <span class="text-lg font-black text-emerald-900 font-mono">{{ mcAnswerStats.correct }}</span>
              </div>
              <div class="p-3 rounded-lg bg-rose-50 border border-rose-200">
                <span class="text-[11px] font-semibold text-rose-800 block">Salah</span>
                <span class="text-lg font-black text-rose-900 font-mono">{{ mcAnswerStats.incorrect }}</span>
              </div>
              <div class="p-3 rounded-lg bg-amber-50 border border-amber-200">
                <span class="text-[11px] font-semibold text-amber-800 block">Belum Dijawab</span>
                <span class="text-lg font-black text-amber-900 font-mono">{{ mcAnswerStats.unanswered }}</span>
              </div>
            </div>

            <div class="overflow-x-auto rounded-xl border border-brand-border">
              <table class="w-full text-left text-xs border-collapse">
                <thead class="bg-brand-cream/70 text-brand-muted text-[11px] font-bold">
                  <tr>
                    <th class="p-2.5 w-14 text-center">No</th>
                    <th class="p-2.5 min-w-[240px]">Soal</th>
                    <th class="p-2.5 w-28 text-center">Jawaban Siswa</th>
                    <th class="p-2.5 w-28 text-center">Kunci Benar</th>
                    <th class="p-2.5 w-32 text-center">Status</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-brand-border">
                  <tr
                    v-for="q in mcAnswers"
                    :key="q.question_id"
                    class="hover:bg-brand-cream/30 transition-colors"
                  >
                    <td class="p-2.5 text-center font-mono font-bold text-brand-dark align-top">{{ q.number }}</td>
                    <td class="p-2.5 text-brand-dark align-top">
                      <div
                        v-if="formatMCQuestionSnippet(q.prompt)"
                        class="line-clamp-3 leading-relaxed text-xs text-brand-dark"
                        dir="auto"
                        v-html="renderMathAndText(formatMCQuestionSnippet(q.prompt))"
                      ></div>
                      <span v-else class="text-brand-muted italic">-</span>
                    </td>
                    <td class="p-2.5 text-center font-mono font-bold text-brand-dark align-top">
                      {{ q.selected_key || '-' }}
                    </td>
                    <td class="p-2.5 text-center font-mono font-bold text-brand-dark align-top">
                      {{ q.correct_key || '-' }}
                    </td>
                    <td class="p-2.5 text-center align-top">
                      <span
                        v-if="!q.selected_key"
                        class="inline-flex items-center gap-1 px-2 py-0.5 rounded text-[11px] font-semibold bg-amber-50 text-amber-800 border border-amber-200"
                      >
                        Belum Dijawab
                      </span>
                      <span
                        v-else-if="q.is_correct"
                        class="inline-flex items-center gap-1 px-2 py-0.5 rounded text-[11px] font-semibold bg-emerald-50 text-emerald-800 border border-emerald-200"
                      >
                        <CheckCircle2 class="w-3 h-3" /> Benar
                      </span>
                      <span
                        v-else
                        class="inline-flex items-center gap-1 px-2 py-0.5 rounded text-[11px] font-semibold bg-rose-50 text-rose-800 border border-rose-200"
                      >
                        <AlertCircle class="w-3 h-3" /> Salah
                      </span>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>

        <template #footer>
          <div class="flex justify-end w-full">
            <button
              type="button"
              @click="closeMCAnswerModal"
              class="px-5 py-2 rounded-lg bg-brand-primary text-white text-xs font-bold hover:bg-brand-primaryDark transition-colors cursor-pointer shadow-xs"
            >
              Tutup
            </button>
          </div>
        </template>
      </BaseModal>

      <!-- ============================================================= -->
      <!-- 5. MODAL CETAK LEGER NILAI RESMI CBT DENGAN KOP SURAT SEKOLAH -->
      <!-- ============================================================= -->
      <BaseModal
        :isOpen="showPrintLegerModal"
        title="Dokumen Leger Rekapitulasi Nilai Resmi"
        subtitle="Cetak atau simpan dokumen penilaian resmi CBT lengkap dengan Kop Surat Sekolah"
        maxWidth="max-w-5xl"
        @close="showPrintLegerModal = false"
      >
        <div class="space-y-6 text-stone-900 font-sans print:p-0">
          
          <!-- Area Lembar Cetak Dokumen Resmi -->
          <div id="printable-leger-document" class="bg-white p-6 sm:p-8 rounded-xl border border-brand-border shadow-xs space-y-6">
            <!-- Kop Surat Resmi Sekolah -->
            <OfficialKopSurat :profile="schoolProfile" size="md" />

            <!-- Judul Dokumen & Identitas Ujian -->
            <div class="text-center space-y-1 pb-2 border-b-2 border-stone-800">
              <h2 class="text-base sm:text-lg font-black uppercase tracking-wider text-stone-900">
                LEGER NILAI HASIL ASESMEN BERBASIS KOMPUTER (CBT)
              </h2>
              <div class="flex flex-wrap items-center justify-center gap-x-4 gap-y-1 text-xs text-stone-700 font-medium">
                <span>Kegiatan: <strong class="text-stone-900">{{ currentSchedule?.event_title || '-' }}</strong></span>
                <span>&bull;</span>
                <span>Mata Pelajaran: <strong class="text-stone-900">{{ currentSchedule?.subject_name || '-' }}</strong></span>
                <span>&bull;</span>
                <span>Kelas: <strong class="text-stone-900">{{ selectedClassName }}</strong></span>
                <span>&bull;</span>
                <span>Tanggal Ujian: <strong class="text-stone-900">{{ currentSchedule?.exam_date || '-' }}</strong></span>
              </div>
            </div>

            <!-- Tabel Leger Lengkap Seluruh Siswa -->
            <div class="overflow-x-auto">
              <table class="w-full text-xs text-left border-collapse border border-stone-400">
                <thead>
                  <tr class="bg-stone-100 text-stone-900 font-bold border-b border-stone-400 text-center">
                    <th class="p-2 border-r border-stone-400 w-10">No</th>
                    <th class="p-2 border-r border-stone-400 w-28">NISN / No. Induk</th>
                    <th class="p-2 border-r border-stone-400 text-left">Nama Lengkap Siswa</th>
                    <th class="p-2 border-r border-stone-400 w-20">Nilai PG ({{ mcWeightLabel }}%)</th>
                    <th v-if="hasEssayQuestions" class="p-2 border-r border-stone-400 w-20">Nilai Esai ({{ essayWeightLabel }}%)</th>
                    <th class="p-2 border-r border-stone-400 w-24">Nilai Akhir</th>
                    <th class="p-2 border-r border-stone-400 w-24">Keterangan</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-stone-300">
                  <tr
                    v-for="(s, idx) in filteredStudents"
                    :key="s.student_id"
                    class="even:bg-stone-50/50"
                  >
                    <td class="p-2 text-center border-r border-stone-300 font-mono">{{ idx + 1 }}</td>
                    <td class="p-2 text-center border-r border-stone-300 font-mono">{{ s.student_number || '-' }}</td>
                    <td class="p-2 font-medium text-stone-900 border-r border-stone-300">{{ s.student_name }}</td>
                    <td class="p-2 text-center font-mono border-r border-stone-300">
                      {{ s.mc_score !== null && s.mc_score !== undefined ? s.mc_score.toFixed(1) : '-' }}
                    </td>
                    <td v-if="hasEssayQuestions" class="p-2 text-center font-mono border-r border-stone-300">
                      {{ s.essay_score !== null && s.essay_score !== undefined ? s.essay_score.toFixed(1) : '-' }}
                    </td>
                    <td class="p-2 text-center font-mono font-bold text-stone-950 border-r border-stone-300">
                      {{ s.final_score !== null && s.final_score !== undefined ? s.final_score.toFixed(1) : '-' }}
                    </td>
                    <td class="p-2 text-center font-bold text-[11px] border-r border-stone-300">
                      <span :class="s.is_passed ? 'text-emerald-800' : 'text-rose-800'">
                        {{ s.is_passed ? 'TUNTAS' : 'BELUM TUNTAS' }}
                      </span>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>

            <!-- Ringkasan Statistik Asesmen & Standar KKM -->
            <div class="grid grid-cols-2 sm:grid-cols-4 gap-3 text-xs p-3.5 rounded-lg bg-stone-50 border border-stone-300">
              <div>
                <span class="text-stone-500 block">Total Siswa:</span>
                <strong class="text-stone-900 text-sm font-mono">{{ summaryStats.total_students }} Peserta</strong>
              </div>
              <div>
                <span class="text-stone-500 block">Rata-Rata Nilai:</span>
                <strong class="text-stone-900 text-sm font-mono">{{ summaryStats.average_score.toFixed(1) }}</strong>
              </div>
              <div>
                <span class="text-stone-500 block">Nilai Tertinggi / Terendah:</span>
                <strong class="text-stone-900 text-sm font-mono">{{ summaryStats.highest_score.toFixed(1) }} / {{ summaryStats.lowest_score.toFixed(1) }}</strong>
              </div>
              <div>
                <span class="text-stone-500 block">Tuntas / Belum Tuntas:</span>
                <strong class="text-emerald-800 text-sm font-mono">{{ summaryStats.passed_count }}</strong> / 
                <strong class="text-rose-800 text-sm font-mono">{{ summaryStats.failed_count }} Siswa</strong>
              </div>
            </div>

            <!-- Kolom Tanda Tangan Resmi Dokumen -->
            <div class="pt-8 grid grid-cols-2 gap-8 text-xs text-center text-stone-800">
              <div class="space-y-16">
                <div>
                  <p>Mengetahui,</p>
                  <p class="font-bold">Kepala Sekolah / Panitia CBT</p>
                </div>
                <div>
                  <p class="font-bold underline text-stone-950">( .................................................... )</p>
                  <p class="text-[11px] text-stone-500">NIP. ....................................................</p>
                </div>
              </div>

              <div class="space-y-16">
                <div>
                  <p>{{ schoolProfile?.city || 'Tempat' }}, {{ formatRecapDate(gradingData?.grades_recapitulated_at || new Date()) }}</p>
                  <p class="font-bold">Guru Pengampu Mata Pelajaran</p>
                </div>
                <div>
                  <p class="font-bold underline text-stone-950">{{ currentScheduleRecapOfficer }}</p>
                  <p class="text-[11px] text-stone-500">Guru / Tim Penguji CBT</p>
                </div>
              </div>
            </div>

          </div>
        </div>

        <template #footer>
          <div class="flex items-center justify-between w-full">
            <span class="text-xs text-brand-muted">
              Pastikan printer Anda telah terhubung atau pilih <strong>Save as PDF</strong> pada dialog cetak.
            </span>
            <div class="flex items-center gap-2">
              <button
                type="button"
                @click="showPrintLegerModal = false"
                class="px-4 py-2 rounded-lg border border-brand-border bg-white text-xs font-semibold text-brand-dark hover:bg-brand-cream cursor-pointer"
              >
                Tutup
              </button>
              <button
                type="button"
                @click="executePrintLeger"
                class="inline-flex items-center gap-1.5 px-4 py-2 rounded-lg bg-emerald-700 text-white text-xs font-bold hover:bg-emerald-800 transition-colors cursor-pointer shadow-xs"
              >
                <Printer class="w-4 h-4" />
                <span>Cetak / Print Dokumen</span>
              </button>
            </div>
          </div>
        </template>
      </BaseModal>

      <!-- ============================================================= -->
      <!-- 6. MODAL KONFIRMASI SAHKAN REKAP NILAI (BASEMODAL)            -->
      <!-- ============================================================= -->
      <BaseModal
        :isOpen="isRecapModalOpen"
        title="Sahkan Rekapitulasi Nilai Ujian"
        :subtitle="(currentSchedule?.subject_name || 'Ujian') + ' • Kelas ' + selectedClassName"
        maxWidth="max-w-lg"
        @close="closeRecapModal"
      >
        <div class="space-y-4 text-xs">
          <!-- Ringkasan Statistik Penilaian -->
          <div class="grid grid-cols-2 gap-2.5 p-3.5 rounded-lg bg-brand-cream/50 border border-brand-border">
            <div>
              <span class="text-[11px] text-brand-muted block">Total Peserta:</span>
              <span class="font-bold text-sm text-brand-dark">{{ summaryStats.total_students }} Siswa</span>
            </div>
            <div>
              <span class="text-[11px] text-brand-muted block">Sudah Mengumpulkan:</span>
              <span class="font-bold text-sm text-emerald-700">{{ summaryStats.submitted_count }} Siswa</span>
            </div>
            <div>
              <span class="text-[11px] text-brand-muted block">Belum Dinilai (Esai):</span>
              <span
                class="font-bold text-sm"
                :class="summaryStats.needs_grading_count > 0 ? 'text-amber-700' : 'text-emerald-700'"
              >
                {{ summaryStats.needs_grading_count }} Butir
              </span>
            </div>
            <div>
              <span class="text-[11px] text-brand-muted block">Rata-Rata Nilai Akhir:</span>
              <span class="font-bold text-sm text-brand-primary">{{ summaryStats.average_score.toFixed(1) }}</span>
            </div>
          </div>

          <!-- Status Peringatan jika Esai Masih Ada yang Belum Dinilai -->
          <div
            v-if="summaryStats.needs_grading_count > 0"
            class="p-3.5 rounded-lg bg-amber-50 border border-amber-200 text-amber-900 space-y-1"
          >
            <div class="flex items-center gap-1.5 font-bold text-amber-800">
              <AlertCircle class="w-4 h-4 shrink-0" />
              <span>Koreksi Esai Belum Selesai</span>
            </div>
            <p class="text-[11px] leading-relaxed text-amber-800/90">
              Masih terdapat <strong>{{ summaryStats.needs_grading_count }}</strong> butir jawaban esai siswa yang belum diperiksa. Harap selesaikan seluruh penilaian esai terlebih dahulu sebelum mengesahkan rekapitulasi nilai.
            </p>
          </div>

          <!-- Penjelasan Alur Resmi Pengesahan -->
          <div v-else class="p-3.5 rounded-lg bg-emerald-50 border border-emerald-200 text-emerald-950 space-y-1">
            <div class="flex items-center gap-1.5 font-bold text-emerald-800">
              <CheckCircle2 class="w-4 h-4 shrink-0" />
              <span>Seluruh Penilaian Siap Disahkan</span>
            </div>
            <p class="text-[11px] leading-relaxed text-emerald-800/90">
              Dengan mengesahkan rekapitulasi nilai ini, hasil pengerjaan siswa resmi dikunci sebagai dokumen penilaian kegiatan ujian dan jadwal ujian ini dapat dikelola atau diarsipkan.
            </p>
          </div>
        </div>

        <template #footer>
          <button
            type="button"
            @click="closeRecapModal"
            :disabled="isRecapping"
            class="px-3.5 py-1.5 rounded-md border border-brand-border bg-white text-xs font-semibold text-brand-dark hover:bg-brand-cream transition-colors cursor-pointer"
          >
            Batal
          </button>
          <button
            type="button"
            @click="executeRecapGrades"
            :disabled="isRecapping || summaryStats.needs_grading_count > 0 || summaryStats.submitted_count === 0"
            class="inline-flex items-center gap-1.5 px-4 py-1.5 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark transition-colors cursor-pointer shadow-xs disabled:opacity-50 disabled:cursor-not-allowed"
          >
            <CheckCheck class="w-3.5 h-3.5" />
            <span>{{ isRecapping ? 'Mengesahkan...' : 'Ya, Sahkan Rekap Nilai' }}</span>
          </button>
        </template>
      </BaseModal>

    </div>
  </component>
</template>

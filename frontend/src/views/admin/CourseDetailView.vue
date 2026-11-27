<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AdminLayout from '@/layouts/AdminLayout.vue'
import TeacherLayout from '@/layouts/TeacherLayout.vue'
import { coursesApi } from '@/api/courses'
import { useAuthStore } from '@/stores/auth'
import { useToastStore } from '@/stores/toast'
import { useConfirmStore } from '@/stores/confirm'
import BaseModal from '@/components/common/BaseModal.vue'
import {
  ArrowLeft,
  Plus,
  Edit3,
  Trash2,
  Layers,
  FileText,
  Video,
  FileCode,
  Link as LinkIcon,
  Users,
  RefreshCw,
  BookOpen,
  CheckCircle2,
  X,
  GraduationCap,
  ClipboardList,
  CheckSquare,
  Clock,
  Calendar,
  Award,
  HelpCircle,
  Check,
  FileQuestion,
  Languages
} from 'lucide-vue-next'
import { assessmentApi } from '@/api/assessment'
import { renderCourseContent, renderMathAndText } from '@/utils/mathRenderer'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const toastStore = useToastStore()
const confirmStore = useConfirmStore()

const isTeacherPortal = computed(() => {
  return route.path.startsWith('/teacher') || (authStore.isTeacher && !authStore.isSuperAdmin)
})

const activeLayout = computed(() => {
  return isTeacherPortal.value ? TeacherLayout : AdminLayout
})

const coursesBasePath = computed(() => {
  return isTeacherPortal.value ? '/teacher/courses' : '/admin/courses'
})

const courseId = route.params.id

const isLoading = ref(false)
const courseDetail = ref(null)

// Saran Cepat Bab Bahasa Arab / Islami
const arabicChapterSuggestions = [
  { text: 'الدَّرْسُ الأَوَّلُ: التَّعَارُفُ', tip: 'Pelajaran 1: Perkenalan' },
  { text: 'الدَّرْسُ الثَّانِي: الْمَرَافِقُ الْمَدْرَسِيَّةُ', tip: 'Pelajaran 2: Fasilitas Sekolah' },
  { text: 'الدَّرْسُ الثَّالِثُ: الأَدَوَاتُ الْمَدْرَسِيَّةُ', tip: 'Pelajaran 3: Peralatan Sekolah' },
  { text: 'الدَّرْسُ الرَّابِعُ: العُنْوَانُ', tip: 'Pelajaran 4: Alamat' },
  { text: 'الدَّرْسُ الخَامِسُ: البَيْتُ', tip: 'Pelajaran 5: Rumah' },
  { text: 'الدَّرْسُ السَّادِسُ: اليَوْمِيَّاتُ', tip: 'Pelajaran 6: Kegiatan Sehari-hari' }
]

// State Modal Bab
const showSectionModal = ref(false)
const sectionModalMode = ref('create') // 'create' | 'edit'
const sectionForm = ref({
  id: '',
  title: '',
  order_index: 1
})
const isSavingSection = ref(false)

// Load Course Details
const fetchCourseDetail = async () => {
  isLoading.value = true
  try {
    const res = await coursesApi.getCourse(courseId)
    courseDetail.value = res.data?.data || null
  } catch (err) {
    console.error('Gagal memuat detail kursus:', err)
    toastStore.error('Gagal Memuat', 'Data kursus tidak ditemukan atau terjadi kesalahan server.')
    router.push(coursesBasePath.value)
  } finally {
    isLoading.value = false
  }
}

onMounted(() => {
  fetchCourseDetail()
})

// Sinkronisasi Peserta Rombel
const handleSyncEnrollments = async () => {
  try {
    await coursesApi.syncEnrollments(courseId)
    toastStore.success('Sinkronisasi Sukses', 'Daftar peserta rombel berhasil disinkronkan ke kursus.')
    await fetchCourseDetail()
  } catch (err) {
    toastStore.error('Gagal Sinkronisasi', err.response?.data?.message || err.message)
  }
}

// Buka Modal Tambah Bab
const openAddSectionModal = () => {
  sectionModalMode.value = 'create'
  const nextOrder = (courseDetail.value?.sections?.length || 0) + 1
  sectionForm.value = {
    id: '',
    title: '',
    order_index: nextOrder
  }
  showSectionModal.value = true
}

// Buka Modal Edit Bab
const openEditSectionModal = (sec) => {
  sectionModalMode.value = 'edit'
  sectionForm.value = {
    id: sec.id,
    title: sec.title,
    order_index: sec.order_index
  }
  showSectionModal.value = true
}

// Simpan Bab (Create / Update)
const handleSaveSection = async () => {
  if (!sectionForm.value.title.trim()) {
    toastStore.error('Validasi Gagal', 'Judul bab atau modul silabus wajib diisi.')
    return
  }

  isSavingSection.value = true
  try {
    if (sectionModalMode.value === 'create') {
      await coursesApi.createSection(courseId, {
        title: sectionForm.value.title.trim(),
        order_index: Number(sectionForm.value.order_index) || 1
      })
      toastStore.success('Bab Ditambahkan', `Bab "${sectionForm.value.title}" berhasil dibuat.`)
    } else {
      await coursesApi.updateSection(sectionForm.value.id, {
        title: sectionForm.value.title.trim(),
        order_index: Number(sectionForm.value.order_index) || 1
      })
      toastStore.success('Bab Diperbarui', `Bab "${sectionForm.value.title}" berhasil diperbarui.`)
    }

    showSectionModal.value = false
    await fetchCourseDetail()
  } catch (err) {
    toastStore.error('Gagal Menyimpan', err.response?.data?.message || err.message)
  } finally {
    isSavingSection.value = false
  }
}

// Konfirmasi & Hapus Bab
const openDeleteSectionModal = async (sec) => {
  const confirmed = await confirmStore.ask({
    title: 'Hapus Bab Silabus',
    message: `Bab "${sec.title}" beserta seluruh materi di dalamnya akan dihapus permanen. Tindakan ini tidak dapat dibatalkan.`,
    confirmText: 'Hapus Bab',
    confirmVariant: 'danger'
  })
  if (!confirmed) return

  try {
    await coursesApi.deleteSection(sec.id)
    toastStore.success('Bab Dihapus', `Bab "${sec.title}" berhasil dihapus.`)
    await fetchCourseDetail()
  } catch (err) {
    toastStore.error('Gagal Menghapus', err.response?.data?.message || err.message)
  }
}

// Konfirmasi & Hapus Materi
const openDeleteLessonModal = async (lesson) => {
  const confirmed = await confirmStore.ask({
    title: 'Hapus Materi Pembelajaran',
    message: `Materi "${lesson.title}" akan dihapus permanen dari kurikulum. Tindakan ini tidak dapat dibatalkan.`,
    confirmText: 'Hapus Materi',
    confirmVariant: 'danger'
  })
  if (!confirmed) return

  try {
    await coursesApi.deleteLesson(lesson.id)
    toastStore.success('Materi Dihapus', `Materi "${lesson.title}" berhasil dihapus.`)
    await fetchCourseDetail()
  } catch (err) {
    toastStore.error('Gagal Menghapus', err.response?.data?.message || err.message)
  }
}

// Navigasi ke Halaman Pembuatan Materi Baru
const navigateToCreateLesson = (sectionId = null) => {
  const query = sectionId ? { section_id: sectionId } : {}
  router.push({
    path: isTeacherPortal.value ? `/teacher/courses/${courseId}/lessons/create` : `/admin/courses/${courseId}/lessons/create`,
    query
  })
}

// Navigasi ke Halaman Pengeditan Materi
const navigateToEditLesson = (lessonId) => {
  router.push(isTeacherPortal.value ? `/teacher/courses/${courseId}/lessons/${lessonId}/edit` : `/admin/courses/${courseId}/lessons/${lessonId}/edit`)
}

// Format Tanggal Helper
const formatDate = (isoString) => {
  if (!isoString) return '-'
  try {
    const d = new Date(isoString)
    return d.toLocaleDateString('id-ID', {
      day: 'numeric',
      month: 'short',
      year: 'numeric',
      hour: '2-digit',
      minute: '2-digit'
    })
  } catch {
    return isoString
  }
}

// ==========================================
// TUGAS (ASSIGNMENTS)
// ==========================================
const showAssignmentModal = ref(false)
const isSavingAssignment = ref(false)
const assignmentModalMode = ref('create')
const assignmentForm = ref({
  id: '',
  section_id: '',
  title: '',
  instructions: '',
  max_score: 100,
  due_date: ''
})

const openAddAssignmentModal = (sectionId) => {
  assignmentModalMode.value = 'create'
  const tomorrow = new Date()
  tomorrow.setDate(tomorrow.getDate() + 7)
  const defaultDueDate = tomorrow.toISOString().slice(0, 16)

  assignmentForm.value = {
    id: '',
    section_id: sectionId,
    title: '',
    instructions: '',
    max_score: 100,
    due_date: defaultDueDate
  }
  showAssignmentModal.value = true
}

const openEditAssignmentModal = (asg) => {
  assignmentModalMode.value = 'edit'
  let formattedDueDate = ''
  if (asg.due_date) {
    formattedDueDate = new Date(asg.due_date).toISOString().slice(0, 16)
  }
  assignmentForm.value = {
    id: asg.id,
    section_id: asg.section_id || '',
    title: asg.title,
    instructions: asg.instructions || '',
    max_score: asg.max_score || 100,
    due_date: formattedDueDate
  }
  showAssignmentModal.value = true
}

const handleSaveAssignment = async () => {
  if (!assignmentForm.value.title.trim()) {
    toastStore.showToast('Judul tugas wajib diisi', 'error')
    return
  }
  if (!assignmentForm.value.due_date) {
    toastStore.showToast('Batas waktu pengumpulan (due date) wajib diatur', 'error')
    return
  }

  isSavingAssignment.value = true
  try {
    const payload = {
      section_id: assignmentForm.value.section_id || null,
      title: assignmentForm.value.title.trim(),
      instructions: assignmentForm.value.instructions ? assignmentForm.value.instructions.trim() : null,
      max_score: Number(assignmentForm.value.max_score) || 100,
      due_date: new Date(assignmentForm.value.due_date).toISOString()
    }

    if (assignmentModalMode.value === 'create') {
      await assessmentApi.createAssignment(courseId, payload)
      toastStore.showToast('Tugas baru berhasil ditambahkan', 'success')
    } else {
      await assessmentApi.updateAssignment(assignmentForm.value.id, payload)
      toastStore.showToast('Tugas berhasil diperbarui', 'success')
    }

    showAssignmentModal.value = false
    await fetchCourseDetail()
  } catch (err) {
    const errMsg = err.response?.data?.message || 'Gagal menyimpan tugas'
    toastStore.showToast(errMsg, 'error')
  } finally {
    isSavingAssignment.value = false
  }
}

const openDeleteAssignmentModal = async (asg) => {
  const confirmed = await confirmStore.ask({
    title: 'Hapus Tugas',
    message: `Tugas "${asg.title}" beserta berkas pengumpulan siswa akan dihapus permanen.`,
    confirmText: 'Hapus Tugas',
    confirmVariant: 'danger'
  })
  if (!confirmed) return

  try {
    await assessmentApi.deleteAssignment(asg.id)
    toastStore.showToast('Tugas berhasil dihapus', 'success')
    await fetchCourseDetail()
  } catch (err) {
    toastStore.showToast('Gagal menghapus tugas', 'error')
  }
}

// Rekap Pengumpulan & Penilaian Tugas
const showSubmissionsModal = ref(false)
const isLoadingSubmissions = ref(false)
const currentAssignment = ref(null)
const submissionsList = ref([])
const activeGradingSub = ref(null)
const gradingScore = ref(100)
const gradingFeedback = ref('')
const isSavingGrade = ref(false)

const openSubmissionsModal = async (asg) => {
  currentAssignment.value = asg
  activeGradingSub.value = null
  showSubmissionsModal.value = true
  isLoadingSubmissions.value = true
  try {
    const res = await assessmentApi.getSubmissions(asg.id)
    submissionsList.value = res.data?.data || []
  } catch (err) {
    toastStore.showToast('Gagal memuat rekap pengumpulan siswa', 'error')
  } finally {
    isLoadingSubmissions.value = false
  }
}

const openGradeForm = (sub) => {
  activeGradingSub.value = sub
  gradingScore.value = sub.score !== null ? sub.score : 100
  gradingFeedback.value = sub.feedback || ''
}

const handleSaveGrade = async () => {
  if (!activeGradingSub.value) return
  if (gradingScore.value < 0 || gradingScore.value > 100) {
    toastStore.showToast('Nilai harus di antara 0 dan 100', 'error')
    return
  }

  isSavingGrade.value = true
  try {
    await assessmentApi.gradeSubmission(activeGradingSub.value.id, {
      score: Number(gradingScore.value),
      feedback: gradingFeedback.value ? gradingFeedback.value.trim() : null
    })
    toastStore.showToast('Nilai siswa berhasil disimpan', 'success')
    activeGradingSub.value = null
    const res = await assessmentApi.getSubmissions(currentAssignment.value.id)
    submissionsList.value = res.data?.data || []
  } catch (err) {
    toastStore.showToast('Gagal menyimpan nilai siswa', 'error')
  } finally {
    isSavingGrade.value = false
  }
}

// ==========================================
// KUIS (QUIZZES)
// ==========================================
const showQuizModal = ref(false)
const isSavingQuiz = ref(false)
const quizModalMode = ref('create')
const quizForm = ref({
  id: '',
  section_id: '',
  title: '',
  description: '',
  duration_minutes: 60,
  start_time: '',
  end_time: '',
  shuffle_questions: true
})

const openAddQuizModal = (sectionId) => {
  quizModalMode.value = 'create'
  const now = new Date()
  const oneWeekLater = new Date()
  oneWeekLater.setDate(oneWeekLater.getDate() + 7)

  quizForm.value = {
    id: '',
    section_id: sectionId,
    title: '',
    description: '',
    duration_minutes: 60,
    start_time: now.toISOString().slice(0, 16),
    end_time: oneWeekLater.toISOString().slice(0, 16),
    shuffle_questions: true
  }
  showQuizModal.value = true
}

const openEditQuizModal = (quiz) => {
  quizModalMode.value = 'edit'
  let formattedStartTime = ''
  let formattedEndTime = ''
  if (quiz.start_time) formattedStartTime = new Date(quiz.start_time).toISOString().slice(0, 16)
  if (quiz.end_time) formattedEndTime = new Date(quiz.end_time).toISOString().slice(0, 16)

  quizForm.value = {
    id: quiz.id,
    section_id: quiz.section_id || '',
    title: quiz.title,
    description: quiz.description || '',
    duration_minutes: quiz.duration_minutes || 60,
    start_time: formattedStartTime,
    end_time: formattedEndTime,
    shuffle_questions: quiz.shuffle_questions !== undefined ? quiz.shuffle_questions : true
  }
  showQuizModal.value = true
}

const handleSaveQuiz = async () => {
  if (!quizForm.value.title.trim()) {
    toastStore.showToast('Judul kuis wajib diisi', 'error')
    return
  }

  isSavingQuiz.value = true
  try {
    const payload = {
      section_id: quizForm.value.section_id || null,
      title: quizForm.value.title.trim(),
      description: quizForm.value.description ? quizForm.value.description.trim() : null,
      duration_minutes: Number(quizForm.value.duration_minutes) || 60,
      start_time: quizForm.value.start_time ? new Date(quizForm.value.start_time).toISOString() : new Date().toISOString(),
      end_time: quizForm.value.end_time ? new Date(quizForm.value.end_time).toISOString() : new Date().toISOString(),
      shuffle_questions: quizForm.value.shuffle_questions
    }

    if (quizModalMode.value === 'create') {
      await assessmentApi.createQuiz(courseId, payload)
      toastStore.showToast('Kuis baru berhasil dibuat', 'success')
    } else {
      await assessmentApi.updateQuiz(quizForm.value.id, payload)
      toastStore.showToast('Kuis berhasil diperbarui', 'success')
    }

    showQuizModal.value = false
    await fetchCourseDetail()
  } catch (err) {
    const errMsg = err.response?.data?.message || 'Gagal menyimpan kuis'
    toastStore.showToast(errMsg, 'error')
  } finally {
    isSavingQuiz.value = false
  }
}

const openDeleteQuizModal = async (quiz) => {
  const confirmed = await confirmStore.ask({
    title: 'Hapus Kuis',
    message: `Kuis "${quiz.title}" beserta seluruh riwayat pengerjaan siswa akan dihapus permanen.`,
    confirmText: 'Hapus Kuis',
    confirmVariant: 'danger'
  })
  if (!confirmed) return

  try {
    await assessmentApi.deleteQuiz(quiz.id)
    toastStore.showToast('Kuis berhasil dihapus', 'success')
    await fetchCourseDetail()
  } catch (err) {
    toastStore.showToast('Gagal menghapus kuis', 'error')
  }
}

// Kelola Pertanyaan Kuis
const showQuizQuestionsModal = ref(false)
const isLoadingQuizDetail = ref(false)
const currentQuizDetail = ref(null)
const availableBanks = ref([])
const selectedBankId = ref('')
const bankQuestions = ref([])
const selectedQuestionIdToAdd = ref('')
const questionPointsToAdd = ref(10)
const isAddingQuestionToQuiz = ref(false)

const openQuizQuestionsModal = async (quiz) => {
  showQuizQuestionsModal.value = true
  isLoadingQuizDetail.value = true
  selectedBankId.value = ''
  bankQuestions.value = []
  selectedQuestionIdToAdd.value = ''
  try {
    const [quizRes, banksRes] = await Promise.all([
      assessmentApi.getQuiz(quiz.id),
      assessmentApi.getQuestionBanks({ subject_id: courseDetail.value?.subject_id })
    ])
    currentQuizDetail.value = quizRes.data?.data || null
    availableBanks.value = banksRes.data?.data || []
  } catch (err) {
    toastStore.showToast('Gagal memuat pertanyaan kuis', 'error')
  } finally {
    isLoadingQuizDetail.value = false
  }
}

const onSelectBankChange = async () => {
  if (!selectedBankId.value) {
    bankQuestions.value = []
    selectedQuestionIdToAdd.value = ''
    return
  }
  try {
    const res = await assessmentApi.getQuestionBank(selectedBankId.value)
    const allQuestions = res.data?.data?.questions || []
    const existingQIds = new Set((currentQuizDetail.value?.questions || []).map(q => q.question_id))
    bankQuestions.value = allQuestions.filter(q => !existingQIds.has(q.id))
    selectedQuestionIdToAdd.value = bankQuestions.value[0]?.id || ''
  } catch (err) {
    toastStore.showToast('Gagal memuat butir soal dari bank soal', 'error')
  }
}

const handleAddQuestionToQuiz = async () => {
  if (!selectedQuestionIdToAdd.value) {
    toastStore.showToast('Pilih butir soal yang ingin ditautkan', 'error')
    return
  }
  isAddingQuestionToQuiz.value = true
  try {
    await assessmentApi.addQuizQuestion(currentQuizDetail.value.id, {
      question_id: selectedQuestionIdToAdd.value,
      points: Number(questionPointsToAdd.value) || 10,
      order_index: (currentQuizDetail.value.questions?.length || 0) + 1
    })
    toastStore.showToast('Butir soal berhasil ditautkan ke kuis', 'success')
    const res = await assessmentApi.getQuiz(currentQuizDetail.value.id)
    currentQuizDetail.value = res.data?.data || null
    await onSelectBankChange()
    await fetchCourseDetail()
  } catch (err) {
    toastStore.showToast('Gagal menautkan butir soal', 'error')
  } finally {
    isAddingQuestionToQuiz.value = false
  }
}

const handleRemoveQuestionFromQuiz = async (qId) => {
  try {
    await assessmentApi.removeQuizQuestion(currentQuizDetail.value.id, qId)
    toastStore.showToast('Butir soal dilepas dari kuis', 'success')
    const res = await assessmentApi.getQuiz(currentQuizDetail.value.id)
    currentQuizDetail.value = res.data?.data || null
    await onSelectBankChange()
    await fetchCourseDetail()
  } catch (err) {
    toastStore.showToast('Gagal melepas butir soal dari kuis', 'error')
  }
}
</script>

<template>
  <component :is="activeLayout">
    <div class="space-y-6">

      <!-- Header Atas: Navigasi Kembali & Judul Kursus -->
      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 pb-3 border-b border-brand-border">
        <div class="flex items-center gap-3">
          <div>
            <div class="flex items-center gap-2">
              <span class="text-xs font-bold text-brand-dark">
                Kelas {{ courseDetail?.class_name }}
              </span>
              <span class="px-2 py-0.5 rounded bg-brand-sand text-brand-dark font-semibold text-[10px] border border-brand-border">
                {{ courseDetail?.department_code || courseDetail?.department_name }}
              </span>
              <span
                v-if="courseDetail?.status === 'published'"
                class="px-2 py-0.5 rounded bg-emerald-50 text-emerald-800 text-[10px] font-semibold border border-emerald-200"
              >
                Published
              </span>
              <span
                v-else
                class="px-2 py-0.5 rounded bg-amber-50 text-amber-800 text-[10px] font-semibold border border-amber-200"
              >
                Draft
              </span>
            </div>
            <h2 class="text-md font-bold text-brand-dark mt-1">
              {{ courseDetail?.title || 'Memuat Kursus...' }}
            </h2>
          </div>
        </div>

        <div class="flex items-center gap-2">
          <router-link
            :to="coursesBasePath"
            class="p-2 rounded-md border border-brand-border bg-white text-brand-dark hover:bg-brand-cream transition-colors"
            title="Kembali ke Daftar Kursus"
          >
            <ArrowLeft class="w-4 h-4" />
          </router-link>
          <button
            @click="router.push(isTeacherPortal ? `/teacher/gradebook?course_id=${courseId}` : `/admin/gradebook?course_id=${courseId}`)"
            class="inline-flex items-center gap-1.5 px-3 py-2 rounded-md border border-brand-border bg-white text-xs font-semibold text-brand-dark hover:bg-brand-cream transition-colors cursor-pointer"
            title="Buka Buku Nilai Kursus Ini"
          >
            <Award class="w-3.5 h-3.5 text-indigo-600" />
            <span>Buku Nilai</span>
          </button>
          <button
            @click="openAddSectionModal"
            class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-md border border-brand-border bg-white text-xs font-semibold text-brand-dark hover:bg-brand-cream transition-colors cursor-pointer"
          >
            <Plus class="w-3.5 h-3.5" />
            <span>Tambah Bab Baru</span>
          </button>
          <button
            @click="navigateToCreateLesson()"
            class="inline-flex items-center gap-1.5 px-4 py-2 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark transition-colors shadow-xs cursor-pointer"
          >
            <Plus class="w-3.5 h-3.5" />
            <span>Buat Materi Baru</span>
          </button>
        </div>
      </div>

      <!-- Kartu Ringkasan Informasi & Capaian Silabus -->
      <div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
        <div class="bg-brand-surface p-4 rounded-lg border border-brand-border shadow-xs">
          <span class="text-[11px] font-semibold text-brand-muted">Mata Pelajaran</span>
          <p class="text-sm font-bold text-brand-dark mt-1">{{ courseDetail?.subject_name }}</p>
          <p class="text-[10px] font-mono text-brand-muted">{{ courseDetail?.subject_code }}</p>
        </div>

        <div class="bg-brand-surface p-4 rounded-lg border border-brand-border shadow-xs">
          <span class="text-[11px] font-semibold text-brand-muted">Guru Pengampu</span>
          <p class="text-sm font-bold text-brand-dark mt-1">
            {{ courseDetail?.teacher_name || 'Belum ditugaskan' }}
          </p>
          <p class="text-[10px] text-brand-muted">{{ courseDetail?.teacher_nip || '-' }}</p>
        </div>

        <div class="bg-brand-surface p-4 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Peserta Rombel</span>
            <button
              @click="handleSyncEnrollments"
              class="p-1 rounded text-brand-muted hover:text-brand-primary transition-colors cursor-pointer"
              title="Sinkronkan Peserta Rombel"
            >
              <RefreshCw class="w-3 h-3" />
            </button>
          </div>
          <p class="text-sm font-bold text-brand-dark mt-1">{{ courseDetail?.students_count || 0 }} Siswa</p>
          <p class="text-[10px] text-emerald-700 font-medium">Terdaftar aktif</p>
        </div>

        <div class="bg-brand-surface p-4 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Silabus & Materi</span>
            <span class="text-[11px] font-bold text-brand-dark">{{ courseDetail?.progress || 0 }}%</span>
          </div>
          <p class="text-sm font-bold text-brand-dark mt-1">
            {{ courseDetail?.sections?.length || 0 }} Bab, {{ courseDetail?.lessons_count || 0 }} Materi
          </p>
          <div class="w-full bg-stone-200 h-1.5 rounded overflow-hidden mt-1.5">
            <div class="bg-brand-primary h-full rounded" :style="{ width: `${courseDetail?.progress || 0}%` }"></div>
          </div>
        </div>
      </div>

      <!-- Area Utama Silabus Pembelajaran -->
      <div class="space-y-4">
        <div class="flex items-center justify-between">
          <h3 class="text-sm font-bold uppercase tracking-wider text-brand-dark flex items-center gap-2">
            <span>Struktur Kurikulum & Materi Pembelajaran</span>
          </h3>
          <span class="text-xs text-brand-muted">
            Total {{ courseDetail?.sections?.length || 0 }} Bab Terdaftar
          </span>
        </div>

        <!-- Loading State -->
        <div v-if="isLoading" class="p-12 text-center text-xs text-brand-muted bg-brand-surface rounded-lg border border-brand-border">
          Memuat struktur silabus...
        </div>

        <!-- Empty State jika belum ada bab -->
        <div
          v-else-if="!courseDetail?.sections || courseDetail.sections.length === 0"
          class="p-12 text-center bg-brand-surface rounded-lg border border-brand-border shadow-xs space-y-3"
        >
          <div class="w-12 h-12 rounded-full bg-brand-cream border border-brand-border text-brand-primary flex items-center justify-center mx-auto">
            <BookOpen class="w-6 h-6" />
          </div>
          <h4 class="text-sm font-bold text-brand-dark">Silabus Belum Dibuat</h4>
          <p class="text-xs text-brand-muted max-w-md mx-auto">
            Kursus ini belum memiliki bab atau modul pembelajaran. Silakan buat bab pertama untuk mulai menyusun materi pembelajaran bagi siswa.
          </p>
          <button
            @click="openAddSectionModal"
            class="inline-flex items-center gap-1.5 px-4 py-2 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark transition-colors shadow-xs cursor-pointer"
          >
            <Plus class="w-3.5 h-3.5" />
            <span>Tambah Bab Pertama</span>
          </button>
        </div>

        <!-- Daftar Bab Silabus yang Luas & Terstruktur -->
        <div v-else class="space-y-4">
          <div
            v-for="(section, sIndex) in courseDetail.sections"
            :key="section.id"
            class="bg-brand-surface rounded-lg border border-brand-border overflow-hidden shadow-xs"
          >
            <!-- Header Kartu Bab -->
            <div class="p-4 bg-brand-cream/40 border-b border-brand-border flex flex-col sm:flex-row sm:items-center justify-between gap-3">
              <div class="flex items-center gap-3">
                <span class="w-7 h-7 rounded-full bg-brand-primary text-white font-bold text-xs flex items-center justify-center shadow-xs">
                  {{ sIndex + 1 }}
                </span>
                <div>
                  <h4 class="font-bold text-sm text-brand-dark" dir="auto" v-html="renderCourseContent(section.title)"></h4>
                  <span class="text-[11px] text-brand-muted font-medium">
                    {{ section.lessons?.length || 0 }} Materi Pembelajaran
                  </span>
                </div>
              </div>

              <!-- Aksi pada Bab -->
              <div class="flex items-center gap-2 flex-wrap">
                <button
                  type="button"
                  @click="navigateToCreateLesson(section.id)"
                  class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-md bg-brand-sand text-brand-dark text-xs font-semibold hover:bg-brand-sand/80 transition-colors cursor-pointer"
                >
                  <Plus class="w-3.5 h-3.5 text-brand-primary" />
                  <span>Tambah Materi</span>
                </button>
                <button
                  type="button"
                  @click="openAddAssignmentModal(section.id)"
                  class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-md bg-blue-50 border border-blue-200 text-blue-800 text-xs font-semibold hover:bg-blue-100 transition-colors cursor-pointer"
                >
                  <ClipboardList class="w-3.5 h-3.5 text-blue-600" />
                  <span>Tambah Tugas</span>
                </button>
                <button
                  type="button"
                  @click="openAddQuizModal(section.id)"
                  class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-md bg-purple-50 border border-purple-200 text-purple-800 text-xs font-semibold hover:bg-purple-100 transition-colors cursor-pointer"
                >
                  <CheckSquare class="w-3.5 h-3.5 text-purple-600" />
                  <span>Tambah Kuis</span>
                </button>
                <button
                  type="button"
                  @click="openEditSectionModal(section)"
                  class="p-1.5 rounded hover:bg-brand-cream text-brand-muted hover:text-brand-dark transition-colors cursor-pointer"
                  title="Ubah Judul Bab"
                >
                  <Edit3 class="w-3.5 h-3.5" />
                </button>
                <button
                  type="button"
                  @click="openDeleteSectionModal(section)"
                  class="p-1.5 rounded hover:bg-red-50 text-red-600 hover:text-red-700 transition-colors cursor-pointer"
                  title="Hapus Bab"
                >
                  <Trash2 class="w-3.5 h-3.5" />
                </button>
              </div>
            </div>

            <!-- Konten Daftar Materi, Tugas, dan Kuis dalam Bab -->
            <div class="p-4 space-y-4">
              <!-- Jika bab masih benar-benar kosong -->
              <div
                v-if="(!section.lessons || section.lessons.length === 0) && (!section.assignments || section.assignments.length === 0) && (!section.quizzes || section.quizzes.length === 0)"
                class="py-8 text-center text-xs text-brand-muted border border-dashed border-brand-border rounded-lg bg-brand-cream/10 space-y-2"
              >
                <p>Belum ada materi pembelajaran, tugas, atau kuis pada bab ini.</p>
                <div class="flex items-center justify-center gap-2 pt-1">
                  <button
                    type="button"
                    @click="navigateToCreateLesson(section.id)"
                    class="text-brand-primary hover:underline font-semibold cursor-pointer inline-flex items-center gap-1"
                  >
                    <Plus class="w-3.5 h-3.5" />
                    <span>Materi</span>
                  </button>
                  <span class="text-brand-border">•</span>
                  <button
                    type="button"
                    @click="openAddAssignmentModal(section.id)"
                    class="text-blue-700 hover:underline font-semibold cursor-pointer inline-flex items-center gap-1"
                  >
                    <Plus class="w-3.5 h-3.5" />
                    <span>Tugas</span>
                  </button>
                  <span class="text-brand-border">•</span>
                  <button
                    type="button"
                    @click="openAddQuizModal(section.id)"
                    class="text-purple-700 hover:underline font-semibold cursor-pointer inline-flex items-center gap-1"
                  >
                    <Plus class="w-3.5 h-3.5" />
                    <span>Kuis</span>
                  </button>
                </div>
              </div>

              <!-- Daftar Item Kurikulum -->
              <div v-else class="space-y-3">
                <!-- 1. Daftar Materi Pembelajaran -->
                <div v-if="section.lessons?.length" class="space-y-1.5">
                  <span class="text-[10px] font-bold uppercase tracking-wider text-brand-muted">Materi Pembelajaran</span>
                  <div class="divide-y divide-brand-border/60 bg-white rounded-lg border border-brand-border shadow-2xs">
                    <div
                      v-for="(lesson, lIndex) in section.lessons"
                      :key="lesson.id"
                      class="py-2.5 px-3 flex flex-col sm:flex-row sm:items-center justify-between gap-3 hover:bg-brand-cream/30 transition-colors"
                    >
                      <div class="flex items-center gap-3">
                        <span class="text-xs font-mono text-brand-muted w-5">#{{ lIndex + 1 }}</span>
                        <div>
                          <div class="flex items-center gap-2">
                            <span
                              class="font-bold text-xs text-brand-dark hover:text-brand-primary transition-colors cursor-pointer"
                              @click="navigateToEditLesson(lesson.id)"
                              dir="auto"
                              v-html="renderCourseContent(lesson.title)"
                            ></span>
                            <span
                              v-if="lesson.type === 'text'"
                              class="px-2 py-0.2 rounded bg-brand-sand/60 text-brand-dark text-[10px] font-semibold flex items-center gap-1"
                            >
                              <FileText class="w-3 h-3 text-brand-primary" />
                              <span>Teks</span>
                            </span>
                            <span
                              v-else-if="lesson.type === 'video'"
                              class="px-2 py-0.2 rounded bg-blue-50 text-blue-800 text-[10px] font-semibold flex items-center gap-1"
                            >
                              <Video class="w-3 h-3 text-blue-600" />
                              <span>Video</span>
                            </span>
                            <span
                              v-else-if="lesson.type === 'document'"
                              class="px-2 py-0.2 rounded bg-amber-50 text-amber-800 text-[10px] font-semibold flex items-center gap-1"
                            >
                              <FileCode class="w-3 h-3 text-amber-600" />
                              <span>Dokumen</span>
                            </span>
                            <span
                              v-else
                              class="px-2 py-0.2 rounded bg-emerald-50 text-emerald-800 text-[10px] font-semibold flex items-center gap-1"
                            >
                              <LinkIcon class="w-3 h-3 text-emerald-600" />
                              <span>Embed</span>
                            </span>
                            <span
                              v-if="lesson.is_mandatory"
                              class="px-1.5 py-0.2 rounded bg-red-50 text-red-700 text-[9px] font-bold"
                            >
                              Wajib
                            </span>
                          </div>
                        </div>
                      </div>

                      <div class="flex items-center gap-2 self-end sm:self-auto">
                        <button
                          type="button"
                          @click="navigateToEditLesson(lesson.id)"
                          class="px-2.5 py-1 rounded border border-brand-border bg-white text-xs font-semibold text-brand-dark hover:bg-brand-cream transition-colors cursor-pointer inline-flex items-center gap-1"
                        >
                          <Edit3 class="w-3.5 h-3.5" />
                          <span>Ubah</span>
                        </button>
                        <button
                          type="button"
                          @click="openDeleteLessonModal(lesson)"
                          class="p-1 rounded text-red-600 hover:text-red-700 hover:bg-red-50 transition-colors cursor-pointer"
                          title="Hapus Materi"
                        >
                          <Trash2 class="w-3.5 h-3.5" />
                        </button>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- 2. Daftar Tugas Harian (Assignments) -->
                <div v-if="section.assignments?.length" class="space-y-1.5 pt-2">
                  <span class="text-[10px] font-bold uppercase tracking-wider text-blue-700">Tugas Pembelajaran</span>
                  <div class="divide-y divide-blue-100 bg-white rounded-lg border border-blue-200 shadow-2xs">
                    <div
                      v-for="asg in section.assignments"
                      :key="asg.id"
                      class="py-2.5 px-3 flex flex-col sm:flex-row sm:items-center justify-between gap-3 hover:bg-blue-50/30 transition-colors"
                    >
                      <div class="flex items-start gap-3">
                        <div class="w-7 h-7 rounded-md bg-blue-100 text-blue-700 flex items-center justify-center shrink-0 mt-0.5">
                          <ClipboardList class="w-4 h-4" />
                        </div>
                        <div>
                          <div class="flex items-center gap-2 flex-wrap">
                            <span class="font-bold text-xs text-brand-dark">{{ asg.title }}</span>
                            <span class="px-2 py-0.2 rounded bg-blue-50 text-blue-800 border border-blue-200 text-[10px] font-semibold">
                              Maks: {{ asg.max_score }} Poin
                            </span>
                            <span class="text-[11px] text-brand-muted flex items-center gap-1">
                              <Calendar class="w-3 h-3 text-brand-muted" />
                              Batas: {{ formatDate(asg.due_date) }}
                            </span>
                          </div>
                          <p v-if="asg.instructions" class="text-[11px] text-brand-muted line-clamp-1 mt-0.5">
                            {{ asg.instructions }}
                          </p>
                        </div>
                      </div>

                      <div class="flex items-center gap-2 self-end sm:self-auto">
                        <button
                          type="button"
                          @click="openSubmissionsModal(asg)"
                          class="px-2.5 py-1 rounded bg-blue-50 border border-blue-200 text-blue-800 text-xs font-semibold hover:bg-blue-100 transition-colors cursor-pointer inline-flex items-center gap-1"
                        >
                          <Users class="w-3.5 h-3.5 text-blue-600" />
                          <span>{{ asg.submissions_count }} / {{ asg.total_students }} Siswa</span>
                        </button>
                        <button
                          type="button"
                          @click="openEditAssignmentModal(asg)"
                          class="p-1.5 rounded border border-brand-border bg-white text-brand-muted hover:text-brand-dark hover:bg-brand-cream transition-colors cursor-pointer"
                          title="Ubah Tugas"
                        >
                          <Edit3 class="w-3.5 h-3.5" />
                        </button>
                        <button
                          type="button"
                          @click="openDeleteAssignmentModal(asg)"
                          class="p-1.5 rounded text-red-600 hover:text-red-700 hover:bg-red-50 transition-colors cursor-pointer"
                          title="Hapus Tugas"
                        >
                          <Trash2 class="w-3.5 h-3.5" />
                        </button>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- 3. Daftar Kuis Pembelajaran (Quizzes) -->
                <div v-if="section.quizzes?.length" class="space-y-1.5 pt-2">
                  <span class="text-[10px] font-bold uppercase tracking-wider text-purple-700">Kuis & Ulangan Harian</span>
                  <div class="divide-y divide-purple-100 bg-white rounded-lg border border-purple-200 shadow-2xs">
                    <div
                      v-for="qz in section.quizzes"
                      :key="qz.id"
                      class="py-2.5 px-3 flex flex-col sm:flex-row sm:items-center justify-between gap-3 hover:bg-purple-50/30 transition-colors"
                    >
                      <div class="flex items-start gap-3">
                        <div class="w-7 h-7 rounded-md bg-purple-100 text-purple-700 flex items-center justify-center shrink-0 mt-0.5">
                          <CheckSquare class="w-4 h-4" />
                        </div>
                        <div>
                          <div class="flex items-center gap-2 flex-wrap">
                            <span class="font-bold text-xs text-brand-dark">{{ qz.title }}</span>
                            <span class="px-2 py-0.2 rounded bg-purple-50 text-purple-800 border border-purple-200 text-[10px] font-semibold flex items-center gap-1">
                              <Clock class="w-3 h-3 text-purple-600" />
                              <span>{{ qz.duration_minutes }} Menit</span>
                            </span>
                            <span class="px-2 py-0.2 rounded bg-brand-cream text-brand-dark border border-brand-border text-[10px] font-bold">
                              {{ qz.question_count }} Soal ({{ qz.total_points }} Poin)
                            </span>
                          </div>
                          <p v-if="qz.description" class="text-[11px] text-brand-muted line-clamp-1 mt-0.5">
                            {{ qz.description }}
                          </p>
                        </div>
                      </div>

                      <div class="flex items-center gap-2 self-end sm:self-auto">
                        <button
                          type="button"
                          @click="openQuizQuestionsModal(qz)"
                          class="px-2.5 py-1 rounded bg-purple-50 border border-purple-200 text-purple-800 text-xs font-semibold hover:bg-purple-100 transition-colors cursor-pointer inline-flex items-center gap-1"
                        >
                          <FileQuestion class="w-3.5 h-3.5 text-purple-600" />
                          <span>Kelola Soal</span>
                        </button>
                        <button
                          type="button"
                          @click="openEditQuizModal(qz)"
                          class="p-1.5 rounded border border-brand-border bg-white text-brand-muted hover:text-brand-dark hover:bg-brand-cream transition-colors cursor-pointer"
                          title="Ubah Kuis"
                        >
                          <Edit3 class="w-3.5 h-3.5" />
                        </button>
                        <button
                          type="button"
                          @click="openDeleteQuizModal(qz)"
                          class="p-1.5 rounded text-red-600 hover:text-red-700 hover:bg-red-50 transition-colors cursor-pointer"
                          title="Hapus Kuis"
                        >
                          <Trash2 class="w-3.5 h-3.5" />
                        </button>
                      </div>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

    </div>

    <!-- MODAL 1: FORM BUAT / EDIT BAB SILABUS -->
    <BaseModal
      :isOpen="showSectionModal"
      :title="sectionModalMode === 'create' ? 'Tambah Bab / Modul Baru' : 'Ubah Judul Bab'"
      maxWidth="max-w-md"
      @close="showSectionModal = false"
    >
      <form id="sectionForm" @submit.prevent="handleSaveSection" class="space-y-3.5 text-xs">
        <div>
          <div class="flex items-center justify-between mb-1">
            <label class="block font-semibold text-brand-dark">Judul Bab / Modul</label>
            <span class="text-[11px] text-emerald-700 font-medium flex items-center gap-1">
              <Languages class="w-3.5 h-3.5 text-emerald-600" />
              <span>Dukungan Arab Aktif</span>
            </span>
          </div>
          <input
            type="text"
            v-model="sectionForm.title"
            required
            dir="auto"
            placeholder="Contoh: Bab 1: التَّعَارُفُ (Perkenalan) atau Bab 2: Bentuk Aljabar"
            class="w-full px-3 py-2 rounded-md border border-brand-border bg-white text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary text-xs"
            style="font-family: 'Lexend', 'Plus Jakarta Sans', 'Amiri', 'Traditional Arabic', sans-serif;"
          />
          <!-- Saran Cepat Bab Arab -->
          <div class="mt-2">
            <span class="text-[10px] text-brand-muted font-medium block mb-1">Saran Cepat Bab Arab:</span>
            <div class="flex flex-wrap gap-1.5">
              <button
                type="button"
                v-for="preset in arabicChapterSuggestions"
                :key="preset.text"
                @click="sectionForm.title = preset.text"
                class="px-2 py-0.5 rounded text-[11px] bg-emerald-50 hover:bg-emerald-100 text-emerald-900 border border-emerald-200 transition-colors cursor-pointer"
                :title="preset.tip"
              >
                <span class="font-arabic" dir="rtl">{{ preset.text }}</span>
              </button>
            </div>
          </div>
          <!-- Pratinjau Visual Judul Bab jika diisi -->
          <div v-if="sectionForm.title" class="mt-2.5 p-2 bg-brand-cream/40 rounded border border-brand-border/60">
            <span class="text-[10px] font-bold uppercase tracking-wider text-brand-muted block mb-0.5">Pratinjau Visual:</span>
            <div class="text-xs font-bold text-brand-dark" dir="auto" v-html="renderCourseContent(sectionForm.title)"></div>
          </div>
        </div>

        <div>
          <label class="block font-semibold text-brand-dark mb-1">Nomor Urutan</label>
          <input
            type="number"
            v-model.number="sectionForm.order_index"
            min="1"
            class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
          />
        </div>
      </form>

      <template #footer>
        <button
          type="button"
          @click="showSectionModal = false"
          class="px-3.5 py-1.5 rounded-md border border-brand-border bg-white text-xs font-semibold text-brand-dark hover:bg-brand-cream transition-colors cursor-pointer"
        >
          Batal
        </button>
        <button
          type="submit"
          form="sectionForm"
          :disabled="isSavingSection"
          class="px-4 py-1.5 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark transition-colors inline-flex items-center gap-2 cursor-pointer disabled:opacity-50"
        >
          <span v-if="isSavingSection">Menyimpan...</span>
          <span v-else>Simpan Bab</span>
        </button>
      </template>
    </BaseModal>

    <!-- MODAL 2: FORM BUAT / EDIT TUGAS -->
    <BaseModal
      v-model="showAssignmentModal"
      :title="assignmentModalMode === 'create' ? 'Tambah Tugas Pembelajaran Baru' : 'Ubah Tugas'"
      maxWidth="md"
    >
      <form id="assignmentForm" @submit.prevent="handleSaveAssignment" class="space-y-3.5 text-xs">
        <div>
          <label class="block font-semibold text-brand-dark mb-1">Judul Tugas <span class="text-red-500">*</span></label>
          <input
            type="text"
            v-model="assignmentForm.title"
            required
            placeholder="Contoh: Tugas 1: Analisis Persamaan Linear Satu Variabel"
            class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-brand-cream text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
          />
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block font-semibold text-brand-dark mb-1">Nilai Maksimal <span class="text-red-500">*</span></label>
            <input
              type="number"
              v-model.number="assignmentForm.max_score"
              min="1"
              max="1000"
              required
              class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-brand-cream text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
            />
          </div>

          <div>
            <label class="block font-semibold text-brand-dark mb-1">Batas Waktu (Due Date) <span class="text-red-500">*</span></label>
            <input
              type="datetime-local"
              v-model="assignmentForm.due_date"
              required
              class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-brand-cream text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
            />
          </div>
        </div>

        <div>
          <label class="block font-semibold text-brand-dark mb-1">Instruksi / Petunjuk Pengerjaan</label>
          <textarea
            v-model="assignmentForm.instructions"
            rows="3"
            placeholder="Tuliskan petunjuk penulisan atau kriteria penilaian tugas..."
            class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-brand-cream text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
          ></textarea>
        </div>
      </form>

      <template #footer>
        <div class="flex items-center justify-end gap-2.5">
          <button
            type="button"
            @click="showAssignmentModal = false"
            class="px-3.5 py-1.5 rounded-md border border-brand-border bg-white text-xs font-semibold text-brand-dark hover:bg-brand-cream transition-colors cursor-pointer"
          >
            Batal
          </button>
          <button
            type="submit"
            form="assignmentForm"
            :disabled="isSavingAssignment"
            class="px-4 py-1.5 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark transition-colors inline-flex items-center gap-2 cursor-pointer disabled:opacity-50"
          >
            <span v-if="isSavingAssignment">Menyimpan...</span>
            <span v-else>Simpan Tugas</span>
          </button>
        </div>
      </template>
    </BaseModal>

    <!-- MODAL 3: REKAP PENGUMPULAN SISWA & PENILAIAN TUGAS -->
    <BaseModal
      v-model="showSubmissionsModal"
      :title="`Rekap Pengumpulan: ${currentAssignment?.title || 'Tugas'}`"
      maxWidth="3xl"
    >
      <div class="space-y-4">
        <!-- Panel Form Penilaian Aktif (Jika baris dipilih) -->
        <div v-if="activeGradingSub" class="p-3.5 bg-blue-50/70 border border-blue-200 rounded-lg space-y-3">
          <div class="flex items-center justify-between">
            <span class="text-xs font-bold text-blue-900">
              Beri Nilai: {{ activeGradingSub.student_name }} (NISN: {{ activeGradingSub.student_nisn }})
            </span>
            <button
              type="button"
              @click="activeGradingSub = null"
              class="text-xs text-brand-muted hover:text-brand-dark cursor-pointer"
            >
              Tutup
            </button>
          </div>

          <div class="grid grid-cols-1 sm:grid-cols-4 gap-3 text-xs">
            <div class="sm:col-span-1">
              <label class="block font-semibold text-brand-dark mb-1">Nilai (0-100)</label>
              <input
                type="number"
                v-model.number="gradingScore"
                min="0"
                max="100"
                class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
              />
            </div>
            <div class="sm:col-span-3">
              <label class="block font-semibold text-brand-dark mb-1">Catatan Umpan Balik (Feedback)</label>
              <div class="flex gap-2">
                <input
                  type="text"
                  v-model="gradingFeedback"
                  placeholder="Catatan evaluasi untuk siswa..."
                  class="flex-1 px-3 py-1.5 rounded-md border border-brand-border bg-white text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
                />
                <button
                  type="button"
                  @click="handleSaveGrade"
                  :disabled="isSavingGrade"
                  class="px-3.5 py-1.5 bg-blue-600 text-white font-semibold rounded-md hover:bg-blue-700 transition cursor-pointer shrink-0 disabled:opacity-50"
                >
                  {{ isSavingGrade ? 'Menyimpan...' : 'Simpan Nilai' }}
                </button>
              </div>
            </div>
          </div>
        </div>

        <!-- Tabel Roster Pengumpulan Siswa -->
        <div class="border border-brand-border rounded-lg overflow-hidden bg-white">
          <div v-if="isLoadingSubmissions" class="p-8 text-center text-xs text-brand-muted">
            Memuat data pengumpulan siswa...
          </div>
          <table v-else class="w-full text-xs text-left border-collapse">
            <thead class="bg-brand-cream/60 border-b border-brand-border text-brand-muted font-semibold uppercase text-[10px]">
              <tr>
                <th class="py-2.5 px-3">Siswa</th>
                <th class="py-2.5 px-3">Status</th>
                <th class="py-2.5 px-3">Waktu Kumpul</th>
                <th class="py-2.5 px-3">Nilai</th>
                <th class="py-2.5 px-3 text-right">Aksi</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-brand-border/60">
              <tr v-if="submissionsList.length === 0">
                <td colspan="5" class="py-6 text-center text-brand-muted">
                  Belum ada data siswa terdaftar di kursus ini.
                </td>
              </tr>
              <tr v-for="sub in submissionsList" :key="sub.student_id" class="hover:bg-brand-cream/20">
                <td class="py-2.5 px-3 font-medium text-brand-dark">
                  <div>{{ sub.student_name }}</div>
                  <div class="text-[10px] text-brand-muted font-mono">{{ sub.student_nisn }}</div>
                </td>
                <td class="py-2.5 px-3">
                  <span
                    v-if="sub.status === 'graded'"
                    class="px-2 py-0.5 rounded text-[10px] font-semibold bg-emerald-50 text-emerald-800 border border-emerald-200"
                  >
                    Dinilai
                  </span>
                  <span
                    v-else-if="sub.status === 'submitted'"
                    class="px-2 py-0.5 rounded text-[10px] font-semibold bg-blue-50 text-blue-800 border border-blue-200"
                  >
                    Dikumpulkan
                  </span>
                  <span
                    v-else
                    class="px-2 py-0.5 rounded text-[10px] font-semibold bg-stone-100 text-stone-600 border border-stone-200"
                  >
                    Belum Mengumpulkan
                  </span>
                </td>
                <td class="py-2.5 px-3 text-brand-muted">
                  {{ sub.submitted_at ? formatDate(sub.submitted_at) : '-' }}
                </td>
                <td class="py-2.5 px-3 font-bold text-brand-dark">
                  {{ sub.score !== null ? sub.score : '-' }}
                </td>
                <td class="py-2.5 px-3 text-right">
                  <button
                    type="button"
                    @click="openGradeForm(sub)"
                    class="px-2.5 py-1 rounded bg-white border border-brand-border text-xs font-semibold text-brand-primary hover:bg-brand-cream transition cursor-pointer"
                  >
                    {{ sub.score !== null ? 'Ubah Nilai' : 'Beri Nilai' }}
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <template #footer>
        <div class="flex justify-end">
          <button
            type="button"
            @click="showSubmissionsModal = false"
            class="px-4 py-1.5 rounded-md border border-brand-border bg-white text-xs font-semibold text-brand-dark hover:bg-brand-cream transition cursor-pointer"
          >
            Tutup
          </button>
        </div>
      </template>
    </BaseModal>

    <!-- MODAL 4: FORM BUAT / EDIT KUIS -->
    <BaseModal
      v-model="showQuizModal"
      :title="quizModalMode === 'create' ? 'Tambah Kuis Pembelajaran Baru' : 'Ubah Kuis'"
      maxWidth="md"
    >
      <form id="quizForm" @submit.prevent="handleSaveQuiz" class="space-y-3.5 text-xs">
        <div>
          <label class="block font-semibold text-brand-dark mb-1">Judul Kuis <span class="text-red-500">*</span></label>
          <input
            type="text"
            v-model="quizForm.title"
            required
            placeholder="Contoh: Kuis 1: Pemahaman Teori & Rumus Aljabar"
            class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-brand-cream text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
          />
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block font-semibold text-brand-dark mb-1">Durasi Pengerjaan (Menit)</label>
            <input
              type="number"
              v-model.number="quizForm.duration_minutes"
              min="5"
              max="360"
              required
              class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-brand-cream text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
            />
          </div>

          <div class="flex items-center pt-5">
            <label class="inline-flex items-center gap-2 cursor-pointer font-semibold text-brand-dark">
              <input
                type="checkbox"
                v-model="quizForm.shuffle_questions"
                class="rounded border-brand-border text-brand-primary focus:ring-brand-primary"
              />
              <span>Acak Nomor Soal</span>
            </label>
          </div>
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block font-semibold text-brand-dark mb-1">Waktu Mulai Buka</label>
            <input
              type="datetime-local"
              v-model="quizForm.start_time"
              required
              class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-brand-cream text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
            />
          </div>

          <div>
            <label class="block font-semibold text-brand-dark mb-1">Waktu Selesai Tutup</label>
            <input
              type="datetime-local"
              v-model="quizForm.end_time"
              required
              class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-brand-cream text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
            />
          </div>
        </div>

        <div>
          <label class="block font-semibold text-brand-dark mb-1">Deskripsi / Petunjuk Kuis</label>
          <textarea
            v-model="quizForm.description"
            rows="3"
            placeholder="Petunjuk pengerjaan, tata tertib pengerjaan kuis..."
            class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-brand-cream text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
          ></textarea>
        </div>
      </form>

      <template #footer>
        <div class="flex items-center justify-end gap-2.5">
          <button
            type="button"
            @click="showQuizModal = false"
            class="px-3.5 py-1.5 rounded-md border border-brand-border bg-white text-xs font-semibold text-brand-dark hover:bg-brand-cream transition-colors cursor-pointer"
          >
            Batal
          </button>
          <button
            type="submit"
            form="quizForm"
            :disabled="isSavingQuiz"
            class="px-4 py-1.5 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark transition-colors inline-flex items-center gap-2 cursor-pointer disabled:opacity-50"
          >
            <span v-if="isSavingQuiz">Menyimpan...</span>
            <span v-else>Simpan Kuis</span>
          </button>
        </div>
      </template>
    </BaseModal>

    <!-- MODAL 5: KELOLA BUTIR SOAL KUIS (TAUTKAN DARI BANK SOAL) -->
    <BaseModal
      v-model="showQuizQuestionsModal"
      :title="`Kelola Butir Soal: ${currentQuizDetail?.title || 'Kuis'}`"
      maxWidth="2xl"
    >
      <div class="space-y-4 text-xs">
        <!-- Form Tambah Soal dari Bank Soal -->
        <div class="p-3.5 bg-purple-50/70 border border-purple-200 rounded-lg space-y-3">
          <div class="font-bold text-purple-900">Tautkan Soal dari Bank Soal</div>

          <div class="grid grid-cols-1 sm:grid-cols-3 gap-2.5">
            <div>
              <label class="block font-semibold text-brand-dark mb-1">Pilih Bank Soal</label>
              <select
                v-model="selectedBankId"
                @change="onSelectBankChange"
                class="w-full px-2.5 py-1.5 bg-white border border-brand-border rounded-md text-xs text-brand-dark focus:outline-none focus:border-brand-primary"
              >
                <option value="">-- Pilih Bank Soal --</option>
                <option v-for="b in availableBanks" :key="b.id" :value="b.id">
                  {{ b.title }} ({{ b.question_count }} Soal)
                </option>
              </select>
            </div>

            <div class="sm:col-span-2">
              <label class="block font-semibold text-brand-dark mb-1">Pilih Butir Pertanyaan</label>
              <select
                v-model="selectedQuestionIdToAdd"
                :disabled="!bankQuestions.length"
                class="w-full px-2.5 py-1.5 bg-white border border-brand-border rounded-md text-xs text-brand-dark focus:outline-none focus:border-brand-primary disabled:opacity-50"
              >
                <option v-if="!bankQuestions.length" value="">-- Tidak ada butir soal baru --</option>
                <option v-for="(bq, idx) in bankQuestions" :key="bq.id" :value="bq.id">
                  #{{ idx + 1 }} [{{ bq.type === 'multiple_choice' ? 'PG' : 'Esai' }}] {{ bq.prompt.slice(0, 50) }}...
                </option>
              </select>
            </div>
          </div>

          <div class="flex items-center justify-between pt-1">
            <div class="flex items-center gap-2">
              <span class="font-semibold text-brand-dark">Bobot Poin:</span>
              <input
                type="number"
                v-model.number="questionPointsToAdd"
                min="1"
                max="100"
                class="w-20 px-2 py-1 bg-white border border-brand-border rounded-md text-xs font-bold text-brand-dark"
              />
            </div>

            <button
              type="button"
              @click="handleAddQuestionToQuiz"
              :disabled="!selectedQuestionIdToAdd || isAddingQuestionToQuiz"
              class="px-3.5 py-1.5 bg-purple-700 text-white font-semibold rounded-md hover:bg-purple-800 transition cursor-pointer disabled:opacity-50"
            >
              {{ isAddingQuestionToQuiz ? 'Menautkan...' : '+ Tautkan Soal ke Kuis' }}
            </button>
          </div>
        </div>

        <!-- Daftar Soal Tertaut Saat Ini -->
        <div>
          <div class="flex items-center justify-between mb-2">
            <span class="font-bold text-brand-dark uppercase tracking-wider text-[11px]">
              Daftar Soal Tertaut ({{ currentQuizDetail?.questions?.length || 0 }} Soal, Total {{ currentQuizDetail?.total_points || 0 }} Poin)
            </span>
          </div>

          <div v-if="isLoadingQuizDetail" class="p-6 text-center text-brand-muted">
            Memuat butir soal kuis...
          </div>
          <div v-else-if="!currentQuizDetail?.questions?.length" class="p-6 text-center text-brand-muted border border-dashed border-brand-border rounded-lg bg-brand-cream/20">
            Belum ada butir pertanyaan yang ditautkan ke kuis ini.
          </div>
          <div v-else class="space-y-2 max-h-80 overflow-y-auto pr-1">
            <div
              v-for="(qq, idx) in currentQuizDetail.questions"
              :key="qq.question_id"
              class="p-2.5 bg-white border border-brand-border rounded-lg flex items-center justify-between gap-3 shadow-2xs"
            >
              <div class="flex items-center gap-2.5 flex-1 min-w-0">
                <span class="w-6 h-6 rounded bg-purple-100 text-purple-800 font-bold flex items-center justify-center shrink-0">
                  {{ idx + 1 }}
                </span>
                <div class="min-w-0 flex-1">
                  <div class="flex items-center gap-2">
                    <span class="px-1.5 py-0.2 rounded text-[9px] font-bold uppercase"
                          :class="qq.question.type === 'multiple_choice' ? 'bg-blue-50 text-blue-700 border border-blue-200' : 'bg-amber-50 text-amber-700 border border-amber-200'">
                      {{ qq.question.type === 'multiple_choice' ? 'PG' : 'Esai' }}
                    </span>
                    <span class="font-bold text-emerald-700 text-[11px]">{{ qq.points }} Poin</span>
                  </div>
                  <div class="text-[11px] text-brand-dark truncate mt-0.5" dir="auto" v-html="renderMathAndText(qq.question.prompt)"></div>
                </div>
              </div>

              <button
                type="button"
                @click="handleRemoveQuestionFromQuiz(qq.question_id)"
                class="p-1 rounded text-red-600 hover:text-red-700 hover:bg-red-50 transition cursor-pointer shrink-0"
                title="Lepas soal dari kuis"
              >
                <Trash2 class="w-3.5 h-3.5" />
              </button>
            </div>
          </div>
        </div>
      </div>

      <template #footer>
        <div class="flex justify-end">
          <button
            type="button"
            @click="showQuizQuestionsModal = false"
            class="px-4 py-1.5 rounded-md border border-brand-border bg-white text-xs font-semibold text-brand-dark hover:bg-brand-cream transition cursor-pointer"
          >
            Selesai
          </button>
        </div>
      </template>
    </BaseModal>

  </component>
</template>

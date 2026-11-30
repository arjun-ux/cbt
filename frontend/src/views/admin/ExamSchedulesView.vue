<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AdminLayout from '@/layouts/AdminLayout.vue'
import BaseModal from '@/components/common/BaseModal.vue'
import { examCenterApi } from '@/api/examCenter'
import { academicApi } from '@/api/academic'
import { assessmentApi } from '@/api/assessment'
import { useToastStore } from '@/stores/toast'
import { useConfirmStore } from '@/stores/confirm'
import {
  CalendarDays,
  Plus,
  Search,
  ArrowUpDown,
  Edit3,
  Trash2,
  Clock,
  BookOpen,
  CalendarCheck,
  CheckCircle2,
  FileQuestion,
  Activity,
  AlertCircle,
  RefreshCw,
  Layers,
  Sliders,
  Calendar,
  Eye,
  Lock
} from 'lucide-vue-next'

const route = useRoute()
const router = useRouter()
const toastStore = useToastStore()
const confirmStore = useConfirmStore()

// State Data Utama
const isLoading = ref(false)
const schedules = ref([])
const events = ref([])
const subjects = ref([])
const questionBanks = ref([])
const sessions = ref([])
const classes = ref([])

// DataTable State
const searchQuery = ref('')
const selectedEventFilter = ref('all')
const selectedSubjectFilter = ref('all')
const selectedDateFilter = ref('')
const currentPage = ref(1)
const pageSize = ref(10)
const sortColumn = ref('exam_date')
const sortDirection = ref('asc')

// State Modal Tambah/Edit Jadwal (Sederhana & Tanpa Input Jam Mulai/Selesai)
const isScheduleModalOpen = ref(false)
const isEditingSchedule = ref(false)
const isReadOnlySchedule = ref(false)
const isSubmitting = ref(false)
const modalError = ref('')
const scheduleFormData = ref({
  id: '',
  event_id: '',
  subject_id: '',
  class_ids: [],
  bank_soal_id: '',
  exam_date: new Date().toISOString().split('T')[0],
  order_index: 1,
  duration_minutes: 90,
  min_duration_minutes: 30,
  passing_grade: 75,
  mc_weight: 100,
  essay_weight: 0,
  randomize_questions: true,
  randomize_options: true,
  allow_student_review: false,
  instructions: 'Bacalah setiap soal dengan teliti dan periksa kembali jawaban sebelum mengakhiri ujian.'
})

// State Modal Penataan Urutan Mapel per Sesi Ujian
const isSlotOrderingModalOpen = ref(false)
const selectedSlotEventId = ref('')
const slotOrderDraft = ref({})
const isSavingSlots = ref(false)

// Konfigurasi Slot Urutan Jam Ujian CBT Sekolah Murni Berbasis Urutan (1, 2, 3, 4)
const timeSlots = [
  { value: 1, label: 'Jam Ke-1' },
  { value: 2, label: 'Jam Ke-2' },
  { value: 3, label: 'Jam Ke-3' },
  { value: 4, label: 'Jam Ke-4' }
]

// Mengambil seluruh data awal
const fetchInitialData = async () => {
  isLoading.value = true
  try {
    const [schedRes, eventRes, subjRes, qbRes, sessRes, classRes] = await Promise.all([
      examCenterApi.getAllSchedules(),
      examCenterApi.getEvents(),
      academicApi.getSubjects(),
      assessmentApi.getQuestionBanks(),
      examCenterApi.getSessions(),
      academicApi.getClasses()
    ])

    schedules.value = schedRes.data?.data || []
    events.value = eventRes.data?.data || []
    subjects.value = subjRes.data?.data || []
    questionBanks.value = qbRes.data?.data || []
    sessions.value = sessRes.data?.data || []
    classes.value = classRes.data?.data || []

    // Cek query param event_id dari navigasi
    if (route.query.event_id) {
      selectedEventFilter.value = route.query.event_id
    }
  } catch (err) {
    console.error('Gagal memuat data jadwal ujian:', err)
    toastStore.error('Gagal Memuat Jadwal', err.response?.data?.message || 'Tidak dapat mengambil daftar jadwal ujian.')
  } finally {
    isLoading.value = false
  }
}

onMounted(() => {
  fetchInitialData()
})

// Reset halaman saat filter berubah
watch([searchQuery, selectedEventFilter, selectedSubjectFilter, selectedDateFilter, pageSize], () => {
  currentPage.value = 1
})

// Event ujian yang tersedia (ready, active, ongoing, completed) dari Pusat Ujian
const readyEvents = computed(() => {
  return events.value.filter(ev => ev.status === 'ready' || ev.status === 'active' || ev.status === 'ongoing' || ev.status === 'completed')
})

const readyEventIds = computed(() => {
  return new Set(readyEvents.value.map(ev => ev.id))
})

// Info Bank Soal yang dipilih pada form modal jadwal
const selectedBankSoalInfo = computed(() => {
  if (!scheduleFormData.value.bank_soal_id) return null
  return questionBanks.value.find(qb => qb.id === scheduleFormData.value.bank_soal_id) || null
})

// Rombel/Kelas yang aktif pada event ujian yang sedang dipilih
const currentEventClasses = computed(() => {
  if (!scheduleFormData.value.event_id) return classes.value
  const ev = events.value.find(e => e.id === scheduleFormData.value.event_id)
  if (!ev) return classes.value

  if (ev.target_class_ids && ev.target_class_ids.length > 0) {
    const idSet = new Set(ev.target_class_ids)
    return classes.value.filter(c => idSet.has(c.id))
  }
  if (ev.target_class_names && ev.target_class_names.length > 0) {
    const nameSet = new Set(ev.target_class_names)
    return classes.value.filter(c => nameSet.has(c.name))
  }
  return classes.value
})

// Bank soal yang sesuai dengan mapel yang dipilih di form modal (Hanya yang berstatus 'rilis')
const availableQuestionBanks = computed(() => {
  if (!scheduleFormData.value.subject_id) return []
  const selectedSub = subjects.value.find(s => s.id === scheduleFormData.value.subject_id)

  // Ambil jenjang tingkat (grade level) dari rombel yang sedang dicentang
  const selectedGradeLevels = new Set()
  if (scheduleFormData.value.class_ids && scheduleFormData.value.class_ids.length > 0) {
    scheduleFormData.value.class_ids.forEach(cid => {
      const cls = classes.value.find(c => c.id === cid)
      if (cls && cls.grade_level) selectedGradeLevels.add(Number(cls.grade_level))
    })
  }

  return questionBanks.value.filter(qb => {
    if (qb.status !== 'rilis') return false

    const matchSubject = qb.subject_id === scheduleFormData.value.subject_id ||
      (selectedSub && qb.subject_name?.toLowerCase() === selectedSub.name?.toLowerCase())
    if (!matchSubject) return false

    // Jika rombel target sudah dipilih dan bank soal memiliki penanda tingkat, filter sesuai tingkat rombel
    if (selectedGradeLevels.size > 0 && qb.grade_level) {
      return selectedGradeLevels.has(Number(qb.grade_level))
    }

    return true
  })
})

// Ringkasan Statistik
const statsSummary = computed(() => {
  const readyList = schedules.value.filter(s => readyEventIds.value.has(s.event_id))
  const total = readyList.length
  const todayStr = new Date().toISOString().split('T')[0]
  const todayCount = readyList.filter(s => s.exam_date === todayStr).length
  const activeCount = readyList.filter(s => s.status === 'active' || s.status === 'ongoing').length
  const linkedBankCount = readyList.filter(s => s.bank_soal_id).length
  return { total, todayCount, activeCount, linkedBankCount }
})

// Filter & Sort Data Jadwal
const filteredSchedules = computed(() => {
  let list = schedules.value.filter(s => {
    // ATURAN MUTLAK: Hanya jadwal dari event yang berstatus 'ready' yang boleh muncul di halaman ini!
    if (!readyEventIds.value.has(s.event_id)) {
      return false
    }

    // Filter Event
    if (selectedEventFilter.value !== 'all' && s.event_id !== selectedEventFilter.value) {
      return false
    }

    // Filter Mapel
    if (selectedSubjectFilter.value !== 'all' && s.subject_id !== selectedSubjectFilter.value) {
      return false
    }

    // Filter Tanggal
    if (selectedDateFilter.value && s.exam_date !== selectedDateFilter.value) {
      return false
    }

    // Pencarian
    const q = searchQuery.value.toLowerCase().trim()
    if (!q) return true
    return (
      s.subject_name?.toLowerCase().includes(q) ||
      s.subject_code?.toLowerCase().includes(q) ||
      s.event_title?.toLowerCase().includes(q) ||
      s.bank_soal_title?.toLowerCase().includes(q) ||
      s.exam_date?.includes(q)
    )
  })

  list.sort((a, b) => {
    let valA = a[sortColumn.value]
    let valB = b[sortColumn.value]

    if (valA === null || valA === undefined) valA = ''
    if (valB === null || valB === undefined) valB = ''

    if (typeof valA === 'string') valA = valA.toLowerCase()
    if (typeof valB === 'string') valB = valB.toLowerCase()

    if (valA < valB) return sortDirection.value === 'asc' ? -1 : 1
    if (valA > valB) return sortDirection.value === 'asc' ? 1 : -1
    return 0
  })

  return list
})

const totalPages = computed(() => {
  return Math.ceil(filteredSchedules.value.length / pageSize.value) || 1
})

const paginatedSchedules = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  return filteredSchedules.value.slice(start, start + pageSize.value)
})

const handleSort = (col) => {
  if (sortColumn.value === col) {
    sortDirection.value = sortDirection.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortColumn.value = col
    sortDirection.value = 'asc'
  }
}

// Helper deteksi urutan slot jam ujian
const getScheduleSlotInfo = (sched) => {
  const ord = sched.order_index || 1
  return { label: `Jam Ke-${ord}`, slot: ord }
}

// Format tanggal Indonesia
const formatIndoDate = (dateStr) => {
  if (!dateStr) return '-'
  try {
    const parts = dateStr.split('-')
    if (parts.length === 3) {
      const d = new Date(Number(parts[0]), Number(parts[1]) - 1, Number(parts[2]))
      return d.toLocaleDateString('id-ID', { weekday: 'long', day: 'numeric', month: 'short', year: 'numeric' })
    }
    return dateStr
  } catch {
    return dateStr
  }
}

// Modal Handlers: Tambah & Ubah Jadwal
const openCreateModal = () => {
  if (readyEvents.value.length === 0) {
    toastStore.warning(
      'Tidak Ada Kegiatan Ujian Aktif/Siap',
      'Jadwal ujian hanya dapat dibuat pada event yang berstatus Ready atau Berlangsung. Silakan buka menu Pusat Ujian dan aktifkan event terlebih dahulu.'
    )
    return
  }

  isEditingSchedule.value = false
  isReadOnlySchedule.value = false
  modalError.value = ''

  const defaultEvent = (selectedEventFilter.value !== 'all' && readyEventIds.value.has(selectedEventFilter.value))
    ? selectedEventFilter.value 
    : (readyEvents.value[0]?.id || '')

  const defaultSubject = subjects.value[0]?.id || ''
  const subObj = subjects.value.find(s => s.id === defaultSubject)

  scheduleFormData.value = {
    id: '',
    event_id: defaultEvent,
    subject_id: defaultSubject,
    class_ids: [],
    bank_soal_id: '',
    exam_date: new Date().toISOString().split('T')[0],
    order_index: 1,
    duration_minutes: 90,
    min_duration_minutes: 30,
    passing_grade: 75,
    mc_weight: 100,
    essay_weight: 0,
    randomize_questions: true,
    randomize_options: true,
    allow_student_review: false,
    instructions: 'Bacalah setiap soal dengan teliti dan periksa kembali jawaban sebelum mengakhiri ujian.'
  }

  // Pre-select rombel yang sesuai dengan jenjang tingkat mapel (e.g. Tingkat 7 -> 7A, 7B)
  if (subObj?.grade_level) {
    const matching = currentEventClasses.value.filter(c => c.grade_level === subObj.grade_level)
    if (matching.length > 0) {
      scheduleFormData.value.class_ids = matching.map(c => c.id)
    }
  }
  if (scheduleFormData.value.class_ids.length === 0 && currentEventClasses.value.length > 0) {
    scheduleFormData.value.class_ids = [currentEventClasses.value[0].id]
  }

  // Naskah bank soal dibiarkan kosong secara default (opsional / dipilih manual oleh admin)
  scheduleFormData.value.bank_soal_id = ''

  isScheduleModalOpen.value = true
}

const openEditModal = (sched, readOnly = false) => {
  isEditingSchedule.value = true
  isReadOnlySchedule.value = readOnly || sched.status === 'completed'
  modalError.value = ''
  scheduleFormData.value = {
    id: sched.id,
    event_id: sched.event_id,
    subject_id: sched.subject_id,
    class_ids: sched.target_class_ids ? [...sched.target_class_ids] : [],
    bank_soal_id: sched.bank_soal_id || '',
    exam_date: sched.exam_date,
    order_index: sched.order_index || 1,
    duration_minutes: sched.duration_minutes || 90,
    min_duration_minutes: sched.min_duration_minutes || 30,
    passing_grade: sched.passing_grade || 75,
    mc_weight: sched.mc_weight !== undefined ? sched.mc_weight : 100,
    essay_weight: sched.essay_weight !== undefined ? sched.essay_weight : 0,
    randomize_questions: Boolean(sched.randomize_questions),
    randomize_options: Boolean(sched.randomize_options),
    allow_student_review: Boolean(sched.allow_student_review),
    instructions: sched.instructions || ''
  }
  isScheduleModalOpen.value = true
}

// Handler saat event diubah di modal form
const handleEventChange = () => {
  if (!isEditingSchedule.value) {
    const subObj = subjects.value.find(s => s.id === scheduleFormData.value.subject_id)
    if (subObj?.grade_level) {
      const matching = currentEventClasses.value.filter(c => c.grade_level === subObj.grade_level)
      scheduleFormData.value.class_ids = matching.map(c => c.id)
    } else if (currentEventClasses.value.length > 0) {
      scheduleFormData.value.class_ids = [currentEventClasses.value[0].id]
    }
  }
}

// Handler saat subject diubah di modal form
const handleSubjectChange = () => {
  // Kosongkan pilihan bank soal saat ganti mapel agar tidak terisi otomatis
  scheduleFormData.value.bank_soal_id = ''

  // Auto-pilih rombel sesuai tingkat mapel yang dipilih (jika ada)
  const subObj = subjects.value.find(s => s.id === scheduleFormData.value.subject_id)
  if (subObj?.grade_level) {
    const matching = currentEventClasses.value.filter(c => c.grade_level === subObj.grade_level)
    if (matching.length > 0) {
      scheduleFormData.value.class_ids = matching.map(c => c.id)
    }
  }
}

// Watcher rombel target: jika bank soal yang dipilih tidak lagi cocok dengan rombel yang dipilih, kosongkan pilihan
watch(() => scheduleFormData.value.class_ids, () => {
  if (scheduleFormData.value.bank_soal_id) {
    const stillValid = availableQuestionBanks.value.some(qb => qb.id === scheduleFormData.value.bank_soal_id)
    if (!stillValid) {
      scheduleFormData.value.bank_soal_id = ''
    }
  }
}, { deep: true })

// Helper seleksi rombel sasaran
const selectAllClasses = () => {
  scheduleFormData.value.class_ids = currentEventClasses.value.map(c => c.id)
}
const deselectAllClasses = () => {
  scheduleFormData.value.class_ids = []
}

// Simpan Jadwal Ujian (Tanpa Input Jam Mulai/Selesai)
const handleSaveSchedule = async () => {
  if (isReadOnlySchedule.value) {
    isScheduleModalOpen.value = false
    return
  }
  if (!scheduleFormData.value.event_id || !readyEventIds.value.has(scheduleFormData.value.event_id)) {
    modalError.value = 'Event Ujian wajib dipilih dan harus berstatus Ready atau Berlangsung di Pusat Ujian.'
    return
  }
  if (!scheduleFormData.value.subject_id) {
    modalError.value = 'Mata Pelajaran wajib dipilih.'
    return
  }
  if (!scheduleFormData.value.class_ids || scheduleFormData.value.class_ids.length === 0) {
    modalError.value = 'Wajib memilih minimal 1 rombel / kelas sasaran ujian.'
    return
  }
  if (!scheduleFormData.value.exam_date) {
    modalError.value = 'Tanggal pelaksanaan wajib diisi.'
    return
  }
  if (Number(scheduleFormData.value.duration_minutes) <= 0) {
    modalError.value = 'Durasi ujian harus lebih besar dari 0 menit.'
    return
  }

  isSubmitting.value = true
  modalError.value = ''
  try {
    const durMin = Number(scheduleFormData.value.duration_minutes) || 90

    const payload = {
      event_id: scheduleFormData.value.event_id,
      subject_id: scheduleFormData.value.subject_id,
      class_ids: scheduleFormData.value.class_ids,
      bank_soal_id: scheduleFormData.value.bank_soal_id ? scheduleFormData.value.bank_soal_id : null,
      exam_date: scheduleFormData.value.exam_date,
      order_index: Number(scheduleFormData.value.order_index) || 1,
      duration_minutes: durMin,
      min_duration_minutes: Number(scheduleFormData.value.min_duration_minutes) || 30,
      passing_grade: Number(scheduleFormData.value.passing_grade) || 75,
      mc_weight: selectedBankSoalInfo.value ? (Number(selectedBankSoalInfo.value.mc_weight) || 100) : (Number(scheduleFormData.value.mc_weight) || 100),
      essay_weight: selectedBankSoalInfo.value ? (Number(selectedBankSoalInfo.value.essay_weight) || 0) : (Number(scheduleFormData.value.essay_weight) || 0),
      randomize_questions: scheduleFormData.value.randomize_questions,
      randomize_options: scheduleFormData.value.randomize_options,
      allow_student_review: scheduleFormData.value.allow_student_review,
      instructions: scheduleFormData.value.instructions ? scheduleFormData.value.instructions.trim() : null
    }

    if (isEditingSchedule.value) {
      await examCenterApi.updateSchedule(scheduleFormData.value.id, payload)
      toastStore.success('Jadwal Diperbarui', 'Jadwal ujian mata pelajaran berhasil diperbarui.')
    } else {
      await examCenterApi.createSchedule(scheduleFormData.value.event_id, payload)
      toastStore.success('Jadwal Dibuat', 'Jadwal ujian mata pelajaran baru berhasil ditambahkan.')
    }

    isScheduleModalOpen.value = false
    await fetchInitialData()
  } catch (err) {
    console.error('Gagal menyimpan jadwal ujian:', err)
    modalError.value = err.response?.data?.message || 'Terjadi kesalahan sistem saat menyimpan jadwal ujian.'
  } finally {
    isSubmitting.value = false
  }
}

// =========================================================================
// FITUR: Penataan Urutan Jam Ujian per Sesi (Multi-Mapel per Sesi)
// =========================================================================
const eventSchedulesByDate = computed(() => {
  if (!selectedSlotEventId.value) return {}
  const list = schedules.value.filter(s => s.event_id === selectedSlotEventId.value)
  const groups = {}
  list.forEach(sc => {
    if (!groups[sc.exam_date]) groups[sc.exam_date] = []
    groups[sc.exam_date].push(sc)
  })
  return groups
})

const sortedSlotDates = computed(() => {
  return Object.keys(eventSchedulesByDate.value).sort()
})

const openSlotOrderingModal = () => {
  if (readyEvents.value.length === 0) {
    toastStore.warning(
      'Tidak Ada Event Ready',
      'Penataan urutan jam ujian hanya dapat dilakukan untuk event yang berstatus Ready.'
    )
    return
  }

  selectedSlotEventId.value = (selectedEventFilter.value !== 'all' && readyEventIds.value.has(selectedEventFilter.value))
    ? selectedEventFilter.value
    : (readyEvents.value[0]?.id || '')

  const drafts = {}
  schedules.value.forEach(sc => {
    drafts[sc.id] = sc.order_index || 1
  })
  slotOrderDraft.value = drafts
  isSlotOrderingModalOpen.value = true
}

const handleSaveSlotOrders = async () => {
  isSavingSlots.value = true
  try {
    const targetSchedules = schedules.value.filter(s => s.event_id === selectedSlotEventId.value)
    const updatePromises = []

    for (const sc of targetSchedules) {
      if (sc.status === 'completed') continue
      const newOrder = Number(slotOrderDraft.value[sc.id] || 1)

      if (sc.order_index !== newOrder) {
        const payload = {
          event_id: sc.event_id,
          subject_id: sc.subject_id,
          bank_soal_id: sc.bank_soal_id || null,
          exam_date: sc.exam_date,
          order_index: newOrder,
          duration_minutes: sc.duration_minutes || 90,
          min_duration_minutes: sc.min_duration_minutes || 30,
          passing_grade: sc.passing_grade || 75,
          mc_weight: sc.mc_weight !== undefined ? sc.mc_weight : 100,
          essay_weight: sc.essay_weight !== undefined ? sc.essay_weight : 0,
          randomize_questions: sc.randomize_questions,
          randomize_options: sc.randomize_options,
          allow_student_review: sc.allow_student_review,
          status: sc.status || 'scheduled',
          instructions: sc.instructions || null
        }
        updatePromises.push(examCenterApi.updateSchedule(sc.id, payload))
      }
    }

    if (updatePromises.length > 0) {
      await Promise.all(updatePromises)
      toastStore.success('Urutan Ujian Tersimpan', `${updatePromises.length} jadwal mapel berhasil disesuaikan urutannya.`)
      await fetchInitialData()
    } else {
      toastStore.info('Tidak Ada Perubahan', 'Urutan ujian tidak mengalami perubahan.')
    }

    isSlotOrderingModalOpen.value = false
  } catch (err) {
    console.error('Gagal menyimpan penataan urutan ujian:', err)
    toastStore.error('Gagal Menyimpan', err.response?.data?.message || 'Terjadi kesalahan sistem saat menyimpan urutan ujian.')
  } finally {
    isSavingSlots.value = false
  }
}

const handleDeleteSchedule = async (sched) => {
  if (sched.status === 'completed' && sched.started_students_count > 0) {
    toastStore.warning(
      'Tidak Dapat Dihapus',
      `Jadwal ujian ini telah dikerjakan oleh ${sched.started_students_count} siswa dan tidak dapat dihapus demi integritas data dan riwayat nilai CBT.`
    )
    return
  }

  let confirmMessage = `Apakah Anda yakin ingin menghapus jadwal ujian "${sched.subject_name}" pada tanggal ${formatIndoDate(sched.exam_date)}?`
  if (sched.status === 'completed') {
    confirmMessage = `Jadwal ujian "${sched.subject_name}" berstatus Selesai, namun belum pernah dikerjakan oleh siswa manapun (0 peserta). Apakah Anda yakin ingin menghapus jadwal pengujian ini secara permanen?`
  }

  const confirmed = await confirmStore.ask({
    title: 'Hapus Jadwal Ujian',
    message: confirmMessage,
    confirmText: 'Hapus Jadwal',
    confirmVariant: 'danger'
  })

  if (!confirmed) return

  try {
    await examCenterApi.deleteSchedule(sched.id)
    toastStore.success('Jadwal Terhapus', 'Jadwal ujian berhasil dihapus.')
    await fetchInitialData()
  } catch (err) {
    console.error('Gagal menghapus jadwal ujian:', err)
    toastStore.error('Gagal Menghapus', err.response?.data?.errors || err.response?.data?.message || 'Jadwal ini mungkin sedang berlangsung atau memiliki riwayat jawaban siswa.')
  }
}
</script>

<template>
  <AdminLayout>
    <div class="space-y-5">

      <!-- Header & Aksi Utama -->
      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pb-2 border-b border-brand-border">
        <div>
          <h2 class="text-xl font-bold text-brand-dark">Jadwal Ujian CBT</h2>
          <p class="text-xs text-brand-muted mt-0.5">
            Pengaturan jadwal pelaksanaan mata pelajaran, alokasi naskah bank soal, dan durasi ujian siswa.
          </p>
        </div>
        <div class="flex items-center gap-2">
          <button
            @click="openSlotOrderingModal"
            class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-md border border-brand-border bg-white text-brand-dark text-xs font-semibold hover:bg-brand-cream transition-colors cursor-pointer shadow-xs"
            title="Atur urutan kemunculan mata pelajaran pada sesi ujian"
          >
            <Clock class="w-3.5 h-3.5 text-brand-primary" />
            <span>Atur Urutan Ujian</span>
          </button>
          <button
            @click="openCreateModal"
            class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark transition-colors shadow-xs cursor-pointer"
          >
            <Plus class="w-3.5 h-3.5" />
            <span>Tambah Jadwal Baru</span>
          </button>
        </div>
      </div>

      <!-- Container DataTable Jadwal -->
      <div class="bg-brand-surface rounded-lg border border-brand-border overflow-hidden shadow-xs">
        
        <!-- Toolbar Kontrol: Filter Event, Mapel, Tanggal & Pencarian -->
        <div class="p-3.5 border-b border-brand-border flex flex-col md:flex-row md:items-center justify-between gap-3 bg-brand-cream/30 text-xs">
          <div class="flex flex-wrap items-center gap-2.5">
            <!-- Pilihan Jumlah Baris -->
            <div class="flex items-center gap-1.5 text-brand-muted">
              <span>Baris:</span>
              <select
                v-model.number="pageSize"
                class="px-2 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
              >
                <option :value="5">5</option>
                <option :value="10">10</option>
                <option :value="25">25</option>
                <option :value="50">50</option>
              </select>
            </div>

            <!-- Filter Event Ujian (Hanya Ready) -->
            <div class="flex items-center gap-1.5 text-brand-muted">
              <span>Event:</span>
              <select
                v-model="selectedEventFilter"
                class="px-2.5 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none max-w-[200px] truncate"
              >
                <option value="all">Semua Kegiatan Ujian</option>
                <option v-for="ev in readyEvents" :key="ev.id" :value="ev.id">
                  {{ ev.title }} ({{ ev.status === 'completed' ? 'Selesai' : 'Aktif' }})
                </option>
              </select>
            </div>

            <!-- Filter Mata Pelajaran -->
            <div class="flex items-center gap-1.5 text-brand-muted">
              <span>Mapel:</span>
              <select
                v-model="selectedSubjectFilter"
                class="px-2.5 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none max-w-[170px] truncate"
              >
                <option value="all">Semua Mapel</option>
                <option v-for="sb in subjects" :key="sb.id" :value="sb.id">{{ sb.name }}</option>
              </select>
            </div>

            <!-- Filter Tanggal -->
            <div class="flex items-center gap-1.5 text-brand-muted">
              <span>Tgl:</span>
              <input 
                type="date" 
                v-model="selectedDateFilter"
                class="px-2 py-0.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none font-mono"
              >
              <button 
                v-if="selectedDateFilter" 
                @click="selectedDateFilter = ''" 
                class="text-brand-muted hover:text-brand-dark text-[11px] underline cursor-pointer"
                title="Hapus filter tanggal"
              >
                Reset
              </button>
            </div>
          </div>

          <!-- Input Pencarian -->
          <div class="relative w-full md:w-64">
            <span class="absolute inset-y-0 left-0 flex items-center pl-2.5 text-brand-muted pointer-events-none">
              <Search class="w-3.5 h-3.5" />
            </span>
            <input
              type="text"
              v-model="searchQuery"
              placeholder="Cari mapel, event, atau soal..."
              class="w-full pl-8 pr-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none placeholder:text-brand-muted/70"
            />
          </div>
        </div>

        <!-- Tabel Data Jadwal Ujian -->
        <div class="overflow-x-auto w-full">
          <table class="min-w-[760px] w-full text-left text-xs border-collapse">
            <thead class="bg-brand-cream/70 border-b border-brand-border text-brand-muted text-[11px] font-bold whitespace-nowrap">
              <tr>
                <th class="p-3 w-12 text-center">No</th>
                <th @click="handleSort('exam_date')" class="p-3 cursor-pointer select-none hover:text-brand-dark transition-colors">
                  <div class="flex items-center gap-1">
                    <span>Tanggal & Waktu</span>
                    <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                  </div>
                </th>
                <th @click="handleSort('subject_name')" class="p-3 cursor-pointer select-none hover:text-brand-dark transition-colors">
                  <div class="flex items-center gap-1">
                    <span>Mata Pelajaran</span>
                    <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                  </div>
                </th>
                <th class="p-3">Naskah Bank Soal</th>
                <th class="p-3 text-center">KKM & Durasi</th>
                <th class="p-3 text-center">Status</th>
                <th class="p-3 text-right">Aksi</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-brand-border">
              <tr v-if="isLoading">
                <td colspan="7" class="p-8 text-center text-brand-muted">
                  Memuat data jadwal ujian...
                </td>
              </tr>
              <tr v-else-if="filteredSchedules.length === 0">
                <td colspan="7" class="p-8 text-center text-brand-muted text-xs">
                  <div v-if="readyEvents.length === 0" class="max-w-md mx-auto space-y-2.5">
                    <p class="font-bold text-sm text-brand-dark">Tidak Ada Kegiatan Ujian Berstatus Aktif / Siap</p>
                    <p class="text-brand-muted leading-relaxed">
                      Jadwal ujian hanya dapat dibuat dan ditampilkan untuk event yang berstatus <strong>Ready (Siap Digunakan)</strong> atau <strong>Berlangsung (Ongoing)</strong> di Pusat Ujian.
                    </p>
                    <div>
                      <router-link
                        to="/admin/exam-center"
                        class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark transition-colors"
                      >
                        Buka Pusat Ujian & Set Status Ready
                      </router-link>
                    </div>
                  </div>
                  <span v-else-if="searchQuery || selectedEventFilter !== 'all' || selectedSubjectFilter !== 'all' || selectedDateFilter">
                    Tidak ada jadwal ujian yang cocok dengan kriteria filter atau pencarian.
                  </span>
                  <span v-else>
                    Belum ada jadwal ujian untuk event berstatus Ready. Silakan klik "Tambah Jadwal Baru".
                  </span>
                </td>
              </tr>
              <tr
                v-for="(sched, idx) in paginatedSchedules"
                :key="sched.id"
                class="hover:bg-brand-cream/30 transition-colors whitespace-nowrap"
              >
                <!-- Nomor -->
                <td class="p-3 text-center font-mono text-brand-muted">
                  {{ ((currentPage - 1) * pageSize) + idx + 1 }}
                </td>

                <!-- Tanggal & Jam Sesi -->
                <td class="p-3">
                  <div class="font-bold text-brand-dark flex items-center gap-1.5">
                    <CalendarDays class="w-3.5 h-3.5 text-brand-primary" />
                    <span>{{ sched.exam_date }}</span>
                  </div>
                  <div class="flex items-center gap-1.5 mt-0.5 text-[11px] text-brand-muted">
                    <span class="font-semibold text-brand-dark bg-brand-cream/80 px-1.5 py-0.2 rounded border border-brand-border/70 text-[10px]">
                      {{ getScheduleSlotInfo(sched).label }}
                    </span>
                    <span class="text-[10px] text-brand-muted font-medium">Durasi {{ sched.duration_minutes }}m</span>
                  </div>
                </td>

                <!-- Mata Pelajaran & Event Induk -->
                <td class="p-3">
                  <div class="font-semibold text-brand-dark">{{ sched.subject_name }}</div>
                </td>

                <!-- Naskah Bank Soal -->
                <td class="p-3">
                  <div v-if="sched.bank_soal_id" class="space-y-0.5">
                    <p class="font-semibold text-brand-dark text-xs truncate max-w-xs" :title="sched.bank_soal_title">
                      {{ sched.bank_soal_title }}
                    </p>
                    <p class="text-[11px] text-brand-muted">
                      {{ sched.bank_soal_total_questions }} Soal ({{ sched.bank_soal_essay_questions || 0 }} Esai) • Bobot: {{ sched.mc_weight || 100 }}% PG / {{ sched.essay_weight || 0 }}% Esai
                    </p>
                  </div>
                  <span v-else class="text-[11px] text-amber-700 italic">
                    Belum ditautkan bank soal
                  </span>
                </td>

                <!-- KKM & Durasi -->
                <td class="p-3 text-center text-xs">
                  <span class="font-bold text-brand-dark">KKM {{ sched.passing_grade }}</span>
                  <span class="text-[11px] text-brand-muted block font-sans">{{ sched.duration_minutes }}m (Min {{ sched.min_duration_minutes || 30 }}m)</span>
                </td>

                <!-- Status -->
                <td class="p-3 text-center">
                  <div class="inline-flex items-center gap-1.5">
                    <span
                      class="w-2 h-2 rounded-full shrink-0"
                      :class="sched.status === 'active' || sched.status === 'ongoing' ? 'bg-emerald-500 animate-pulse' : (sched.status === 'completed' ? 'bg-blue-500' : 'bg-amber-500')"
                    ></span>
                    <span class="text-xs font-semibold text-brand-dark">
                      {{ sched.status === 'active' || sched.status === 'ongoing' ? 'Berlangsung' : (sched.status === 'completed' ? 'Selesai' : 'Terjadwal') }}
                    </span>
                  </div>
                </td>

                <!-- Aksi -->
                <td class="p-3 text-right">
                  <div class="inline-flex items-center gap-1 justify-end">
                    <button
                      v-if="sched.status === 'completed'"
                      type="button"
                      @click="openEditModal(sched, true)"
                      title="Lihat Detail Jadwal (Read-Only)"
                      class="p-1.5 rounded text-blue-700 hover:bg-blue-50 cursor-pointer transition-colors"
                    >
                      <Eye class="w-3.5 h-3.5" />
                    </button>
                    <button
                      v-else
                      type="button"
                      @click="openEditModal(sched, false)"
                      title="Edit Jadwal"
                      class="p-1.5 rounded text-brand-primary hover:bg-brand-cream cursor-pointer transition-colors"
                    >
                      <Edit3 class="w-3.5 h-3.5" />
                    </button>

                    <!-- Tombol Hapus -->
                    <span
                      v-if="sched.status === 'completed' && sched.started_students_count > 0"
                      class="p-1.5 rounded text-slate-300 cursor-not-allowed"
                      :title="`Jadwal telah dikerjakan oleh ${sched.started_students_count} siswa dan tidak dapat dihapus demi integritas data CBT`"
                    >
                      <Trash2 class="w-3.5 h-3.5" />
                    </span>
                    <button
                      v-else
                      type="button"
                      @click="handleDeleteSchedule(sched)"
                      :title="sched.status === 'completed' ? 'Hapus Jadwal (0 Siswa Mengerjakan)' : 'Hapus Jadwal'"
                      class="p-1.5 rounded text-red-600 hover:bg-red-50 cursor-pointer transition-colors"
                    >
                      <Trash2 class="w-3.5 h-3.5" />
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- Footer Pagination -->
        <div class="p-3.5 border-t border-brand-border bg-brand-cream/30 flex flex-col sm:flex-row items-center justify-between gap-2 text-xs">
          <p class="text-brand-muted">
            {{ filteredSchedules.length === 0
              ? 'Menampilkan 0 jadwal'
              : `Menampilkan ${((currentPage - 1) * pageSize) + 1} sampai ${Math.min(currentPage * pageSize, filteredSchedules.length)} dari ${filteredSchedules.length} jadwal`
            }}
          </p>

          <div v-if="totalPages > 1" class="flex items-center gap-1">
            <button
              type="button"
              @click="currentPage--"
              :disabled="currentPage <= 1"
              class="px-2.5 py-1 rounded border border-brand-border bg-white text-xs disabled:opacity-50 cursor-pointer"
            >
              Sebelumnya
            </button>
            <button
              v-for="p in totalPages"
              :key="p"
              type="button"
              @click="currentPage = p"
              :class="[
                'px-2.5 py-1 rounded text-xs font-semibold cursor-pointer',
                currentPage === p ? 'bg-brand-primary text-white font-bold' : 'border border-brand-border bg-white text-brand-dark hover:bg-brand-cream'
              ]"
            >
              {{ p }}
            </button>
            <button
              type="button"
              @click="currentPage++"
              :disabled="currentPage >= totalPages"
              class="px-2.5 py-1 rounded border border-brand-border bg-white text-xs disabled:opacity-50 cursor-pointer"
            >
              Selanjutnya
            </button>
          </div>
        </div>

      </div>

    </div>

    <!-- MODAL: Tambah / Edit Jadwal Ujian -->
    <BaseModal
      :isOpen="isScheduleModalOpen"
      :title="isReadOnlySchedule ? 'Detail Jadwal Ujian (Selesai)' : (isEditingSchedule ? 'Ubah Jadwal Ujian' : 'Tambah Jadwal Ujian Baru')"
      :subtitle="isReadOnlySchedule ? 'Jadwal telah selesai dilaksanakan. Konfigurasi waktu dan rombel terkunci (Mode Baca).' : 'Konfigurasi waktu pelaksanaan mata pelajaran dan bank soal CBT'"
      maxWidth="max-w-xl"
      @close="isScheduleModalOpen = false"
    >
      <!-- Banner Mode Read-Only jika jadwal selesai -->
      <div v-if="isReadOnlySchedule" class="mb-3.5 p-2.5 rounded-md bg-blue-50 border border-blue-200 text-blue-900 text-xs flex items-center gap-2">
        <Lock class="w-4 h-4 shrink-0 text-blue-600" />
        <span>Jadwal ujian ini telah selesai dilaksanakan. Seluruh konfigurasi waktu, rombel, dan opsi integritas terkunci dalam <strong>Mode Baca (Read-Only)</strong>.</span>
      </div>

      <div v-if="modalError" class="mb-3.5 p-2.5 rounded-md bg-red-50 border border-red-200 text-red-800 text-xs flex items-center gap-2">
        <AlertCircle class="w-4 h-4 shrink-0 text-red-600" />
        <span>{{ modalError }}</span>
      </div>

      <form id="scheduleForm" @submit.prevent="handleSaveSchedule" class="space-y-3.5 text-xs">
        
        <!-- Pilihan Event Ujian Induk (Hanya Status Ready) -->
        <div>
          <label class="block font-semibold text-brand-dark mb-1">
            Kegiatan Event Ujian <span class="text-red-500">*</span>
          </label>
          <select
            v-model="scheduleFormData.event_id"
            @change="handleEventChange"
            :disabled="isReadOnlySchedule"
            required
            class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white focus:outline-none focus:ring-1 focus:ring-brand-primary disabled:bg-slate-50 disabled:text-slate-500 disabled:cursor-not-allowed"
          >
            <option value="" disabled>-- Pilih Event Ujian (Status Ready) --</option>
            <option v-for="ev in readyEvents" :key="ev.id" :value="ev.id">{{ ev.title }} ({{ ev.academic_year_name }})</option>
          </select>
          <p v-if="readyEvents.length === 0" class="text-[11px] text-amber-700 mt-1">
            Belum ada event ujian berstatus Ready. Silakan ubah status event menjadi Ready di Pusat Ujian terlebih dahulu.
          </p>
        </div>

        <!-- Mata Pelajaran & Naskah Bank Soal -->
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <div>
            <label class="block font-semibold text-brand-dark mb-1">
              Mata Pelajaran <span class="text-red-500">*</span>
            </label>
            <select
              v-model="scheduleFormData.subject_id"
              @change="handleSubjectChange"
              :disabled="isReadOnlySchedule"
              required
              class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white focus:outline-none focus:ring-1 focus:ring-brand-primary disabled:bg-slate-50 disabled:text-slate-500 disabled:cursor-not-allowed"
            >
              <option value="" disabled>-- Pilih Mata Pelajaran --</option>
              <option v-for="sb in subjects" :key="sb.id" :value="sb.id">{{ sb.name }} ({{ sb.code }})</option>
            </select>
          </div>

          <div>
            <label class="block font-semibold text-brand-dark mb-1">
              Naskah Bank Soal
            </label>
            <select
              v-model="scheduleFormData.bank_soal_id"
              :disabled="isReadOnlySchedule"
              class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white focus:outline-none focus:ring-1 focus:ring-brand-primary disabled:bg-slate-50 disabled:text-slate-500 disabled:cursor-not-allowed"
            >
              <option value="">-- Pilih Naskah Soal (Opsional) --</option>
              <option v-for="qb in availableQuestionBanks" :key="qb.id" :value="qb.id">
                {{ qb.title }} ({{ qb.grade_level ? 'Tingkat ' + qb.grade_level + ' • ' : '' }}{{ qb.total_questions || 0 }} Soal • {{ qb.mc_weight ?? 100 }}% PG / {{ qb.essay_weight ?? 0 }}% Esai)
              </option>
            </select>
            <div v-if="selectedBankSoalInfo" class="mt-1.5 p-2 rounded bg-indigo-50/70 border border-indigo-200 text-[11px] text-indigo-900 flex items-center justify-between">
              <span>Bobot Nilai (Terikat pada Bank Soal):</span>
              <strong class="font-mono font-bold">{{ selectedBankSoalInfo.mc_weight ?? 100 }}% PG / {{ selectedBankSoalInfo.essay_weight ?? 0 }}% Esai</strong>
            </div>
            <p v-else-if="availableQuestionBanks.length === 0" class="text-[11px] text-amber-700 mt-1">
              Belum ada bank soal rilis untuk mata pelajaran/tingkat ini (opsional, dapat dikaitkan nanti).
            </p>
          </div>
        </div>

        <!-- Rombel / Kelas Sasaran Ujian -->
        <div class="p-3 bg-brand-cream/40 rounded-md border border-brand-border space-y-2">
          <div class="flex items-center justify-between">
            <label class="block font-semibold text-brand-dark text-xs">
              Rombel / Kelas Sasaran <span class="text-red-500">*</span>
            </label>
            <div v-if="!isReadOnlySchedule" class="flex items-center gap-2 text-[11px]">
              <button
                type="button"
                @click="selectAllClasses"
                class="text-brand-primary hover:underline font-semibold cursor-pointer"
              >
                Pilih Semua
              </button>
              <span class="text-brand-border">|</span>
              <button
                type="button"
                @click="deselectAllClasses"
                class="text-brand-muted hover:text-brand-dark cursor-pointer"
              >
                Reset
              </button>
            </div>
          </div>

          <div v-if="currentEventClasses.length > 0" class="grid grid-cols-2 sm:grid-cols-3 gap-2">
            <label
              v-for="cls in currentEventClasses"
              :key="cls.id"
              class="flex items-center gap-2 p-2 rounded border transition-colors select-none text-xs"
              :class="[
                scheduleFormData.class_ids.includes(cls.id) ? 'bg-brand-primary/10 border-brand-primary text-brand-primary font-semibold' : 'bg-white border-brand-border text-brand-dark',
                isReadOnlySchedule ? 'cursor-default opacity-85' : 'cursor-pointer hover:bg-brand-cream/50'
              ]"
            >
              <input
                type="checkbox"
                :value="cls.id"
                :disabled="isReadOnlySchedule"
                v-model="scheduleFormData.class_ids"
                class="rounded text-brand-primary focus:ring-brand-primary h-3.5 w-3.5 disabled:cursor-not-allowed"
              />
              <span class="truncate">{{ cls.name }}</span>
              <span class="ml-auto text-[10px] px-1.5 py-0.2 rounded bg-brand-cream text-brand-muted font-normal border border-brand-border">
                Tkt {{ cls.grade_level }}
              </span>
            </label>
          </div>
          <div v-else class="text-xs text-brand-muted italic py-1">
            Tidak ada rombel yang terdaftar pada event ini.
          </div>
          <p v-if="scheduleFormData.class_ids.length === 0" class="text-[11px] text-amber-700">
            Wajib memilih minimal 1 rombel sasaran yang akan mengikuti ujian ini.
          </p>
        </div>

        <!-- Tanggal Pelaksanaan & KKM -->
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <div>
            <label class="block font-semibold text-brand-dark mb-1">
              Tanggal Pelaksanaan Ujian <span class="text-red-500">*</span>
            </label>
            <input
              type="date"
              v-model="scheduleFormData.exam_date"
              :disabled="isReadOnlySchedule"
              required
              class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white focus:outline-none focus:ring-1 focus:ring-brand-primary font-mono text-xs disabled:bg-slate-50 disabled:text-slate-500 disabled:cursor-not-allowed"
            >
          </div>

          <div>
            <label class="block font-semibold text-brand-dark mb-1">
              KKM / Nilai Minimal
            </label>
            <input
              type="number"
              v-model.number="scheduleFormData.passing_grade"
              :disabled="isReadOnlySchedule"
              min="0"
              max="100"
              step="0.5"
              class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white focus:outline-none focus:ring-1 focus:ring-brand-primary font-mono text-xs disabled:bg-slate-50 disabled:text-slate-500 disabled:cursor-not-allowed"
            >
          </div>
        </div>

        <!-- Durasi & Minimal Pengerjaan (Tanpa Input Jam Mulai/Selesai) -->
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <div>
            <label class="block font-semibold text-brand-dark mb-1">
              Durasi Ujian (Menit) <span class="text-red-500">*</span>
            </label>
            <div class="space-y-1.5">
              <input
                type="number"
                v-model.number="scheduleFormData.duration_minutes"
                :disabled="isReadOnlySchedule"
                required
                min="5"
                max="360"
                class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white focus:outline-none focus:ring-1 focus:ring-brand-primary font-mono text-xs disabled:bg-slate-50 disabled:text-slate-500 disabled:cursor-not-allowed"
              >
              <div v-if="!isReadOnlySchedule" class="flex items-center gap-1.5">
                <button
                  v-for="preset in [60, 90, 120]"
                  :key="preset"
                  type="button"
                  @click="scheduleFormData.duration_minutes = preset"
                  :class="scheduleFormData.duration_minutes === preset ? 'bg-brand-primary text-white font-bold' : 'bg-brand-cream text-brand-muted hover:text-brand-dark border border-brand-border'"
                  class="px-2 py-0.5 rounded text-[11px] font-mono cursor-pointer transition-colors"
                >
                  {{ preset }}m
                </button>
              </div>
            </div>
          </div>

          <div>
            <label class="block font-semibold text-brand-dark mb-1">
              Min. Pengerjaan (Menit)
            </label>
            <div class="space-y-1.5">
              <input
                type="number"
                v-model.number="scheduleFormData.min_duration_minutes"
                :disabled="isReadOnlySchedule"
                min="0"
                :max="scheduleFormData.duration_minutes"
                class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white focus:outline-none focus:ring-1 focus:ring-brand-primary font-mono text-xs disabled:bg-slate-50 disabled:text-slate-500 disabled:cursor-not-allowed"
              >
              <span class="text-[10px] text-brand-muted block">Batas pengerjaan sebelum siswa dapat submit</span>
            </div>
          </div>
        </div>

        <!-- Opsi Integritas CBT -->
        <div class="p-3 bg-brand-cream/50 rounded-md border border-brand-border space-y-2">
          <span class="block font-bold text-brand-dark text-[11px] uppercase tracking-wider">Pengaturan Integritas CBT</span>
          <div class="grid grid-cols-1 sm:grid-cols-3 gap-2">
            <label class="inline-flex items-center gap-1.5 select-none" :class="isReadOnlySchedule ? 'cursor-default opacity-85' : 'cursor-pointer'">
              <input type="checkbox" v-model="scheduleFormData.randomize_questions" :disabled="isReadOnlySchedule" class="rounded text-brand-primary disabled:cursor-not-allowed">
              <span class="text-brand-dark">Acak Butir Soal</span>
            </label>
            <label class="inline-flex items-center gap-1.5 select-none" :class="isReadOnlySchedule ? 'cursor-default opacity-85' : 'cursor-pointer'">
              <input type="checkbox" v-model="scheduleFormData.randomize_options" :disabled="isReadOnlySchedule" class="rounded text-brand-primary disabled:cursor-not-allowed">
              <span class="text-brand-dark">Acak Opsi Pilihan</span>
            </label>
            <label class="inline-flex items-center gap-1.5 select-none" :class="isReadOnlySchedule ? 'cursor-default opacity-85' : 'cursor-pointer'">
              <input type="checkbox" v-model="scheduleFormData.allow_student_review" :disabled="isReadOnlySchedule" class="rounded text-brand-primary disabled:cursor-not-allowed">
              <span class="text-brand-dark">Izinkan Review Hasil</span>
            </label>
          </div>
        </div>

        <!-- Petunjuk Pengerjaan -->
        <div>
          <label class="block font-semibold text-brand-dark mb-1">Petunjuk Pengerjaan Ujian</label>
          <textarea
            v-model="scheduleFormData.instructions"
            :disabled="isReadOnlySchedule"
            rows="2"
            placeholder="Petunjuk khusus yang tampil di layar siswa sebelum memulai ujian..."
            class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white focus:outline-none focus:ring-1 focus:ring-brand-primary resize-none disabled:bg-slate-50 disabled:text-slate-500 disabled:cursor-not-allowed"
          ></textarea>
        </div>
      </form>

      <template #footer>
        <button
          v-if="isReadOnlySchedule"
          type="button"
          @click="isScheduleModalOpen = false"
          class="px-4 py-1.5 rounded-md bg-slate-700 text-white text-xs font-semibold hover:bg-slate-800 cursor-pointer shadow-xs"
        >
          Tutup
        </button>
        <template v-else>
          <button
            type="button"
            @click="isScheduleModalOpen = false"
            class="px-3.5 py-1.5 rounded-md border border-brand-border text-xs font-semibold text-brand-dark hover:bg-brand-cream cursor-pointer"
          >
            Batal
          </button>
          <button
            type="submit"
            form="scheduleForm"
            :disabled="isSubmitting"
            class="px-4 py-1.5 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark disabled:opacity-50 cursor-pointer shadow-xs inline-flex items-center gap-2"
          >
            <span>{{ isSubmitting ? 'Menyimpan...' : (isEditingSchedule ? 'Simpan Perubahan' : 'Tambah Jadwal') }}</span>
          </button>
        </template>
      </template>
    </BaseModal>

    <!-- MODAL: Penataan Urutan Jam Ujian per Sesi (Multi-Mapel per Sesi) -->
    <BaseModal
      :isOpen="isSlotOrderingModalOpen"
      title="Penataan Urutan Mata Pelajaran per Sesi"
      subtitle="Tentukan urutan kemunculan mata pelajaran saat sesi ujian berlangsung"
      maxWidth="max-w-2xl"
      @close="isSlotOrderingModalOpen = false"
    >
      <div class="space-y-4 text-xs">
        
        <!-- Pilihan Event Ujian -->
        <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-2 p-3 rounded-lg bg-brand-cream/30 border border-brand-border">
          <label class="font-semibold text-brand-dark shrink-0">Kegiatan Event Ujian:</label>
          <select
            v-model="selectedSlotEventId"
            class="px-3 py-1.5 rounded-md border border-brand-border bg-white text-xs font-semibold text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
          >
            <option v-for="ev in readyEvents" :key="ev.id" :value="ev.id">
              {{ ev.title }} ({{ ev.academic_year_name || '' }})
            </option>
          </select>
        </div>

        <!-- Daftar Mapel Terkelompok Berdasarkan Tanggal -->
        <div v-if="sortedSlotDates.length === 0" class="p-8 text-center text-brand-muted border border-dashed border-brand-border rounded-lg">
          Belum ada jadwal ujian pada event ini. Silakan tambahkan jadwal ujian terlebih dahulu.
        </div>

        <div v-else class="space-y-3.5 max-h-[55vh] overflow-y-auto pr-1">
          <div
            v-for="dateKey in sortedSlotDates"
            :key="dateKey"
            class="rounded-lg border border-brand-border bg-brand-surface overflow-hidden shadow-xs"
          >
            <!-- Header Tanggal -->
            <div class="px-3.5 py-2 bg-brand-cream/60 border-b border-brand-border flex items-center justify-between">
              <div class="flex items-center gap-2">
                <CalendarDays class="w-4 h-4 text-brand-primary" />
                <span class="font-bold text-xs text-brand-dark">{{ formatIndoDate(dateKey) }}</span>
              </div>
              <span class="text-[11px] text-brand-muted font-medium">{{ eventSchedulesByDate[dateKey].length }} Mata Pelajaran</span>
            </div>

            <!-- List Mapel pada Tanggal Tersebut -->
            <div class="divide-y divide-brand-border">
              <div
                v-for="sc in eventSchedulesByDate[dateKey]"
                :key="sc.id"
                class="p-3 flex flex-col sm:flex-row sm:items-center justify-between gap-3"
              >
                <div>
                  <div class="font-semibold text-brand-dark flex items-center gap-1.5">
                    <span>{{ sc.subject_name }}</span>
                    <span class="text-[10px] font-mono text-brand-primary bg-brand-cream px-1.5 py-0.2 rounded border border-brand-border">
                      {{ sc.subject_code }}
                    </span>
                  </div>
                  <p class="text-[11px] text-brand-muted mt-0.5">
                    {{ sc.bank_soal_title || 'Naskah belum ditautkan' }} • Durasi {{ sc.duration_minutes }} Menit
                  </p>
                </div>

                <div class="flex items-center gap-2 shrink-0">
                  <span class="text-[11px] font-medium text-brand-muted">Urutan:</span>
                  <select
                    v-model="slotOrderDraft[sc.id]"
                    :disabled="sc.status === 'completed'"
                    class="px-2.5 py-1.5 rounded-md border border-brand-border bg-white text-xs font-semibold text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary disabled:bg-slate-50 disabled:text-slate-500 disabled:cursor-not-allowed cursor-pointer"
                  >
                    <option v-for="slot in timeSlots" :key="slot.value" :value="slot.value">
                      {{ slot.label }}
                    </option>
                  </select>
                  <span v-if="sc.status === 'completed'" class="text-[10px] px-1.5 py-0.5 rounded bg-blue-50 text-blue-700 font-semibold border border-blue-200">
                    Selesai
                  </span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <template #footer>
        <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 w-full">
          <p class="text-[11px] text-brand-muted italic">
            *Urutan ini menentukan urutan pengerjaan bagi siswa di setiap sesi ujian. Jam mulai dan durasi pengerjaan otomatis mengikuti sesi ujian yang berjalan serta durasi masing-masing mata pelajaran.
          </p>
          <div class="flex items-center justify-end gap-2 shrink-0">
            <button
              type="button"
              @click="isSlotOrderingModalOpen = false"
              class="px-3.5 py-1.5 rounded-md border border-brand-border text-xs font-semibold text-brand-dark hover:bg-brand-cream cursor-pointer"
            >
              Batal
            </button>
            <button
              type="button"
              @click="handleSaveSlotOrders"
              :disabled="isSavingSlots || sortedSlotDates.length === 0"
              class="px-4 py-1.5 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark disabled:opacity-50 cursor-pointer shadow-xs inline-flex items-center gap-1.5"
            >
              <span>{{ isSavingSlots ? 'Menyimpan...' : 'Simpan Urutan Jam' }}</span>
            </button>
          </div>
        </div>
      </template>
    </BaseModal>

  </AdminLayout>
</template>

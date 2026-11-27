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
  Layers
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

// DataTable State
const searchQuery = ref('')
const selectedEventFilter = ref('all')
const selectedSubjectFilter = ref('all')
const selectedDateFilter = ref('')
const currentPage = ref(1)
const pageSize = ref(10)
const sortColumn = ref('exam_date')
const sortDirection = ref('asc')

// State Modal Tambah/Edit Jadwal
const isScheduleModalOpen = ref(false)
const isEditingSchedule = ref(false)
const isSubmitting = ref(false)
const modalError = ref('')
const scheduleFormData = ref({
  id: '',
  event_id: '',
  subject_id: '',
  bank_soal_id: '',
  exam_date: new Date().toISOString().split('T')[0],
  start_time: '08:00',
  end_time: '09:30',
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

// Mengambil seluruh data awal
const fetchInitialData = async () => {
  isLoading.value = true
  try {
    const [schedRes, eventRes, subjRes, qbRes] = await Promise.all([
      examCenterApi.getAllSchedules(),
      examCenterApi.getEvents(),
      academicApi.getSubjects(),
      assessmentApi.getQuestionBanks()
    ])

    schedules.value = schedRes.data?.data || []
    events.value = eventRes.data?.data || []
    subjects.value = subjRes.data?.data || []
    questionBanks.value = qbRes.data?.data || []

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

// Bank soal yang sesuai dengan mapel yang dipilih di form modal
const availableQuestionBanks = computed(() => {
  if (!scheduleFormData.value.subject_id) return []
  return questionBanks.value.filter(qb => qb.subject_id === scheduleFormData.value.subject_id)
})

// Ringkasan Statistik
const statsSummary = computed(() => {
  const total = schedules.value.length
  const todayStr = new Date().toISOString().split('T')[0]
  const todayCount = schedules.value.filter(s => s.exam_date === todayStr).length
  const activeCount = schedules.value.filter(s => s.status === 'active' || s.status === 'ongoing').length
  const linkedBankCount = schedules.value.filter(s => s.bank_soal_id).length
  return { total, todayCount, activeCount, linkedBankCount }
})

// Filter & Sort Data Jadwal
const filteredSchedules = computed(() => {
  let list = schedules.value.filter(s => {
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

// Modal Handlers
const openCreateModal = () => {
  isEditingSchedule.value = false
  modalError.value = ''

  const defaultEvent = selectedEventFilter.value !== 'all' 
    ? selectedEventFilter.value 
    : (events.value[0]?.id || '')

  scheduleFormData.value = {
    id: '',
    event_id: defaultEvent,
    subject_id: subjects.value[0]?.id || '',
    bank_soal_id: '',
    exam_date: new Date().toISOString().split('T')[0],
    start_time: '08:00',
    end_time: '09:30',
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

  // Pre-select first bank soal for the first subject if available
  const matchQb = questionBanks.value.find(qb => qb.subject_id === scheduleFormData.value.subject_id)
  if (matchQb) {
    scheduleFormData.value.bank_soal_id = matchQb.id
  }

  isScheduleModalOpen.value = true
}

const openEditModal = (sched) => {
  isEditingSchedule.value = true
  modalError.value = ''
  scheduleFormData.value = {
    id: sched.id,
    event_id: sched.event_id,
    subject_id: sched.subject_id,
    bank_soal_id: sched.bank_soal_id || '',
    exam_date: sched.exam_date,
    start_time: sched.start_time,
    end_time: sched.end_time,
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

// Handler saat subject diubah di modal form
const handleSubjectChange = () => {
  const matchQb = questionBanks.value.find(qb => qb.subject_id === scheduleFormData.value.subject_id)
  scheduleFormData.value.bank_soal_id = matchQb ? matchQb.id : ''
}

const handleSaveSchedule = async () => {
  if (!scheduleFormData.value.event_id) {
    modalError.value = 'Kegiatan Event Ujian wajib dipilih.'
    return
  }
  if (!scheduleFormData.value.subject_id) {
    modalError.value = 'Mata Pelajaran wajib dipilih.'
    return
  }
  if (!scheduleFormData.value.exam_date) {
    modalError.value = 'Tanggal pelaksanaan wajib diisi.'
    return
  }
  if (!scheduleFormData.value.start_time || !scheduleFormData.value.end_time) {
    modalError.value = 'Jam mulai dan jam selesai wajib diisi.'
    return
  }
  if (scheduleFormData.value.start_time >= scheduleFormData.value.end_time) {
    modalError.value = 'Jam mulai harus lebih awal dari jam selesai.'
    return
  }
  if (Number(scheduleFormData.value.duration_minutes) <= 0) {
    modalError.value = 'Durasi ujian harus lebih besar dari 0 menit.'
    return
  }

  isSubmitting.value = true
  modalError.value = ''
  try {
    const payload = {
      event_id: scheduleFormData.value.event_id,
      subject_id: scheduleFormData.value.subject_id,
      bank_soal_id: scheduleFormData.value.bank_soal_id ? scheduleFormData.value.bank_soal_id : null,
      exam_date: scheduleFormData.value.exam_date,
      start_time: scheduleFormData.value.start_time,
      end_time: scheduleFormData.value.end_time,
      duration_minutes: Number(scheduleFormData.value.duration_minutes),
      min_duration_minutes: Number(scheduleFormData.value.min_duration_minutes),
      passing_grade: Number(scheduleFormData.value.passing_grade),
      mc_weight: Number(scheduleFormData.value.mc_weight),
      essay_weight: Number(scheduleFormData.value.essay_weight),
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

const handleDeleteSchedule = async (sched) => {
  const confirmed = await confirmStore.ask({
    title: 'Hapus Jadwal Ujian',
    message: `Apakah Anda yakin ingin menghapus jadwal ujian "${sched.subject_name}" pada tanggal ${sched.exam_date}?`,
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
    toastStore.error('Gagal Menghapus', err.response?.data?.message || 'Jadwal ini mungkin sedang berlangsung atau memiliki riwayat jawaban siswa.')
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
        <div>
          <button
            @click="openCreateModal"
            class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark transition-colors shadow-xs cursor-pointer"
          >
            <Plus class="w-3.5 h-3.5" />
            <span>Tambah Jadwal Baru</span>
          </button>
        </div>
      </div>

      <!-- Ringkasan Statistik Cepat -->
      <div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Total Jadwal</span>
            <CalendarDays class="w-4 h-4 text-brand-primary" />
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">{{ statsSummary.total }} Sesi</p>
        </div>

        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Jadwal Hari Ini</span>
            <Clock class="w-4 h-4 text-brand-goldDark" />
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">{{ statsSummary.todayCount }} Mapel</p>
        </div>

        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Ujian Berlangsung</span>
            <Activity class="w-4 h-4 text-emerald-600" />
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">{{ statsSummary.activeCount }} Aktif</p>
        </div>

        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Bank Soal Terhubung</span>
            <FileQuestion class="w-4 h-4 text-brand-primary" />
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">{{ statsSummary.linkedBankCount }} Naskah</p>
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

            <!-- Filter Event Ujian -->
            <div class="flex items-center gap-1.5 text-brand-muted">
              <span>Event:</span>
              <select
                v-model="selectedEventFilter"
                class="px-2.5 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none max-w-[200px] truncate"
              >
                <option value="all">Semua Event Ujian</option>
                <option v-for="ev in events" :key="ev.id" :value="ev.id">{{ ev.title }}</option>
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
          <table class="min-w-[850px] w-full text-left text-xs border-collapse">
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
                <th class="p-3">Kegiatan Event</th>
                <th class="p-3">Naskah Bank Soal</th>
                <th class="p-3 text-center">KKM & Durasi</th>
                <th class="p-3 text-center">Status</th>
                <th class="p-3 text-right">Aksi</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-brand-border">
              <tr v-if="isLoading">
                <td colspan="8" class="p-8 text-center text-brand-muted">
                  Memuat data jadwal ujian...
                </td>
              </tr>
              <tr v-else-if="filteredSchedules.length === 0">
                <td colspan="8" class="p-8 text-center text-brand-muted text-xs">
                  <span v-if="searchQuery || selectedEventFilter !== 'all' || selectedSubjectFilter !== 'all' || selectedDateFilter">
                    Tidak ada jadwal ujian yang cocok dengan kriteria filter atau pencarian.
                  </span>
                  <span v-else>
                    Belum ada jadwal ujian yang didaftarkan. Silakan klik "Tambah Jadwal Baru".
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

                <!-- Tanggal & Waktu -->
                <td class="p-3">
                  <div class="font-bold text-brand-dark flex items-center gap-1.5">
                    <CalendarDays class="w-3.5 h-3.5 text-brand-primary" />
                    <span>{{ sched.exam_date }}</span>
                  </div>
                  <div class="text-[11px] text-brand-muted mt-0.5 font-mono">
                    {{ sched.start_time }} - {{ sched.end_time }} WIB
                  </div>
                </td>

                <!-- Mata Pelajaran -->
                <td class="p-3">
                  <div class="font-semibold text-brand-dark">{{ sched.subject_name }}</div>
                  <span class="font-mono text-[10px] text-brand-primary bg-brand-cream px-1.5 py-0.2 rounded border border-brand-border">
                    {{ sched.subject_code }}
                  </span>
                </td>

                <!-- Kegiatan Event -->
                <td class="p-3 text-brand-dark">
                  <span class="font-medium text-xs block max-w-xs truncate" :title="sched.event_title">
                    {{ sched.event_title }}
                  </span>
                </td>

                <!-- Naskah Bank Soal -->
                <td class="p-3">
                  <div v-if="sched.bank_soal_id" class="space-y-0.5">
                    <p class="font-semibold text-brand-dark text-xs truncate max-w-xs" :title="sched.bank_soal_title">
                      {{ sched.bank_soal_title }}
                    </p>
                    <p class="text-[11px] text-brand-muted">
                      {{ sched.bank_soal_total_questions }} Soal ({{ sched.bank_soal_essayQuestions || 0 }} Esai)
                    </p>
                  </div>
                  <span v-else class="text-[11px] text-amber-700 italic">
                    Belum ditautkan bank soal
                  </span>
                </td>

                <!-- KKM & Durasi -->
                <td class="p-3 text-center font-mono text-xs">
                  <span class="font-bold text-brand-dark">KKM {{ sched.passing_grade }}</span>
                  <span class="text-[11px] text-brand-muted block font-sans">{{ sched.duration_minutes }} Menit</span>
                </td>

                <!-- Status -->
                <td class="p-3 text-center">
                  <span
                    v-if="sched.status === 'active' || sched.status === 'ongoing'"
                    class="px-2 py-0.5 rounded text-[10px] font-semibold bg-emerald-50 text-emerald-800 border border-emerald-200"
                  >
                    Berlangsung
                  </span>
                  <span
                    v-else-if="sched.status === 'completed'"
                    class="px-2 py-0.5 rounded text-[10px] font-semibold bg-blue-50 text-blue-800 border border-blue-200"
                  >
                    Selesai
                  </span>
                  <span
                    v-else
                    class="px-2 py-0.5 rounded text-[10px] font-semibold bg-amber-50 text-amber-800 border border-amber-200"
                  >
                    Terjadwal
                  </span>
                </td>

                <!-- Aksi -->
                <td class="p-3 text-right">
                  <div class="inline-flex items-center gap-1 justify-end">
                    <button
                      type="button"
                      @click="openEditModal(sched)"
                      title="Edit Jadwal"
                      class="p-1.5 rounded text-brand-primary hover:bg-brand-cream cursor-pointer transition-colors"
                    >
                      <Edit3 class="w-3.5 h-3.5" />
                    </button>
                    <button
                      type="button"
                      @click="handleDeleteSchedule(sched)"
                      title="Hapus Jadwal"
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
      :title="isEditingSchedule ? 'Ubah Jadwal Ujian' : 'Tambah Jadwal Ujian Baru'"
      subtitle="Konfigurasi waktu pelaksanaan mata pelajaran dan bank soal CBT"
      maxWidth="max-w-xl"
      @close="isScheduleModalOpen = false"
    >
      <div v-if="modalError" class="mb-3.5 p-2.5 rounded-md bg-red-50 border border-red-200 text-red-800 text-xs flex items-center gap-2">
        <AlertCircle class="w-4 h-4 shrink-0 text-red-600" />
        <span>{{ modalError }}</span>
      </div>

      <form @submit.prevent="handleSaveSchedule" class="space-y-3.5 text-xs">
        
        <!-- Pilihan Event Ujian Induk -->
        <div>
          <label class="block font-semibold text-brand-dark mb-1">
            Kegiatan Event Ujian <span class="text-red-500">*</span>
          </label>
          <select
            v-model="scheduleFormData.event_id"
            required
            class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white focus:outline-none focus:ring-1 focus:ring-brand-primary"
          >
            <option value="" disabled>-- Pilih Event Ujian --</option>
            <option v-for="ev in events" :key="ev.id" :value="ev.id">{{ ev.title }} ({{ ev.academic_year_name }})</option>
          </select>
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
              required
              class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white focus:outline-none focus:ring-1 focus:ring-brand-primary"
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
              class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white focus:outline-none focus:ring-1 focus:ring-brand-primary"
            >
              <option value="">-- Pilih Naskah Soal (Opsional) --</option>
              <option v-for="qb in availableQuestionBanks" :key="qb.id" :value="qb.id">
                {{ qb.title }} ({{ qb.total_questions || 0 }} Soal)
              </option>
            </select>
            <p v-if="availableQuestionBanks.length === 0" class="text-[11px] text-amber-700 mt-1">
              Belum ada bank soal untuk mata pelajaran ini.
            </p>
          </div>
        </div>

        <!-- Tanggal & Jam Pelaksanaan -->
        <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
          <div>
            <label class="block font-semibold text-brand-dark mb-1">
              Tanggal Ujian <span class="text-red-500">*</span>
            </label>
            <input
              type="date"
              v-model="scheduleFormData.exam_date"
              required
              class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white focus:outline-none focus:ring-1 focus:ring-brand-primary font-mono"
            >
          </div>

          <div>
            <label class="block font-semibold text-brand-dark mb-1">
              Jam Mulai <span class="text-red-500">*</span>
            </label>
            <input
              type="time"
              v-model="scheduleFormData.start_time"
              required
              class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white focus:outline-none focus:ring-1 focus:ring-brand-primary font-mono"
            >
          </div>

          <div>
            <label class="block font-semibold text-brand-dark mb-1">
              Jam Selesai <span class="text-red-500">*</span>
            </label>
            <input
              type="time"
              v-model="scheduleFormData.end_time"
              required
              class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white focus:outline-none focus:ring-1 focus:ring-brand-primary font-mono"
            >
          </div>
        </div>

        <!-- Durasi & Passing Grade -->
        <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
          <div>
            <label class="block font-semibold text-brand-dark mb-1">
              Durasi Ujian (Menit) <span class="text-red-500">*</span>
            </label>
            <input
              type="number"
              v-model.number="scheduleFormData.duration_minutes"
              required
              min="5"
              max="360"
              class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white focus:outline-none focus:ring-1 focus:ring-brand-primary font-mono"
            >
          </div>

          <div>
            <label class="block font-semibold text-brand-dark mb-1">
              Min. Pengerjaan (Menit)
            </label>
            <input
              type="number"
              v-model.number="scheduleFormData.min_duration_minutes"
              min="0"
              :max="scheduleFormData.duration_minutes"
              class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white focus:outline-none focus:ring-1 focus:ring-brand-primary font-mono"
            >
          </div>

          <div>
            <label class="block font-semibold text-brand-dark mb-1">
              KKM / Nilai Minimal
            </label>
            <input
              type="number"
              v-model.number="scheduleFormData.passing_grade"
              min="0"
              max="100"
              step="0.5"
              class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white focus:outline-none focus:ring-1 focus:ring-brand-primary font-mono"
            >
          </div>
        </div>

        <!-- Opsi Integritas CBT -->
        <div class="p-3 bg-brand-cream/50 rounded-md border border-brand-border space-y-2">
          <span class="block font-bold text-brand-dark text-[11px] uppercase tracking-wider">Pengaturan Integritas CBT</span>
          <div class="grid grid-cols-1 sm:grid-cols-3 gap-2">
            <label class="inline-flex items-center gap-1.5 cursor-pointer select-none">
              <input type="checkbox" v-model="scheduleFormData.randomize_questions" class="rounded text-brand-primary">
              <span class="text-brand-dark">Acak Butir Soal</span>
            </label>
            <label class="inline-flex items-center gap-1.5 cursor-pointer select-none">
              <input type="checkbox" v-model="scheduleFormData.randomize_options" class="rounded text-brand-primary">
              <span class="text-brand-dark">Acak Opsi Pilihan</span>
            </label>
            <label class="inline-flex items-center gap-1.5 cursor-pointer select-none">
              <input type="checkbox" v-model="scheduleFormData.allow_student_review" class="rounded text-brand-primary">
              <span class="text-brand-dark">Izinkan Review Hasil</span>
            </label>
          </div>
        </div>

        <!-- Petunjuk Pengerjaan -->
        <div>
          <label class="block font-semibold text-brand-dark mb-1">Petunjuk Pengerjaan Ujian</label>
          <textarea
            v-model="scheduleFormData.instructions"
            rows="2"
            placeholder="Petunjuk khusus yang tampil di layar siswa sebelum memulai ujian..."
            class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white focus:outline-none focus:ring-1 focus:ring-brand-primary resize-none"
          ></textarea>
        </div>

        <!-- Tombol Aksi Modal -->
        <div class="flex items-center justify-end gap-2 pt-3 border-t border-brand-border">
          <button
            type="button"
            @click="isScheduleModalOpen = false"
            class="px-3.5 py-1.5 rounded-md border border-brand-border text-xs font-semibold text-brand-dark hover:bg-brand-cream cursor-pointer"
          >
            Batal
          </button>
          <button
            type="submit"
            :disabled="isSubmitting"
            class="px-4 py-1.5 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark disabled:opacity-50 cursor-pointer shadow-xs inline-flex items-center gap-2"
          >
            <span>{{ isSubmitting ? 'Menyimpan...' : (isEditingSchedule ? 'Simpan Perubahan' : 'Tambah Jadwal') }}</span>
          </button>
        </div>
      </form>
    </BaseModal>

  </AdminLayout>
</template>

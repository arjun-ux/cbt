<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AdminLayout from '@/layouts/AdminLayout.vue'
import BaseModal from '@/components/common/BaseModal.vue'
import { examCenterApi } from '@/api/examCenter'
import { useToastStore } from '@/stores/toast'
import { useConfirmStore } from '@/stores/confirm'
import {
  Activity,
  Users,
  CheckCircle2,
  AlertTriangle,
  RotateCcw,
  Search,
  Clock,
  Copy,
  Check,
  AlertCircle,
  RefreshCw,
  KeyRound,
  MoreVertical,
  DoorOpen,
  UserCheck,
  Lock
} from 'lucide-vue-next'

const route = useRoute()
const router = useRouter()
const toastStore = useToastStore()
const confirmStore = useConfirmStore()

// State Data Utama
const isLoadingEvents = ref(true)
const isLoadingSchedules = ref(false)
const isLoadingMonitoring = ref(false)

const eventsList = ref([])
const selectedEventId = ref('')
const activeEvent = ref(null)
const schedulesList = ref([])
const roomsList = ref([])
const sessionsList = ref([])

// Form Filter (Dipilih sebelum klik "Lihat Data")
const filterScheduleId = ref(route.query.schedule_id || '')
const filterRoomId = ref(route.query.room_id || '')
const filterSessionId = ref(route.query.session_id || '')

// State Monitoring yang Sedang Aktif Dipantau
const selectedScheduleId = ref('')
const selectedRoomId = ref('')
const selectedSessionId = ref('')

// Data Monitoring Tabel
const scheduleDetail = ref(null)
const scheduleRoomsList = ref([])
const students = ref([])
const searchQuery = ref('')
const copiedToken = ref(false)

// Polling interval (15 detik di latar belakang)
let pollingTimer = null

// Modal Aksi Panitia
const isActionModalOpen = ref(false)
const isSubmittingAction = ref(false)
const activeStudent = ref(null)
const selectedActionType = ref('unlock_exam') // 'unlock_exam' | 'lock_exam' | 'reset_login' | 'force_submit' | 'reset_exam'
const actionReason = ref('')
const activeDropdownAttemptId = ref(null)

// Format tanggal lokal Indonesia
const formatIndonesianDate = (dateStr) => {
  if (!dateStr) return '-'
  try {
    const parts = dateStr.split('-')
    if (parts.length !== 3) return dateStr
    const months = [
      'Januari', 'Februari', 'Maret', 'April', 'Mei', 'Juni',
      'Juli', 'Agustus', 'September', 'Oktober', 'November', 'Desember'
    ]
    return `${parseInt(parts[2])} ${months[parseInt(parts[1]) - 1]} ${parts[0]}`
  } catch {
    return dateStr
  }
}

// Inisialisasi Data Master & Event Aktif
const initPage = async () => {
  isLoadingEvents.value = true
  try {
    const [eventsRes, roomsRes, sessionsRes] = await Promise.all([
      examCenterApi.getEvents(),
      examCenterApi.getRooms(),
      examCenterApi.getSessions()
    ])

    const allEvents = eventsRes.data?.data || []
    roomsList.value = roomsRes.data?.data || []
    sessionsList.value = sessionsRes.data?.data || []

    // Pilih event yang ready / active / ongoing
    const readyOrActive = allEvents.filter(e => e.status === 'ready' || e.status === 'active' || e.status === 'ongoing')
    eventsList.value = readyOrActive.length > 0 ? readyOrActive : allEvents

    if (route.query.event_id && eventsList.value.some(e => e.id === route.query.event_id)) {
      selectedEventId.value = route.query.event_id
    } else if (eventsList.value.length > 0) {
      const preferred = eventsList.value.find(e => e.status === 'active') ||
                        eventsList.value.find(e => e.status === 'ready') ||
                        eventsList.value[0]
      selectedEventId.value = preferred.id
    }

    activeEvent.value = eventsList.value.find(e => e.id === selectedEventId.value) || null

    if (selectedEventId.value) {
      await loadEventSchedules(selectedEventId.value)
    }

    // Jika ada query param schedule_id dari URL, langsung terapkan
    if (route.query.schedule_id && schedulesList.value.some(s => s.id === route.query.schedule_id)) {
      filterScheduleId.value = route.query.schedule_id
      filterRoomId.value = route.query.room_id || ''
      filterSessionId.value = route.query.session_id || ''
      applyFilter()
    }
  } catch (err) {
    console.error('Gagal memuat inisialisasi monitoring:', err)
    toastStore.error('Gagal Memuat Data', 'Tidak dapat mengambil data master ujian.')
  } finally {
    isLoadingEvents.value = false
  }
}

// Memuat daftar jadwal ujian untuk event terpilih
const loadEventSchedules = async (eventId) => {
  if (!eventId) {
    schedulesList.value = []
    return
  }
  isLoadingSchedules.value = true
  try {
    const res = await examCenterApi.getSchedules(eventId)
    const list = res.data?.data || []
    // Hanya ambil jadwal yang bukan draft
    schedulesList.value = list.filter(s => s.status !== 'draft')

    // Jika filterScheduleId belum ada, default ke jadwal pertama
    if (!filterScheduleId.value && schedulesList.value.length > 0) {
      filterScheduleId.value = schedulesList.value[0].id
    }
  } catch (err) {
    console.error('Gagal memuat jadwal mapel kegiatan:', err)
  } finally {
    isLoadingSchedules.value = false
  }
}

// Terapkan Filter & Buka Tabel Monitoring
const applyFilter = async () => {
  if (!filterScheduleId.value) {
    toastStore.warning('Pilih Jadwal Mapel', 'Silakan pilih jadwal ujian yang ingin dipantau.')
    return
  }

  selectedScheduleId.value = filterScheduleId.value
  selectedRoomId.value = filterRoomId.value
  selectedSessionId.value = filterSessionId.value

  // Update query params di URL tanpa reload
  router.replace({
    query: {
      event_id: selectedEventId.value,
      schedule_id: selectedScheduleId.value,
      room_id: selectedRoomId.value || undefined,
      session_id: selectedSessionId.value || undefined
    }
  })

  await fetchMonitoringData(false)
}

// Ambil Data Monitoring Siswa Real-time
const fetchMonitoringData = async (isBackground = false) => {
  if (!selectedScheduleId.value) return

  if (!isBackground) {
    isLoadingMonitoring.value = true
  }

  try {
    const params = {
      room_id: selectedRoomId.value || undefined,
      session_id: selectedSessionId.value || undefined,
      search: searchQuery.value.trim() || undefined
    }

    const res = await examCenterApi.getScheduleMonitoring(selectedScheduleId.value, params)
    const data = res.data?.data

    if (data) {
      scheduleDetail.value = data.schedule || null
      scheduleRoomsList.value = data.rooms || []
      students.value = data.students || []
    }
  } catch (err) {
    console.error('Gagal menyinkronkan data monitoring:', err)
    if (!isBackground) {
      toastStore.error('Gagal Memuat Monitoring', err.response?.data?.message || 'Terjadi kesalahan sistem saat memuat status ujian.')
    }
  } finally {
    if (!isBackground) {
      isLoadingMonitoring.value = false
    }
  }
}

// Ruangan aktif untuk filter dropdown
const activeRooms = computed(() => {
  return roomsList.value.filter(r => r.is_active)
})

// Jadwal yang sedang aktif dipantau
const activeSchedule = computed(() => {
  const fromList = schedulesList.value.find(s => s.id === selectedScheduleId.value)
  if (scheduleDetail.value && scheduleDetail.value.id === selectedScheduleId.value) {
    return { ...fromList, ...scheduleDetail.value }
  }
  return fromList || scheduleDetail.value || null
})

// Status Read-Only ketika jadwal ujian telah berstatus completed (selesai)
const isReadOnly = computed(() => {
  return activeSchedule.value?.status === 'completed'
})

// Ruangan/sesi terfilter dan pemilihan ruangan utama untuk tampilan token
const selectedMonitorRoomKey = ref('')

const getMonitorRoomKey = (room) => {
  if (!room) return ''
  return room.schedule_room_id || room.id || `${room.room_id}_${room.session_id}`
}

const filteredScheduleRooms = computed(() => {
  return scheduleRoomsList.value.filter(r => {
    if (selectedRoomId.value && r.room_id !== selectedRoomId.value) return false
    if (selectedSessionId.value && r.session_id !== selectedSessionId.value) return false
    return true
  })
})

const primaryRoom = computed(() => {
  const pool = filteredScheduleRooms.value.length > 0 ? filteredScheduleRooms.value : scheduleRoomsList.value
  if (pool.length === 0) return null

  if (selectedMonitorRoomKey.value) {
    const manual = pool.find(r => getMonitorRoomKey(r) === selectedMonitorRoomKey.value)
    if (manual) return manual
  }

  // Prioritaskan sesi/ruangan yang masih terbuka (belum completed) agar sesi berikutnya tetap bisa dipantau/dirilis tokennya
  const activeRoom = pool.find(r => r.room_status !== 'completed')
  return activeRoom || pool[0]
})

// Filter Siswa Sisi Klien Berdasarkan Pencarian Nama
const filteredStudents = computed(() => {
  let list = students.value
  if (searchQuery.value.trim()) {
    const q = searchQuery.value.trim().toLowerCase()
    list = list.filter(s =>
      s.student_name?.toLowerCase().includes(q) ||
      s.student_class?.toLowerCase().includes(q) ||
      s.room_name?.toLowerCase().includes(q) ||
      String(s.seat_number).includes(q)
    )
  }
  return list
})

// Polling Otomatis (15 Detik di Latar Belakang)
const startPolling = () => {
  stopPolling()
  pollingTimer = setInterval(() => {
    if (!isLoadingMonitoring.value && selectedScheduleId.value) {
      fetchMonitoringData(true)
    }
  }, 15000)
}

const stopPolling = () => {
  if (pollingTimer) {
    clearInterval(pollingTimer)
    pollingTimer = null
  }
}

// Salin Token Ruangan
const copyToken = (token) => {
  if (!token) return
  navigator.clipboard.writeText(token)
  copiedToken.value = true
  toastStore.info('Token Disalin', `Token ruangan "${token}" berhasil disalin ke papan klip.`)
  setTimeout(() => {
    copiedToken.value = false
  }, 2000)
}

// Rilis Token untuk Ruangan Tertentu
const handleReleaseRoomToken = async (room) => {
  const scheduleRoomId = room.schedule_room_id || room.id
  if (!scheduleRoomId) return

  const roomName = room.room_name || 'Ruangan'
  const confirmed = await confirmStore.ask({
    title: 'Rilis Token Ruangan',
    message: `Rilis token ujian untuk ruangan ${roomName}?\n\nToken baru akan aktif dan dapat digunakan siswa di lab untuk membuka naskah ujian.`,
    confirmText: 'Rilis Token',
    confirmVariant: 'primary'
  })
  if (!confirmed) return

  try {
    const res = await examCenterApi.releaseRoomToken(scheduleRoomId)
    const token = res.data?.data?.room_token || ''
    toastStore.success('Token Dirilis', `Token ${token} untuk ${roomName} berhasil diaktifkan.`)
    await fetchMonitoringData(true)
  } catch (err) {
    toastStore.error('Gagal Merilis Token', err.response?.data?.message || 'Terjadi kesalahan sistem saat merilis token.')
  }
}

// Rilis Token untuk Seluruh Ruang di Mapel Ini
const handleReleaseAllScheduleTokens = async () => {
  if (!selectedScheduleId.value) return

  const confirmed = await confirmStore.ask({
    title: 'Rilis Semua Token Ruangan',
    message: `Generate dan rilis token baru untuk seluruh ruangan pada mata pelajaran ini? Siswa yang belum login harus menggunakan token baru.`,
    confirmText: 'Rilis Semua Token',
    confirmVariant: 'primary'
  })
  if (!confirmed) return

  try {
    await examCenterApi.releaseAllScheduleTokens(selectedScheduleId.value)
    toastStore.success('Token Berhasil Dirilis', 'Token baru seluruh ruangan telah diaktifkan.')
    await fetchMonitoringData(true)
  } catch (err) {
    toastStore.error('Gagal Merilis Token', err.response?.data?.message || 'Terjadi kesalahan saat merilis token.')
  }
}

// Selesaikan Jadwal Ujian Secara Manual oleh Admin
const handleCompleteSchedule = async () => {
  if (!selectedScheduleId.value) return

  const subjectName = activeSchedule.value?.subject_name || 'jadwal ujian ini'
  const confirmed = await confirmStore.ask({
    title: 'Selesaikan Jadwal Ujian',
    message: `Apakah Anda yakin ingin menyelesaikan sesi "${subjectName}"?\n\nSesi ujian pada seluruh ruangan akan ditutup, siswa yang masih aktif akan dikumpulkan otomatis (submit), dan status jadwal berubah menjadi Selesai.`,
    confirmText: 'Selesaikan Jadwal',
    confirmVariant: 'primary'
  })
  if (!confirmed) return

  try {
    await examCenterApi.completeSchedule(selectedScheduleId.value)
    toastStore.success('Jadwal Diselesaikan', `Jadwal ujian "${subjectName}" berhasil diselesaikan dan seluruh ruangan ditutup.`)
    await fetchMonitoringData(true)
    if (selectedEventId.value) {
      await loadEventSchedules(selectedEventId.value)
    }
  } catch (err) {
    console.error('Gagal menyelesaikan jadwal:', err)
    toastStore.error('Gagal Menyelesaikan Jadwal', err.response?.data?.message || 'Terjadi kesalahan sistem saat menyelesaikan jadwal.')
  }
}

// Format Waktu & Status
const getAttemptStatusBadge = (status) => {
  switch (status) {
    case 'in_progress':
      return { label: 'Mengerjakan', class: 'bg-emerald-50 text-emerald-800 border-emerald-300' }
    case 'submitted':
      return { label: 'Selesai', class: 'bg-blue-50 text-blue-800 border-blue-300' }
    case 'locked_disconnect':
      return { label: 'Terkunci', class: 'bg-red-50 text-red-800 border-red-300 font-bold' }
    case 'disqualified':
      return { label: 'Diskualifikasi', class: 'bg-red-50 text-red-800 border-red-300' }
    default:
      return { label: 'Belum Masuk', class: 'bg-slate-50 text-slate-700 border-slate-300' }
  }
}

const formatRemainingTime = (seconds) => {
  if (seconds === null || seconds === undefined || seconds < 0) return '-'
  const mins = Math.floor(seconds / 60)
  const secs = seconds % 60
  return `${String(mins).padStart(2, '0')}:${String(secs).padStart(2, '0')}`
}

const formatTimeOnly = (dtStr) => {
  if (!dtStr) return '-'
  try {
    const d = new Date(dtStr)
    if (isNaN(d.getTime())) return '-'
    const h = String(d.getHours()).padStart(2, '0')
    const m = String(d.getMinutes()).padStart(2, '0')
    const s = String(d.getSeconds()).padStart(2, '0')
    return `${h}:${m}:${s}`
  } catch {
    return '-'
  }
}

const getFormattedFinishTime = (student) => {
  if (!student) return '-'
  if (student.attempt_status === 'submitted') {
    if (student.finished_at) {
      return formatTimeOnly(student.finished_at)
    }
    return 'Selesai'
  }
  if (student.attempt_status === 'in_progress' && student.started_at) {
    try {
      const start = new Date(student.started_at)
      const durationMin = activeSchedule.value?.duration_minutes || 60
      const nominalEnd = new Date(start.getTime() + durationMin * 60 * 1000)
      return formatTimeOnly(nominalEnd.toISOString())
    } catch {
      return '-'
    }
  }
  return '-'
}

// Dropdown Aksi Panitia
const toggleDropdown = (attemptId) => {
  activeDropdownAttemptId.value = activeDropdownAttemptId.value === attemptId ? null : attemptId
}

const closeDropdown = () => {
  activeDropdownAttemptId.value = null
}

const handleClickOutside = (e) => {
  if (!e.target.closest('.action-dropdown-container')) {
    activeDropdownAttemptId.value = null
  }
}

// Modal Aksi Panitia
const openActionModal = (student, actionType) => {
  activeStudent.value = student
  selectedActionType.value = actionType
  actionReason.value = ''
  isActionModalOpen.value = true
  activeDropdownAttemptId.value = null
}

const actionModalTitle = computed(() => {
  switch (selectedActionType.value) {
    case 'unlock_exam': return 'Buka Kunci'
    case 'lock_exam': return 'Kunci Sesi Ujian'
    case 'reset_login': return 'Reset Login'
    case 'force_submit': return 'Paksa Selesai Ujian'
    case 'reset_exam': return 'Reset Ujian Total (Hapus Jawaban)'
    default: return 'Konfirmasi Tindakan Panitia'
  }
})

const handleExecuteAction = async () => {
  if (!activeStudent.value) return

  isSubmittingAction.value = true
  try {
    const payload = {
      action: selectedActionType.value,
      notes: actionReason.value.trim() ? actionReason.value.trim() : undefined
    }

    await examCenterApi.proctorResetAction(activeStudent.value.attempt_id, payload)

    let successTitle = 'Aksi Berhasil'
    let successMessage = 'Tindakan panitia berhasil diterapkan.'
    if (selectedActionType.value === 'unlock_exam') {
      successTitle = 'Layar Ujian Dibuka'
      successMessage = `Kunci layar untuk ${activeStudent.value.student_name} telah dibuka. Siswa dapat langsung melanjutkan ujian.`
    } else if (selectedActionType.value === 'lock_exam') {
      successTitle = 'Sesi Ujian Dikunci'
      successMessage = `Lembar ujian ${activeStudent.value.student_name} telah dibekukan karena pelanggaran.`
    } else if (selectedActionType.value === 'reset_login') {
      successTitle = 'Perangkat Direset'
      successMessage = `Ikatan perangkat untuk ${activeStudent.value.student_name} telah dilepas. Siswa dapat login ulang dari komputer lain.`
    } else if (selectedActionType.value === 'force_submit') {
      successTitle = 'Ujian Diselesaikan'
      successMessage = `Lembar ujian ${activeStudent.value.student_name} telah diserahkan permanen.`
    } else if (selectedActionType.value === 'reset_exam') {
      successTitle = 'Ujian Direset Total'
      successMessage = `Jawaban ujian ${activeStudent.value.student_name} telah dikosongkan untuk pengerjaan ulang.`
    }

    toastStore.success(successTitle, successMessage)
    isActionModalOpen.value = false
    await fetchMonitoringData(true)
  } catch (err) {
    console.error('Gagal mengeksekusi aksi panitia:', err)
    toastStore.error('Gagal Memproses Aksi', err.response?.data?.message || 'Terjadi kesalahan sistem saat memproses aksi.')
  } finally {
    isSubmittingAction.value = false
  }
}

onMounted(() => {
  initPage()
  startPolling()
  document.addEventListener('click', handleClickOutside)
})

onUnmounted(() => {
  stopPolling()
  document.removeEventListener('click', handleClickOutside)
})
</script>

<template>
  <AdminLayout>
    <div class="space-y-4">

      <!-- Header Halaman Sederhana -->
      <div class="pb-2 border-b border-brand-border flex flex-col sm:flex-row sm:items-center justify-between gap-2">
        <div>
          <h2 class="text-xl font-bold text-brand-dark">Monitoring Ujian Siswa Real-time</h2>
          <p class="text-xs text-brand-muted mt-0.5">
            <span v-if="activeEvent">
              Kegiatan Ujian: <strong class="text-brand-dark">{{ activeEvent.title }}</strong> ({{ activeEvent.academic_year_name || 'Tahun Ajaran Aktif' }})
            </span>
            <span v-else>
              Pantau progres pengerjaan, sisa waktu, dan kontrol sesi ujian siswa secara langsung.
            </span>
          </p>
        </div>

        <div class="flex items-center gap-2">
          <!-- Tombol Selesaikan Jadwal (Manual) -->
          <button
            v-if="selectedScheduleId && activeSchedule?.status !== 'completed'"
            type="button"
            @click="handleCompleteSchedule"
            class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-md border border-emerald-300 bg-emerald-50 text-xs font-bold text-emerald-800 hover:bg-emerald-100 transition-colors cursor-pointer shadow-2xs"
            title="Selesaikan sesi jadwal ujian ini dan tutup seluruh ruangan"
          >
            <CheckCircle2 class="w-3.5 h-3.5 text-emerald-600" />
            <span>Selesaikan Jadwal</span>
          </button>
          <span
            v-else-if="selectedScheduleId && activeSchedule?.status === 'completed'"
            class="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-md border border-blue-200 bg-blue-50 text-xs font-bold text-blue-800"
          >
            <CheckCircle2 class="w-3.5 h-3.5 text-blue-600" />
            <span>Jadwal Selesai</span>
          </span>

          <!-- Tombol Rilis Semua Ruang (Hanya saat sesi aktif) -->
          <button
            v-if="selectedScheduleId && !isReadOnly"
            type="button"
            @click="handleReleaseAllScheduleTokens"
            class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-md border border-brand-border bg-white text-xs font-semibold text-brand-dark hover:bg-brand-cream transition-colors cursor-pointer shadow-2xs"
            title="Generate dan rilis token untuk seluruh ruangan di jadwal ini"
          >
            <KeyRound class="w-3.5 h-3.5 text-brand-primary" />
            <span>Rilis Semua Ruang</span>
          </button>

          <!-- Tombol Segarkan Real-time -->
          <button
            v-if="selectedScheduleId"
            type="button"
            @click="fetchMonitoringData(false)"
            :disabled="isLoadingMonitoring"
            class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-md border border-brand-border bg-white text-xs font-semibold text-brand-dark hover:bg-brand-cream transition-colors cursor-pointer shadow-2xs disabled:opacity-50"
            title="Segarkan data monitoring sekarang"
          >
            <RefreshCw class="w-3.5 h-3.5 text-brand-muted" :class="{ 'animate-spin': isLoadingMonitoring }" />
            <span>Segarkan</span>
          </button>
        </div>
      </div>

      <!-- BILAH FILTER MONITORING SEDERHANA -->
      <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-2xs">
        <div class="flex flex-col lg:flex-row lg:items-center justify-between gap-3 text-xs">
          
          <div class="flex flex-wrap items-center gap-3">
            <!-- 1. Jadwal Ujian / Mata Pelajaran -->
            <div class="flex items-center gap-1.5">
              <span class="font-semibold text-brand-dark shrink-0">Jadwal Mapel:</span>
              <select
                v-model="filterScheduleId"
                class="px-2.5 py-1.5 rounded-md border border-brand-border bg-white text-xs font-semibold text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none min-w-[200px] max-w-[280px] truncate"
              >
                <option value="" disabled>-- Pilih Jadwal Ujian --</option>
                <option v-for="sch in schedulesList" :key="sch.id" :value="sch.id">
                  {{ sch.subject_name }} ({{ sch.exam_date }}) &mdash; {{ sch.status === 'completed' ? 'Selesai' : (sch.status === 'ongoing' ? 'Berlangsung' : 'Terjadwal') }}
                </option>
              </select>
            </div>

            <!-- 2. Ruangan Laboratorium (Opsional) -->
            <div class="flex items-center gap-1.5">
              <span class="font-semibold text-brand-dark shrink-0">Ruangan:</span>
              <select
                v-model="filterRoomId"
                class="px-2.5 py-1.5 rounded-md border border-brand-border bg-white text-xs font-medium text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none min-w-[140px]"
              >
                <option value="">Semua Ruangan</option>
                <option v-for="r in activeRooms" :key="r.id" :value="r.id">
                  {{ r.name }}
                </option>
              </select>
            </div>

            <!-- 3. Sesi Ujian (Opsional) -->
            <div class="flex items-center gap-1.5">
              <span class="font-semibold text-brand-dark shrink-0">Sesi:</span>
              <select
                v-model="filterSessionId"
                class="px-2.5 py-1.5 rounded-md border border-brand-border bg-white text-xs font-medium text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none min-w-[140px]"
              >
                <option value="">Semua Sesi</option>
                <option v-for="s in sessionsList" :key="s.id" :value="s.id">
                  {{ s.name }} ({{ s.start_time }}-{{ s.end_time }})
                </option>
              </select>
            </div>

            <!-- Tombol Cari / Lihat Data -->
            <button
              type="button"
              @click="applyFilter"
              :disabled="!filterScheduleId || isLoadingMonitoring"
              class="px-4 py-1.5 rounded-md bg-brand-primary text-white font-bold text-xs hover:bg-brand-primaryDark transition-all disabled:opacity-50 cursor-pointer flex items-center gap-1.5 shadow-xs shrink-0"
            >
              <RefreshCw v-if="isLoadingMonitoring" class="w-3.5 h-3.5 animate-spin" />
              <Search v-else class="w-3.5 h-3.5" />
              <span>Lihat Data</span>
            </button>
          </div>

        </div>
      </div>

      <!-- KONDISI KOSONG: SEBELUM KLIK LIHAT DATA -->
      <div
        v-if="!selectedScheduleId"
        class="bg-brand-surface rounded-lg border border-dashed border-brand-border p-12 text-center space-y-2"
      >
        <div class="w-10 h-10 rounded-full bg-brand-cream border border-brand-border flex items-center justify-center mx-auto text-brand-muted">
          <Activity class="w-5 h-5 text-brand-primary" />
        </div>
        <h4 class="text-sm font-bold text-brand-dark">Pilih Jadwal Mapel pada Filter di Atas</h4>
        <p class="text-xs text-brand-muted max-w-sm mx-auto">
          Silakan tentukan Jadwal Ujian dan klik <strong>Lihat Data</strong> untuk membuka tabel monitoring siswa real-time.
        </p>
      </div>

      <!-- TABEL MONITORING SISWA LENGKAP -->
      <div v-else class="bg-brand-surface rounded-lg border border-brand-border overflow-hidden shadow-2xs">

        <!-- Toolbar Tabel: Informasi Mapel, Token Ruangan & Pencarian -->
        <div class="p-3 border-b border-brand-border flex flex-col md:flex-row md:items-center justify-between gap-3 bg-brand-cream/30 text-xs">
          
          <!-- Informasi: Mapel -> Pengawas -> Token -> Rilis -->
          <div class="flex items-center gap-3 flex-wrap">
            <span class="font-bold text-brand-dark text-sm">
              {{ activeSchedule?.subject_name || 'Ujian Terpilih' }}
            </span>

            <!-- Status Jadwal Badge -->
            <span
              v-if="activeSchedule?.status === 'completed'"
              class="px-2 py-0.5 rounded text-[10px] font-bold bg-blue-100 text-blue-800 border border-blue-200"
            >
              Selesai
            </span>
            <span
              v-else-if="activeSchedule?.status === 'ongoing'"
              class="px-2 py-0.5 rounded text-[10px] font-bold bg-emerald-100 text-emerald-800 border border-emerald-200 animate-pulse"
            >
              Berlangsung
            </span>
            <span
              v-else-if="activeSchedule"
              class="px-2 py-0.5 rounded text-[10px] font-bold bg-slate-100 text-slate-700 border border-slate-200"
            >
              Terjadwal
            </span>

            <span class="text-stone-300 hidden sm:inline">&bull;</span>

            <!-- Info Ruangan & Sesi Aktif yang Ditampilkan -->
            <span
              v-if="primaryRoom"
              class="px-2 py-0.5 rounded text-[11px] font-semibold bg-white text-brand-dark border border-brand-border"
            >
              {{ primaryRoom.room_name || '-' }} &bull; {{ primaryRoom.session_name || '-' }}
            </span>

            <!-- Nama Pengawas -->
            <div class="flex items-center gap-1.5 text-brand-dark">
              <span class="text-brand-muted text-xs">Pengawas:</span>
              <span class="font-semibold text-xs">
                {{ primaryRoom?.proctor_name || primaryRoom?.teacher_name || '-' }}
              </span>
            </div>

            <span class="text-stone-300 hidden sm:inline">&bull;</span>

            <!-- Token Ruangan -->
            <div class="flex items-center gap-1.5">
              <span class="text-brand-muted text-xs">Token:</span>
              <div class="inline-flex items-center gap-1 px-2 py-0.5 rounded bg-white border border-brand-border shadow-2xs font-mono font-bold text-brand-dark text-xs">
                <span>{{ primaryRoom?.room_token || '-' }}</span>
                <button
                  v-if="primaryRoom?.room_token"
                  type="button"
                  @click="copyToken(primaryRoom.room_token)"
                  class="p-0.5 rounded hover:bg-brand-cream text-brand-muted hover:text-brand-dark cursor-pointer ml-0.5"
                  title="Salin Token"
                >
                  <Copy class="w-3 h-3" />
                </button>
              </div>
            </div>

            <!-- Tombol Rilis Token Ruangan (Hanya saat sesi aktif) -->
            <button
              v-if="primaryRoom && !isReadOnly && primaryRoom.room_status !== 'completed'"
              type="button"
              @click="handleReleaseRoomToken(primaryRoom)"
              class="px-2.5 py-1 rounded border border-brand-border bg-white hover:bg-brand-cream text-brand-dark text-xs font-semibold flex items-center gap-1 cursor-pointer shadow-2xs transition-colors"
              title="Rilis atau perbarui token ruangan ini"
            >
              <KeyRound class="w-3 h-3 text-brand-primary" />
              <span>Rilis</span>
            </button>
            <span
              v-else-if="primaryRoom && (isReadOnly || primaryRoom.room_status === 'completed')"
              class="px-2 py-0.5 rounded border border-slate-200 bg-slate-100 text-slate-500 text-[11px] font-semibold flex items-center gap-1"
              title="Sesi ruangan telah selesai (Read-Only)"
            >
              <Lock class="w-3 h-3 text-slate-400" />
              <span>Ruangan Ditutup</span>
            </span>
          </div>

          <!-- Kanan: Pencarian Nama Siswa -->
          <div class="flex items-center gap-2">
            <div class="relative w-full sm:w-56">
              <span class="absolute inset-y-0 left-0 flex items-center pl-2.5 text-brand-muted pointer-events-none">
                <Search class="w-3.5 h-3.5" />
              </span>
              <input
                type="text"
                v-model="searchQuery"
                placeholder="Cari nama siswa atau kelas..."
                class="w-full pl-8 pr-3 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none placeholder:text-brand-muted/70"
              />
            </div>
          </div>

        </div>

        <!-- Pemilih Slot Ruangan & Sesi (jika terdapat lebih dari 1 ruangan/sesi pada jadwal) -->
        <div
          v-if="filteredScheduleRooms.length > 1"
          class="px-3 py-2 border-b border-brand-border bg-white flex flex-wrap items-center gap-1.5 text-[11px]"
        >
          <span class="font-semibold text-brand-muted mr-1">Slot Ruangan/Sesi:</span>
          <button
            v-for="rm in filteredScheduleRooms"
            :key="getMonitorRoomKey(rm)"
            type="button"
            @click="selectedMonitorRoomKey = getMonitorRoomKey(rm)"
            class="px-2 py-1 rounded border font-semibold transition-colors cursor-pointer inline-flex items-center gap-1.5"
            :class="getMonitorRoomKey(primaryRoom) === getMonitorRoomKey(rm)
              ? 'bg-brand-primary text-white border-brand-primary'
              : 'bg-brand-cream/40 text-brand-dark border-brand-border hover:bg-brand-cream'"
          >
            <span>{{ rm.room_name }} &bull; {{ rm.session_name }}</span>
            <span
              class="px-1.5 py-0.2 rounded text-[9px] font-bold"
              :class="rm.room_status === 'completed'
                ? 'bg-slate-200 text-slate-700'
                : (rm.is_token_released ? 'bg-emerald-100 text-emerald-800' : 'bg-amber-100 text-amber-800')"
            >
              {{ rm.room_status === 'completed' ? 'Ditutup' : (rm.is_token_released ? 'Aktif' : 'Siap') }}
            </span>
          </button>
        </div>

        <!-- Banner Mode Read-Only Saat Jadwal Selesai -->
        <div
          v-if="isReadOnly"
          class="p-2.5 px-3.5 bg-blue-50/70 border-b border-blue-200 text-blue-900 text-xs flex flex-col sm:flex-row sm:items-center justify-between gap-2"
        >
          <div class="flex items-center gap-2">
            <Lock class="w-4 h-4 text-blue-600 shrink-0" />
            <span>
              <strong>Mode Pantau Saja (Read-Only):</strong> Sesi jadwal ujian ini telah berstatus Selesai. Seluruh lembar ujian siswa telah ditutup dan aksi panitia dinonaktifkan demi integritas data ujian.
            </span>
          </div>
          <span class="px-2 py-0.5 rounded text-[10px] font-bold bg-blue-100 text-blue-800 border border-blue-200 shrink-0 self-start sm:self-auto">
            Arsip Real-time
          </span>
        </div>

        <!-- Tabel Siswa Real-time -->
        <div class="overflow-x-auto min-h-[300px]">
          <table class="min-w-[950px] w-full text-left text-xs border-collapse">
            <thead class="bg-brand-cream/60 border-b border-brand-border text-brand-muted text-[11px] font-bold whitespace-nowrap">
              <tr>
                <th class="p-3 w-14 text-center">Meja</th>
                <th class="p-3 min-w-[200px]">Nama Lengkap Siswa</th>
                <th class="p-3 min-w-[140px]">Ruangan & Sesi</th>
                <th class="p-3 text-center min-w-[120px]">Status CBT</th>
                <th class="p-3 text-center min-w-[100px]">Waktu Mulai</th>
                <th class="p-3 text-center min-w-[100px]">Waktu Selesai</th>
                <th class="p-3 text-center min-w-[100px]">Sisa Waktu</th>
                <th class="p-3 text-center min-w-[130px]">Progres Jawaban</th>
                <th class="p-3 text-right min-w-[150px]">{{ isReadOnly ? 'Status Sesi' : 'Aksi Panitia' }}</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-brand-border">
              <!-- Loading State -->
              <tr v-if="isLoadingMonitoring && students.length === 0">
                <td colspan="9" class="p-8 text-center text-brand-muted">
                  <div class="flex items-center justify-center gap-2">
                    <RefreshCw class="w-4 h-4 animate-spin text-brand-primary" />
                    <span>Menyinkronkan status pengerjaan ujian...</span>
                  </div>
                </td>
              </tr>

              <!-- Empty State -->
              <tr v-else-if="filteredStudents.length === 0">
                <td colspan="9" class="p-8 text-center text-brand-muted">
                  Tidak ada peserta ujian yang ditemukan pada jadwal/ruangan ini.
                </td>
              </tr>

              <!-- Baris Siswa -->
              <tr
                v-for="st in filteredStudents"
                :key="st.attempt_id"
                class="hover:bg-brand-cream/30 transition-colors whitespace-nowrap"
                :class="{ 'bg-amber-50/40': st.attempt_status === 'locked_disconnect' }"
              >
                <!-- Nomor Meja -->
                <td class="p-3 text-center font-mono font-bold text-brand-dark">
                  <span class="inline-block px-1.5 py-0.5 rounded bg-brand-cream border border-brand-border text-[11px]">
                    #{{ st.seat_number || '-' }}
                  </span>
                </td>

                <!-- Nama Lengkap Siswa & Kelas -->
                <td class="p-3">
                  <div class="font-bold text-brand-dark">{{ st.student_name }}</div>
                  <div class="text-[11px] text-brand-muted font-medium">Kelas: {{ st.student_class || '-' }}</div>
                </td>

                <!-- Ruangan & Sesi -->
                <td class="p-3 text-brand-dark">
                  <div class="font-medium text-xs">{{ st.room_name || '-' }}</div>
                  <div class="text-[11px] text-brand-muted">{{ st.session_name || '-' }}</div>
                </td>

                <!-- Status CBT -->
                <td class="p-3 text-center">
                  <div class="inline-flex items-center gap-1.5">
                    <span
                      class="inline-flex items-center gap-1 px-2 py-0.5 rounded border text-[11px] font-semibold"
                      :class="getAttemptStatusBadge(st.attempt_status).class"
                    >
                      <span
                        v-if="st.attempt_status === 'in_progress'"
                        class="w-1.5 h-1.5 rounded-full bg-emerald-600 animate-pulse"
                      ></span>
                      <span>{{ getAttemptStatusBadge(st.attempt_status).label }}</span>
                    </span>
                    <span
                      v-if="st.violation_count > 0"
                      class="px-1.5 py-0.2 rounded text-[10px] font-bold bg-red-100 text-red-800 border border-red-200"
                      :title="`${st.violation_count} kali pelanggaran integritas layar terdeteksi`"
                    >
                      {{ st.violation_count }}x
                    </span>
                  </div>
                </td>

                <!-- Waktu Mulai -->
                <td class="p-3 text-center font-mono text-[11px] text-brand-dark">
                  <span v-if="st.started_at">{{ formatTimeOnly(st.started_at) }}</span>
                  <span v-else class="text-brand-muted">-</span>
                </td>

                <!-- Waktu Selesai -->
                <td class="p-3 text-center font-mono text-[11px]">
                  <span
                    :class="st.attempt_status === 'submitted'
                      ? 'text-blue-700 font-bold'
                      : (st.attempt_status === 'in_progress' ? 'text-brand-dark font-medium' : 'text-brand-muted')"
                  >
                    {{ getFormattedFinishTime(st) }}
                  </span>
                </td>

                <!-- Sisa Waktu -->
                <td class="p-3 text-center font-mono text-xs">
                  <span
                    v-if="st.attempt_status === 'in_progress'"
                    class="font-bold"
                    :class="st.remaining_seconds < 600 ? 'text-red-700 animate-pulse' : 'text-brand-dark'"
                  >
                    {{ formatRemainingTime(st.remaining_seconds) }}
                  </span>
                  <span v-else-if="st.attempt_status === 'submitted'" class="text-blue-700 font-semibold">
                    Selesai
                  </span>
                  <span v-else class="text-brand-muted">
                    -
                  </span>
                </td>

                <!-- Progres Jawaban -->
                <td class="p-3 text-center">
                  <div v-if="st.total_questions > 0" class="flex flex-col items-center">
                    <span class="font-mono text-xs font-semibold text-brand-dark">
                      {{ st.total_answered }} / {{ st.total_questions }}
                    </span>
                    <div class="w-16 bg-gray-200 rounded-full h-1 mt-1 overflow-hidden">
                      <div
                        class="bg-brand-primary h-1 rounded-full transition-all"
                        :style="{ width: `${Math.min(100, Math.round((st.total_answered / st.total_questions) * 100))}%` }"
                      ></div>
                    </div>
                  </div>
                  <span v-else class="text-brand-muted text-[11px]">-</span>
                </td>

                <!-- Aksi Panitia / Status Read-Only -->
                <td class="p-3 text-right">
                  <!-- Mode Read-Only Saat Jadwal Selesai -->
                  <div v-if="isReadOnly" class="inline-flex items-center gap-1 px-2.5 py-1 rounded bg-slate-100 border border-slate-200 text-[11px] font-semibold text-slate-500" title="Sesi ujian jadwal telah selesai (Read-Only)">
                    <Lock class="w-3 h-3 text-slate-400" />
                    <span>Selesai</span>
                  </div>

                  <!-- Siswa Sudah Selesai (Diserahkan) Saat Jadwal Masih Berjalan -->
                  <div v-else-if="st.attempt_status === 'submitted'" class="inline-flex items-center gap-1 px-2 py-0.5 rounded bg-blue-50 border border-blue-200 text-[10px] font-semibold text-blue-800" title="Lembar jawaban telah diserahkan">
                    <CheckCircle2 class="w-3 h-3 text-blue-600" />
                    <span>Diserahkan</span>
                  </div>

                  <!-- Aksi Panitia Aktif -->
                  <div v-else class="flex items-center justify-end gap-1.5">
                    <!-- Tombol Cepat: Buka Kunci (Jika Terkunci) atau Reset Login (Perangkat) -->
                    <button
                      v-if="st.attempt_status === 'locked_disconnect'"
                      type="button"
                      @click="openActionModal(st, 'unlock_exam')"
                      class="inline-flex items-center gap-1 px-2.5 py-1 rounded border border-emerald-300 bg-emerald-50 text-[11px] font-bold text-emerald-800 hover:bg-emerald-100 hover:border-emerald-400 transition-colors cursor-pointer shadow-2xs"
                      title="Buka kunci layar ujian siswa yang terkunci karena pelanggaran"
                    >
                      <KeyRound class="w-3 h-3 text-emerald-700" />
                      <span>Buka Kunci</span>
                    </button>
                    <button
                      v-else
                      type="button"
                      @click="openActionModal(st, 'reset_login')"
                      class="inline-flex items-center gap-1 px-2 py-1 rounded border border-amber-200 bg-amber-50/70 text-[11px] font-semibold text-amber-900 hover:bg-amber-100 hover:border-amber-300 transition-colors cursor-pointer shadow-2xs"
                      title="Reset sesi perangkat login siswa jika PC restart/pindah komputer"
                    >
                      <RotateCcw class="w-3 h-3 text-amber-700" />
                    </button>

                    <!-- Menu Dropdown Aksi Lainnya (Titik Tiga) -->
                    <div class="relative action-dropdown-container">
                      <button
                        type="button"
                        @click.stop="toggleDropdown(st.attempt_id)"
                        class="p-1 rounded border border-brand-border bg-white text-brand-muted hover:text-brand-dark hover:bg-brand-cream transition-colors cursor-pointer shadow-2xs"
                        :class="{ 'bg-brand-cream text-brand-dark border-brand-primary': activeDropdownAttemptId === st.attempt_id }"
                        title="Aksi Lainnya"
                      >
                        <MoreVertical class="w-3.5 h-3.5" />
                      </button>

                      <div
                        v-if="activeDropdownAttemptId === st.attempt_id"
                        class="absolute right-0 top-full mt-1 w-56 bg-white rounded-md shadow-lg border border-brand-border py-1 z-30 text-left"
                      >
                        <!-- Buka Kunci -->
                        <button
                          v-if="st.attempt_status === 'locked_disconnect'"
                          type="button"
                          @click="openActionModal(st, 'unlock_exam'); closeDropdown()"
                          class="w-full text-left px-3 py-1.5 text-xs text-emerald-800 hover:bg-emerald-50 flex items-center gap-2 cursor-pointer font-medium"
                        >
                          <KeyRound class="w-3.5 h-3.5 text-emerald-600 shrink-0" />
                          <span>Buka Kunci</span>
                        </button>

                        <!-- Kunci Layar -->
                        <button
                          v-if="st.attempt_status === 'in_progress'"
                          type="button"
                          @click="openActionModal(st, 'lock_exam'); closeDropdown()"
                          class="w-full text-left px-3 py-1.5 text-xs text-red-700 hover:bg-red-50 flex items-center gap-2 cursor-pointer font-medium"
                        >
                          <Lock class="w-3.5 h-3.5 text-red-600 shrink-0" />
                          <span>Kunci Layar</span>
                        </button>

                        <!-- Reset Login -->
                        <button
                          type="button"
                          @click="openActionModal(st, 'reset_login'); closeDropdown()"
                          class="w-full text-left px-3 py-1.5 text-xs text-amber-900 hover:bg-amber-50 flex items-center gap-2 cursor-pointer font-medium"
                        >
                          <RotateCcw class="w-3.5 h-3.5 text-amber-700 shrink-0" />
                          <span>Reset Login</span>
                        </button>

                        <div class="border-t border-brand-border/60 my-1"></div>

                        <!-- Submit Paksa -->
                        <button
                          v-if="st.attempt_status === 'in_progress' || st.attempt_status === 'locked_disconnect'"
                          type="button"
                          @click="openActionModal(st, 'force_submit'); closeDropdown()"
                          class="w-full text-left px-3 py-1.5 text-xs text-brand-dark hover:bg-brand-cream flex items-center gap-2 cursor-pointer font-medium"
                        >
                          <CheckCircle2 class="w-3.5 h-3.5 text-blue-600 shrink-0" />
                          <span>Selesaikan Ujian</span>
                        </button>

                        <!-- Reset Ujian Total -->
                        <button
                          type="button"
                          @click="openActionModal(st, 'reset_exam'); closeDropdown()"
                          class="w-full text-left px-3 py-1.5 text-xs text-red-700 hover:bg-red-50 flex items-center gap-2 cursor-pointer font-medium"
                        >
                          <AlertCircle class="w-3.5 h-3.5 text-red-600 shrink-0" />
                          <span>Reset Ujian dari Awal</span>
                        </button>
                      </div>
                    </div>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- Footer Tabel: Total Siswa -->
        <div class="p-3 border-t border-brand-border flex items-center justify-between text-xs text-brand-muted bg-brand-surface">
          <div>
            Menampilkan <strong class="text-brand-dark">{{ filteredStudents.length }}</strong> dari
            <strong class="text-brand-dark">{{ students.length }}</strong> peserta ujian
          </div>
          <div class="text-[11px] font-mono text-brand-muted">
            Sinkronisasi otomatis (15 detik)
          </div>
        </div>

      </div>

    </div>

    <!-- MODAL: KONFIRMASI AKSI PANITIA -->
    <BaseModal
      :isOpen="isActionModalOpen"
      @close="isActionModalOpen = false"
      :title="actionModalTitle"
      maxWidth="max-w-md"
    >
      <div v-if="activeStudent" class="space-y-4 text-xs">
        <div class="p-3 rounded-lg border bg-brand-cream/50 border-brand-border text-brand-dark space-y-1">
          <div class="font-bold text-sm">{{ activeStudent.student_name }}</div>
          <p>Kelas: <strong>{{ activeStudent.student_class }}</strong> &bull; Meja: <strong>#{{ activeStudent.seat_number }}</strong></p>
          <p>Ruangan: <strong>{{ activeStudent.room_name }}</strong> ({{ activeStudent.session_name }})</p>
          <p>Status: <strong class="uppercase">{{ activeStudent.attempt_status }}</strong></p>
          <p v-if="activeStudent.violation_count > 0" class="text-red-700 font-bold">
            Catatan: Terdeteksi {{ activeStudent.violation_count }}x pelanggaran integritas layar.
          </p>
        </div>

        <div class="text-brand-dark leading-relaxed">
          <p v-if="selectedActionType === 'unlock_exam'">
            Tindakan ini akan <strong>membuka kembali layar ujian siswa</strong> yang terkunci akibat pelanggaran. Komputer siswa langsung aktif kembali tanpa perlu login ulang.
          </p>
          <p v-else-if="selectedActionType === 'lock_exam'" class="text-red-700 font-semibold">
            Tindakan ini akan <strong>mengunci paksa layar ujian siswa</strong> dari server. Layar siswa akan membeku sampai dibuka kembali oleh panitia.
          </p>
          <p v-else-if="selectedActionType === 'reset_login'">
            Tindakan ini akan <strong>melepaskan ikatan token perangkat (Device Binding)</strong> siswa. Siswa dapat login kembali di komputer lain tanpa kehilangan jawaban yang telah tersimpan.
          </p>
          <p v-else-if="selectedActionType === 'force_submit'">
            Tindakan ini akan <strong>mengakhiri sesi pengerjaan siswa secara permanen</strong> dengan jawaban yang tersimpan saat ini.
          </p>
          <p v-else-if="selectedActionType === 'reset_exam'" class="text-red-700 font-bold">
            PERINGATAN: Tindakan ini akan <strong>MENGHAPUS SELURUH JAWABAN</strong> siswa dan mengembalikan status ke belum mulai.
          </p>
        </div>

        <div>
          <label class="block font-semibold text-brand-dark mb-1">Catatan Panitia (Opsional):</label>
          <input
            type="text"
            v-model="actionReason"
            placeholder="Keterangan singkat tindakan..."
            class="w-full px-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
          />
        </div>
      </div>

      <template #footer>
        <button
          type="button"
          @click="isActionModalOpen = false"
          :disabled="isSubmittingAction"
          class="px-3.5 py-1.5 rounded border border-brand-border bg-white text-xs font-semibold text-brand-dark hover:bg-brand-cream cursor-pointer disabled:opacity-50"
        >
          Batal
        </button>
        <button
          type="button"
          @click="handleExecuteAction"
          :disabled="isSubmittingAction"
          class="px-4 py-1.5 rounded text-xs font-bold text-white transition-colors cursor-pointer disabled:opacity-50"
          :class="selectedActionType === 'lock_exam' || selectedActionType === 'reset_exam' ? 'bg-red-700 hover:bg-red-800' : 'bg-brand-primary hover:bg-brand-primaryDark'"
        >
          {{ isSubmittingAction ? 'Memproses...' : 'Terapkan Tindakan' }}
        </button>
      </template>
    </BaseModal>

  </AdminLayout>
</template>

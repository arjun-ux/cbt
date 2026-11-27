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
  CalendarDays,
  Calendar,
  BookOpen,
  ArrowRight,
  Layers,
  DoorOpen,
  GraduationCap,
  UserCheck,
  Lock
} from 'lucide-vue-next'

const route = useRoute()
const router = useRouter()
const toastStore = useToastStore()
const confirmStore = useConfirmStore()

// State Filter Utama
const eventsList = ref([])
const selectedEventId = ref(route.query.event_id || '')
const schedulesList = ref([])
const selectedScheduleId = ref(route.query.schedule_id || '')
const masterRoomsList = ref([])
const scheduleRoomsList = ref([])
const searchQuery = ref('')
const showOtherDates = ref(false)

// Helper Tanggal Hari Ini (Format: YYYY-MM-DD lokal)
const getTodayDateString = () => {
  const d = new Date()
  const year = d.getFullYear()
  const month = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  return `${year}-${month}-${day}`
}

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

// Jadwal Ujian Hari Ini
const todayDateStr = computed(() => getTodayDateString())

const selectedSessionCardId = ref('')
const selectedSessionId = ref(route.query.session_id || '')
const selectedRoomId = ref(route.query.room_id || '')

// Kelompok Sesi Ujian Hari Ini dengan Kartu Ruangan (Opsi 1)
const todaySessionGroups = computed(() => {
  const groupsMap = new Map()
  const todayList = schedulesList.value.filter(s => s.exam_date === todayDateStr.value && s.status !== 'draft')

  todayList.forEach(sch => {
    if (sch.sessions && sch.sessions.length > 0) {
      sch.sessions.forEach(ses => {
        const groupKey = ses.session_id || `${ses.session_name}_${ses.start_time}`
        if (!groupsMap.has(groupKey)) {
          groupsMap.set(groupKey, {
            session_id: ses.session_id,
            session_name: ses.session_name || 'Sesi Ujian',
            session_code: ses.session_code || '',
            start_time: ses.start_time || '',
            end_time: ses.end_time || '',
            session_status: ses.session_status || 'ready',
            room_cards: []
          })
        }
        const group = groupsMap.get(groupKey)

        const seenRoomIds = new Set()
        const rooms = ses.rooms || []

        if (rooms.length > 0) {
          rooms.forEach(rm => {
            const rId = rm.room_id || rm.schedule_room_id
            if (rId && seenRoomIds.has(rId)) return
            if (rId) seenRoomIds.add(rId)

            const cardId = `${sch.id}_${ses.session_id}_${rm.room_id || rm.schedule_room_id}`
            group.room_cards.push({
              cardId,
              schedule_id: sch.id,
              session_id: ses.session_id,
              room_id: rm.room_id || '',
              schedule_room_id: rm.schedule_room_id || '',
              room_name: rm.room_name || 'Ruangan Ujian',
              room_code: rm.room_code || '',
              teacher_id: rm.teacher_id || '',
              teacher_name: rm.teacher_name || '',
              room_token: rm.room_token || '',
              is_token_released: Boolean(rm.is_token_released),
              room_status: rm.room_status || 'ready',
              allocated_count: rm.allocated_count || 0,
              in_progress_count: rm.in_progress_count || 0,
              submitted_count: rm.submitted_count || 0,
              not_started_count: rm.not_started_count || 0,
              subject_name: sch.subject_name,
              subject_code: sch.subject_code,
              bank_soal_title: sch.bank_soal_title,
              bank_soal_total_questions: sch.bank_soal_total_questions,
              target_class_names: sch.target_class_names || [],
              duration_minutes: sch.duration_minutes,
              schedule_status: sch.status,
              session_name: ses.session_name,
              session_code: ses.session_code,
              start_time: ses.start_time,
              end_time: ses.end_time
            })
          })
        } else {
          const cardId = `${sch.id}_${ses.session_id}_noroom`
          group.room_cards.push({
            cardId,
            schedule_id: sch.id,
            session_id: ses.session_id,
            room_id: '',
            schedule_room_id: '',
            room_name: 'Semua Ruangan',
            room_code: '',
            teacher_id: '',
            teacher_name: '',
            room_token: (ses.room_tokens && ses.room_tokens.length > 0) ? ses.room_tokens[0] : '',
            is_token_released: Boolean(ses.is_token_released),
            room_status: ses.session_status || 'ready',
            allocated_count: ses.allocated_count || 0,
            in_progress_count: ses.in_progress_count || 0,
            submitted_count: ses.submitted_count || 0,
            not_started_count: ses.not_started_count || 0,
            subject_name: sch.subject_name,
            subject_code: sch.subject_code,
            bank_soal_title: sch.bank_soal_title,
            bank_soal_total_questions: sch.bank_soal_total_questions,
            target_class_names: sch.target_class_names || [],
            duration_minutes: sch.duration_minutes,
            schedule_status: sch.status,
            session_name: ses.session_name,
            session_code: ses.session_code,
            start_time: ses.start_time,
            end_time: ses.end_time
          })
        }
      })
    } else {
      const groupKey = `regular_${sch.id}`
      const cardId = `${sch.id}_all`
      groupsMap.set(groupKey, {
        session_id: '',
        session_name: 'Sesi Reguler',
        session_code: 'SESI-ALL',
        start_time: sch.start_time || '',
        end_time: sch.end_time || '',
        session_status: sch.status,
        room_cards: [{
          cardId,
          schedule_id: sch.id,
          session_id: '',
          room_id: '',
          schedule_room_id: '',
          room_name: 'Semua Ruangan',
          room_code: '',
          teacher_id: '',
          teacher_name: '',
          room_token: '',
          is_token_released: false,
          room_status: sch.status,
          allocated_count: 0,
          in_progress_count: 0,
          submitted_count: 0,
          not_started_count: 0,
          subject_name: sch.subject_name,
          subject_code: sch.subject_code,
          bank_soal_title: sch.bank_soal_title,
          bank_soal_total_questions: sch.bank_soal_total_questions,
          target_class_names: sch.target_class_names || [],
          duration_minutes: sch.duration_minutes,
          schedule_status: sch.status,
          session_name: 'Sesi Reguler',
          session_code: 'SESI-ALL',
          start_time: sch.start_time,
          end_time: sch.end_time
        }]
      })
    }
  })

  return Array.from(groupsMap.values()).sort((a, b) => (a.start_time || '').localeCompare(b.start_time || ''))
})

const allRoomCards = computed(() => {
  const cards = []
  todaySessionGroups.value.forEach(g => {
    cards.push(...g.room_cards)
  })
  return cards
})

const totalTodayRoomsCount = computed(() => {
  return allRoomCards.value.length
})

const otherSchedules = computed(() => {
  return schedulesList.value.filter(s => s.exam_date !== todayDateStr.value && s.status !== 'draft')
})

// Kartu Ruangan yang sedang aktif dipantau
const activeCard = computed(() => {
  return allRoomCards.value.find(c => c.cardId === selectedSessionCardId.value) || null
})

// Helper Badge Status Ruangan
const getRoomStatusBadge = (card) => {
  if (card.room_status === 'completed' || card.schedule_status === 'completed') {
    return { label: 'Selesai', class: 'bg-blue-50 text-blue-800 border-blue-200' }
  }
  if (card.allocated_count > 0 && card.submitted_count >= card.allocated_count) {
    return { label: 'Selesai', class: 'bg-blue-50 text-blue-800 border-blue-200' }
  }
  if (card.in_progress_count > 0 || card.is_token_released) {
    return { label: 'Berlangsung', class: 'bg-emerald-50 text-emerald-800 border-emerald-200 animate-pulse' }
  }
  return { label: 'Siap', class: 'bg-brand-cream text-brand-dark border-brand-border' }
}

// Helper Badge Status Sesi
const getSessionStatusBadge = (group) => {
  const cards = group.room_cards || []
  const allCompleted = cards.length > 0 && cards.every(c => c.room_status === 'completed')
  if (allCompleted) {
    return { label: 'Selesai', class: 'bg-blue-50 text-blue-800 border-blue-200' }
  }
  const totalAlloc = cards.reduce((acc, c) => acc + (c.allocated_count || 0), 0)
  const totalSub = cards.reduce((acc, c) => acc + (c.submitted_count || 0), 0)
  const totalInProg = cards.reduce((acc, c) => acc + (c.in_progress_count || 0), 0)

  if (totalAlloc > 0 && totalSub >= totalAlloc) {
    return { label: 'Selesai', class: 'bg-blue-50 text-blue-800 border-blue-200' }
  }
  if (totalInProg > 0 || cards.some(c => c.is_token_released)) {
    return { label: 'Berlangsung', class: 'bg-emerald-50 text-emerald-800 border-emerald-200 animate-pulse' }
  }
  return { label: 'Siap', class: 'bg-brand-cream text-brand-dark border-brand-border' }
}

// Ruangan & Token untuk Kartu/Sesi yang Sedang Aktif Dipantau
const activeCardRooms = computed(() => {
  if (scheduleRoomsList.value && scheduleRoomsList.value.length > 0) {
    if (selectedSessionId.value) {
      const match = scheduleRoomsList.value.filter(r => r.session_id === selectedSessionId.value)
      if (match.length > 0) return match
    }
    return scheduleRoomsList.value
  }
  if (activeCard.value?.rooms && activeCard.value.rooms.length > 0) {
    return activeCard.value.rooms
  }
  return []
})

// Jadwal yang sedang aktif dipantau
const activeSchedule = computed(() => {
  return schedulesList.value.find(s => s.id === selectedScheduleId.value) || null
})

// Kegiatan yang Sedang Terpilih
const selectedEvent = computed(() => {
  return eventsList.value.find(e => String(e.id) === String(selectedEventId.value)) || null
})

// State Data Monitoring
const isLoadingEvents = ref(true)
const isLoadingSchedules = ref(false)
const isLoadingMonitoring = ref(false)
const errorMessage = ref('')

const scheduleDetail = ref(null)
const summaryStats = ref({
  total_rooms: 0,
  total_allocated: 0,
  present_count: 0,
  absent_count: 0,
  in_progress_count: 0,
  submitted_count: 0,
  disconnect_count: 0,
  not_started_count: 0
})
const students = ref([])

// Polling Interval di Latar Belakang (15 detik)
let pollingTimer = null

// State Modal Aksi Panitia
const isActionModalOpen = ref(false)
const isSubmittingAction = ref(false)
const activeStudent = ref(null)
const selectedActionType = ref('unlock_exam') // 'unlock_exam' | 'lock_exam' | 'reset_login' | 'force_submit' | 'reset_exam'
const actionReason = ref('')

const actionModalTitle = computed(() => {
  switch (selectedActionType.value) {
    case 'unlock_exam':
      return 'Buka Kunci Layar Siswa (Pelanggaran)'
    case 'lock_exam':
      return 'Kunci Sesi Ujian Siswa (Pelanggaran)'
    case 'reset_login':
      return 'Reset Login Siswa (Lepas Perangkat)'
    case 'force_submit':
      return 'Paksa Selesai Ujian Siswa'
    case 'reset_exam':
      return 'Reset Ujian Total (Hapus Jawaban)'
    default:
      return 'Konfirmasi Tindakan Panitia'
  }
})

const actionModalThemeClass = computed(() => {
  switch (selectedActionType.value) {
    case 'unlock_exam':
      return 'bg-emerald-50 border-emerald-200 text-emerald-950'
    case 'lock_exam':
      return 'bg-red-50 border-red-200 text-red-950'
    case 'reset_login':
      return 'bg-amber-50 border-amber-200 text-amber-950'
    case 'force_submit':
      return 'bg-blue-50 border-blue-200 text-blue-950'
    case 'reset_exam':
      return 'bg-red-50 border-red-200 text-red-950'
    default:
      return 'bg-brand-cream/50 border-brand-border text-brand-dark'
  }
})

const actionSubmitButtonClass = computed(() => {
  switch (selectedActionType.value) {
    case 'unlock_exam':
      return 'bg-emerald-700 hover:bg-emerald-800'
    case 'lock_exam':
      return 'bg-red-700 hover:bg-red-800'
    case 'reset_login':
      return 'bg-amber-700 hover:bg-amber-800'
    case 'force_submit':
      return 'bg-blue-700 hover:bg-blue-800'
    case 'reset_exam':
      return 'bg-red-700 hover:bg-red-800'
    default:
      return 'bg-brand-primary hover:bg-brand-primaryDark'
  }
})

const actionSubmitButtonText = computed(() => {
  if (isSubmittingAction.value) return 'Memproses...'
  switch (selectedActionType.value) {
    case 'unlock_exam':
      return 'Buka Kunci Layar'
    case 'lock_exam':
      return 'Kunci Sesi Sekarang'
    case 'reset_login':
      return 'Reset Login Perangkat'
    case 'force_submit':
      return 'Selesaikan Ujian'
    case 'reset_exam':
      return 'Reset Ujian Total'
    default:
      return 'Terapkan Aksi'
  }
})

// State Salin Token
const copiedToken = ref(false)

// Memuat Daftar Jadwal untuk Event Terpilih
const loadEventSchedules = async (eventId) => {
  if (!eventId) {
    schedulesList.value = []
    return
  }
  isLoadingSchedules.value = true
  try {
    const res = await examCenterApi.getSchedules(eventId)
    schedulesList.value = res.data?.data || []

    // Sesuai permintaan pengguna:
    // Secara default halaman monitoring TIDAK menampilkan data tabel apapun sebelum mengklik card.
    // Jika ada route query schedule_id yang diberikan secara eksplisit, gunakan itu.
    if (route.query.schedule_id) {
      selectedScheduleId.value = route.query.schedule_id
      selectedSessionId.value = route.query.session_id || ''
      selectedRoomId.value = route.query.room_id || ''
      if (selectedSessionId.value || selectedRoomId.value) {
        selectedSessionCardId.value = `${route.query.schedule_id}_${selectedSessionId.value}_${selectedRoomId.value}`
      }
    } else {
      selectedScheduleId.value = ''
      selectedSessionId.value = ''
      selectedRoomId.value = ''
      selectedSessionCardId.value = ''
    }
  } catch (err) {
    console.error('Gagal memuat jadwal mapel kegiatan:', err)
  } finally {
    isLoadingSchedules.value = false
  }
}

// Inisialisasi Halaman
const initPage = async () => {
  isLoadingEvents.value = true
  errorMessage.value = ''
  try {
    const [eventsRes, roomsRes] = await Promise.all([
      examCenterApi.getEvents(),
      examCenterApi.getRooms()
    ])
    eventsList.value = eventsRes.data?.data || []
    masterRoomsList.value = roomsRes.data?.data || []

    if (!selectedEventId.value && eventsList.value.length > 0) {
      const activeEvent = eventsList.value.find(e => e.status === 'ongoing' || e.status === 'active' || e.status === 'ready')
      selectedEventId.value = String(activeEvent ? activeEvent.id : eventsList.value[0].id)
    }

    if (selectedEventId.value) {
      updateQueryParams()
      await loadEventSchedules(selectedEventId.value)
      // Ambil ringkasan event untuk 5 stat cards di atas
      await fetchEventSummaryStats()
      // Jika ada selectedScheduleId dari query, muat tabel monitoringnya
      if (selectedScheduleId.value) {
        await fetchMonitoringData()
      }
    }
  } catch (err) {
    console.error('Gagal menginisialisasi modul monitoring:', err)
    errorMessage.value = 'Gagal memuat daftar kegiatan ujian sekolah. Silakan muat ulang halaman.'
  } finally {
    isLoadingEvents.value = false
  }
}

// Ambil Ringkasan Statistik Event untuk 5 Stat Card Atas
const fetchEventSummaryStats = async () => {
  if (!selectedEventId.value) return
  try {
    const res = await examCenterApi.getEventMonitoring(selectedEventId.value, {})
    const data = res.data?.data
    if (data?.summary) {
      summaryStats.value = data.summary
    }
  } catch (err) {
    console.warn('Gagal memuat ringkasan event:', err)
  }
}

// Reset Data Monitoring saat Data Kosong
const resetMonitoringData = () => {
  scheduleDetail.value = null
  scheduleRoomsList.value = []
  students.value = []
}

// Handler Pemilihan Kartu Ruangan Ujian (Opsi 1)
const selectRoomCard = async (card) => {
  if (selectedSessionCardId.value === card.cardId) {
    // Jika kartu yang sama diklik kembali, tutup tabel monitoring
    selectedSessionCardId.value = ''
    selectedScheduleId.value = ''
    selectedSessionId.value = ''
    selectedRoomId.value = ''
    updateQueryParams()
    resetMonitoringData()
  } else {
    selectedSessionCardId.value = card.cardId
    selectedScheduleId.value = card.schedule_id
    selectedSessionId.value = card.session_id || ''
    selectedRoomId.value = card.room_id || ''
    updateQueryParams()
    await fetchMonitoringData()
  }
}

// Handler Pemilihan Kartu Tanggal Lainnya
const selectOtherScheduleCard = (sch) => {
  const pseudoCard = {
    cardId: `${sch.id}_other`,
    schedule_id: sch.id,
    session_id: '',
    room_id: '',
    schedule_room_id: '',
    room_name: 'Semua Ruangan',
    room_code: '',
    teacher_id: '',
    teacher_name: '',
    room_token: '',
    is_token_released: false,
    room_status: sch.status,
    allocated_count: 0,
    in_progress_count: 0,
    submitted_count: 0,
    not_started_count: 0,
    subject_name: sch.subject_name,
    subject_code: sch.subject_code,
    bank_soal_title: sch.bank_soal_title,
    bank_soal_total_questions: sch.bank_soal_total_questions,
    target_class_names: sch.target_class_names || [],
    duration_minutes: sch.duration_minutes,
    schedule_status: sch.status,
    session_name: 'Sesi Reguler',
    session_code: 'SESI-ALL',
    start_time: sch.start_time,
    end_time: sch.end_time
  }
  selectRoomCard(pseudoCard)
}

// Memuat Data Monitoring Real-time dari Backend (Level Sesi & Ruang Jadwal)
const fetchMonitoringData = async (isBackground = false) => {
  if (!selectedScheduleId.value) {
    resetMonitoringData()
    return
  }

  if (!isBackground) {
    isLoadingMonitoring.value = true
  }

  try {
    const params = {
      session_id: selectedSessionId.value || undefined,
      room_id: selectedRoomId.value || undefined,
      search: searchQuery.value.trim() || undefined
    }

    const res = await examCenterApi.getScheduleMonitoring(selectedScheduleId.value, params)
    const data = res.data?.data

    if (data) {
      scheduleDetail.value = data.schedule
      scheduleRoomsList.value = data.rooms || []
      summaryStats.value = data.summary || summaryStats.value
      students.value = data.students || []
    }
  } catch (err) {
    console.error('Gagal menyinkronkan data monitoring jadwal:', err)
    if (!isBackground) {
      toastStore.error('Sinkronisasi Gagal', 'Terjadi kesalahan saat memuat status real-time ujian.')
    }
  } finally {
    if (!isBackground) {
      isLoadingMonitoring.value = false
    }
  }
}

// Handler Perubahan Event Ujian
const handleEventChange = async () => {
  selectedScheduleId.value = ''
  selectedSessionId.value = ''
  selectedRoomId.value = ''
  selectedSessionCardId.value = ''
  updateQueryParams()
  resetMonitoringData()
  await loadEventSchedules(selectedEventId.value)
  await fetchEventSummaryStats()
}

// Sinkronisasi Query URL Bersih
const updateQueryParams = () => {
  const query = {}
  if (selectedEventId.value) query.event_id = selectedEventId.value
  if (selectedScheduleId.value) query.schedule_id = selectedScheduleId.value
  if (selectedSessionId.value) query.session_id = selectedSessionId.value
  if (selectedRoomId.value) query.room_id = selectedRoomId.value
  router.replace({ query })
}

// Filter Siswa di Sisi Klien untuk Responsivitas Cepat (Hanya Pencarian)
const filteredStudents = computed(() => {
  let list = students.value
  if (searchQuery.value.trim()) {
    const q = searchQuery.value.trim().toLowerCase()
    list = list.filter(s =>
      s.student_name?.toLowerCase().includes(q) ||
      s.student_nisn?.toLowerCase().includes(q) ||
      s.student_username?.toLowerCase().includes(q) ||
      s.student_class?.toLowerCase().includes(q) ||
      s.room_name?.toLowerCase().includes(q)
    )
  }
  return list
})

// Setup Polling Interval (Background, 15 detik)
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
  toastStore.info('Token Disalin', `Token ruangan ${token} berhasil disalin ke papan klip.`)
  setTimeout(() => {
    copiedToken.value = false
  }, 2000)
}

// Rilis Token untuk Ruang Tertentu
const handleReleaseRoomToken = async (room) => {
  const scheduleRoomId = room.schedule_room_id || room.id
  if (!scheduleRoomId) return

  const roomName = room.room_name || 'Ruangan'
  const confirmed = await confirmStore.ask({
    title: 'Konfirmasi Rilis Token Ruangan',
    message: `Rilis token ujian untuk ruangan ${roomName} (${room.room_code || '-'})?\n\nToken baru akan aktif dan dapat digunakan siswa di lab untuk membuka naskah ujian.`,
    confirmText: 'Ya, Rilis Token',
    confirmVariant: 'primary'
  })
  if (!confirmed) return

  try {
    const res = await examCenterApi.releaseRoomToken(scheduleRoomId)
    const token = res.data?.data?.room_token || ''
    toastStore.success('Token Dirilis', `Token ${token} untuk ${roomName} berhasil diaktifkan.`)
    await loadEventSchedules(selectedEventId.value)
    await fetchMonitoringData(true)
  } catch (err) {
    toastStore.error('Gagal Merilis Token', err.response?.data?.message || 'Terjadi kesalahan sistem saat merilis token.')
  }
}

// Rilis / Generate Ulang Token untuk Seluruh Ruang
const handleReleaseAllTokens = async () => {
  if (!selectedEventId.value) return

  if (selectedScheduleId.value) {
    const currentSch = schedulesList.value.find(s => s.id === selectedScheduleId.value)
    const schTitle = currentSch ? currentSch.subject_name : 'Mata Pelajaran Ini'
    const confirmed = await confirmStore.ask({
      title: 'Rilis Token Seluruh Ruangan Mapel Ini',
      message: `Generate dan rilis token baru untuk seluruh ruangan pada mapel "${schTitle}"?\n\nToken baru akan aktif untuk semua ruangan dan sesi pengerjaan mapel ini.`,
      confirmText: 'Ya, Rilis Token Mapel Ini',
      confirmVariant: 'primary'
    })
    if (!confirmed) return

    try {
      await examCenterApi.releaseAllScheduleTokens(selectedScheduleId.value)
      toastStore.success('Token Berhasil Dirilis', `Token seluruh ruangan untuk ${schTitle} telah berhasil diaktifkan.`)
      await loadEventSchedules(selectedEventId.value)
      await fetchMonitoringData(true)
    } catch (err) {
      toastStore.error('Gagal Merilis Token', err.response?.data?.message || 'Terjadi kesalahan sistem saat merilis token.')
    }
  } else {
    const confirmed = await confirmStore.ask({
      title: 'Rilis Token Seluruh Ruangan',
      message: `Generate dan rilis token baru untuk seluruh ruangan pada kegiatan "${selectedEvent.value?.title || 'Ujian'}"?\n\nJika ruangan sudah memiliki token sebelumnya, token lama akan diganti dengan token baru. Siswa yang belum mulai ujian harus memasukkan token baru tersebut.`,
      confirmText: 'Ya, Rilis Semua Token',
      confirmVariant: 'primary'
    })
    if (!confirmed) return

    try {
      await examCenterApi.releaseAllEventTokens(selectedEventId.value)
      toastStore.success('Token Berhasil Dirilis', 'Token baru untuk seluruh ruangan ujian telah berhasil digenerate dan diaktifkan.')
      await loadEventSchedules(selectedEventId.value)
      await fetchMonitoringData(true)
    } catch (err) {
      toastStore.error('Gagal Merilis Token', err.response?.data?.message || 'Terjadi kesalahan sistem saat merilis token.')
    }
  }
}

// State Dropdown Aksi Panitia
const activeDropdownAttemptId = ref(null)

const toggleDropdown = (attemptId) => {
  if (activeDropdownAttemptId.value === attemptId) {
    activeDropdownAttemptId.value = null
  } else {
    activeDropdownAttemptId.value = attemptId
  }
}

const closeDropdown = () => {
  activeDropdownAttemptId.value = null
}

const handleClickOutside = (e) => {
  if (!e.target.closest('.action-dropdown-container')) {
    activeDropdownAttemptId.value = null
  }
}

// Modal Aksi Panitia (Reset Login / Force Submit / Reset Exam)
const openActionModal = (student, actionType) => {
  activeStudent.value = student
  selectedActionType.value = actionType
  actionReason.value = ''
  isActionModalOpen.value = true
  activeDropdownAttemptId.value = null
}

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
      successMessage = `Kunci layar untuk ${activeStudent.value.student_name} telah dibuka. Lembar ujian langsung aktif di mejanya.`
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
    toastStore.error('Gagal Memproses Aksi', err.response?.data?.message || 'Terjadi kesalahan pada server saat memproses aksi.')
  } finally {
    isSubmittingAction.value = false
  }
}

// Helper Badge Status Sesi Siswa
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
      return { label: 'Belum Masuk', class: 'bg-gray-50 text-gray-700 border-gray-300' }
  }
}

// Helper Format Sisa Waktu (Detik ke MM:SS)
const formatRemainingTime = (seconds) => {
  if (seconds === null || seconds === undefined || seconds < 0) return '-'
  const mins = Math.floor(seconds / 60)
  const secs = seconds % 60
  return `${String(mins).padStart(2, '0')}:${String(secs).padStart(2, '0')}`
}

// Helper Format Jam Saja (HH:MM:SS)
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

// Helper Perhitungan Waktu Selesai (Aktual Submit atau Target Deadline)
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
      const durationMin = scheduleDetail.value?.duration_minutes || 60
      const nominalEnd = new Date(start.getTime() + durationMin * 60 * 1000)

      let effectiveEnd = nominalEnd
      if (scheduleDetail.value?.end_time && scheduleDetail.value?.exam_date) {
        const sEnd = scheduleDetail.value.end_time.trim()
        const sEndTime = sEnd.length === 5 ? sEnd + ':00' : sEnd
        const sessionEnd = new Date(`${scheduleDetail.value.exam_date}T${sEndTime}`)
        if (!isNaN(sessionEnd.getTime()) && sessionEnd < nominalEnd) {
          effectiveEnd = sessionEnd
        }
      }

      return formatTimeOnly(effectiveEnd.toISOString())
    } catch {
      return '-'
    }
  }
  return '-'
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
    <div class="space-y-5">

      <!-- Header Pemantauan Ujian -->
      <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3 pb-4 border-b border-brand-border">
        <div>
          <h2 class="text-base font-bold text-brand-dark flex items-center gap-2">
            <span>Monitoring Ujian Siswa Real-time</span>
          </h2>
          <div class="text-xs text-brand-muted mt-0.5 flex flex-wrap items-center gap-2">
            <span>Kegiatan:</span>
            <template v-if="selectedEvent">
              <span class="font-semibold text-brand-dark">{{ selectedEvent.title }}</span>
              <span
                class="inline-flex items-center px-1.5 py-0.5 rounded text-[10px] font-semibold border"
                :class="selectedEvent.status === 'ongoing' || selectedEvent.status === 'active' 
                  ? 'bg-emerald-50 text-emerald-800 border-emerald-200' 
                  : 'bg-brand-cream text-brand-dark border-brand-border'"
              >
                {{ selectedEvent.status === 'ongoing' || selectedEvent.status === 'active' ? 'Sedang Berlangsung' : (selectedEvent.status === 'ready' ? 'Siap' : (selectedEvent.status === 'completed' ? 'Selesai' : selectedEvent.status)) }}
              </span>
            </template>
            <template v-else-if="isLoadingEvents">
              <span class="italic text-brand-muted">Memuat kegiatan aktif...</span>
            </template>
            <template v-else>
              <span class="text-amber-800">Tidak ada kegiatan aktif</span>
            </template>
          </div>
        </div>

        <div class="flex items-center gap-2">
          <button
            type="button"
            @click="handleReleaseAllTokens"
            :disabled="isLoadingMonitoring || !selectedEventId"
            class="inline-flex items-center gap-1.5 px-3 py-2 rounded-md bg-brand-primary hover:bg-brand-primaryDark text-white text-xs font-semibold transition-colors cursor-pointer shadow-xs disabled:opacity-50"
            title="Generate token baru untuk semua ruangan dalam kegiatan ujian ini"
          >
            <KeyRound class="w-3.5 h-3.5" />
            <span>Rilis Semua Token</span>
          </button>

          <button
            type="button"
            @click="fetchMonitoringData(false)"
            :disabled="isLoadingMonitoring || !selectedScheduleId"
            class="inline-flex items-center gap-1.5 px-3 py-2 rounded-md border border-brand-border bg-white text-xs font-semibold text-brand-dark hover:bg-brand-cream transition-colors cursor-pointer shadow-xs disabled:opacity-50"
            title="Segarkan data monitoring sekarang"
          >
            <RefreshCw class="w-3.5 h-3.5 text-brand-muted" :class="{ 'animate-spin': isLoadingMonitoring }" />
            <span>Segarkan</span>
          </button>
        </div>
      </div>

      <!-- Ringkasan Statistik Eksekutif (5 Stat Cards) -->
      <div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-5 gap-3">
        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Total Peserta</span>
            <Users class="w-4 h-4 text-brand-primary" />
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">{{ summaryStats.total_allocated }} <span class="text-xs font-normal text-brand-muted">Siswa</span></p>
        </div>

        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Sedang Mengerjakan</span>
            <Activity class="w-4 h-4 text-emerald-600" />
          </div>
          <p class="text-xl font-bold text-emerald-700 mt-1">{{ summaryStats.in_progress_count }} <span class="text-xs font-normal text-brand-muted">Siswa</span></p>
        </div>

        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Sudah Selesai</span>
            <CheckCircle2 class="w-4 h-4 text-blue-600" />
          </div>
          <p class="text-xl font-bold text-blue-700 mt-1">{{ summaryStats.submitted_count }} <span class="text-xs font-normal text-brand-muted">Siswa</span></p>
        </div>

        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Sesi Terputus</span>
            <AlertTriangle class="w-4 h-4 text-amber-600" />
          </div>
          <p class="text-xl font-bold text-amber-700 mt-1">{{ summaryStats.disconnect_count }} <span class="text-xs font-normal text-brand-muted">Siswa</span></p>
        </div>

        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Belum Masuk</span>
            <Clock class="w-4 h-4 text-gray-500" />
          </div>
          <p class="text-xl font-bold text-gray-700 mt-1">{{ summaryStats.not_started_count }} <span class="text-xs font-normal text-brand-muted">Siswa</span></p>
        </div>
      </div>

      <!-- GARIS PEMISAH DI BAWAH STAT CARDS -->
      <div class="border-t border-brand-border my-5"></div>

      <!-- BAGIAN KARTU UJIAN HARI INI (FILTER & PEMICU MONITORING) -->
      <div class="space-y-4">
        <div class="flex items-center justify-between">
          <div>
            <h3 class="text-xs font-bold text-brand-dark uppercase tracking-wider flex items-center gap-2">
              <span>Jadwal Ujian Hari Ini ({{ formatIndonesianDate(todayDateStr) }})</span>
            </h3>
            <p class="text-[11px] text-brand-muted mt-0.5">
              Klik salah satu kartu ruangan untuk memantau data pengerjaan siswa secara langsung.
            </p>
          </div>

          <div class="flex items-center gap-2">
            <span class="text-xs font-semibold px-2 py-0.5 rounded bg-brand-cream border border-brand-border text-brand-dark">
              {{ totalTodayRoomsCount }} Ruangan Ujian Hari Ini
            </span>
            <!-- Tombol Opsional Tampilkan Tanggal Lain jika diinginkan panitia -->
            <button
              v-if="otherSchedules.length > 0"
              type="button"
              @click="showOtherDates = !showOtherDates"
              class="text-xs font-semibold text-brand-primary hover:underline cursor-pointer"
            >
              {{ showOtherDates ? 'Sembunyikan Tanggal Lain' : `Jadwal Tanggal Lain (${otherSchedules.length})` }}
            </button>
          </div>
        </div>

        <!-- Daftar Kelompok Sesi (Opsi 1) -->
        <div v-if="todaySessionGroups.length > 0" class="space-y-5">
          <div
            v-for="sessionGroup in todaySessionGroups"
            :key="sessionGroup.session_id || sessionGroup.session_name"
            class="space-y-3"
          >
            <!-- Header Kelompok Sesi -->
            <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-2 px-3.5 py-2.5 rounded-lg bg-brand-cream/50 border border-brand-border/80">
              <div class="flex items-center gap-2.5">
                <span class="inline-flex items-center justify-center w-7 h-7 rounded-md bg-brand-primary/10 text-brand-primary font-bold text-xs border border-brand-primary/20">
                  <Clock class="w-3.5 h-3.5" />
                </span>
                <div>
                  <div class="flex items-center gap-2 flex-wrap">
                    <h4 class="text-xs font-bold text-brand-dark uppercase tracking-wider">
                      {{ sessionGroup.session_name }}
                    </h4>
                    <span v-if="sessionGroup.start_time" class="text-[11px] font-mono font-medium text-brand-muted">
                      ({{ sessionGroup.start_time }} - {{ sessionGroup.end_time }})
                    </span>
                  </div>
                  <p class="text-[10px] text-brand-muted mt-0.5">
                    {{ sessionGroup.room_cards.length }} Ruangan Ujian dialokasikan pada sesi ini
                  </p>
                </div>
              </div>

              <div class="flex items-center gap-2 self-start sm:self-auto">
                <span
                  class="inline-flex items-center px-2 py-0.5 rounded text-[10px] font-semibold border"
                  :class="getSessionStatusBadge(sessionGroup).class"
                >
                  {{ getSessionStatusBadge(sessionGroup).label }}
                </span>
              </div>
            </div>

            <!-- Grid Kartu Ruangan di Bawah Header Sesi -->
            <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-3.5">
              <div
                v-for="card in sessionGroup.room_cards"
                :key="card.cardId"
                @click="selectRoomCard(card)"
                class="p-4 rounded-xl border transition-all cursor-pointer relative bg-white shadow-xs group flex flex-col justify-between"
                :class="selectedSessionCardId === card.cardId
                  ? 'border-brand-primary bg-brand-primary/5 ring-2 ring-brand-primary/30 shadow-sm'
                  : 'border-brand-border hover:border-brand-primary/50 hover:bg-brand-cream/30'"
              >
                <div>
                  <!-- Bar Atas Kartu Ruangan: Ruangan, Kode & Status -->
                  <div class="flex items-center justify-between gap-2 mb-2">
                    <div class="flex items-center gap-1.5 min-w-0">
                      <span class="p-1 rounded bg-brand-cream border border-brand-border text-brand-dark shrink-0">
                        <DoorOpen class="w-3.5 h-3.5" />
                      </span>
                      <div class="min-w-0">
                        <h4 class="text-xs font-bold text-brand-dark group-hover:text-brand-primary transition-colors truncate">
                          {{ card.room_name }}
                        </h4>
                        <span v-if="card.room_code" class="text-[10px] text-brand-muted font-mono block -mt-0.5">
                          {{ card.room_code }}
                        </span>
                      </div>
                    </div>

                    <div class="flex items-center gap-1.5 shrink-0">
                      <span
                        class="inline-flex items-center px-1.5 py-0.5 rounded text-[10px] font-semibold border"
                        :class="getRoomStatusBadge(card).class"
                      >
                        {{ getRoomStatusBadge(card).label }}
                      </span>
                      <span v-if="selectedSessionCardId === card.cardId" class="inline-flex items-center gap-1 px-1.5 py-0.5 rounded bg-brand-primary text-white text-[10px] font-bold shadow-2xs">
                        <Check class="w-2.5 h-2.5" />
                        <span>Dipantau</span>
                      </span>
                    </div>
                  </div>

                  <!-- Judul Mapel & Durasi -->
                  <div class="mt-2.5">
                    <h5 class="text-sm font-bold text-brand-dark group-hover:text-brand-primary transition-colors line-clamp-1 leading-snug">
                      {{ card.subject_name }}
                    </h5>
                    <p class="text-[11px] text-brand-muted truncate mt-0.5 font-medium">
                      {{ card.subject_code ? `Kode: ${card.subject_code} • ` : '' }}{{ card.duration_minutes }} Menit
                    </p>
                  </div>

                  <!-- Metadata: Pengawas, Kelas, Soal -->
                  <div class="mt-2.5 space-y-1.5 text-xs">
                    <div class="flex items-start gap-1.5 text-brand-dark">
                      <UserCheck class="w-3.5 h-3.5 text-brand-muted shrink-0 mt-0.5" />
                      <span class="text-brand-muted shrink-0 text-[11px]">Pengawas:</span>
                      <span class="font-medium text-[11px] text-brand-dark truncate">
                        {{ card.teacher_name || 'Belum Ditentukan' }}
                      </span>
                    </div>
                    <div class="flex items-start gap-1.5 text-brand-dark">
                      <GraduationCap class="w-3.5 h-3.5 text-brand-muted shrink-0 mt-0.5" />
                      <span class="text-brand-muted shrink-0 text-[11px]">Kelas:</span>
                      <span class="font-medium text-[11px] text-brand-dark line-clamp-1">
                        {{ card.target_class_names?.length ? card.target_class_names.join(', ') : 'Semua Kelas' }}
                      </span>
                    </div>
                    <div class="flex items-start gap-1.5 text-brand-dark">
                      <BookOpen class="w-3.5 h-3.5 text-brand-muted shrink-0 mt-0.5" />
                      <span class="text-brand-muted shrink-0 text-[11px]">Soal:</span>
                      <span class="font-medium text-[11px] text-brand-dark truncate">
                        {{ card.bank_soal_title ? `${card.bank_soal_title} (${card.bank_soal_total_questions} Soal)` : 'Belum ditautkan' }}
                      </span>
                    </div>
                  </div>

                  <!-- Token Ruangan CBT -->
                  <div class="mt-3 p-2 rounded-lg bg-brand-cream/80 border border-brand-border flex items-center justify-between gap-2">
                    <div class="flex items-center gap-1.5 min-w-0">
                      <span class="text-[11px] font-semibold text-brand-muted shrink-0">Token:</span>
                      <span
                        v-if="card.room_token"
                        class="px-2 py-0.5 rounded bg-white border border-brand-border font-mono font-bold text-xs text-brand-dark tracking-wider shadow-2xs"
                      >
                        {{ card.room_token }}
                      </span>
                      <span v-else class="text-[11px] text-brand-muted italic">
                        Belum Digenerate
                      </span>
                    </div>

                    <div class="flex items-center gap-1 shrink-0">
                      <span
                        v-if="card.is_token_released"
                        class="px-1.5 py-0.5 rounded text-[9px] font-bold bg-emerald-100 text-emerald-800 border border-emerald-200"
                      >
                        Aktif
                      </span>
                      <span
                        v-else-if="card.room_token"
                        class="px-1.5 py-0.5 rounded text-[9px] font-bold bg-amber-100 text-amber-800 border border-amber-200"
                      >
                        Tertahan
                      </span>
                      <button
                        v-if="card.room_token"
                        type="button"
                        @click.stop="copyToken(card.room_token)"
                        class="p-1 rounded hover:bg-white text-brand-muted hover:text-brand-dark transition-colors cursor-pointer border border-transparent hover:border-brand-border"
                        title="Salin Token Ruangan"
                      >
                        <Copy class="w-3 h-3" />
                      </button>
                    </div>
                  </div>
                </div>

                <!-- Footer: Statistik Siswa di Ruangan & CTA -->
                <div class="mt-3 pt-2.5 border-t border-brand-border/60">
                  <div class="grid grid-cols-4 gap-1 text-[11px] mb-2 font-medium text-center">
                    <div class="p-1 rounded bg-brand-cream/50">
                      <span class="block text-[10px] text-brand-muted">Total</span>
                      <strong class="text-brand-dark font-semibold">{{ card.allocated_count }}</strong>
                    </div>
                    <div class="p-1 rounded bg-emerald-50/70 border border-emerald-100">
                      <span class="block text-[10px] text-emerald-700">Mengerjakan</span>
                      <strong class="text-emerald-800 font-semibold">{{ card.in_progress_count }}</strong>
                    </div>
                    <div class="p-1 rounded bg-blue-50/70 border border-blue-100">
                      <span class="block text-[10px] text-blue-700">Selesai</span>
                      <strong class="text-blue-800 font-semibold">{{ card.submitted_count }}</strong>
                    </div>
                    <div class="p-1 rounded bg-gray-50 border border-gray-100">
                      <span class="block text-[10px] text-gray-500">Belum</span>
                      <strong class="text-gray-700 font-semibold">{{ card.not_started_count }}</strong>
                    </div>
                  </div>
                  <div class="flex items-center justify-end text-[11px] font-semibold text-brand-primary">
                    <span class="flex items-center gap-1 group-hover:translate-x-0.5 transition-transform">
                      <span>{{ selectedSessionCardId === card.cardId ? 'Tutup Pantauan Ruang' : 'Pantau Ruangan Ini' }}</span>
                      <ArrowRight class="w-3 h-3" />
                    </span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- State Kosong Jika Tidak Ada Jadwal Hari Ini -->
        <div v-else class="p-6 rounded-xl border border-brand-border bg-brand-surface text-center space-y-1.5 shadow-xs">
          <CalendarDays class="w-7 h-7 text-brand-muted mx-auto" />
          <h4 class="text-xs font-bold text-brand-dark">Tidak Ada Jadwal Ujian Hari Ini</h4>
          <p class="text-[11px] text-brand-muted max-w-sm mx-auto">
            Tidak ada mata pelajaran yang dijadwalkan pada hari ini ({{ formatIndonesianDate(todayDateStr) }}).
          </p>
        </div>

        <!-- Kartu Tanggal Lain (Jika Ditampilkan) -->
        <div v-if="showOtherDates && otherSchedules.length > 0" class="pt-2 space-y-2">
          <span class="text-[11px] font-bold text-brand-muted uppercase tracking-wider block">
            Jadwal Ujian Tanggal Lainnya:
          </span>
          <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-3.5">
            <div
              v-for="sch in otherSchedules"
              :key="sch.id"
              @click="selectOtherScheduleCard(sch)"
              class="p-4 rounded-xl border transition-all cursor-pointer relative bg-white shadow-xs group"
              :class="selectedScheduleId === sch.id
                ? 'border-brand-primary bg-brand-primary/5 ring-2 ring-brand-primary/30 shadow-sm'
                : 'border-brand-border hover:border-brand-primary/50 hover:bg-brand-cream/30'"
            >
              <div class="space-y-2">
                <div class="flex items-center justify-between">
                  <h4 class="text-xs font-bold text-brand-dark group-hover:text-brand-primary transition-colors">
                    {{ sch.subject_name }}
                  </h4>
                  <span class="text-[10px] text-brand-muted font-mono font-medium">
                    {{ sch.exam_date }}
                  </span>
                </div>
                <div class="text-[11px] text-brand-muted flex items-center gap-2">
                  <span>{{ sch.start_time }} - {{ sch.end_time }}</span>
                  <span>•</span>
                  <span>{{ sch.duration_minutes }} Menit</span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- DEFAULT STATE: BELUM ADA KARTU YANG DIKLIK -->
      <div
        v-if="!selectedScheduleId"
        class="bg-brand-surface rounded-xl border border-dashed border-brand-border p-10 text-center space-y-2.5 mt-2"
      >
        <div class="w-12 h-12 rounded-full bg-brand-cream border border-brand-border flex items-center justify-center mx-auto text-brand-muted">
          <Activity class="w-6 h-6 text-brand-primary" />
        </div>
        <h4 class="text-sm font-bold text-brand-dark">Pilih Jadwal Ujian di Atas</h4>
        <p class="text-xs text-brand-muted max-w-md mx-auto leading-relaxed">
          Silakan klik salah satu kartu ruangan di atas untuk membuka tabel pemantauan sesi, waktu mulai/selesai, dan progres pengerjaan siswa secara langsung.
        </p>
      </div>

      <!-- TABEL MONITORING SISWA (MUNCUL SETELAH KARTU DIKLIK) -->
      <div v-else class="bg-brand-surface rounded-lg border border-brand-border overflow-hidden shadow-xs mt-4">

        <!-- Toolbar Kontrol: INFORMASI JADWAL, SELESAIKAN UJIAN & PENCARIAN NAMA -->
        <div class="p-3.5 border-b border-brand-border flex flex-col md:flex-row md:items-center justify-between gap-3 bg-brand-cream/30 text-xs">
          <!-- Kiri: Info Ujian Terpilih Ringkas -->
          <div class="flex items-center gap-2.5 min-w-0 flex-wrap">
            <span class="font-bold text-brand-dark text-sm truncate">
              {{ activeCard?.subject_name || scheduleDetail?.subject_name || activeSchedule?.subject_name || 'Ujian Terpilih' }}
            </span>
            <span v-if="activeCard?.session_name" class="px-2 py-0.5 rounded bg-brand-primary/10 text-brand-primary font-bold text-[11px] shrink-0 border border-brand-primary/20">
              {{ activeCard.session_name }}
            </span>
            <span v-if="activeCard?.room_name" class="px-2 py-0.5 rounded bg-white border border-brand-border font-bold text-brand-dark text-[11px] shrink-0">
              {{ activeCard.room_name }}
            </span>
            <span class="text-stone-300 hidden sm:inline">&bull;</span>
            <span class="text-brand-muted font-medium hidden sm:inline">
              {{ activeCard?.start_time || scheduleDetail?.start_time || activeSchedule?.start_time }} - {{ activeCard?.end_time || scheduleDetail?.end_time || activeSchedule?.end_time }} ({{ activeCard?.duration_minutes || scheduleDetail?.duration_minutes || activeSchedule?.duration_minutes }} Menit)
            </span>
            <span class="text-stone-300 hidden sm:inline">&bull;</span>
            <span class="px-2 py-0.5 rounded bg-brand-cream border border-brand-border text-brand-dark font-semibold text-[11px] shrink-0">
              {{ filteredStudents.length }} Peserta
            </span>
          </div>

          <!-- Kanan: SATU-SATUNYA FILTER (Pencarian Nama Siswa / NISN) -->
          <div class="flex items-center gap-2.5 w-full md:w-auto">
            <div class="relative w-full md:w-64">
              <Search class="w-3.5 h-3.5 absolute left-2.5 top-2.5 text-brand-muted" />
              <input
                type="text"
                v-model="searchQuery"
                placeholder="Cari nama, NISN, meja..."
                class="w-full pl-8 pr-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark placeholder:text-brand-muted/70 focus:ring-1 focus:ring-brand-primary focus:outline-none"
              />
            </div>
          </div>
        </div>

        <!-- Strip Token Masuk CBT Ruangan Aktif -->
        <div
          v-if="activeCard || activeCardRooms.length > 0"
          class="px-3.5 py-2.5 bg-brand-cream/40 border-b border-brand-border flex flex-wrap items-center justify-between gap-3 text-xs"
        >
          <div class="flex items-center gap-3 flex-wrap">
            <div class="flex items-center gap-2">
              <span class="font-bold text-brand-dark flex items-center gap-1.5 shrink-0 text-xs">
                <DoorOpen class="w-3.5 h-3.5 text-brand-muted" />
                <span>Token {{ activeCard?.room_name || 'Ruangan' }}:</span>
              </span>
              <div class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-md bg-white border border-brand-border shadow-2xs font-mono text-xs">
                <span class="font-bold text-brand-dark tracking-wider text-sm">{{ activeCard?.room_token || '-' }}</span>
                <span
                  class="px-1.5 py-0.2 rounded text-[9px] font-bold"
                  :class="activeCard?.is_token_released ? 'bg-emerald-100 text-emerald-800 border border-emerald-200' : 'bg-amber-100 text-amber-800 border border-amber-200'"
                >
                  {{ activeCard?.is_token_released ? 'Aktif' : 'Belum Rilis' }}
                </span>
                <button
                  v-if="activeCard?.room_token"
                  type="button"
                  @click="copyToken(activeCard.room_token)"
                  class="p-0.5 rounded hover:bg-brand-cream text-brand-muted hover:text-brand-dark cursor-pointer ml-0.5"
                  title="Salin Token Ruangan"
                >
                  <Copy class="w-3 h-3" />
                </button>
              </div>
            </div>

            <!-- Info Pengawas Ruangan -->
            <div v-if="activeCard?.teacher_name" class="flex items-center gap-1.5 text-brand-dark text-xs px-2.5 py-1 rounded-md bg-white border border-brand-border shadow-2xs">
              <UserCheck class="w-3.5 h-3.5 text-brand-primary" />
              <span class="text-brand-muted text-[11px]">Pengawas:</span>
              <span class="font-semibold text-[11px]">{{ activeCard.teacher_name }}</span>
            </div>
          </div>

          <!-- Aksi Cepat Token -->
          <div class="flex items-center gap-2 shrink-0">
            <button
              v-if="activeCard?.schedule_room_id"
              type="button"
              @click="handleReleaseRoomToken(activeCard)"
              class="px-2.5 py-1 rounded border border-brand-border bg-white hover:bg-brand-cream text-brand-dark font-medium text-xs flex items-center gap-1.5 transition-colors cursor-pointer shadow-2xs"
              title="Rilis atau perbarui token untuk ruangan ini"
            >
              <KeyRound class="w-3 h-3 text-brand-primary" />
              <span>Rilis Token Ruang Ini</span>
            </button>
            <button
              type="button"
              @click="handleReleaseAllTokens"
              class="px-2.5 py-1 rounded border border-brand-border bg-white hover:bg-brand-cream text-brand-dark font-medium text-xs flex items-center gap-1.5 transition-colors cursor-pointer shadow-2xs"
              title="Generate dan rilis ulang token untuk seluruh ruangan mapel ini"
            >
              <RefreshCw class="w-3 h-3 text-brand-muted" />
              <span>Rilis Semua Ruang</span>
            </button>
          </div>
        </div>

        <!-- Tabel Siswa Real-time -->
        <div class="overflow-x-auto min-h-[300px]">
          <table class="min-w-[1050px] w-full text-left border-collapse">
            <thead>
              <tr class="border-b border-brand-border bg-brand-cream/60 text-brand-muted text-[11px] uppercase tracking-wider font-semibold">
                <th class="py-2.5 px-3 text-center w-16 whitespace-nowrap">Meja</th>
                <th class="py-2.5 px-3 min-w-[200px] whitespace-nowrap">Nama Siswa</th>
                <th class="py-2.5 px-3 min-w-[140px] whitespace-nowrap">Ruangan & Sesi</th>
                <th class="py-2.5 px-3 text-center min-w-[120px] whitespace-nowrap">Status CBT</th>
                <th class="py-2.5 px-3 text-center min-w-[110px] whitespace-nowrap">Waktu Mulai</th>
                <th class="py-2.5 px-3 text-center min-w-[120px] whitespace-nowrap">Waktu Selesai</th>
                <th class="py-2.5 px-3 text-center min-w-[100px] whitespace-nowrap">Sisa Waktu</th>
                <th class="py-2.5 px-3 text-center min-w-[130px] whitespace-nowrap">Progres Jawaban</th>
                <th class="py-2.5 px-3 text-right min-w-[160px] whitespace-nowrap">Aksi Panitia</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-brand-border text-xs">
              <!-- Loading State -->
              <tr v-if="isLoadingMonitoring && students.length === 0">
                <td colspan="9" class="py-12 text-center text-brand-muted whitespace-nowrap">
                  <div class="flex flex-col items-center justify-center gap-2">
                    <RefreshCw class="w-5 h-5 animate-spin text-brand-primary" />
                    <span class="text-xs">Menyinkronkan data pengerjaan ujian...</span>
                  </div>
                </td>
              </tr>

              <!-- Empty State -->
              <tr v-else-if="filteredStudents.length === 0">
                <td colspan="9" class="py-12 text-center text-brand-muted whitespace-nowrap">
                  <div class="flex flex-col items-center justify-center gap-1.5">
                    <Users class="w-6 h-6 text-brand-muted/50" />
                    <p class="font-semibold text-brand-dark">Tidak ada data peserta ditemukan</p>
                    <p class="text-[11px]">Silakan sesuaikan kata kunci pencarian atau pastikan jadwal ujian memiliki alokasi meja peserta.</p>
                  </div>
                </td>
              </tr>

              <!-- Data Rows -->
              <tr
                v-for="st in filteredStudents"
                :key="st.attempt_id"
                class="hover:bg-brand-cream/30 transition-colors"
                :class="{ 'bg-amber-50/40': st.attempt_status === 'locked_disconnect' }"
              >
                <!-- Nomor Meja -->
                <td class="py-2.5 px-3 text-center font-mono font-bold text-brand-dark whitespace-nowrap">
                  <span class="inline-block px-1.5 py-0.5 rounded bg-brand-cream border border-brand-border text-[11px]">
                    #{{ st.seat_number || '-' }}
                  </span>
                </td>

                <!-- Nama Siswa -->
                <td class="py-2.5 px-3 whitespace-nowrap">
                  <div class="font-semibold text-brand-dark">{{ st.student_name }}</div>
                  <div class="text-[11px] text-brand-muted font-normal">{{ st.student_nisn || st.student_username || '-' }} &bull; {{ st.student_class || '-' }}</div>
                </td>

                <!-- Ruangan & Sesi -->
                <td class="py-2.5 px-3 text-brand-dark whitespace-nowrap">
                  <div class="font-medium text-xs">{{ st.room_name || '-' }}</div>
                  <div class="text-[11px] text-brand-muted">{{ st.session_name || '-' }}</div>
                </td>

                <!-- Status CBT -->
                <td class="py-2.5 px-3 text-center whitespace-nowrap">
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
                      class="px-1.5 py-0.5 rounded text-[10px] font-bold bg-red-100 text-red-800 border border-red-200"
                      :title="`${st.violation_count} kali pelanggaran disiplin terdeteksi`"
                    >
                      {{ st.violation_count }}x
                    </span>
                  </div>
                </td>

                <!-- Waktu Mulai (NEW) -->
                <td class="py-2.5 px-3 text-center font-mono text-[11px] text-brand-dark whitespace-nowrap">
                  <span v-if="st.started_at" class="font-medium">
                    {{ formatTimeOnly(st.started_at) }}
                  </span>
                  <span v-else class="text-brand-muted">-</span>
                </td>

                <!-- Waktu Selesai / Target Selesai (NEW) -->
                <td class="py-2.5 px-3 text-center font-mono text-[11px] whitespace-nowrap">
                  <span
                    :class="st.attempt_status === 'submitted'
                      ? 'text-blue-700 font-bold'
                      : (st.attempt_status === 'in_progress' ? 'text-stone-700 font-medium' : 'text-brand-muted')"
                  >
                    {{ getFormattedFinishTime(st) }}
                  </span>
                </td>

                <!-- Sisa Waktu -->
                <td class="py-2.5 px-3 text-center font-mono whitespace-nowrap">
                  <span
                    v-if="st.attempt_status === 'in_progress'"
                    class="text-xs font-bold"
                    :class="st.remaining_seconds < 600 ? 'text-red-700 animate-pulse' : 'text-brand-dark'"
                  >
                    {{ formatRemainingTime(st.remaining_seconds) }}
                  </span>
                  <span v-else-if="st.attempt_status === 'submitted'" class="text-blue-700 text-xs font-semibold">
                    Selesai
                  </span>
                  <span v-else class="text-brand-muted text-xs">
                    -
                  </span>
                </td>

                <!-- Progres Jawaban -->
                <td class="py-2.5 px-3 text-center whitespace-nowrap">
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

                <!-- Aksi Panitia -->
                <td class="py-2.5 px-3 text-right whitespace-nowrap">
                  <div class="flex items-center justify-end gap-1.5">
                    <!-- Tombol Cepat: Buka Kunci (Jika Terkunci Pelanggaran) atau Reset Login (Perangkat) -->
                    <button
                      v-if="st.attempt_status === 'locked_disconnect'"
                      type="button"
                      @click="openActionModal(st, 'unlock_exam')"
                      class="inline-flex items-center gap-1 px-2.5 py-1 rounded border border-emerald-300 bg-emerald-50 text-[11px] font-bold text-emerald-800 hover:bg-emerald-100 hover:border-emerald-400 transition-colors cursor-pointer shadow-2xs"
                      title="Buka kunci layar ujian siswa yang terkunci karena pelanggaran"
                    >
                      <KeyRound class="w-3 h-3 text-emerald-700" />
                      <span>Buka Kunci Layar</span>
                    </button>
                    <button
                      v-else
                      type="button"
                      @click="openActionModal(st, 'reset_login')"
                      class="inline-flex items-center gap-1 px-2 py-1 rounded border border-amber-200 bg-amber-50/70 text-[11px] font-semibold text-amber-900 hover:bg-amber-100 hover:border-amber-300 transition-colors cursor-pointer shadow-2xs"
                      title="Reset sesi perangkat login siswa jika PC restart/pindah komputer"
                    >
                      <RotateCcw class="w-3 h-3 text-amber-700" />
                      <span>Reset Login</span>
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

                      <!-- Dropdown Menu -->
                      <div
                        v-if="activeDropdownAttemptId === st.attempt_id"
                        class="absolute right-0 top-full mt-1 w-56 bg-white rounded-md shadow-lg border border-brand-border py-1 z-30 text-left"
                      >
                        <!-- Buka Kunci (Jika Terkunci Pelanggaran) -->
                        <button
                          v-if="st.attempt_status === 'locked_disconnect'"
                          type="button"
                          @click="openActionModal(st, 'unlock_exam'); closeDropdown()"
                          class="w-full text-left px-3 py-1.5 text-xs text-emerald-800 hover:bg-emerald-50 flex items-center gap-2 cursor-pointer font-medium"
                        >
                          <KeyRound class="w-3.5 h-3.5 text-emerald-600 shrink-0" />
                          <span>Buka Kunci Layar (Pelanggaran)</span>
                        </button>

                        <!-- Kunci Sesi Layar (Jika Sedang Mengerjakan) -->
                        <button
                          v-if="st.attempt_status === 'in_progress'"
                          type="button"
                          @click="openActionModal(st, 'lock_exam'); closeDropdown()"
                          class="w-full text-left px-3 py-1.5 text-xs text-red-700 hover:bg-red-50 flex items-center gap-2 cursor-pointer font-medium"
                        >
                          <Lock class="w-3.5 h-3.5 text-red-600 shrink-0" />
                          <span>Kunci Layar (Pelanggaran)</span>
                        </button>

                        <!-- Reset Perangkat / Login Ulang (Bisa untuk semua) -->
                        <button
                          type="button"
                          @click="openActionModal(st, 'reset_login'); closeDropdown()"
                          class="w-full text-left px-3 py-1.5 text-xs text-amber-900 hover:bg-amber-50 flex items-center gap-2 cursor-pointer font-medium"
                        >
                          <RotateCcw class="w-3.5 h-3.5 text-amber-700 shrink-0" />
                          <span>Reset Login (Lepas Perangkat)</span>
                        </button>

                        <div class="border-t border-brand-border/60 my-1"></div>

                        <!-- Submit Paksa (Hanya aktif jika sedang berlangsung / terputus) -->
                        <button
                          v-if="st.attempt_status === 'in_progress' || st.attempt_status === 'locked_disconnect'"
                          type="button"
                          @click="openActionModal(st, 'force_submit'); closeDropdown()"
                          class="w-full text-left px-3 py-1.5 text-xs text-brand-dark hover:bg-brand-cream flex items-center gap-2 cursor-pointer font-medium"
                        >
                          <CheckCircle2 class="w-3.5 h-3.5 text-blue-600 shrink-0" />
                          <span>Selesaikan Ujian (Submit)</span>
                        </button>

                        <!-- Reset Total Ujian (Hapus Jawaban) -->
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
            Menampilkan <span class="font-semibold text-brand-dark">{{ filteredStudents.length }}</span> dari
            <span class="font-semibold text-brand-dark">{{ students.length }}</span> peserta ujian
          </div>
          <div class="text-[11px]">
            Waktu server: {{ new Date().toLocaleTimeString('id-ID') }}
          </div>
        </div>

      </div>

    </div>

    <!-- Modal Konfirmasi Aksi Panitia (BaseModal) -->
    <BaseModal
      :isOpen="isActionModalOpen"
      @close="isActionModalOpen = false"
      :title="actionModalTitle"
      maxWidth="max-w-md"
    >
      <div v-if="activeStudent" class="space-y-4">

        <div class="p-3 rounded-lg border text-xs"
          :class="actionModalThemeClass">
          <div class="font-bold text-sm">{{ activeStudent.student_name }}</div>
          <div class="mt-1 space-y-0.5 text-xs opacity-90">
            <p>Kelas: {{ activeStudent.student_class }} &bull; Meja: #{{ activeStudent.seat_number }}</p>
            <p>Ruangan: {{ activeStudent.room_name }} ({{ activeStudent.session_name }})</p>
            <p>Status Saat Ini: <span class="font-semibold uppercase">{{ activeStudent.attempt_status }}</span></p>
            <p v-if="activeStudent.violation_count > 0" class="text-red-700 font-bold">
              Catatan: Terdeteksi {{ activeStudent.violation_count }}x pelanggaran integritas layar.
            </p>
          </div>
        </div>

        <div class="text-xs text-brand-dark leading-relaxed">
          <p v-if="selectedActionType === 'unlock_exam'">
            Tindakan ini akan <strong>membuka kembali layar ujian siswa</strong> yang membeku/terkunci di komputernya akibat pelanggaran integritas (pindah tab atau keluar fullscreen). Layar di meja siswa akan <strong>langsung aktif kembali tanpa siswa perlu login ulang atau memasukkan token lagi</strong>. Seluruh jawaban tersimpan tetap aman.
          </p>
          <p v-else-if="selectedActionType === 'lock_exam'" class="text-red-700 font-medium">
            Tindakan ini akan <strong>mengunci paksa lembar ujian siswa secara manual</strong> dari server karena pelanggaran di ruangan. Komputer siswa akan langsung membeku dan menampilkan layar merah terkunci sampai pengawas/panitia membukanya kembali.
          </p>
          <p v-else-if="selectedActionType === 'reset_login'">
            Tindakan ini akan <strong>melepaskan ikatan token perangkat (Device Binding & IP)</strong> sebelumnya. Gunakan aksi ini jika <strong>komputer siswa mati mendadak, restart, atau siswa berpindah ke komputer lab cadangan</strong>. Siswa kemudian dapat login kembali dari awal di komputer baru. <strong>Jawaban siswa yang sudah tersimpan TIDAK akan hilang.</strong>
          </p>
          <p v-else-if="selectedActionType === 'force_submit'">
            Tindakan ini akan <strong>mengunci dan mengakhiri sesi pengerjaan siswa secara permanen</strong> dengan seluruh jawaban yang tersimpan saat ini. Gunakan aksi ini jika waktu pengerjaan telah berakhir atau siswa telah meninggalkan ruang ujian.
          </p>
          <p v-else-if="selectedActionType === 'reset_exam'" class="text-red-700 font-medium">
            PERINGATAN KERAS: Tindakan ini akan <strong>MENGHAPUS SELURUH JAWABAN</strong> siswa dan mengembalikan status ke 'Belum Mulai'. Siswa harus mengerjakan ujian dari soal nomor 1 kembali.
          </p>
        </div>

        <div class="space-y-1 text-xs">
          <label class="block font-semibold text-brand-dark">Catatan Panitia (Opsional):</label>
          <input
            type="text"
            v-model="actionReason"
            :placeholder="selectedActionType === 'unlock_exam' ? 'Contoh: Siswa sudah ditegur dan diizinkan lanjut' : (selectedActionType === 'lock_exam' ? 'Contoh: Terlihat membawa catatan fisik di meja' : 'Contoh: Komputer lab restart mendadak / pindah PC cadangan')"
            class="w-full px-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
          />
        </div>

        <div class="flex items-center justify-end gap-2 pt-3 border-t border-brand-border">
          <button
            type="button"
            @click="isActionModalOpen = false"
            :disabled="isSubmittingAction"
            class="px-3.5 py-1.5 rounded border border-brand-border bg-white text-xs font-semibold text-brand-dark hover:bg-brand-cream transition-colors cursor-pointer disabled:opacity-50"
          >
            Batal
          </button>
          <button
            type="button"
            @click="handleExecuteAction"
            :disabled="isSubmittingAction"
            class="px-4 py-1.5 rounded text-xs font-semibold text-white transition-colors cursor-pointer disabled:opacity-50"
            :class="actionSubmitButtonClass"
          >
            {{ actionSubmitButtonText }}
          </button>
        </div>

      </div>
    </BaseModal>

  </AdminLayout>
</template>

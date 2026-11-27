<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import { useRouter } from 'vue-router'
import AdminLayout from '@/layouts/AdminLayout.vue'
import { examCenterApi } from '@/api/examCenter'
import { academicApi } from '@/api/academic'
import { useToastStore } from '@/stores/toast'
import { useConfirmStore } from '@/stores/confirm'
import BaseModal from '@/components/common/BaseModal.vue'
import {
  CalendarCheck,
  Plus,
  Search,
  Building2,
  Clock,
  Trash2,
  Edit3,
  Users,
  CheckCircle2,
  RefreshCw,
  ArrowUpDown,
  Table as TableIcon,
  LayoutGrid,
  Layers,
  AlertCircle
} from 'lucide-vue-next'

const router = useRouter()
const toastStore = useToastStore()
const confirmStore = useConfirmStore()

// State Data Utama
const isLoading = ref(false)
const events = ref([])
const rooms = ref([])
const sessions = ref([])
const academicYears = ref([])
const allClasses = ref([])

// Mode Tampilan & Tab Navigasi
const activeTab = ref('events') // 'events' | 'rooms' | 'sessions'
const viewMode = ref('table') // 'table' | 'cards'

// Filter, Pencarian, & Pagination Event
const selectedAcademicYear = ref('all')
const selectedExamType = ref('all')
const selectedStatus = ref('all')
const searchQuery = ref('')
const currentPage = ref(1)
const pageSize = ref(10)
const sortColumn = ref('title')
const sortDirection = ref('asc')

// State Modal Event Ujian
const showEventModal = ref(false)
const isSavingEvent = ref(false)
const eventModalMode = ref('create') // 'create' | 'edit'
const eventForm = ref({
  id: '',
  title: '',
  academic_year_id: '',
  semester_id: '',
  exam_type: 'pas',
  start_date: new Date().toISOString().split('T')[0],
  end_date: new Date(Date.now() + 7 * 24 * 60 * 60 * 1000).toISOString().split('T')[0],
  status: 'draft',
  description: '',
  class_ids: []
})

// State Modal Ruang Ujian
const showRoomModal = ref(false)
const isSavingRoom = ref(false)
const roomModalMode = ref('create') // 'create' | 'edit'
const roomForm = ref({
  id: '',
  name: '',
  room_code: '',
  capacity: 36,
  location: '',
  description: '',
  is_active: true
})

// State Modal Sesi Waktu
const showSessionModal = ref(false)
const isSavingSession = ref(false)
const sessionModalMode = ref('create') // 'create' | 'edit'
const sessionForm = ref({
  id: '',
  name: '',
  session_code: '',
  start_time: '07:30',
  end_time: '09:30',
  description: ''
})

// Mengambil seluruh master data dari backend
const fetchInitialData = async () => {
  isLoading.value = true
  try {
    const [eventsRes, roomsRes, sessionsRes, yearsRes, classesRes] = await Promise.all([
      examCenterApi.getEvents(),
      examCenterApi.getRooms(),
      examCenterApi.getSessions(),
      academicApi.getAcademicYears(),
      academicApi.getClasses()
    ])

    events.value = eventsRes.data?.data || []
    rooms.value = roomsRes.data?.data || []
    sessions.value = sessionsRes.data?.data || []
    academicYears.value = yearsRes.data?.data || []
    allClasses.value = classesRes.data?.data || []

    const activeYear = academicYears.value.find(y => y.is_active)
    if (activeYear) {
      eventForm.value.academic_year_id = activeYear.id
      const activeSem = activeYear.semesters?.find(s => s.is_active)
      if (activeSem) {
        eventForm.value.semester_id = activeSem.id
      }
    }
  } catch (err) {
    console.error('Gagal memuat data pusat ujian:', err)
    toastStore.error('Gagal Memuat Data', 'Terjadi kesalahan saat memuat data Pusat Ujian Sekolah.')
  } finally {
    isLoading.value = false
  }
}

onMounted(() => {
  fetchInitialData()
})

// Reset halaman saat filter berubah
watch([searchQuery, selectedAcademicYear, selectedExamType, selectedStatus, pageSize, activeTab], () => {
  currentPage.value = 1
})

// Semester yang cocok dengan tahun ajaran yang dipilih pada form modal
const availableSemesters = computed(() => {
  const year = academicYears.value.find(y => y.id === eventForm.value.academic_year_id)
  return year?.semesters || []
})

// Ringkasan Statistik Cepat
const statsSummary = computed(() => {
  const totalEvents = events.value.length
  const totalAllocated = events.value.reduce((acc, e) => acc + (e.allocations_count || e.allocated_students_count || 0), 0)
  const totalRooms = rooms.value.length
  const totalSessions = sessions.value.length
  return { totalEvents, totalAllocated, totalRooms, totalSessions }
})

// Penyaringan dan Pengurutan Data Event Ujian
const filteredEvents = computed(() => {
  let list = events.value.filter(item => {
    const matchYear = selectedAcademicYear.value === 'all' || item.academic_year_id === selectedAcademicYear.value
    const matchType = selectedExamType.value === 'all' || item.exam_type === selectedExamType.value
    const matchStatus = selectedStatus.value === 'all' || item.status === selectedStatus.value

    const q = searchQuery.value.toLowerCase().trim()
    const matchSearch = !q ||
      item.title?.toLowerCase().includes(q) ||
      item.exam_type?.toLowerCase().includes(q) ||
      (item.academic_year_name && item.academic_year_name.toLowerCase().includes(q))

    return matchYear && matchType && matchStatus && matchSearch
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

// Pagination Event
const totalPages = computed(() => {
  return Math.ceil(filteredEvents.value.length / pageSize.value) || 1
})

const paginatedEvents = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  return filteredEvents.value.slice(start, start + pageSize.value)
})

const handleSort = (col) => {
  if (sortColumn.value === col) {
    sortDirection.value = sortDirection.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortColumn.value = col
    sortDirection.value = 'asc'
  }
}

// Penyaringan Master Ruang Ujian
const filteredRooms = computed(() => {
  const q = searchQuery.value.toLowerCase().trim()
  if (!q) return rooms.value
  return rooms.value.filter(r =>
    r.name?.toLowerCase().includes(q) ||
    r.room_code?.toLowerCase().includes(q) ||
    r.location?.toLowerCase().includes(q)
  )
})

const paginatedRooms = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  return filteredRooms.value.slice(start, start + pageSize.value)
})

const totalRoomPages = computed(() => {
  return Math.ceil(filteredRooms.value.length / pageSize.value) || 1
})

// Penyaringan Master Sesi Waktu
const filteredSessions = computed(() => {
  const q = searchQuery.value.toLowerCase().trim()
  if (!q) return sessions.value
  return sessions.value.filter(s =>
    s.name?.toLowerCase().includes(q) ||
    s.session_code?.toLowerCase().includes(q)
  )
})

const paginatedSessions = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  return filteredSessions.value.slice(start, start + pageSize.value)
})

const totalSessionPages = computed(() => {
  return Math.ceil(filteredSessions.value.length / pageSize.value) || 1
})

// Helper Format
const formatExamType = (type) => {
  const map = {
    pts: 'PTS',
    pas: 'PAS',
    pat: 'PAT',
    us: 'US',
    tryout: 'Tryout',
    anbk: 'ANBK'
  }
  return map[type] || (type ? type.toUpperCase() : 'Ujian')
}

// Navigasi ke Detail Event
const navigateToEventDetail = (eventId) => {
  router.push(`/admin/exam-center/${eventId}`)
}

// Modal Handlers: Event Ujian
const openCreateEventModal = () => {
  eventModalMode.value = 'create'
  const activeYear = academicYears.value.find(y => y.is_active)
  const activeSem = activeYear?.semesters?.find(s => s.is_active)

  eventForm.value = {
    id: '',
    title: '',
    academic_year_id: activeYear ? activeYear.id : (academicYears.value[0]?.id || ''),
    semester_id: activeSem ? activeSem.id : '',
    exam_type: 'pas',
    start_date: new Date().toISOString().split('T')[0],
    end_date: new Date(Date.now() + 7 * 24 * 60 * 60 * 1000).toISOString().split('T')[0],
    status: 'draft',
    description: '',
    class_ids: []
  }
  showEventModal.value = true
}

const openEditEventModal = async (event) => {
  eventModalMode.value = 'edit'
  try {
    const res = await examCenterApi.getEvent(event.id)
    const detail = res.data?.data
    if (detail) {
      eventForm.value = {
        id: detail.id,
        title: detail.title,
        academic_year_id: detail.academic_year_id,
        semester_id: detail.semester_id,
        exam_type: detail.exam_type,
        start_date: detail.start_date,
        end_date: detail.end_date,
        status: detail.status,
        description: detail.description || '',
        class_ids: detail.target_classes ? detail.target_classes.map(c => c.id) : []
      }
    }
  } catch (err) {
    console.error('Gagal mengambil detail event untuk edit:', err)
    eventForm.value = {
      id: event.id,
      title: event.title,
      academic_year_id: event.academic_year_id,
      semester_id: event.semester_id,
      exam_type: event.exam_type,
      start_date: event.start_date,
      end_date: event.end_date,
      status: event.status,
      description: event.description || '',
      class_ids: []
    }
  }
  showEventModal.value = true
}

const handleSaveEvent = async () => {
  if (!eventForm.value.title.trim()) {
    toastStore.warning('Validasi Gagal', 'Judul Event Ujian wajib diisi.')
    return
  }
  if (!eventForm.value.academic_year_id || !eventForm.value.semester_id) {
    toastStore.warning('Validasi Gagal', 'Tahun Ajaran dan Semester wajib dipilih.')
    return
  }
  if (!eventForm.value.start_date || !eventForm.value.end_date) {
    toastStore.warning('Validasi Gagal', 'Rentang tanggal pelaksanaan wajib diisi.')
    return
  }
  if (eventForm.value.start_date > eventForm.value.end_date) {
    toastStore.warning('Validasi Gagal', 'Tanggal mulai tidak boleh melebihi tanggal selesai.')
    return
  }

  isSavingEvent.value = true
  try {
    const payload = {
      title: eventForm.value.title.trim(),
      academic_year_id: eventForm.value.academic_year_id,
      semester_id: eventForm.value.semester_id,
      exam_type: eventForm.value.exam_type,
      start_date: eventForm.value.start_date,
      end_date: eventForm.value.end_date,
      description: eventForm.value.description.trim()
    }
    if (eventForm.value.class_ids && eventForm.value.class_ids.length > 0) {
      payload.class_ids = eventForm.value.class_ids
    }

    if (eventModalMode.value === 'create') {
      await examCenterApi.createEvent(payload)
      toastStore.success('Event Ujian Dibuat', 'Event ujian induk berhasil didaftarkan.')
    } else {
      payload.status = eventForm.value.status
      await examCenterApi.updateEvent(eventForm.value.id, payload)
      toastStore.success('Event Ujian Diperbarui', 'Data event ujian induk berhasil diperbarui.')
    }

    showEventModal.value = false
    await fetchInitialData()
  } catch (err) {
    console.error('Gagal menyimpan event ujian:', err)
    toastStore.error('Gagal Menyimpan', err.response?.data?.message || 'Terjadi kesalahan sistem saat menyimpan event.')
  } finally {
    isSavingEvent.value = false
  }
}

const handleDeleteEvent = async (event) => {
  const confirmed = await confirmStore.ask({
    title: 'Hapus Event Ujian',
    message: `Apakah Anda yakin ingin menghapus "${event.title}"? Seluruh alokasi meja peserta dan jadwal mapel di dalam event ini akan dihapus permanen.`,
    confirmText: 'Hapus Permanen',
    confirmVariant: 'danger'
  })

  if (!confirmed) return

  try {
    await examCenterApi.deleteEvent(event.id)
    toastStore.success('Event Terhapus', `Event "${event.title}" berhasil dihapus.`)
    await fetchInitialData()
  } catch (err) {
    console.error('Gagal menghapus event ujian:', err)
    toastStore.error('Gagal Menghapus', err.response?.data?.message || 'Terjadi kesalahan sistem saat menghapus event.')
  }
}

// Modal Handlers: Ruang Ujian
const openCreateRoomModal = () => {
  roomModalMode.value = 'create'
  roomForm.value = {
    id: '',
    name: '',
    room_code: '',
    capacity: 36,
    location: '',
    description: '',
    is_active: true
  }
  showRoomModal.value = true
}

const openEditRoomModal = (room) => {
  roomModalMode.value = 'edit'
  roomForm.value = {
    id: room.id,
    name: room.name,
    room_code: room.room_code,
    capacity: room.capacity,
    location: room.location || '',
    description: room.description || '',
    is_active: room.is_active
  }
  showRoomModal.value = true
}

const handleSaveRoom = async () => {
  if (!roomForm.value.name.trim() || !roomForm.value.room_code.trim()) {
    toastStore.warning('Validasi Gagal', 'Nama Ruang dan Kode Ruang wajib diisi.')
    return
  }

  isSavingRoom.value = true
  try {
    const payload = {
      name: roomForm.value.name.trim(),
      room_code: roomForm.value.room_code.trim().toUpperCase(),
      capacity: Number(roomForm.value.capacity),
      location: roomForm.value.location.trim(),
      description: roomForm.value.description.trim(),
      is_active: roomForm.value.is_active
    }

    if (roomModalMode.value === 'create') {
      await examCenterApi.createRoom(payload)
      toastStore.success('Ruang Terdaftar', 'Ruang ujian baru berhasil ditambahkan.')
    } else {
      await examCenterApi.updateRoom(roomForm.value.id, payload)
      toastStore.success('Ruang Diperbarui', 'Data ruang ujian berhasil diperbarui.')
    }

    showRoomModal.value = false
    await fetchInitialData()
  } catch (err) {
    console.error('Gagal menyimpan ruang ujian:', err)
    toastStore.error('Gagal Menyimpan', err.response?.data?.message || 'Terjadi kesalahan saat menyimpan data ruang.')
  } finally {
    isSavingRoom.value = false
  }
}

const handleDeleteRoom = async (room) => {
  const confirmed = await confirmStore.ask({
    title: 'Hapus Ruang Ujian',
    message: `Apakah Anda yakin ingin menghapus ruang "${room.name} (${room.room_code})"?`,
    confirmText: 'Hapus Ruang',
    confirmVariant: 'danger'
  })

  if (!confirmed) return

  try {
    await examCenterApi.deleteRoom(room.id)
    toastStore.success('Ruang Terhapus', 'Ruang ujian berhasil dihapus.')
    await fetchInitialData()
  } catch (err) {
    console.error('Gagal menghapus ruang ujian:', err)
    toastStore.error('Gagal Menghapus', err.response?.data?.message || 'Ruang ini mungkin sedang digunakan dalam alokasi aktif.')
  }
}

// Modal Handlers: Sesi Ujian
const openCreateSessionModal = () => {
  sessionModalMode.value = 'create'
  sessionForm.value = {
    id: '',
    name: '',
    session_code: '',
    start_time: '07:30',
    end_time: '09:30',
    description: ''
  }
  showSessionModal.value = true
}

const openEditSessionModal = (session) => {
  sessionModalMode.value = 'edit'
  sessionForm.value = {
    id: session.id,
    name: session.name,
    session_code: session.session_code,
    start_time: session.start_time,
    end_time: session.end_time,
    description: session.description || ''
  }
  showSessionModal.value = true
}

const handleSaveSession = async () => {
  if (!sessionForm.value.name.trim() || !sessionForm.value.session_code.trim()) {
    toastStore.warning('Validasi Gagal', 'Nama Sesi dan Kode Sesi wajib diisi.')
    return
  }

  isSavingSession.value = true
  try {
    const payload = {
      name: sessionForm.value.name.trim(),
      session_code: sessionForm.value.session_code.trim().toUpperCase(),
      start_time: sessionForm.value.start_time,
      end_time: sessionForm.value.end_time,
      description: sessionForm.value.description.trim()
    }

    if (sessionModalMode.value === 'create') {
      await examCenterApi.createSession(payload)
      toastStore.success('Sesi Terdaftar', 'Sesi waktu ujian baru berhasil ditambahkan.')
    } else {
      await examCenterApi.updateSession(sessionForm.value.id, payload)
      toastStore.success('Sesi Diperbarui', 'Data sesi waktu ujian berhasil diperbarui.')
    }

    showSessionModal.value = false
    await fetchInitialData()
  } catch (err) {
    console.error('Gagal menyimpan sesi ujian:', err)
    toastStore.error('Gagal Menyimpan', err.response?.data?.message || 'Terjadi kesalahan saat menyimpan data sesi.')
  } finally {
    isSavingSession.value = false
  }
}

const handleDeleteSession = async (session) => {
  const confirmed = await confirmStore.ask({
    title: 'Hapus Sesi Ujian',
    message: `Apakah Anda yakin ingin menghapus sesi "${session.name}"?`,
    confirmText: 'Hapus Sesi',
    confirmVariant: 'danger'
  })

  if (!confirmed) return

  try {
    await examCenterApi.deleteSession(session.id)
    toastStore.success('Sesi Terhapus', 'Sesi waktu ujian berhasil dihapus.')
    await fetchInitialData()
  } catch (err) {
    console.error('Gagal menghapus sesi ujian:', err)
    toastStore.error('Gagal Menghapus', err.response?.data?.message || 'Sesi ini mungkin sedang digunakan dalam alokasi aktif.')
  }
}
</script>

<template>
  <AdminLayout>
    <div class="space-y-5">

      <!-- Header & Aksi Utama -->
      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pb-2 border-b border-brand-border">
        <div>
          <h2 class="text-xl font-bold text-brand-dark">Pusat Ujian Sekolah</h2>
          <p class="text-xs text-brand-muted mt-0.5">
            Manajemen terpusat kegiatan PTS, PAS, ANBK, plotting meja peserta, dan pemantauan ujian.
          </p>
        </div>
        <div class="flex items-center gap-2">
          <button
            v-if="activeTab === 'events'"
            @click="openCreateEventModal"
            class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark transition-colors shadow-xs cursor-pointer"
          >
            <Plus class="w-3.5 h-3.5" />
            <span>Buat Event Baru</span>
          </button>
          <button
            v-else-if="activeTab === 'rooms'"
            @click="openCreateRoomModal"
            class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark transition-colors shadow-xs cursor-pointer"
          >
            <Plus class="w-3.5 h-3.5" />
            <span>Tambah Ruang</span>
          </button>
          <button
            v-else-if="activeTab === 'sessions'"
            @click="openCreateSessionModal"
            class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark transition-colors shadow-xs cursor-pointer"
          >
            <Plus class="w-3.5 h-3.5" />
            <span>Tambah Sesi</span>
          </button>
        </div>
      </div>

      <!-- Ringkasan Statistik Cepat -->
      <div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Total Event</span>
            <CalendarCheck class="w-4 h-4 text-brand-primary" />
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">{{ statsSummary.totalEvents }}</p>
        </div>
        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Siswa Terplot</span>
            <Users class="w-4 h-4 text-emerald-600" />
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">{{ statsSummary.totalAllocated }}</p>
        </div>
        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Ruang Ujian</span>
            <Building2 class="w-4 h-4 text-brand-goldDark" />
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">{{ statsSummary.totalRooms }}</p>
        </div>
        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Sesi Waktu</span>
            <Clock class="w-4 h-4 text-brand-primary" />
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">{{ statsSummary.totalSessions }}</p>
        </div>
      </div>

      <!-- Tab Navigasi Master Scope -->
      <div class="flex items-center gap-1.5 overflow-x-auto pb-1 border-b border-brand-border text-xs">
        <button
          @click="activeTab = 'events'"
          :class="[
            'px-3 py-1.5 rounded-md transition-colors cursor-pointer shrink-0 font-semibold',
            activeTab === 'events' ? 'bg-brand-primary text-white' : 'text-brand-muted hover:text-brand-dark hover:bg-brand-cream'
          ]"
        >
          Event Ujian Sekolah ({{ events.length }})
        </button>
        <button
          @click="activeTab = 'rooms'"
          :class="[
            'px-3 py-1.5 rounded-md transition-colors cursor-pointer shrink-0 font-semibold',
            activeTab === 'rooms' ? 'bg-brand-primary text-white' : 'text-brand-muted hover:text-brand-dark hover:bg-brand-cream'
          ]"
        >
          Master Ruang Ujian ({{ rooms.length }})
        </button>
        <button
          @click="activeTab = 'sessions'"
          :class="[
            'px-3 py-1.5 rounded-md transition-colors cursor-pointer shrink-0 font-semibold',
            activeTab === 'sessions' ? 'bg-brand-primary text-white' : 'text-brand-muted hover:text-brand-dark hover:bg-brand-cream'
          ]"
        >
          Master Sesi Waktu ({{ sessions.length }})
        </button>
      </div>

      <!-- ================================================================= -->
      <!-- TAB 1: EVENT UJIAN SEKOLAH                                        -->
      <!-- ================================================================= -->
      <div v-if="activeTab === 'events'" class="bg-brand-surface rounded-lg border border-brand-border overflow-hidden shadow-xs">

        <!-- Toolbar Kontrol: Filter, Pencarian, Mode View -->
        <div class="p-3.5 border-b border-brand-border flex flex-col md:flex-row md:items-center justify-between gap-3 bg-brand-cream/30 text-xs">
          <div class="flex flex-wrap items-center gap-3">
            <!-- Pilihan Jumlah Baris -->
            <div class="flex items-center gap-1.5 text-brand-muted">
              <span>Baris:</span>
              <select
                v-model="pageSize"
                @change="currentPage = 1"
                class="px-2 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
              >
                <option :value="5">5</option>
                <option :value="10">10</option>
                <option :value="25">25</option>
              </select>
            </div>

            <!-- Filter Status -->
            <div class="flex items-center gap-1.5 text-brand-muted">
              <span>Status:</span>
              <select
                v-model="selectedStatus"
                @change="currentPage = 1"
                class="px-2 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
              >
                <option value="all">Semua Status</option>
                <option value="draft">Draft</option>
                <option value="ready">Ready (Terplot)</option>
                <option value="active">Berlangsung</option>
                <option value="completed">Selesai</option>
                <option value="archived">Diarsipkan</option>
              </select>
            </div>

            <!-- Filter Tahun Ajaran -->
            <div class="flex items-center gap-1.5 text-brand-muted">
              <span>T.A.:</span>
              <select
                v-model="selectedAcademicYear"
                @change="currentPage = 1"
                class="px-2 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
              >
                <option value="all">Semua T.A.</option>
                <option v-for="y in academicYears" :key="y.id" :value="y.id">{{ y.name }}</option>
              </select>
            </div>

            <!-- Tab Filter Tipe Ujian -->
            <div class="flex items-center gap-1 overflow-x-auto pb-1 md:pb-0">
              <button
                @click="selectedExamType = 'all'; currentPage = 1"
                class="px-2.5 py-1 rounded text-xs transition-colors cursor-pointer"
                :class="selectedExamType === 'all' ? 'bg-brand-primary text-white font-bold' : 'text-brand-muted hover:text-brand-dark font-semibold'"
              >
                Semua ({{ events.length }})
              </button>
              <button
                @click="selectedExamType = 'pas'; currentPage = 1"
                class="px-2.5 py-1 rounded text-xs transition-colors cursor-pointer whitespace-nowrap"
                :class="selectedExamType === 'pas' ? 'bg-brand-primary text-white font-bold' : 'text-brand-muted hover:text-brand-dark font-semibold'"
              >
                PAS
              </button>
              <button
                @click="selectedExamType = 'pts'; currentPage = 1"
                class="px-2.5 py-1 rounded text-xs transition-colors cursor-pointer whitespace-nowrap"
                :class="selectedExamType === 'pts' ? 'bg-brand-primary text-white font-bold' : 'text-brand-muted hover:text-brand-dark font-semibold'"
              >
                PTS
              </button>
              <button
                @click="selectedExamType = 'pat'; currentPage = 1"
                class="px-2.5 py-1 rounded text-xs transition-colors cursor-pointer whitespace-nowrap"
                :class="selectedExamType === 'pat' ? 'bg-brand-primary text-white font-bold' : 'text-brand-muted hover:text-brand-dark font-semibold'"
              >
                PAT
              </button>
              <button
                @click="selectedExamType = 'us'; currentPage = 1"
                class="px-2.5 py-1 rounded text-xs transition-colors cursor-pointer whitespace-nowrap"
                :class="selectedExamType === 'us' ? 'bg-brand-primary text-white font-bold' : 'text-brand-muted hover:text-brand-dark font-semibold'"
              >
                US
              </button>
              <button
                @click="selectedExamType = 'anbk'; currentPage = 1"
                class="px-2.5 py-1 rounded text-xs transition-colors cursor-pointer whitespace-nowrap"
                :class="selectedExamType === 'anbk' ? 'bg-brand-primary text-white font-bold' : 'text-brand-muted hover:text-brand-dark font-semibold'"
              >
                ANBK
              </button>
            </div>
          </div>

          <div class="flex items-center gap-2">
            <!-- Input Pencarian Cepat -->
            <div class="relative w-full md:w-64">
              <span class="absolute inset-y-0 left-0 flex items-center pl-2.5 text-brand-muted pointer-events-none">
                <Search class="w-3.5 h-3.5" />
              </span>
              <input
                type="text"
                v-model="searchQuery"
                @input="currentPage = 1"
                placeholder="Cari event ujian..."
                class="w-full pl-8 pr-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none placeholder:text-brand-muted/70"
              />
            </div>

            <!-- Toggle View Mode: Tabel vs Kartu -->
            <div class="inline-flex rounded border border-brand-border bg-white p-0.5">
              <button
                @click="viewMode = 'table'"
                :class="viewMode === 'table' ? 'bg-brand-primary text-white' : 'text-brand-muted hover:text-brand-dark'"
                class="p-1 rounded text-xs transition-colors cursor-pointer"
                title="Tampilan Tabel"
              >
                <TableIcon class="w-3.5 h-3.5" />
              </button>
              <button
                @click="viewMode = 'cards'"
                :class="viewMode === 'cards' ? 'bg-brand-primary text-white' : 'text-brand-muted hover:text-brand-dark'"
                class="p-1 rounded text-xs transition-colors cursor-pointer"
                title="Tampilan Kartu"
              >
                <LayoutGrid class="w-3.5 h-3.5" />
              </button>
            </div>
          </div>
        </div>

        <!-- TAMPILAN 1: DATATABLE EVENT -->
        <div v-if="viewMode === 'table'" class="overflow-x-auto w-full">
          <table class="min-w-[760px] w-full text-left text-xs border-collapse">
            <thead class="bg-brand-cream/70 border-b border-brand-border text-brand-muted text-[11px] font-bold">
              <tr>
                <th @click="handleSort('title')" class="p-3 cursor-pointer select-none hover:text-brand-dark transition-colors">
                  <div class="flex items-center gap-1 whitespace-nowrap">
                    <span>Nama Kegiatan Event</span>
                    <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                  </div>
                </th>
                <th class="p-3 whitespace-nowrap">Tipe Ujian</th>
                <th class="p-3 whitespace-nowrap">T.A. / Semester</th>
                <th class="p-3 whitespace-nowrap">Periode Pelaksanaan</th>
                <th class="p-3 text-center whitespace-nowrap">Rombel Terdaftar</th>
                <th class="p-3 text-center whitespace-nowrap">Alokasi Meja</th>
                <th class="p-3 text-center whitespace-nowrap">Jadwal Mapel</th>
                <th class="p-3 whitespace-nowrap">Status</th>
                <th class="p-3 text-right whitespace-nowrap">Aksi</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-brand-border">
              <tr v-if="isLoading">
                <td colspan="9" class="p-8 text-center text-brand-muted">
                  Memuat data event ujian...
                </td>
              </tr>
              <tr v-else-if="paginatedEvents.length === 0">
                <td colspan="9" class="p-8 text-center text-brand-muted">
                  Tidak ada event ujian yang sesuai dengan kriteria filter atau pencarian.
                </td>
              </tr>
              <tr
                v-for="item in paginatedEvents"
                :key="item.id"
                class="hover:bg-brand-cream/30 transition-colors"
              >
                <!-- Kolom Judul Event -->
                <td class="p-3">
                  <p
                    @click="navigateToEventDetail(item.id)"
                    class="font-bold text-brand-dark hover:text-brand-primary transition-colors cursor-pointer text-xs"
                  >
                    {{ item.title }}
                  </p>
                  <span class="text-[11px] text-brand-muted line-clamp-1">
                    {{ item.description || 'Tidak ada deskripsi kegiatan.' }}
                  </span>
                </td>

                <!-- Kolom Tipe Ujian -->
                <td class="p-3 whitespace-nowrap">
                  <span class="px-2 py-0.5 rounded bg-brand-sand text-brand-dark font-semibold text-[10px] border border-brand-border uppercase">
                    {{ formatExamType(item.exam_type) }}
                  </span>
                </td>

                <!-- Kolom T.A. / Semester -->
                <td class="p-3 whitespace-nowrap">
                  <p class="font-medium text-brand-dark">{{ item.academic_year_name || '-' }}</p>
                  <span class="text-[11px] text-brand-muted">Semester {{ item.semester_name || '-' }}</span>
                </td>

                <!-- Kolom Periode Pelaksanaan -->
                <td class="p-3 whitespace-nowrap text-brand-dark font-medium">
                  {{ item.start_date }} s.d. {{ item.end_date }}
                </td>

                <!-- Kolom Rombel Terdaftar -->
                <td class="p-3 text-center whitespace-nowrap">
                  <span class="px-2 py-0.5 rounded bg-brand-cream text-brand-dark font-semibold text-[11px] border border-brand-border">
                    {{ item.classes_count || 0 }} Kelas
                  </span>
                </td>

                <!-- Kolom Alokasi Meja -->
                <td class="p-3 text-center whitespace-nowrap">
                  <span
                    class="px-2 py-0.5 rounded text-[11px] font-semibold border"
                    :class="(item.allocated_students_count > 0 || item.allocations_count > 0) ? 'bg-emerald-50 text-emerald-800 border-emerald-200' : 'bg-stone-50 text-stone-600 border-stone-200'"
                  >
                    {{ item.allocated_students_count || item.allocations_count || 0 }} Siswa
                  </span>
                </td>

                <!-- Kolom Jadwal Mapel -->
                <td class="p-3 text-center whitespace-nowrap">
                  <button
                    @click="navigateToEventDetail(item.id)"
                    class="inline-flex items-center gap-1 text-xs text-brand-primary hover:underline font-semibold cursor-pointer"
                    title="Buka Jadwal Mapel"
                  >
                    <Layers class="w-3.5 h-3.5" />
                    <span>{{ item.schedules_count || 0 }} Mapel</span>
                  </button>
                </td>

                <!-- Kolom Status -->
                <td class="p-3 whitespace-nowrap">
                  <span
                    v-if="item.status === 'ready'"
                    class="px-2 py-0.5 rounded bg-indigo-50 text-indigo-800 text-[10px] font-semibold border border-indigo-200"
                  >
                    Ready
                  </span>
                  <span
                    v-else-if="item.status === 'active' || item.status === 'ongoing'"
                    class="px-2 py-0.5 rounded bg-emerald-50 text-emerald-800 text-[10px] font-semibold border border-emerald-200"
                  >
                    Berlangsung
                  </span>
                  <span
                    v-else-if="item.status === 'completed'"
                    class="px-2 py-0.5 rounded bg-blue-50 text-blue-800 text-[10px] font-semibold border border-blue-200"
                  >
                    Selesai
                  </span>
                  <span
                    v-else-if="item.status === 'draft'"
                    class="px-2 py-0.5 rounded bg-amber-50 text-amber-800 text-[10px] font-semibold border border-amber-200"
                  >
                    Draft
                  </span>
                  <span
                    v-else
                    class="px-2 py-0.5 rounded bg-stone-100 text-stone-600 text-[10px] font-semibold border border-stone-200"
                  >
                    Archived
                  </span>
                </td>

                <!-- Kolom Aksi -->
                <td class="p-3 text-right whitespace-nowrap">
                  <div class="inline-flex items-center justify-end gap-1">
                    <button
                      @click="navigateToEventDetail(item.id)"
                      class="p-1.5 rounded hover:bg-brand-cream text-brand-primary transition-colors cursor-pointer"
                      title="Kelola Pengaturan & Jadwal Mapel"
                    >
                      <CalendarCheck class="w-3.5 h-3.5" />
                    </button>
                    <button
                      @click="openEditEventModal(item)"
                      class="p-1.5 rounded hover:bg-brand-cream text-brand-muted hover:text-brand-dark transition-colors cursor-pointer"
                      title="Ubah Data Event"
                    >
                      <Edit3 class="w-3.5 h-3.5" />
                    </button>
                    <button
                      @click="handleDeleteEvent(item)"
                      class="p-1.5 rounded hover:bg-red-50 text-red-600 hover:text-red-700 transition-colors cursor-pointer"
                      title="Hapus Event"
                    >
                      <Trash2 class="w-3.5 h-3.5" />
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- TAMPILAN 2: GRID KARTU EVENT -->
        <div v-else class="p-4 grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
          <div
            v-for="item in paginatedEvents"
            :key="item.id"
            class="bg-white rounded-lg border border-brand-border p-4 flex flex-col justify-between hover:shadow-md transition-shadow"
          >
            <div>
              <div class="flex items-start justify-between gap-2 mb-2">
                <span class="px-2 py-0.5 rounded bg-brand-sand text-brand-dark font-semibold text-[10px] border border-brand-border uppercase">
                  {{ formatExamType(item.exam_type) }}
                </span>
                <span
                  v-if="item.status === 'ready'"
                  class="px-2 py-0.5 rounded bg-indigo-50 text-indigo-800 text-[10px] font-semibold border border-indigo-200"
                >
                  Ready
                </span>
                <span
                  v-else-if="item.status === 'active' || item.status === 'ongoing'"
                  class="px-2 py-0.5 rounded bg-emerald-50 text-emerald-800 text-[10px] font-semibold border border-emerald-200"
                >
                  Berlangsung
                </span>
                <span
                  v-else-if="item.status === 'completed'"
                  class="px-2 py-0.5 rounded bg-blue-50 text-blue-800 text-[10px] font-semibold border border-blue-200"
                >
                  Selesai
                </span>
                <span
                  v-else-if="item.status === 'draft'"
                  class="px-2 py-0.5 rounded bg-amber-50 text-amber-800 text-[10px] font-semibold border border-amber-200"
                >
                  Draft
                </span>
                <span
                  v-else
                  class="px-2 py-0.5 rounded bg-stone-100 text-stone-600 text-[10px] font-semibold border border-stone-200"
                >
                  Archived
                </span>
              </div>

              <h4 class="font-bold text-sm text-brand-dark line-clamp-1">{{ item.title }}</h4>
              <p class="text-[11px] text-brand-muted mt-0.5">{{ item.academic_year_name }} - Semester {{ item.semester_name }}</p>

              <p class="text-xs text-brand-muted mt-2 line-clamp-2">
                {{ item.description || 'Tidak ada keterangan khusus untuk kegiatan ujian ini.' }}
              </p>

              <div class="mt-3.5 pt-3 border-t border-brand-border/60 space-y-1.5 text-xs">
                <div class="flex items-center justify-between text-brand-muted">
                  <span>Periode:</span>
                  <span class="font-medium text-brand-dark">{{ item.start_date }} s.d. {{ item.end_date }}</span>
                </div>
                <div class="flex items-center justify-between text-brand-muted">
                  <span>Rombel Terdaftar:</span>
                  <span class="font-medium text-brand-dark">{{ item.classes_count || 0 }} Kelas</span>
                </div>
                <div class="flex items-center justify-between text-brand-muted">
                  <span>Alokasi Meja:</span>
                  <span class="font-bold text-brand-dark">{{ item.allocated_students_count || item.allocations_count || 0 }} Siswa</span>
                </div>
                <div class="flex items-center justify-between text-brand-muted">
                  <span>Jadwal Mapel:</span>
                  <span class="font-bold text-brand-dark">{{ item.schedules_count || 0 }} Mapel</span>
                </div>
              </div>
            </div>

            <!-- Aksi Kartu -->
            <div class="mt-4 pt-3 border-t border-brand-border flex items-center justify-between">
              <button
                @click="navigateToEventDetail(item.id)"
                class="inline-flex items-center gap-1 text-xs font-semibold text-brand-primary hover:text-brand-primaryDark cursor-pointer"
              >
                <CalendarCheck class="w-3.5 h-3.5" />
                <span>Kelola Event</span>
              </button>
              <div class="flex items-center gap-1">
                <button
                  @click="openEditEventModal(item)"
                  class="p-1.5 rounded hover:bg-brand-cream text-brand-muted hover:text-brand-dark transition-colors cursor-pointer"
                  title="Ubah Event"
                >
                  <Edit3 class="w-3.5 h-3.5" />
                </button>
                <button
                  @click="handleDeleteEvent(item)"
                  class="p-1.5 rounded hover:bg-red-50 text-red-600 transition-colors cursor-pointer"
                  title="Hapus Event"
                >
                  <Trash2 class="w-3.5 h-3.5" />
                </button>
              </div>
            </div>
          </div>
        </div>

        <!-- Footer Pagination Event -->
        <div class="p-3.5 border-t border-brand-border bg-brand-cream/30 flex flex-col sm:flex-row items-center justify-between gap-2 text-xs">
          <p class="text-brand-muted">
            Menampilkan {{ filteredEvents.length === 0 ? 0 : (currentPage - 1) * pageSize + 1 }}
            sampai {{ Math.min(currentPage * pageSize, filteredEvents.length) }}
            dari {{ filteredEvents.length }} event
          </p>
          <div class="flex items-center gap-1">
            <button
              @click="currentPage--"
              :disabled="currentPage === 1"
              class="px-2.5 py-1 rounded border border-brand-border bg-white text-brand-muted hover:text-brand-dark disabled:opacity-40 cursor-pointer"
            >
              Sebelumnya
            </button>
            <template v-for="p in totalPages" :key="p">
              <button
                @click="currentPage = p"
                class="px-2.5 py-1 rounded cursor-pointer transition-colors"
                :class="p === currentPage ? 'bg-brand-primary text-white font-bold' : 'border border-brand-border bg-white text-brand-dark hover:bg-brand-cream'"
              >
                {{ p }}
              </button>
            </template>
            <button
              @click="currentPage++"
              :disabled="currentPage >= totalPages"
              class="px-2.5 py-1 rounded border border-brand-border bg-white text-brand-dark hover:bg-brand-cream disabled:opacity-40 cursor-pointer"
            >
              Selanjutnya
            </button>
          </div>
        </div>

      </div>

      <!-- ================================================================= -->
      <!-- TAB 2: MASTER RUANG UJIAN (ROOMS)                                 -->
      <!-- ================================================================= -->
      <div v-else-if="activeTab === 'rooms'" class="bg-brand-surface rounded-lg border border-brand-border overflow-hidden shadow-xs">

        <!-- Toolbar Kontrol Ruang -->
        <div class="p-3.5 border-b border-brand-border flex flex-col sm:flex-row sm:items-center justify-between gap-3 bg-brand-cream/30 text-xs">
          <div class="flex items-center gap-1.5 text-brand-muted">
            <span>Daftar laboratorium dan ruang ujian terdaftar di sistem</span>
          </div>

          <div class="flex items-center gap-2">
            <div class="relative w-full sm:w-64">
              <span class="absolute inset-y-0 left-0 flex items-center pl-2.5 text-brand-muted pointer-events-none">
                <Search class="w-3.5 h-3.5" />
              </span>
              <input
                type="text"
                v-model="searchQuery"
                @input="currentPage = 1"
                placeholder="Cari ruang / kode lab..."
                class="w-full pl-8 pr-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none placeholder:text-brand-muted/70"
              />
            </div>
          </div>
        </div>

        <!-- Tabel Master Ruang -->
        <div class="overflow-x-auto w-full">
          <table class="min-w-[760px] w-full text-left text-xs border-collapse">
            <thead class="bg-brand-cream/70 border-b border-brand-border text-brand-muted text-[11px] font-bold">
              <tr>
                <th class="p-3">Nama Ruang</th>
                <th class="p-3">Kode Ruang</th>
                <th class="p-3 text-center">Kapasitas Kursi</th>
                <th class="p-3">Lokasi / Gedung</th>
                <th class="p-3">Keterangan</th>
                <th class="p-3 text-center">Status</th>
                <th class="p-3 text-right">Aksi</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-brand-border">
              <tr v-if="isLoading">
                <td colspan="7" class="p-8 text-center text-brand-muted">Memuat data ruang ujian...</td>
              </tr>
              <tr v-else-if="paginatedRooms.length === 0">
                <td colspan="7" class="p-8 text-center text-brand-muted">Tidak ada ruang yang sesuai pencarian.</td>
              </tr>
              <tr
                v-for="r in paginatedRooms"
                :key="r.id"
                class="hover:bg-brand-cream/30 transition-colors"
              >
                <td class="p-3 font-bold text-brand-dark">{{ r.name }}</td>
                <td class="p-3">
                  <span class="px-2 py-0.5 rounded bg-brand-sand text-brand-dark font-mono font-semibold text-[10px] border border-brand-border">
                    {{ r.room_code }}
                  </span>
                </td>
                <td class="p-3 text-center font-bold text-brand-dark">{{ r.capacity }} Siswa</td>
                <td class="p-3 text-brand-muted">{{ r.location || '-' }}</td>
                <td class="p-3 text-brand-muted truncate max-w-xs">{{ r.description || '-' }}</td>
                <td class="p-3 text-center">
                  <span
                    class="px-2 py-0.5 rounded text-[10px] font-semibold border"
                    :class="r.is_active ? 'bg-emerald-50 text-emerald-800 border-emerald-200' : 'bg-red-50 text-red-800 border-red-200'"
                  >
                    {{ r.is_active ? 'Aktif' : 'Non-Aktif' }}
                  </span>
                </td>
                <td class="p-3 text-right whitespace-nowrap">
                  <div class="inline-flex items-center justify-end gap-1">
                    <button
                      @click="openEditRoomModal(r)"
                      class="p-1.5 rounded hover:bg-brand-cream text-brand-muted hover:text-brand-dark transition-colors cursor-pointer"
                      title="Ubah Ruang"
                    >
                      <Edit3 class="w-3.5 h-3.5" />
                    </button>
                    <button
                      @click="handleDeleteRoom(r)"
                      class="p-1.5 rounded hover:bg-red-50 text-red-600 hover:text-red-700 transition-colors cursor-pointer"
                      title="Hapus Ruang"
                    >
                      <Trash2 class="w-3.5 h-3.5" />
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- Footer Pagination Ruang -->
        <div class="p-3.5 border-t border-brand-border bg-brand-cream/30 flex flex-col sm:flex-row items-center justify-between gap-2 text-xs">
          <p class="text-brand-muted">
            Menampilkan {{ filteredRooms.length === 0 ? 0 : (currentPage - 1) * pageSize + 1 }}
            sampai {{ Math.min(currentPage * pageSize, filteredRooms.length) }}
            dari {{ filteredRooms.length }} ruang
          </p>
          <div class="flex items-center gap-1">
            <button
              @click="currentPage--"
              :disabled="currentPage === 1"
              class="px-2.5 py-1 rounded border border-brand-border bg-white text-brand-muted hover:text-brand-dark disabled:opacity-40 cursor-pointer"
            >
              Sebelumnya
            </button>
            <template v-for="p in totalRoomPages" :key="p">
              <button
                @click="currentPage = p"
                class="px-2.5 py-1 rounded cursor-pointer transition-colors"
                :class="p === currentPage ? 'bg-brand-primary text-white font-bold' : 'border border-brand-border bg-white text-brand-dark hover:bg-brand-cream'"
              >
                {{ p }}
              </button>
            </template>
            <button
              @click="currentPage++"
              :disabled="currentPage >= totalRoomPages"
              class="px-2.5 py-1 rounded border border-brand-border bg-white text-brand-dark hover:bg-brand-cream disabled:opacity-40 cursor-pointer"
            >
              Selanjutnya
            </button>
          </div>
        </div>

      </div>

      <!-- ================================================================= -->
      <!-- TAB 3: MASTER SESI WAKTU (SESSIONS)                               -->
      <!-- ================================================================= -->
      <div v-else-if="activeTab === 'sessions'" class="bg-brand-surface rounded-lg border border-brand-border overflow-hidden shadow-xs">

        <!-- Toolbar Kontrol Sesi -->
        <div class="p-3.5 border-b border-brand-border flex flex-col sm:flex-row sm:items-center justify-between gap-3 bg-brand-cream/30 text-xs">
          <div class="flex items-center gap-1.5 text-brand-muted">
            <span>Daftar shift dan rentang jam pelaksanaan ujian harian</span>
          </div>

          <div class="flex items-center gap-2">
            <div class="relative w-full sm:w-64">
              <span class="absolute inset-y-0 left-0 flex items-center pl-2.5 text-brand-muted pointer-events-none">
                <Search class="w-3.5 h-3.5" />
              </span>
              <input
                type="text"
                v-model="searchQuery"
                @input="currentPage = 1"
                placeholder="Cari nama sesi..."
                class="w-full pl-8 pr-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none placeholder:text-brand-muted/70"
              />
            </div>
          </div>
        </div>

        <!-- Tabel Master Sesi -->
        <div class="overflow-x-auto w-full">
          <table class="min-w-[760px] w-full text-left text-xs border-collapse">
            <thead class="bg-brand-cream/70 border-b border-brand-border text-brand-muted text-[11px] font-bold">
              <tr>
                <th class="p-3">Nama Sesi</th>
                <th class="p-3">Kode Sesi</th>
                <th class="p-3">Jam Mulai</th>
                <th class="p-3">Jam Selesai</th>
                <th class="p-3">Keterangan</th>
                <th class="p-3 text-right">Aksi</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-brand-border">
              <tr v-if="isLoading">
                <td colspan="6" class="p-8 text-center text-brand-muted">Memuat data sesi waktu...</td>
              </tr>
              <tr v-else-if="paginatedSessions.length === 0">
                <td colspan="6" class="p-8 text-center text-brand-muted">Tidak ada sesi yang sesuai pencarian.</td>
              </tr>
              <tr
                v-for="s in paginatedSessions"
                :key="s.id"
                class="hover:bg-brand-cream/30 transition-colors"
              >
                <td class="p-3 font-bold text-brand-dark">{{ s.name }}</td>
                <td class="p-3">
                  <span class="px-2 py-0.5 rounded bg-brand-sand text-brand-dark font-mono font-semibold text-[10px] border border-brand-border">
                    {{ s.session_code }}
                  </span>
                </td>
                <td class="p-3 font-semibold text-brand-dark">{{ s.start_time }} WIB</td>
                <td class="p-3 font-semibold text-brand-dark">{{ s.end_time }} WIB</td>
                <td class="p-3 text-brand-muted truncate max-w-xs">{{ s.description || '-' }}</td>
                <td class="p-3 text-right whitespace-nowrap">
                  <div class="inline-flex items-center justify-end gap-1">
                    <button
                      @click="openEditSessionModal(s)"
                      class="p-1.5 rounded hover:bg-brand-cream text-brand-muted hover:text-brand-dark transition-colors cursor-pointer"
                      title="Ubah Sesi"
                    >
                      <Edit3 class="w-3.5 h-3.5" />
                    </button>
                    <button
                      @click="handleDeleteSession(s)"
                      class="p-1.5 rounded hover:bg-red-50 text-red-600 hover:text-red-700 transition-colors cursor-pointer"
                      title="Hapus Sesi"
                    >
                      <Trash2 class="w-3.5 h-3.5" />
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- Footer Pagination Sesi -->
        <div class="p-3.5 border-t border-brand-border bg-brand-cream/30 flex flex-col sm:flex-row items-center justify-between gap-2 text-xs">
          <p class="text-brand-muted">
            Menampilkan {{ filteredSessions.length === 0 ? 0 : (currentPage - 1) * pageSize + 1 }}
            sampai {{ Math.min(currentPage * pageSize, filteredSessions.length) }}
            dari {{ filteredSessions.length }} sesi
          </p>
          <div class="flex items-center gap-1">
            <button
              @click="currentPage--"
              :disabled="currentPage === 1"
              class="px-2.5 py-1 rounded border border-brand-border bg-white text-brand-muted hover:text-brand-dark disabled:opacity-40 cursor-pointer"
            >
              Sebelumnya
            </button>
            <template v-for="p in totalSessionPages" :key="p">
              <button
                @click="currentPage = p"
                class="px-2.5 py-1 rounded cursor-pointer transition-colors"
                :class="p === currentPage ? 'bg-brand-primary text-white font-bold' : 'border border-brand-border bg-white text-brand-dark hover:bg-brand-cream'"
              >
                {{ p }}
              </button>
            </template>
            <button
              @click="currentPage++"
              :disabled="currentPage >= totalSessionPages"
              class="px-2.5 py-1 rounded border border-brand-border bg-white text-brand-dark hover:bg-brand-cream disabled:opacity-40 cursor-pointer"
            >
              Selanjutnya
            </button>
          </div>
        </div>

      </div>

    </div>

    <!-- ================================================================= -->
    <!-- MODAL 1: FORM BUAT / UBAH EVENT UJIAN                             -->
    <!-- ================================================================= -->
    <BaseModal
      :isOpen="showEventModal"
      :title="eventModalMode === 'create' ? 'Buat Event Ujian Baru' : 'Ubah Data Event Ujian'"
      subtitle="Pengaturan kegiatan ujian bersama tingkat sekolah dan rentang tanggal"
      maxWidth="max-w-lg"
      @close="showEventModal = false"
    >
      <div class="space-y-3.5 text-xs">
        <div>
          <label class="block text-xs font-semibold text-brand-dark mb-1">
            Judul Kegiatan Event <span class="text-red-500">*</span>
          </label>
          <input
            v-model="eventForm.title"
            type="text"
            placeholder="Contoh: Penilaian Akhir Semester (PAS) Ganjil 2026/2027"
            class="w-full px-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
          />
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <div>
            <label class="block text-xs font-semibold text-brand-dark mb-1">
              Tipe Ujian <span class="text-red-500">*</span>
            </label>
            <select
              v-model="eventForm.exam_type"
              class="w-full px-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none cursor-pointer"
            >
              <option value="pas">PAS (Penilaian Akhir Semester)</option>
              <option value="pts">PTS (Penilaian Tengah Semester)</option>
              <option value="pat">PAT (Penilaian Akhir Tahun)</option>
              <option value="us">Ujian Sekolah (US)</option>
              <option value="tryout">Tryout / Gladi Asesmen</option>
              <option value="anbk">Simulasi ANBK</option>
            </select>
          </div>

          <div>
            <label class="block text-xs font-semibold text-brand-dark mb-1">
              Tahun Ajaran <span class="text-red-500">*</span>
            </label>
            <select
              v-model="eventForm.academic_year_id"
              class="w-full px-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none cursor-pointer"
            >
              <option v-for="y in academicYears" :key="y.id" :value="y.id">{{ y.name }}</option>
            </select>
          </div>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <div>
            <label class="block text-xs font-semibold text-brand-dark mb-1">
              Semester <span class="text-red-500">*</span>
            </label>
            <select
              v-model="eventForm.semester_id"
              class="w-full px-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none cursor-pointer"
            >
              <option v-for="s in availableSemesters" :key="s.id" :value="s.id">{{ s.name }}</option>
            </select>
          </div>

          <div v-if="eventModalMode === 'edit'">
            <label class="block text-xs font-semibold text-brand-dark mb-1">Status Event</label>
            <select
              v-model="eventForm.status"
              class="w-full px-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none cursor-pointer"
            >
              <option value="draft">Draft (Persiapan)</option>
              <option value="ready">Ready (Terplot)</option>
              <option value="active">Active (Sedang Berlangsung)</option>
              <option value="completed">Completed (Selesai)</option>
              <option value="archived">Archived (Diarsipkan)</option>
            </select>
          </div>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <div>
            <label class="block text-xs font-semibold text-brand-dark mb-1">
              Tanggal Mulai <span class="text-red-500">*</span>
            </label>
            <input
              v-model="eventForm.start_date"
              type="date"
              class="w-full px-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
            />
          </div>

          <div>
            <label class="block text-xs font-semibold text-brand-dark mb-1">
              Tanggal Selesai <span class="text-red-500">*</span>
            </label>
            <input
              v-model="eventForm.end_date"
              type="date"
              class="w-full px-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
            />
          </div>
        </div>
        <div>
          <label class="block text-xs font-semibold text-brand-dark mb-1">Deskripsi / Catatan Tambahan</label>
          <textarea
            v-model="eventForm.description"
            rows="2"
            placeholder="Petunjuk teknis atau catatan panitia pelaksana..."
            class="w-full px-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
          ></textarea>
        </div>
      </div>

      <template #footer>
        <div class="flex items-center justify-end gap-2">
          <button
            type="button"
            @click="showEventModal = false"
            class="px-3.5 py-2 text-xs font-semibold rounded-md border border-brand-border text-brand-dark hover:bg-brand-cream cursor-pointer"
          >
            Batal
          </button>
          <button
            type="button"
            @click="handleSaveEvent"
            :disabled="isSavingEvent"
            class="inline-flex items-center gap-1.5 px-4 py-2 text-xs font-semibold rounded-md bg-brand-primary text-white hover:bg-brand-primaryDark transition-colors cursor-pointer disabled:opacity-50"
          >
            <RefreshCw v-if="isSavingEvent" class="w-3.5 h-3.5 animate-spin" />
            <span>{{ isSavingEvent ? 'Menyimpan...' : 'Simpan Event' }}</span>
          </button>
        </div>
      </template>
    </BaseModal>

    <!-- ================================================================= -->
    <!-- MODAL 2: FORM RUANG UJIAN                                         -->
    <!-- ================================================================= -->
    <BaseModal
      :isOpen="showRoomModal"
      :title="roomModalMode === 'create' ? 'Tambah Ruang Ujian Baru' : 'Ubah Data Ruang Ujian'"
      subtitle="Master laboratorium atau ruang kelas untuk penempatan meja peserta"
      maxWidth="max-w-lg"
      @close="showRoomModal = false"
    >
      <div class="space-y-3.5 text-xs">
        <div>
          <label class="block text-xs font-semibold text-brand-dark mb-1">
            Nama Ruang <span class="text-red-500">*</span>
          </label>
          <input
            v-model="roomForm.name"
            type="text"
            placeholder="Contoh: Laboratorium Komputer 1"
            class="w-full px-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none font-medium"
          />
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <div>
            <label class="block text-xs font-semibold text-brand-dark mb-1">
              Kode Ruang <span class="text-red-500">*</span>
            </label>
            <input
              v-model="roomForm.room_code"
              type="text"
              placeholder="Contoh: LAB-01"
              class="w-full px-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none font-mono uppercase"
            />
          </div>

          <div>
            <label class="block text-xs font-semibold text-brand-dark mb-1">
              Kapasitas Kursi <span class="text-red-500">*</span>
            </label>
            <input
              v-model.number="roomForm.capacity"
              type="number"
              min="1"
              max="200"
              class="w-full px-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
            />
          </div>
        </div>

        <div>
          <label class="block text-xs font-semibold text-brand-dark mb-1">Lokasi / Gedung</label>
          <input
            v-model="roomForm.location"
            type="text"
            placeholder="Contoh: Gedung B Lantai 2"
            class="w-full px-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
          />
        </div>

        <div>
          <label class="block text-xs font-semibold text-brand-dark mb-1">Keterangan Tambahan</label>
          <textarea
            v-model="roomForm.description"
            rows="2"
            placeholder="Spesifikasi komputer atau kondisi ruangan..."
            class="w-full px-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
          ></textarea>
        </div>

        <div class="flex items-center gap-2 pt-1">
          <input
            type="checkbox"
            id="roomIsActive"
            v-model="roomForm.is_active"
            class="rounded text-brand-primary focus:ring-0 cursor-pointer"
          />
          <label for="roomIsActive" class="font-medium text-brand-dark cursor-pointer select-none">
            Ruangan Aktif (Dapat digunakan untuk plotting ujian)
          </label>
        </div>
      </div>

      <template #footer>
        <div class="flex items-center justify-end gap-2">
          <button
            type="button"
            @click="showRoomModal = false"
            class="px-3.5 py-2 text-xs font-semibold rounded-md border border-brand-border text-brand-dark hover:bg-brand-cream cursor-pointer"
          >
            Batal
          </button>
          <button
            type="button"
            @click="handleSaveRoom"
            :disabled="isSavingRoom"
            class="inline-flex items-center gap-1.5 px-4 py-2 text-xs font-semibold rounded-md bg-brand-primary text-white hover:bg-brand-primaryDark transition-colors cursor-pointer disabled:opacity-50"
          >
            <RefreshCw v-if="isSavingRoom" class="w-3.5 h-3.5 animate-spin" />
            <span>{{ isSavingRoom ? 'Menyimpan...' : 'Simpan Ruang' }}</span>
          </button>
        </div>
      </template>
    </BaseModal>

    <!-- ================================================================= -->
    <!-- MODAL 3: FORM SESI UJIAN                                          -->
    <!-- ================================================================= -->
    <BaseModal
      :isOpen="showSessionModal"
      :title="sessionModalMode === 'create' ? 'Tambah Sesi Waktu Baru' : 'Ubah Data Sesi Waktu'"
      subtitle="Master shift jam pelaksanaan ujian per hari"
      maxWidth="max-w-lg"
      @close="showSessionModal = false"
    >
      <div class="space-y-3.5 text-xs">
        <div>
          <label class="block text-xs font-semibold text-brand-dark mb-1">
            Nama Sesi <span class="text-red-500">*</span>
          </label>
          <input
            v-model="sessionForm.name"
            type="text"
            placeholder="Contoh: Sesi 1 (Pagi)"
            class="w-full px-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none font-medium"
          />
        </div>

        <div>
          <label class="block text-xs font-semibold text-brand-dark mb-1">
            Kode Sesi <span class="text-red-500">*</span>
          </label>
          <input
            v-model="sessionForm.session_code"
            type="text"
            placeholder="Contoh: SESI-1"
            class="w-full px-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none font-mono uppercase"
          />
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <div>
            <label class="block text-xs font-semibold text-brand-dark mb-1">
              Jam Mulai <span class="text-red-500">*</span>
            </label>
            <input
              v-model="sessionForm.start_time"
              type="time"
              class="w-full px-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
            />
          </div>

          <div>
            <label class="block text-xs font-semibold text-brand-dark mb-1">
              Jam Selesai <span class="text-red-500">*</span>
            </label>
            <input
              v-model="sessionForm.end_time"
              type="time"
              class="w-full px-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
            />
          </div>
        </div>

        <div>
          <label class="block text-xs font-semibold text-brand-dark mb-1">Keterangan / Alur Shift</label>
          <textarea
            v-model="sessionForm.description"
            rows="2"
            placeholder="Keterangan alur shift sesi atau istirahat..."
            class="w-full px-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
          ></textarea>
        </div>
      </div>

      <template #footer>
        <div class="flex items-center justify-end gap-2">
          <button
            type="button"
            @click="showSessionModal = false"
            class="px-3.5 py-2 text-xs font-semibold rounded-md border border-brand-border text-brand-dark hover:bg-brand-cream cursor-pointer"
          >
            Batal
          </button>
          <button
            type="button"
            @click="handleSaveSession"
            :disabled="isSavingSession"
            class="inline-flex items-center gap-1.5 px-4 py-2 text-xs font-semibold rounded-md bg-brand-primary text-white hover:bg-brand-primaryDark transition-colors cursor-pointer disabled:opacity-50"
          >
            <RefreshCw v-if="isSavingSession" class="w-3.5 h-3.5 animate-spin" />
            <span>{{ isSavingSession ? 'Menyimpan...' : 'Simpan Sesi' }}</span>
          </button>
        </div>
      </template>
    </BaseModal>
  </AdminLayout>
</template>

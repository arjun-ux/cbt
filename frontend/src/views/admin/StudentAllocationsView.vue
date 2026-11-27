<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AdminLayout from '@/layouts/AdminLayout.vue'
import BaseModal from '@/components/common/BaseModal.vue'
import { examCenterApi } from '@/api/examCenter'
import { academicApi } from '@/api/academic'
import { useToastStore } from '@/stores/toast'
import { useConfirmStore } from '@/stores/confirm'
import {
  Users,
  Award,
  Search,
  Building2,
  Clock,
  Trash2,
  Edit3,
  CheckCircle2,
  AlertCircle,
  RefreshCw,
  ArrowUpDown,
  Table as TableIcon,
  LayoutGrid,
  RotateCcw,
  Plus,
  UserX,
  Layers,
  GraduationCap
} from 'lucide-vue-next'

const route = useRoute()
const router = useRouter()
const toastStore = useToastStore()
const confirmStore = useConfirmStore()

// State Data Utama
const isLoading = ref(false)
const events = ref([])
const selectedEventId = ref('')
const allocations = ref([])
const unallocatedStudents = ref([])
const rooms = ref([])
const sessions = ref([])
const classes = ref([])

// Sub-Tab: 'allocated' (Meja Terplot) | 'unallocated' (Antrean Belum Terplot)
const activeSubTab = ref('allocated')
const viewMode = ref('table') // 'table' | 'grid'

// Filter & Paging Meja Terplot
const searchQuery = ref('')
const filterRoom = ref('all')
const filterSession = ref('all')
const filterClass = ref('all')
const currentPage = ref(1)
const perPage = ref(15)
const sortColumn = ref('seat_number')
const sortDirection = ref('asc')

// Filter & Paging Antrean Belum Terplot
const unallocatedSearch = ref('')
const unallocatedClassFilter = ref('all')
const unallocatedCurrentPage = ref(1)
const unallocatedPageSize = ref(15)
const selectedUnallocatedIds = ref([])

// Modal Manual Allocate
const showManualAllocateModal = ref(false)
const isSavingManual = ref(false)
const manualAllocForm = ref({
  room_id: '',
  session_id: '',
  seat_mode: 'auto',
  start_seat: 1
})

// Modal Edit Alokasi Meja
const showEditAllocModal = ref(false)
const isSavingEditAlloc = ref(false)
const editingAlloc = ref(null)
const editAllocForm = ref({
  room_id: '',
  session_id: '',
  seat_number: 1
})

// Inisialisasi Data
const fetchEvents = async () => {
  try {
    const res = await examCenterApi.getEvents()
    events.value = res.data?.data || []
    
    // Pilih event dari query param atau event aktif pertama
    if (route.query.event_id && events.value.some(e => e.id === route.query.event_id)) {
      selectedEventId.value = route.query.event_id
    } else if (events.value.length > 0) {
      const activeEv = events.value.find(e => e.status === 'active' || e.status === 'ongoing')
      selectedEventId.value = activeEv ? activeEv.id : events.value[0].id
    }
  } catch (err) {
    console.error('Gagal mengambil daftar event:', err)
    toastStore.error('Gagal Memuat Event', 'Tidak dapat mengambil daftar kegiatan ujian.')
  }
}

const fetchEventDetails = async () => {
  if (!selectedEventId.value) return
  isLoading.value = true
  selectedUnallocatedIds.value = []
  try {
    const [allocRes, unallocRes, roomsRes, sessionsRes, classesRes] = await Promise.all([
      examCenterApi.getEventAllocations(selectedEventId.value),
      examCenterApi.getUnallocatedStudents(selectedEventId.value),
      examCenterApi.getRooms(),
      examCenterApi.getSessions(),
      academicApi.getClasses()
    ])

    allocations.value = allocRes.data?.data || []
    unallocatedStudents.value = unallocRes.data?.data || []
    rooms.value = roomsRes.data?.data || []
    sessions.value = sessionsRes.data?.data || []
    classes.value = classesRes.data?.data || []
  } catch (err) {
    console.error('Gagal memuat alokasi event:', err)
    toastStore.error('Gagal Memuat Alokasi', 'Terjadi kesalahan saat memuat data alokasi siswa.')
  } finally {
    isLoading.value = false
  }
}

onMounted(async () => {
  await fetchEvents()
  if (selectedEventId.value) {
    await fetchEventDetails()
  }
})

// Watcher pergantian event
watch(selectedEventId, async (newVal) => {
  if (newVal) {
    currentPage.value = 1
    unallocatedCurrentPage.value = 1
    await fetchEventDetails()
  }
})

// Reset halaman saat filter berubah
watch([searchQuery, filterRoom, filterSession, filterClass, perPage], () => {
  currentPage.value = 1
})
watch([unallocatedSearch, unallocatedClassFilter, unallocatedPageSize], () => {
  unallocatedCurrentPage.value = 1
})

// Statistik Ringkasan
const statsSummary = computed(() => {
  const totalAllocated = allocations.value.length
  const totalUnallocated = unallocatedStudents.value.length
  const totalCapacity = rooms.value.reduce((acc, r) => acc + (r.is_active ? (r.capacity || 0) : 0), 0)
  const activeSessionsCount = sessions.value.length
  return { totalAllocated, totalUnallocated, totalCapacity, activeSessionsCount }
})

// Data Meja Terplot Terfilter & Terurut
const filteredAllocations = computed(() => {
  let list = allocations.value.filter(item => {
    const q = searchQuery.value.toLowerCase().trim()
    const matchSearch = !q ||
      item.student_name?.toLowerCase().includes(q) ||
      item.student_nisn?.toLowerCase().includes(q) ||
      item.student_class?.toLowerCase().includes(q)

    const matchRoom = filterRoom.value === 'all' || item.room_id === filterRoom.value
    const matchSession = filterSession.value === 'all' || item.session_id === filterSession.value
    const matchClass = filterClass.value === 'all' || item.student_class === filterClass.value

    return matchSearch && matchRoom && matchSession && matchClass
  })

  list.sort((a, b) => {
    let valA = a[sortColumn.value]
    let valB = b[sortColumn.value]

    if (valA === null || valA === undefined) valA = ''
    if (valB === null || valB === undefined) valB = ''

    if (typeof valA === 'number' && typeof valB === 'number') {
      return sortDirection.value === 'asc' ? valA - valB : valB - valA
    }

    if (typeof valA === 'string') valA = valA.toLowerCase()
    if (typeof valB === 'string') valB = valB.toLowerCase()

    if (valA < valB) return sortDirection.value === 'asc' ? -1 : 1
    if (valA > valB) return sortDirection.value === 'asc' ? 1 : -1
    return 0
  })

  return list
})

const paginatedAllocations = computed(() => {
  const start = (currentPage.value - 1) * perPage.value
  return filteredAllocations.value.slice(start, start + perPage.value)
})

const totalPages = computed(() => {
  return Math.ceil(filteredAllocations.value.length / perPage.value) || 1
})

// Data Antrean Belum Terplot Terfilter
const filteredUnallocatedStudents = computed(() => {
  return unallocatedStudents.value.filter(s => {
    const q = unallocatedSearch.value.toLowerCase().trim()
    const matchSearch = !q ||
      s.student_name?.toLowerCase().includes(q) ||
      (s.student_nisn && s.student_nisn.toLowerCase().includes(q)) ||
      s.class_name?.toLowerCase().includes(q)

    const matchClass = unallocatedClassFilter.value === 'all' || s.class_id === unallocatedClassFilter.value

    return matchSearch && matchClass
  })
})

const totalUnallocatedPages = computed(() => {
  return Math.ceil(filteredUnallocatedStudents.value.length / unallocatedPageSize.value) || 1
})

const paginatedUnallocatedStudents = computed(() => {
  const start = (unallocatedCurrentPage.value - 1) * unallocatedPageSize.value
  return filteredUnallocatedStudents.value.slice(start, start + unallocatedPageSize.value)
})

// Checkbox selection antrean
const toggleSelectAllUnallocated = () => {
  if (selectedUnallocatedIds.value.length === filteredUnallocatedStudents.value.length) {
    selectedUnallocatedIds.value = []
  } else {
    selectedUnallocatedIds.value = filteredUnallocatedStudents.value.map(s => s.student_id)
  }
}

const toggleSelectUnallocated = (studentId) => {
  const idx = selectedUnallocatedIds.value.indexOf(studentId)
  if (idx > -1) {
    selectedUnallocatedIds.value.splice(idx, 1)
  } else {
    selectedUnallocatedIds.value.push(studentId)
  }
}

// Menghitung status okupansi meja di suatu ruangan & sesi
const getRoomSessionOccupancy = (roomId, sessionId) => {
  if (!roomId || !sessionId) return { occupied: 0, capacity: 0, remaining: 0 }
  const room = rooms.value.find(r => r.id === roomId)
  const capacity = room?.capacity || 0
  const occupied = allocations.value.filter(a => a.room_id === roomId && a.session_id === sessionId).length
  return {
    occupied,
    capacity,
    remaining: Math.max(0, capacity - occupied)
  }
}

// Handler Sort Alokasi
const handleSort = (column) => {
  if (sortColumn.value === column) {
    sortDirection.value = sortDirection.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortColumn.value = column
    sortDirection.value = 'asc'
  }
}

// Reset Semua Meja
const handleClearAllocations = async () => {
  const confirmed = await confirmStore.ask({
    title: 'Reset Alokasi Kursi Event',
    message: 'Apakah Anda yakin ingin mereset seluruh alokasi meja peserta? Seluruh siswa harus di-plot ulang untuk event ini.',
    confirmText: 'Reset Alokasi',
    confirmVariant: 'danger'
  })

  if (!confirmed) return

  try {
    await examCenterApi.clearEventAllocations(selectedEventId.value)
    toastStore.success('Alokasi Direset', 'Seluruh nomor meja peserta event ini telah dikosongkan.')
    await fetchEventDetails()
  } catch (err) {
    console.error('Gagal mereset alokasi:', err)
    toastStore.error('Gagal Reset', err.response?.data?.message || 'Terjadi kesalahan saat mereset alokasi.')
  }
}

// Lepas Alokasi Tunggal Siswa
const handleReleaseSingleAllocation = async (item) => {
  const confirmed = await confirmStore.ask({
    title: 'Lepas Alokasi Meja Siswa',
    message: `Lepas alokasi meja "${item.student_name}" (Meja ${item.seat_number})? Siswa akan dikembalikan ke antrean belum terplot.`,
    confirmText: 'Lepas Alokasi',
    confirmVariant: 'warning'
  })

  if (!confirmed) return

  try {
    await examCenterApi.deleteAllocation(selectedEventId.value, item.id)
    toastStore.success('Alokasi Dilepas', `Alokasi meja "${item.student_name}" berhasil dilepas.`)
    await fetchEventDetails()
  } catch (err) {
    console.error('Gagal melepas alokasi:', err)
    toastStore.error('Gagal Melepas Alokasi', err.response?.data?.message || 'Terjadi kesalahan saat melepas nomor meja.')
  }
}

// Handler Plotting Siswa Manual
const openManualAllocateModal = () => {
  if (selectedUnallocatedIds.value.length === 0) {
    toastStore.warning('Pilih Siswa', 'Pilih minimal satu siswa dari antrean untuk di-plot.')
    return
  }
  const activeRooms = rooms.value.filter(r => r.is_active)
  manualAllocForm.value = {
    room_id: activeRooms[0]?.id || '',
    session_id: sessions.value[0]?.id || '',
    seat_mode: 'auto',
    start_seat: 1
  }
  showManualAllocateModal.value = true
}

const openManualAllocateForSingle = (student) => {
  selectedUnallocatedIds.value = [student.student_id]
  openManualAllocateModal()
}

const handleExecuteManualAllocate = async () => {
  if (!manualAllocForm.value.room_id) {
    toastStore.warning('Validasi Gagal', 'Pilih ruangan laboratorium ujian.')
    return
  }
  if (!manualAllocForm.value.session_id) {
    toastStore.warning('Validasi Gagal', 'Pilih sesi waktu ujian.')
    return
  }
  if (selectedUnallocatedIds.value.length === 0) {
    toastStore.warning('Validasi Gagal', 'Pilih minimal satu siswa.')
    return
  }

  const occupancy = getRoomSessionOccupancy(manualAllocForm.value.room_id, manualAllocForm.value.session_id)
  if (selectedUnallocatedIds.value.length > occupancy.remaining) {
    toastStore.warning(
      'Kapasitas Tidak Cukup',
      `Sisa meja tersedia hanya ${occupancy.remaining} kursi, namun Anda memilih ${selectedUnallocatedIds.value.length} siswa.`
    )
    return
  }

  isSavingManual.value = true
  try {
    const payload = {
      room_id: manualAllocForm.value.room_id,
      session_id: manualAllocForm.value.session_id,
      student_ids: selectedUnallocatedIds.value,
      start_seat: manualAllocForm.value.seat_mode === 'custom' ? Number(manualAllocForm.value.start_seat) : 0
    }
    await examCenterApi.manualAllocate(selectedEventId.value, payload)
    toastStore.success(
      'Plotting Berhasil',
      `Berhasil mengalokasikan ${selectedUnallocatedIds.value.length} siswa ke ruangan terpilih.`
    )
    showManualAllocateModal.value = false
    selectedUnallocatedIds.value = []
    await fetchEventDetails()
  } catch (err) {
    console.error('Gagal alokasi manual:', err)
    toastStore.error('Gagal Plotting Manual', err.response?.data?.message || 'Terjadi kesalahan sistem saat alokasi siswa.')
  } finally {
    isSavingManual.value = false
  }
}

// Handler Edit Alokasi Siswa
const openEditAllocationModal = (item) => {
  editingAlloc.value = item
  editAllocForm.value = {
    room_id: item.room_id,
    session_id: item.session_id,
    seat_number: item.seat_number
  }
  showEditAllocModal.value = true
}

const handleSaveEditAllocation = async () => {
  if (!editAllocForm.value.seat_number || editAllocForm.value.seat_number < 1) {
    toastStore.warning('Validasi Gagal', 'Nomor meja harus berupa angka lebih besar dari 0.')
    return
  }

  isSavingEditAlloc.value = true
  try {
    const payload = {
      room_id: editAllocForm.value.room_id,
      session_id: editAllocForm.value.session_id,
      seat_number: Number(editAllocForm.value.seat_number)
    }
    await examCenterApi.updateAllocation(selectedEventId.value, editingAlloc.value.id, payload)
    toastStore.success('Alokasi Diperbarui', `Nomor meja ${editingAlloc.value.student_name} berhasil diperbarui.`)
    showEditAllocModal.value = false
    await fetchEventDetails()
  } catch (err) {
    console.error('Gagal update alokasi:', err)
    toastStore.error('Gagal Memperbarui', err.response?.data?.message || 'Nomor meja mungkin sudah terisi atau di luar kapasitas.')
  } finally {
    isSavingEditAlloc.value = false
  }
}
</script>

<template>
  <AdminLayout>
    <div class="space-y-5">

      <!-- Header & Pemilihan Event Ujian Induk -->
      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pb-2 border-b border-brand-border">
        <div>
          <h2 class="text-xl font-bold text-brand-dark">Plotting Peserta Ujian</h2>
          <p class="text-xs text-brand-muted mt-0.5">
            Alokasi peserta ujian ke ruangan laboratorium komputer, sesi waktu pelaksanaan, dan nomor meja CBT.
          </p>
        </div>

        <!-- Selector Event Ujian Induk -->
        <div class="flex items-center gap-2">
          <span class="text-xs font-semibold text-brand-muted shrink-0">Kegiatan Ujian:</span>
          <select
            v-model="selectedEventId"
            class="px-3 py-1.5 rounded-md border border-brand-border bg-white text-xs font-semibold text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none max-w-[260px] truncate shadow-2xs"
          >
            <option v-if="events.length === 0" value="" disabled>Belum ada event ujian</option>
            <option v-for="ev in events" :key="ev.id" :value="ev.id">
              {{ ev.title }} ({{ ev.academic_year_name }})
            </option>
          </select>
        </div>
      </div>

      <!-- Ringkasan Statistik Cepat -->
      <div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Siswa Terplot</span>
            <Award class="w-4 h-4 text-brand-primary" />
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">{{ statsSummary.totalAllocated }} Siswa</p>
        </div>

        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Antrean Belum Terplot</span>
            <UserX class="w-4 h-4" :class="statsSummary.totalUnallocated > 0 ? 'text-amber-600' : 'text-brand-muted'" />
          </div>
          <p class="text-xl font-bold mt-1" :class="statsSummary.totalUnallocated > 0 ? 'text-amber-700' : 'text-brand-dark'">
            {{ statsSummary.totalUnallocated }} Siswa
          </p>
        </div>

        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Kapasitas Ruang Lab</span>
            <Building2 class="w-4 h-4 text-brand-goldDark" />
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">{{ statsSummary.totalCapacity }} Meja</p>
        </div>

        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Sesi Waktu Terdaftar</span>
            <Clock class="w-4 h-4 text-emerald-600" />
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">{{ statsSummary.activeSessionsCount }} Sesi</p>
        </div>
      </div>

      <!-- Kontainer Utama Sub-Tab Alokasi -->
      <div class="bg-brand-surface rounded-lg border border-brand-border overflow-hidden shadow-xs">

        <!-- Sub-Navigasi Tab: Meja Terplot vs Antrean Belum Terplot -->
        <div class="p-3 border-b border-brand-border bg-brand-cream/40 flex flex-col sm:flex-row sm:items-center justify-between gap-3 text-xs">
          <div class="inline-flex rounded-md border border-brand-border bg-white p-0.5">
            <button
              @click="activeSubTab = 'allocated'"
              :class="activeSubTab === 'allocated' ? 'bg-brand-primary text-white font-semibold' : 'text-brand-muted hover:text-brand-dark'"
              class="px-3 py-1.5 rounded text-xs transition-colors cursor-pointer flex items-center gap-1.5"
            >
              <Award class="w-3.5 h-3.5" />
              <span>Daftar Meja Terplot ({{ allocations.length }})</span>
            </button>
            <button
              @click="activeSubTab = 'unallocated'"
              :class="activeSubTab === 'unallocated' ? 'bg-brand-primary text-white font-semibold' : 'text-brand-muted hover:text-brand-dark'"
              class="px-3 py-1.5 rounded text-xs transition-colors cursor-pointer flex items-center gap-1.5"
            >
              <UserX class="w-3.5 h-3.5" />
              <span>Antrean Belum Terplot</span>
              <span
                v-if="unallocatedStudents.length > 0"
                :class="activeSubTab === 'unallocated' ? 'bg-white/20 text-white' : 'bg-amber-100 text-amber-800'"
                class="px-1.5 py-0.2 rounded-full text-[10px] font-bold"
              >
                {{ unallocatedStudents.length }}
              </span>
            </button>
          </div>

          <div class="flex items-center gap-2">
            <button
              v-if="activeSubTab === 'unallocated' && selectedUnallocatedIds.length > 0"
              @click="openManualAllocateModal"
              class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark transition-colors shadow-xs cursor-pointer"
            >
              <Plus class="w-3.5 h-3.5" />
              <span>Plot Terpilih ({{ selectedUnallocatedIds.length }})</span>
            </button>
            <button
              v-if="activeSubTab === 'allocated' && allocations.length > 0"
              @click="handleClearAllocations"
              class="inline-flex items-center gap-1 px-2.5 py-1.5 text-xs font-semibold rounded border border-red-200 text-red-600 hover:bg-red-50 transition-colors cursor-pointer"
              title="Reset Seluruh Alokasi Meja"
            >
              <RotateCcw class="w-3.5 h-3.5" />
              <span>Reset Semua Meja</span>
            </button>
          </div>
        </div>

        <!-- ============================================================= -->
        <!-- SUB-TAB 1: DAFTAR MEJA TERPLOT                                -->
        <!-- ============================================================= -->
        <div v-if="activeSubTab === 'allocated'">
          <!-- Toolbar Kontrol: Baris, Filter Ruang & Sesi, Pencarian, Mode View -->
          <div class="p-3.5 border-b border-brand-border flex flex-col md:flex-row md:items-center justify-between gap-3 bg-brand-cream/30 text-xs">
            <div class="flex flex-wrap items-center gap-3">
              <!-- Baris per halaman -->
              <div class="flex items-center gap-1.5 text-brand-muted">
                <span>Baris:</span>
                <select
                  v-model.number="perPage"
                  class="px-2 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
                >
                  <option :value="15">15</option>
                  <option :value="30">30</option>
                  <option :value="50">50</option>
                  <option :value="100">100</option>
                </select>
              </div>

              <!-- Filter Ruangan -->
              <div class="flex items-center gap-1.5 text-brand-muted">
                <span>Ruang:</span>
                <select
                  v-model="filterRoom"
                  class="px-2.5 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none max-w-[130px] truncate"
                >
                  <option value="all">Semua Ruang</option>
                  <option v-for="r in rooms" :key="r.id" :value="r.id">{{ r.name }}</option>
                </select>
              </div>

              <!-- Filter Sesi -->
              <div class="flex items-center gap-1.5 text-brand-muted">
                <span>Sesi:</span>
                <select
                  v-model="filterSession"
                  class="px-2.5 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none max-w-[130px] truncate"
                >
                  <option value="all">Semua Sesi</option>
                  <option v-for="s in sessions" :key="s.id" :value="s.id">{{ s.name }}</option>
                </select>
              </div>

              <!-- Filter Kelas -->
              <div class="flex items-center gap-1.5 text-brand-muted">
                <span>Kelas:</span>
                <select
                  v-model="filterClass"
                  class="px-2.5 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none max-w-[130px] truncate"
                >
                  <option value="all">Semua Kelas</option>
                  <option v-for="c in classes" :key="c.id" :value="c.name">{{ c.name }}</option>
                </select>
              </div>
            </div>

            <div class="flex items-center gap-2">
              <!-- Pencarian Cepat -->
              <div class="relative w-full md:w-56">
                <span class="absolute inset-y-0 left-0 flex items-center pl-2.5 text-brand-muted pointer-events-none">
                  <Search class="w-3.5 h-3.5" />
                </span>
                <input
                  type="text"
                  v-model="searchQuery"
                  placeholder="Cari siswa, NISN, kelas..."
                  class="w-full pl-8 pr-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none placeholder:text-brand-muted/70"
                />
              </div>

              <!-- Toggle View Mode -->
              <div class="inline-flex rounded border border-brand-border bg-white p-0.5 shrink-0">
                <button
                  @click="viewMode = 'table'"
                  :class="viewMode === 'table' ? 'bg-brand-primary text-white' : 'text-brand-muted hover:text-brand-dark'"
                  class="p-1 rounded text-xs transition-colors cursor-pointer"
                  title="Tampilan Tabel"
                >
                  <TableIcon class="w-3.5 h-3.5" />
                </button>
                <button
                  @click="viewMode = 'grid'"
                  :class="viewMode === 'grid' ? 'bg-brand-primary text-white' : 'text-brand-muted hover:text-brand-dark'"
                  class="p-1 rounded text-xs transition-colors cursor-pointer"
                  title="Tampilan Denah / Kartu"
                >
                  <LayoutGrid class="w-3.5 h-3.5" />
                </button>
              </div>
            </div>
          </div>

          <!-- TAMPILAN TABEL MEJA TERPLOT -->
          <div v-if="viewMode === 'table'" class="overflow-x-auto w-full">
            <table class="min-w-[800px] w-full text-left text-xs border-collapse">
              <thead class="bg-brand-cream/70 border-b border-brand-border text-brand-muted text-[11px] font-bold whitespace-nowrap">
                <tr>
                  <th class="p-3 w-12 text-center">No</th>
                  <th @click="handleSort('seat_number')" class="p-3 w-28 cursor-pointer select-none hover:text-brand-dark transition-colors">
                    <div class="flex items-center gap-1">
                      <span>No Meja</span>
                      <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                    </div>
                  </th>
                  <th @click="handleSort('student_name')" class="p-3 cursor-pointer select-none hover:text-brand-dark transition-colors">
                    <div class="flex items-center gap-1">
                      <span>Identitas Siswa</span>
                      <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                    </div>
                  </th>
                  <th class="p-3">Kelas</th>
                  <th class="p-3">Ruangan Lab</th>
                  <th class="p-3">Sesi Ujian</th>
                  <th class="p-3 text-center">Status</th>
                  <th class="p-3 text-right">Aksi</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-brand-border">
                <tr v-if="isLoading">
                  <td colspan="8" class="p-8 text-center text-brand-muted">
                    Memuat data alokasi siswa...
                  </td>
                </tr>
                <tr v-else-if="filteredAllocations.length === 0">
                  <td colspan="8" class="p-8 text-center text-brand-muted">
                    Belum ada siswa yang dialokasikan atau tidak sesuai filter.
                  </td>
                </tr>
                <tr
                  v-for="(item, idx) in paginatedAllocations"
                  :key="item.id"
                  class="hover:bg-brand-cream/30 transition-colors whitespace-nowrap"
                >
                  <td class="p-3 text-center font-mono text-brand-muted">
                    {{ ((currentPage - 1) * perPage) + idx + 1 }}
                  </td>
                  <td class="p-3">
                    <span class="inline-flex items-center px-2.5 py-0.5 rounded font-mono font-bold text-xs bg-brand-primary text-white shadow-2xs">
                      Meja {{ item.seat_number }}
                    </span>
                  </td>
                  <td class="p-3">
                    <div class="font-bold text-brand-dark">{{ item.student_name }}</div>
                    <div class="text-[11px] text-brand-muted font-mono">NISN: {{ item.student_nisn || '-' }}</div>
                  </td>
                  <td class="p-3">
                    <span class="px-2 py-0.5 rounded bg-brand-cream text-brand-dark text-[11px] font-semibold border border-brand-border">
                      {{ item.student_class }}
                    </span>
                  </td>
                  <td class="p-3 text-brand-dark font-medium">
                    {{ item.room_name }}
                  </td>
                  <td class="p-3 text-brand-dark font-medium">
                    {{ item.session_name }}
                  </td>
                  <td class="p-3 text-center">
                    <span class="px-2 py-0.5 rounded text-[10px] font-semibold bg-emerald-50 text-emerald-800 border border-emerald-200">
                      Terplot
                    </span>
                  </td>
                  <td class="p-3 text-right">
                    <div class="inline-flex items-center justify-end gap-1">
                      <button
                        @click="openEditAllocationModal(item)"
                        class="p-1.5 rounded hover:bg-brand-cream text-brand-muted hover:text-brand-dark transition-colors cursor-pointer"
                        title="Ubah Alokasi Meja"
                      >
                        <Edit3 class="w-3.5 h-3.5" />
                      </button>
                      <button
                        @click="handleReleaseSingleAllocation(item)"
                        class="p-1.5 rounded hover:bg-red-50 text-red-600 hover:text-red-700 transition-colors cursor-pointer"
                        title="Lepas Alokasi"
                      >
                        <Trash2 class="w-3.5 h-3.5" />
                      </button>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <!-- TAMPILAN GRID KARTU DENAH MEJA -->
          <div v-else class="p-4 grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6 gap-3">
            <div
              v-for="item in paginatedAllocations"
              :key="item.id"
              class="bg-white rounded-lg border border-brand-border p-3 flex flex-col justify-between hover:border-brand-primary transition-colors shadow-2xs"
            >
              <div>
                <div class="flex items-center justify-between mb-1.5">
                  <span class="text-[10px] font-mono font-bold px-1.5 py-0.5 rounded bg-brand-primary text-white">
                    #{{ item.seat_number }}
                  </span>
                  <span class="text-[10px] font-semibold text-brand-muted uppercase truncate max-w-[70px]">
                    {{ item.student_class }}
                  </span>
                </div>
                <h4 class="font-bold text-xs text-brand-dark line-clamp-1" :title="item.student_name">
                  {{ item.student_name }}
                </h4>
                <p class="text-[10px] font-mono text-brand-muted mt-0.5">{{ item.student_nisn || '-' }}</p>
                <div class="mt-2 pt-2 border-t border-brand-border/60 text-[10px] text-brand-muted space-y-0.5">
                  <div class="truncate"><span class="font-medium">R:</span> {{ item.room_name }}</div>
                  <div class="truncate"><span class="font-medium">S:</span> {{ item.session_name }}</div>
                </div>
              </div>

              <div class="mt-2.5 pt-2 border-t border-brand-border flex items-center justify-end gap-1">
                <button
                  @click="openEditAllocationModal(item)"
                  class="p-1 rounded text-brand-muted hover:text-brand-dark hover:bg-brand-cream cursor-pointer"
                  title="Ubah"
                >
                  <Edit3 class="w-3 h-3" />
                </button>
                <button
                  @click="handleReleaseSingleAllocation(item)"
                  class="p-1 rounded text-red-500 hover:text-red-700 hover:bg-red-50 cursor-pointer"
                  title="Lepas"
                >
                  <Trash2 class="w-3 h-3" />
                </button>
              </div>
            </div>
          </div>

          <!-- Pagination Footer Meja Terplot -->
          <div class="p-3.5 border-t border-brand-border bg-brand-cream/30 flex flex-col sm:flex-row items-center justify-between gap-2 text-xs">
            <p class="text-brand-muted">
              {{ filteredAllocations.length === 0
                ? 'Menampilkan 0 alokasi'
                : `Menampilkan ${((currentPage - 1) * perPage) + 1} sampai ${Math.min(currentPage * perPage, filteredAllocations.length)} dari ${filteredAllocations.length} alokasi`
              }}
            </p>
            <div v-if="totalPages > 1" class="flex items-center gap-1">
              <button
                @click="currentPage--"
                :disabled="currentPage <= 1"
                class="px-2.5 py-1 rounded border border-brand-border bg-white text-xs disabled:opacity-50 cursor-pointer"
              >
                Sebelumnya
              </button>
              <button
                v-for="p in totalPages"
                :key="p"
                @click="currentPage = p"
                :class="[
                  'px-2.5 py-1 rounded text-xs font-semibold cursor-pointer',
                  currentPage === p ? 'bg-brand-primary text-white font-bold' : 'border border-brand-border bg-white text-brand-dark hover:bg-brand-cream'
                ]"
              >
                {{ p }}
              </button>
              <button
                @click="currentPage++"
                :disabled="currentPage >= totalPages"
                class="px-2.5 py-1 rounded border border-brand-border bg-white text-xs disabled:opacity-50 cursor-pointer"
              >
                Selanjutnya
              </button>
            </div>
          </div>
        </div>

        <!-- ============================================================= -->
        <!-- SUB-TAB 2: ANTREAN BELUM TERPLOT                              -->
        <!-- ============================================================= -->
        <div v-else>
          <!-- Toolbar Antrean -->
          <div class="p-3.5 border-b border-brand-border flex flex-col md:flex-row md:items-center justify-between gap-3 bg-brand-cream/30 text-xs">
            <div class="flex flex-wrap items-center gap-3">
              <!-- Filter Kelas -->
              <div class="flex items-center gap-1.5 text-brand-muted">
                <span>Filter Kelas:</span>
                <select
                  v-model="unallocatedClassFilter"
                  class="px-2.5 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none max-w-[150px] truncate"
                >
                  <option value="all">Semua Kelas</option>
                  <option v-for="c in classes" :key="c.id" :value="c.id">{{ c.name }}</option>
                </select>
              </div>

              <!-- Baris per halaman -->
              <div class="flex items-center gap-1.5 text-brand-muted">
                <span>Baris:</span>
                <select
                  v-model.number="unallocatedPageSize"
                  class="px-2 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
                >
                  <option :value="15">15</option>
                  <option :value="30">30</option>
                  <option :value="50">50</option>
                  <option :value="100">100</option>
                </select>
              </div>
            </div>

            <div class="flex items-center gap-2">
              <div class="relative w-full md:w-56">
                <span class="absolute inset-y-0 left-0 flex items-center pl-2.5 text-brand-muted pointer-events-none">
                  <Search class="w-3.5 h-3.5" />
                </span>
                <input
                  type="text"
                  v-model="unallocatedSearch"
                  placeholder="Cari siswa dalam antrean..."
                  class="w-full pl-8 pr-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none placeholder:text-brand-muted/70"
                />
              </div>
            </div>
          </div>

          <!-- Tabel Antrean Belum Terplot -->
          <div class="overflow-x-auto w-full">
            <table class="min-w-[700px] w-full text-left text-xs border-collapse">
              <thead class="bg-brand-cream/70 border-b border-brand-border text-brand-muted text-[11px] font-bold whitespace-nowrap">
                <tr>
                  <th class="p-3 w-10 text-center">
                    <input
                      type="checkbox"
                      :checked="selectedUnallocatedIds.length > 0 && selectedUnallocatedIds.length === filteredUnallocatedStudents.length"
                      @change="toggleSelectAllUnallocated"
                      class="rounded border-brand-border text-brand-primary focus:ring-brand-primary"
                    />
                  </th>
                  <th class="p-3 w-12 text-center">No</th>
                  <th class="p-3">Nama Siswa & NISN</th>
                  <th class="p-3">Rombongan Belajar</th>
                  <th class="p-3 text-center">Status</th>
                  <th class="p-3 text-right">Aksi</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-brand-border">
                <tr v-if="filteredUnallocatedStudents.length === 0">
                  <td colspan="6" class="p-8 text-center text-brand-muted">
                    <span v-if="unallocatedStudents.length === 0" class="text-emerald-700 font-medium">
                      Seluruh siswa telah dialokasikan ke ruangan & sesi ujian.
                    </span>
                    <span v-else>
                      Tidak ada antrean yang cocok dengan kriteria pencarian/filter.
                    </span>
                  </td>
                </tr>
                <tr
                  v-for="(stu, idx) in paginatedUnallocatedStudents"
                  :key="stu.student_id"
                  class="hover:bg-brand-cream/30 transition-colors whitespace-nowrap"
                  :class="selectedUnallocatedIds.includes(stu.student_id) ? 'bg-brand-cream/50' : ''"
                >
                  <td class="p-3 text-center">
                    <input
                      type="checkbox"
                      :checked="selectedUnallocatedIds.includes(stu.student_id)"
                      @change="toggleSelectUnallocated(stu.student_id)"
                      class="rounded border-brand-border text-brand-primary focus:ring-brand-primary"
                    />
                  </td>
                  <td class="p-3 text-center font-mono text-brand-muted">
                    {{ ((unallocatedCurrentPage - 1) * unallocatedPageSize) + idx + 1 }}
                  </td>
                  <td class="p-3">
                    <div class="font-bold text-brand-dark">{{ stu.student_name }}</div>
                    <div class="text-[11px] text-brand-muted font-mono">NISN: {{ stu.student_nisn || '-' }}</div>
                  </td>
                  <td class="p-3">
                    <span class="px-2 py-0.5 rounded bg-brand-cream text-brand-dark text-[11px] font-semibold border border-brand-border">
                      {{ stu.class_name }}
                    </span>
                  </td>
                  <td class="p-3 text-center">
                    <span class="px-2 py-0.5 rounded text-[10px] font-semibold bg-amber-50 text-amber-800 border border-amber-200">
                      Antrean
                    </span>
                  </td>
                  <td class="p-3 text-right">
                    <button
                      @click="openManualAllocateForSingle(stu)"
                      class="px-2.5 py-1 rounded bg-brand-primary text-white text-[11px] font-semibold hover:bg-brand-primaryDark transition-colors cursor-pointer"
                    >
                      Plot Siswa
                    </button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <!-- Pagination Footer Antrean -->
          <div class="p-3.5 border-t border-brand-border bg-brand-cream/30 flex flex-col sm:flex-row items-center justify-between gap-2 text-xs">
            <p class="text-brand-muted">
              {{ filteredUnallocatedStudents.length === 0
                ? 'Menampilkan 0 antrean'
                : `Menampilkan ${((unallocatedCurrentPage - 1) * unallocatedPageSize) + 1} sampai ${Math.min(unallocatedCurrentPage * unallocatedPageSize, filteredUnallocatedStudents.length)} dari ${filteredUnallocatedStudents.length} siswa antrean`
              }}
              <span v-if="selectedUnallocatedIds.length > 0" class="font-bold text-brand-dark ml-1">
                ({{ selectedUnallocatedIds.length }} dipilih)
              </span>
            </p>
            <div v-if="totalUnallocatedPages > 1" class="flex items-center gap-1">
              <button
                @click="unallocatedCurrentPage--"
                :disabled="unallocatedCurrentPage <= 1"
                class="px-2.5 py-1 rounded border border-brand-border bg-white text-xs disabled:opacity-50 cursor-pointer"
              >
                Sebelumnya
              </button>
              <button
                v-for="p in totalUnallocatedPages"
                :key="p"
                @click="unallocatedCurrentPage = p"
                :class="[
                  'px-2.5 py-1 rounded text-xs font-semibold cursor-pointer',
                  unallocatedCurrentPage === p ? 'bg-brand-primary text-white font-bold' : 'border border-brand-border bg-white text-brand-dark hover:bg-brand-cream'
                ]"
              >
                {{ p }}
              </button>
              <button
                @click="unallocatedCurrentPage++"
                :disabled="unallocatedCurrentPage >= totalUnallocatedPages"
                class="px-2.5 py-1 rounded border border-brand-border bg-white text-xs disabled:opacity-50 cursor-pointer"
              >
                Selanjutnya
              </button>
            </div>
          </div>
        </div>

      </div>

    </div>

    <!-- MODAL: PLOTTING MANUAL SISWA KE RUANGAN & SESI -->
    <BaseModal
      :isOpen="showManualAllocateModal"
      title="Plotting Siswa Manual ke Ruangan & Sesi"
      :subtitle="`Alokasikan ${selectedUnallocatedIds.length} siswa terpilih ke ruangan laboratorium dan sesi ujian`"
      maxWidth="max-w-md"
      @close="showManualAllocateModal = false"
    >
      <form @submit.prevent="handleExecuteManualAllocate" class="space-y-4 text-xs">
        <div class="p-3 rounded-md bg-brand-cream/50 border border-brand-border text-brand-dark text-xs">
          Pilih ruangan laboratorium dan sesi waktu untuk <strong>{{ selectedUnallocatedIds.length }} siswa</strong> terpilih. Kursi akan dialokasikan secara berurutan sesuai nomor meja kosong yang tersedia.
        </div>

        <div>
          <label class="block font-semibold text-brand-dark mb-1">
            Ruangan Laboratorium <span class="text-red-500">*</span>
          </label>
          <select
            v-model="manualAllocForm.room_id"
            required
            class="w-full px-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary"
          >
            <option value="" disabled>-- Pilih Ruangan --</option>
            <option v-for="r in rooms.filter(rm => rm.is_active)" :key="r.id" :value="r.id">
              {{ r.name }} (Kapasitas: {{ r.capacity }} meja)
            </option>
          </select>
        </div>

        <div>
          <label class="block font-semibold text-brand-dark mb-1">
            Sesi Waktu Pelaksanaan <span class="text-red-500">*</span>
          </label>
          <select
            v-model="manualAllocForm.session_id"
            required
            class="w-full px-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary"
          >
            <option value="" disabled>-- Pilih Sesi --</option>
            <option v-for="s in sessions" :key="s.id" :value="s.id">
              {{ s.name }} ({{ s.start_time }} - {{ s.end_time }})
            </option>
          </select>
        </div>

        <!-- Kartu Indikator Okupansi Ruang -->
        <div
          v-if="manualAllocForm.room_id && manualAllocForm.session_id"
          class="p-3 rounded-md border text-xs"
          :class="getRoomSessionOccupancy(manualAllocForm.room_id, manualAllocForm.session_id).remaining >= selectedUnallocatedIds.length ? 'bg-emerald-50/70 border-emerald-200 text-emerald-800' : 'bg-red-50 border-red-200 text-red-700'"
        >
          <div class="flex items-center justify-between font-semibold">
            <span>Status Okupansi Ruang & Sesi:</span>
            <span>
              {{ getRoomSessionOccupancy(manualAllocForm.room_id, manualAllocForm.session_id).occupied }} /
              {{ getRoomSessionOccupancy(manualAllocForm.room_id, manualAllocForm.session_id).capacity }} Kursi
            </span>
          </div>
          <div class="mt-1 flex items-center justify-between text-[11px]">
            <span>Sisa Meja Kosong:</span>
            <span class="font-bold">
              {{ getRoomSessionOccupancy(manualAllocForm.room_id, manualAllocForm.session_id).remaining }} Meja
            </span>
          </div>
          <p
            v-if="getRoomSessionOccupancy(manualAllocForm.room_id, manualAllocForm.session_id).remaining < selectedUnallocatedIds.length"
            class="mt-1 text-[11px] font-semibold text-red-700"
          >
            Kapasitas ruangan ini tidak mencukupi untuk {{ selectedUnallocatedIds.length }} siswa. Silakan kurangi siswa yang dipilih atau pilih ruangan/sesi lain.
          </p>
        </div>

        <div>
          <label class="block font-semibold text-brand-dark mb-1">
            Penomoran Meja
          </label>
          <div class="space-y-1.5">
            <label class="flex items-center gap-2 cursor-pointer">
              <input type="radio" value="auto" v-model="manualAllocForm.seat_mode" class="text-brand-primary" />
              <span>Otomatis (mengisi nomor meja kosong berikutnya)</span>
            </label>
            <label class="flex items-center gap-2 cursor-pointer">
              <input type="radio" value="custom" v-model="manualAllocForm.seat_mode" class="text-brand-primary" />
              <span>Mulai dari nomor meja tertentu:</span>
            </label>
            <input
              v-if="manualAllocForm.seat_mode === 'custom'"
              type="number"
              v-model.number="manualAllocForm.start_seat"
              min="1"
              class="w-32 ml-5 px-2.5 py-1 rounded border border-brand-border bg-white text-xs font-mono"
            />
          </div>
        </div>

        <div class="pt-3 border-t border-brand-border flex items-center justify-end gap-2">
          <button
            type="button"
            @click="showManualAllocateModal = false"
            class="px-3 py-1.5 rounded border border-brand-border bg-white text-brand-dark hover:bg-brand-cream cursor-pointer"
          >
            Batal
          </button>
          <button
            type="submit"
            :disabled="isSavingManual || getRoomSessionOccupancy(manualAllocForm.room_id, manualAllocForm.session_id).remaining < selectedUnallocatedIds.length"
            class="px-4 py-1.5 rounded bg-brand-primary text-white font-semibold hover:bg-brand-primaryDark transition-colors disabled:opacity-50 cursor-pointer"
          >
            {{ isSavingManual ? 'Menyimpan...' : 'Alokasikan Siswa' }}
          </button>
        </div>
      </form>
    </BaseModal>

    <!-- MODAL: UBAH ALOKASI MEJA SISWA -->
    <BaseModal
      :isOpen="showEditAllocModal"
      title="Ubah Alokasi Meja Siswa"
      subtitle="Pindahkan siswa ke ruangan, sesi, atau nomor meja lain"
      maxWidth="max-w-md"
      @close="showEditAllocModal = false"
    >
      <form v-if="editingAlloc" @submit.prevent="handleSaveEditAllocation" class="space-y-3.5 text-xs">
        <div class="p-2.5 rounded bg-brand-cream/50 border border-brand-border">
          <div class="font-bold text-brand-dark">{{ editingAlloc.student_name }}</div>
          <div class="text-[11px] text-brand-muted">NISN: {{ editingAlloc.student_nisn || '-' }} &bull; Kelas: {{ editingAlloc.student_class }}</div>
        </div>

        <div>
          <label class="block font-semibold text-brand-dark mb-1">Ruangan Laboratorium</label>
          <select
            v-model="editAllocForm.room_id"
            required
            class="w-full px-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary"
          >
            <option v-for="r in rooms.filter(rm => rm.is_active)" :key="r.id" :value="r.id">
              {{ r.name }} (Kapasitas: {{ r.capacity }})
            </option>
          </select>
        </div>

        <div>
          <label class="block font-semibold text-brand-dark mb-1">Sesi Ujian</label>
          <select
            v-model="editAllocForm.session_id"
            required
            class="w-full px-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary"
          >
            <option v-for="s in sessions" :key="s.id" :value="s.id">
              {{ s.name }} ({{ s.start_time }} - {{ s.end_time }})
            </option>
          </select>
        </div>

        <div>
          <label class="block font-semibold text-brand-dark mb-1">Nomor Meja</label>
          <input
            type="number"
            v-model.number="editAllocForm.seat_number"
            min="1"
            required
            class="w-full px-3 py-1.5 rounded border border-brand-border bg-white text-xs font-mono text-brand-dark focus:ring-1 focus:ring-brand-primary"
          />
        </div>

        <div class="pt-3 border-t border-brand-border flex items-center justify-end gap-2">
          <button
            type="button"
            @click="showEditAllocModal = false"
            class="px-3 py-1.5 rounded border border-brand-border bg-white text-brand-dark hover:bg-brand-cream cursor-pointer"
          >
            Batal
          </button>
          <button
            type="submit"
            :disabled="isSavingEditAlloc"
            class="px-4 py-1.5 rounded bg-brand-primary text-white font-semibold hover:bg-brand-primaryDark transition-colors disabled:opacity-50 cursor-pointer"
          >
            {{ isSavingEditAlloc ? 'Menyimpan...' : 'Simpan Perubahan' }}
          </button>
        </div>
      </form>
    </BaseModal>

  </AdminLayout>
</template>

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
  ShieldCheck,
  UserCheck,
  UserX,
  Users,
  Search,
  Building2,
  Clock,
  CalendarDays,
  CheckCircle2,
  AlertCircle,
  RefreshCw,
  ArrowUpDown,
  BookOpen,
  Layers,
  GraduationCap,
  AlertTriangle
} from 'lucide-vue-next'

const route = useRoute()
const router = useRouter()
const toastStore = useToastStore()
const confirmStore = useConfirmStore()

// State Data Utama
const isLoading = ref(false)
const events = ref([])
const selectedEventId = ref('')
const scheduleRooms = ref([])
const rooms = ref([])
const sessions = ref([])
const teachers = ref([])
const classes = ref([])

// State Filter & Pagination Pengawas Ruangan
const proctorSearch = ref('')
const proctorDateFilter = ref('all')
const proctorRoomFilter = ref('all')
const proctorSessionFilter = ref('all')
const proctorStatusFilter = ref('all') // 'all' | 'assigned' | 'unassigned'
const proctorCurrentPage = ref(1)
const proctorPageSize = ref(15)
const proctorSortColumn = ref('schedule_date')
const proctorSortDirection = ref('asc')
const selectedSlotIds = ref([]) // IDs slot ruangan-sesi terpilih

// State Modal Penugasan Pengawas
const showAssignProctorModal = ref(false)
const isSavingProctor = ref(false)
const targetSlot = ref(null) // null jika batch
const selectedTeacherId = ref('')

// Format Tanggal Indonesia
const formatIndoDate = (dateStr) => {
  if (!dateStr) return '-'
  const d = new Date(dateStr)
  if (isNaN(d.getTime())) return dateStr
  return d.toLocaleDateString('id-ID', {
    weekday: 'long',
    day: 'numeric',
    month: 'short',
    year: 'numeric'
  })
}

const formatShortDate = (dateStr) => {
  if (!dateStr) return '-'
  const d = new Date(dateStr)
  if (isNaN(d.getTime())) return dateStr
  return d.toLocaleDateString('id-ID', {
    day: 'numeric',
    month: 'short',
    year: 'numeric'
  })
}

// Event ujian dengan status 'ready', 'active', atau 'ongoing' dari Pusat Ujian
const readyEvents = computed(() => {
  return events.value.filter(e => e.status === 'ready' || e.status === 'active' || e.status === 'ongoing')
})

// Inisialisasi Data
const fetchEvents = async () => {
  try {
    const res = await examCenterApi.getEvents()
    events.value = res.data?.data || []

    const validList = readyEvents.value
    if (route.query.event_id && validList.some(e => e.id === route.query.event_id)) {
      selectedEventId.value = route.query.event_id
    } else if (validList.length > 0) {
      selectedEventId.value = validList[0].id
    } else {
      selectedEventId.value = ''
    }
  } catch (err) {
    console.error('Gagal mengambil daftar event:', err)
    toastStore.error('Gagal Memuat Event', 'Tidak dapat mengambil daftar kegiatan ujian.')
  }
}

const fetchScheduleRoomsData = async () => {
  if (!selectedEventId.value) {
    scheduleRooms.value = []
    return
  }
  isLoading.value = true
  selectedSlotIds.value = []
  try {
    const [srRes, roomsRes, sessionsRes, teachersRes, classesRes] = await Promise.all([
      examCenterApi.getEventScheduleRooms(selectedEventId.value),
      examCenterApi.getRooms(),
      examCenterApi.getSessions(),
      academicApi.getTeachers(),
      academicApi.getClasses()
    ])

    scheduleRooms.value = srRes.data?.data || []
    rooms.value = roomsRes.data?.data || []
    sessions.value = sessionsRes.data?.data || []
    teachers.value = teachersRes.data?.data || []
    classes.value = classesRes.data?.data || []
  } catch (err) {
    console.error('Gagal memuat data penugasan pengawas:', err)
    toastStore.error('Gagal Memuat Data', 'Terjadi kesalahan saat memuat data penugasan pengawas ruangan.')
  } finally {
    isLoading.value = false
  }
}

onMounted(async () => {
  await fetchEvents()
  if (selectedEventId.value) {
    await fetchScheduleRoomsData()
  }
})

// Watcher pergantian event
watch(selectedEventId, async (newVal) => {
  if (newVal) {
    proctorCurrentPage.value = 1
    proctorDateFilter.value = 'all'
    await fetchScheduleRoomsData()
  }
})

// Reset halaman saat filter berubah
watch([
  proctorSearch,
  proctorDateFilter,
  proctorRoomFilter,
  proctorSessionFilter,
  proctorStatusFilter,
  proctorPageSize
], () => {
  proctorCurrentPage.value = 1
})

// ============================================================================
// AGREGASI DATA MENJADI SLOT RUANGAN-SESI (1 RUANG x 1 SESI PADA 1 TANGGAL)
// ============================================================================
const groupedProctorSlots = computed(() => {
  const map = new Map()

  for (const sr of scheduleRooms.value) {
    const key = `${sr.schedule_date}_${sr.room_id}_${sr.session_id}`
    if (!map.has(key)) {
      map.set(key, {
        id: key,
        schedule_date: sr.schedule_date,
        room_id: sr.room_id,
        room_name: sr.room_name,
        room_code: sr.room_code,
        session_id: sr.session_id,
        session_name: sr.session_name,
        session_code: sr.session_code,
        start_time: sr.start_time,
        end_time: sr.end_time,
        proctor_teacher_id: sr.proctor_teacher_id || null,
        proctor_name: sr.proctor_name || null,
        proctor_nip: sr.proctor_nip || null,
        total_allocated: sr.total_allocated || 0,
        target_classes_set: new Set(),
        subjects: [],
        schedule_room_ids: []
      })
    }

    const slot = map.get(key)
    slot.schedule_room_ids.push(sr.id)
    slot.subjects.push({
      id: sr.id,
      schedule_id: sr.schedule_id,
      order_index: sr.order_index || 1,
      subject_name: sr.subject_name,
      subject_code: sr.subject_code,
      target_classes: sr.target_classes,
      total_allocated: sr.total_allocated
    })

    if ((sr.total_allocated || 0) > slot.total_allocated) {
      slot.total_allocated = sr.total_allocated
    }

    if (sr.target_classes) {
      sr.target_classes.split(',').forEach(c => {
        const tr = c.trim()
        if (tr) slot.target_classes_set.add(tr)
      })
    }

    if (sr.proctor_teacher_id && !slot.proctor_teacher_id) {
      slot.proctor_teacher_id = sr.proctor_teacher_id
      slot.proctor_name = sr.proctor_name
      slot.proctor_nip = sr.proctor_nip
    }
  }

  return Array.from(map.values()).map(slot => {
    // Urutkan mata pelajaran berdasarkan order_index ASC
    slot.subjects.sort((a, b) => (a.order_index || 1) - (b.order_index || 1))
    return {
      ...slot,
      target_classes: Array.from(slot.target_classes_set).join(', ')
    }
  })
})

// Daftar Tanggal Unik yang Ada pada Jadwal Ujian
const availableDates = computed(() => {
  const set = new Set()
  groupedProctorSlots.value.forEach(slot => {
    if (slot.schedule_date) set.add(slot.schedule_date)
  })
  return Array.from(set).sort()
})

// Statistik Penugasan Pengawas berbasis Ruang-Sesi
const proctorStats = computed(() => {
  const total = groupedProctorSlots.value.length
  const assigned = groupedProctorSlots.value.filter(s => !!s.proctor_teacher_id).length
  const unassigned = total - assigned
  const uniqueTeachers = new Set(
    groupedProctorSlots.value.map(s => s.proctor_teacher_id).filter(Boolean)
  ).size
  return { total, assigned, unassigned, uniqueTeachers }
})

// Data Penugasan Pengawas Terfilter & Terurut
const filteredSlots = computed(() => {
  let list = groupedProctorSlots.value.filter(slot => {
    const q = proctorSearch.value.toLowerCase().trim()
    const matchSearch = !q ||
      slot.room_name?.toLowerCase().includes(q) ||
      slot.room_code?.toLowerCase().includes(q) ||
      slot.session_name?.toLowerCase().includes(q) ||
      slot.target_classes?.toLowerCase().includes(q) ||
      (slot.proctor_name && slot.proctor_name.toLowerCase().includes(q)) ||
      (slot.proctor_nip && slot.proctor_nip.toLowerCase().includes(q)) ||
      slot.subjects.some(sub =>
        sub.subject_name?.toLowerCase().includes(q) ||
        sub.subject_code?.toLowerCase().includes(q)
      )

    const matchDate = proctorDateFilter.value === 'all' || slot.schedule_date === proctorDateFilter.value
    const matchRoom = proctorRoomFilter.value === 'all' || slot.room_id === proctorRoomFilter.value
    const matchSession = proctorSessionFilter.value === 'all' || slot.session_id === proctorSessionFilter.value

    let matchStatus = true
    if (proctorStatusFilter.value === 'assigned') {
      matchStatus = !!slot.proctor_teacher_id
    } else if (proctorStatusFilter.value === 'unassigned') {
      matchStatus = !slot.proctor_teacher_id
    }

    return matchSearch && matchDate && matchRoom && matchSession && matchStatus
  })

  list.sort((a, b) => {
    let valA = a[proctorSortColumn.value]
    let valB = b[proctorSortColumn.value]

    if (valA === null || valA === undefined) valA = ''
    if (valB === null || valB === undefined) valB = ''

    if (typeof valA === 'string') valA = valA.toLowerCase()
    if (typeof valB === 'string') valB = valB.toLowerCase()

    if (valA < valB) return proctorSortDirection.value === 'asc' ? -1 : 1
    if (valA > valB) return proctorSortDirection.value === 'asc' ? 1 : -1
    return 0
  })

  return list
})

const paginatedSlots = computed(() => {
  const start = (proctorCurrentPage.value - 1) * proctorPageSize.value
  return filteredSlots.value.slice(start, start + proctorPageSize.value)
})

const totalProctorPages = computed(() => {
  return Math.ceil(filteredSlots.value.length / proctorPageSize.value) || 1
})

// Sort Pengawas
const handleProctorSort = (column) => {
  if (proctorSortColumn.value === column) {
    proctorSortDirection.value = proctorSortDirection.value === 'asc' ? 'desc' : 'asc'
  } else {
    proctorSortColumn.value = column
    proctorSortDirection.value = 'asc'
  }
}

// Checkbox selection Pengawas
const toggleSelectAllSlots = () => {
  if (selectedSlotIds.value.length === filteredSlots.value.length) {
    selectedSlotIds.value = []
  } else {
    selectedSlotIds.value = filteredSlots.value.map(s => s.id)
  }
}

const toggleSelectSlot = (id) => {
  const idx = selectedSlotIds.value.indexOf(id)
  if (idx > -1) {
    selectedSlotIds.value.splice(idx, 1)
  } else {
    selectedSlotIds.value.push(id)
  }
}

// Deteksi Tabrakan Jadwal Pengawas (Clash Detection)
// Mendata guru yang sudah bertugas di ruangan LAIN pada tanggal dan sesi yang sama
const conflictingTeachersMap = computed(() => {
  if (!targetSlot.value) return {}
  const date = targetSlot.value.schedule_date
  const sessionId = targetSlot.value.session_id
  const currentRoomId = targetSlot.value.room_id

  const map = {}
  groupedProctorSlots.value.forEach(slot => {
    if (
      slot.schedule_date === date &&
      slot.session_id === sessionId &&
      slot.room_id !== currentRoomId &&
      slot.proctor_teacher_id
    ) {
      map[slot.proctor_teacher_id] = slot.room_name || 'Ruang Lain'
    }
  })
  return map
})

// Modal Handlers: Assign Pengawas
const openAssignSingleProctorModal = (slot) => {
  targetSlot.value = slot
  selectedTeacherId.value = slot.proctor_teacher_id || ''
  showAssignProctorModal.value = true
}

const openBatchAssignProctorModal = () => {
  if (selectedSlotIds.value.length === 0) {
    toastStore.warning('Pilih Ruangan', 'Pilih minimal satu ruangan untuk ditugaskan pengawas.')
    return
  }
  targetSlot.value = null
  selectedTeacherId.value = ''
  showAssignProctorModal.value = true
}

const handleSaveProctorAssignment = async () => {
  isSavingProctor.value = true
  try {
    const teacherVal = selectedTeacherId.value || null
    if (targetSlot.value) {
      await examCenterApi.batchAssignProctors(targetSlot.value.schedule_room_ids, teacherVal)
      toastStore.success(
        'Pengawas Disimpan',
        `Guru pengawas berhasil ditugaskan ke ${targetSlot.value.room_name} (${targetSlot.value.session_name}).`
      )
    } else {
      const allRoomIds = []
      for (const slotId of selectedSlotIds.value) {
        const found = groupedProctorSlots.value.find(s => s.id === slotId)
        if (found) {
          allRoomIds.push(...found.schedule_room_ids)
        }
      }
      await examCenterApi.batchAssignProctors(allRoomIds, teacherVal)
      toastStore.success(
        'Pengawas Disimpan',
        `${selectedSlotIds.value.length} ruangan-sesi berhasil ditugaskan pengawas.`
      )
      selectedSlotIds.value = []
    }

    showAssignProctorModal.value = false
    await fetchScheduleRoomsData()
  } catch (err) {
    console.error('Gagal menyimpan pengawas:', err)
    toastStore.error(
      'Gagal Menyimpan',
      err.response?.data?.message || 'Terjadi kesalahan sistem saat menyimpan pengawas.'
    )
  } finally {
    isSavingProctor.value = false
  }
}

// Lepas Pengawas Ruang-Sesi
const handleClearProctor = async (slot) => {
  const confirmed = await confirmStore.ask({
    title: 'Lepas Penugasan Pengawas',
    message: `Apakah Anda yakin ingin melepas pengawas "${slot.proctor_name}" dari ${slot.room_name} (${slot.session_name}) pada ${formatIndoDate(slot.schedule_date)}?`,
    confirmText: 'Lepas Pengawas',
    confirmVariant: 'warning'
  })

  if (!confirmed) return

  try {
    await examCenterApi.batchAssignProctors(slot.schedule_room_ids, null)
    toastStore.success('Pengawas Dilepas', 'Penugasan pengawas berhasil dikosongkan.')
    await fetchScheduleRoomsData()
  } catch (err) {
    console.error('Gagal melepas pengawas:', err)
    toastStore.error(
      'Gagal Melepas',
      err.response?.data?.message || 'Terjadi kesalahan sistem saat melepas pengawas.'
    )
  }
}
</script>

<template>
  <AdminLayout>
    <div class="space-y-4">

      <!-- Header & Pemilihan Event Ujian Induk -->
      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pb-2 border-b border-brand-border">
        <div>
          <h2 class="text-xl font-bold text-brand-dark">Plotting Pengawas Ruangan</h2>
          <p class="text-xs text-brand-muted mt-0.5">
            Penugasan guru pengawas per ruangan dan sesi ujian CBT.
          </p>
        </div>

        <!-- Selector Event Ujian Induk (Hanya Event Ready) -->
        <div class="flex items-center gap-2">
          <span class="text-xs font-semibold text-brand-muted shrink-0">Kegiatan Ujian:</span>
          <select
            v-model="selectedEventId"
            class="px-3 py-1.5 rounded-md border border-brand-border bg-white text-xs font-semibold text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none max-w-[280px] truncate shadow-2xs"
          >
            <option v-if="readyEvents.length === 0" value="" disabled>Belum ada event berstatus Ready</option>
            <option v-for="ev in readyEvents" :key="ev.id" :value="ev.id">
              {{ ev.title }} ({{ ev.academic_year_name || '' }})
            </option>
          </select>
        </div>
      </div>

      <!-- Jika Belum Ada Event Ujian Ready -->
      <div
        v-if="readyEvents.length === 0"
        class="p-8 text-center bg-brand-surface rounded-lg border border-dashed border-brand-border"
      >
        <div class="max-w-md mx-auto space-y-2.5">
          <p class="font-bold text-sm text-brand-dark">Tidak Ada Kegiatan Ujian Aktif / Siap</p>
          <p class="text-xs text-brand-muted leading-relaxed">
            Plotting pengawas ruangan dapat dilakukan untuk kegiatan ujian yang berstatus <strong>Ready (Siap)</strong> atau <strong>Berlangsung (Ongoing)</strong> di Pusat Ujian.
          </p>
          <div>
            <router-link
              to="/admin/exam-center"
              class="inline-flex items-center gap-1.5 px-3.5 py-1.5 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark transition-colors shadow-xs"
            >
              Buka Pusat Ujian & Set Status Ready
            </router-link>
          </div>
        </div>
      </div>

      <div v-else class="space-y-4">

        <!-- Kontainer Utama DataTable Penugasan Pengawas -->
        <div class="bg-brand-surface rounded-lg border border-brand-border overflow-hidden shadow-xs">

          <!-- Toolbar Kontrol Pengawas Lengkap -->
          <div class="p-3.5 border-b border-brand-border flex flex-col md:flex-row md:items-center justify-between gap-3 bg-brand-cream/30 text-xs">
            <div class="flex flex-wrap items-center gap-2">
              <!-- Filter Tanggal Dropdown (Alternatif jika pill overflow) -->
              <div class="flex items-center gap-1.5 text-brand-muted">
                <span>Tanggal:</span>
                <select
                  v-model="proctorDateFilter"
                  class="px-2.5 py-1 rounded border border-brand-border bg-white text-xs font-semibold text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none max-w-[170px] truncate"
                >
                  <option value="all">Semua Tanggal</option>
                  <option v-for="dStr in availableDates" :key="dStr" :value="dStr">
                    {{ formatIndoDate(dStr) }}
                  </option>
                </select>
              </div>

              <!-- Filter Ruang Lab -->
              <div class="flex items-center gap-1.5 text-brand-muted">
                <span>Ruang:</span>
                <select
                  v-model="proctorRoomFilter"
                  class="px-2 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none max-w-[120px] truncate"
                >
                  <option value="all">Semua Ruang</option>
                  <option v-for="r in rooms" :key="r.id" :value="r.id">{{ r.name }}</option>
                </select>
              </div>

              <!-- Filter Sesi -->
              <div class="flex items-center gap-1.5 text-brand-muted">
                <span>Sesi:</span>
                <select
                  v-model="proctorSessionFilter"
                  class="px-2 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none max-w-[110px] truncate"
                >
                  <option value="all">Semua Sesi</option>
                  <option v-for="s in sessions" :key="s.id" :value="s.id">{{ s.name }}</option>
                </select>
              </div>

              <!-- Filter Status Pengawas -->
              <div class="flex items-center gap-1.5 text-brand-muted">
                <span>Status:</span>
                <select
                  v-model="proctorStatusFilter"
                  class="px-2 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none max-w-[130px] truncate"
                >
                  <option value="all">Semua Status</option>
                  <option value="assigned">Ada Pengawas</option>
                  <option value="unassigned">Kosong (Belum)</option>
                </select>
              </div>

              <!-- Baris per halaman -->
              <div class="flex items-center gap-1.5 text-brand-muted ml-auto sm:ml-0">
                <span>Baris:</span>
                <select
                  v-model.number="proctorPageSize"
                  class="px-2 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
                >
                  <option :value="10">10</option>
                  <option :value="15">15</option>
                  <option :value="25">25</option>
                  <option :value="50">50</option>
                </select>
              </div>
            </div>

            <div class="flex items-center gap-2">
              <!-- Tombol Batch Assign jika ada yang dicentang -->
              <button
                v-if="selectedSlotIds.length > 0"
                @click="openBatchAssignProctorModal"
                class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark transition-colors shadow-xs cursor-pointer shrink-0"
              >
                <UserCheck class="w-3.5 h-3.5" />
                <span>Tugaskan Pengawas ({{ selectedSlotIds.length }})</span>
              </button>

              <!-- Pencarian Cepat -->
              <div class="relative w-full md:w-52">
                <span class="absolute inset-y-0 left-0 flex items-center pl-2.5 text-brand-muted pointer-events-none">
                  <Search class="w-3.5 h-3.5" />
                </span>
                <input
                  type="text"
                  v-model="proctorSearch"
                  placeholder="Cari ruang, sesi, pengawas..."
                  class="w-full pl-8 pr-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none placeholder:text-brand-muted/70"
                />
              </div>
            </div>
          </div>

          <!-- Tabel Penugasan Pengawas Terkelompok per Ruang-Sesi -->
          <div class="overflow-x-auto w-full">
            <table class="min-w-[860px] w-full text-left text-xs border-collapse">
              <thead class="bg-brand-cream/70 border-b border-brand-border text-brand-muted text-[11px] font-bold whitespace-nowrap">
                <tr>
                  <th class="p-3 w-10 text-center">
                    <input
                      type="checkbox"
                      :checked="selectedSlotIds.length > 0 && selectedSlotIds.length === filteredSlots.length"
                      @change="toggleSelectAllSlots"
                      class="rounded border-brand-border text-brand-primary focus:ring-brand-primary cursor-pointer"
                    />
                  </th>
                  <th class="p-3 w-10 text-center">No</th>
                  <th @click="handleProctorSort('schedule_date')" class="p-3 cursor-pointer select-none hover:text-brand-dark transition-colors">
                    <div class="flex items-center gap-1">
                      <span>Tanggal & Sesi Ujian</span>
                      <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                    </div>
                  </th>
                  <th @click="handleProctorSort('room_name')" class="p-3 cursor-pointer select-none hover:text-brand-dark transition-colors">
                    <div class="flex items-center gap-1">
                      <span>Ruangan Lab</span>
                      <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                    </div>
                  </th>
                  <th class="p-3">Mata Pelajaran di Sesi Ini</th>
                  <th class="p-3 text-center">Peserta</th>
                  <th class="p-3">Guru Pengawas Ruangan</th>
                  <th class="p-3 text-right">Aksi</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-brand-border">
                <tr v-if="isLoading">
                  <td colspan="8" class="p-8 text-center text-brand-muted">
                    Memuat data penugasan pengawas...
                  </td>
                </tr>
                <tr v-else-if="filteredSlots.length === 0">
                  <td colspan="8" class="p-8 text-center text-brand-muted text-xs">
                    <span v-if="groupedProctorSlots.length === 0">
                      Belum ada ruangan yang terisi siswa pada event ini. Pastikan Jadwal Ujian dan Plotting Siswa telah dibuat terlebih dahulu.
                    </span>
                    <span v-else>
                      Tidak ada ruangan yang cocok dengan kriteria filter atau pencarian.
                    </span>
                  </td>
                </tr>
                <tr
                  v-for="(slot, idx) in paginatedSlots"
                  :key="slot.id"
                  class="hover:bg-brand-cream/30 transition-colors whitespace-nowrap"
                  :class="selectedSlotIds.includes(slot.id) ? 'bg-brand-cream/50' : ''"
                >
                  <!-- Checkbox -->
                  <td class="p-3 text-center">
                    <input
                      type="checkbox"
                      :checked="selectedSlotIds.includes(slot.id)"
                      @change="toggleSelectSlot(slot.id)"
                      class="rounded border-brand-border text-brand-primary focus:ring-brand-primary cursor-pointer"
                    />
                  </td>

                  <!-- No -->
                  <td class="p-3 text-center font-mono text-brand-muted">
                    {{ ((proctorCurrentPage - 1) * proctorPageSize) + idx + 1 }}
                  </td>

                  <!-- Tanggal & Sesi -->
                  <td class="p-3">
                    <div class="font-bold text-brand-dark flex items-center gap-1.5">
                      <CalendarDays class="w-3.5 h-3.5 text-brand-primary shrink-0" />
                      <span>{{ formatIndoDate(slot.schedule_date) }}</span>
                    </div>
                    <div class="text-[11px] text-brand-muted font-medium mt-0.5 flex items-center gap-1">
                      <Clock class="w-3 h-3 text-brand-muted shrink-0" />
                      <span>{{ slot.session_name }} ({{ slot.start_time }} - {{ slot.end_time }})</span>
                    </div>
                  </td>

                  <!-- Ruang Laboratorium -->
                  <td class="p-3">
                    <div class="font-bold text-brand-dark">{{ slot.room_name }}</div>
                    <span class="font-mono text-[10px] text-brand-muted">Kode: {{ slot.room_code }}</span>
                  </td>

                  <!-- Mata Pelajaran di Sesi Ini (Badges Jam Ke-X) -->
                  <td class="p-3">
                    <div class="flex flex-wrap items-center gap-1 max-w-[320px]">
                      <span
                        v-for="sub in slot.subjects"
                        :key="sub.id"
                        class="inline-flex items-center gap-1 px-1.5 py-0.5 rounded text-[11px] font-semibold bg-brand-cream text-brand-dark border border-brand-border"
                        :title="sub.subject_code ? `${sub.subject_code} - ${sub.subject_name}` : sub.subject_name"
                      >
                        <span class="font-mono text-[10px] text-brand-primary font-bold">
                          Jam {{ sub.order_index }}:
                        </span>
                        <span class="truncate max-w-[120px]">{{ sub.subject_name }}</span>
                      </span>
                    </div>
                  </td>

                  <!-- Siswa Terplot -->
                  <td class="p-3 text-center">
                    <span class="px-2 py-0.5 rounded font-mono text-[11px] font-bold bg-brand-sand text-brand-dark border border-brand-border">
                      {{ slot.total_allocated || 0 }} Siswa
                    </span>
                  </td>

                  <!-- Guru Pengawas -->
                  <td class="p-3">
                    <div v-if="slot.proctor_teacher_id" class="flex items-center gap-2">
                      <div>
                        <div class="font-bold text-brand-dark text-xs">{{ slot.proctor_name }}</div>
                        <div class="text-[10px] text-brand-muted font-mono">NIP: {{ slot.proctor_nip || '-' }}</div>
                      </div>
                    </div>
                    <div v-else class="inline-flex items-center gap-1.5 px-2 py-0.5 rounded bg-amber-50 text-amber-800 text-[11px] font-semibold border border-amber-200">
                      <AlertCircle class="w-3 h-3 text-amber-600" />
                      <span>Belum Ditugaskan</span>
                    </div>
                  </td>

                  <!-- Aksi -->
                  <td class="p-3 text-right">
                    <div class="inline-flex items-center justify-end gap-1">
                      <button
                        type="button"
                        @click="openAssignSingleProctorModal(slot)"
                        class="px-2.5 py-1 rounded bg-brand-primary text-white text-[11px] font-semibold hover:bg-brand-primaryDark transition-colors cursor-pointer flex items-center gap-1 shadow-2xs"
                        :title="slot.proctor_teacher_id ? 'Ganti Guru Pengawas' : 'Tugaskan Guru Pengawas'"
                      >
                        <UserCheck class="w-3 h-3" />
                        <span>{{ slot.proctor_teacher_id ? 'Ganti' : 'Tugaskan' }}</span>
                      </button>
                      <button
                        v-if="slot.proctor_teacher_id"
                        type="button"
                        @click="handleClearProctor(slot)"
                        class="p-1 rounded text-red-600 hover:bg-red-50 hover:text-red-700 transition-colors cursor-pointer"
                        title="Lepas Penugasan Pengawas"
                      >
                        <UserX class="w-3.5 h-3.5" />
                      </button>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <!-- Pagination Footer Pengawas -->
          <div class="p-3.5 border-t border-brand-border bg-brand-cream/30 flex flex-col sm:flex-row items-center justify-between gap-2 text-xs">
            <p class="text-brand-muted">
              {{ filteredSlots.length === 0
                ? 'Menampilkan 0 ruang-sesi'
                : `Menampilkan ${((proctorCurrentPage - 1) * proctorPageSize) + 1} sampai ${Math.min(proctorCurrentPage * proctorPageSize, filteredSlots.length)} dari ${filteredSlots.length} ruang-sesi`
              }}
              <span v-if="selectedSlotIds.length > 0" class="font-bold text-brand-dark ml-1">
                ({{ selectedSlotIds.length }} ruang-sesi dipilih)
              </span>
            </p>

            <div v-if="totalProctorPages > 1" class="flex items-center gap-1">
              <button
                type="button"
                @click="proctorCurrentPage--"
                :disabled="proctorCurrentPage <= 1"
                class="px-2.5 py-1 rounded border border-brand-border bg-white text-xs disabled:opacity-50 cursor-pointer"
              >
                Sebelumnya
              </button>
              <button
                v-for="p in totalProctorPages"
                :key="p"
                type="button"
                @click="proctorCurrentPage = p"
                :class="[
                  'px-2.5 py-1 rounded text-xs font-semibold cursor-pointer',
                  proctorCurrentPage === p ? 'bg-brand-primary text-white font-bold' : 'border border-brand-border bg-white text-brand-dark hover:bg-brand-cream'
                ]"
              >
                {{ p }}
              </button>
              <button
                type="button"
                @click="proctorCurrentPage++"
                :disabled="proctorCurrentPage >= totalProctorPages"
                class="px-2.5 py-1 rounded border border-brand-border bg-white text-xs disabled:opacity-50 cursor-pointer"
              >
                Selanjutnya
              </button>
            </div>
          </div>

        </div>

      </div>

    </div>

    <!-- MODAL: PENUGASAN GURU PENGAWAS RUANG-SESI -->
    <BaseModal
      :isOpen="showAssignProctorModal"
      :title="targetSlot ? 'Tugaskan Guru Pengawas Ruangan' : `Tugaskan Pengawas Massal (${selectedSlotIds.length} Ruang-Sesi)`"
      :subtitle="targetSlot ? `${targetSlot.room_name} &bull; ${targetSlot.session_name} &bull; ${formatIndoDate(targetSlot.schedule_date)}` : 'Pilih satu guru pengawas untuk ditugaskan ke seluruh ruang-sesi terpilih'"
      maxWidth="max-w-md"
      @close="showAssignProctorModal = false"
    >
      <form id="proctorForm" @submit.prevent="handleSaveProctorAssignment" class="space-y-4 text-xs">
        <!-- Informasi Ruang & Sesi -->
        <div v-if="targetSlot" class="p-3 rounded-md bg-brand-cream/50 border border-brand-border space-y-1.5">
          <div class="flex items-center justify-between text-brand-dark font-bold">
            <span class="flex items-center gap-1.5">
              <Building2 class="w-4 h-4 text-brand-primary" />
              {{ targetSlot.room_name }} ({{ targetSlot.room_code }})
            </span>
            <span class="text-brand-primary font-semibold">{{ formatIndoDate(targetSlot.schedule_date) }}</span>
          </div>
          <div class="text-[11px] text-brand-muted flex items-center gap-1">
            <Clock class="w-3 h-3 text-brand-muted" />
            {{ targetSlot.session_name }} ({{ targetSlot.start_time }} - {{ targetSlot.end_time }}) &bull; {{ targetSlot.total_allocated || 0 }} Siswa
          </div>

          <!-- Rincian Mapel di Sesi Ini -->
          <div class="pt-2 border-t border-brand-border/60">
            <div class="text-[11px] font-bold text-brand-dark mb-1">
              Mata Pelajaran di Sesi Ini ({{ targetSlot.subjects.length }} Mapel):
            </div>
            <div class="space-y-1">
              <div
                v-for="sub in targetSlot.subjects"
                :key="sub.id"
                class="flex items-center justify-between text-[11px] bg-white px-2 py-1 rounded border border-brand-border/80"
              >
                <div class="flex items-center gap-1.5">
                  <span class="font-mono text-[10px] font-bold text-brand-primary">Jam {{ sub.order_index }}:</span>
                  <span class="font-medium text-brand-dark">{{ sub.subject_name }}</span>
                </div>
                <span class="text-[10px] font-mono text-brand-muted">{{ sub.subject_code }}</span>
              </div>
            </div>
            <p class="text-[10px] text-brand-muted mt-1">
              * Guru yang dipilih otomatis mengawasi seluruh mata pelajaran di ruangan dan sesi ini.
            </p>
          </div>
        </div>

        <!-- Pemilihan Guru Pengawas -->
        <div>
          <label class="block font-semibold text-brand-dark mb-1">
            Pilih Guru Pengawas <span class="text-red-500">*</span>
          </label>
          <select
            v-model="selectedTeacherId"
            class="w-full px-3 py-2 rounded-md border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
          >
            <option value="">-- Kosongkan / Lepas Penugasan Pengawas --</option>
            <option
              v-for="t in teachers"
              :key="t.id"
              :value="t.id"
            >
              {{ t.full_name }} {{ conflictingTeachersMap[t.id] ? `⚠️ (Sedang Bertugas di ${conflictingTeachersMap[t.id]})` : (t.nip ? `(NIP: ${t.nip})` : '') }}
            </option>
          </select>

          <!-- Peringatan Deteksi Bentrok Jadwal -->
          <div
            v-if="selectedTeacherId && conflictingTeachersMap[selectedTeacherId]"
            class="mt-2 p-2.5 rounded-md bg-amber-50 border border-amber-200 text-amber-800 text-[11px] flex items-start gap-2"
          >
            <AlertTriangle class="w-4 h-4 text-amber-600 shrink-0 mt-0.5" />
            <div>
              <p class="font-bold">Peringatan Bentrok Pengawas!</p>
              <p class="mt-0.5">
                Guru ini sudah ditugaskan mengawas di <strong>{{ conflictingTeachersMap[selectedTeacherId] }}</strong> pada tanggal dan sesi waktu yang sama.
              </p>
            </div>
          </div>

          <p class="text-[11px] text-brand-muted mt-1.5">
            Guru yang ditugaskan akan otomatis tercantum pada Berita Acara Pelaksanaan (BAP) ujian, daftar hadir siswa, dan memiliki akses pengawasan di Proctor Console.
          </p>
        </div>
      </form>

      <template #footer>
        <button
          type="button"
          @click="showAssignProctorModal = false"
          class="px-3.5 py-1.5 rounded border border-brand-border bg-white text-brand-dark hover:bg-brand-cream cursor-pointer"
        >
          Batal
        </button>
        <button
          type="submit"
          form="proctorForm"
          :disabled="isSavingProctor"
          class="px-4 py-1.5 rounded bg-brand-primary text-white font-semibold hover:bg-brand-primaryDark transition-colors disabled:opacity-50 cursor-pointer"
        >
          {{ isSavingProctor ? 'Menyimpan...' : 'Simpan Penugasan' }}
        </button>
      </template>
    </BaseModal>

  </AdminLayout>
</template>

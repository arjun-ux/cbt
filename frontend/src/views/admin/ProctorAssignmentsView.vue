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
const scheduleRooms = ref([])
const rooms = ref([])
const sessions = ref([])
const teachers = ref([])
const classes = ref([])

// State Filter & Pagination Pengawas Ruangan
const proctorSearch = ref('')
const proctorRoomFilter = ref('all')
const proctorSessionFilter = ref('all')
const proctorClassFilter = ref('all')
const proctorStatusFilter = ref('all') // 'all' | 'assigned' | 'unassigned'
const proctorCurrentPage = ref(1)
const proctorPageSize = ref(15)
const proctorSortColumn = ref('schedule_date')
const proctorSortDirection = ref('asc')
const selectedProctorRoomIds = ref([])

// State Modal Penugasan Pengawas
const showAssignProctorModal = ref(false)
const isSavingProctor = ref(false)
const targetScheduleRoom = ref(null) // null jika batch
const selectedTeacherId = ref('')

// Inisialisasi Data
const fetchEvents = async () => {
  try {
    const res = await examCenterApi.getEvents()
    events.value = res.data?.data || []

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

const fetchScheduleRoomsData = async () => {
  if (!selectedEventId.value) return
  isLoading.value = true
  selectedProctorRoomIds.value = []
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
    await fetchScheduleRoomsData()
  }
})

// Reset halaman saat filter berubah
watch([proctorSearch, proctorRoomFilter, proctorSessionFilter, proctorClassFilter, proctorStatusFilter, proctorPageSize], () => {
  proctorCurrentPage.value = 1
})

// Opsi Filter Kelas untuk Pengawas
const proctorClassOptions = computed(() => {
  const set = new Set()
  scheduleRooms.value.forEach(sr => {
    if (sr.target_classes) {
      sr.target_classes.split(',').forEach(c => {
        const trimmed = c.trim()
        if (trimmed) set.add(trimmed)
      })
    }
  })
  return Array.from(set).sort()
})

// Statistik Penugasan Pengawas
const proctorStats = computed(() => {
  const total = scheduleRooms.value.length
  const assigned = scheduleRooms.value.filter(sr => !!sr.proctor_teacher_id).length
  const unassigned = total - assigned
  const uniqueTeachers = new Set(scheduleRooms.value.map(sr => sr.proctor_teacher_id).filter(Boolean)).size
  return { total, assigned, unassigned, uniqueTeachers }
})

// Data Penugasan Pengawas Terfilter & Terurut
const filteredScheduleRooms = computed(() => {
  let list = scheduleRooms.value.filter(sr => {
    const q = proctorSearch.value.toLowerCase().trim()
    const matchSearch = !q ||
      sr.subject_name?.toLowerCase().includes(q) ||
      sr.subject_code?.toLowerCase().includes(q) ||
      sr.target_classes?.toLowerCase().includes(q) ||
      sr.room_name?.toLowerCase().includes(q) ||
      sr.room_code?.toLowerCase().includes(q) ||
      sr.session_name?.toLowerCase().includes(q) ||
      (sr.proctor_name && sr.proctor_name.toLowerCase().includes(q)) ||
      (sr.proctor_nip && sr.proctor_nip.toLowerCase().includes(q))

    const matchRoom = proctorRoomFilter.value === 'all' || sr.room_id === proctorRoomFilter.value
    const matchSession = proctorSessionFilter.value === 'all' || sr.session_id === proctorSessionFilter.value
    const matchClass = proctorClassFilter.value === 'all' || (sr.target_classes && sr.target_classes.includes(proctorClassFilter.value))

    let matchStatus = true
    if (proctorStatusFilter.value === 'assigned') {
      matchStatus = !!sr.proctor_teacher_id
    } else if (proctorStatusFilter.value === 'unassigned') {
      matchStatus = !sr.proctor_teacher_id
    }

    return matchSearch && matchRoom && matchSession && matchClass && matchStatus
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

const paginatedScheduleRooms = computed(() => {
  const start = (proctorCurrentPage.value - 1) * proctorPageSize.value
  return filteredScheduleRooms.value.slice(start, start + proctorPageSize.value)
})

const totalProctorPages = computed(() => {
  return Math.ceil(filteredScheduleRooms.value.length / proctorPageSize.value) || 1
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
const toggleSelectAllProctorRooms = () => {
  if (selectedProctorRoomIds.value.length === filteredScheduleRooms.value.length) {
    selectedProctorRoomIds.value = []
  } else {
    selectedProctorRoomIds.value = filteredScheduleRooms.value.map(sr => sr.id)
  }
}

const toggleSelectProctorRoom = (id) => {
  const idx = selectedProctorRoomIds.value.indexOf(id)
  if (idx > -1) {
    selectedProctorRoomIds.value.splice(idx, 1)
  } else {
    selectedProctorRoomIds.value.push(id)
  }
}

// Modal Handlers: Assign Pengawas
const openAssignSingleProctorModal = (sr) => {
  targetScheduleRoom.value = sr
  selectedTeacherId.value = sr.proctor_teacher_id || ''
  showAssignProctorModal.value = true
}

const openBatchAssignProctorModal = () => {
  if (selectedProctorRoomIds.value.length === 0) {
    toastStore.warning('Pilih Ruangan', 'Pilih minimal satu ruangan untuk ditugaskan pengawas.')
    return
  }
  targetScheduleRoom.value = null
  selectedTeacherId.value = ''
  showAssignProctorModal.value = true
}

const handleSaveProctorAssignment = async () => {
  isSavingProctor.value = true
  try {
    if (targetScheduleRoom.value) {
      await examCenterApi.updateScheduleRoomProctor(
        targetScheduleRoom.value.id,
        selectedTeacherId.value || null
      )
      toastStore.success('Pengawas Disimpan', 'Penugasan guru pengawas berhasil diperbarui.')
    } else {
      await examCenterApi.batchAssignProctors(
        selectedProctorRoomIds.value,
        selectedTeacherId.value || null
      )
      toastStore.success('Pengawas Disimpan', `${selectedProctorRoomIds.value.length} ruangan berhasil ditugaskan pengawas.`)
      selectedProctorRoomIds.value = []
    }

    showAssignProctorModal.value = false
    await fetchScheduleRoomsData()
  } catch (err) {
    console.error('Gagal menyimpan pengawas:', err)
    toastStore.error('Gagal Menyimpan', err.response?.data?.message || 'Terjadi kesalahan sistem saat menyimpan pengawas.')
  } finally {
    isSavingProctor.value = false
  }
}

// Lepas Pengawas Ruang
const handleClearProctor = async (sr) => {
  const confirmed = await confirmStore.ask({
    title: 'Lepas Penugasan Pengawas',
    message: `Apakah Anda yakin ingin melepas pengawas "${sr.proctor_name}" dari ruang ${sr.room_name} (${sr.session_name})?`,
    confirmText: 'Lepas Pengawas',
    confirmVariant: 'warning'
  })

  if (!confirmed) return

  try {
    await examCenterApi.updateScheduleRoomProctor(sr.id, null)
    toastStore.success('Pengawas Dilepas', 'Penugasan pengawas berhasil dikosongkan.')
    await fetchScheduleRoomsData()
  } catch (err) {
    console.error('Gagal melepas pengawas:', err)
    toastStore.error('Gagal Melepas', err.response?.data?.message || 'Terjadi kesalahan sistem saat melepas pengawas.')
  }
}
</script>

<template>
  <AdminLayout>
    <div class="space-y-5">

      <!-- Header & Pemilihan Event Ujian Induk -->
      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pb-2 border-b border-brand-border">
        <div>
          <h2 class="text-xl font-bold text-brand-dark">Plotting Pengawas Ruangan</h2>
          <p class="text-xs text-brand-muted mt-0.5">
            Penugasan guru pengawas ke kombinasi ruang laboratorium, sesi waktu pelaksanaan, dan jadwal mata pelajaran CBT.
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

      <!-- Ringkasan Statistik Pengawas -->
      <div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Total Ruang Ujian</span>
            <Building2 class="w-4 h-4 text-brand-primary" />
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">{{ proctorStats.total }} Ruang</p>
        </div>

        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Pengawas Terisi</span>
            <UserCheck class="w-4 h-4 text-emerald-600" />
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">{{ proctorStats.assigned }} Ruang</p>
        </div>

        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Belum Ada Pengawas</span>
            <UserX class="w-4 h-4" :class="proctorStats.unassigned > 0 ? 'text-amber-600' : 'text-brand-muted'" />
          </div>
          <p class="text-xl font-bold mt-1" :class="proctorStats.unassigned > 0 ? 'text-amber-700' : 'text-brand-dark'">
            {{ proctorStats.unassigned }} Ruang
          </p>
        </div>

        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Guru Bertugas</span>
            <GraduationCap class="w-4 h-4 text-brand-goldDark" />
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">{{ proctorStats.uniqueTeachers }} Guru</p>
        </div>
      </div>

      <!-- Kontainer Utama DataTable Penugasan Pengawas -->
      <div class="bg-brand-surface rounded-lg border border-brand-border overflow-hidden shadow-xs">

        <!-- Toolbar Kontrol Pengawas -->
        <div class="p-3.5 border-b border-brand-border flex flex-col md:flex-row md:items-center justify-between gap-3 bg-brand-cream/30 text-xs">
          <div class="flex flex-wrap items-center gap-2.5">
            <!-- Pilihan Jumlah Baris -->
            <div class="flex items-center gap-1.5 text-brand-muted">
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

            <!-- Filter Ruang Lab -->
            <div class="flex items-center gap-1.5 text-brand-muted">
              <span>Ruang:</span>
              <select
                v-model="proctorRoomFilter"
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
                v-model="proctorSessionFilter"
                class="px-2.5 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none max-w-[130px] truncate"
              >
                <option value="all">Semua Sesi</option>
                <option v-for="s in sessions" :key="s.id" :value="s.id">{{ s.name }}</option>
              </select>
            </div>

            <!-- Filter Status -->
            <div class="flex items-center gap-1.5 text-brand-muted">
              <span>Status:</span>
              <select
                v-model="proctorStatusFilter"
                class="px-2.5 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none max-w-[140px] truncate"
              >
                <option value="all">Semua Status</option>
                <option value="assigned">Sudah Ditugaskan</option>
                <option value="unassigned">Belum Ada Pengawas</option>
              </select>
            </div>

            <!-- Filter Kelas -->
            <div class="flex items-center gap-1.5 text-brand-muted">
              <span>Kelas:</span>
              <select
                v-model="proctorClassFilter"
                class="px-2.5 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none max-w-[130px] truncate"
              >
                <option value="all">Semua Kelas</option>
                <option v-for="cName in proctorClassOptions" :key="cName" :value="cName">{{ cName }}</option>
              </select>
            </div>
          </div>

          <div class="flex items-center gap-2">
            <!-- Tombol Batch Assign jika ada yang dicentang -->
            <button
              v-if="selectedProctorRoomIds.length > 0"
              @click="openBatchAssignProctorModal"
              class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark transition-colors shadow-xs cursor-pointer shrink-0"
            >
              <UserCheck class="w-3.5 h-3.5" />
              <span>Tugaskan Pengawas ({{ selectedProctorRoomIds.length }})</span>
            </button>

            <!-- Pencarian Cepat -->
            <div class="relative w-full md:w-56">
              <span class="absolute inset-y-0 left-0 flex items-center pl-2.5 text-brand-muted pointer-events-none">
                <Search class="w-3.5 h-3.5" />
              </span>
              <input
                type="text"
                v-model="proctorSearch"
                placeholder="Cari ruang, sesi, kelas, pengawas..."
                class="w-full pl-8 pr-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none placeholder:text-brand-muted/70"
              />
            </div>
          </div>
        </div>

        <!-- Tabel Penugasan Pengawas -->
        <div class="overflow-x-auto w-full">
          <table class="min-w-[880px] w-full text-left text-xs border-collapse">
            <thead class="bg-brand-cream/70 border-b border-brand-border text-brand-muted text-[11px] font-bold whitespace-nowrap">
              <tr>
                <th class="p-3 w-10 text-center">
                  <input
                    type="checkbox"
                    :checked="selectedProctorRoomIds.length > 0 && selectedProctorRoomIds.length === filteredScheduleRooms.length"
                    @change="toggleSelectAllProctorRooms"
                    class="rounded border-brand-border text-brand-primary focus:ring-brand-primary"
                  />
                </th>
                <th class="p-3 w-12 text-center">No</th>
                <th @click="handleProctorSort('schedule_date')" class="p-3 cursor-pointer select-none hover:text-brand-dark transition-colors">
                  <div class="flex items-center gap-1">
                    <span>Tanggal & Sesi</span>
                    <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                  </div>
                </th>
                <th @click="handleProctorSort('room_name')" class="p-3 cursor-pointer select-none hover:text-brand-dark transition-colors">
                  <div class="flex items-center gap-1">
                    <span>Ruang Laboratorium</span>
                    <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                  </div>
                </th>
                <th class="p-3">Mata Pelajaran</th>
                <th class="p-3">Rombel Sasaran</th>
                <th class="p-3 text-center">Peserta</th>
                <th class="p-3">Guru Pengawas</th>
                <th class="p-3 text-right">Aksi</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-brand-border">
              <tr v-if="isLoading">
                <td colspan="9" class="p-8 text-center text-brand-muted">
                  Memuat data penugasan pengawas...
                </td>
              </tr>
              <tr v-else-if="filteredScheduleRooms.length === 0">
                <td colspan="9" class="p-8 text-center text-brand-muted text-xs">
                  <span v-if="scheduleRooms.length === 0">
                    Belum ada kombinasi ruang dan sesi ujian. Pastikan Jadwal Ujian dan Plotting Siswa telah dibuat terlebih dahulu.
                  </span>
                  <span v-else>
                    Tidak ada ruangan yang cocok dengan kriteria filter atau pencarian pengawas.
                  </span>
                </td>
              </tr>
              <tr
                v-for="(sr, idx) in paginatedScheduleRooms"
                :key="sr.id"
                class="hover:bg-brand-cream/30 transition-colors whitespace-nowrap"
                :class="selectedProctorRoomIds.includes(sr.id) ? 'bg-brand-cream/50' : ''"
              >
                <!-- Checkbox -->
                <td class="p-3 text-center">
                  <input
                    type="checkbox"
                    :checked="selectedProctorRoomIds.includes(sr.id)"
                    @change="toggleSelectProctorRoom(sr.id)"
                    class="rounded border-brand-border text-brand-primary focus:ring-brand-primary"
                  />
                </td>

                <!-- No -->
                <td class="p-3 text-center font-mono text-brand-muted">
                  {{ ((proctorCurrentPage - 1) * proctorPageSize) + idx + 1 }}
                </td>

                <!-- Tanggal & Sesi -->
                <td class="p-3">
                  <div class="font-bold text-brand-dark flex items-center gap-1.5">
                    <CalendarDays class="w-3.5 h-3.5 text-brand-primary" />
                    <span>{{ sr.schedule_date }}</span>
                  </div>
                  <div class="text-[11px] text-brand-muted font-medium mt-0.5">
                    {{ sr.session_name }} ({{ sr.start_time }} - {{ sr.end_time }})
                  </div>
                </td>

                <!-- Ruang Laboratorium -->
                <td class="p-3">
                  <div class="font-bold text-brand-dark">{{ sr.room_name }}</div>
                  <span class="font-mono text-[10px] text-brand-muted">Kode: {{ sr.room_code }}</span>
                </td>

                <!-- Mata Pelajaran -->
                <td class="p-3">
                  <div class="font-semibold text-brand-dark">{{ sr.subject_name }}</div>
                  <span class="text-[10px] font-mono text-brand-primary bg-brand-cream px-1.5 py-0.2 rounded border border-brand-border">
                    {{ sr.subject_code }}
                  </span>
                </td>

                <!-- Rombel Sasaran -->
                <td class="p-3">
                  <span class="text-xs text-brand-dark font-medium line-clamp-1 max-w-[150px]" :title="sr.target_classes">
                    {{ sr.target_classes || '-' }}
                  </span>
                </td>

                <!-- Siswa Terplot -->
                <td class="p-3 text-center">
                  <span class="px-2 py-0.5 rounded font-mono text-[11px] font-bold bg-brand-sand text-brand-dark border border-brand-border">
                    {{ sr.total_allocated || 0 }} Siswa
                  </span>
                </td>

                <!-- Guru Pengawas -->
                <td class="p-3">
                  <div v-if="sr.proctor_teacher_id" class="flex items-center gap-2">
                    <div class="w-7 h-7 rounded-full bg-emerald-100 text-emerald-800 flex items-center justify-center font-bold text-xs shrink-0">
                      {{ sr.proctor_name?.substring(0, 2).toUpperCase() }}
                    </div>
                    <div>
                      <div class="font-bold text-brand-dark text-xs">{{ sr.proctor_name }}</div>
                      <div class="text-[11px] text-brand-muted font-mono">NIP: {{ sr.proctor_nip || '-' }}</div>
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
                      @click="openAssignSingleProctorModal(sr)"
                      class="px-2.5 py-1 rounded bg-brand-primary text-white text-[11px] font-semibold hover:bg-brand-primaryDark transition-colors cursor-pointer flex items-center gap-1"
                      :title="sr.proctor_teacher_id ? 'Ganti Guru Pengawas' : 'Tugaskan Guru Pengawas'"
                    >
                      <UserCheck class="w-3 h-3" />
                      <span>{{ sr.proctor_teacher_id ? 'Ganti' : 'Tugaskan' }}</span>
                    </button>
                    <button
                      v-if="sr.proctor_teacher_id"
                      type="button"
                      @click="handleClearProctor(sr)"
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
            {{ filteredScheduleRooms.length === 0
              ? 'Menampilkan 0 ruangan'
              : `Menampilkan ${((proctorCurrentPage - 1) * proctorPageSize) + 1} sampai ${Math.min(proctorCurrentPage * proctorPageSize, filteredScheduleRooms.length)} dari ${filteredScheduleRooms.length} ruangan`
            }}
            <span v-if="selectedProctorRoomIds.length > 0" class="font-bold text-brand-dark ml-1">
              ({{ selectedProctorRoomIds.length }} ruangan dipilih)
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

    <!-- MODAL: PENUGASAN GURU PENGAWAS RUANGAN -->
    <BaseModal
      :isOpen="showAssignProctorModal"
      :title="targetScheduleRoom ? 'Tugaskan Guru Pengawas Ruangan' : `Tugaskan Pengawas Massal (${selectedProctorRoomIds.length} Ruangan)`"
      :subtitle="targetScheduleRoom ? `${targetScheduleRoom.room_name} &bull; ${targetScheduleRoom.session_name} &bull; ${targetScheduleRoom.subject_name}` : 'Pilih satu guru pengawas untuk ditugaskan ke seluruh ruangan terpilih'"
      maxWidth="max-w-md"
      @close="showAssignProctorModal = false"
    >
      <form @submit.prevent="handleSaveProctorAssignment" class="space-y-4 text-xs">
        <div v-if="targetScheduleRoom" class="p-3 rounded-md bg-brand-cream/50 border border-brand-border space-y-1">
          <div class="flex items-center justify-between text-brand-dark font-bold">
            <span>{{ targetScheduleRoom.room_name }}</span>
            <span class="text-brand-muted font-normal font-mono">{{ targetScheduleRoom.schedule_date }}</span>
          </div>
          <div class="text-[11px] text-brand-muted">
            {{ targetScheduleRoom.session_name }} ({{ targetScheduleRoom.start_time }} - {{ targetScheduleRoom.end_time }}) &bull; {{ targetScheduleRoom.total_allocated || 0 }} Siswa
          </div>
          <div class="text-[11px] font-semibold text-brand-primary">
            Mapel: {{ targetScheduleRoom.subject_name }}
          </div>
        </div>

        <div>
          <label class="block font-semibold text-brand-dark mb-1">
            Pilih Guru Pengawas <span class="text-red-500">*</span>
          </label>
          <select
            v-model="selectedTeacherId"
            class="w-full px-3 py-2 rounded-md border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
          >
            <option value="">-- Kosongkan / Lepas Penugasan Pengawas --</option>
            <option v-for="t in teachers" :key="t.id" :value="t.id">
              {{ t.full_name }} (NIP: {{ t.nip || '-' }})
            </option>
          </select>
          <p class="text-[11px] text-brand-muted mt-1.5">
            Guru yang ditugaskan akan otomatis tercantum pada lembar Berita Acara Pelaksanaan (BAP), presensi fisik siswa, dan memiliki kewenangan pengawasan di Proctor Console.
          </p>
        </div>

        <div class="pt-3 border-t border-brand-border flex items-center justify-end gap-2">
          <button
            type="button"
            @click="showAssignProctorModal = false"
            class="px-3.5 py-1.5 rounded border border-brand-border bg-white text-brand-dark hover:bg-brand-cream cursor-pointer"
          >
            Batal
          </button>
          <button
            type="submit"
            :disabled="isSavingProctor"
            class="px-4 py-1.5 rounded bg-brand-primary text-white font-semibold hover:bg-brand-primaryDark transition-colors disabled:opacity-50 cursor-pointer"
          >
            {{ isSavingProctor ? 'Menyimpan...' : 'Simpan Penugasan' }}
          </button>
        </div>
      </form>
    </BaseModal>

  </AdminLayout>
</template>

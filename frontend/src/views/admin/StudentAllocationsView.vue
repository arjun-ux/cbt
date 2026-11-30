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
  Search,
  Edit3,
  RefreshCw,
  ArrowUpDown,
  Check,
  CheckCircle2,
  Undo2
} from 'lucide-vue-next'

const route = useRoute()
const router = useRouter()
const toastStore = useToastStore()
const confirmStore = useConfirmStore()

// State Data Utama
const isLoading = ref(false)
const isSaving = ref(false)
const events = ref([])
const selectedEventId = ref('')
const activeEvent = ref(null)
const rooms = ref([])
const sessions = ref([])
const classes = ref([])

// Data siswa tunggal (gabungan yang sudah dan belum terplot)
const unifiedStudents = ref([])

// Kontrol Master (Filter sekaligus Alat Plotting)
const selectedClass = ref('')
const masterRoomId = ref('')
const masterSessionId = ref('')

// Filter Pencarian & Pagination
const searchQuery = ref('')
const currentPage = ref(1)
const perPage = ref(15) // Default 15 baris
const sortColumn = ref('student_name')
const sortDirection = ref('asc')

// Modal Edit Nomor Meja Khusus (Opsional)
const showEditSeatModal = ref(false)
const isSavingSeat = ref(false)
const editingStudent = ref(null)
const customSeatNumber = ref(1)

// Ambil kegiatan ujian yang statusnya ready atau active
const fetchEvents = async () => {
  try {
    const res = await examCenterApi.getEvents()
    const allEvents = res.data?.data || []

    // Khusus kegiatan yang statusnya ready, active, atau ongoing
    const readyOrActive = allEvents.filter(e => e.status === 'ready' || e.status === 'active' || e.status === 'ongoing')
    events.value = readyOrActive.length > 0 ? readyOrActive : allEvents

    if (route.query.event_id && events.value.some(e => e.id === route.query.event_id)) {
      selectedEventId.value = route.query.event_id
    } else if (events.value.length > 0) {
      const preferred = events.value.find(e => e.status === 'active') ||
                        events.value.find(e => e.status === 'ready') ||
                        events.value[0]
      selectedEventId.value = preferred.id
    }

    activeEvent.value = events.value.find(e => e.id === selectedEventId.value) || null
  } catch (err) {
    console.error('Gagal mengambil daftar event:', err)
    toastStore.error('Gagal Memuat Event', 'Tidak dapat mengambil daftar kegiatan ujian.')
  }
}

// Ambil data alokasi dan master pendukung
const fetchEventDetails = async () => {
  if (!selectedEventId.value) return
  isLoading.value = true

  try {
    const [allocRes, unallocRes, roomsRes, sessionsRes, classesRes] = await Promise.all([
      examCenterApi.getEventAllocations(selectedEventId.value),
      examCenterApi.getUnallocatedStudents(selectedEventId.value),
      examCenterApi.getRooms(),
      examCenterApi.getSessions(),
      academicApi.getClasses()
    ])

    const allocations = allocRes.data?.data || []
    const unallocated = unallocRes.data?.data || []
    rooms.value = roomsRes.data?.data || []
    sessions.value = sessionsRes.data?.data || []
    classes.value = classesRes.data?.data || []

    const list = []

    // 1. Siswa yang sudah terplot
    for (const a of allocations) {
      list.push({
        student_id: a.student_id,
        student_name: a.student_name,
        student_nisn: a.student_nisn || '-',
        student_class: a.student_class || '-',

        // Nilai original di database
        original_allocation_id: a.id,
        original_room_id: a.room_id || '',
        original_session_id: a.session_id || '',
        original_seat_number: a.seat_number,

        // Nilai aktif yang ditampilkan / diubah di tabel
        room_id: a.room_id || '',
        session_id: a.session_id || '',
        seat_number: a.seat_number
      })
    }

    // 2. Siswa yang belum terplot (ruangan & sesi kosong)
    for (const u of unallocated) {
      list.push({
        student_id: u.student_id,
        student_name: u.student_name,
        student_nisn: u.student_nisn || '-',
        student_class: u.class_name || '-',

        original_allocation_id: null,
        original_room_id: '',
        original_session_id: '',
        original_seat_number: null,

        room_id: '',
        session_id: '',
        seat_number: null
      })
    }

    // Default urut berdasarkan Nama
    list.sort((a, b) => a.student_name.localeCompare(b.student_name))
    unifiedStudents.value = list

    // Pilih kelas pertama sebagai default jika belum memilih
    if (!selectedClass.value && classes.value.length > 0) {
      selectedClass.value = classes.value[0].name
    }

    // Sinkronisasikan dropdown ruangan & sesi di induk dengan data kelas saat ini
    syncMasterDropdownsWithClass()
  } catch (err) {
    console.error('Gagal memuat alokasi event:', err)
    toastStore.error('Gagal Memuat Data', 'Terjadi kesalahan saat memuat data alokasi siswa.')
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

// Sinkronisasi nilai Ruangan & Sesi induk sesuai isi kelas yang sedang aktif
const syncMasterDropdownsWithClass = () => {
  if (!selectedClass.value || selectedClass.value === 'all') {
    masterRoomId.value = ''
    masterSessionId.value = ''
    return
  }

  const classStudents = unifiedStudents.value.filter(s => s.student_class === selectedClass.value)
  if (classStudents.length === 0) {
    masterRoomId.value = ''
    masterSessionId.value = ''
    return
  }

  // Jika seluruh siswa di kelas ini memiliki ruangan yang sama, tampilkan di master
  const firstRoom = classStudents[0].room_id || ''
  const isAllSameRoom = classStudents.every(s => (s.room_id || '') === firstRoom)
  masterRoomId.value = isAllSameRoom ? firstRoom : ''

  // Jika seluruh siswa di kelas ini memiliki sesi yang sama, tampilkan di master
  const firstSess = classStudents[0].session_id || ''
  const isAllSameSess = classStudents.every(s => (s.session_id || '') === firstSess)
  masterSessionId.value = isAllSameSess ? firstSess : ''
}

// Watcher pergantian kelas: sinkronkan master dropdown
watch(selectedClass, () => {
  currentPage.value = 1
  syncMasterDropdownsWithClass()
})

// Watcher pergantian event
watch(selectedEventId, async (newVal, oldVal) => {
  if (newVal && newVal !== oldVal) {
    activeEvent.value = events.value.find(e => e.id === newVal) || null
    currentPage.value = 1
    await fetchEventDetails()
  }
})

// Helper cek perubahan draft per baris siswa
const isModified = (student) => {
  return (student.room_id || '') !== (student.original_room_id || '') ||
         (student.session_id || '') !== (student.original_session_id || '')
}

// Jumlah baris yang mengalami perubahan
const modifiedCount = computed(() => {
  return unifiedStudents.value.filter(s => isModified(s)).length
})

// Ruangan aktif
const activeRooms = computed(() => {
  return rooms.value.filter(r => r.is_active)
})

// -----------------------------------------------------------------------------
// LOGIKA PENGUBAHAN MELALUI FILTER INDUK (ALAT PLOTTING)
// -----------------------------------------------------------------------------
const handleMasterRoomChange = () => {
  const targets = !selectedClass.value || selectedClass.value === 'all'
    ? filteredStudents.value
    : unifiedStudents.value.filter(s => s.student_class === selectedClass.value)

  targets.forEach(s => {
    s.room_id = masterRoomId.value
    if (s.room_id !== s.original_room_id || s.session_id !== s.original_session_id) {
      s.seat_number = null // auto nomor meja saat disimpan
    } else {
      s.seat_number = s.original_seat_number
    }
  })
}

const handleMasterSessionChange = () => {
  const targets = !selectedClass.value || selectedClass.value === 'all'
    ? filteredStudents.value
    : unifiedStudents.value.filter(s => s.student_class === selectedClass.value)

  targets.forEach(s => {
    s.session_id = masterSessionId.value
    if (s.room_id !== s.original_room_id || s.session_id !== s.original_session_id) {
      s.seat_number = null // auto nomor meja saat disimpan
    } else {
      s.seat_number = s.original_seat_number
    }
  })
}

// Handler perubahan dropdown manual per baris
const handleRowRoomChange = (student) => {
  if (student.room_id === student.original_room_id && student.session_id === student.original_session_id) {
    student.seat_number = student.original_seat_number
  } else {
    student.seat_number = null
  }
}

const handleRowSessionChange = (student) => {
  if (student.room_id === student.original_room_id && student.session_id === student.original_session_id) {
    student.seat_number = student.original_seat_number
  } else {
    student.seat_number = null
  }
}

// Filter Siswa untuk Tabel
const filteredStudents = computed(() => {
  let list = unifiedStudents.value.filter(item => {
    const q = searchQuery.value.toLowerCase().trim()
    const matchSearch = !q ||
      item.student_name?.toLowerCase().includes(q) ||
      item.student_nisn?.toLowerCase().includes(q)

    const matchClass = !selectedClass.value || selectedClass.value === 'all' || item.student_class === selectedClass.value

    return matchSearch && matchClass
  })

  // Sorting
  list.sort((a, b) => {
    let valA = a[sortColumn.value] ?? ''
    let valB = b[sortColumn.value] ?? ''

    if (sortColumn.value === 'seat_number') {
      valA = a.seat_number ?? 999999
      valB = b.seat_number ?? 999999
    }

    if (typeof valA === 'number' && typeof valB === 'number') {
      return sortDirection.value === 'asc' ? valA - valB : valB - valA
    }

    valA = String(valA).toLowerCase()
    valB = String(valB).toLowerCase()

    if (valA < valB) return sortDirection.value === 'asc' ? -1 : 1
    if (valA > valB) return sortDirection.value === 'asc' ? 1 : -1
    return 0
  })

  return list
})

// Pagination
const totalPages = computed(() => {
  if (perPage.value === 'all') return 1
  const size = Number(perPage.value)
  return Math.ceil(filteredStudents.value.length / size) || 1
})

const paginatedStudents = computed(() => {
  if (perPage.value === 'all') return filteredStudents.value
  const size = Number(perPage.value)
  const start = (currentPage.value - 1) * size
  return filteredStudents.value.slice(start, start + size)
})

const handleSort = (column) => {
  if (sortColumn.value === column) {
    sortDirection.value = sortDirection.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortColumn.value = column
    sortDirection.value = 'asc'
  }
}

// -----------------------------------------------------------------------------
// PENYIMPANAN DATA ALOKASI
// -----------------------------------------------------------------------------
const handleSave = async () => {
  const modifiedList = unifiedStudents.value.filter(s => isModified(s))
  if (modifiedList.length === 0) {
    toastStore.info('Tidak Ada Perubahan', 'Seluruh data alokasi siswa sudah sesuai dengan yang tersimpan di server.')
    return
  }

  // Validasi: tidak boleh hanya salah satu yang terisi (ruang saja / sesi saja)
  const incomplete = modifiedList.filter(s => (s.room_id && !s.session_id) || (!s.room_id && s.session_id))
  if (incomplete.length > 0) {
    toastStore.warning(
      'Alokasi Belum Lengkap',
      `Terdapat ${incomplete.length} siswa yang hanya dipilih Ruangan atau Sesi saja. Harap lengkapi keduanya atau kosongkan keduanya.`
    )
    return
  }

  const toAllocate = modifiedList.filter(s => s.room_id && s.session_id)
  const toDelete = modifiedList.filter(s => !s.room_id && !s.session_id && s.original_allocation_id)

  // Kelompokkan toAllocate berdasarkan pasangan (room_id, session_id)
  const allocGroups = {}
  for (const s of toAllocate) {
    const key = `${s.room_id}_${s.session_id}`
    if (!allocGroups[key]) {
      allocGroups[key] = {
        room_id: s.room_id,
        session_id: s.session_id,
        student_ids: []
      }
    }
    allocGroups[key].student_ids.push(s.student_id)
  }

  // Validasi kapasitas ruangan
  for (const key in allocGroups) {
    const g = allocGroups[key]
    const room = rooms.value.find(r => r.id === g.room_id)
    const capacity = room?.capacity || 0
    const totalInThis = unifiedStudents.value.filter(
      s => s.room_id === g.room_id && s.session_id === g.session_id
    ).length

    if (totalInThis > capacity) {
      const sess = sessions.value.find(s => s.id === g.session_id)
      toastStore.warning(
        'Kapasitas Terlampaui',
        `Ruangan ${room?.name} pada ${sess?.name} melebihi kapasitas! Total dialokasikan: ${totalInThis}, Kapasitas maksimal: ${capacity} meja.`
      )
      return
    }
  }

  isSaving.value = true
  try {
    const promises = []

    for (const key in allocGroups) {
      const g = allocGroups[key]
      promises.push(
        examCenterApi.manualAllocate(selectedEventId.value, {
          room_id: g.room_id,
          session_id: g.session_id,
          student_ids: g.student_ids
        })
      )
    }

    for (const s of toDelete) {
      promises.push(
        examCenterApi.deleteAllocation(selectedEventId.value, s.original_allocation_id)
      )
    }

    await Promise.all(promises)

    toastStore.success('Alokasi Disimpan', `Alokasi untuk ${modifiedList.length} peserta ujian berhasil disimpan.`)
    await fetchEventDetails()
    syncMasterDropdownsWithClass()
  } catch (err) {
    console.error('Gagal menyimpan alokasi:', err)
    toastStore.error('Gagal Menyimpan', err.response?.data?.message || 'Terjadi kesalahan sistem saat menyimpan alokasi.')
  } finally {
    isSaving.value = false
  }
}

// Batal seluruh draf yang belum disimpan
const handleCancelChanges = () => {
  unifiedStudents.value.forEach(s => {
    s.room_id = s.original_room_id || ''
    s.session_id = s.original_session_id || ''
    s.seat_number = s.original_seat_number
  })
  syncMasterDropdownsWithClass()
  toastStore.info('Perubahan Dibatalkan', 'Data tabel telah dikembalikan ke kondisi awal.')
}

// Modal Custom Nomor Meja (Opsional)
const openEditSeatModal = (student) => {
  if (!student.room_id || !student.session_id) {
    toastStore.warning('Pilih Ruangan & Sesi', 'Tentukan ruangan dan sesi terlebih dahulu sebelum mengatur nomor meja spesifik.')
    return
  }
  editingStudent.value = student
  customSeatNumber.value = student.seat_number || 1
  showEditSeatModal.value = true
}

const handleSaveCustomSeat = async () => {
  if (!customSeatNumber.value || customSeatNumber.value < 1) {
    toastStore.warning('Validasi Gagal', 'Nomor meja harus berupa angka lebih besar dari 0.')
    return
  }

  isSavingSeat.value = true
  try {
    if (editingStudent.value.original_allocation_id) {
      await examCenterApi.updateAllocation(selectedEventId.value, editingStudent.value.original_allocation_id, {
        room_id: editingStudent.value.room_id,
        session_id: editingStudent.value.session_id,
        seat_number: Number(customSeatNumber.value)
      })
    } else {
      await examCenterApi.manualAllocate(selectedEventId.value, {
        room_id: editingStudent.value.room_id,
        session_id: editingStudent.value.session_id,
        students: [{
          student_id: editingStudent.value.student_id,
          seat_number: Number(customSeatNumber.value)
        }]
      })
    }

    toastStore.success('Nomor Meja Disimpan', `Nomor meja ${editingStudent.value.student_name} berhasil diperbarui.`)
    showEditSeatModal.value = false
    await fetchEventDetails()
  } catch (err) {
    console.error('Gagal ubah nomor meja:', err)
    toastStore.error('Gagal Menyimpan', err.response?.data?.message || 'Nomor meja mungkin sudah terisi atau di luar batas.')
  } finally {
    isSavingSeat.value = false
  }
}
</script>

<template>
  <AdminLayout>
    <div class="space-y-4">

      <!-- Header Halaman -->
      <div class="pb-2 border-b border-brand-border flex flex-col sm:flex-row sm:items-center justify-between gap-2">
        <div>
          <h2 class="text-xl font-bold text-brand-dark">Plotting Peserta Ujian</h2>
          <p class="text-xs text-brand-muted mt-0.5">
            <span v-if="activeEvent">
              Kegiatan Ujian: <strong class="text-brand-dark">{{ activeEvent.title }}</strong> ({{ activeEvent.academic_year_name || 'Tahun Ajaran Aktif' }})
            </span>
            <span v-else>
              Alokasi peserta ujian ke ruangan laboratorium dan sesi waktu pelaksanaan per rombel.
            </span>
          </p>
        </div>
      </div>

      <!-- BAR KONTROL UTAMA: FILTER SEKALIGUS ALAT PLOTTING -->
      <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-2xs">
        <div class="flex flex-col lg:flex-row lg:items-center justify-between gap-3 text-xs">
          
          <!-- Dropdown Filter & Kontrol Plotting -->
          <div class="flex flex-wrap items-center gap-3">

            <!-- 1. Kelas Sasaran -->
            <div class="flex items-center gap-1.5">
              <span class="font-semibold text-brand-dark shrink-0">Kelas:</span>
              <select
                v-model="selectedClass"
                class="px-2.5 py-1.5 rounded-md border border-brand-border bg-white text-xs font-bold text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none min-w-[110px]"
              >
                <option value="all">Semua Kelas</option>
                <option v-for="c in classes" :key="c.id" :value="c.name">
                  Kelas {{ c.name }}
                </option>
              </select>
            </div>

            <!-- 2. Ruangan Tujuan (Plotting Induk) -->
            <div class="flex items-center gap-1.5">
              <span class="font-semibold text-brand-dark shrink-0">Ruangan:</span>
              <select
                v-model="masterRoomId"
                @change="handleMasterRoomChange"
                class="px-2.5 py-1.5 rounded-md border border-brand-border bg-white text-xs font-medium text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none min-w-[160px]"
              >
                <option value="">-- Kosong (Belum Diplot) --</option>
                <option v-for="r in activeRooms" :key="r.id" :value="r.id">
                  {{ r.name }} ({{ r.capacity }} meja)
                </option>
              </select>
            </div>

            <!-- 3. Sesi Waktu Tujuan (Plotting Induk) -->
            <div class="flex items-center gap-1.5">
              <span class="font-semibold text-brand-dark shrink-0">Sesi:</span>
              <select
                v-model="masterSessionId"
                @change="handleMasterSessionChange"
                class="px-2.5 py-1.5 rounded-md border border-brand-border bg-white text-xs font-medium text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none min-w-[160px]"
              >
                <option value="">-- Kosong (Belum Diplot) --</option>
                <option v-for="s in sessions" :key="s.id" :value="s.id">
                  {{ s.name }} ({{ s.start_time }}-{{ s.end_time }})
                </option>
              </select>
            </div>

          </div>

          <!-- Tombol Aksi Simpan & Batal -->
          <div class="flex items-center gap-2 shrink-0">
            <button
              v-if="modifiedCount > 0"
              @click="handleCancelChanges"
              :disabled="isSaving"
              class="px-3 py-1.5 rounded-md border border-brand-border bg-white text-brand-dark hover:bg-brand-cream text-xs font-semibold transition-colors cursor-pointer disabled:opacity-50 flex items-center gap-1"
            >
              <Undo2 class="w-3.5 h-3.5 text-brand-muted" />
              <span>Batal</span>
            </button>

            <button
              @click="handleSave"
              :disabled="isSaving || modifiedCount === 0"
              class="px-4 py-1.5 rounded-md bg-brand-primary text-white text-xs font-bold hover:bg-brand-primaryDark transition-all disabled:opacity-50 cursor-pointer shadow-xs flex items-center gap-1.5"
            >
              <RefreshCw v-if="isSaving" class="w-3.5 h-3.5 animate-spin" />
              <Check v-else class="w-3.5 h-3.5" />
              <span>{{ isSaving ? 'Menyimpan...' : (modifiedCount > 0 ? `Simpan (${modifiedCount})` : 'Simpan') }}</span>
            </button>
          </div>

        </div>
      </div>

      <!-- TABEL DAFTAR SISWA -->
      <div class="bg-brand-surface rounded-lg border border-brand-border overflow-hidden shadow-2xs">

        <!-- Bar Informasi dan Pencarian Cepat -->
        <div class="p-3 border-b border-brand-border flex flex-col sm:flex-row sm:items-center justify-between gap-3 text-xs bg-brand-cream/30">
          <div class="text-brand-dark font-medium">
            Menampilkan <strong class="text-brand-dark">{{ filteredStudents.length }}</strong> siswa
            <span v-if="selectedClass && selectedClass !== 'all'"> pada <strong>Kelas {{ selectedClass }}</strong></span>
            <span v-if="modifiedCount > 0" class="text-amber-800 font-semibold ml-2">
              ({{ modifiedCount }} belum disimpan)
            </span>
          </div>

          <div class="flex items-center gap-2">
            <!-- Pencarian -->
            <div class="relative w-full sm:w-56">
              <span class="absolute inset-y-0 left-0 flex items-center pl-2.5 text-brand-muted pointer-events-none">
                <Search class="w-3.5 h-3.5" />
              </span>
              <input
                type="text"
                v-model="searchQuery"
                placeholder="Cari nama siswa..."
                class="w-full pl-8 pr-3 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none placeholder:text-brand-muted/70"
              />
            </div>

            <!-- Baris per halaman -->
            <select
              v-model.number="perPage"
              class="px-2 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary"
            >
              <option :value="15">15 baris</option>
              <option :value="30">30 baris</option>
              <option :value="50">50 baris</option>
              <option :value="100">100 baris</option>
            </select>
          </div>
        </div>

        <!-- Tabel Tunggal -->
        <div class="overflow-x-auto w-full">
          <table class="min-w-[750px] w-full text-left text-xs border-collapse">
            <thead class="bg-brand-cream/60 border-b border-brand-border text-brand-muted text-[11px] font-bold whitespace-nowrap">
              <tr>
                <th class="p-3 w-12 text-center">No</th>
                <th @click="handleSort('student_name')" class="p-3 cursor-pointer select-none hover:text-brand-dark transition-colors">
                  <div class="flex items-center gap-1">
                    <span>Nama Lengkap Siswa</span>
                    <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                  </div>
                </th>
                <th class="p-3 w-24">Kelas</th>
                <th class="p-3 w-56">Ruangan Laboratorium</th>
                <th class="p-3 w-56">Sesi Ujian</th>
                <th @click="handleSort('seat_number')" class="p-3 w-28 text-center cursor-pointer select-none hover:text-brand-dark transition-colors">
                  <div class="flex items-center justify-center gap-1">
                    <span>No Meja</span>
                    <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                  </div>
                </th>
              </tr>
            </thead>
            <tbody class="divide-y divide-brand-border">
              <tr v-if="isLoading">
                <td colspan="6" class="p-8 text-center text-brand-muted">
                  <div class="flex items-center justify-center gap-2">
                    <RefreshCw class="w-4 h-4 animate-spin text-brand-primary" />
                    <span>Memuat data peserta ujian...</span>
                  </div>
                </td>
              </tr>
              <tr v-else-if="filteredStudents.length === 0">
                <td colspan="6" class="p-8 text-center text-brand-muted">
                  Tidak ada data peserta ujian yang sesuai filter.
                </td>
              </tr>
              <tr
                v-for="(student, idx) in paginatedStudents"
                :key="student.student_id"
                class="hover:bg-brand-cream/30 transition-colors whitespace-nowrap"
                :class="isModified(student) ? 'bg-amber-50/40' : ''"
              >
                <!-- Nomor Urut -->
                <td class="p-3 text-center font-mono text-brand-muted">
                  {{ perPage === 'all' ? idx + 1 : ((currentPage - 1) * Number(perPage)) + idx + 1 }}
                </td>

                <!-- Nama Lengkap Siswa -->
                <td class="p-3">
                  <div class="font-bold text-brand-dark flex items-center gap-1.5">
                    <span>{{ student.student_name }}</span>
                    <span
                      v-if="isModified(student)"
                      class="w-1.5 h-1.5 rounded-full bg-amber-500 shrink-0"
                      title="Terdapat perubahan belum disimpan"
                    ></span>
                  </div>
                </td>

                <!-- Kelas -->
                <td class="p-3 text-brand-dark font-medium">
                  {{ student.student_class }}
                </td>

                <!-- Dropdown Ruangan Inline per Baris -->
                <td class="p-3">
                  <select
                    v-model="student.room_id"
                    @change="handleRowRoomChange(student)"
                    class="w-full px-2.5 py-1 rounded border text-xs focus:ring-1 focus:ring-brand-primary focus:outline-none transition-colors"
                    :class="[
                      isModified(student) ? 'border-amber-400 bg-amber-50/70 font-semibold text-amber-950' : 'border-brand-border bg-white text-brand-dark',
                      !student.room_id ? 'text-brand-muted italic' : ''
                    ]"
                  >
                    <option value="">-- Kosong (Belum Diplot) --</option>
                    <option v-for="r in activeRooms" :key="r.id" :value="r.id">
                      {{ r.name }}
                    </option>
                  </select>
                </td>

                <!-- Dropdown Sesi Inline per Baris -->
                <td class="p-3">
                  <select
                    v-model="student.session_id"
                    @change="handleRowSessionChange(student)"
                    class="w-full px-2.5 py-1 rounded border text-xs focus:ring-1 focus:ring-brand-primary focus:outline-none transition-colors"
                    :class="[
                      isModified(student) ? 'border-amber-400 bg-amber-50/70 font-semibold text-amber-950' : 'border-brand-border bg-white text-brand-dark',
                      !student.session_id ? 'text-brand-muted italic' : ''
                    ]"
                  >
                    <option value="">-- Kosong (Belum Diplot) --</option>
                    <option v-for="s in sessions" :key="s.id" :value="s.id">
                      {{ s.name }} ({{ s.start_time }}-{{ s.end_time }})
                    </option>
                  </select>
                </td>

                <!-- Nomor Meja -->
                <td class="p-3 text-center">
                  <div class="flex items-center justify-center gap-1">
                    <span
                      v-if="student.room_id && student.session_id"
                      class="font-mono text-xs font-semibold text-brand-dark"
                    >
                      {{ student.seat_number ? `Meja ${student.seat_number}` : 'Otomatis' }}
                    </span>
                    <span v-else class="text-brand-muted font-mono text-xs">
                      -
                    </span>

                    <button
                      v-if="student.room_id && student.session_id"
                      @click="openEditSeatModal(student)"
                      class="p-1 rounded text-brand-muted hover:text-brand-dark hover:bg-brand-cream cursor-pointer"
                      title="Atur nomor meja manual"
                    >
                      <Edit3 class="w-3 h-3" />
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- Footer Pagination (Selalu Ditampilkan) -->
        <div class="p-3 border-t border-brand-border bg-brand-cream/30 flex flex-col sm:flex-row items-center justify-between gap-2 text-xs">
          <span class="text-brand-muted">
            {{ filteredStudents.length === 0
              ? 'Menampilkan 0 siswa'
              : perPage === 'all'
                ? `Menampilkan seluruh ${filteredStudents.length} siswa`
                : `Menampilkan ${((currentPage - 1) * Number(perPage)) + 1} sampai ${Math.min(currentPage * Number(perPage), filteredStudents.length)} dari ${filteredStudents.length} siswa`
            }}
          </span>

          <div class="flex items-center gap-1">
            <button
              @click="currentPage--"
              :disabled="currentPage <= 1"
              class="px-2.5 py-1 rounded border border-brand-border bg-white text-xs disabled:opacity-50 cursor-pointer hover:bg-brand-cream transition-colors"
            >
              Sebelumnya
            </button>
            <button
              v-for="p in totalPages"
              :key="p"
              @click="currentPage = p"
              :class="[
                'px-2.5 py-1 rounded text-xs font-semibold cursor-pointer transition-colors',
                currentPage === p ? 'bg-brand-primary text-white font-bold' : 'border border-brand-border bg-white text-brand-dark hover:bg-brand-cream'
              ]"
            >
              {{ p }}
            </button>
            <button
              @click="currentPage++"
              :disabled="currentPage >= totalPages"
              class="px-2.5 py-1 rounded border border-brand-border bg-white text-xs disabled:opacity-50 cursor-pointer hover:bg-brand-cream transition-colors"
            >
              Selanjutnya
            </button>
          </div>
        </div>

      </div>

    </div>

    <!-- MODAL: ATUR NOMOR MEJA SPESIFIK (OPSIONAL) -->
    <BaseModal
      :isOpen="showEditSeatModal"
      title="Atur Nomor Meja Spesifik"
      subtitle="Tentukan nomor kursi/meja khusus untuk peserta terpilih"
      maxWidth="max-w-sm"
      @close="showEditSeatModal = false"
    >
      <form v-if="editingStudent" id="customSeatForm" @submit.prevent="handleSaveCustomSeat" class="space-y-3.5 text-xs">
        <div class="p-2.5 rounded bg-brand-cream/50 border border-brand-border">
          <div class="font-bold text-brand-dark">{{ editingStudent.student_name }}</div>
          <div class="text-[11px] text-brand-muted">Kelas: {{ editingStudent.student_class }}</div>
        </div>

        <div>
          <label class="block font-semibold text-brand-dark mb-1">Nomor Meja</label>
          <input
            type="number"
            v-model.number="customSeatNumber"
            min="1"
            required
            class="w-full px-3 py-1.5 rounded border border-brand-border bg-white text-xs font-mono text-brand-dark focus:ring-1 focus:ring-brand-primary"
          />
        </div>
      </form>

      <template #footer>
        <button
          type="button"
          @click="showEditSeatModal = false"
          class="px-3 py-1.5 rounded border border-brand-border bg-white text-brand-dark hover:bg-brand-cream cursor-pointer text-xs font-semibold"
        >
          Batal
        </button>
        <button
          type="submit"
          form="customSeatForm"
          :disabled="isSavingSeat"
          class="px-4 py-1.5 rounded bg-brand-primary text-white font-bold hover:bg-brand-primaryDark transition-colors disabled:opacity-50 cursor-pointer text-xs shadow-xs"
        >
          {{ isSavingSeat ? 'Menyimpan...' : 'Simpan' }}
        </button>
      </template>
    </BaseModal>

  </AdminLayout>
</template>

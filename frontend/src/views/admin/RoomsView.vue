<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import AdminLayout from '@/layouts/AdminLayout.vue'
import BaseModal from '@/components/common/BaseModal.vue'
import { examCenterApi } from '@/api/examCenter'
import { useToastStore } from '@/stores/toast'
import { useConfirmStore } from '@/stores/confirm'
import {
  Building2,
  Plus,
  Search,
  ArrowUpDown,
  Edit3,
  Trash2,
  Users,
  CheckCircle2,
  XCircle,
  AlertCircle
} from 'lucide-vue-next'

const toastStore = useToastStore()
const confirmStore = useConfirmStore()

// State Data Utama
const isLoading = ref(false)
const rooms = ref([])

// DataTable State
const searchQuery = ref('')
const statusFilter = ref('all') // 'all' | 'active' | 'inactive'
const currentPage = ref(1)
const pageSize = ref(10)
const sortColumn = ref('room_code')
const sortDirection = ref('asc')

// State Modal Ruang
const isRoomModalOpen = ref(false)
const isEditingRoom = ref(false)
const isSubmitting = ref(false)
const modalError = ref('')
const roomFormData = ref({
  id: '',
  name: '',
  room_code: '',
  capacity: 36,
  location: '',
  description: '',
  is_active: true
})

// Mengambil Data Ruang Ujian dari API
const fetchRooms = async () => {
  isLoading.value = true
  try {
    const res = await examCenterApi.getRooms()
    rooms.value = res.data?.data || []
  } catch (err) {
    console.error('Gagal memuat data ruang ujian:', err)
    toastStore.error('Gagal Memuat Data', err.response?.data?.message || 'Tidak dapat mengambil daftar ruang ujian.')
  } finally {
    isLoading.value = false
  }
}

onMounted(() => {
  fetchRooms()
})

// Reset halaman saat filter berubah
watch([searchQuery, statusFilter, pageSize], () => {
  currentPage.value = 1
})

// Ringkasan Statistik
const statsSummary = computed(() => {
  const total = rooms.value.length
  const totalCapacity = rooms.value.reduce((acc, r) => acc + (Number(r.capacity) || 0), 0)
  const activeCount = rooms.value.filter(r => r.is_active).length
  return { total, totalCapacity, activeCount }
})

// Filter & Sort Data Ruang
const filteredRooms = computed(() => {
  let list = rooms.value.filter(r => {
    // Filter status aktif/nonaktif
    if (statusFilter.value === 'active' && !r.is_active) return false
    if (statusFilter.value === 'inactive' && r.is_active) return false

    // Filter pencarian
    const q = searchQuery.value.toLowerCase().trim()
    if (!q) return true
    return (
      r.name?.toLowerCase().includes(q) ||
      r.room_code?.toLowerCase().includes(q) ||
      r.location?.toLowerCase().includes(q) ||
      r.description?.toLowerCase().includes(q)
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
  return Math.ceil(filteredRooms.value.length / pageSize.value) || 1
})

const paginatedRooms = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  return filteredRooms.value.slice(start, start + pageSize.value)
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
  isEditingRoom.value = false
  modalError.value = ''
  roomFormData.value = {
    id: '',
    name: '',
    room_code: '',
    capacity: 36,
    location: '',
    description: '',
    is_active: true
  }
  isRoomModalOpen.value = true
}

const openEditModal = (room) => {
  isEditingRoom.value = true
  modalError.value = ''
  roomFormData.value = {
    id: room.id,
    name: room.name,
    room_code: room.room_code,
    capacity: room.capacity || 36,
    location: room.location || '',
    description: room.description || '',
    is_active: Boolean(room.is_active)
  }
  isRoomModalOpen.value = true
}

const handleSaveRoom = async () => {
  if (!roomFormData.value.name.trim() || !roomFormData.value.room_code.trim()) {
    modalError.value = 'Nama Ruang dan Kode Ruang wajib diisi.'
    return
  }
  if (Number(roomFormData.value.capacity) <= 0) {
    modalError.value = 'Kapasitas kursi harus lebih besar dari 0.'
    return
  }

  isSubmitting.value = true
  modalError.value = ''
  try {
    const payload = {
      name: roomFormData.value.name.trim(),
      room_code: roomFormData.value.room_code.trim().toUpperCase(),
      capacity: Number(roomFormData.value.capacity),
      location: roomFormData.value.location.trim(),
      description: roomFormData.value.description.trim(),
      is_active: roomFormData.value.is_active
    }

    if (isEditingRoom.value) {
      await examCenterApi.updateRoom(roomFormData.value.id, payload)
      toastStore.success('Ruang Diperbarui', `Data ruang ${payload.name} berhasil disimpan.`)
    } else {
      await examCenterApi.createRoom(payload)
      toastStore.success('Ruang Terdaftar', `Ruang ujian ${payload.name} berhasil ditambahkan.`)
    }

    isRoomModalOpen.value = false
    await fetchRooms()
  } catch (err) {
    console.error('Gagal menyimpan ruang ujian:', err)
    modalError.value = err.response?.data?.message || 'Terjadi kesalahan sistem saat menyimpan data ruang.'
  } finally {
    isSubmitting.value = false
  }
}

const handleDeleteRoom = async (room) => {
  const confirmed = await confirmStore.ask({
    title: 'Hapus Ruang Ujian',
    message: `Apakah Anda yakin ingin menghapus ruang "${room.name} (${room.room_code})"? Tindakan ini tidak dapat dibatalkan jika ruang sudah digunakan dalam plotting jadwal ujian.`,
    confirmText: 'Hapus Ruang',
    confirmVariant: 'danger'
  })

  if (!confirmed) return

  try {
    await examCenterApi.deleteRoom(room.id)
    toastStore.success('Ruang Terhapus', `Ruang ujian ${room.name} berhasil dihapus.`)
    await fetchRooms()
  } catch (err) {
    console.error('Gagal menghapus ruang ujian:', err)
    toastStore.error('Gagal Menghapus', err.response?.data?.message || 'Ruang ini mungkin sedang digunakan dalam jadwal ujian aktif.')
  }
}
</script>

<template>
  <AdminLayout>
    <div class="space-y-5">

      <!-- Header & Aksi Utama -->
      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pb-2 border-b border-brand-border">
        <div>
          <h2 class="text-xl font-bold text-brand-dark">Master Ruang Ujian</h2>
          <p class="text-xs text-brand-muted mt-0.5">
            Daftar laboratorium komputer dan ruang kelas ujian untuk plotting nomor meja peserta CBT.
          </p>
        </div>
        <div>
          <button
            @click="openCreateModal"
            class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark transition-colors shadow-xs cursor-pointer"
          >
            <Plus class="w-3.5 h-3.5" />
            <span>Tambah Ruang Baru</span>
          </button>
        </div>
      </div>

      <!-- Ringkasan Statistik -->
      <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Total Ruang Ujian</span>
            <Building2 class="w-4 h-4 text-brand-primary" />
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">{{ statsSummary.total }} Ruang</p>
        </div>

        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Total Kapasitas Kursi</span>
            <Users class="w-4 h-4 text-brand-goldDark" />
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">{{ statsSummary.totalCapacity }} Kursi</p>
        </div>

        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Ruang Siap Pakai (Aktif)</span>
            <CheckCircle2 class="w-4 h-4 text-emerald-600" />
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">{{ statsSummary.activeCount }} Ruang</p>
        </div>
      </div>

      <!-- Container DataTable Ruang -->
      <div class="bg-brand-surface rounded-lg border border-brand-border overflow-hidden shadow-xs">
        
        <!-- Toolbar: Baris per halaman, Filter Status & Pencarian -->
        <div class="p-3.5 border-b border-brand-border flex flex-col sm:flex-row sm:items-center justify-between gap-3 bg-brand-cream/30 text-xs">
          <div class="flex flex-wrap items-center gap-3">
            <div class="flex items-center gap-1.5 text-brand-muted">
              <span>Baris per halaman:</span>
              <select 
                v-model.number="pageSize" 
                class="px-2 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
              >
                <option :value="5">5</option>
                <option :value="10">10</option>
                <option :value="25">25</option>
                <option :value="50">50</option>
              </select>
            </div>

            <div class="flex items-center gap-1.5 text-brand-muted">
              <span>Status:</span>
              <select
                v-model="statusFilter"
                class="px-2 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
              >
                <option value="all">Semua Status</option>
                <option value="active">Hanya Aktif</option>
                <option value="inactive">Nonaktif</option>
              </select>
            </div>
          </div>

          <div class="relative w-full sm:w-72">
            <span class="absolute inset-y-0 left-0 flex items-center pl-2.5 text-brand-muted pointer-events-none">
              <Search class="w-3.5 h-3.5" />
            </span>
            <input 
              type="text" 
              v-model="searchQuery" 
              placeholder="Cari kode, nama ruang, lokasi..." 
              class="w-full pl-8 pr-3 py-1.5 rounded-md border border-brand-border bg-white text-xs text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary placeholder:text-brand-muted/70"
            >
          </div>
        </div>

        <!-- Tabel Data Ruang -->
        <div class="overflow-x-auto w-full">
          <table class="w-full text-left text-xs border-collapse min-w-[700px]">
            <thead class="bg-brand-cream/70 border-b border-brand-border text-brand-muted font-bold text-[11px] whitespace-nowrap">
              <tr>
                <th class="p-3 w-12 text-center">No</th>
                <th 
                  @click="handleSort('room_code')" 
                  class="p-3 w-36 cursor-pointer hover:bg-brand-cream transition-colors select-none"
                  title="Klik untuk mengurutkan kode ruang"
                >
                  <div class="flex items-center gap-1">
                    <span>Kode Ruang</span>
                    <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                  </div>
                </th>
                <th 
                  @click="handleSort('name')" 
                  class="p-3 cursor-pointer hover:bg-brand-cream transition-colors select-none"
                  title="Klik untuk mengurutkan nama ruang"
                >
                  <div class="flex items-center gap-1">
                    <span>Nama Ruang Ujian</span>
                    <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                  </div>
                </th>
                <th 
                  @click="handleSort('location')" 
                  class="p-3 cursor-pointer hover:bg-brand-cream transition-colors select-none"
                  title="Klik untuk mengurutkan lokasi"
                >
                  <div class="flex items-center gap-1">
                    <span>Lokasi Gedung / Ruang</span>
                    <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                  </div>
                </th>
                <th 
                  @click="handleSort('capacity')" 
                  class="p-3 w-32 cursor-pointer hover:bg-brand-cream transition-colors select-none text-center"
                  title="Klik untuk mengurutkan kapasitas"
                >
                  <div class="flex items-center justify-center gap-1">
                    <span>Kapasitas</span>
                    <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                  </div>
                </th>
                <th class="p-3 w-28 text-center">Status</th>
                <th class="p-3 text-right w-24">Aksi</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-brand-border">
              <tr v-if="isLoading">
                <td colspan="7" class="p-8 text-center text-brand-muted">
                  Memuat data ruang ujian...
                </td>
              </tr>
              <tr v-else-if="filteredRooms.length === 0">
                <td colspan="7" class="p-8 text-center text-brand-muted text-xs">
                  <span v-if="searchQuery || statusFilter !== 'all'">Tidak ada ruang ujian yang cocok dengan filter atau pencarian.</span>
                  <span v-else>Belum ada data ruang ujian. Silakan daftarkan ruang ujian baru.</span>
                </td>
              </tr>
              <tr 
                v-for="(room, idx) in paginatedRooms" 
                :key="room.id" 
                class="hover:bg-brand-cream/30 transition-colors whitespace-nowrap"
              >
                <td class="p-3 text-center font-mono text-brand-muted">
                  {{ ((currentPage - 1) * pageSize) + idx + 1 }}
                </td>
                <td class="p-3 font-mono font-bold text-brand-primary">
                  <span class="px-2 py-0.5 rounded bg-brand-cream border border-brand-border">
                    {{ room.room_code }}
                  </span>
                </td>
                <td class="p-3">
                  <div class="font-semibold text-brand-dark">{{ room.name }}</div>
                  <div v-if="room.description" class="text-[11px] text-brand-muted truncate max-w-xs">{{ room.description }}</div>
                </td>
                <td class="p-3 text-brand-dark">
                  {{ room.location || '-' }}
                </td>
                <td class="p-3 text-center font-mono font-semibold text-brand-dark">
                  {{ room.capacity }} Kursi
                </td>
                <td class="p-3 text-center">
                  <span 
                    v-if="room.is_active"
                    class="inline-flex items-center gap-1 px-2 py-0.5 rounded text-[10px] font-semibold bg-emerald-50 text-emerald-800 border border-emerald-200"
                  >
                    <CheckCircle2 class="w-3 h-3" />
                    <span>Aktif</span>
                  </span>
                  <span 
                    v-else
                    class="inline-flex items-center gap-1 px-2 py-0.5 rounded text-[10px] font-semibold bg-gray-100 text-gray-600 border border-gray-200"
                  >
                    <XCircle class="w-3 h-3" />
                    <span>Nonaktif</span>
                  </span>
                </td>
                <td class="p-3 text-right">
                  <div class="inline-flex items-center gap-1 justify-end">
                    <button 
                      type="button" 
                      @click="openEditModal(room)" 
                      title="Edit Ruang"
                      class="p-1.5 rounded text-brand-primary hover:bg-brand-cream cursor-pointer transition-colors"
                    >
                      <Edit3 class="w-3.5 h-3.5" />
                    </button>
                    <button 
                      type="button" 
                      @click="handleDeleteRoom(room)" 
                      title="Hapus Ruang"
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
        <div class="p-3 border-t border-brand-border bg-brand-cream/30 flex flex-col sm:flex-row items-center justify-between gap-2 text-xs">
          <p class="text-brand-muted">
            {{ filteredRooms.length === 0 
              ? 'Menampilkan 0 ruang' 
              : `Menampilkan ${((currentPage - 1) * pageSize) + 1} sampai ${Math.min(currentPage * pageSize, filteredRooms.length)} dari ${filteredRooms.length} ruang` 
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

    <!-- MODAL: Tambah / Edit Ruang Ujian -->
    <BaseModal
      :isOpen="isRoomModalOpen"
      :title="isEditingRoom ? 'Ubah Data Ruang Ujian' : 'Tambah Ruang Ujian Baru'"
      subtitle="Master laboratorium atau ruang kelas untuk penempatan meja peserta"
      maxWidth="max-w-lg"
      @close="isRoomModalOpen = false"
    >
      <div v-if="modalError" class="mb-3.5 p-2.5 rounded-md bg-red-50 border border-red-200 text-red-800 text-xs flex items-center gap-2">
        <AlertCircle class="w-4 h-4 shrink-0 text-red-600" />
        <span>{{ modalError }}</span>
      </div>

      <form @submit.prevent="handleSaveRoom" class="space-y-3.5 text-xs">
        <div>
          <label class="block font-semibold text-brand-dark mb-1">
            Nama Ruang <span class="text-red-500">*</span>
          </label>
          <input 
            type="text" 
            v-model="roomFormData.name" 
            required 
            placeholder="Contoh: Laboratorium Komputer 1 / Ruang 10" 
            class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white focus:outline-none focus:ring-1 focus:ring-brand-primary"
          >
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <div>
            <label class="block font-semibold text-brand-dark mb-1">
              Kode Ruang <span class="text-red-500">*</span>
            </label>
            <input 
              type="text" 
              v-model="roomFormData.room_code" 
              required 
              placeholder="Contoh: LAB-01, R-10" 
              class="w-full px-3 py-1.5 rounded-md border border-brand-border uppercase font-mono bg-white focus:outline-none focus:ring-1 focus:ring-brand-primary"
            >
            <p class="text-[11px] text-brand-muted mt-1">Kode unik identifikasi ruangan.</p>
          </div>

          <div>
            <label class="block font-semibold text-brand-dark mb-1">
              Kapasitas Kursi <span class="text-red-500">*</span>
            </label>
            <input 
              type="number" 
              v-model.number="roomFormData.capacity" 
              required 
              min="1" 
              max="200"
              class="w-full px-3 py-1.5 rounded-md border border-brand-border font-mono bg-white focus:outline-none focus:ring-1 focus:ring-brand-primary"
            >
            <p class="text-[11px] text-brand-muted mt-1">Jumlah komputer/meja yang tersedia.</p>
          </div>
        </div>

        <div>
          <label class="block font-semibold text-brand-dark mb-1">Lokasi Gedung / Lantai</label>
          <input 
            type="text" 
            v-model="roomFormData.location" 
            placeholder="Contoh: Gedung A Lantai 2 / Sayap Barat" 
            class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white focus:outline-none focus:ring-1 focus:ring-brand-primary"
          >
        </div>

        <div>
          <label class="block font-semibold text-brand-dark mb-1">Deskripsi / Catatan Fasilitas (Opsional)</label>
          <textarea 
            v-model="roomFormData.description" 
            rows="2"
            placeholder="Contoh: 36 PC All-in-One, AC Sentral, Jaringan Gigabit LAN" 
            class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white focus:outline-none focus:ring-1 focus:ring-brand-primary resize-none"
          ></textarea>
        </div>

        <div class="pt-1">
          <label class="inline-flex items-center gap-2 cursor-pointer select-none">
            <input 
              type="checkbox" 
              v-model="roomFormData.is_active" 
              class="rounded border-brand-border text-brand-primary focus:ring-brand-primary w-4 h-4 cursor-pointer"
            >
            <span class="font-semibold text-brand-dark">Aktifkan Ruang Ini untuk Ujian</span>
          </label>
          <p class="text-[11px] text-brand-muted ml-6">Ruang yang nonaktif tidak akan muncul di opsi plotting meja ujian.</p>
        </div>

        <div class="flex items-center justify-end gap-2 pt-3 border-t border-brand-border">
          <button 
            type="button" 
            @click="isRoomModalOpen = false" 
            class="px-3.5 py-1.5 rounded-md border border-brand-border text-xs font-semibold text-brand-dark hover:bg-brand-cream cursor-pointer"
          >
            Batal
          </button>
          <button 
            type="submit" 
            :disabled="isSubmitting"
            class="px-4 py-1.5 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark disabled:opacity-50 cursor-pointer shadow-xs inline-flex items-center gap-2"
          >
            <span>{{ isSubmitting ? 'Menyimpan...' : (isEditingRoom ? 'Simpan Perubahan' : 'Tambah Ruang') }}</span>
          </button>
        </div>
      </form>
    </BaseModal>

  </AdminLayout>
</template>

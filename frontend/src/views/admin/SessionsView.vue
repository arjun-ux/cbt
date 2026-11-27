<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import AdminLayout from '@/layouts/AdminLayout.vue'
import BaseModal from '@/components/common/BaseModal.vue'
import { examCenterApi } from '@/api/examCenter'
import { useToastStore } from '@/stores/toast'
import { useConfirmStore } from '@/stores/confirm'
import {
  Clock,
  Plus,
  Search,
  ArrowUpDown,
  Edit3,
  Trash2,
  CalendarCheck,
  CheckCircle2,
  AlertCircle
} from 'lucide-vue-next'

const toastStore = useToastStore()
const confirmStore = useConfirmStore()

// State Data Utama
const isLoading = ref(false)
const sessions = ref([])

// DataTable State
const searchQuery = ref('')
const currentPage = ref(1)
const pageSize = ref(10)
const sortColumn = ref('session_code')
const sortDirection = ref('asc')

// State Modal Sesi
const isSessionModalOpen = ref(false)
const isEditingSession = ref(false)
const isSubmitting = ref(false)
const modalError = ref('')
const sessionFormData = ref({
  id: '',
  name: '',
  session_code: '',
  start_time: '07:30',
  end_time: '09:30',
  description: ''
})

// Mengambil Data Sesi Ujian dari API
const fetchSessions = async () => {
  isLoading.value = true
  try {
    const res = await examCenterApi.getSessions()
    sessions.value = res.data?.data || []
  } catch (err) {
    console.error('Gagal memuat data sesi ujian:', err)
    toastStore.error('Gagal Memuat Data', err.response?.data?.message || 'Tidak dapat mengambil daftar sesi ujian.')
  } finally {
    isLoading.value = false
  }
}

onMounted(() => {
  fetchSessions()
})

// Reset halaman saat filter berubah
watch([searchQuery, pageSize], () => {
  currentPage.value = 1
})

// Ringkasan Statistik
const statsSummary = computed(() => {
  const total = sessions.value.length
  let timeRange = '-'
  if (total > 0) {
    const sortedByStart = [...sessions.value].sort((a, b) => (a.start_time || '').localeCompare(b.start_time || ''))
    const earliest = sortedByStart[0]?.start_time || '-'
    const sortedByEnd = [...sessions.value].sort((a, b) => (b.end_time || '').localeCompare(a.end_time || ''))
    const latest = sortedByEnd[0]?.end_time || '-'
    timeRange = `${earliest} - ${latest} WIB`
  }
  return { total, timeRange }
})

// Filter & Sort Data Sesi
const filteredSessions = computed(() => {
  let list = sessions.value.filter(s => {
    const q = searchQuery.value.toLowerCase().trim()
    if (!q) return true
    return (
      s.name?.toLowerCase().includes(q) ||
      s.session_code?.toLowerCase().includes(q) ||
      s.description?.toLowerCase().includes(q) ||
      s.start_time?.includes(q) ||
      s.end_time?.includes(q)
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
  return Math.ceil(filteredSessions.value.length / pageSize.value) || 1
})

const paginatedSessions = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  return filteredSessions.value.slice(start, start + pageSize.value)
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
  isEditingSession.value = false
  modalError.value = ''
  sessionFormData.value = {
    id: '',
    name: '',
    session_code: '',
    start_time: '07:30',
    end_time: '09:30',
    description: ''
  }
  isSessionModalOpen.value = true
}

const openEditModal = (session) => {
  isEditingSession.value = true
  modalError.value = ''
  sessionFormData.value = {
    id: session.id,
    name: session.name,
    session_code: session.session_code,
    start_time: session.start_time || '07:30',
    end_time: session.end_time || '09:30',
    description: session.description || ''
  }
  isSessionModalOpen.value = true
}

const handleSaveSession = async () => {
  if (!sessionFormData.value.name.trim() || !sessionFormData.value.session_code.trim()) {
    modalError.value = 'Nama Sesi dan Kode Sesi wajib diisi.'
    return
  }
  if (!sessionFormData.value.start_time || !sessionFormData.value.end_time) {
    modalError.value = 'Jam mulai dan jam selesai wajib diisi.'
    return
  }
  if (sessionFormData.value.start_time >= sessionFormData.value.end_time) {
    modalError.value = 'Jam mulai harus lebih awal dari jam selesai.'
    return
  }

  isSubmitting.value = true
  modalError.value = ''
  try {
    const payload = {
      name: sessionFormData.value.name.trim(),
      session_code: sessionFormData.value.session_code.trim().toUpperCase(),
      start_time: sessionFormData.value.start_time,
      end_time: sessionFormData.value.end_time,
      description: sessionFormData.value.description.trim()
    }

    if (isEditingSession.value) {
      await examCenterApi.updateSession(sessionFormData.value.id, payload)
      toastStore.success('Sesi Diperbarui', `Data sesi ${payload.name} berhasil disimpan.`)
    } else {
      await examCenterApi.createSession(payload)
      toastStore.success('Sesi Terdaftar', `Sesi waktu ${payload.name} berhasil ditambahkan.`)
    }

    isSessionModalOpen.value = false
    await fetchSessions()
  } catch (err) {
    console.error('Gagal menyimpan sesi ujian:', err)
    modalError.value = err.response?.data?.message || 'Terjadi kesalahan sistem saat menyimpan data sesi.'
  } finally {
    isSubmitting.value = false
  }
}

const handleDeleteSession = async (session) => {
  const confirmed = await confirmStore.ask({
    title: 'Hapus Sesi Ujian',
    message: `Apakah Anda yakin ingin menghapus sesi "${session.name} (${session.session_code})"? Tindakan ini tidak dapat dibatalkan jika sesi sudah digunakan dalam jadwal ujian.`,
    confirmText: 'Hapus Sesi',
    confirmVariant: 'danger'
  })

  if (!confirmed) return

  try {
    await examCenterApi.deleteSession(session.id)
    toastStore.success('Sesi Terhapus', `Sesi waktu ${session.name} berhasil dihapus.`)
    await fetchSessions()
  } catch (err) {
    console.error('Gagal menghapus sesi ujian:', err)
    toastStore.error('Gagal Menghapus', err.response?.data?.message || 'Sesi ini mungkin sedang digunakan dalam jadwal ujian aktif.')
  }
}
</script>

<template>
  <AdminLayout>
    <div class="space-y-5">

      <!-- Header & Aksi Utama -->
      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pb-2 border-b border-brand-border">
        <div>
          <h2 class="text-xl font-bold text-brand-dark">Master Sesi Ujian</h2>
          <p class="text-xs text-brand-muted mt-0.5">
            Daftar shift dan rentang jam pelaksanaan ujian harian untuk pengaturan jadwal CBT.
          </p>
        </div>
        <div>
          <button
            @click="openCreateModal"
            class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark transition-colors shadow-xs cursor-pointer"
          >
            <Plus class="w-3.5 h-3.5" />
            <span>Tambah Sesi Baru</span>
          </button>
        </div>
      </div>

      <!-- Ringkasan Statistik -->
      <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Total Sesi Waktu</span>
            <Clock class="w-4 h-4 text-brand-primary" />
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">{{ statsSummary.total }} Sesi</p>
        </div>

        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Rentang Jam Operasional</span>
            <CalendarCheck class="w-4 h-4 text-brand-goldDark" />
          </div>
          <p class="text-base font-bold text-brand-dark mt-1">{{ statsSummary.timeRange }}</p>
        </div>

        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Status Terintegrasi</span>
            <CheckCircle2 class="w-4 h-4 text-emerald-600" />
          </div>
          <p class="text-xs font-medium text-brand-muted mt-2">Terhubung ke Alokasi Meja & Kartu Ujian</p>
        </div>
      </div>

      <!-- Container DataTable Sesi -->
      <div class="bg-brand-surface rounded-lg border border-brand-border overflow-hidden shadow-xs">
        
        <!-- Toolbar: Baris per halaman & Pencarian -->
        <div class="p-3.5 border-b border-brand-border flex flex-col sm:flex-row sm:items-center justify-between gap-3 bg-brand-cream/30 text-xs">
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

          <div class="relative w-full sm:w-72">
            <span class="absolute inset-y-0 left-0 flex items-center pl-2.5 text-brand-muted pointer-events-none">
              <Search class="w-3.5 h-3.5" />
            </span>
            <input 
              type="text" 
              v-model="searchQuery" 
              placeholder="Cari kode, nama sesi, atau jam..." 
              class="w-full pl-8 pr-3 py-1.5 rounded-md border border-brand-border bg-white text-xs text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary placeholder:text-brand-muted/70"
            >
          </div>
        </div>

        <!-- Tabel Data Sesi -->
        <div class="overflow-x-auto w-full">
          <table class="w-full text-left text-xs border-collapse min-w-[650px]">
            <thead class="bg-brand-cream/70 border-b border-brand-border text-brand-muted font-bold text-[11px] whitespace-nowrap">
              <tr>
                <th class="p-3 w-12 text-center">No</th>
                <th 
                  @click="handleSort('session_code')" 
                  class="p-3 w-36 cursor-pointer hover:bg-brand-cream transition-colors select-none"
                  title="Klik untuk mengurutkan kode sesi"
                >
                  <div class="flex items-center gap-1">
                    <span>Kode Sesi</span>
                    <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                  </div>
                </th>
                <th 
                  @click="handleSort('name')" 
                  class="p-3 cursor-pointer hover:bg-brand-cream transition-colors select-none"
                  title="Klik untuk mengurutkan nama sesi"
                >
                  <div class="flex items-center gap-1">
                    <span>Nama Sesi</span>
                    <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                  </div>
                </th>
                <th 
                  @click="handleSort('start_time')" 
                  class="p-3 w-48 cursor-pointer hover:bg-brand-cream transition-colors select-none"
                  title="Klik untuk mengurutkan jam pelaksanaan"
                >
                  <div class="flex items-center gap-1">
                    <span>Waktu Pelaksanaan</span>
                    <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                  </div>
                </th>
                <th class="p-3">Keterangan</th>
                <th class="p-3 text-right w-24">Aksi</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-brand-border">
              <tr v-if="isLoading">
                <td colspan="6" class="p-8 text-center text-brand-muted">
                  Memuat data sesi waktu...
                </td>
              </tr>
              <tr v-else-if="filteredSessions.length === 0">
                <td colspan="6" class="p-8 text-center text-brand-muted text-xs">
                  <span v-if="searchQuery">Tidak ada sesi ujian yang cocok dengan pencarian "{{ searchQuery }}".</span>
                  <span v-else>Belum ada data sesi ujian. Silakan daftarkan sesi baru.</span>
                </td>
              </tr>
              <tr 
                v-for="(session, idx) in paginatedSessions" 
                :key="session.id" 
                class="hover:bg-brand-cream/30 transition-colors whitespace-nowrap"
              >
                <td class="p-3 text-center font-mono text-brand-muted">
                  {{ ((currentPage - 1) * pageSize) + idx + 1 }}
                </td>
                <td class="p-3 font-mono font-bold text-brand-primary">
                  <span class="px-2 py-0.5 rounded bg-brand-cream border border-brand-border">
                    {{ session.session_code }}
                  </span>
                </td>
                <td class="p-3 font-semibold text-brand-dark">
                  {{ session.name }}
                </td>
                <td class="p-3 font-mono font-semibold text-brand-dark">
                  <span class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded bg-brand-cream border border-brand-border text-xs text-brand-dark">
                    <Clock class="w-3.5 h-3.5 text-brand-muted" />
                    <span>{{ session.start_time }} - {{ session.end_time }} WIB</span>
                  </span>
                </td>
                <td class="p-3 text-brand-muted">
                  {{ session.description || '-' }}
                </td>
                <td class="p-3 text-right">
                  <div class="inline-flex items-center gap-1 justify-end">
                    <button 
                      type="button" 
                      @click="openEditModal(session)" 
                      title="Edit Sesi"
                      class="p-1.5 rounded text-brand-primary hover:bg-brand-cream cursor-pointer transition-colors"
                    >
                      <Edit3 class="w-3.5 h-3.5" />
                    </button>
                    <button 
                      type="button" 
                      @click="handleDeleteSession(session)" 
                      title="Hapus Sesi"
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
            {{ filteredSessions.length === 0 
              ? 'Menampilkan 0 sesi' 
              : `Menampilkan ${((currentPage - 1) * pageSize) + 1} sampai ${Math.min(currentPage * pageSize, filteredSessions.length)} dari ${filteredSessions.length} sesi` 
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

    <!-- MODAL: Tambah / Edit Sesi Ujian -->
    <BaseModal
      :isOpen="isSessionModalOpen"
      :title="isEditingSession ? 'Ubah Data Sesi Waktu' : 'Tambah Sesi Waktu Baru'"
      subtitle="Master shift jam pelaksanaan ujian per hari"
      maxWidth="max-w-lg"
      @close="isSessionModalOpen = false"
    >
      <div v-if="modalError" class="mb-3.5 p-2.5 rounded-md bg-red-50 border border-red-200 text-red-800 text-xs flex items-center gap-2">
        <AlertCircle class="w-4 h-4 shrink-0 text-red-600" />
        <span>{{ modalError }}</span>
      </div>

      <form @submit.prevent="handleSaveSession" class="space-y-3.5 text-xs">
        <div>
          <label class="block font-semibold text-brand-dark mb-1">
            Nama Sesi <span class="text-red-500">*</span>
          </label>
          <input 
            type="text" 
            v-model="sessionFormData.name" 
            required 
            placeholder="Contoh: Sesi 1 (Pagi) / Sesi 2 (Siang)" 
            class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white focus:outline-none focus:ring-1 focus:ring-brand-primary"
          >
        </div>

        <div>
          <label class="block font-semibold text-brand-dark mb-1">
            Kode Sesi <span class="text-red-500">*</span>
          </label>
          <input 
            type="text" 
            v-model="sessionFormData.session_code" 
            required 
            placeholder="Contoh: SESI-1, SESI-2" 
            class="w-full px-3 py-1.5 rounded-md border border-brand-border uppercase font-mono bg-white focus:outline-none focus:ring-1 focus:ring-brand-primary"
          >
          <p class="text-[11px] text-brand-muted mt-1">Kode unik identifikasi sesi ujian.</p>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <div>
            <label class="block font-semibold text-brand-dark mb-1">
              Jam Mulai <span class="text-red-500">*</span>
            </label>
            <input 
              type="time" 
              v-model="sessionFormData.start_time" 
              required 
              class="w-full px-3 py-1.5 rounded-md border border-brand-border font-mono bg-white focus:outline-none focus:ring-1 focus:ring-brand-primary"
            >
          </div>

          <div>
            <label class="block font-semibold text-brand-dark mb-1">
              Jam Selesai <span class="text-red-500">*</span>
            </label>
            <input 
              type="time" 
              v-model="sessionFormData.end_time" 
              required 
              class="w-full px-3 py-1.5 rounded-md border border-brand-border font-mono bg-white focus:outline-none focus:ring-1 focus:ring-brand-primary"
            >
          </div>
        </div>

        <div>
          <label class="block font-semibold text-brand-dark mb-1">Deskripsi / Catatan Tambahan (Opsional)</label>
          <textarea 
            v-model="sessionFormData.description" 
            rows="2"
            placeholder="Contoh: Sesi utama pagi hari untuk kelas 7 dan 8" 
            class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white focus:outline-none focus:ring-1 focus:ring-brand-primary resize-none"
          ></textarea>
        </div>

        <div class="flex items-center justify-end gap-2 pt-3 border-t border-brand-border">
          <button 
            type="button" 
            @click="isSessionModalOpen = false" 
            class="px-3.5 py-1.5 rounded-md border border-brand-border text-xs font-semibold text-brand-dark hover:bg-brand-cream cursor-pointer"
          >
            Batal
          </button>
          <button 
            type="submit" 
            :disabled="isSubmitting"
            class="px-4 py-1.5 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark disabled:opacity-50 cursor-pointer shadow-xs inline-flex items-center gap-2"
          >
            <span>{{ isSubmitting ? 'Menyimpan...' : (isEditingSession ? 'Simpan Perubahan' : 'Tambah Sesi') }}</span>
          </button>
        </div>
      </form>
    </BaseModal>

  </AdminLayout>
</template>

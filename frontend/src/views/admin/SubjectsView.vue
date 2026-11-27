<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import AdminLayout from '@/layouts/AdminLayout.vue'
import BaseModal from '@/components/common/BaseModal.vue'
import { academicApi } from '@/api/academic'
import { useToastStore } from '@/stores/toast'
import { useConfirmStore } from '@/stores/confirm'
import {
  BookOpen,
  Plus,
  Search,
  ArrowUpDown,
  Edit3,
  Trash2,
  AlertCircle
} from 'lucide-vue-next'

const toastStore = useToastStore()
const confirmStore = useConfirmStore()

// State Data Mata Pelajaran
const isLoading = ref(false)
const subjects = ref([])

// DataTable State
const subjectsSearch = ref('')
const subjectsPage = ref(1)
const subjectsPageSize = ref(10)
const subjectsSortCol = ref('code') // 'code', 'name'
const subjectsSortDir = ref('asc')

const fetchSubjects = async () => {
  isLoading.value = true
  try {
    const res = await academicApi.getSubjects()
    subjects.value = res.data.data || []
  } catch (err) {
    toastStore.error('Gagal Memuat Mapel', err.response?.data?.message || 'Tidak dapat mengambil daftar mata pelajaran.')
  } finally {
    isLoading.value = false
  }
}

onMounted(() => {
  fetchSubjects()
})

const filteredSubjects = computed(() => {
  let list = subjects.value.filter(item => {
    const q = subjectsSearch.value.toLowerCase().trim()
    if (!q) return true
    return (
      item.code.toLowerCase().includes(q) ||
      item.name.toLowerCase().includes(q)
    )
  })

  list.sort((a, b) => {
    let valA = ''
    let valB = ''
    if (subjectsSortCol.value === 'code') {
      valA = a.code.toLowerCase()
      valB = b.code.toLowerCase()
    } else if (subjectsSortCol.value === 'name') {
      valA = a.name.toLowerCase()
      valB = b.name.toLowerCase()
    }

    if (valA < valB) return subjectsSortDir.value === 'asc' ? -1 : 1
    if (valA > valB) return subjectsSortDir.value === 'asc' ? 1 : -1
    return 0
  })

  return list
})

const totalSubjectsCount = computed(() => filteredSubjects.value.length)
const totalSubjectsPages = computed(() => Math.ceil(totalSubjectsCount.value / subjectsPageSize.value) || 1)

const paginatedSubjects = computed(() => {
  const start = (subjectsPage.value - 1) * subjectsPageSize.value
  return filteredSubjects.value.slice(start, start + subjectsPageSize.value)
})

const handleSortSubjects = (col) => {
  if (subjectsSortCol.value === col) {
    subjectsSortDir.value = subjectsSortDir.value === 'asc' ? 'desc' : 'asc'
  } else {
    subjectsSortCol.value = col
    subjectsSortDir.value = 'asc'
  }
}

watch([subjectsSearch, subjectsPageSize], () => {
  subjectsPage.value = 1
})

// Modal Tambah / Edit Mapel
const isSubjectModalOpen = ref(false)
const isEditingSubject = ref(false)
const currentSubjectId = ref('')
const isSubmittingSubject = ref(false)
const subjectModalError = ref('')
const subjectFormData = ref({
  code: '',
  name: ''
})

const openCreateSubjectModal = () => {
  isEditingSubject.value = false
  currentSubjectId.value = ''
  subjectModalError.value = ''
  subjectFormData.value = {
    code: '',
    name: ''
  }
  isSubjectModalOpen.value = true
}

const openEditSubjectModal = (subj) => {
  isEditingSubject.value = true
  currentSubjectId.value = subj.id
  subjectModalError.value = ''
  subjectFormData.value = {
    code: subj.code,
    name: subj.name
  }
  isSubjectModalOpen.value = true
}

const handleSaveSubject = async () => {
  subjectModalError.value = ''
  isSubmittingSubject.value = true
  try {
    if (isEditingSubject.value) {
      await academicApi.updateSubject(currentSubjectId.value, subjectFormData.value)
      toastStore.success('Mata Pelajaran Diperbarui', `Mata pelajaran ${subjectFormData.value.name} berhasil disimpan.`)
    } else {
      await academicApi.createSubject(subjectFormData.value)
      toastStore.success('Mata Pelajaran Ditambahkan', `Mata pelajaran ${subjectFormData.value.name} berhasil didaftarkan.`)
    }
    isSubjectModalOpen.value = false
    await fetchSubjects()
  } catch (err) {
    subjectModalError.value = err.response?.data?.message || 'Gagal menyimpan data mata pelajaran.'
  } finally {
    isSubmittingSubject.value = false
  }
}

const openDeleteSubjectModal = async (subj) => {
  const confirmed = await confirmStore.ask({
    title: 'Konfirmasi Penghapusan Mapel',
    message: `Mata Pelajaran "${subj.name} (${subj.code})" akan dihapus permanen dari sistem dan tidak dapat dipulihkan.`,
    type: 'danger',
    confirmText: 'Hapus Mapel',
    cancelText: 'Batal'
  })
  if (!confirmed) return

  try {
    await academicApi.deleteSubject(subj.id)
    toastStore.info('Mata Pelajaran Dihapus', `${subj.name} telah berhasil dihapus dari sistem.`)
    await fetchSubjects()
  } catch (err) {
    toastStore.error('Gagal Menghapus', err.response?.data?.message || 'Terjadi galat saat memproses penghapusan.')
  }
}
</script>

<template>
  <AdminLayout>
    <div class="space-y-6">

      <!-- Header Halaman Mata Pelajaran -->
      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pb-2 border-b border-brand-border">
        <div>
          <h2 class="text-xl font-bold text-brand-dark">Mata Pelajaran (Mapel)</h2>
          <p class="text-xs text-brand-muted mt-0.5">
            Kelola master mata pelajaran kurikulum yang digunakan untuk bank soal dan penyelenggaraan ujian CBT.
          </p>
        </div>
        <div class="flex items-center gap-2">
          <button 
            type="button" 
            @click="openCreateSubjectModal"
            class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-dark transition-colors cursor-pointer shadow-xs"
          >
            <Plus class="w-3.5 h-3.5" />
            <span>Tambah Mapel Baru</span>
          </button>
        </div>
      </div>

      <!-- Ringkasan Statistik -->
      <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Total Mata Pelajaran</span>
            <BookOpen class="w-4 h-4 text-brand-primary" />
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">{{ subjects.length }} Mapel</p>
        </div>
        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Kurikulum SMP</span>
            <span class="text-[11px] font-bold text-emerald-700 bg-emerald-50 px-2 py-0.5 rounded border border-emerald-200">Fase D</span>
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">Kelas 7, 8, 9</p>
        </div>
        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Status Terintegrasi</span>
            <span class="w-2 h-2 rounded-full bg-emerald-500"></span>
          </div>
          <p class="text-xs font-medium text-brand-muted mt-2">Terhubung ke Bank Soal & Jadwal Ujian CBT</p>
        </div>
      </div>

      <!-- Container DataTable Mapel -->
      <div class="bg-brand-surface rounded-lg border border-brand-border overflow-hidden shadow-xs">
        
        <!-- Toolbar: Baris per halaman & Pencarian -->
        <div class="p-3.5 border-b border-brand-border flex flex-col sm:flex-row sm:items-center justify-between gap-3 bg-brand-cream/30 text-xs">
          <div class="flex items-center gap-1.5 text-brand-muted">
            <span>Baris per halaman:</span>
            <select 
              v-model.number="subjectsPageSize" 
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
              v-model="subjectsSearch" 
              placeholder="Cari kode atau nama mapel..." 
              class="w-full pl-8 pr-3 py-1.5 rounded-md border border-brand-border bg-white text-xs text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary placeholder:text-brand-muted/70"
            >
          </div>
        </div>

        <!-- Tabel Data Mapel -->
        <div class="overflow-x-auto w-full">
          <table class="w-full text-left text-xs border-collapse min-w-[620px]">
            <thead class="bg-brand-cream/70 border-b border-brand-border text-brand-muted font-bold text-[11px] whitespace-nowrap">
              <tr>
                <th class="p-3 w-12 text-center">No</th>
                <th 
                  @click="handleSortSubjects('code')" 
                  class="p-3 w-40 cursor-pointer hover:bg-brand-cream transition-colors select-none"
                  title="Klik untuk mengurutkan kode mapel"
                >
                  <div class="flex items-center gap-1">
                    <span>Kode Mapel</span>
                    <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                  </div>
                </th>
                <th 
                  @click="handleSortSubjects('name')" 
                  class="p-3 cursor-pointer hover:bg-brand-cream transition-colors select-none"
                  title="Klik untuk mengurutkan nama mapel"
                >
                  <div class="flex items-center gap-1">
                    <span>Nama Mata Pelajaran</span>
                    <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                  </div>
                </th>
                <th class="p-3">Tingkat Kurikulum</th>
                <th class="p-3 text-right">Aksi</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-brand-border">
              <tr v-if="isLoading">
                <td colspan="5" class="p-8 text-center text-brand-muted">
                  Memuat data mata pelajaran...
                </td>
              </tr>
              <tr v-else-if="filteredSubjects.length === 0">
                <td colspan="5" class="p-8 text-center text-brand-muted text-xs">
                  <span v-if="subjectsSearch">Tidak ada mata pelajaran yang cocok dengan pencarian "{{ subjectsSearch }}".</span>
                  <span v-else>Belum ada data mata pelajaran. Silakan tambahkan mata pelajaran baru.</span>
                </td>
              </tr>
              <tr 
                v-for="(subj, idx) in paginatedSubjects" 
                :key="subj.id" 
                class="hover:bg-brand-cream/30 transition-colors whitespace-nowrap"
              >
                <td class="p-3 text-center font-mono text-brand-muted">
                  {{ ((subjectsPage - 1) * subjectsPageSize) + idx + 1 }}
                </td>
                <td class="p-3 font-mono font-bold text-brand-primary">{{ subj.code }}</td>
                <td class="p-3 font-semibold text-brand-dark">{{ subj.name }}</td>
                <td class="p-3">
                  <span class="px-2 py-0.5 rounded text-[10px] font-semibold bg-emerald-50 text-emerald-800 border border-emerald-200">
                    Fase D (SMP)
                  </span>
                </td>
                <td class="p-3 text-right">
                  <div class="inline-flex items-center gap-1 justify-end">
                    <button 
                      type="button" 
                      @click="openEditSubjectModal(subj)" 
                      title="Edit Mata Pelajaran"
                      class="p-1.5 rounded text-brand-primary hover:bg-brand-cream cursor-pointer transition-colors"
                    >
                      <Edit3 class="w-3.5 h-3.5" />
                    </button>
                    <button 
                      type="button" 
                      @click="openDeleteSubjectModal(subj)" 
                      title="Hapus Mata Pelajaran"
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
            {{ totalSubjectsCount === 0 
              ? 'Menampilkan 0 mata pelajaran' 
              : `Menampilkan ${((subjectsPage - 1) * subjectsPageSize) + 1} sampai ${Math.min(subjectsPage * subjectsPageSize, totalSubjectsCount)} dari ${totalSubjectsCount} mata pelajaran` 
            }}
          </p>

          <div v-if="totalSubjectsPages > 1" class="flex items-center gap-1">
            <button 
              type="button" 
              @click="subjectsPage--" 
              :disabled="subjectsPage <= 1"
              class="px-2.5 py-1 rounded border border-brand-border bg-white text-xs disabled:opacity-50 cursor-pointer"
            >
              Sebelumnya
            </button>
            <button 
              v-for="p in totalSubjectsPages" 
              :key="p" 
              type="button" 
              @click="subjectsPage = p" 
              :class="[
                'px-2.5 py-1 rounded text-xs font-semibold cursor-pointer',
                subjectsPage === p ? 'bg-brand-primary text-white font-bold' : 'border border-brand-border bg-white text-brand-dark hover:bg-brand-cream'
              ]"
            >
              {{ p }}
            </button>
            <button 
              type="button" 
              @click="subjectsPage++" 
              :disabled="subjectsPage >= totalSubjectsPages"
              class="px-2.5 py-1 rounded border border-brand-border bg-white text-xs disabled:opacity-50 cursor-pointer"
            >
              Selanjutnya
            </button>
          </div>
        </div>

      </div>

    </div>

    <!-- MODAL: Tambah / Edit Mata Pelajaran -->
    <BaseModal
      :isOpen="isSubjectModalOpen"
      :title="isEditingSubject ? 'Edit Mata Pelajaran' : 'Tambah Mata Pelajaran Baru'"
      subtitle="Master mata pelajaran untuk bank soal dan asesmen"
      maxWidth="max-w-md"
      @close="isSubjectModalOpen = false"
    >
      <div v-if="subjectModalError" class="mb-3.5 p-2.5 rounded-md bg-red-50 border border-red-200 text-red-800 text-xs flex items-center gap-2">
        <AlertCircle class="w-4 h-4 shrink-0 text-red-600" />
        <span>{{ subjectModalError }}</span>
      </div>

      <form @submit.prevent="handleSaveSubject" class="space-y-3.5 text-xs">
        <div>
          <label class="block font-semibold text-brand-dark mb-1">Kode Mata Pelajaran *</label>
          <input 
            type="text" 
            v-model="subjectFormData.code" 
            required 
            placeholder="Contoh: MAT, IPA, BIND, BING" 
            class="w-full px-3 py-1.5 rounded-md border border-brand-border uppercase font-mono bg-white focus:outline-none focus:ring-1 focus:ring-brand-primary"
          >
          <p class="text-[11px] text-brand-muted mt-1">Kode unik singkatan mapel (otomatis huruf kapital).</p>
        </div>

        <div>
          <label class="block font-semibold text-brand-dark mb-1">Nama Mata Pelajaran *</label>
          <input 
            type="text" 
            v-model="subjectFormData.name" 
            required 
            placeholder="Contoh: Matematika, Ilmu Pengetahuan Alam" 
            class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white focus:outline-none focus:ring-1 focus:ring-brand-primary"
          >
        </div>

        <div class="flex items-center justify-end gap-2 pt-3 border-t border-brand-border">
          <button 
            type="button" 
            @click="isSubjectModalOpen = false" 
            class="px-3.5 py-1.5 rounded-md border border-brand-border text-xs font-semibold text-brand-dark hover:bg-brand-cream cursor-pointer"
          >
            Batal
          </button>
          <button 
            type="submit" 
            :disabled="isSubmittingSubject"
            class="px-4 py-1.5 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-dark disabled:opacity-50 cursor-pointer shadow-xs inline-flex items-center gap-2"
          >
            <span>{{ isSubmittingSubject ? 'Menyimpan...' : (isEditingSubject ? 'Simpan Perubahan' : 'Tambah Mapel') }}</span>
          </button>
        </div>
      </form>
    </BaseModal>

  </AdminLayout>
</template>

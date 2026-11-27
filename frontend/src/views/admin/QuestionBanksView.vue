<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import AdminLayout from '@/layouts/AdminLayout.vue'
import TeacherLayout from '@/layouts/TeacherLayout.vue'
import { assessmentApi } from '@/api/assessment'
import { academicApi } from '@/api/academic'
import { useAuthStore } from '@/stores/auth'
import { useToastStore } from '@/stores/toast'
import { useConfirmStore } from '@/stores/confirm'
import BaseModal from '@/components/common/BaseModal.vue'
import { renderMathAndText } from '@/utils/mathRenderer'
import {
  FileQuestion,
  Plus,
  Search,
  ArrowUpDown,
  Edit3,
  Trash2,
  BookOpen,
  Layers,
  CheckCircle2,
  Table as TableIcon,
  LayoutGrid,
  FileText,
  Lock,
  Unlock
} from 'lucide-vue-next'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const toastStore = useToastStore()
const confirmStore = useConfirmStore()

// Dynamic Layout & Role Portal
const isTeacherPortal = computed(() => {
  return route.path.startsWith('/teacher') || (authStore.isTeacher && !authStore.isSuperAdmin)
})

const activeLayout = computed(() => {
  return isTeacherPortal.value ? TeacherLayout : AdminLayout
})

// State Data Utama
const isLoading = ref(false)
const questionBanks = ref([])
const subjects = ref([])
const classes = ref([])
const teachers = ref([])

// Tampilan: 'table' atau 'cards'
const viewMode = ref('table')

// Filter, Pencarian, & Pagination
const selectedClass = ref('all')
const searchQuery = ref('')
const currentPage = ref(1)
const pageSize = ref(10)
const sortColumn = ref('title')
const sortDirection = ref('asc')

// State Modal Bank Soal
const showBankModal = ref(false)
const isSavingBank = ref(false)
const bankModalMode = ref('create') // 'create' | 'edit'
const bankForm = ref({
  id: '',
  title: '',
  subject_id: '',
  class_id: '',
  teacher_id: '',
  description: ''
})

const navigateToDetail = (bankId) => {
  if (isTeacherPortal.value) {
    router.push(`/teacher/question-banks/${bankId}`)
  } else {
    router.push(`/admin/question-banks/${bankId}`)
  }
}

// Mengambil master data dan daftar bank soal
const fetchInitialData = async () => {
  isLoading.value = true
  try {
    const [subRes, teachRes, qbRes, clRes] = await Promise.all([
      academicApi.getSubjects(),
      academicApi.getTeachers(),
      assessmentApi.getQuestionBanks(),
      academicApi.getClasses({ limit: 100 })
    ])

    subjects.value = Array.isArray(subRes.data?.data) ? subRes.data.data : (subRes.data?.data?.items || [])
    teachers.value = Array.isArray(teachRes.data?.data) ? teachRes.data.data : (teachRes.data?.data?.items || [])
    questionBanks.value = Array.isArray(qbRes.data?.data) ? qbRes.data.data : []
    classes.value = Array.isArray(clRes.data?.data) ? clRes.data.data : (clRes.data?.data?.items || [])
  } catch (err) {
    console.error('Gagal memuat data bank soal:', err)
    toastStore.error('Gagal Memuat Data', 'Terjadi kesalahan saat memuat data bank soal.')
  } finally {
    isLoading.value = false
  }
}

onMounted(() => {
  fetchInitialData()
})

// Ringkasan Statistik Cepat
const statsSummary = computed(() => {
  const total = questionBanks.value.length
  const totalQuestions = questionBanks.value.reduce((acc, b) => acc + (b.question_count || 0), 0)
  const coveredSubjectIds = new Set(questionBanks.value.map(b => b.subject_id))
  const schoolSharedBanks = questionBanks.value.filter(b => !b.teacher_id).length
  return {
    total,
    totalQuestions,
    totalSubjects: coveredSubjectIds.size,
    schoolSharedBanks
  }
})

// Penyaringan dan Pengurutan Data Bank Soal
const filteredBanks = computed(() => {
  let list = questionBanks.value.filter(item => {
    const matchesClass = selectedClass.value === 'all' || item.class_id === selectedClass.value

    const q = searchQuery.value.toLowerCase().trim()
    const matchesSearch = !q ||
      item.title.toLowerCase().includes(q) ||
      (item.description && item.description.toLowerCase().includes(q)) ||
      (item.subject_name && item.subject_name.toLowerCase().includes(q)) ||
      (item.subject_code && item.subject_code.toLowerCase().includes(q)) ||
      (item.class_name && item.class_name.toLowerCase().includes(q)) ||
      (item.teacher_name && item.teacher_name.toLowerCase().includes(q))

    return matchesClass && matchesSearch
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

// Pagination
const totalPages = computed(() => {
  return Math.ceil(filteredBanks.value.length / pageSize.value) || 1
})

const paginatedBanks = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  return filteredBanks.value.slice(start, start + pageSize.value)
})

const handleSort = (col) => {
  if (sortColumn.value === col) {
    sortDirection.value = sortDirection.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortColumn.value = col
    sortDirection.value = 'asc'
  }
}

// Format Tanggal
const formatDate = (dateStr) => {
  if (!dateStr) return '-'
  const d = new Date(dateStr)
  return d.toLocaleDateString('id-ID', {
    day: 'numeric',
    month: 'short',
    year: 'numeric'
  })
}

// Buka Modal Tambah
const openCreateModal = () => {
  bankModalMode.value = 'create'
  bankForm.value = {
    id: '',
    title: '',
    subject_id: subjects.value[0]?.id || '',
    class_id: '',
    teacher_id: isTeacherPortal.value ? (authStore.user?.teacher_profile?.id || '') : '',
    description: ''
  }
  showBankModal.value = true
}

// Buka Modal Edit
const openEditModal = (bank) => {
  bankModalMode.value = 'edit'
  bankForm.value = {
    id: bank.id,
    title: bank.title,
    subject_id: bank.subject_id,
    class_id: bank.class_id || '',
    teacher_id: bank.teacher_id || '',
    description: bank.description || ''
  }
  showBankModal.value = true
}

// Simpan Bank Soal (Create / Update)
const handleSaveBank = async () => {
  if (!bankForm.value.subject_id || !bankForm.value.title.trim()) {
    toastStore.error('Validasi Gagal', 'Mata pelajaran dan judul bank soal wajib diisi.')
    return
  }

  isSavingBank.value = true
  try {
    const teacherIdPayload = isTeacherPortal.value
      ? (authStore.user?.teacher_profile?.id || null)
      : (bankForm.value.teacher_id ? bankForm.value.teacher_id : null)

    const payload = {
      subject_id: bankForm.value.subject_id,
      class_id: bankForm.value.class_id ? bankForm.value.class_id : null,
      teacher_id: teacherIdPayload,
      title: bankForm.value.title.trim(),
      description: bankForm.value.description ? bankForm.value.description.trim() : null
    }

    if (bankModalMode.value === 'create') {
      const res = await assessmentApi.createQuestionBank(payload)
      toastStore.success('Bank Soal Dibuat', 'Bank soal baru berhasil ditambahkan.')
      if (res.data?.data) {
        questionBanks.value.unshift(res.data.data)
      } else {
        await refreshBanks()
      }
    } else {
      const res = await assessmentApi.updateQuestionBank(bankForm.value.id, payload)
      toastStore.success('Bank Soal Diperbarui', 'Data bank soal berhasil diperbarui.')
      const idx = questionBanks.value.findIndex(b => b.id === bankForm.value.id)
      if (idx !== -1 && res.data?.data) {
        questionBanks.value[idx] = res.data.data
      } else {
        await refreshBanks()
      }
    }

    showBankModal.value = false
  } catch (err) {
    const msg = err.response?.data?.message || err.message || 'Gagal menyimpan bank soal'
    toastStore.error('Gagal Menyimpan', msg)
  } finally {
    isSavingBank.value = false
  }
}

// Konfirmasi & Hapus Bank Soal
const handleDeleteBank = async (bank) => {
  const confirmed = await confirmStore.ask({
    title: 'Hapus Bank Soal',
    message: `Bank soal "${bank.title}" akan dihapus secara permanen beserta seluruh butir pertanyaan di dalamnya. Tindakan ini tidak dapat dibatalkan.`,
    confirmText: 'Hapus Bank Soal',
    confirmVariant: 'danger'
  })
  if (!confirmed) return

  try {
    await assessmentApi.deleteQuestionBank(bank.id)
    questionBanks.value = questionBanks.value.filter(b => b.id !== bank.id)
    toastStore.success('Bank Soal Dihapus', `Bank soal "${bank.title}" berhasil dihapus.`)
  } catch (err) {
    const msg = err.response?.data?.message || err.message || 'Gagal menghapus bank soal'
    toastStore.error('Gagal Menghapus', msg)
  }
}

// Refresh Daftar Bank Soal
const refreshBanks = async () => {
  try {
    const res = await assessmentApi.getQuestionBanks()
    questionBanks.value = Array.isArray(res.data?.data) ? res.data.data : []
  } catch (err) {
    console.error('Gagal memuat ulang bank soal:', err)
  }
}

// Helper unduh blob berkas
const downloadBlob = (blob, filename) => {
  const url = window.URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  document.body.appendChild(a)
  a.click()
  window.URL.revokeObjectURL(url)
  document.body.removeChild(a)
}

// Ekspor bank soal terpilih ke Word (.docx)
const isExportingId = ref(null)
const handleExportBank = async (bank) => {
  isExportingId.value = bank.id
  try {
    const res = await assessmentApi.exportQuestionBank(bank.id)
    const blob = new Blob([res.data], {
      type: 'application/vnd.openxmlformats-officedocument.wordprocessingml.document'
    })
    const safeTitle = (bank.title || 'bank_soal').replace(/[^a-zA-Z0-9_\-]+/g, '_')
    downloadBlob(blob, `bank_soal_${safeTitle}.docx`)
    toastStore.success('Ekspor Berhasil', `Bank soal "${bank.title}" berhasil diekspor ke dokumen Word (.docx).`)
  } catch (err) {
    toastStore.error('Gagal Mengekspor', 'Terjadi kesalahan saat mengekspor bank soal.')
  } finally {
    isExportingId.value = null
  }
}

// Toggle Status Bank Soal (Draft <-> Rilis)
const isTogglingStatus = ref({})
const handleToggleStatus = async (bank) => {
  if (bank.is_locked) {
    toastStore.warning(
      'Bank Soal Terkunci',
      'Bank soal ini sedang ditautkan pada jadwal ujian aktif/selesai sehingga statusnya tidak dapat diubah ke draft.'
    )
    return
  }

  const nextStatus = bank.status === 'rilis' ? 'draft' : 'rilis'
  const actionLabel = nextStatus === 'rilis' ? 'Rilis Bank Soal' : 'Kembalikan ke Draft'
  const message = nextStatus === 'rilis'
    ? `Rilis bank soal "${bank.title}" agar siap ditautkan ke jadwal ujian sekolah?`
    : `Kembalikan bank soal "${bank.title}" ke status Draft? Bank soal tidak akan muncul pada pilihan jadwal ujian.`

  const confirmed = await confirmStore.ask({
    title: actionLabel,
    message,
    confirmText: actionLabel,
    confirmVariant: nextStatus === 'rilis' ? 'primary' : 'warning'
  })
  if (!confirmed) return

  isTogglingStatus.value[bank.id] = true
  try {
    await assessmentApi.updateQuestionBankStatus(bank.id, nextStatus)
    bank.status = nextStatus
    toastStore.success('Status Diperbarui', `Bank soal kini berstatus ${nextStatus.toUpperCase()}.`)
  } catch (err) {
    toastStore.error('Gagal Mengubah Status', err.response?.data?.message || 'Terjadi kesalahan sistem saat mengubah status.')
  } finally {
    isTogglingStatus.value[bank.id] = false
  }
}
</script>

<template>
  <component :is="activeLayout">
    <div class="space-y-5">

      <!-- Header & Aksi Utama -->
      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pb-2 border-b border-brand-border">
        <div>
          <h2 class="text-xl font-bold text-brand-dark">
            {{ isTeacherPortal ? 'Bank Soal Saya' : 'Bank Soal Terpusat' }}
          </h2>
          <p class="text-xs text-brand-muted mt-0.5">
            {{ isTeacherPortal
              ? 'Kelola butir pertanyaan, stimulus multimedia, dan kunci jawaban untuk mata pelajaran yang Anda ampu.'
              : 'Repositori butir pertanyaan, stimulus multimedia, dan kunci jawaban per mata pelajaran.' }}
          </p>
        </div>
        <div class="flex items-center gap-2">
          <button
            @click="openCreateModal"
            class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark transition-colors shadow-xs cursor-pointer"
          >
            <Plus class="w-3.5 h-3.5" />
            <span>Buat Bank Soal Baru</span>
          </button>
        </div>
      </div>

      <!-- Ringkasan Statistik Cepat -->
      <div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Total Bank Soal</span>
            <FileQuestion class="w-4 h-4 text-brand-primary" />
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">{{ statsSummary.total }}</p>
        </div>

        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Total Soal Terhimpun</span>
            <Layers class="w-4 h-4 text-brand-goldDark" />
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">{{ statsSummary.totalQuestions }}</p>
        </div>

        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Mata Pelajaran</span>
            <BookOpen class="w-4 h-4 text-brand-primary" />
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">{{ statsSummary.totalSubjects }}</p>
        </div>

        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Bank Soal Sekolah</span>
            <CheckCircle2 class="w-4 h-4 text-emerald-600" />
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">{{ statsSummary.schoolSharedBanks }}</p>
        </div>
      </div>

      <!-- Container DataTable / Card View -->
      <div class="bg-brand-surface rounded-lg border border-brand-border overflow-hidden shadow-xs">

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

            <!-- Filter Kelas / Rombel (Dropdown) -->
            <div class="flex items-center gap-1.5 text-brand-muted">
              <span>Kelas:</span>
              <select
                v-model="selectedClass"
                @change="currentPage = 1"
                class="px-2 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
              >
                <option value="all">Semua Kelas</option>
                <option v-for="cls in classes" :key="cls.id" :value="cls.id">
                  Kelas {{ cls.name }}
                </option>
              </select>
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
                placeholder="Cari judul bank soal, mapel, guru..."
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

        <!-- TAMPILAN 1: DATATABLE -->
        <div v-if="viewMode === 'table'" class="overflow-x-auto w-full">
          <table class="min-w-[840px] w-full text-left text-xs border-collapse">
            <thead class="bg-brand-cream/70 border-b border-brand-border text-brand-muted text-[11px] font-bold">
              <tr>
                <th @click="handleSort('title')" class="p-3 cursor-pointer select-none hover:text-brand-dark transition-colors">
                  <div class="flex items-center gap-1 whitespace-nowrap">
                    <span>Judul Bank Soal</span>
                    <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                  </div>
                </th>
                <th @click="handleSort('subject_name')" class="p-3 cursor-pointer select-none hover:text-brand-dark transition-colors">
                  <div class="flex items-center gap-1 whitespace-nowrap">
                    <span>Mata Pelajaran</span>
                    <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                  </div>
                </th>
                <th @click="handleSort('class_name')" class="p-3 cursor-pointer select-none hover:text-brand-dark transition-colors">
                  <div class="flex items-center gap-1 whitespace-nowrap">
                    <span>Target Kelas</span>
                    <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                  </div>
                </th>
                <th @click="handleSort('teacher_name')" class="p-3 cursor-pointer select-none hover:text-brand-dark transition-colors">
                  <div class="flex items-center gap-1 whitespace-nowrap">
                    <span>Penyusun / Guru</span>
                    <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                  </div>
                </th>
                <th class="p-3 whitespace-nowrap text-center">Status & Akses</th>
                <th class="p-3 whitespace-nowrap text-center">Butir Pertanyaan</th>
                <th @click="handleSort('created_at')" class="p-3 cursor-pointer select-none hover:text-brand-dark transition-colors">
                  <div class="flex items-center gap-1 whitespace-nowrap">
                    <span>Tanggal Dibuat</span>
                    <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                  </div>
                </th>
                <th class="p-3 text-right whitespace-nowrap">Aksi</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-brand-border">
              <tr v-if="isLoading">
                <td colspan="8" class="p-8 text-center text-brand-muted">
                  Memuat data bank soal...
                </td>
              </tr>
              <tr v-else-if="paginatedBanks.length === 0">
                <td colspan="8" class="p-8 text-center text-brand-muted">
                  Tidak ada bank soal yang sesuai dengan kriteria filter atau pencarian.
                </td>
              </tr>
              <tr
                v-for="bank in paginatedBanks"
                :key="bank.id"
                class="hover:bg-brand-cream/30 transition-colors"
              >
                <!-- Kolom Judul & Deskripsi -->
                <td class="p-3">
                  <p
                    @click="navigateToDetail(bank.id)"
                    dir="auto"
                    class="font-bold text-brand-dark hover:text-brand-primary transition-colors cursor-pointer"
                    v-html="renderMathAndText(bank.title)"
                  >
                  </p>
                  <div
                    v-if="bank.description"
                    dir="auto"
                    class="text-[10px] text-brand-muted line-clamp-1 mt-0.5"
                    v-html="renderMathAndText(bank.description)"
                  ></div>
                  <span v-else class="text-[10px] text-brand-muted line-clamp-1">
                    Tidak ada deskripsi tambahan.
                  </span>
                </td>

                <!-- Kolom Mata Pelajaran -->
                <td class="p-3 whitespace-nowrap">
                  <span class="px-2 py-0.5 rounded bg-brand-sand text-brand-dark font-semibold text-[10px] border border-brand-border">
                    {{ bank.subject_name }} ({{ bank.subject_code }})
                  </span>
                </td>

                <!-- Kolom Target Kelas -->
                <td class="p-3 whitespace-nowrap">
                  <span
                    v-if="bank.class_name"
                    class="px-2 py-0.5 rounded bg-blue-50 text-blue-800 font-semibold text-[10px] border border-blue-200"
                  >
                    {{ bank.class_name }}
                  </span>
                  <span
                    v-else
                    class="px-2 py-0.5 rounded bg-brand-sand text-brand-muted font-medium text-[10px] border border-brand-border"
                  >
                    Semua Rombel
                  </span>
                </td>

                <!-- Kolom Guru Pengampu / Penyusun -->
                <td class="p-3 whitespace-nowrap">
                  <p v-if="bank.teacher_name" class="font-medium text-brand-dark">
                    {{ bank.teacher_name }}
                  </p>
                  <span v-else class="text-[11px] text-brand-muted italic">
                    Terpusat (Sekolah)
                  </span>
                </td>

                <!-- Kolom Status & Akses -->
                <td class="p-3 whitespace-nowrap text-center">
                  <div class="inline-flex flex-col items-center gap-1">
                    <button
                      type="button"
                      @click="handleToggleStatus(bank)"
                      :disabled="bank.is_locked || isTogglingStatus[bank.id]"
                      class="inline-flex items-center gap-1 px-2 py-0.5 rounded text-[10px] font-bold border transition-colors cursor-pointer disabled:cursor-not-allowed"
                      :class="bank.status === 'rilis'
                        ? 'bg-emerald-50 text-emerald-800 border-emerald-200 hover:bg-emerald-100'
                        : 'bg-amber-50 text-amber-800 border-amber-200 hover:bg-amber-100'"
                      :title="bank.is_locked ? 'Bank soal terkunci oleh jadwal ujian resmi' : `Klik untuk mengubah status ke ${bank.status === 'rilis' ? 'Draft' : 'Rilis'}`"
                    >
                      <span class="w-1.5 h-1.5 rounded-full" :class="bank.status === 'rilis' ? 'bg-emerald-600' : 'bg-amber-600'"></span>
                      <span>{{ bank.status === 'rilis' ? 'Rilis' : 'Draft' }}</span>
                    </button>
                    <span
                      v-if="bank.is_locked"
                      class="inline-flex items-center gap-0.5 px-1.5 py-0.2 rounded text-[9px] font-bold bg-blue-50 text-blue-800 border border-blue-200"
                      title="Terkunci oleh jadwal ujian resmi"
                    >
                      <Lock class="w-2.5 h-2.5" />
                      <span>Terkunci</span>
                    </span>
                  </div>
                </td>

                <!-- Kolom Jumlah Butir Soal -->
                <td class="p-3 whitespace-nowrap text-center">
                  <button
                    @click="navigateToDetail(bank.id)"
                    class="inline-flex items-center gap-1.5 text-xs text-brand-primary hover:underline font-semibold cursor-pointer"
                    title="Buka Halaman Kelola Soal"
                  >
                    <Layers class="w-3.5 h-3.5" />
                    <span>{{ bank.question_count }} Soal</span>
                  </button>
                </td>

                <!-- Kolom Tanggal Dibuat -->
                <td class="p-3 whitespace-nowrap text-brand-muted text-[11px]">
                  {{ formatDate(bank.created_at) }}
                </td>

                <!-- Kolom Aksi -->
                <td class="p-3 text-right whitespace-nowrap">
                  <div class="inline-flex items-center justify-end gap-1">
                    <button
                      @click="navigateToDetail(bank.id)"
                      class="p-1.5 rounded hover:bg-brand-cream text-brand-primary transition-colors cursor-pointer"
                      title="Kelola Butir Soal"
                    >
                      <BookOpen class="w-3.5 h-3.5" />
                    </button>
                    <button
                      @click="handleExportBank(bank)"
                      :disabled="isExportingId === bank.id"
                      class="p-1.5 rounded hover:bg-brand-cream text-blue-700 transition-colors cursor-pointer disabled:opacity-40"
                      title="Ekspor Seluruh Butir Soal ke Word (.docx)"
                    >
                      <FileText class="w-3.5 h-3.5" />
                    </button>
                    <button
                      @click="openEditModal(bank)"
                      :disabled="bank.is_locked"
                      class="p-1.5 rounded hover:bg-brand-cream text-brand-muted hover:text-brand-dark transition-colors cursor-pointer disabled:opacity-40 disabled:cursor-not-allowed"
                      :title="bank.is_locked ? 'Bank soal terkunci (sedang digunakan ujian)' : 'Ubah Data Bank Soal'"
                    >
                      <Edit3 class="w-3.5 h-3.5" />
                    </button>
                    <button
                      @click="handleDeleteBank(bank)"
                      :disabled="bank.is_locked"
                      class="p-1.5 rounded hover:bg-red-50 text-red-600 transition-colors cursor-pointer disabled:opacity-40 disabled:cursor-not-allowed"
                      :title="bank.is_locked ? 'Bank soal terkunci (sedang digunakan ujian)' : 'Hapus Bank Soal'"
                    >
                      <Trash2 class="w-3.5 h-3.5" />
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- TAMPILAN 2: GRID KARTU -->
        <div v-else class="p-4 grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
          <div
            v-for="bank in paginatedBanks"
            :key="bank.id"
            class="bg-white rounded-lg border border-brand-border p-4 flex flex-col justify-between hover:shadow-md transition-shadow"
          >
            <div>
              <div class="flex items-start justify-between gap-2 mb-2">
                <span class="px-2 py-0.5 rounded bg-brand-sand text-brand-dark font-semibold text-[10px] border border-brand-border">
                  {{ bank.subject_name }} ({{ bank.subject_code }})
                </span>
                <div class="flex items-center gap-1">
                  <button
                    type="button"
                    @click="handleToggleStatus(bank)"
                    :disabled="bank.is_locked || isTogglingStatus[bank.id]"
                    class="px-2 py-0.5 rounded text-[10px] font-bold border transition-colors cursor-pointer disabled:cursor-not-allowed inline-flex items-center gap-1"
                    :class="bank.status === 'rilis'
                      ? 'bg-emerald-50 text-emerald-800 border-emerald-200 hover:bg-emerald-100'
                      : 'bg-amber-50 text-amber-800 border-amber-200 hover:bg-amber-100'"
                    :title="bank.is_locked ? 'Bank soal terkunci oleh jadwal ujian resmi' : `Klik untuk mengubah status`"
                  >
                    <span class="w-1.5 h-1.5 rounded-full" :class="bank.status === 'rilis' ? 'bg-emerald-600' : 'bg-amber-600'"></span>
                    <span>{{ bank.status === 'rilis' ? 'Rilis' : 'Draft' }}</span>
                  </button>
                  <span
                    v-if="bank.is_locked"
                    class="px-1.5 py-0.5 rounded text-[9px] font-bold bg-blue-50 text-blue-800 border border-blue-200 inline-flex items-center gap-0.5"
                    title="Terkunci oleh jadwal ujian resmi"
                  >
                    <Lock class="w-2.5 h-2.5" />
                    <span>Terkunci</span>
                  </span>
                </div>
              </div>

              <h4 class="font-bold text-sm text-brand-dark line-clamp-1" dir="auto" v-html="renderMathAndText(bank.title)"></h4>
              <div v-if="bank.description" class="text-xs text-brand-muted mt-2 line-clamp-2" dir="auto" v-html="renderMathAndText(bank.description)"></div>
              <p v-else class="text-xs text-brand-muted mt-2 line-clamp-2">
                Tidak ada deskripsi bank soal.
              </p>

              <div class="mt-3.5 pt-3 border-t border-brand-border/60 space-y-1.5 text-xs">
                <div class="flex items-center justify-between text-brand-muted">
                  <span>Jumlah Butir:</span>
                  <span class="font-medium text-brand-dark">{{ bank.question_count }} Soal</span>
                </div>
                <div class="flex items-center justify-between text-brand-muted">
                  <span>Target Kelas:</span>
                  <span class="font-medium text-brand-dark">{{ bank.class_name ? `${bank.class_name}` : 'Semua Rombel' }}</span>
                </div>
                <div class="flex items-center justify-between text-brand-muted">
                  <span>Penyusun:</span>
                  <span class="font-medium text-brand-dark">{{ bank.teacher_name || 'Terpusat (Sekolah)' }}</span>
                </div>
                <div class="flex items-center justify-between text-brand-muted">
                  <span>Tanggal Dibuat:</span>
                  <span class="font-medium text-brand-dark">{{ formatDate(bank.created_at) }}</span>
                </div>
              </div>
            </div>

            <!-- Aksi Kartu -->
            <div class="mt-4 pt-3 border-t border-brand-border flex items-center justify-between">
              <button
                @click="navigateToDetail(bank.id)"
                class="inline-flex items-center gap-1 text-xs font-semibold text-brand-primary hover:text-brand-primaryDark cursor-pointer"
              >
                <Layers class="w-3.5 h-3.5" />
                <span>Kelola Soal</span>
              </button>
              <div class="flex items-center gap-1">
                <button
                  @click="handleExportBank(bank)"
                  :disabled="isExportingId === bank.id"
                  class="p-1.5 rounded hover:bg-brand-cream text-blue-700 transition-colors cursor-pointer disabled:opacity-40"
                  title="Ekspor Seluruh Butir Soal ke Word (.docx)"
                >
                  <FileText class="w-3.5 h-3.5" />
                </button>
                <button
                  @click="openEditModal(bank)"
                  :disabled="bank.is_locked"
                  class="p-1.5 rounded hover:bg-brand-cream text-brand-muted hover:text-brand-dark transition-colors cursor-pointer disabled:opacity-40 disabled:cursor-not-allowed"
                  :title="bank.is_locked ? 'Bank soal terkunci (sedang digunakan ujian)' : 'Ubah Bank Soal'"
                >
                  <Edit3 class="w-3.5 h-3.5" />
                </button>
                <button
                  @click="handleDeleteBank(bank)"
                  :disabled="bank.is_locked"
                  class="p-1.5 rounded hover:bg-red-50 text-red-600 transition-colors cursor-pointer disabled:opacity-40 disabled:cursor-not-allowed"
                  :title="bank.is_locked ? 'Bank soal terkunci (sedang digunakan ujian)' : 'Hapus Bank Soal'"
                >
                  <Trash2 class="w-3.5 h-3.5" />
                </button>
              </div>
            </div>
          </div>
        </div>

        <!-- Footer Pagination -->
        <div class="p-3.5 border-t border-brand-border bg-brand-cream/30 flex flex-col sm:flex-row items-center justify-between gap-2 text-xs">
          <p class="text-brand-muted">
            Menampilkan {{ filteredBanks.length === 0 ? 0 : (currentPage - 1) * pageSize + 1 }}
            sampai {{ Math.min(currentPage * pageSize, filteredBanks.length) }}
            dari {{ filteredBanks.length }} bank soal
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

    </div>

    <!-- MODAL: FORM BUAT / UBAH BANK SOAL -->
    <BaseModal
      :isOpen="showBankModal"
      :title="bankModalMode === 'create' ? 'Buat Bank Soal Baru' : 'Ubah Data Bank Soal'"
      subtitle="Pengaturan mata pelajaran, guru pengampu, dan judul repositori soal"
      maxWidth="max-w-lg"
      @close="showBankModal = false"
    >
      <form id="bankForm" @submit.prevent="handleSaveBank" class="space-y-3.5 text-xs">
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <!-- Pilih Mata Pelajaran -->
          <div>
            <label class="block font-semibold text-brand-dark mb-1">Mata Pelajaran</label>
            <select
              v-model="bankForm.subject_id"
              required
              class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
            >
              <option value="" disabled>Pilih Mata Pelajaran...</option>
              <option v-for="sub in subjects" :key="sub.id" :value="sub.id">
                {{ sub.name }} ({{ sub.code }})
              </option>
            </select>
          </div>

          <!-- Target Kelas / Rombel -->
          <div>
            <label class="block font-semibold text-brand-dark mb-1">Target Kelas (Opsional)</label>
            <select
              v-model="bankForm.class_id"
              class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
            >
              <option value="">Semua Kelas / Umum</option>
              <option v-for="cls in classes" :key="cls.id" :value="cls.id">
                Kelas {{ cls.name }} (Tingkat {{ cls.grade_level }})
              </option>
            </select>
          </div>
        </div>

        <!-- Pilih Guru Pengampu (Hanya Admin) -->
        <div v-if="!isTeacherPortal">
          <label class="block font-semibold text-brand-dark mb-1">Penyusun / Guru Pengampu (Opsional)</label>
          <select
            v-model="bankForm.teacher_id"
            class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
          >
            <option value="">Umum / Dikelola Sekolah (Super Admin)</option>
            <option v-for="t in teachers" :key="t.id" :value="t.id">
              {{ t.full_name }} {{ t.specialization ? `(${t.specialization})` : '' }}
            </option>
          </select>
          <p class="text-[11px] text-brand-muted mt-1">
            Biarkan opsi umum terpilih jika bank soal ini merupakan bank soal master bersama milik sekolah.
          </p>
        </div>

        <!-- Judul Bank Soal -->
        <div>
          <label class="block font-semibold text-brand-dark mb-1">Judul Bank Soal</label>
          <input
            type="text"
            v-model="bankForm.title"
            required
            dir="auto"
            style="font-family: 'Lexend', 'Plus Jakarta Sans', 'Amiri', 'Traditional Arabic', sans-serif;"
            placeholder="Contoh: Soal Bab 1 Struktur Aljabar & Persamaan Linear"
            class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
          />
          <!-- Live Preview Judul jika diisi -->
          <div v-if="bankForm.title" class="mt-1.5 px-3 py-1.5 bg-brand-cream/30 rounded border border-brand-border text-xs" dir="auto">
            <span class="text-[10px] text-brand-muted font-bold mr-1.5 uppercase">Pratinjau:</span>
            <span v-html="renderMathAndText(bankForm.title)"></span>
          </div>
        </div>

        <!-- Deskripsi Bank Soal -->
        <div>
          <label class="block font-semibold text-brand-dark mb-1">Deskripsi Singkat / Catatan Kompetensi</label>
          <textarea
            v-model="bankForm.description"
            rows="3"
            dir="auto"
            style="font-family: 'Lexend', 'Plus Jakarta Sans', 'Amiri', 'Traditional Arabic', sans-serif;"
            placeholder="Keterangan cakupan materi atau kompetensi dasar yang diujikan..."
            class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
          ></textarea>
        </div>
      </form>

      <!-- Tombol Aksi Footer -->
      <template #footer>
        <button
          type="button"
          @click="showBankModal = false"
          class="px-3.5 py-1.5 rounded-md border border-brand-border bg-white text-xs font-semibold text-brand-dark hover:bg-brand-cream transition-colors cursor-pointer"
        >
          Batal
        </button>
        <button
          type="submit"
          form="bankForm"
          :disabled="isSavingBank"
          class="px-4 py-1.5 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark transition-colors inline-flex items-center gap-2 cursor-pointer disabled:opacity-50"
        >
          <span v-if="isSavingBank">Menyimpan...</span>
          <span v-else>{{ bankModalMode === 'create' ? 'Simpan Bank Soal' : 'Simpan Perubahan' }}</span>
        </button>
      </template>
    </BaseModal>

  </component>
</template>

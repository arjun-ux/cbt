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
  Unlock,
  ArrowRight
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
const teachers = ref([])

// Tampilan: 'table' atau 'cards'
const viewMode = ref('table')

// Filter, Pencarian, & Pagination
const selectedGrade = ref('all') // 'all' | '7' | '8' | '9'
const selectedStatus = ref('all') // 'all' | 'rilis' | 'draft'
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
  grade_level: 7,
  teacher_id: '',
  description: '',
  mc_weight: 100,
  essay_weight: 0,
  status: 'draft',
  is_locked: false
})

// Saran Preset Judul Bank Soal
const titlePresets = [
  'PTS Ganjil',
  'PAS / SAS Ganjil',
  'PTS Genap',
  'PAT / SAS Genap',
  'Ulangan Harian'
]

// Auto format preset judul berdasarkan mapel yang dipilih
const applyTitlePreset = (preset) => {
  const selectedSub = subjects.value.find(s => s.id === bankForm.value.subject_id)
  let cleanName = selectedSub ? selectedSub.name : ''
  // Bersihkan teks panjang redundan untuk judul yang ringkas
  cleanName = cleanName.replace(/Pendidikan Agama Islam dan Budi Pekerti/i, 'PAI')
  cleanName = cleanName.replace(/Pendidikan Pancasila/i, 'Pancasila')
  cleanName = cleanName.replace(/Ilmu Pengetahuan Alam/i, 'IPA')
  cleanName = cleanName.replace(/Ilmu Pengetahuan Sosial/i, 'IPS')

  const gradeSuffix = bankForm.value.grade_level ? ` Kelas ${bankForm.value.grade_level}` : ''
  bankForm.value.title = `${preset} ${cleanName}${gradeSuffix}`.trim()
}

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
    const [subRes, teachRes, qbRes] = await Promise.allSettled([
      academicApi.getSubjects(),
      academicApi.getTeachers(),
      assessmentApi.getQuestionBanks()
    ])

    if (subRes.status === 'fulfilled') {
      const data = subRes.value.data
      subjects.value = Array.isArray(data?.data) ? data.data : (data?.data?.items || [])
      // Set default subject jika form belum memilih
      if (!bankForm.value.subject_id && subjects.value.length > 0) {
        bankForm.value.subject_id = subjects.value[0].id
      }
    } else {
      console.error('Gagal memuat mata pelajaran:', subRes.reason)
    }

    if (teachRes.status === 'fulfilled') {
      const data = teachRes.value.data
      teachers.value = Array.isArray(data?.data) ? data.data : (data?.data?.items || [])
    } else {
      console.error('Gagal memuat guru:', teachRes.reason)
    }

    if (qbRes.status === 'fulfilled') {
      const data = qbRes.value.data
      questionBanks.value = Array.isArray(data?.data) ? data.data : []
    } else {
      console.error('Gagal memuat bank soal:', qbRes.reason)
      toastStore.error('Gagal Memuat Bank Soal', 'Terjadi kendala saat memuat repositori bank soal.')
    }
  } catch (err) {
    console.error('Gagal memuat data bank soal:', err)
    toastStore.error('Gagal Memuat Data', 'Terjadi kesalahan saat memuat data.')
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
    // Filter Jenjang Kelas: pakai grade_level dari bank soal (backend sudah
    // mengirim COALESCE(qb.grade_level, c.grade_level)). Fallback ke pola
    // nama/kode mapel hanya untuk bank lama yang grade_level-nya kosong.
    if (selectedGrade.value !== 'all') {
      const g = Number(selectedGrade.value)
      const grade = Number(item.grade_level)
      const subName = (item.subject_name || '').toLowerCase()
      const subCode = (item.subject_code || '').toLowerCase()
      const hasGrade = item.grade_level !== null && item.grade_level !== undefined && item.grade_level !== ''
      const matchesGrade = hasGrade
        ? grade === g
        : (subName.includes(`kelas ${g}`) || subCode.endsWith(`-${g}`))
      if (!matchesGrade) return false
    }

    // Filter Status
    if (selectedStatus.value !== 'all') {
      if (item.status !== selectedStatus.value) return false
    }

    // Pencarian Teks
    const q = searchQuery.value.toLowerCase().trim()
    const matchesSearch = !q ||
      item.title.toLowerCase().includes(q) ||
      (item.description && item.description.toLowerCase().includes(q)) ||
      (item.subject_name && item.subject_name.toLowerCase().includes(q)) ||
      (item.subject_code && item.subject_code.toLowerCase().includes(q)) ||
      (item.teacher_name && item.teacher_name.toLowerCase().includes(q))

    return matchesSearch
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
  if (isTeacherPortal.value) {
    toastStore.error('Akses Dibatasi', 'Guru tidak dapat membuat bank soal baru. Bank soal disiapkan dan ditugaskan oleh Admin.')
    return
  }
  bankModalMode.value = 'create'
  if (subjects.value.length === 0) {
    fetchInitialData()
  }
  const firstSub = subjects.value[0]
  bankForm.value = {
    id: '',
    title: '',
    subject_id: firstSub?.id || '',
    grade_level: firstSub?.grade_level || 7,
    teacher_id: '',
    description: '',
    mc_weight: 100,
    essay_weight: 0,
    status: 'draft',
    is_locked: false
  }
  showBankModal.value = true
}

// Buka Modal Edit
const openEditModal = (bank) => {
  if (isTeacherPortal.value) {
    toastStore.error('Akses Dibatasi', 'Guru tidak dapat mengubah pengaturan bank soal. Pengaturan bank soal dikelola oleh Admin.')
    return
  }
  bankModalMode.value = 'edit'
  bankForm.value = {
    id: bank.id,
    title: bank.title,
    subject_id: bank.subject_id,
    grade_level: bank.grade_level || 7,
    teacher_id: bank.teacher_id || '',
    description: bank.description || '',
    mc_weight: bank.mc_weight !== undefined ? Number(bank.mc_weight) : 100,
    essay_weight: bank.essay_weight !== undefined ? Number(bank.essay_weight) : 0,
    status: bank.status || 'draft',
    is_locked: !!bank.is_locked
  }
  showBankModal.value = true
}

const handleSubjectChangeInForm = () => {
  const match = subjects.value.find(s => s.id === bankForm.value.subject_id)
  if (match && match.grade_level) {
    bankForm.value.grade_level = match.grade_level
  }
}

const handleMCWeightChange = () => {
  const val = Number(bankForm.value.mc_weight)
  if (!isNaN(val) && val >= 0 && val <= 100) {
    bankForm.value.essay_weight = 100 - val
  }
}

const handleEssayWeightChange = () => {
  const val = Number(bankForm.value.essay_weight)
  if (!isNaN(val) && val >= 0 && val <= 100) {
    bankForm.value.mc_weight = 100 - val
  }
}

// Simpan Bank Soal (Create / Update)
const handleSaveBank = async (andOpen = false) => {
  if (isTeacherPortal.value) {
    toastStore.error('Akses Dibatasi', 'Guru tidak dapat membuat atau mengubah pengaturan bank soal. Pengaturan bank soal dikelola oleh Admin.')
    return
  }

  if (!bankForm.value.subject_id || !bankForm.value.title.trim()) {
    toastStore.error('Validasi Gagal', 'Mata pelajaran dan judul bank soal wajib diisi.')
    return
  }

  const mcW = Number(bankForm.value.mc_weight) || 0
  const essayW = Number(bankForm.value.essay_weight) || 0
  if (mcW + essayW !== 100) {
    toastStore.error('Validasi Bobot Nilai', `Total bobot Pilihan Ganda (${mcW}%) dan Esai (${essayW}%) harus tepat berjumlah 100%.`)
    return
  }

  isSavingBank.value = true
  try {
    const teacherIdPayload = isTeacherPortal.value
      ? (bankForm.value.teacher_id || null)
      : (bankForm.value.teacher_id ? bankForm.value.teacher_id : null)

    const payload = {
      subject_id: bankForm.value.subject_id,
      grade_level: Number(bankForm.value.grade_level) || null,
      class_id: null, // Di CBT murni, bank soal melekat pada mapel dan tingkat, bukan per rombel
      teacher_id: teacherIdPayload,
      title: bankForm.value.title.trim(),
      description: bankForm.value.description ? bankForm.value.description.trim() : null,
      mc_weight: mcW,
      essay_weight: essayW,
      status: bankForm.value.status || 'draft'
    }

    let createdId = null

    if (bankModalMode.value === 'create') {
      const res = await assessmentApi.createQuestionBank(payload)
      toastStore.success('Bank Soal Dibuat', 'Bank soal baru berhasil ditambahkan.')
      if (res.data?.data) {
        questionBanks.value.unshift(res.data.data)
        createdId = res.data.data.id
      } else {
        await refreshBanks()
      }
    } else {
      const res = await assessmentApi.updateQuestionBank(bankForm.value.id, payload)
      toastStore.success('Bank Soal Diperbarui', 'Data bank soal berhasil diperbarui.')
      const idx = questionBanks.value.findIndex(b => b.id === bankForm.value.id)
      if (idx !== -1 && res.data?.data) {
        questionBanks.value[idx] = res.data.data
        createdId = res.data.data.id
      } else {
        await refreshBanks()
      }
    }

    showBankModal.value = false

    // Jika memilih Simpan & Buka Soal, langsung navigasi ke halaman editor
    if (andOpen && createdId) {
      navigateToDetail(createdId)
    }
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
              ? 'Daftar bank soal yang ditugaskan oleh Admin kepada Anda untuk dikelola dan diisi butir pertanyaan.'
              : 'Repositori butir pertanyaan, stimulus multimedia, dan kunci jawaban per mata pelajaran sekolah.' }}
          </p>
        </div>
        <div v-if="!isTeacherPortal" class="flex items-center gap-2">
          <button
            @click="openCreateModal"
            class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark transition-colors shadow-xs cursor-pointer"
          >
            <Plus class="w-3.5 h-3.5" />
            <span>Buat Bank Soal Baru</span>
          </button>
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

            <!-- Filter Tingkat / Jenjang SMP -->
            <div class="flex items-center gap-1.5 text-brand-muted">
              <span>Jenjang:</span>
              <select
                v-model="selectedGrade"
                @change="currentPage = 1"
                class="px-2 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
              >
                <option value="all">Semua Jenjang</option>
                <option value="7">Kelas 7</option>
                <option value="8">Kelas 8</option>
                <option value="9">Kelas 9</option>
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
                <option value="rilis">Rilis</option>
                <option value="draft">Draft</option>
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

        <!-- TAMPILAN 1: DATATABLE (DIPERINGKAS TANPA TARGET KELAS) -->
        <div v-if="viewMode === 'table'" class="overflow-x-auto w-full">
          <table class="min-w-[800px] w-full text-left text-xs border-collapse">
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
                <th @click="handleSort('teacher_name')" class="p-3 cursor-pointer select-none hover:text-brand-dark transition-colors">
                  <div class="flex items-center gap-1 whitespace-nowrap">
                    <span>Penyusun / Guru</span>
                    <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                  </div>
                </th>
                <th class="p-3 whitespace-nowrap text-center">Status</th>
                <th class="p-3 whitespace-nowrap text-center">Butir Soal</th>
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
                <td colspan="7" class="p-8 text-center text-brand-muted">
                  Memuat data bank soal...
                </td>
              </tr>
              <tr v-else-if="paginatedBanks.length === 0">
                <td colspan="7" class="p-8 text-center text-brand-muted">
                  <span v-if="isTeacherPortal">
                    Belum ada bank soal yang ditugaskan oleh Admin kepada Anda. Silakan hubungi Administrator atau Panitia Ujian untuk penugasan bank soal mata pelajaran.
                  </span>
                  <span v-else>
                    Tidak ada bank soal yang sesuai dengan filter atau pencarian.
                  </span>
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
                  <span v-else class="text-[10px] text-brand-muted/70 line-clamp-1">
                    Tidak ada deskripsi.
                  </span>
                </td>

                <!-- Kolom Mata Pelajaran -->
                <td class="p-3 whitespace-nowrap">
                  <span class="font-medium text-brand-dark text-xs">
                    {{ bank.subject_name }}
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
                  <div class="inline-flex items-center gap-1.5">
                    <span class="w-2 h-2 rounded-full shrink-0" :class="bank.status === 'rilis' ? 'bg-emerald-500' : 'bg-amber-400'"></span>
                    <span class="text-xs font-medium" :class="bank.status === 'rilis' ? 'text-emerald-800' : 'text-amber-800'">
                      {{ bank.status === 'rilis' ? 'Rilis' : 'Draft' }}
                    </span>
                    <Lock v-if="bank.is_locked" class="w-3 h-3 text-blue-600 shrink-0" title="Terkunci oleh jadwal ujian resmi" />
                  </div>
                </td>

                <!-- Kolom Butir Pertanyaan & Bobot -->
                <td class="p-3 whitespace-nowrap text-center">
                  <div class="flex flex-col items-center">
                    <div>
                      <span class="font-semibold text-brand-dark">{{ bank.question_count || 0 }}</span>
                      <span class="text-brand-muted text-[10px] ml-1">Soal</span>
                    </div>
                    <span class="text-[10px] font-mono text-brand-muted bg-brand-cream/60 px-1.5 py-0.5 rounded border border-brand-border/60 mt-0.5">
                      {{ bank.mc_weight ?? 100 }}% PG / {{ bank.essay_weight ?? 0 }}% Esai
                    </span>
                  </div>
                </td>

                <!-- Kolom Tanggal Dibuat -->
                <td class="p-3 whitespace-nowrap text-brand-muted text-[11px]">
                  {{ formatDate(bank.created_at) }}
                </td>

                <!-- Kolom Aksi -->
                <td class="p-3 whitespace-nowrap text-right">
                  <div class="inline-flex items-center gap-1">
                    <button
                      @click="navigateToDetail(bank.id)"
                      class="px-2.5 py-1 rounded bg-brand-cream border border-brand-border text-brand-dark hover:bg-brand-primary hover:text-white transition-colors cursor-pointer inline-flex items-center gap-1 font-semibold text-[11px]"
                      title="Kelola butir soal dan kunci jawaban"
                    >
                      <Layers class="w-3 h-3" />
                      <span>Kelola Soal</span>
                    </button>

                    <button
                      @click="handleExportBank(bank)"
                      :disabled="isExportingId === bank.id"
                      class="p-1 rounded hover:bg-brand-cream text-blue-700 transition-colors cursor-pointer disabled:opacity-40"
                      title="Ekspor ke Word (.docx)"
                    >
                      <FileText class="w-3.5 h-3.5" />
                    </button>

                    <button
                      v-if="!isTeacherPortal"
                      @click="openEditModal(bank)"
                      class="p-1 rounded hover:bg-brand-cream text-brand-muted hover:text-brand-dark transition-colors cursor-pointer"
                      title="Ubah Judul / Pengaturan"
                    >
                      <Edit3 class="w-3.5 h-3.5" />
                    </button>

                    <button
                      v-if="!isTeacherPortal"
                      @click="handleDeleteBank(bank)"
                      :disabled="bank.is_locked"
                      class="p-1 rounded hover:bg-red-50 text-red-600 transition-colors cursor-pointer disabled:opacity-40 disabled:cursor-not-allowed"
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

        <!-- TAMPILAN 2: GRID KARTU (CARD VIEW) -->
        <div v-else class="p-4 grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
          <div
            v-if="isLoading"
            class="col-span-full p-8 text-center text-brand-muted"
          >
            Memuat data bank soal...
          </div>
          <div
            v-else-if="paginatedBanks.length === 0"
            class="col-span-full p-8 text-center text-brand-muted"
          >
            <span v-if="isTeacherPortal">
              Belum ada bank soal yang ditugaskan oleh Admin kepada Anda. Silakan hubungi Administrator atau Panitia Ujian untuk penugasan bank soal mata pelajaran.
            </span>
            <span v-else>
              Tidak ada bank soal yang sesuai dengan kriteria filter atau pencarian.
            </span>
          </div>

          <div
            v-for="bank in paginatedBanks"
            :key="bank.id"
            class="p-4 rounded-lg border border-brand-border bg-white hover:shadow-md transition-shadow flex flex-col justify-between"
          >
            <div>
              <div class="flex items-start justify-between gap-2 mb-2">
                <span class="text-xs font-semibold text-brand-primary tracking-wide">
                  {{ bank.subject_name }}
                </span>
                <div class="inline-flex items-center gap-1.5">
                  <span class="w-2 h-2 rounded-full shrink-0" :class="bank.status === 'rilis' ? 'bg-emerald-500' : 'bg-amber-400'"></span>
                  <span class="text-xs font-medium" :class="bank.status === 'rilis' ? 'text-emerald-800' : 'text-amber-800'">
                    {{ bank.status === 'rilis' ? 'Rilis' : 'Draft' }}
                  </span>
                  <Lock v-if="bank.is_locked" class="w-3 h-3 text-blue-600 shrink-0" title="Terkunci oleh jadwal ujian resmi" />
                </div>
              </div>

              <h4 class="font-bold text-sm text-brand-dark line-clamp-1" dir="auto" v-html="renderMathAndText(bank.title)"></h4>
              <div v-if="bank.description" class="text-xs text-brand-muted mt-2 line-clamp-2" dir="auto" v-html="renderMathAndText(bank.description)"></div>
              <p v-else class="text-xs text-brand-muted/70 mt-2 line-clamp-2">
                Tidak ada deskripsi bank soal.
              </p>

              <div class="mt-3.5 pt-3 border-t border-brand-border/60 space-y-1.5 text-xs">
                <div class="flex items-center justify-between text-brand-muted">
                  <span>Jumlah Butir:</span>
                  <span class="font-medium text-brand-dark">{{ bank.question_count || 0 }} Soal</span>
                </div>
                <div class="flex items-center justify-between text-brand-muted">
                  <span>Bobot Nilai:</span>
                  <span class="font-mono font-medium text-brand-dark">{{ bank.mc_weight ?? 100 }}% PG / {{ bank.essay_weight ?? 0 }}% Esai</span>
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
                  v-if="!isTeacherPortal"
                  @click="openEditModal(bank)"
                  class="p-1.5 rounded hover:bg-brand-cream text-brand-muted hover:text-brand-dark transition-colors cursor-pointer"
                  title="Ubah Data Bank Soal"
                >
                  <Edit3 class="w-3.5 h-3.5" />
                </button>
                <button
                  v-if="!isTeacherPortal"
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

    <!-- ===================================================================
         MODAL: FORM BUAT / UBAH BANK SOAL (DIPERINGKAS CEPAT & RINGKAS)
         =================================================================== -->
    <BaseModal
      :isOpen="showBankModal"
      :title="bankModalMode === 'create' ? 'Buat Bank Soal Baru' : 'Ubah Data Bank Soal'"
      subtitle="Tentukan mata pelajaran dan judul bank soal"
      maxWidth="max-w-md"
      @close="showBankModal = false"
    >
      <form id="bankForm" @submit.prevent="handleSaveBank(false)" class="space-y-4 text-xs">
        
        <!-- 1. Pilih Mata Pelajaran (Dikelompokkan berdasarkan Jenjang SMP) -->
        <div>
          <label class="block font-semibold text-brand-dark mb-1">
            Mata Pelajaran <span class="text-red-500">*</span>
          </label>
          <select
            v-model="bankForm.subject_id"
            @change="handleSubjectChangeInForm"
            required
            class="w-full px-3 py-2 rounded-lg border border-brand-border bg-white text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary text-xs"
          >
            <option value="" disabled>Pilih Mata Pelajaran...</option>
            <option v-for="sub in subjects" :key="sub.id" :value="sub.id">
              {{ sub.name }} ({{ sub.code }})
            </option>
          </select>
        </div>

        <!-- Tingkat / Jenjang Sasaran Bank Soal -->
        <div>
          <label class="block font-semibold text-brand-dark mb-1">
            Tingkat / Jenjang Sasaran <span class="text-red-500">*</span>
          </label>
          <select
            v-model.number="bankForm.grade_level"
            required
            class="w-full px-3 py-2 rounded-lg border border-brand-border bg-white text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary text-xs"
          >
            <option :value="7">Tingkat 7 (Berlaku untuk Kelas 7A, 7B, dst.)</option>
            <option :value="8">Tingkat 8 (Berlaku untuk Kelas 8A, 8B, dst.)</option>
            <option :value="9">Tingkat 9 (Berlaku untuk Kelas 9A, 9B, dst.)</option>
          </select>
          <p class="text-[10px] text-brand-muted mt-1">
            * Naskah bank soal ini berlaku untuk seluruh rombel kelas pada tingkatan yang sama.
          </p>
        </div>

        <!-- 2. Judul Bank Soal & Preset Judul Cepat -->
        <div>
          <div class="flex items-center justify-between mb-1">
            <label class="block font-semibold text-brand-dark">
              Judul Bank Soal <span class="text-red-500">*</span>
            </label>
          </div>

          <input
            type="text"
            v-model="bankForm.title"
            required
            dir="auto"
            placeholder="Contoh: Penilaian Tengah Semester (PTS) Matematika Kelas 7"
            class="w-full px-3 py-2 rounded-lg border border-brand-border bg-white text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary text-xs"
          />

          <!-- Live Preview Judul LaTeX jika ada rumus -->
          <div v-if="bankForm.title && (bankForm.title.includes('$') || bankForm.title.includes('\\'))" class="mt-1.5 px-2.5 py-1 bg-brand-cream/40 rounded border border-brand-border text-xs" dir="auto">
            <span class="text-[10px] text-brand-muted font-bold mr-1 uppercase">Pratinjau:</span>
            <span v-html="renderMathAndText(bankForm.title)"></span>
          </div>
        </div>

        <!-- 3. Penyusun / Guru Pengampu (Hanya Tampil di Admin, Default: Terpusat Sekolah) -->
        <div v-if="!isTeacherPortal">
          <label class="block font-semibold text-brand-dark mb-1">
            Penyusun / Guru Pengampu (Opsional)
          </label>
          <select
            v-model="bankForm.teacher_id"
            class="w-full px-3 py-2 rounded-lg border border-brand-border bg-white text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary text-xs"
          >
            <option value="">Terpusat / Panitia Ujian Sekolah (Super Admin)</option>
            <option v-for="t in teachers" :key="t.id" :value="t.id">
              {{ t.full_name }} {{ t.specialization ? `(${t.specialization})` : '' }}
            </option>
          </select>
        </div>

        <!-- 4. Deskripsi Singkat / Catatan Kompetensi (Opsional) -->
        <div>
          <label class="block font-semibold text-brand-dark mb-1">
            Keterangan / Catatan Tambahan (Opsional)
          </label>
          <textarea
            v-model="bankForm.description"
            rows="2"
            dir="auto"
            placeholder="Keterangan materi bab atau kompetensi yang diujikan..."
            class="w-full px-3 py-1.5 rounded-lg border border-brand-border bg-white text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary text-xs"
          ></textarea>
        </div>

        <!-- 5. Konfigurasi Bobot Nilai Ujian: Pilihan Ganda & Esai -->
        <div class="p-3 bg-brand-cream/30 rounded-lg border border-brand-border/80 space-y-2">
          <div class="flex items-center justify-between">
            <label class="block font-semibold text-brand-dark">
              Bobot Nilai Ujian (%) <span class="text-red-500">*</span>
            </label>
            <span
              class="text-[11px] font-bold px-2 py-0.5 rounded-full"
              :class="(Number(bankForm.mc_weight) || 0) + (Number(bankForm.essay_weight) || 0) === 100 ? 'bg-emerald-100 text-emerald-800' : 'bg-red-100 text-red-800'"
            >
              Total: {{ (Number(bankForm.mc_weight) || 0) + (Number(bankForm.essay_weight) || 0) }}% (Wajib 100%)
            </span>
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div>
              <span class="block text-[11px] text-brand-muted mb-1 font-medium">Bobot Pilihan Ganda (%)</span>
              <input
                v-model.number="bankForm.mc_weight"
                type="number"
                min="0"
                max="100"
                step="5"
                class="w-full px-3 py-1.5 rounded-lg border border-brand-border bg-white text-brand-dark font-mono font-semibold focus:outline-none focus:ring-1 focus:ring-brand-primary text-xs"
                @input="handleMCWeightChange"
              />
            </div>
            <div>
              <span class="block text-[11px] text-brand-muted mb-1 font-medium">Bobot Esai (%)</span>
              <input
                v-model.number="bankForm.essay_weight"
                type="number"
                min="0"
                max="100"
                step="5"
                class="w-full px-3 py-1.5 rounded-lg border border-brand-border bg-white text-brand-dark font-mono font-semibold focus:outline-none focus:ring-1 focus:ring-brand-primary text-xs"
                @input="handleEssayWeightChange"
              />
            </div>
          </div>
          <p class="text-[10px] text-brand-muted">
            Bobot nilai terikat langsung pada bank soal ini dan otomatis menjadi acuan rekapitulasi penilaian pada jadwal ujian.
          </p>
        </div>

        <!-- 5. Status Bank Soal (Hanya Muncul saat Mode Edit) -->
        <div v-if="bankModalMode === 'edit'" class="pt-2 border-t border-brand-border/60">
          <label class="block font-semibold text-brand-dark mb-1.5">
            Status Publikasi Bank Soal <span class="text-red-500">*</span>
          </label>
          <div class="grid grid-cols-2 gap-2">
            <label
              class="flex items-start gap-2 p-2.5 rounded-lg border transition-colors"
              :class="[
                bankForm.is_locked ? 'opacity-60 cursor-not-allowed bg-slate-50 border-slate-200' : 'cursor-pointer',
                bankForm.status === 'draft'
                  ? 'border-amber-400 bg-amber-50/70 text-amber-900 font-semibold shadow-2xs'
                  : 'border-brand-border bg-white text-brand-dark hover:bg-brand-cream/40'
              ]"
            >
              <input
                type="radio"
                value="draft"
                v-model="bankForm.status"
                :disabled="bankForm.is_locked"
                class="mt-0.5 text-amber-600 focus:ring-amber-500 disabled:cursor-not-allowed"
              />
              <div>
                <div class="flex items-center gap-1.5">
                  <span class="w-2 h-2 rounded-full bg-amber-500"></span>
                  <span class="text-xs">Draft</span>
                </div>
                <p class="text-[10px] text-brand-muted font-normal mt-0.5">Tahap penyusunan butir soal</p>
              </div>
            </label>

            <label
              class="flex items-start gap-2 p-2.5 rounded-lg border transition-colors cursor-pointer"
              :class="bankForm.status === 'rilis'
                ? 'border-emerald-500 bg-emerald-50/70 text-emerald-900 font-semibold shadow-2xs'
                : 'border-brand-border bg-white text-brand-dark hover:bg-brand-cream/40'"
            >
              <input
                type="radio"
                value="rilis"
                v-model="bankForm.status"
                class="mt-0.5 text-emerald-600 focus:ring-emerald-500"
              />
              <div>
                <div class="flex items-center gap-1.5">
                  <span class="w-2 h-2 rounded-full bg-emerald-600"></span>
                  <span class="text-xs">Rilis</span>
                </div>
                <p class="text-[10px] text-brand-muted font-normal mt-0.5">Siap digunakan di jadwal ujian</p>
              </div>
            </label>
          </div>
          <p v-if="bankForm.is_locked" class="text-[10px] text-blue-700 mt-1.5 flex items-center gap-1 font-medium">
            <Lock class="w-3 h-3 shrink-0" />
            <span>Bank soal terkunci oleh jadwal ujian resmi sehingga status tidak dapat dikembalikan ke Draft.</span>
          </p>
        </div>
      </form>

      <!-- Tombol Aksi Footer -->
      <template #footer>
        <div class="w-full flex items-center justify-between gap-2">
          <button
            type="button"
            @click="showBankModal = false"
            class="px-3.5 py-1.5 rounded-md border border-brand-border bg-white text-xs font-semibold text-brand-dark hover:bg-brand-cream transition-colors cursor-pointer"
          >
            Batal
          </button>
          
          <div class="flex items-center gap-2">
            <!-- Mode Edit: Tombol Simpan Perubahan Utama Solid Selaras -->
            <button
              v-if="bankModalMode === 'edit'"
              type="button"
              @click="handleSaveBank(false)"
              :disabled="isSavingBank"
              class="px-4 py-1.5 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark disabled:opacity-50 cursor-pointer shadow-xs inline-flex items-center gap-2"
            >
              <span>{{ isSavingBank ? 'Menyimpan...' : 'Simpan Perubahan' }}</span>
            </button>

            <!-- Mode Create: Simpan Draf & Simpan Buka Soal -->
            <template v-else>
              <button
                type="button"
                @click="handleSaveBank(false)"
                :disabled="isSavingBank"
                class="px-3.5 py-1.5 rounded-md border border-brand-border bg-white text-xs font-semibold text-brand-dark hover:bg-brand-cream transition-colors cursor-pointer disabled:opacity-50"
              >
                <span v-if="isSavingBank">Menyimpan...</span>
                <span v-else>Simpan Draf</span>
              </button>

              <button
                type="button"
                @click="handleSaveBank(true)"
                :disabled="isSavingBank"
                class="px-4 py-1.5 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark transition-colors inline-flex items-center gap-1.5 cursor-pointer disabled:opacity-50 shadow-xs"
              >
                <span>Simpan & Buka Soal</span>
                <ArrowRight class="w-3.5 h-3.5" />
              </button>
            </template>
          </div>
        </div>
      </template>
    </BaseModal>

  </component>
</template>

<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AdminLayout from '@/layouts/AdminLayout.vue'
import TeacherLayout from '@/layouts/TeacherLayout.vue'
import BaseModal from '@/components/common/BaseModal.vue'
import { gradebookApi } from '@/api/gradebook'
import { useAuthStore } from '@/stores/auth'
import { useToastStore } from '@/stores/toast'
import { useConfirmStore } from '@/stores/confirm'
import {
  Award,
  BookOpen,
  CalendarCheck,
  CheckCircle2,
  AlertCircle,
  Plus,
  RefreshCw,
  Search,
  Save,
  Sliders,
  TrendingUp,
  Lock,
  Unlock,
  Trash2,
  Edit2,
  FileSpreadsheet,
  Sparkles,
  Info
} from 'lucide-vue-next'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const toastStore = useToastStore()
const confirmStore = useConfirmStore()

// Dynamic Layout: memastikan rute /teacher menggunakan TeacherLayout dan /admin menggunakan AdminLayout
const activeLayout = computed(() => {
  if (route.path.startsWith('/teacher')) {
    return TeacherLayout
  }
  if (route.path.startsWith('/admin')) {
    return AdminLayout
  }
  if (authStore.isTeacher && !authStore.isSuperAdmin) {
    return TeacherLayout
  }
  return AdminLayout
})

// State Utama
const isLoadingCourses = ref(false)
const isLoadingOverview = ref(false)
const isSavingGrades = ref(false)
const hasUnsavedChanges = ref(false)

const selectorCourses = ref([])
const selectedCourseId = ref(route.query.course_id || '')
const overview = ref(null)
const searchQuery = ref('')

// State Nilai yang Sedang Diedit (Map: studentId_itemId -> score)
const editedCells = ref({})

// Modals State
const showCreateItemModal = ref(false)
const isSubmittingItem = ref(false)
const itemForm = ref({
  name: '',
  category: 'formative',
  weight: 20,
  max_score: 100,
  kkm: 75,
  item_type: 'manual'
})

const showEditItemModal = ref(false)
const editingItem = ref(null)

const showSyncCBTModal = ref(false)
const isLoadingCBT = ref(false)
const availableCBTExams = ref([])
const syncingScheduleId = ref(null)

const showSyncAssignmentModal = ref(false)
const isLoadingAssignments = ref(false)
const availableAssignments = ref([])
const syncingAssignmentId = ref(null)

const showSettingsModal = ref(false)
const isSubmittingSettings = ref(false)
const settingsForm = ref({
  kkm: 75,
  formative_weight: 40,
  summative_weight: 60,
  calculation_mode: 'weighted',
  is_locked: false
})

const showCurveModal = ref(false)
const isSubmittingCurve = ref(false)
const curveForm = ref({
  grade_item_id: '',
  method: 'linear_kkm',
  target_kkm: 75,
  bonus_points: 5,
  remedial_cap: 75
})

// Memuat Daftar Kursus
const loadSelectorCourses = async () => {
  isLoadingCourses.value = true
  try {
    const res = await gradebookApi.getSelectorCourses()
    selectorCourses.value = res.data?.data || []
    if (selectorCourses.value.length > 0) {
      if (!selectedCourseId.value || !selectorCourses.value.some(c => c.course_id === selectedCourseId.value)) {
        selectedCourseId.value = selectorCourses.value[0].course_id
      }
    }
  } catch (err) {
    toastStore.error('Gagal Memuat Kursus', err.response?.data?.message || err.message)
  } finally {
    isLoadingCourses.value = false
  }
}

// Memuat Ringkasan Ledger Buku Nilai
const loadOverview = async () => {
  if (!selectedCourseId.value) return
  isLoadingOverview.value = true
  editedCells.value = {}
  hasUnsavedChanges.value = false

  try {
    const res = await gradebookApi.getCourseOverview(selectedCourseId.value)
    overview.value = res.data?.data || null
    if (overview.value?.settings) {
      settingsForm.value = {
        kkm: overview.value.settings.kkm,
        formative_weight: overview.value.settings.formative_weight,
        summative_weight: overview.value.settings.summative_weight,
        calculation_mode: overview.value.settings.calculation_mode,
        is_locked: overview.value.settings.is_locked
      }
    }
  } catch (err) {
    toastStore.error('Gagal Memuat Buku Nilai', err.response?.data?.message || err.message)
  } finally {
    isLoadingOverview.value = false
  }
}

watch(selectedCourseId, (newId) => {
  if (newId) {
    router.replace({ query: { ...route.query, course_id: newId } })
    loadOverview()
  }
})

onMounted(async () => {
  await loadSelectorCourses()
  if (selectedCourseId.value) {
    await loadOverview()
  }
})

// Siswa yang difilter pencarian
const filteredStudents = computed(() => {
  if (!overview.value?.students) return []
  if (!searchQuery.value.trim()) return overview.value.students

  const q = searchQuery.value.toLowerCase()
  return overview.value.students.filter(s => 
    s.full_name?.toLowerCase().includes(q) ||
    s.student_number?.toLowerCase().includes(q)
  )
})

// Item Berdasarkan Kategori
const formativeItems = computed(() => {
  return (overview.value?.items || []).filter(it => it.category === 'formative')
})

const summativeItems = computed(() => {
  return (overview.value?.items || []).filter(it => it.category === 'summative')
})

// Handler Edit Sel Nilai Inline
const handleCellChange = (studentId, itemId, value) => {
  if (overview.value?.settings?.is_locked) {
    toastStore.warning('Buku Nilai Terkunci', 'Buku nilai telah dikunci dan tidak dapat diubah.')
    return
  }
  const numVal = parseFloat(value) || 0
  const clampedVal = Math.min(100, Math.max(0, numVal))
  const key = `${studentId}_${itemId}`
  editedCells.value[key] = clampedVal
  hasUnsavedChanges.value = true
}

const getCellValue = (student, itemId) => {
  const key = `${student.student_id}_${itemId}`
  if (key in editedCells.value) {
    return editedCells.value[key]
  }
  const cell = student.grades?.[itemId]
  return cell !== undefined && cell !== null ? cell.score : 0
}

const isCellCurved = (student, itemId) => {
  const cell = student.grades?.[itemId]
  return cell?.is_curved || false
}

const getCellRawScore = (student, itemId) => {
  const cell = student.grades?.[itemId]
  return cell?.raw_score ?? 0
}

// Simpan Perubahan Nilai Batch
const saveChanges = async () => {
  if (!hasUnsavedChanges.value) return
  isSavingGrades.value = true

  const gradesPayload = []
  for (const [key, score] of Object.entries(editedCells.value)) {
    const [studentId, itemId] = key.split('_')
    gradesPayload.push({
      grade_item_id: itemId,
      student_id: studentId,
      score: score
    })
  }

  try {
    await gradebookApi.batchSaveGrades({ grades: gradesPayload })
    toastStore.success('Berhasil Disimpan', 'Seluruh perubahan nilai siswa berhasil diperbarui.')
    editedCells.value = {}
    hasUnsavedChanges.value = false
    await loadOverview()
  } catch (err) {
    toastStore.error('Gagal Menyimpan Nilai', err.response?.data?.message || err.message)
  } finally {
    isSavingGrades.value = false
  }
}

// Tambah Komponen Nilai
const openCreateItemModal = () => {
  itemForm.value = {
    name: '',
    category: 'formative',
    weight: 20,
    max_score: 100,
    kkm: overview.value?.settings?.kkm || 75,
    item_type: 'manual'
  }
  showCreateItemModal.value = true
}

const submitCreateItem = async () => {
  if (!itemForm.value.name.trim()) {
    toastStore.warning('Peringatan', 'Nama komponen nilai tidak boleh kosong.')
    return
  }
  isSubmittingItem.value = true
  try {
    await gradebookApi.createGradeItem({
      course_id: selectedCourseId.value,
      name: itemForm.value.name.trim(),
      category: itemForm.value.category,
      weight: parseFloat(itemForm.value.weight) || 10,
      max_score: parseFloat(itemForm.value.max_score) || 100,
      kkm: parseFloat(itemForm.value.kkm) || 75,
      item_type: 'manual',
      order_index: (overview.value?.items?.length || 0) + 1
    })
    toastStore.success('Berhasil', 'Komponen nilai baru berhasil ditambahkan.')
    showCreateItemModal.value = false
    await loadOverview()
  } catch (err) {
    toastStore.error('Gagal Menambah Komponen', err.response?.data?.message || err.message)
  } finally {
    isSubmittingItem.value = false
  }
}

// Edit Komponen Nilai
const openEditItemModal = (item) => {
  editingItem.value = { ...item }
  showEditItemModal.value = true
}

const submitEditItem = async () => {
  if (!editingItem.value.name.trim()) {
    toastStore.warning('Peringatan', 'Nama komponen nilai tidak boleh kosong.')
    return
  }
  isSubmittingItem.value = true
  try {
    await gradebookApi.updateGradeItem(editingItem.value.id, {
      name: editingItem.value.name.trim(),
      category: editingItem.value.category,
      weight: parseFloat(editingItem.value.weight) || 10,
      max_score: parseFloat(editingItem.value.max_score) || 100,
      kkm: parseFloat(editingItem.value.kkm) || 75,
      order_index: editingItem.value.order_index || 1
    })
    toastStore.success('Berhasil', 'Komponen nilai berhasil diperbarui.')
    showEditItemModal.value = false
    await loadOverview()
  } catch (err) {
    toastStore.error('Gagal Mengubah Komponen', err.response?.data?.message || err.message)
  } finally {
    isSubmittingItem.value = false
  }
}

// Hapus Komponen Nilai
const deleteItem = async (item) => {
  const confirmed = await confirmStore.ask({
    title: 'Hapus Komponen Nilai',
    message: `Apakah Anda yakin ingin menghapus komponen "${item.name}"? Seluruh nilai siswa pada komponen ini akan ikut terhapus.`,
    confirmText: 'Hapus Komponen',
    confirmVariant: 'danger'
  })
  if (!confirmed) return

  try {
    await gradebookApi.deleteGradeItem(item.id)
    toastStore.success('Berhasil', 'Komponen nilai berhasil dihapus.')
    await loadOverview()
  } catch (err) {
    toastStore.error('Gagal Menghapus Komponen', err.response?.data?.message || err.message)
  }
}

// Tarik Nilai CBT
const openSyncCBTModal = async () => {
  if (!selectedCourseId.value) {
    toastStore.error('Pilih Kursus Terlebih Dahulu', 'Silakan pilih rombel dan mata pelajaran pada buku nilai sebelum menarik nilai CBT.')
    return
  }
  showSyncCBTModal.value = true
  isLoadingCBT.value = true
  try {
    const res = await gradebookApi.getAvailableCBT(selectedCourseId.value)
    availableCBTExams.value = res.data?.data || []
  } catch (err) {
    toastStore.error('Gagal Memuat Jadwal Ujian', err.response?.data?.message || err.message)
  } finally {
    isLoadingCBT.value = false
  }
}

const executeSyncCBT = async (exam) => {
  syncingScheduleId.value = exam.schedule_id
  try {
    await gradebookApi.syncCBT(selectedCourseId.value, {
      schedule_id: exam.schedule_id,
      category: 'summative',
      weight: 30,
      item_name: `${exam.event_title} (${exam.subject_name})`
    })
    toastStore.success('Nilai CBT Ditarik', `Nilai pengerjaan untuk "${exam.event_title}" berhasil dimasukkan ke buku nilai.`)
    showSyncCBTModal.value = false
    await loadOverview()
  } catch (err) {
    toastStore.error('Gagal Menarik Nilai CBT', err.response?.data?.message || err.message)
  } finally {
    syncingScheduleId.value = null
  }
}

// Tarik Nilai Tugas
const openSyncAssignmentModal = async () => {
  showSyncAssignmentModal.value = true
  isLoadingAssignments.value = true
  try {
    const res = await gradebookApi.getAvailableAssignments(selectedCourseId.value)
    availableAssignments.value = res.data?.data || []
  } catch (err) {
    toastStore.error('Gagal Memuat Tugas', err.response?.data?.message || err.message)
  } finally {
    isLoadingAssignments.value = false
  }
}

const executeSyncAssignment = async (assign) => {
  syncingAssignmentId.value = assign.assignment_id
  try {
    await gradebookApi.syncAssignment(selectedCourseId.value, {
      assignment_id: assign.assignment_id,
      category: 'formative',
      weight: 20,
      item_name: assign.title
    })
    toastStore.success('Nilai Tugas Ditarik', `Nilai tugas "${assign.title}" berhasil dimasukkan ke buku nilai.`)
    showSyncAssignmentModal.value = false
    await loadOverview()
  } catch (err) {
    toastStore.error('Gagal Menarik Nilai Tugas', err.response?.data?.message || err.message)
  } finally {
    syncingAssignmentId.value = null
  }
}

// Buka Modal Katrol Nilai
const openCurveModal = (item = null) => {
  curveForm.value = {
    grade_item_id: item?.id || overview.value?.items?.[0]?.id || '',
    method: 'linear_kkm',
    target_kkm: overview.value?.settings?.kkm || 75,
    bonus_points: 5,
    remedial_cap: overview.value?.settings?.kkm || 75
  }
  showCurveModal.value = true
}

const submitCurve = async () => {
  if (!curveForm.value.grade_item_id) {
    toastStore.warning('Peringatan', 'Silakan pilih komponen nilai yang akan dinormalisasi.')
    return
  }
  isSubmittingCurve.value = true
  try {
    await gradebookApi.curveGrades({
      grade_item_id: curveForm.value.grade_item_id,
      method: curveForm.value.method,
      target_kkm: parseFloat(curveForm.value.target_kkm) || 75,
      bonus_points: parseFloat(curveForm.value.bonus_points) || 5,
      remedial_cap: parseFloat(curveForm.value.remedial_cap) || 75
    })
    toastStore.success('Katrol Nilai Diterapkan', 'Kurva nilai komponen berhasil disesuaikan secara proporsional.')
    showCurveModal.value = false
    await loadOverview()
  } catch (err) {
    toastStore.error('Gagal Menormalisasi Nilai', err.response?.data?.message || err.message)
  } finally {
    isSubmittingCurve.value = false
  }
}

// Pengaturan Buku Nilai & Kunci
const openSettingsModal = () => {
  if (overview.value?.settings) {
    settingsForm.value = {
      kkm: overview.value.settings.kkm,
      formative_weight: overview.value.settings.formative_weight,
      summative_weight: overview.value.settings.summative_weight,
      calculation_mode: overview.value.settings.calculation_mode,
      is_locked: overview.value.settings.is_locked
    }
  }
  showSettingsModal.value = true
}

const submitSettings = async () => {
  isSubmittingSettings.value = true
  try {
    await gradebookApi.updateCourseSettings(selectedCourseId.value, {
      kkm: parseFloat(settingsForm.value.kkm) || 75,
      formative_weight: parseFloat(settingsForm.value.formative_weight) || 40,
      summative_weight: parseFloat(settingsForm.value.summative_weight) || 60,
      calculation_mode: settingsForm.value.calculation_mode,
      is_locked: settingsForm.value.is_locked
    })
    toastStore.success('Pengaturan Disimpan', 'Konfigurasi bobot dan status kunci buku nilai berhasil diperbarui.')
    showSettingsModal.value = false
    await loadOverview()
  } catch (err) {
    toastStore.error('Gagal Menyimpan Pengaturan', err.response?.data?.message || err.message)
  } finally {
    isSubmittingSettings.value = false
  }
}

// Ekspor Ledger ke Excel (CSV UTF-8 dengan BOM)
const exportExcel = () => {
  if (!overview.value || !overview.value.students?.length) {
    toastStore.warning('Tidak Ada Data', 'Tidak ada data buku nilai untuk diekspor.')
    return
  }

  const items = overview.value.items || []
  const students = overview.value.students || []

  // Header Baris 1: Kolom Informasi & Komponen Nilai
  const headers = ['No', 'NISN', 'Nama Siswa', 'L/P']
  items.forEach(it => {
    headers.push(`${it.name} (${it.category === 'formative' ? 'Formatif' : 'Sumatif'} ${it.weight}%)`)
  })
  headers.push('Rata Formatif', 'Rata Sumatif', 'Nilai Akhir', 'Predikat', 'Status KKM')

  // Baris Data Siswa
  const rows = students.map((st, idx) => {
    const row = [
      idx + 1,
      `"${st.student_number || '-'}"`,
      `"${st.full_name || '-'}"`,
      st.gender || 'L'
    ]
    items.forEach(it => {
      const cell = st.grades?.[it.id]
      row.push(cell !== undefined && cell !== null ? cell.score : 0)
    })
    row.push(
      st.formative_avg || 0,
      st.summative_avg || 0,
      st.final_score || 0,
      st.predicate || 'D',
      st.is_passed ? 'TUNTAS' : 'REMIDI'
    )
    return row.join(',')
  })

  const csvContent = '\uFEFF' + headers.join(',') + '\n' + rows.join('\n')
  const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' })
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  const filename = `Buku_Nilai_${overview.value.subject_name}_${overview.value.class_name}_${overview.value.academic_year_name}.csv`.replace(/\s+/g, '_')
  link.setAttribute('href', url)
  link.setAttribute('download', filename)
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
  toastStore.success('Ekspor Berhasil', `Berkas ${filename} berhasil diunduh.`)
}
</script>

<template>
  <component :is="activeLayout">
    <div class="space-y-5">
      
      <!-- Header Halaman Standar (Konsisten dengan CoursesView dan ExamCenterView) -->
      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pb-2 border-b border-brand-border">
        <div>
          <h2 class="text-xl font-bold text-brand-dark">Buku Nilai dan Rekap Rapor</h2>
          <p class="text-xs text-brand-muted mt-0.5">
            Rekapitulasi nilai formatif, sumatif, katrol nilai kurva KKM, dan ledger nilai rapor siswa per rombel.
          </p>
        </div>
        <div class="flex items-center gap-2">
          <!-- Simpan Nilai -->
          <button
            @click="saveChanges"
            :disabled="!hasUnsavedChanges || isSavingGrades || overview?.settings?.is_locked"
            class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-md bg-emerald-600 text-white text-xs font-semibold hover:bg-emerald-700 transition-colors shadow-xs disabled:opacity-40 cursor-pointer"
          >
            <Save class="w-3.5 h-3.5" />
            <span>{{ isSavingGrades ? 'Menyimpan...' : 'Simpan Nilai' }}</span>
            <span v-if="hasUnsavedChanges" class="w-2 h-2 rounded-full bg-amber-300 animate-pulse"></span>
          </button>

          <!-- Ekspor Excel -->
          <button
            @click="exportExcel"
            class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-md bg-white border border-brand-border text-brand-dark text-xs font-semibold hover:bg-brand-cream transition-colors shadow-xs cursor-pointer"
          >
            <FileSpreadsheet class="w-3.5 h-3.5 text-emerald-600" />
            <span>Ekspor Excel</span>
          </button>
        </div>
      </div>

      <!-- Ringkasan Statistik Cepat (4 Stat Cards Konsisten) -->
      <div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Rata-rata Kelas</span>
            <TrendingUp class="w-4 h-4 text-brand-primary" />
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">{{ overview?.stats?.average_score ?? 0 }}</p>
          <p class="text-[10px] text-brand-muted mt-0.5">Skor kumulatif kelas</p>
        </div>

        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Batas KKM Mapel</span>
            <Award class="w-4 h-4 text-brand-goldDark" />
          </div>
          <div class="flex items-center gap-2 mt-1">
            <p class="text-xl font-bold text-brand-dark">{{ overview?.settings?.kkm ?? 75 }}</p>
            <span 
              v-if="overview?.settings?.is_locked"
              class="text-[10px] px-1.5 py-0.5 rounded bg-rose-100 text-rose-800 font-bold flex items-center gap-1"
            >
              <Lock class="w-2.5 h-2.5" /> Terkunci
            </span>
            <span 
              v-else
              class="text-[10px] px-1.5 py-0.5 rounded bg-emerald-100 text-emerald-800 font-bold flex items-center gap-1"
            >
              <Unlock class="w-2.5 h-2.5" /> Terbuka
            </span>
          </div>
          <p class="text-[10px] text-brand-muted mt-0.5">Standar kelulusan</p>
        </div>

        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Siswa Tuntas</span>
            <CheckCircle2 class="w-4 h-4 text-emerald-600" />
          </div>
          <p class="text-xl font-bold text-emerald-700 mt-1">
            {{ overview?.stats?.passed_count ?? 0 }}
            <span class="text-xs font-normal text-brand-muted">({{ overview?.stats?.passing_rate ?? 0 }}%)</span>
          </p>
          <p class="text-[10px] text-brand-muted mt-0.5">Memenuhi batas KKM</p>
        </div>

        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Siswa Remidi</span>
            <AlertCircle class="w-4 h-4 text-rose-600" />
          </div>
          <p class="text-xl font-bold text-rose-700 mt-1">{{ overview?.stats?.remedial_count ?? 0 }}</p>
          <p class="text-[10px] text-brand-muted mt-0.5">Perlu perbaikan nilai</p>
        </div>
      </div>

      <!-- Container Utama Buku Nilai -->
      <div class="bg-brand-surface rounded-lg border border-brand-border overflow-hidden shadow-xs">

        <!-- Toolbar Kontrol: Selektor Rombel & Tombol Operasional -->
        <div class="p-3.5 border-b border-brand-border bg-brand-cream/30 space-y-3 text-xs">
          
          <!-- Baris 1: Selektor Rombel & Informasi Periode -->
          <div class="flex flex-col md:flex-row md:items-center justify-between gap-3">
            <div class="flex flex-wrap items-center gap-2">
              <label class="font-bold text-brand-dark flex items-center gap-1.5">
                <span>Pilih Kelas & Mata Pelajaran:</span>
              </label>
              <select
                v-model="selectedCourseId"
                class="min-w-[280px] sm:min-w-[340px] font-semibold px-3 py-1.5 rounded-md border border-brand-border bg-white text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none cursor-pointer"
              >
                <option v-for="c in selectorCourses" :key="c.course_id" :value="c.course_id">
                  [{{ c.class_name }}] {{ c.subject_name }} &bull; {{ c.teacher_name || 'Tanpa Guru' }} ({{ c.student_count }} Siswa)
                </option>
              </select>
            </div>

            <!-- Periode & Info Guru -->
            <div class="flex items-center gap-2 text-xs text-brand-muted">
              <span class="px-2 py-0.5 rounded bg-brand-cream border border-brand-border font-medium text-brand-dark">
                T.A. {{ overview?.academic_year_name || '-' }} ({{ overview?.semester_name || '-' }})
              </span>
              <span v-if="overview?.teacher_name" class="px-2 py-0.5 rounded bg-brand-cream border border-brand-border font-medium text-brand-dark">
                Guru: {{ overview.teacher_name }}
              </span>
            </div>
          </div>

          <!-- Baris 2: Tombol Operasional & Pencarian Siswa -->
          <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-2 pt-2 border-t border-brand-border/60">
            <div class="flex flex-wrap items-center gap-2">
              <!-- Tambah Komponen -->
              <button
                @click="openCreateItemModal"
                :disabled="overview?.settings?.is_locked"
                class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark transition-colors disabled:opacity-40 cursor-pointer shadow-xs"
              >
                <Plus class="w-3.5 h-3.5" />
                <span>Komponen</span>
              </button>

              <!-- Tarik Nilai CBT -->
              <button
                @click="openSyncCBTModal"
                :disabled="overview?.settings?.is_locked"
                class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded bg-white border border-brand-border text-brand-dark text-xs font-semibold hover:bg-brand-cream transition-colors disabled:opacity-40 cursor-pointer"
              >
                <span>Tarik Nilai CBT</span>
              </button>

              <!-- Tarik Nilai Tugas -->
              <button
                @click="openSyncAssignmentModal"
                :disabled="overview?.settings?.is_locked"
                class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded bg-white border border-brand-border text-brand-dark text-xs font-semibold hover:bg-brand-cream transition-colors disabled:opacity-40 cursor-pointer"
              >
                <span>Tarik Tugas</span>
              </button>

              <!-- Katrol Nilai -->
              <button
                @click="openCurveModal()"
                :disabled="overview?.settings?.is_locked || !overview?.items?.length"
                class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded bg-white border border-brand-border text-brand-dark text-xs font-semibold hover:bg-brand-cream transition-colors disabled:opacity-40 cursor-pointer"
              >
                <span>Katrol Nilai</span>
              </button>

              <!-- Bobot & Kunci -->
              <button
                @click="openSettingsModal"
                class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded bg-white border border-brand-border text-brand-dark text-xs font-semibold hover:bg-brand-cream transition-colors cursor-pointer"
              >
                <span>Bobot & Kunci</span>
              </button>
            </div>

            <!-- Pencarian Siswa -->
            <div class="relative w-full sm:w-56">
              <Search class="w-3.5 h-3.5 text-brand-muted absolute left-2.5 top-1/2 -translate-y-1/2" />
              <input
                v-model="searchQuery"
                type="text"
                placeholder="Cari siswa atau NISN..."
                class="w-full text-xs pl-8 pr-3 py-1.5 rounded border border-brand-border bg-white text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
              />
            </div>
          </div>

        </div>

        <!-- Area Konten / Tabel Ledger -->
        <div>
          <div v-if="isLoadingOverview" class="h-64 flex flex-col items-center justify-center text-brand-muted">
            <RefreshCw class="w-7 h-7 animate-spin text-brand-primary mb-2" />
            <p class="text-xs">Memuat kisi buku nilai...</p>
          </div>

          <div v-else-if="!overview" class="h-64 flex flex-col items-center justify-center text-brand-muted p-8">
            <Award class="w-10 h-10 text-brand-muted/40 mb-2" />
            <p class="text-sm font-semibold text-brand-dark">Pilih kursus untuk melihat buku nilai</p>
            <p class="text-xs text-brand-muted">Gunakan pemilih kelas & mata pelajaran di atas.</p>
          </div>

          <div v-else class="overflow-x-auto">
            <table class="w-full text-left border-collapse text-xs">
              
              <!-- Multi-Level Table Header -->
              <thead>
                <!-- Baris 1: Kategori Utama -->
                <tr class="bg-brand-surface text-brand-dark font-semibold border-b border-brand-border">
                  <th colspan="3" class="px-3 py-2 text-center border-r border-brand-border">
                    Identitas Siswa ({{ filteredStudents.length }} Siswa)
                  </th>

                  <!-- Kelompok Formatif -->
                  <th 
                    :colspan="formativeItems.length > 0 ? formativeItems.length + 1 : 1" 
                    class="px-3 py-2 text-center border-r border-brand-border bg-sky-50/50 text-sky-900"
                  >
                    Formatif (Bobot: {{ overview.settings?.formative_weight ?? 40 }}%)
                  </th>

                  <!-- Kelompok Sumatif -->
                  <th 
                    :colspan="summativeItems.length > 0 ? summativeItems.length + 1 : 1" 
                    class="px-3 py-2 text-center border-r border-brand-border bg-indigo-50/50 text-indigo-900"
                  >
                    Sumatif (Bobot: {{ overview.settings?.summative_weight ?? 60 }}%)
                  </th>

                  <!-- Nilai Akhir & Rapor -->
                  <th colspan="3" class="px-3 py-2 text-center bg-amber-50/50 text-amber-900">
                    Nilai Akhir Rapor (KKM: {{ overview.settings?.kkm ?? 75 }})
                  </th>
                </tr>

                <!-- Baris 2: Kolom Komponen & Nilai -->
                <tr class="bg-brand-cream/60 text-brand-dark font-medium border-b border-brand-border text-[11px]">
                  <th class="w-10 px-2 py-2 text-center border-r border-brand-border">No</th>
                  <th class="w-24 px-2 py-2 border-r border-brand-border">NISN</th>
                  <th class="min-w-[180px] px-3 py-2 border-r border-brand-border">Nama Lengkap</th>

                  <!-- Kolom-kolom Formatif -->
                  <th 
                    v-for="it in formativeItems" 
                    :key="it.id"
                    class="min-w-[110px] px-2 py-1.5 text-center border-r border-brand-border bg-sky-50/20"
                  >
                    <div class="flex items-center justify-between gap-1">
                      <span class="truncate font-semibold text-brand-dark" :title="it.name">{{ it.name }}</span>
                      <div class="flex items-center gap-0.5">
                        <button 
                          @click="openEditItemModal(it)" 
                          class="p-0.5 text-brand-muted hover:text-brand-primary rounded cursor-pointer"
                          title="Edit Komponen"
                        >
                          <Edit2 class="w-2.5 h-2.5" />
                        </button>
                        <button 
                          @click="deleteItem(it)" 
                          class="p-0.5 text-brand-muted hover:text-rose-600 rounded cursor-pointer"
                          title="Hapus Komponen"
                        >
                          <Trash2 class="w-2.5 h-2.5" />
                        </button>
                      </div>
                    </div>
                    <div class="flex items-center justify-center gap-1 text-[10px] text-brand-muted mt-0.5">
                      <span class="px-1 py-0.2 rounded bg-sky-100 text-sky-800 font-medium">{{ it.weight }}%</span>
                      <span v-if="it.item_type === 'cbt_exam'" class="text-blue-600 font-semibold">CBT</span>
                      <span v-else-if="it.item_type === 'assignment'" class="text-amber-600 font-semibold">Tugas</span>
                      <span v-else class="text-gray-500">Manual</span>
                    </div>
                  </th>
                  <th v-if="formativeItems.length === 0" class="px-3 py-2 text-center text-brand-muted italic border-r border-brand-border">
                    Belum ada komponen
                  </th>
                  <th class="w-16 px-2 py-2 text-center font-bold text-sky-900 border-r border-brand-border bg-sky-100/50">
                    Rata NF
                  </th>

                  <!-- Kolom-kolom Sumatif -->
                  <th 
                    v-for="it in summativeItems" 
                    :key="it.id"
                    class="min-w-[110px] px-2 py-1.5 text-center border-r border-brand-border bg-indigo-50/20"
                  >
                    <div class="flex items-center justify-between gap-1">
                      <span class="truncate font-semibold text-brand-dark" :title="it.name">{{ it.name }}</span>
                      <div class="flex items-center gap-0.5">
                        <button 
                          @click="openEditItemModal(it)" 
                          class="p-0.5 text-brand-muted hover:text-brand-primary rounded cursor-pointer"
                          title="Edit Komponen"
                        >
                          <Edit2 class="w-2.5 h-2.5" />
                        </button>
                        <button 
                          @click="deleteItem(it)" 
                          class="p-0.5 text-brand-muted hover:text-rose-600 rounded cursor-pointer"
                          title="Hapus Komponen"
                        >
                          <Trash2 class="w-2.5 h-2.5" />
                        </button>
                      </div>
                    </div>
                    <div class="flex items-center justify-center gap-1 text-[10px] text-brand-muted mt-0.5">
                      <span class="px-1 py-0.2 rounded bg-indigo-100 text-indigo-800 font-medium">{{ it.weight }}%</span>
                      <span v-if="it.item_type === 'cbt_exam'" class="text-blue-600 font-semibold">CBT</span>
                      <span v-else-if="it.item_type === 'assignment'" class="text-amber-600 font-semibold">Tugas</span>
                      <span v-else class="text-gray-500">Manual</span>
                    </div>
                  </th>
                  <th v-if="summativeItems.length === 0" class="px-3 py-2 text-center text-brand-muted italic border-r border-brand-border">
                    Belum ada komponen
                  </th>
                  <th class="w-16 px-2 py-2 text-center font-bold text-indigo-900 border-r border-brand-border bg-indigo-100/50">
                    Rata NS
                  </th>

                  <!-- Kolom Hasil Akhir -->
                  <th class="w-16 px-2 py-2 text-center font-bold text-amber-900 border-r border-brand-border bg-amber-100/40">
                    Nilai Akhir
                  </th>
                  <th class="w-12 px-2 py-2 text-center font-bold text-brand-dark border-r border-brand-border bg-amber-100/40">
                    Predikat
                  </th>
                  <th class="w-20 px-2 py-2 text-center font-bold text-brand-dark bg-amber-100/40">
                    Status
                  </th>
                </tr>
              </thead>

              <!-- Body Tabel Siswa -->
              <tbody class="divide-y divide-brand-border">
                <tr 
                  v-for="(st, idx) in filteredStudents" 
                  :key="st.student_id"
                  class="hover:bg-brand-cream/30 transition-colors"
                >
                  <td class="px-2 py-1.5 text-center text-brand-muted border-r border-brand-border">{{ idx + 1 }}</td>
                  <td class="px-2 py-1.5 font-mono text-[11px] text-brand-muted border-r border-brand-border">{{ st.student_number || '-' }}</td>
                  <td class="px-3 py-1.5 font-medium text-brand-dark border-r border-brand-border truncate max-w-[200px]" :title="st.full_name">
                    {{ st.full_name }}
                  </td>

                  <!-- Input Sel Formatif -->
                  <td 
                    v-for="it in formativeItems" 
                    :key="it.id"
                    class="px-1.5 py-1 text-center border-r border-brand-border bg-sky-50/10"
                  >
                    <div class="relative flex items-center justify-center">
                      <input
                        type="number"
                        step="0.1"
                        min="0"
                        max="100"
                        :value="getCellValue(st, it.id)"
                        :disabled="overview?.settings?.is_locked"
                        @input="handleCellChange(st.student_id, it.id, $event.target.value)"
                        class="w-16 text-center text-xs py-1 px-1 rounded border border-brand-border/60 bg-white text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary disabled:bg-gray-100 font-semibold"
                        :class="{
                          'text-rose-600': getCellValue(st, it.id) < (it.kkm || 75),
                          'border-amber-400 bg-amber-50/50': `${st.student_id}_${it.id}` in editedCells
                        }"
                      />
                      <span 
                        v-if="isCellCurved(st, it.id)" 
                        class="absolute -top-1 -right-1 text-[9px] font-bold text-indigo-600 bg-indigo-50 border border-indigo-200 rounded px-0.5 cursor-help"
                        :title="`Nilai Murni Asli: ${getCellRawScore(st, it.id)}`"
                      >
                        *
                      </span>
                    </div>
                  </td>
                  <td v-if="formativeItems.length === 0" class="border-r border-brand-border"></td>
                  <td class="px-2 py-1.5 text-center font-bold text-sky-900 border-r border-brand-border bg-sky-50/30">
                    {{ st.formative_avg }}
                  </td>

                  <!-- Input Sel Sumatif -->
                  <td 
                    v-for="it in summativeItems" 
                    :key="it.id"
                    class="px-1.5 py-1 text-center border-r border-brand-border bg-indigo-50/10"
                  >
                    <div class="relative flex items-center justify-center">
                      <input
                        type="number"
                        step="0.1"
                        min="0"
                        max="100"
                        :value="getCellValue(st, it.id)"
                        :disabled="overview?.settings?.is_locked"
                        @input="handleCellChange(st.student_id, it.id, $event.target.value)"
                        class="w-16 text-center text-xs py-1 px-1 rounded border border-brand-border/60 bg-white text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary disabled:bg-gray-100 font-semibold"
                        :class="{
                          'text-rose-600': getCellValue(st, it.id) < (it.kkm || 75),
                          'border-amber-400 bg-amber-50/50': `${st.student_id}_${it.id}` in editedCells
                        }"
                      />
                      <span 
                        v-if="isCellCurved(st, it.id)" 
                        class="absolute -top-1 -right-1 text-[9px] font-bold text-indigo-600 bg-indigo-50 border border-indigo-200 rounded px-0.5 cursor-help"
                        :title="`Nilai Murni Asli: ${getCellRawScore(st, it.id)}`"
                      >
                        *
                      </span>
                    </div>
                  </td>
                  <td v-if="summativeItems.length === 0" class="border-r border-brand-border"></td>
                  <td class="px-2 py-1.5 text-center font-bold text-indigo-900 border-r border-brand-border bg-indigo-50/30">
                    {{ st.summative_avg }}
                  </td>

                  <!-- Nilai Akhir & Predikat -->
                  <td 
                    class="px-2 py-1.5 text-center font-bold border-r border-brand-border bg-amber-50/20"
                    :class="st.is_passed ? 'text-emerald-700' : 'text-rose-600'"
                  >
                    {{ st.final_score }}
                  </td>
                  <td class="px-2 py-1.5 text-center font-bold text-brand-dark border-r border-brand-border bg-amber-50/20">
                    {{ st.predicate }}
                  </td>
                  <td class="px-2 py-1.5 text-center bg-amber-50/20">
                    <span 
                      v-if="st.is_passed"
                      class="inline-block text-[10px] font-bold px-1.5 py-0.5 rounded bg-emerald-100 text-emerald-800"
                    >
                      TUNTAS
                    </span>
                    <span 
                      v-else
                      class="inline-block text-[10px] font-bold px-1.5 py-0.5 rounded bg-rose-100 text-rose-800"
                    >
                      REMIDI
                    </span>
                  </td>
                </tr>

                <tr v-if="filteredStudents.length === 0">
                  <td :colspan="6 + formativeItems.length + summativeItems.length" class="px-4 py-8 text-center text-brand-muted">
                    Tidak ditemukan siswa yang cocok dengan pencarian "{{ searchQuery }}".
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <!-- Bottom Footer Bar -->
          <div class="px-4 py-2.5 bg-brand-surface border-t border-brand-border flex flex-wrap items-center justify-between text-xs text-brand-muted">
            <div class="flex items-center gap-3">
              <span>Total Siswa: <strong class="text-brand-dark">{{ overview?.students?.length || 0 }}</strong></span>
              <span>Komponen Penilaian: <strong class="text-brand-dark">{{ overview?.items?.length || 0 }} Kolom</strong></span>
              <span v-if="overview?.settings?.is_locked" class="text-rose-600 flex items-center gap-1 font-semibold">
                <Lock class="w-3 h-3" /> Buku nilai berstatus terkunci untuk rapor resmi
              </span>
            </div>
            <div>
              <span class="text-[11px]">* Tanda bintang menunjukkan nilai hasil penyesuaian (katrol)</span>
            </div>
          </div>

        </div>

      </div>

      <!-- Modal Tambah Komponen Nilai -->
      <BaseModal
        :is-open="showCreateItemModal"
        title="Tambah Komponen Penilaian"
        max-width="max-w-md"
        @close="showCreateItemModal = false"
      >
        <form @submit.prevent="submitCreateItem" class="space-y-3.5">
          <div>
            <label class="block text-xs font-semibold text-brand-dark mb-1">Nama Komponen Penilaian *</label>
            <input
              v-model="itemForm.name"
              type="text"
              required
              placeholder="Contoh: Tugas 1, Kuis Harian, Proyek Kelompok"
              class="w-full text-xs px-3 py-2 rounded border border-brand-border bg-white text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
            />
          </div>

          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="block text-xs font-semibold text-brand-dark mb-1">Kategori *</label>
              <select
                v-model="itemForm.category"
                class="w-full text-xs px-3 py-2 rounded border border-brand-border bg-white text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
              >
                <option value="formative">Formatif (Tugas/Kuis)</option>
                <option value="summative">Sumatif (Ujian/STS/SAS)</option>
              </select>
            </div>

            <div>
              <label class="block text-xs font-semibold text-brand-dark mb-1">Bobot Relatif (%) *</label>
              <input
                v-model="itemForm.weight"
                type="number"
                step="1"
                min="1"
                max="100"
                required
                class="w-full text-xs px-3 py-2 rounded border border-brand-border bg-white text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
              />
            </div>
          </div>

          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="block text-xs font-semibold text-brand-dark mb-1">Skor Maksimal</label>
              <input
                v-model="itemForm.max_score"
                type="number"
                step="1"
                min="10"
                max="100"
                class="w-full text-xs px-3 py-2 rounded border border-brand-border bg-white text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
              />
            </div>

            <div>
              <label class="block text-xs font-semibold text-brand-dark mb-1">Batas KKM</label>
              <input
                v-model="itemForm.kkm"
                type="number"
                step="1"
                min="0"
                max="100"
                class="w-full text-xs px-3 py-2 rounded border border-brand-border bg-white text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
              />
            </div>
          </div>

          <div class="pt-3 border-t border-brand-border flex justify-end gap-2">
            <button
              type="button"
              @click="showCreateItemModal = false"
              class="px-3 py-1.5 text-xs font-semibold rounded border border-brand-border text-brand-dark hover:bg-brand-cream"
            >
              Batal
            </button>
            <button
              type="submit"
              :disabled="isSubmittingItem"
              class="px-4 py-1.5 text-xs font-semibold rounded bg-brand-primary text-white hover:bg-brand-primaryDark disabled:opacity-50"
            >
              {{ isSubmittingItem ? 'Menyimpan...' : 'Simpan Komponen' }}
            </button>
          </div>
        </form>
      </BaseModal>

      <!-- Modal Edit Komponen Nilai -->
      <BaseModal
        :is-open="showEditItemModal"
        title="Ubah Komponen Penilaian"
        max-width="max-w-md"
        @close="showEditItemModal = false"
      >
        <form v-if="editingItem" @submit.prevent="submitEditItem" class="space-y-3.5">
          <div>
            <label class="block text-xs font-semibold text-brand-dark mb-1">Nama Komponen Penilaian *</label>
            <input
              v-model="editingItem.name"
              type="text"
              required
              class="w-full text-xs px-3 py-2 rounded border border-brand-border bg-white text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
            />
          </div>

          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="block text-xs font-semibold text-brand-dark mb-1">Kategori *</label>
              <select
                v-model="editingItem.category"
                class="w-full text-xs px-3 py-2 rounded border border-brand-border bg-white text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
              >
                <option value="formative">Formatif (Tugas/Kuis)</option>
                <option value="summative">Sumatif (Ujian/STS/SAS)</option>
              </select>
            </div>

            <div>
              <label class="block text-xs font-semibold text-brand-dark mb-1">Bobot Relatif (%) *</label>
              <input
                v-model="editingItem.weight"
                type="number"
                step="1"
                min="1"
                max="100"
                required
                class="w-full text-xs px-3 py-2 rounded border border-brand-border bg-white text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
              />
            </div>
          </div>

          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="block text-xs font-semibold text-brand-dark mb-1">Skor Maksimal</label>
              <input
                v-model="editingItem.max_score"
                type="number"
                step="1"
                min="10"
                max="100"
                class="w-full text-xs px-3 py-2 rounded border border-brand-border bg-white text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
              />
            </div>

            <div>
              <label class="block text-xs font-semibold text-brand-dark mb-1">Batas KKM</label>
              <input
                v-model="editingItem.kkm"
                type="number"
                step="1"
                min="0"
                max="100"
                class="w-full text-xs px-3 py-2 rounded border border-brand-border bg-white text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
              />
            </div>
          </div>

          <div class="pt-3 border-t border-brand-border flex justify-end gap-2">
            <button
              type="button"
              @click="showEditItemModal = false"
              class="px-3 py-1.5 text-xs font-semibold rounded border border-brand-border text-brand-dark hover:bg-brand-cream"
            >
              Batal
            </button>
            <button
              type="submit"
              :disabled="isSubmittingItem"
              class="px-4 py-1.5 text-xs font-semibold rounded bg-brand-primary text-white hover:bg-brand-primaryDark disabled:opacity-50"
            >
              {{ isSubmittingItem ? 'Menyimpan...' : 'Perbarui Komponen' }}
            </button>
          </div>
        </form>
      </BaseModal>

      <!-- Modal Tarik Nilai CBT Exam Center -->
      <BaseModal
        :is-open="showSyncCBTModal"
        title="Tarik Nilai Ujian CBT Sekolah"
        :subtitle="(overview?.class_name ? 'Kelas ' + overview.class_name + ' • ' : '') + (overview?.subject_name || '')"
        max-width="max-w-xl"
        @close="showSyncCBTModal = false"
      >
        <div class="space-y-3">
          <p class="text-xs text-brand-muted">
            Daftar jadwal ujian CBT untuk mata pelajaran dan rombel ini yang dapat ditarik nilainya ke buku nilai:
          </p>

          <div v-if="isLoadingCBT" class="py-8 flex justify-center text-brand-muted">
            <RefreshCw class="w-6 h-6 animate-spin text-brand-primary" />
          </div>

          <div v-else-if="availableCBTExams.length === 0" class="py-8 text-center text-brand-muted bg-brand-cream/40 rounded border border-brand-border px-4">
            <CalendarCheck class="w-8 h-8 text-brand-muted/40 mx-auto mb-2" />
            <p class="text-xs font-semibold text-brand-dark">Tidak ada jadwal ujian CBT yang tersedia</p>
            <p class="text-[11px] text-brand-muted max-w-md mx-auto mt-1">
              Tidak ditemukan jadwal ujian CBT untuk rombel dan mapel ini. Pastikan Anda telah memilih kelas & mata pelajaran yang sesuai pada dropdown selektor buku nilai di atas.
            </p>
          </div>

          <div v-else class="space-y-2 max-h-72 overflow-y-auto">
            <div 
              v-for="exam in availableCBTExams" 
              :key="exam.schedule_id"
              class="p-3 rounded-lg border border-brand-border bg-white flex items-center justify-between gap-3 hover:border-brand-primary/50 transition-colors"
            >
              <div>
                <div class="flex items-center gap-1.5 flex-wrap">
                  <h4 class="text-xs font-bold text-brand-dark">{{ exam.event_title }}</h4>
                  <span v-if="exam.is_grades_recapitulated" class="text-[10px] px-1.5 py-0.5 rounded bg-emerald-100 text-emerald-800 font-medium">
                    Disahkan
                  </span>
                  <span v-else class="text-[10px] px-1.5 py-0.5 rounded bg-amber-100 text-amber-800 font-medium">
                    Belum Direkap
                  </span>
                  <span v-if="exam.is_already_synced" class="text-[10px] px-1.5 py-0.5 rounded bg-sky-100 text-sky-800 font-medium">
                    Tersinkron
                  </span>
                </div>
                <p class="text-[11px] text-brand-muted mt-0.5">
                  Tanggal: {{ exam.exam_date || '-' }} &bull; Peserta: {{ exam.participant_qty }} Siswa &bull; Rata-rata: {{ exam.average_score }}
                </p>
              </div>

              <button
                @click="executeSyncCBT(exam)"
                :disabled="syncingScheduleId === exam.schedule_id || exam.participant_qty === 0"
                class="px-3 py-1.5 text-xs font-semibold rounded bg-sky-600 text-white hover:bg-sky-700 transition-colors flex items-center gap-1.5 shrink-0 disabled:opacity-50 cursor-pointer"
                :title="exam.participant_qty === 0 ? 'Belum ada pengerjaan siswa yang dikumpulkan pada jadwal ini' : 'Tarik nilai siswa ke buku nilai'"
              >
                <RefreshCw v-if="syncingScheduleId === exam.schedule_id" class="w-3 h-3 animate-spin" />
                <span>{{ exam.is_already_synced ? 'Tarik Ulang' : 'Tarik ke Buku Nilai' }}</span>
              </button>
            </div>
          </div>
        </div>
      </BaseModal>

      <!-- Modal Tarik Nilai Tugas Kursus -->
      <BaseModal
        :is-open="showSyncAssignmentModal"
        title="Tarik Nilai Tugas Kelas"
        max-width="max-w-xl"
        @close="showSyncAssignmentModal = false"
      >
        <div class="space-y-3">
          <p class="text-xs text-brand-muted">
            Daftar penugasan kelas yang sudah dinilai dan siap ditarik ke buku nilai:
          </p>

          <div v-if="isLoadingAssignments" class="py-8 flex justify-center text-brand-muted">
            <RefreshCw class="w-6 h-6 animate-spin text-brand-primary" />
          </div>

          <div v-else-if="availableAssignments.length === 0" class="py-8 text-center text-brand-muted bg-brand-cream/40 rounded border border-brand-border">
            <BookOpen class="w-8 h-8 text-brand-muted/40 mx-auto mb-2" />
            <p class="text-xs font-semibold text-brand-dark">Belum ada tugas kelas yang dinilai</p>
            <p class="text-[11px] text-brand-muted">Tugas dapat dibuat dan dinilai pada modul Kursus dan Mapel.</p>
          </div>

          <div v-else class="space-y-2 max-h-72 overflow-y-auto">
            <div 
              v-for="assign in availableAssignments" 
              :key="assign.assignment_id"
              class="p-3 rounded-lg border border-brand-border bg-white flex items-center justify-between gap-3 hover:border-brand-primary/50 transition-colors"
            >
              <div>
                <div class="flex items-center gap-2">
                  <h4 class="text-xs font-bold text-brand-dark">{{ assign.title }}</h4>
                  <span v-if="assign.is_already_synced" class="text-[10px] px-1.5 py-0.2 rounded bg-amber-100 text-amber-800 font-medium">
                    Tersinkron
                  </span>
                </div>
                <p class="text-[11px] text-brand-muted">
                  Batas Waktu: {{ new Date(assign.due_date).toLocaleDateString('id-ID') }} &bull; Dinilai: {{ assign.submission_count }} Siswa
                </p>
              </div>

              <button
                @click="executeSyncAssignment(assign)"
                :disabled="syncingAssignmentId === assign.assignment_id"
                class="px-3 py-1.5 text-xs font-semibold rounded bg-amber-600 text-white hover:bg-amber-700 transition-colors flex items-center gap-1.5 shrink-0 disabled:opacity-50 cursor-pointer"
              >
                <RefreshCw v-if="syncingAssignmentId === assign.assignment_id" class="w-3 h-3 animate-spin" />
                <span>{{ assign.is_already_synced ? 'Tarik Ulang' : 'Tarik ke Buku Nilai' }}</span>
              </button>
            </div>
          </div>
        </div>
      </BaseModal>

      <!-- Modal Mesin Katrol Nilai (Score Curve Normalization) -->
      <BaseModal
        :is-open="showCurveModal"
        title="Mesin Katrol Nilai (Score Curve Normalization)"
        max-width="max-w-lg"
        @close="showCurveModal = false"
      >
        <form @submit.prevent="submitCurve" class="space-y-3.5">
          <div>
            <label class="block text-xs font-semibold text-brand-dark mb-1">Pilih Komponen Nilai Sasaran *</label>
            <select
              v-model="curveForm.grade_item_id"
              required
              class="w-full text-xs px-3 py-2 rounded border border-brand-border bg-white text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
            >
              <option v-for="it in overview?.items" :key="it.id" :value="it.id">
                [{{ it.category === 'formative' ? 'Formatif' : 'Sumatif' }}] {{ it.name }}
              </option>
            </select>
          </div>

          <div>
            <label class="block text-xs font-semibold text-brand-dark mb-1">Metode Katrol Nilai *</label>
            <div class="grid grid-cols-2 gap-2 text-xs">
              
              <label 
                class="p-2.5 rounded-lg border cursor-pointer transition-all flex flex-col gap-1"
                :class="curveForm.method === 'linear_kkm' ? 'border-indigo-600 bg-indigo-50/50' : 'border-brand-border bg-white hover:bg-brand-cream/30'"
              >
                <div class="flex items-center gap-2">
                  <input type="radio" value="linear_kkm" v-model="curveForm.method" class="text-indigo-600" />
                  <span class="font-bold text-brand-dark">Katrol Linier KKM</span>
                </div>
                <p class="text-[10px] text-brand-muted">Mengangkat nilai terendah ke batas KKM secara proporsional linier.</p>
              </label>

              <label 
                class="p-2.5 rounded-lg border cursor-pointer transition-all flex flex-col gap-1"
                :class="curveForm.method === 'flat_addition' ? 'border-indigo-600 bg-indigo-50/50' : 'border-brand-border bg-white hover:bg-brand-cream/30'"
              >
                <div class="flex items-center gap-2">
                  <input type="radio" value="flat_addition" v-model="curveForm.method" class="text-indigo-600" />
                  <span class="font-bold text-brand-dark">Tambah Bonus Poin</span>
                </div>
                <p class="text-[10px] text-brand-muted">Menambahkan bonus poin rata ke semua siswa (maksimal 100).</p>
              </label>

              <label 
                class="p-2.5 rounded-lg border cursor-pointer transition-all flex flex-col gap-1"
                :class="curveForm.method === 'remedial_cap' ? 'border-indigo-600 bg-indigo-50/50' : 'border-brand-border bg-white hover:bg-brand-cream/30'"
              >
                <div class="flex items-center gap-2">
                  <input type="radio" value="remedial_cap" v-model="curveForm.method" class="text-indigo-600" />
                  <span class="font-bold text-brand-dark">Patok Batas KKM</span>
                </div>
                <p class="text-[10px] text-brand-muted">Mengganti nilai di bawah KKM menjadi pas batas tuntas KKM.</p>
              </label>

              <label 
                class="p-2.5 rounded-lg border cursor-pointer transition-all flex flex-col gap-1"
                :class="curveForm.method === 'reset_raw' ? 'border-rose-600 bg-rose-50/50' : 'border-brand-border bg-white hover:bg-brand-cream/30'"
              >
                <div class="flex items-center gap-2">
                  <input type="radio" value="reset_raw" v-model="curveForm.method" class="text-rose-600" />
                  <span class="font-bold text-rose-800">Kembalikan ke Murni</span>
                </div>
                <p class="text-[10px] text-brand-muted">Menghapus seluruh efek katrol dan memakai nilai murni pengerjaan.</p>
              </label>

            </div>
          </div>

          <!-- Parameter Metode Tambahan -->
          <div v-if="curveForm.method === 'linear_kkm'" class="p-3 rounded bg-indigo-50/40 border border-indigo-200">
            <label class="block text-xs font-semibold text-brand-dark mb-1">Target Batas Minimum KKM</label>
            <input
              v-model="curveForm.target_kkm"
              type="number"
              step="1"
              min="50"
              max="95"
              class="w-full text-xs px-3 py-1.5 rounded border border-brand-border bg-white text-brand-dark"
            />
          </div>

          <div v-else-if="curveForm.method === 'flat_addition'" class="p-3 rounded bg-indigo-50/40 border border-indigo-200">
            <label class="block text-xs font-semibold text-brand-dark mb-1">Jumlah Bonus Poin yang Ditambahkan</label>
            <input
              v-model="curveForm.bonus_points"
              type="number"
              step="0.5"
              min="1"
              max="30"
              class="w-full text-xs px-3 py-1.5 rounded border border-brand-border bg-white text-brand-dark"
            />
          </div>

          <div v-else-if="curveForm.method === 'remedial_cap'" class="p-3 rounded bg-indigo-50/40 border border-indigo-200">
            <label class="block text-xs font-semibold text-brand-dark mb-1">Batas Nilai Tuntas Remedial</label>
            <input
              v-model="curveForm.remedial_cap"
              type="number"
              step="1"
              min="60"
              max="90"
              class="w-full text-xs px-3 py-1.5 rounded border border-brand-border bg-white text-brand-dark"
            />
          </div>

          <div class="p-2.5 rounded bg-brand-cream border border-brand-border text-[11px] text-brand-dark flex items-start gap-2">
            <Info class="w-4 h-4 text-brand-primary shrink-0 mt-0.5" />
            <span>
              <strong>Prinsip Raw CBT Score:</strong> Nilai asli pengerjaan siswa di sistem CBT selalu tersimpan utuh dan tidak akan hilang. Anda dapat mengembalikan ke nilai murni kapan saja.
            </span>
          </div>

          <div class="pt-3 border-t border-brand-border flex justify-end gap-2">
            <button
              type="button"
              @click="showCurveModal = false"
              class="px-3 py-1.5 text-xs font-semibold rounded border border-brand-border text-brand-dark hover:bg-brand-cream"
            >
              Batal
            </button>
            <button
              type="submit"
              :disabled="isSubmittingCurve"
              class="px-4 py-1.5 text-xs font-semibold rounded bg-indigo-600 text-white hover:bg-indigo-700 disabled:opacity-50 cursor-pointer"
            >
              {{ isSubmittingCurve ? 'Menerapkan...' : 'Terapkan Katrol' }}
            </button>
          </div>
        </form>
      </BaseModal>

      <!-- Modal Pengaturan Bobot & Kunci Buku Nilai -->
      <BaseModal
        :is-open="showSettingsModal"
        title="Konfigurasi Bobot & Kunci Buku Nilai"
        max-width="max-w-md"
        @close="showSettingsModal = false"
      >
        <form @submit.prevent="submitSettings" class="space-y-3.5">
          <div>
            <label class="block text-xs font-semibold text-brand-dark mb-1">Batas KKM Mata Pelajaran *</label>
            <input
              v-model="settingsForm.kkm"
              type="number"
              step="1"
              min="0"
              max="100"
              required
              class="w-full text-xs px-3 py-2 rounded border border-brand-border bg-white text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
            />
          </div>

          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="block text-xs font-semibold text-brand-dark mb-1">Bobot Formatif (%) *</label>
              <input
                v-model="settingsForm.formative_weight"
                type="number"
                step="1"
                min="0"
                max="100"
                required
                class="w-full text-xs px-3 py-2 rounded border border-brand-border bg-white text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
              />
            </div>

            <div>
              <label class="block text-xs font-semibold text-brand-dark mb-1">Bobot Sumatif (%) *</label>
              <input
                v-model="settingsForm.summative_weight"
                type="number"
                step="1"
                min="0"
                max="100"
                required
                class="w-full text-xs px-3 py-2 rounded border border-brand-border bg-white text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
              />
            </div>
          </div>

          <div class="p-2.5 rounded bg-sky-50 border border-sky-200 text-[11px] text-sky-900">
            Total Bobot: <strong>{{ (parseFloat(settingsForm.formative_weight) || 0) + (parseFloat(settingsForm.summative_weight) || 0) }}%</strong>
            (Rekomendasi akumulasi: 100%)
          </div>

          <!-- Kunci Buku Nilai -->
          <div class="pt-2 border-t border-brand-border">
            <label class="flex items-center gap-2.5 cursor-pointer select-none">
              <input
                v-model="settingsForm.is_locked"
                type="checkbox"
                class="w-4 h-4 text-brand-primary rounded border-brand-border focus:ring-brand-primary"
              />
              <div>
                <span class="text-xs font-bold text-brand-dark">Kunci Buku Nilai (Finalize)</span>
                <p class="text-[10px] text-brand-muted">Mencegah guru dan staf mengubah nilai sebelum penerbitan rapor resmi.</p>
              </div>
            </label>
          </div>

          <div class="pt-3 border-t border-brand-border flex justify-end gap-2">
            <button
              type="button"
              @click="showSettingsModal = false"
              class="px-3 py-1.5 text-xs font-semibold rounded border border-brand-border text-brand-dark hover:bg-brand-cream"
            >
              Batal
            </button>
            <button
              type="submit"
              :disabled="isSubmittingSettings"
              class="px-4 py-1.5 text-xs font-semibold rounded bg-brand-primary text-white hover:bg-brand-primaryDark disabled:opacity-50"
            >
              {{ isSubmittingSettings ? 'Menyimpan...' : 'Simpan Pengaturan' }}
            </button>
          </div>
        </form>
      </BaseModal>

    </div>
  </component>
</template>

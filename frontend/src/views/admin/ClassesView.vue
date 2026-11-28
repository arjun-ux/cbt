<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import AdminLayout from '@/layouts/AdminLayout.vue'
import BaseModal from '@/components/common/BaseModal.vue'
import { academicApi } from '@/api/academic'
import { useToastStore } from '@/stores/toast'
import { useConfirmStore } from '@/stores/confirm'
import {
  GraduationCap,
  Plus,
  Users,
  Search,
  ArrowUpDown,
  Trash2,
  Edit,
  Edit3,
  Table as TableIcon,
  LayoutGrid,
  Layers,
  Calendar,
  CheckCircle2
} from 'lucide-vue-next'

const toastStore = useToastStore()
const confirmStore = useConfirmStore()

// State Navigasi Sub-Tab: 'classes' (Daftar Rombel), 'academic-year' (Periode/T.A.)
const activeSubTab = ref('classes')

// Data State
const isLoading = ref(false)
const academicYears = ref([])
const activeYear = computed(() => academicYears.value.find(y => y.is_active) || null)
const classes = ref([])
const programs = ref([])
const teachers = ref([])

// Tampilan Rombel: 'table' (DataTable) atau 'cards' (Kartu Grid)
const rombelViewMode = ref('table')

// Filter & Search Rombel
const currentGrade = ref('all') // 'all', 7, 8, 9
const classesSearch = ref('')
const classesPage = ref(1)
const classesPageSize = ref(10)
const classesSortCol = ref('name') // 'name', 'grade', 'dept', 'teacher', 'count'
const classesSortDir = ref('asc')

// Statistik Rombel
const totalClasses = computed(() => classes.value.length)
const countGrade7 = computed(() => classes.value.filter(c => c.grade_level === 7).length)
const countGrade8 = computed(() => classes.value.filter(c => c.grade_level === 8).length)
const countGrade9 = computed(() => classes.value.filter(c => c.grade_level === 9).length)
const totalStudentsInClasses = computed(() => {
  return classes.value.reduce((acc, c) => acc + (c.student_count || 0), 0)
})

const filteredClasses = computed(() => {
  let list = classes.value.filter(item => {
    const matchesGrade = currentGrade.value === 'all' || item.grade_level === Number(currentGrade.value)
    const q = classesSearch.value.toLowerCase().trim()
    const matchesSearch = !q ||
      item.name.toLowerCase().includes(q) ||
      (item.department_name && item.department_name.toLowerCase().includes(q)) ||
      (item.department_code && item.department_code.toLowerCase().includes(q)) ||
      (item.homeroom_teacher_name && item.homeroom_teacher_name.toLowerCase().includes(q))
    return matchesGrade && matchesSearch
  })

  list.sort((a, b) => {
    let valA = ''
    let valB = ''
    if (classesSortCol.value === 'name') {
      valA = a.name.toLowerCase()
      valB = b.name.toLowerCase()
    } else if (classesSortCol.value === 'grade') {
      valA = a.grade_level
      valB = b.grade_level
    } else if (classesSortCol.value === 'dept') {
      valA = (a.department_name || '').toLowerCase()
      valB = (b.department_name || '').toLowerCase()
    } else if (classesSortCol.value === 'teacher') {
      valA = (a.homeroom_teacher_name || '').toLowerCase()
      valB = (b.homeroom_teacher_name || '').toLowerCase()
    } else if (classesSortCol.value === 'count') {
      valA = a.student_count
      valB = b.student_count
    }

    if (valA < valB) return classesSortDir.value === 'asc' ? -1 : 1
    if (valA > valB) return classesSortDir.value === 'asc' ? 1 : -1
    return 0
  })

  return list
})

const totalClassesCount = computed(() => filteredClasses.value.length)
const totalClassesPages = computed(() => Math.ceil(totalClassesCount.value / classesPageSize.value) || 1)

const paginatedClasses = computed(() => {
  const start = (classesPage.value - 1) * classesPageSize.value
  return filteredClasses.value.slice(start, start + classesPageSize.value)
})

const handleSortClasses = (col) => {
  if (classesSortCol.value === col) {
    classesSortDir.value = classesSortDir.value === 'asc' ? 'desc' : 'asc'
  } else {
    classesSortCol.value = col
    classesSortDir.value = 'asc'
  }
}

// Fetch Data Utama
const fetchAllAcademicData = async () => {
  isLoading.value = true
  try {
    const [yearsRes, classesRes, programsRes] = await Promise.all([
      academicApi.getAcademicYears(),
      academicApi.getClasses(),
      academicApi.getDepartments().catch(() => ({ data: { data: [] } }))
    ])

    academicYears.value = yearsRes.data.data || []
    classes.value = classesRes.data.data || []
    programs.value = programsRes.data?.data || []
  } catch (err) {
    toastStore.error('Gagal Memuat Data', err.response?.data?.message || 'Tidak dapat menghubungi server API.')
  } finally {
    isLoading.value = false
  }
}

const fetchTeachers = async () => {
  try {
    const res = await academicApi.getTeachers()
    teachers.value = res.data.data || []
  } catch (err) {
    console.error('Gagal mengambil daftar guru:', err)
  }
}

onMounted(() => {
  fetchAllAcademicData()
  fetchTeachers()
})

// ============================================================================
// HAPUS ROMBEL & KELUARKAN SISWA
// ============================================================================
const openDeleteClassModal = async (cls) => {
  const confirmed = await confirmStore.ask({
    title: 'Konfirmasi Penghapusan Rombel',
    message: `Data rombel "${cls.name}" akan dihapus permanen dari sistem dan tidak dapat dipulihkan.`,
    type: 'danger',
    confirmText: 'Hapus Rombel',
    cancelText: 'Batal'
  })
  if (!confirmed) return

  try {
    await academicApi.deleteClass(cls.id)
    toastStore.info('Rombel Dihapus', `Data rombel ${cls.name} berhasil dihapus dari sistem.`)
    const res = await academicApi.getClasses()
    classes.value = res.data.data || []
  } catch (err) {
    toastStore.error('Gagal Menghapus', err.response?.data?.message || 'Terjadi galat saat memproses penghapusan.')
  }
}

const openRemoveStudentModal = async (student, cls) => {
  const confirmed = await confirmStore.ask({
    title: 'Keluarkan Siswa dari Rombel',
    message: `Siswa "${student.student_name}" akan dikeluarkan dari kelas ${cls.name}.`,
    type: 'warning',
    confirmText: 'Keluarkan Siswa',
    cancelText: 'Batal'
  })
  if (!confirmed) return

  try {
    await academicApi.removeStudentFromClass(cls.id, student.student_id)
    toastStore.info('Siswa Dikeluarkan', `${student.student_name} telah dikeluarkan dari kelas ${cls.name}.`)
    const res = await academicApi.getClassStudents(cls.id)
    rombelStudents.value = res.data.data || []
    const cRes = await academicApi.getClasses()
    classes.value = cRes.data.data || []
  } catch (err) {
    toastStore.error('Gagal Menghapus', err.response?.data?.message || 'Terjadi galat saat memproses penghapusan.')
  }
}

// ============================================================================
// MODAL: Tambah / Edit Rombel Kelas
// ============================================================================
const isClassModalOpen = ref(false)
const isEditingClass = ref(false)
const isSubmittingClass = ref(false)
const currentClassId = ref(null)
const classFormData = ref({
  name: '',
  grade_level: 7,
  department_id: '',
  semester_id: '',
  homeroom_teacher_id: '',
  quota: 36
})

const openCreateClassModal = () => {
  isEditingClass.value = false
  currentClassId.value = null
  const defaultSem = activeYear.value?.semesters?.find(s => s.is_active) || activeYear.value?.semesters?.[0]
  const defaultProg = programs.value[0]?.id || ''
  
  classFormData.value = {
    name: 'VII-A',
    grade_level: 7,
    department_id: defaultProg,
    semester_id: defaultSem?.id || '',
    homeroom_teacher_id: '',
    quota: 36
  }
  isClassModalOpen.value = true
}

const openEditClassModal = (cls) => {
  isEditingClass.value = true
  currentClassId.value = cls.id
  classFormData.value = {
    name: cls.name,
    grade_level: cls.grade_level,
    department_id: cls.department_id,
    semester_id: cls.semester_id,
    homeroom_teacher_id: cls.homeroom_teacher_id || '',
    quota: 36
  }
  isClassModalOpen.value = true
}

const handleSaveClass = async () => {
  isSubmittingClass.value = true
  try {
    const teacherId = classFormData.value.homeroom_teacher_id ? classFormData.value.homeroom_teacher_id : ''
    if (isEditingClass.value) {
      await academicApi.updateClass(currentClassId.value, {
        name: classFormData.value.name,
        homeroom_teacher_id: teacherId
      })
      toastStore.success('Rombel Diperbarui', `Rombongan belajar ${classFormData.value.name} berhasil disimpan.`)
    } else {
      await academicApi.createClass({
        name: classFormData.value.name,
        grade_level: Number(classFormData.value.grade_level),
        department_id: classFormData.value.department_id,
        semester_id: classFormData.value.semester_id,
        homeroom_teacher_id: teacherId
      })
      toastStore.success('Rombel Ditambahkan', `Rombongan belajar ${classFormData.value.name} berhasil disimpan.`)
    }
    isClassModalOpen.value = false
    const res = await academicApi.getClasses()
    classes.value = res.data.data || []
  } catch (err) {
    toastStore.error('Gagal', err.response?.data?.message || 'Gagal menyimpan data rombel.')
  } finally {
    isSubmittingClass.value = false
  }
}

// ============================================================================
// MODAL: Kelola Siswa Rombel & Tambah Siswa
// ============================================================================
const isRombelStudentsModalOpen = ref(false)
const selectedRombel = ref(null)
const rombelStudents = ref([])
const isLoadingRombelStudents = ref(false)

const displayedRombelStudents = computed(() => {
  return rombelStudents.value.filter(s => s.academic_status === 'active')
})

const isAddStudentModalOpen = ref(false)
const availableStudents = ref([])
const isLoadingAvailableStudents = ref(false)
const selectedEnrollStudentIds = ref([])
const isEnrollingStudents = ref(false)
const availableStudentSearch = ref('')

const openRombelStudentsModal = async (cls) => {
  selectedRombel.value = cls
  isRombelStudentsModalOpen.value = true
  isLoadingRombelStudents.value = true
  try {
    const res = await academicApi.getClassStudents(cls.id)
    rombelStudents.value = res.data.data || []
  } catch (err) {
    toastStore.error('Gagal', 'Tidak dapat mengambil daftar siswa rombel.')
  } finally {
    isLoadingRombelStudents.value = false
  }
}

const openAddStudentModal = async () => {
  if (!selectedRombel.value) return
  isAddStudentModalOpen.value = true
  isLoadingAvailableStudents.value = true
  selectedEnrollStudentIds.value = []
  availableStudentSearch.value = ''
  try {
    const res = await academicApi.getAvailableStudents(selectedRombel.value.id)
    availableStudents.value = res.data.data || []
  } catch (err) {
    toastStore.error('Gagal', 'Tidak dapat mengambil daftar siswa yang tersedia.')
  } finally {
    isLoadingAvailableStudents.value = false
  }
}

const filteredAvailableStudents = computed(() => {
  if (!availableStudentSearch.value.trim()) return availableStudents.value
  const q = availableStudentSearch.value.toLowerCase().trim()
  return availableStudents.value.filter(s => 
    s.full_name?.toLowerCase().includes(q) ||
    s.student_number?.toLowerCase().includes(q) ||
    s.username?.toLowerCase().includes(q)
  )
})

const isAllAvailableSelected = computed(() => {
  if (filteredAvailableStudents.value.length === 0) return false
  return filteredAvailableStudents.value.every(s => selectedEnrollStudentIds.value.includes(s.id))
})

const toggleSelectAllAvailable = (e) => {
  if (e.target.checked) {
    const ids = filteredAvailableStudents.value.map(s => s.id)
    selectedEnrollStudentIds.value = Array.from(new Set([...selectedEnrollStudentIds.value, ...ids]))
  } else {
    const idSet = new Set(filteredAvailableStudents.value.map(s => s.id))
    selectedEnrollStudentIds.value = selectedEnrollStudentIds.value.filter(id => !idSet.has(id))
  }
}

const handleEnrollStudents = async () => {
  if (selectedEnrollStudentIds.value.length === 0 || !selectedRombel.value) return
  isEnrollingStudents.value = true
  try {
    await academicApi.enrollStudents(selectedRombel.value.id, selectedEnrollStudentIds.value)
    toastStore.success('Berhasil', `${selectedEnrollStudentIds.value.length} siswa berhasil dimasukkan ke rombel ${selectedRombel.value.name}.`)
    isAddStudentModalOpen.value = false
    selectedEnrollStudentIds.value = []

    const res = await academicApi.getClassStudents(selectedRombel.value.id)
    rombelStudents.value = res.data.data || []

    const cRes = await academicApi.getClasses()
    classes.value = cRes.data.data || []
  } catch (err) {
    toastStore.error('Gagal', err.response?.data?.message || 'Gagal mendaftarkan siswa ke rombel.')
  } finally {
    isEnrollingStudents.value = false
  }
}

// ============================================================================
// TAHUN AJARAN & SEMESTER
// ============================================================================
const isYearModalOpen = ref(false)
const isSubmittingYear = ref(false)
const newYearData = ref({
  name: '2027/2028',
  start_date: '2027-07-15',
  end_date: '2028-06-25',
  is_active: false
})

const handleCreateYear = async () => {
  isSubmittingYear.value = true
  try {
    await academicApi.createAcademicYear(newYearData.value)
    toastStore.success('Berhasil', `Tahun ajaran ${newYearData.value.name} berhasil dibuat.`)
    isYearModalOpen.value = false
    const res = await academicApi.getAcademicYears()
    academicYears.value = res.data.data || []
  } catch (err) {
    toastStore.error('Gagal', err.response?.data?.message || 'Gagal membuat tahun ajaran baru.')
  } finally {
    isSubmittingYear.value = false
  }
}

const handleActivateYear = async (year) => {
  try {
    await academicApi.activateAcademicYear(year.id)
    toastStore.success('Diaktifkan', `Tahun ajaran ${year.name} kini berstatus aktif.`)
    fetchAllAcademicData()
  } catch (err) {
    toastStore.error('Gagal', err.response?.data?.message || 'Gagal mengaktifkan tahun ajaran.')
  }
}

const handleActivateSemester = async (sem) => {
  try {
    await academicApi.activateSemester(sem.id)
    toastStore.success('Diaktifkan', `Semester ${sem.name} kini berstatus aktif.`)
    fetchAllAcademicData()
  } catch (err) {
    toastStore.error('Gagal', err.response?.data?.message || 'Gagal mengaktifkan semester.')
  }
}
</script>

<template>
  <AdminLayout>
    <div class="space-y-6">

      <!-- Header Halaman Rombongan Belajar -->
      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pb-2 border-b border-brand-border">
        <div>
          <h2 class="text-xl font-bold text-brand-dark">Rombongan Belajar (Rombel)</h2>
          <p class="text-xs text-brand-muted mt-0.5">
            Kelola data rombongan belajar kelas, penunjukan wali kelas, dan kapasitas siswa.
          </p>
        </div>
        <div class="flex items-center gap-2">
          <button 
            type="button" 
            @click="openCreateClassModal"
            class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-dark transition-colors cursor-pointer shadow-xs"
          >
            <Plus class="w-3.5 h-3.5" />
            <span>Tambah Rombel Baru</span>
          </button>
        </div>
      </div>

      <!-- Ringkasan Statistik Cepat Rombel -->
      <div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-5 gap-3">
        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Total Rombel</span>
            <Layers class="w-4 h-4 text-brand-primary" />
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">{{ totalClasses }} Kelas</p>
        </div>
        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Kelas VII (7)</span>
            <GraduationCap class="w-4 h-4 text-emerald-600" />
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">{{ countGrade7 }} Rombel</p>
        </div>
        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Kelas VIII (8)</span>
            <GraduationCap class="w-4 h-4 text-blue-600" />
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">{{ countGrade8 }} Rombel</p>
        </div>
        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Kelas IX (9)</span>
            <GraduationCap class="w-4 h-4 text-purple-600" />
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">{{ countGrade9 }} Rombel</p>
        </div>
        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Total Siswa Terdaftar</span>
            <Users class="w-4 h-4 text-brand-goldDark" />
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">{{ totalStudentsInClasses }} Siswa</p>
        </div>
      </div>

      <!-- Navigation Sub-Tabs -->
      <div class="flex items-center gap-1 border-b border-brand-border pb-2 text-xs font-semibold overflow-x-auto">
        <button 
          @click="activeSubTab = 'classes'" 
          :class="[
            'px-3 py-1.5 rounded-md transition-colors cursor-pointer shrink-0 flex items-center gap-1.5',
            activeSubTab === 'classes' ? 'bg-brand-primary text-white font-semibold' : 'text-brand-muted hover:text-brand-dark hover:bg-brand-cream'
          ]"
        >
          <Layers class="w-3.5 h-3.5" />
          <span>Daftar Rombel ({{ classes.length }})</span>
        </button>

        <button 
          @click="activeSubTab = 'academic-year'" 
          :class="[
            'px-3 py-1.5 rounded-md transition-colors cursor-pointer shrink-0 flex items-center gap-1.5',
            activeSubTab === 'academic-year' ? 'bg-brand-primary text-white font-semibold' : 'text-brand-muted hover:text-brand-dark hover:bg-brand-cream'
          ]"
        >
          <Calendar class="w-3.5 h-3.5" />
          <span>Tahun Ajaran & Semester</span>
        </button>
      </div>

      <!-- =================================================================== -->
      <!-- TAB 1: DAFTAR ROMBEL KELAS                                          -->
      <!-- =================================================================== -->
      <div v-if="activeSubTab === 'classes'" class="space-y-4">
        <div class="bg-brand-surface rounded-lg border border-brand-border overflow-hidden">
          
          <!-- Toolbar Kontrol: Filter, Pencarian, Mode View -->
          <div class="p-3.5 border-b border-brand-border flex flex-col md:flex-row md:items-center justify-between gap-3 bg-brand-cream/30 text-xs">
            <div class="flex flex-wrap items-center gap-3">
              <!-- Filter Tingkat -->
              <div class="flex items-center gap-1.5 text-brand-muted">
                <span>Tingkat:</span>
                <select 
                  v-model="currentGrade" 
                  class="px-2 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
                >
                  <option value="all">Semua Tingkat</option>
                  <option :value="7">Kelas 7</option>
                  <option :value="8">Kelas 8</option>
                  <option :value="9">Kelas 9</option>
                </select>
              </div>

              <!-- Pilihan Jumlah Baris -->
              <div class="flex items-center gap-1.5 text-brand-muted">
                <span>Baris:</span>
                <select 
                  v-model.number="classesPageSize" 
                  class="px-2 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
                >
                  <option :value="5">5</option>
                  <option :value="10">10</option>
                  <option :value="25">25</option>
                  <option :value="50">50</option>
                </select>
              </div>
            </div>

            <div class="flex items-center gap-2">
              <!-- Input Pencarian -->
              <div class="relative w-full md:w-64">
                <span class="absolute inset-y-0 left-0 flex items-center pl-2.5 text-brand-muted pointer-events-none">
                  <Search class="w-3.5 h-3.5" />
                </span>
                <input 
                  type="text" 
                  v-model="classesSearch" 
                  placeholder="Cari nama rombel, wali kelas..." 
                  class="w-full pl-8 pr-3 py-1.5 rounded-md border border-brand-border bg-white text-xs text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary placeholder:text-brand-muted/70"
                >
              </div>

              <!-- Switcher Mode: Tabel vs Kartu -->
              <div class="inline-flex rounded-md border border-brand-border p-0.5 bg-brand-cream/50 text-xs shrink-0">
                <button 
                  type="button" 
                  @click="rombelViewMode = 'table'" 
                  :class="[
                    'px-2 py-1 rounded font-semibold flex items-center gap-1 cursor-pointer transition-colors',
                    rombelViewMode === 'table' ? 'bg-brand-primary text-white shadow-xs' : 'text-brand-muted hover:text-brand-dark'
                  ]"
                  title="Tampilan Tabel"
                >
                  <TableIcon class="w-3.5 h-3.5" />
                </button>
                <button 
                  type="button" 
                  @click="rombelViewMode = 'cards'" 
                  :class="[
                    'px-2 py-1 rounded font-semibold flex items-center gap-1 cursor-pointer transition-colors',
                    rombelViewMode === 'cards' ? 'bg-brand-primary text-white shadow-xs' : 'text-brand-muted hover:text-brand-dark'
                  ]"
                  title="Tampilan Kartu"
                >
                  <LayoutGrid class="w-3.5 h-3.5" />
                </button>
              </div>
            </div>
          </div>

          <!-- TAMPILAN 1: Tabel Rombel -->
          <div v-if="rombelViewMode === 'table'" class="overflow-x-auto w-full">
            <table class="w-full text-left text-xs border-collapse min-w-[720px]">
              <thead class="bg-brand-cream/70 border-b border-brand-border text-brand-muted text-[11px] font-bold whitespace-nowrap">
                <tr>
                  <th class="p-3 cursor-pointer select-none" @click="handleSortClasses('name')">
                    <div class="flex items-center gap-1">
                      <span>Rombel</span>
                      <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                    </div>
                  </th>
                  <th class="p-3 cursor-pointer select-none" @click="handleSortClasses('grade')">
                    <div class="flex items-center gap-1">
                      <span>Tingkat</span>
                      <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                    </div>
                  </th>
                  <th class="p-3 cursor-pointer select-none" @click="handleSortClasses('teacher')">
                    <div class="flex items-center gap-1">
                      <span>Wali Kelas</span>
                      <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                    </div>
                  </th>
                  <th class="p-3 cursor-pointer select-none" @click="handleSortClasses('count')">
                    <div class="flex items-center gap-1">
                      <span>Kapasitas Siswa</span>
                      <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                    </div>
                  </th>
                  <th class="p-3 text-right">Aksi</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-brand-border">
                <tr 
                  v-for="row in paginatedClasses" 
                  :key="row.id" 
                  class="hover:bg-brand-cream/30 transition-colors whitespace-nowrap"
                >
                  <td class="p-3 font-bold text-brand-dark">{{ row.name }}</td>
                  <td class="p-3 text-brand-muted">Kelas {{ row.grade_level }}</td>
                  <td class="p-3 text-brand-dark">{{ row.homeroom_teacher_name || 'Belum Ditentukan' }}</td>
                  <td 
                    :class="[
                      'p-3 font-semibold',
                      row.student_count >= 36 ? 'text-amber-800' : 'text-brand-primary'
                    ]"
                  >
                    {{ row.student_count }} / 36 Siswa {{ row.student_count >= 36 ? '(Penuh)' : '' }}
                  </td>
                  <td class="p-3 text-right">
                    <div class="inline-flex items-center justify-end gap-1">
                      <button 
                        type="button" 
                        @click="openRombelStudentsModal(row)" 
                        class="p-1.5 rounded hover:bg-brand-cream text-brand-muted hover:text-brand-dark transition-colors cursor-pointer" 
                        title="Lihat Daftar Siswa Rombel"
                      >
                        <Users class="w-3.5 h-3.5" />
                      </button>
                      <button 
                        type="button" 
                        @click="openEditClassModal(row)" 
                        class="p-1.5 rounded hover:bg-brand-cream text-brand-muted hover:text-brand-dark transition-colors cursor-pointer" 
                        title="Ubah Rombel"
                      >
                        <Edit3 class="w-3.5 h-3.5" />
                      </button>
                      <button 
                        type="button" 
                        @click="openDeleteClassModal(row)" 
                        class="p-1.5 rounded hover:bg-red-50 text-red-600 hover:text-red-700 transition-colors cursor-pointer" 
                        title="Hapus Rombel"
                      >
                        <Trash2 class="w-3.5 h-3.5" />
                      </button>
                    </div>
                  </td>
                </tr>

                <tr v-if="paginatedClasses.length === 0">
                  <td colspan="5" class="p-6 text-center text-brand-muted">
                    Tidak ada rombel yang sesuai kriteria.
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <!-- TAMPILAN 2: Kartu Rombel Grid -->
          <div v-else class="p-4 bg-brand-cream/10">
            <div v-if="paginatedClasses.length > 0" class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
              <div 
                v-for="c in paginatedClasses" 
                :key="c.id" 
                class="bg-brand-surface rounded-lg border border-brand-border p-4 sm:p-5 hover:border-brand-primary/50 transition-colors shadow-xs flex flex-col justify-between"
              >
                <div>
                  <div class="flex items-start justify-between gap-2">
                    <div class="w-8 h-8 rounded bg-brand-primary/10 text-brand-primary flex items-center justify-center font-bold">
                      <GraduationCap class="w-4 h-4" />
                    </div>
                    <span class="px-2 py-0.5 rounded bg-brand-sand text-brand-dark font-semibold text-[10px] border border-brand-border">
                      Kelas {{ c.grade_level }}
                    </span>
                  </div>

                  <h4 class="font-bold text-base text-brand-dark mt-2">{{ c.name }}</h4>

                  <div class="space-y-1.5 mt-3 text-xs text-brand-muted">
                    <div class="flex items-center gap-1.5">
                      <Users class="w-3.5 h-3.5 text-brand-primary shrink-0" />
                      <span class="font-medium text-brand-dark">Wali: {{ c.homeroom_teacher_name || 'Belum Ditentukan' }}</span>
                    </div>
                    <div class="flex items-center gap-1.5">
                      <Layers class="w-3.5 h-3.5 text-brand-primary shrink-0" />
                      <span class="font-medium text-brand-dark">Kapasitas: {{ c.student_count || 0 }} / 36 Siswa</span>
                    </div>
                  </div>
                </div>

                <div class="flex items-center justify-between border-t border-brand-border pt-3 mt-4 text-xs">
                  <button 
                    type="button" 
                    @click="openRombelStudentsModal(c)" 
                    class="font-semibold text-brand-primary hover:underline flex items-center gap-1 cursor-pointer"
                  >
                    <span>Kelola Siswa</span>
                    <span>&rarr;</span>
                  </button>

                  <div class="flex items-center gap-1">
                    <button 
                      type="button" 
                      @click="openEditClassModal(c)" 
                      class="p-1 rounded hover:bg-brand-cream text-brand-muted hover:text-brand-dark transition-colors cursor-pointer" 
                      title="Ubah Rombel"
                    >
                      <Edit class="w-3.5 h-3.5" />
                    </button>
                    <button 
                      type="button" 
                      @click="openDeleteClassModal(c)" 
                      class="p-1 rounded hover:bg-red-50 text-red-600 hover:text-red-700 transition-colors cursor-pointer" 
                      title="Hapus Rombel"
                    >
                      <Trash2 class="w-3.5 h-3.5" />
                    </button>
                  </div>
                </div>
              </div>
            </div>

            <div v-else class="p-8 text-center bg-brand-surface rounded-lg border border-brand-border text-xs text-brand-muted">
              Tidak ada rombel yang sesuai kriteria.
            </div>
          </div>

          <!-- Pagination Footer -->
          <div class="p-3 border-t border-brand-border bg-brand-cream/30 flex flex-col sm:flex-row items-center justify-between gap-2 text-xs">
            <p class="text-brand-muted">
              {{ totalClassesCount === 0 
                ? 'Menampilkan 0 rombel' 
                : `Menampilkan ${((classesPage - 1) * classesPageSize) + 1} sampai ${Math.min(classesPage * classesPageSize, totalClassesCount)} dari ${totalClassesCount} rombel` 
              }}
            </p>

            <div v-if="totalClassesPages > 1" class="flex items-center gap-1">
              <button 
                type="button" 
                @click="classesPage--" 
                :disabled="classesPage <= 1"
                class="px-2.5 py-1 rounded border border-brand-border bg-white text-xs disabled:opacity-50 cursor-pointer"
              >
                Sebelumnya
              </button>
              <button 
                v-for="p in totalClassesPages" 
                :key="p" 
                type="button" 
                @click="classesPage = p" 
                :class="[
                  'px-2.5 py-1 rounded text-xs font-semibold cursor-pointer',
                  classesPage === p ? 'bg-brand-primary text-white font-bold' : 'border border-brand-border bg-white text-brand-dark hover:bg-brand-cream'
                ]"
              >
                {{ p }}
              </button>
              <button 
                type="button" 
                @click="classesPage++" 
                :disabled="classesPage >= totalClassesPages"
                class="px-2.5 py-1 rounded border border-brand-border bg-white text-xs disabled:opacity-50 cursor-pointer"
              >
                Selanjutnya
              </button>
            </div>
          </div>

        </div>
      </div>

      <!-- =================================================================== -->
      <!-- TAB 2: TAHUN AJARAN & SEMESTER                                      -->
      <!-- =================================================================== -->
      <div v-else-if="activeSubTab === 'academic-year'" class="space-y-5">
        <!-- Active Year Banner Card -->
        <div v-if="activeYear" class="bg-brand-surface rounded-lg p-5 border border-brand-border shadow-xs">
          <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 pb-4 border-b border-brand-border">
            <div>
              <div class="inline-flex items-center gap-1.5 px-2 py-0.5 rounded bg-emerald-50 text-emerald-800 text-[11px] font-semibold border border-emerald-200 mb-1">
                <span class="w-1.5 h-1.5 rounded-full bg-emerald-600"></span>
                Tahun Ajaran Aktif
              </div>
              <h3 class="text-2xl font-bold text-brand-dark">T.A. {{ activeYear.name }}</h3>
              <p class="text-xs text-brand-muted mt-0.5">
                Periode akademik utama yang sedang berlangsung ({{ activeYear.start_date }} sampai {{ activeYear.end_date }})
              </p>
            </div>
            <button 
              type="button" 
              @click="isYearModalOpen = true" 
              class="px-3 py-1.5 rounded-md border border-brand-border text-xs font-semibold text-brand-dark hover:bg-brand-cream cursor-pointer"
            >
              + Tambah Periode
            </button>
          </div>

          <div class="grid grid-cols-1 md:grid-cols-2 gap-4 mt-4">
            <div 
              v-for="sem in activeYear.semesters" 
              :key="sem.id" 
              class="p-4 rounded-lg border border-brand-border bg-brand-cream/30 flex items-center justify-between"
            >
              <div>
                <span class="text-xs font-bold text-brand-dark">Semester {{ sem.name }}</span>
                <p class="text-[11px] text-brand-muted mt-0.5">{{ sem.start_date }} - {{ sem.end_date }}</p>
              </div>
              <div class="flex items-center gap-2">
                <span 
                  v-if="sem.is_active" 
                  class="px-2 py-0.5 rounded text-[10px] font-bold bg-emerald-100 text-emerald-800 border border-emerald-200"
                >
                  Aktif
                </span>
                <button 
                  v-else 
                  type="button" 
                  @click="handleActivateSemester(sem)" 
                  class="px-2 py-1 rounded bg-brand-primary text-white text-[11px] font-semibold hover:bg-brand-dark transition-colors cursor-pointer"
                >
                  Aktifkan
                </button>
              </div>
            </div>
          </div>
        </div>

        <!-- Daftar Seluruh Tahun Ajaran -->
        <div class="bg-brand-surface rounded-lg border border-brand-border p-4">
          <h4 class="font-bold text-sm text-brand-dark mb-3">Seluruh Riwayat Tahun Ajaran</h4>
          <div class="divide-y divide-brand-border text-xs">
            <div 
              v-for="yr in academicYears" 
              :key="yr.id" 
              class="py-3 flex items-center justify-between"
            >
              <div>
                <span class="font-bold text-brand-dark text-sm">{{ yr.name }}</span>
                <span class="text-brand-muted ml-2">({{ yr.start_date }} s/d {{ yr.end_date }})</span>
              </div>
              <div>
                <span 
                  v-if="yr.is_active" 
                  class="px-2.5 py-0.5 rounded bg-emerald-50 text-emerald-800 font-bold border border-emerald-200"
                >
                  Sedang Aktif
                </span>
                <button 
                  v-else 
                  type="button" 
                  @click="handleActivateYear(yr)" 
                  class="px-2.5 py-1 rounded border border-brand-border bg-white text-xs font-semibold text-brand-dark hover:bg-brand-cream cursor-pointer"
                >
                  Jadikan Aktif
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>

    </div>

    <!-- ===================================================================== -->
    <!-- MODAL: Tambah / Edit Rombel Kelas                                     -->
    <!-- ===================================================================== -->
    <BaseModal
      :isOpen="isClassModalOpen"
      :title="isEditingClass ? 'Edit Rombongan Belajar' : 'Tambah Rombongan Belajar Baru'"
      subtitle="Konfigurasi nama rombel, tingkat kelas, dan guru wali kelas"
      maxWidth="max-w-lg"
      @close="isClassModalOpen = false"
    >
      <form @submit.prevent="handleSaveClass" class="space-y-3.5 text-xs">
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <div>
            <label class="block font-semibold text-brand-dark mb-1">Nama Rombel *</label>
            <input 
              type="text" 
              v-model="classFormData.name" 
              required 
              placeholder="Contoh: VII-A, VIII-B" 
              class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
            >
          </div>
          <div>
            <label class="block font-semibold text-brand-dark mb-1">Tingkat Kelas *</label>
            <select 
              v-model="classFormData.grade_level" 
              class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
            >
              <option :value="7">Kelas 7</option>
              <option :value="8">Kelas 8</option>
              <option :value="9">Kelas 9</option>
            </select>
          </div>
        </div>

        <div>
          <label class="block font-semibold text-brand-dark mb-1">Wali Kelas</label>
          <select 
            v-model="classFormData.homeroom_teacher_id" 
            class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
          >
            <option value="">Belum Ditentukan</option>
            <option 
              v-for="t in teachers" 
              :key="t.id" 
              :value="t.id"
            >
              {{ t.full_name }} {{ t.employee_number ? `(NIP: ${t.employee_number})` : '' }} - {{ t.specialization || 'Guru' }}
            </option>
          </select>
        </div>

        <div v-if="!isEditingClass">
          <label class="block font-semibold text-brand-dark mb-1">Periode Semester</label>
          <select 
            v-model="classFormData.semester_id" 
            class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
          >
            <option v-for="sem in activeYear?.semesters" :key="sem.id" :value="sem.id">
              Semester {{ sem.name }} ({{ activeYear.name }})
            </option>
          </select>
        </div>

        <div class="flex items-center justify-end gap-2 pt-3 border-t border-brand-border">
          <button 
            type="button" 
            @click="isClassModalOpen = false" 
            class="px-3.5 py-1.5 rounded-md border border-brand-border bg-white text-xs font-semibold text-brand-dark hover:bg-brand-cream transition-colors cursor-pointer"
          >
            Batal
          </button>
          <button 
            type="submit" 
            :disabled="isSubmittingClass"
            class="px-4 py-1.5 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-dark disabled:opacity-50 cursor-pointer shadow-xs inline-flex items-center gap-2"
          >
            <span>{{ isSubmittingClass ? 'Menyimpan...' : 'Simpan Rombel' }}</span>
          </button>
        </div>
      </form>
    </BaseModal>

    <!-- ===================================================================== -->
    <!-- MODAL: Kelola Siswa Rombel                                            -->
    <!-- ===================================================================== -->
    <BaseModal
      :isOpen="isRombelStudentsModalOpen && !!selectedRombel"
      :title="`Daftar Siswa - Rombel ${selectedRombel?.name || ''}`"
      :subtitle="`Wali Kelas: ${selectedRombel?.homeroom_teacher_name || 'Belum Ditentukan'} | Kapasitas: ${displayedRombelStudents.length} Siswa`"
      maxWidth="max-w-3xl"
      @close="isRombelStudentsModalOpen = false"
    >
      <div class="space-y-3 text-xs">
        <div class="flex items-center justify-between pb-2 border-b border-brand-border">
          <span class="font-bold text-brand-dark">{{ displayedRombelStudents.length }} Siswa Terdaftar</span>
          <button 
            type="button" 
            @click="openAddStudentModal" 
            class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-md bg-brand-primary text-white font-semibold hover:bg-brand-dark transition-colors cursor-pointer shadow-xs"
          >
            <Plus class="w-3.5 h-3.5" />
            <span>Masukkan Siswa Baru</span>
          </button>
        </div>

        <div v-if="isLoadingRombelStudents" class="p-8 text-center text-brand-muted">
          Memuat daftar siswa...
        </div>
        <div v-else-if="displayedRombelStudents.length === 0" class="p-8 text-center text-brand-muted">
          Belum ada siswa yang dimasukkan ke rombel ini.
        </div>
        <div v-else class="max-h-72 overflow-y-auto border border-brand-border rounded-lg">
          <table class="w-full text-left text-xs border-collapse">
            <thead class="bg-brand-cream/70 border-b border-brand-border text-brand-muted font-bold text-[11px] sticky top-0 bg-white">
              <tr>
                <th class="p-2.5 text-center w-12">No</th>
                <th class="p-2.5">Nama Siswa</th>
                <th class="p-2.5">NISN</th>
                <th class="p-2.5">Gender</th>
                <th class="p-2.5 text-right">Aksi</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-brand-border">
              <tr v-for="(st, idx) in displayedRombelStudents" :key="st.student_id" class="hover:bg-brand-cream/30">
                <td class="p-2.5 text-center text-brand-muted font-mono">{{ idx + 1 }}</td>
                <td class="p-2.5 font-bold text-brand-dark">{{ st.student_name }}</td>
                <td class="p-2.5 font-mono text-brand-muted">{{ st.student_number || '-' }}</td>
                <td class="p-2.5">{{ st.gender === 'P' ? 'Perempuan' : 'Laki-laki' }}</td>
                <td class="p-2.5 text-right">
                  <button 
                    type="button" 
                    @click="openRemoveStudentModal(st, selectedRombel)" 
                    class="p-1 rounded text-red-600 hover:bg-red-50 transition-colors cursor-pointer"
                    title="Keluarkan dari Rombel"
                  >
                    <Trash2 class="w-3.5 h-3.5" />
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <template #footer>
        <button 
          type="button" 
          @click="isRombelStudentsModalOpen = false" 
          class="px-4 py-1.5 rounded-md border border-brand-border text-xs font-semibold text-brand-dark hover:bg-brand-cream cursor-pointer"
        >
          Tutup
        </button>
      </template>
    </BaseModal>

    <!-- ===================================================================== -->
    <!-- MODAL: Tambah Siswa ke Rombel                                         -->
    <!-- ===================================================================== -->
    <BaseModal
      :isOpen="isAddStudentModalOpen && !!selectedRombel"
      :title="`Tambah Siswa ke Rombel ${selectedRombel?.name || ''}`"
      subtitle="Pilih siswa aktif yang belum tergabung dalam rombel kelas"
      maxWidth="max-w-2xl"
      @close="isAddStudentModalOpen = false"
    >
      <div class="space-y-3 text-xs">
        <div class="relative">
          <span class="absolute inset-y-0 left-0 flex items-center pl-2.5 text-brand-muted pointer-events-none">
            <Search class="w-3.5 h-3.5" />
          </span>
          <input 
            type="text" 
            v-model="availableStudentSearch" 
            placeholder="Cari nama atau NISN siswa yang tersedia..." 
            class="w-full pl-8 pr-3 py-1.5 rounded-md border border-brand-border bg-white text-xs text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
          >
        </div>

        <div v-if="isLoadingAvailableStudents" class="p-8 text-center text-brand-muted">
          Memuat siswa yang tersedia...
        </div>
        <div v-else-if="filteredAvailableStudents.length === 0" class="p-8 text-center text-brand-muted">
          Tidak ada siswa tingkat kelas {{ selectedRombel?.grade_level }} yang belum masuk rombel.
        </div>
        <div v-else class="max-h-60 overflow-y-auto border border-brand-border rounded-lg">
          <table class="w-full text-left text-xs border-collapse">
            <thead class="bg-brand-cream/70 border-b border-brand-border text-brand-muted font-bold text-[11px] sticky top-0 bg-white">
              <tr>
                <th class="p-2.5 w-10 text-center">
                  <input 
                    type="checkbox" 
                    :checked="isAllAvailableSelected" 
                    @change="toggleSelectAllAvailable"
                    class="rounded border-brand-border text-brand-primary focus:ring-brand-primary accent-brand-primary cursor-pointer"
                  >
                </th>
                <th class="p-2.5">Nama Siswa</th>
                <th class="p-2.5">NISN</th>
                <th class="p-2.5">Tingkat</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-brand-border">
              <tr 
                v-for="st in filteredAvailableStudents" 
                :key="st.id" 
                class="hover:bg-brand-cream/30"
              >
                <td class="p-2.5 text-center">
                  <input 
                    type="checkbox" 
                    :value="st.id" 
                    v-model="selectedEnrollStudentIds" 
                    class="rounded border-brand-border text-brand-primary focus:ring-brand-primary accent-brand-primary cursor-pointer"
                  >
                </td>
                <td class="p-2.5 font-bold text-brand-dark">{{ st.full_name }}</td>
                <td class="p-2.5 font-mono text-brand-muted">{{ st.student_number || '-' }}</td>
                <td class="p-2.5">Kelas {{ st.current_grade_level }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <template #footer>
        <button 
          type="button" 
          @click="isAddStudentModalOpen = false" 
          class="px-3.5 py-1.5 rounded-md border border-brand-border text-xs font-semibold text-brand-dark hover:bg-brand-cream cursor-pointer"
        >
          Batal
        </button>
        <button 
          type="button" 
          @click="handleEnrollStudents" 
          :disabled="selectedEnrollStudentIds.length === 0 || isEnrollingStudents"
          class="px-4 py-1.5 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-dark disabled:opacity-50 cursor-pointer shadow-xs"
        >
          <span>{{ isEnrollingStudents ? 'Menyimpan...' : `Daftarkan ${selectedEnrollStudentIds.length} Siswa` }}</span>
        </button>
      </template>
    </BaseModal>

    <!-- ===================================================================== -->
    <!-- MODAL: Tambah Periode / Tahun Ajaran Baru                             -->
    <!-- ===================================================================== -->
    <BaseModal
      :isOpen="isYearModalOpen"
      title="Tambah Periode Tahun Ajaran Baru"
      subtitle="Daftarkan tahun ajaran kalender akademik baru"
      maxWidth="max-w-md"
      @close="isYearModalOpen = false"
    >
      <form @submit.prevent="handleCreateYear" class="space-y-3.5 text-xs">
        <div>
          <label class="block font-semibold text-brand-dark mb-1">Nama Tahun Ajaran *</label>
          <input 
            type="text" 
            v-model="newYearData.name" 
            required 
            placeholder="Contoh: 2027/2028" 
            class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white focus:outline-none focus:ring-1 focus:ring-brand-primary"
          >
        </div>
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block font-semibold text-brand-dark mb-1">Tanggal Mulai *</label>
            <input 
              type="date" 
              v-model="newYearData.start_date" 
              required 
              class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white text-xs focus:outline-none focus:ring-1 focus:ring-brand-primary"
            >
          </div>
          <div>
            <label class="block font-semibold text-brand-dark mb-1">Tanggal Selesai *</label>
            <input 
              type="date" 
              v-model="newYearData.end_date" 
              required 
              class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white text-xs focus:outline-none focus:ring-1 focus:ring-brand-primary"
            >
          </div>
        </div>

        <div class="flex items-center justify-end gap-2 pt-3 border-t border-brand-border">
          <button 
            type="button" 
            @click="isYearModalOpen = false" 
            class="px-3.5 py-1.5 rounded-md border border-brand-border text-xs font-semibold text-brand-dark hover:bg-brand-cream cursor-pointer"
          >
            Batal
          </button>
          <button 
            type="submit" 
            :disabled="isSubmittingYear"
            class="px-4 py-1.5 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-dark disabled:opacity-50 cursor-pointer shadow-xs"
          >
            <span>{{ isSubmittingYear ? 'Menyimpan...' : 'Simpan Tahun Ajaran' }}</span>
          </button>
        </div>
      </form>
    </BaseModal>

  </AdminLayout>
</template>

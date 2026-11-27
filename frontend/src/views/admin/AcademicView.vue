<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import AdminLayout from '@/layouts/AdminLayout.vue'
import BaseModal from '@/components/common/BaseModal.vue'
import { academicApi } from '@/api/academic'
import { usersApi } from '@/api/users'
import { useToastStore } from '@/stores/toast'
import { useConfirmStore } from '@/stores/confirm'
import {
  GraduationCap,
  History,
  Plus,
  Users,
  AlertCircle,
  Search,
  ArrowUpDown,
  TrendingUp,
  Trash2,
  Edit,
  Edit3,
  Table as TableIcon,
  LayoutGrid,
  Code2,
  Network,
  Palette,
  RefreshCw,
  RotateCcw,
} from 'lucide-vue-next'

const toastStore = useToastStore()
const confirmStore = useConfirmStore()

// State Navigasi Tab (Default: 'academic-year' sesuai template academic.html)
const activeTab = ref('academic-year') // 'academic-year', 'departments', 'classes', 'subjects', 'history'

// Data State
const isLoading = ref(false)
const academicYears = ref([])
const activeYear = computed(() => academicYears.value.find(y => y.is_active) || null)
const classes = ref([])
const programs = ref([])
const subjects = ref([])
const teachers = ref([])
const promotionHistory = ref([])

// Tampilan Rombel: 'table' (DataTable) atau 'cards' (Kartu Grid)
const rombelViewMode = ref('table')

// Filter & Search Rombel
const currentGrade = ref('all') // 'all', 7, 8, 9
const classesSearch = ref('')
const classesPage = ref(1)
const classesPageSize = ref(10)
const classesSortCol = ref('name') // 'name', 'grade', 'dept', 'teacher', 'count'
const classesSortDir = ref('asc')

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
    const [yearsRes, classesRes, programsRes, subjectsRes] = await Promise.all([
      academicApi.getAcademicYears(),
      academicApi.getClasses(),
      academicApi.getDepartments(),
      academicApi.getSubjects()
    ])

    academicYears.value = yearsRes.data.data || []
    classes.value = classesRes.data.data || []
    programs.value = programsRes.data.data || []
    subjects.value = subjectsRes.data.data || []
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

const isLoadingHistory = ref(false)

const fetchPromotionHistory = async () => {
  isLoadingHistory.value = true
  try {
    const res = await academicApi.getPromotionHistory({ limit: 500 })
    promotionHistory.value = res.data.data || []
  } catch (err) {
    console.error('Gagal memuat riwayat promosi:', err)
  } finally {
    isLoadingHistory.value = false
  }
}

onMounted(() => {
  fetchAllAcademicData()
  fetchTeachers()
})

// ============================================================================
// KONFIRMASI HAPUS DATA (Menggunakan useConfirmStore)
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
// MODAL: Tambah Tahun Ajaran / Periode Baru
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

// ============================================================================
// MODAL: Edit Program Sekolah / Departemen (Ketua Program)
// ============================================================================
const isDepartmentModalOpen = ref(false)
const currentDeptId = ref('')
const isSubmittingDept = ref(false)
const deptModalError = ref('')
const deptFormData = ref({
  name: '',
  head_teacher_id: ''
})

const openEditDepartmentModal = (dept) => {
  currentDeptId.value = dept.id
  deptModalError.value = ''
  deptFormData.value = {
    name: dept.name,
    head_teacher_id: dept.head_teacher_id || ''
  }
  isDepartmentModalOpen.value = true
}

const handleSaveDepartment = async () => {
  deptModalError.value = ''
  isSubmittingDept.value = true
  try {
    await academicApi.updateDepartment(currentDeptId.value, deptFormData.value)
    toastStore.success('Program Diperbarui', `Program ${deptFormData.value.name} berhasil disimpan.`)
    isDepartmentModalOpen.value = false
    const res = await academicApi.getDepartments()
    programs.value = res.data.data || []
  } catch (err) {
    deptModalError.value = err.response?.data?.message || 'Gagal menyimpan perubahan program.'
  } finally {
    isSubmittingDept.value = false
  }
}

// ============================================================================
// MODAL: Tambah / Edit Rombel Kelas (academicModal di template)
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
    name: 'VII-C',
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
// DATATABLE: Kelola Mata Pelajaran (Subjects DataTable & CRUD)
// ============================================================================
const subjectsSearch = ref('')
const subjectsPage = ref(1)
const subjectsPageSize = ref(10)
const subjectsSortCol = ref('code') // 'code', 'name'
const subjectsSortDir = ref('asc')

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
    const res = await academicApi.getSubjects()
    subjects.value = res.data.data || []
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
    const res = await academicApi.getSubjects()
    subjects.value = res.data.data || []
  } catch (err) {
    toastStore.error('Gagal Menghapus', err.response?.data?.message || 'Terjadi galat saat memproses penghapusan.')
  }
}

// ============================================================================
// MODAL: Mesin Kenaikan Kelas & Kelulusan SMP (Promotion Engine)
// ============================================================================
const isPromotionModalOpen = ref(false)
const isExecutingPromotion = ref(false)
const promoData = ref({
  academic_year_id: '',
  from_class_id: '',
  to_class_id: '',
  action_type: 'promote', // 'promote', 'retain', 'graduate'
  decision_date: new Date().toISOString().substring(0, 10),
  notes: 'Rapat Pleno Dewan Guru Penetapan Hasil Belajar Akhir Tahun',
  selected_student_ids: []
})

const promoCandidates = ref([])
const isLoadingCandidates = ref(false)

const selectedFromClass = computed(() => {
  return classes.value.find(c => c.id === promoData.value.from_class_id) || null
})

const targetClassOptions = computed(() => {
  if (!selectedFromClass.value) return []
  if (promoData.value.action_type === 'graduate') return []

  const currentGradeNum = selectedFromClass.value.grade_level
  if (promoData.value.action_type === 'promote') {
    return classes.value.filter(c => c.grade_level === currentGradeNum + 1 && c.id !== promoData.value.from_class_id)
  } else if (promoData.value.action_type === 'retain') {
    return classes.value.filter(c => c.grade_level === currentGradeNum)
  }
  return []
})

const isAllStudentsSelected = computed(() => {
  return promoCandidates.value.length > 0 && promoData.value.selected_student_ids.length === promoCandidates.value.length
})

const toggleSelectAllCandidates = () => {
  if (isAllStudentsSelected.value) {
    promoData.value.selected_student_ids = []
  } else {
    promoData.value.selected_student_ids = promoCandidates.value.map(c => c.student_id)
  }
}

const openPromotionEngine = (initialClass = null) => {
  promoData.value = {
    academic_year_id: activeYear.value?.id || '',
    from_class_id: initialClass?.id || classes.value[0]?.id || '',
    to_class_id: '',
    action_type: 'promote',
    decision_date: new Date().toISOString().substring(0, 10),
    notes: 'Rapat Pleno Dewan Guru Penetapan Hasil Belajar Akhir Tahun',
    selected_student_ids: []
  }
  isPromotionModalOpen.value = true
  loadPromotionCandidates()
}

const loadPromotionCandidates = async () => {
  if (!promoData.value.from_class_id) return
  isLoadingCandidates.value = true
  try {
    const res = await academicApi.getPromotionCandidates(promoData.value.from_class_id)
    promoCandidates.value = res.data.data || []
    promoData.value.selected_student_ids = promoCandidates.value
      .filter(s => s.academic_status === 'active')
      .map(s => s.student_id)

    if (selectedFromClass.value?.grade_level === 9) {
      promoData.value.action_type = 'graduate'
    } else {
      promoData.value.action_type = 'promote'
    }
  } catch (err) {
    toastStore.error('Gagal', 'Tidak dapat memuat siswa kelas asal.')
  } finally {
    isLoadingCandidates.value = false
  }
}

const handleExecutePromotion = async () => {
  if (promoData.value.selected_student_ids.length === 0) {
    toastStore.warning('Peringatan', 'Pilih minimal satu siswa untuk diproses.')
    return
  }

  isExecutingPromotion.value = true
  try {
    const payload = {
      academic_year_id: promoData.value.academic_year_id,
      from_class_id: promoData.value.from_class_id,
      to_class_id: promoData.value.to_class_id ? promoData.value.to_class_id : undefined,
      action_type: promoData.value.action_type,
      student_ids: promoData.value.selected_student_ids,
      decision_date: promoData.value.decision_date,
      notes: promoData.value.notes
    }

    const res = await academicApi.executePromotion(payload)
    const result = res.data.data

    let actionLabel = 'Naik Kelas'
    if (promoData.value.action_type === 'retain') actionLabel = 'Tinggal Kelas'
    if (promoData.value.action_type === 'graduate') actionLabel = 'Kelulusan'

    toastStore.success(
      'Mesin Promosi Sukses',
      `Sebanyak ${result.success_count} siswa berhasil diproses dengan status ${actionLabel}.`
    )

    isPromotionModalOpen.value = false
    fetchAllAcademicData()
    fetchPromotionHistory()
  } catch (err) {
    toastStore.error('Gagal Eksekusi', err.response?.data?.message || 'Terjadi galat saat memproses kenaikan kelas.')
  } finally {
    isExecutingPromotion.value = false
  }
}

// ============================================================================
// DATATABLE: Riwayat Kenaikan & Kelulusan Siswa (Promotion History DataTable)
// ============================================================================
const historySearch = ref('')
const historyActionFilter = ref('all') // 'all', 'promote', 'graduate', 'retain'
const historyYearFilter = ref('all') // 'all' or academic_year_id
const historyClassFilter = ref('all') // 'all' or from_class_id
const historyPage = ref(1)
const historyPageSize = ref(10)
const historySortCol = ref('decision_date')
const historySortDir = ref('desc')

const historyTotalCount = computed(() => promotionHistory.value.length)
const historyPromotedCount = computed(() => promotionHistory.value.filter(h => h.action_type === 'promote').length)
const historyGraduatedCount = computed(() => promotionHistory.value.filter(h => h.action_type === 'graduate').length)
const historyRetainedCount = computed(() => promotionHistory.value.filter(h => h.action_type === 'retain').length)

const isHistoryFilterActive = computed(() => {
  return (
    historySearch.value.trim() !== '' ||
    historyActionFilter.value !== 'all' ||
    historyYearFilter.value !== 'all' ||
    historyClassFilter.value !== 'all'
  )
})

const resetHistoryFilters = () => {
  historySearch.value = ''
  historyActionFilter.value = 'all'
  historyYearFilter.value = 'all'
  historyClassFilter.value = 'all'
  historyPage.value = 1
}

const filteredPromotionHistory = computed(() => {
  let list = promotionHistory.value.filter(item => {
    const q = historySearch.value.toLowerCase().trim()
    const matchesSearch = !q ||
      (item.student_name && item.student_name.toLowerCase().includes(q)) ||
      (item.student_nisn && item.student_nisn.toLowerCase().includes(q)) ||
      (item.from_class_name && item.from_class_name.toLowerCase().includes(q)) ||
      (item.to_class_name && item.to_class_name.toLowerCase().includes(q)) ||
      (item.academic_year_name && item.academic_year_name.toLowerCase().includes(q)) ||
      (item.processed_by_name && item.processed_by_name.toLowerCase().includes(q)) ||
      (item.notes && item.notes.toLowerCase().includes(q))

    const matchesAction = historyActionFilter.value === 'all' || item.action_type === historyActionFilter.value
    const matchesYear = historyYearFilter.value === 'all' || item.academic_year_id === historyYearFilter.value
    const matchesClass = historyClassFilter.value === 'all' || item.from_class_id === historyClassFilter.value

    return matchesSearch && matchesAction && matchesYear && matchesClass
  })

  list.sort((a, b) => {
    let valA = a[historySortCol.value] || ''
    let valB = b[historySortCol.value] || ''

    if (historySortCol.value === 'decision_date') {
      const dateA = new Date(a.decision_date || a.created_at).getTime() || 0
      const dateB = new Date(b.decision_date || b.created_at).getTime() || 0
      return historySortDir.value === 'asc' ? dateA - dateB : dateB - dateA
    }

    if (typeof valA === 'string') valA = valA.toLowerCase()
    if (typeof valB === 'string') valB = valB.toLowerCase()

    if (valA < valB) return historySortDir.value === 'asc' ? -1 : 1
    if (valA > valB) return historySortDir.value === 'asc' ? 1 : -1
    return 0
  })

  return list
})

const totalFilteredHistoryCount = computed(() => filteredPromotionHistory.value.length)
const totalHistoryPages = computed(() => Math.ceil(totalFilteredHistoryCount.value / historyPageSize.value) || 1)

const paginatedPromotionHistory = computed(() => {
  const start = (historyPage.value - 1) * historyPageSize.value
  return filteredPromotionHistory.value.slice(start, start + historyPageSize.value)
})

const displayedHistoryPageNumbers = computed(() => {
  const total = totalHistoryPages.value
  const current = historyPage.value
  if (total <= 7) {
    return Array.from({ length: total }, (_, i) => i + 1)
  }
  const pages = []
  pages.push(1)
  if (current > 3) pages.push('...')
  const start = Math.max(2, current - 1)
  const end = Math.min(total - 1, current + 1)
  for (let i = start; i <= end; i++) {
    pages.push(i)
  }
  if (current < total - 2) pages.push('...')
  pages.push(total)
  return pages
})

const handleSortHistory = (col) => {
  if (historySortCol.value === col) {
    historySortDir.value = historySortDir.value === 'asc' ? 'desc' : 'asc'
  } else {
    historySortCol.value = col
    historySortDir.value = col === 'decision_date' ? 'desc' : 'asc'
  }
}

watch([historySearch, historyActionFilter, historyYearFilter, historyClassFilter, historyPageSize], () => {
  historyPage.value = 1
})
</script>

<template>
  <AdminLayout>
    <div class="space-y-6">

      <!-- Header (Sesuai templates/admin/academic.html) -->
      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pb-2 border-b border-brand-border">
        <div>
          <h2 class="text-xl font-bold text-brand-dark">Struktur Akademik</h2>
          <p class="text-xs text-brand-muted mt-0.5">
            Konfigurasi Tahun Ajaran, Semester, Departemen, dan Rombongan Belajar (Rombel).
          </p>
        </div>
        <div class="flex items-center gap-2">
          <button 
            type="button" 
            @click="openPromotionEngine()" 
            class="inline-flex items-center gap-1.5 px-3 py-2 rounded-md bg-amber-700 text-white text-xs font-semibold hover:bg-amber-800 transition-colors cursor-pointer shadow-xs"
          >
            <TrendingUp class="w-3.5 h-3.5" />
            <span>Kenaikan Kelas</span>
          </button>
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

      <!-- Navigation Tabs (Sesuai id dan susunan templates/admin/academic.html) -->
      <div class="flex items-center gap-1 border-b border-brand-border pb-2 text-xs font-semibold overflow-x-auto">
        <button 
          @click="activeTab = 'academic-year'" 
          :class="[
            'tab-btn px-3 py-1.5 rounded-md transition-colors cursor-pointer shrink-0',
            activeTab === 'academic-year' ? 'bg-brand-primary text-white font-semibold' : 'text-brand-muted hover:text-brand-dark hover:bg-brand-cream'
          ]"
        >
          Tahun Ajaran dan Semester
        </button>

        <button 
          @click="activeTab = 'departments'" 
          :class="[
            'tab-btn px-3 py-1.5 rounded-md transition-colors cursor-pointer shrink-0',
            activeTab === 'departments' ? 'bg-brand-primary text-white font-semibold' : 'text-brand-muted hover:text-brand-dark hover:bg-brand-cream'
          ]"
        >
          Departemen / Program Keahlian ({{ programs.length }})
        </button>

        <button 
          @click="activeTab = 'classes'" 
          :class="[
            'tab-btn px-3 py-1.5 rounded-md transition-colors cursor-pointer shrink-0',
            activeTab === 'classes' ? 'bg-brand-primary text-white font-semibold' : 'text-brand-muted hover:text-brand-dark hover:bg-brand-cream'
          ]"
        >
          Rombongan Belajar (<span id="classesCountBadge">{{ classes.length }}</span>)
        </button>

        <button 
          @click="activeTab = 'subjects'" 
          :class="[
            'tab-btn px-3 py-1.5 rounded-md transition-colors cursor-pointer shrink-0',
            activeTab === 'subjects' ? 'bg-brand-primary text-white font-semibold' : 'text-brand-muted hover:text-brand-dark hover:bg-brand-cream'
          ]"
        >
          Mata Pelajaran ({{ subjects.length }})
        </button>

        <button 
          @click="activeTab = 'history'; fetchPromotionHistory()" 
          :class="[
            'tab-btn px-3 py-1.5 rounded-md transition-colors cursor-pointer shrink-0',
            activeTab === 'history' ? 'bg-brand-primary text-white font-semibold' : 'text-brand-muted hover:text-brand-dark hover:bg-brand-cream'
          ]"
        >
          Riwayat Kenaikan & Kelulusan
        </button>
      </div>

      <!-- =================================================================== -->
      <!-- TAB 1: Tahun Ajaran dan Semester                                    -->
      <!-- =================================================================== -->
      <div v-if="activeTab === 'academic-year'" id="content-academic-year" class="space-y-5">
        <!-- Active Year Card -->
        <div v-if="activeYear" class="bg-brand-surface rounded-lg p-5 border border-brand-border">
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
              :class="[
                'p-4 rounded-lg border transition-colors',
                sem.is_active ? 'bg-brand-cream/50 border-brand-primary/50' : 'bg-white border-brand-border'
              ]"
            >
              <div class="flex items-center justify-between">
                <span :class="['text-xs font-bold uppercase', sem.is_active ? 'text-brand-dark' : 'text-brand-muted']">
                  Semester {{ sem.name }}
                </span>
                <span 
                  v-if="sem.is_active" 
                  class="px-2 py-0.5 rounded bg-brand-primary text-white text-[10px] font-bold"
                >
                  Sedang Berjalan
                </span>
                <button 
                  v-else 
                  type="button" 
                  @click="handleActivateSemester(sem)" 
                  class="px-2 py-0.5 rounded bg-stone-100 text-stone-600 text-[10px] font-semibold hover:bg-brand-cream cursor-pointer"
                >
                  Aktifkan Semester
                </button>
              </div>
              <h4 class="text-sm font-bold text-brand-dark mt-1.5">{{ sem.start_date }} sampai {{ sem.end_date }}</h4>
              <p class="text-xs text-brand-muted mt-1">
                Status: {{ sem.is_active ? 'PBM efektif sedang berjalan dan tercatat di sistem.' : 'Penyusunan draft silabus dan distribusi pengajar.' }}
              </p>
            </div>
          </div>
        </div>

        <!-- Archived Years -->
        <div class="bg-brand-surface rounded-lg p-5 border border-brand-border">
          <h4 class="text-xs font-bold uppercase tracking-wider text-brand-muted mb-3">Arsip Periode Sebelumnya</h4>
          <div class="divide-y divide-brand-border text-xs">
            <div 
              v-for="y in academicYears" 
              :key="y.id" 
              class="py-2.5 flex items-center justify-between"
            >
              <div>
                <p class="font-bold text-brand-dark">Tahun Ajaran {{ y.name }}</p>
                <p class="text-[11px] text-brand-muted">{{ y.start_date }} sampai {{ y.end_date }}</p>
              </div>
              <div class="flex items-center gap-2">
                <span 
                  v-if="y.is_active" 
                  class="px-2 py-0.5 rounded bg-emerald-50 text-emerald-800 border border-emerald-200 text-[10px] font-semibold"
                >
                  Aktif Saat Ini
                </span>
                <span 
                  v-else 
                  class="px-2 py-0.5 rounded bg-stone-100 text-stone-600 text-[10px] font-semibold cursor-pointer hover:bg-brand-cream"
                  @click="handleActivateYear(y)"
                >
                  Jadikan Aktif
                </span>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- =================================================================== -->
      <!-- TAB 2: Departemen / Jurusan / Program Keahlian                      -->
      <!-- =================================================================== -->
      <div v-else-if="activeTab === 'departments'" id="content-departments" class="space-y-4">
        <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
          <div 
            v-for="(p, pIdx) in programs" 
            :key="p.id" 
            class="bg-brand-surface p-4 rounded-lg border border-brand-border flex flex-col justify-between"
          >
            <div>
              <div class="flex items-center justify-between mb-2">
                <div 
                  :class="[
                    'w-8 h-8 rounded flex items-center justify-center font-bold',
                    pIdx === 0 ? 'bg-brand-primary/10 text-brand-primary' : (pIdx === 1 ? 'bg-brand-gold/15 text-brand-goldDark' : 'bg-brand-sand text-brand-dark')
                  ]"
                >
                  <Code2 v-if="pIdx === 0" class="w-4 h-4" />
                  <Network v-else-if="pIdx === 1" class="w-4 h-4" />
                  <Palette v-else class="w-4 h-4" />
                </div>
                <button 
                  type="button" 
                  @click="openEditDepartmentModal(p)" 
                  title="Edit Program dan Ketua Program"
                  class="p-1 rounded text-brand-primary hover:bg-brand-cream cursor-pointer transition-colors"
                >
                  <Edit class="w-3.5 h-3.5" />
                </button>
              </div>
              <h4 class="font-bold text-sm text-brand-dark">{{ p.name }}</h4>
              <p class="text-xs text-brand-muted mt-0.5">Kode: {{ p.code }} ({{ p.active_classes_count }} Rombel Aktif)</p>
            </div>

            <div class="mt-3 pt-2.5 border-t border-brand-border text-xs space-y-1">
              <div>
                <span class="text-brand-muted">Ketua Program:</span> 
                <span class="font-semibold text-brand-dark ml-1">
                  {{ p.head_teacher_name || 'Belum Ditentukan' }}
                </span>
                <p v-if="p.head_teacher_nip" class="text-[11px] text-brand-muted mt-0.5">
                  NIP: <span class="font-mono">{{ p.head_teacher_nip }}</span>
                </p>
              </div>
              <p>
                <span class="text-brand-muted">Total Siswa:</span> 
                <span class="font-semibold text-brand-dark ml-1">{{ p.total_students_count }} Siswa</span>
              </p>
            </div>
          </div>
        </div>
      </div>

      <!-- =================================================================== -->
      <!-- TAB 3: Interactive DataTable Rombel (Dengan Opsi Tampilan Kartu)    -->
      <!-- =================================================================== -->
      <div v-else-if="activeTab === 'classes'" id="content-classes" class="space-y-4">
        
        <div class="bg-brand-surface rounded-lg border border-brand-border overflow-hidden">
          
          <!-- DataTable Toolbar (Sesuai toolbar templates/admin/academic.html) -->
          <div class="p-3.5 border-b border-brand-border flex flex-col md:flex-row md:items-center justify-between gap-3 bg-brand-cream/30 text-xs">
            <div class="flex items-center gap-3 flex-wrap">
              <div class="flex items-center gap-1.5 text-brand-muted">
                <span>Baris:</span>
                <select 
                  v-model.number="classesPageSize" 
                  class="px-2 py-1 rounded border border-brand-border bg-white text-xs focus:ring-1 focus:ring-brand-primary"
                >
                  <option :value="5">5</option>
                  <option :value="10">10</option>
                  <option :value="25">25</option>
                </select>
              </div>

              <!-- Filter Tingkat (Sesuai tombol di academic.html) -->
              <div class="flex items-center gap-1">
                <button 
                  type="button" 
                  @click="currentGrade = 'all'; classesPage = 1" 
                  :class="[
                    'grade-filter-btn px-2.5 py-1 rounded text-xs cursor-pointer',
                    currentGrade === 'all' ? 'font-bold bg-brand-primary text-white' : 'font-semibold text-brand-muted hover:text-brand-dark'
                  ]"
                >
                  Semua
                </button>
                <button 
                  type="button" 
                  @click="currentGrade = '7'; classesPage = 1" 
                  :class="[
                    'grade-filter-btn px-2.5 py-1 rounded text-xs cursor-pointer',
                    currentGrade === '7' ? 'font-bold bg-brand-primary text-white' : 'font-semibold text-brand-muted hover:text-brand-dark'
                  ]"
                >
                  Kelas 7
                </button>
                <button 
                  type="button" 
                  @click="currentGrade = '8'; classesPage = 1" 
                  :class="[
                    'grade-filter-btn px-2.5 py-1 rounded text-xs cursor-pointer',
                    currentGrade === '8' ? 'font-bold bg-brand-primary text-white' : 'font-semibold text-brand-muted hover:text-brand-dark'
                  ]"
                >
                  Kelas 8
                </button>
                <button 
                  type="button" 
                  @click="currentGrade = '9'; classesPage = 1" 
                  :class="[
                    'grade-filter-btn px-2.5 py-1 rounded text-xs cursor-pointer',
                    currentGrade === '9' ? 'font-bold bg-brand-primary text-white' : 'font-semibold text-brand-muted hover:text-brand-dark'
                  ]"
                >
                  Kelas 9
                </button>
              </div>
            </div>

            <div class="flex items-center gap-2 w-full md:w-auto">
              <!-- Instant Search (Sesuai input di academic.html) -->
              <div class="relative w-full md:w-60">
                <span class="absolute inset-y-0 left-0 flex items-center pl-2.5 text-brand-muted">
                  <Search class="w-3.5 h-3.5" />
                </span>
                <input 
                  type="text" 
                  v-model="classesSearch" 
                  placeholder="Cari rombel, wali kelas..." 
                  class="w-full pl-8 pr-3 py-1.5 rounded border border-brand-border bg-white text-xs focus:ring-1 focus:ring-brand-primary focus:outline-none"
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

          <!-- OPSI 1: Tampilan Tabel (Sesuai templates/admin/academic.html) -->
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
                  <th class="p-3 cursor-pointer select-none" @click="handleSortClasses('dept')">
                    <div class="flex items-center gap-1">
                      <span>Program Keahlian</span>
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
                  <td class="p-3 text-brand-dark font-medium">{{ row.department_name }}</td>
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
                        title="Lihat Daftar Siswa"
                      >
                        <Users class="w-3.5 h-3.5" />
                      </button>
                      <button 
                        type="button" 
                        @click="openPromotionEngine(row)" 
                        class="p-1.5 rounded hover:bg-amber-50 text-amber-800 transition-colors cursor-pointer" 
                        title="Evaluasi Kenaikan Kelas"
                      >
                        <TrendingUp class="w-3.5 h-3.5" />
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
                  <td colspan="6" class="p-6 text-center text-brand-muted">
                    Tidak ada rombel yang sesuai kriteria.
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <!-- OPSI 2: Tampilan Kartu Rombel (Sesuai Desain Standar LMSchool) -->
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
                  <p class="text-xs text-brand-muted mt-0.5">{{ c.department_name }}</p>

                  <div class="mt-3 pt-2.5 border-t border-brand-border text-xs space-y-1.5">
                    <p>
                      <span class="text-brand-muted">Wali Kelas:</span> 
                      <span class="font-semibold text-brand-dark">{{ c.homeroom_teacher_name || 'Belum Ditentukan' }}</span>
                    </p>
                    <p v-if="c.homeroom_teacher_nip" class="text-[11px] text-brand-muted">
                      NIP: <span class="font-mono">{{ c.homeroom_teacher_nip }}</span>
                    </p>

                    <div class="pt-1">
                      <div class="flex items-center justify-between text-xs">
                        <span class="text-brand-muted">Kapasitas:</span>
                        <span :class="['font-semibold', c.student_count >= 36 ? 'text-amber-800' : 'text-brand-primary']">
                          {{ c.student_count }} / 36 Siswa
                        </span>
                      </div>
                      <div class="w-full bg-brand-cream border border-brand-border rounded-full h-1.5 overflow-hidden mt-1">
                        <div 
                          class="bg-brand-primary h-1.5 rounded-full transition-all" 
                          :style="{ width: `${Math.min(100, Math.round((c.student_count / 36) * 100))}%` }"
                        ></div>
                      </div>
                    </div>
                  </div>
                </div>

                <div class="mt-4 pt-2.5 border-t border-brand-border flex items-center justify-between gap-1 text-xs">
                  <button 
                    type="button" 
                    @click="openRombelStudentsModal(c)" 
                    class="inline-flex items-center gap-1 px-2.5 py-1 rounded border border-brand-border bg-white font-medium text-brand-dark hover:bg-brand-cream transition-colors cursor-pointer text-[11px]"
                  >
                    <Users class="w-3 h-3 text-brand-muted" />
                    <span>Daftar Siswa</span>
                  </button>

                  <div class="flex items-center gap-1">
                    <button 
                      type="button" 
                      @click="openPromotionEngine(c)" 
                      class="p-1 rounded hover:bg-amber-50 text-amber-800 transition-colors cursor-pointer" 
                      title="Kenaikan Kelas"
                    >
                      <TrendingUp class="w-3.5 h-3.5" />
                    </button>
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

          <!-- Table Footer (Sesuai footer di templates/admin/academic.html) -->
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
      <!-- TAB 4: MATA PELAJARAN (Interactive DataTable)                      -->
      <!-- =================================================================== -->
      <div v-else-if="activeTab === 'subjects'" class="space-y-4">
        <div class="bg-brand-surface rounded-lg border border-brand-border overflow-hidden">
          
          <!-- DataTable Toolbar -->
          <div class="p-3.5 border-b border-brand-border flex flex-col sm:flex-row sm:items-center justify-between gap-3 bg-brand-cream/30 text-xs">
            <div class="flex items-center gap-3">
              <div class="flex items-center gap-1.5 text-brand-muted">
                <span>Baris:</span>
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
            </div>

            <div class="flex items-center gap-2.5 w-full sm:w-auto">
              <!-- Search box -->
              <div class="relative flex-1 sm:w-64">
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

              <!-- Tombol Tambah Mapel -->
              <button 
                type="button" 
                @click="openCreateSubjectModal" 
                class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-dark cursor-pointer transition-colors shadow-xs shrink-0"
                title="Tambah Mata Pelajaran Baru"
              >
                <Plus class="w-3.5 h-3.5" />
                <span>Tambah Mapel</span>
              </button>
            </div>
          </div>

          <!-- Table View -->
          <div class="overflow-x-auto w-full">
            <table class="w-full text-left text-xs border-collapse min-w-[620px]">
              <thead class="bg-brand-cream/70 border-b border-brand-border text-brand-muted font-bold text-[11px] whitespace-nowrap">
                <tr>
                  <th class="p-3 w-12 text-center">No</th>
                  <th 
                    @click="handleSortSubjects('code')" 
                    class="p-3 w-36 cursor-pointer hover:bg-brand-cream transition-colors select-none"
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
                <tr v-if="filteredSubjects.length === 0">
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
                      Fase D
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

          <!-- DataTable Footer (Pagination) -->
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
                class="px-2.5 py-1 rounded border border-brand-border bg-white text-xs disabled:opacity-50 cursor-pointer hover:bg-brand-cream transition-colors"
                title="Halaman Sebelumnya"
              >
                Sebelumnya
              </button>
              <button 
                v-for="p in totalSubjectsPages" 
                :key="p" 
                type="button" 
                @click="subjectsPage = p" 
                :class="[
                  'px-2.5 py-1 rounded text-xs font-semibold cursor-pointer transition-colors',
                  subjectsPage === p ? 'bg-brand-primary text-white font-bold' : 'border border-brand-border bg-white text-brand-dark hover:bg-brand-cream'
                ]"
              >
                {{ p }}
              </button>
              <button 
                type="button" 
                @click="subjectsPage++" 
                :disabled="subjectsPage >= totalSubjectsPages"
                class="px-2.5 py-1 rounded border border-brand-border bg-white text-xs disabled:opacity-50 cursor-pointer hover:bg-brand-cream transition-colors"
                title="Halaman Selanjutnya"
              >
                Selanjutnya
              </button>
            </div>
          </div>

        </div>
      </div>

      <!-- =================================================================== -->
      <!-- TAB 5: RIWAYAT KENAIKAN & KELULUSAN                                 -->
      <!-- =================================================================== -->
      <div v-else-if="activeTab === 'history'" class="space-y-4">
        <!-- Metric Counter Cards -->
        <div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
          <div class="bg-brand-surface rounded-lg border border-brand-border p-3 flex items-center gap-3 shadow-xs">
            <div class="w-9 h-9 rounded-md bg-stone-100 border border-brand-border flex items-center justify-center text-brand-dark shrink-0">
              <History class="w-4 h-4 text-brand-muted" />
            </div>
            <div>
              <p class="text-[11px] font-semibold text-brand-muted">Total Riwayat</p>
              <p class="text-base font-bold text-brand-dark">{{ historyTotalCount }}</p>
            </div>
          </div>

          <div class="bg-brand-surface rounded-lg border border-brand-border p-3 flex items-center gap-3 shadow-xs">
            <div class="w-9 h-9 rounded-md bg-emerald-50 border border-emerald-200 flex items-center justify-center text-emerald-700 shrink-0">
              <TrendingUp class="w-4 h-4" />
            </div>
            <div>
              <p class="text-[11px] font-semibold text-brand-muted">Naik Kelas</p>
              <p class="text-base font-bold text-emerald-800">{{ historyPromotedCount }}</p>
            </div>
          </div>

          <div class="bg-brand-surface rounded-lg border border-brand-border p-3 flex items-center gap-3 shadow-xs">
            <div class="w-9 h-9 rounded-md bg-blue-50 border border-blue-200 flex items-center justify-center text-blue-700 shrink-0">
              <GraduationCap class="w-4 h-4" />
            </div>
            <div>
              <p class="text-[11px] font-semibold text-brand-muted">Lulus Sekolah</p>
              <p class="text-base font-bold text-blue-800">{{ historyGraduatedCount }}</p>
            </div>
          </div>

          <div class="bg-brand-surface rounded-lg border border-brand-border p-3 flex items-center gap-3 shadow-xs">
            <div class="w-9 h-9 rounded-md bg-amber-50 border border-amber-200 flex items-center justify-center text-amber-700 shrink-0">
              <AlertCircle class="w-4 h-4" />
            </div>
            <div>
              <p class="text-[11px] font-semibold text-brand-muted">Tinggal Kelas</p>
              <p class="text-base font-bold text-amber-800">{{ historyRetainedCount }}</p>
            </div>
          </div>
        </div>

        <!-- DataTable Container -->
        <div class="bg-brand-surface rounded-lg border border-brand-border overflow-hidden">
          <!-- Header Bar -->
          <div class="p-4 border-b border-brand-border flex flex-col sm:flex-row sm:items-center justify-between gap-3 bg-brand-cream/30">
            <div>
              <h3 class="text-sm font-bold text-brand-dark">Jejak Audit Promosi Siswa</h3>
              <p class="text-xs text-brand-muted">Catatan permanen keputusan dewan guru terkait kenaikan kelas, kelulusan, dan tinggal kelas</p>
            </div>
            <div class="flex items-center gap-2">
              <button 
                type="button" 
                @click="fetchPromotionHistory" 
                :disabled="isLoadingHistory"
                class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-md border border-brand-border bg-white text-xs font-semibold text-brand-dark hover:bg-brand-cream cursor-pointer disabled:opacity-50 transition-colors shadow-xs"
                title="Segarkan Data Riwayat"
              >
                <RefreshCw :class="['w-3.5 h-3.5', isLoadingHistory ? 'animate-spin text-brand-primary' : '']" />
                <span>Segarkan</span>
              </button>
            </div>
          </div>

          <!-- Filter & Search Toolbar -->
          <div class="p-3 border-b border-brand-border bg-brand-cream/10 flex flex-col lg:flex-row lg:items-center justify-between gap-3 text-xs">
            <!-- Search Bar -->
            <div class="relative flex-1 min-w-[220px]">
              <span class="absolute inset-y-0 left-0 flex items-center pl-2.5 text-brand-muted">
                <Search class="w-3.5 h-3.5" />
              </span>
              <input 
                type="text" 
                v-model="historySearch" 
                placeholder="Cari nama siswa, NISN, kelas asal/tujuan, petugas..." 
                class="w-full pl-8 pr-3 py-1.5 rounded-md border border-brand-border bg-white text-xs text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary placeholder:text-brand-muted/70"
              >
            </div>

            <!-- Filters Group -->
            <div class="flex flex-wrap items-center gap-2">
              <!-- Filter Tipe Keputusan -->
              <div class="flex items-center gap-1">
                <select 
                  v-model="historyActionFilter" 
                  class="px-2.5 py-1.5 rounded-md border border-brand-border bg-white text-xs text-brand-dark font-medium focus:outline-none focus:ring-1 focus:ring-brand-primary"
                >
                  <option value="all">Semua Keputusan</option>
                  <option value="promote">Naik Kelas</option>
                  <option value="graduate">Lulus Sekolah</option>
                  <option value="retain">Tinggal Kelas</option>
                </select>
              </div>

              <!-- Filter Tahun Ajaran -->
              <div class="flex items-center gap-1">
                <select 
                  v-model="historyYearFilter" 
                  class="px-2.5 py-1.5 rounded-md border border-brand-border bg-white text-xs text-brand-dark font-medium focus:outline-none focus:ring-1 focus:ring-brand-primary"
                >
                  <option value="all">Semua Tahun Ajaran</option>
                  <option v-for="y in academicYears" :key="y.id" :value="y.id">
                    {{ y.name }} {{ y.is_active ? '(Aktif)' : '' }}
                  </option>
                </select>
              </div>

              <!-- Filter Kelas Asal -->
              <div class="flex items-center gap-1">
                <select 
                  v-model="historyClassFilter" 
                  class="px-2.5 py-1.5 rounded-md border border-brand-border bg-white text-xs text-brand-dark font-medium focus:outline-none focus:ring-1 focus:ring-brand-primary"
                >
                  <option value="all">Semua Rombel Asal</option>
                  <option v-for="c in classes" :key="c.id" :value="c.id">
                    {{ c.name }} (Kelas {{ c.grade_level }})
                  </option>
                </select>
              </div>

              <!-- Page Size Selector -->
              <div class="flex items-center gap-1">
                <select 
                  v-model.number="historyPageSize" 
                  class="px-2 py-1.5 rounded-md border border-brand-border bg-white text-xs text-brand-dark font-medium focus:outline-none focus:ring-1 focus:ring-brand-primary"
                >
                  <option :value="10">10 / hal</option>
                  <option :value="25">25 / hal</option>
                  <option :value="50">50 / hal</option>
                  <option :value="100">100 / hal</option>
                </select>
              </div>

              <!-- Reset Filter Button -->
              <button 
                v-if="isHistoryFilterActive" 
                type="button" 
                @click="resetHistoryFilters" 
                class="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-md border border-brand-border bg-white text-xs font-semibold text-brand-muted hover:text-brand-dark hover:bg-brand-cream cursor-pointer transition-colors"
                title="Hapus Semua Filter"
              >
                <RotateCcw class="w-3 h-3" />
                <span>Reset</span>
              </button>
            </div>
          </div>

          <!-- Table View -->
          <div class="overflow-x-auto w-full">
            <table class="w-full text-left text-xs border-collapse min-w-[860px]">
              <thead class="bg-brand-cream/70 border-b border-brand-border text-brand-muted font-bold text-[11px] whitespace-nowrap select-none">
                <tr>
                  <th class="p-3 w-12 text-center">No</th>
                  <th 
                    @click="handleSortHistory('student_name')" 
                    class="p-3 cursor-pointer hover:bg-brand-cream transition-colors"
                    title="Urutkan berdasarkan nama siswa"
                  >
                    <div class="flex items-center gap-1">
                      <span>Nama Siswa</span>
                      <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                    </div>
                  </th>
                  <th 
                    @click="handleSortHistory('student_nisn')" 
                    class="p-3 cursor-pointer hover:bg-brand-cream transition-colors"
                    title="Urutkan berdasarkan NISN"
                  >
                    <div class="flex items-center gap-1">
                      <span>NISN</span>
                      <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                    </div>
                  </th>
                  <th 
                    @click="handleSortHistory('action_type')" 
                    class="p-3 cursor-pointer hover:bg-brand-cream transition-colors"
                    title="Urutkan berdasarkan tipe keputusan"
                  >
                    <div class="flex items-center gap-1">
                      <span>Keputusan</span>
                      <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                    </div>
                  </th>
                  <th class="p-3">Tahun Ajaran</th>
                  <th 
                    @click="handleSortHistory('from_class_name')" 
                    class="p-3 cursor-pointer hover:bg-brand-cream transition-colors"
                    title="Urutkan berdasarkan rombel asal"
                  >
                    <div class="flex items-center gap-1">
                      <span>Rombel Asal</span>
                      <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                    </div>
                  </th>
                  <th 
                    @click="handleSortHistory('to_class_name')" 
                    class="p-3 cursor-pointer hover:bg-brand-cream transition-colors"
                    title="Urutkan berdasarkan rombel tujuan"
                  >
                    <div class="flex items-center gap-1">
                      <span>Rombel Tujuan</span>
                      <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                    </div>
                  </th>
                  <th 
                    @click="handleSortHistory('decision_date')" 
                    class="p-3 cursor-pointer hover:bg-brand-cream transition-colors"
                    title="Urutkan berdasarkan tanggal penetapan"
                  >
                    <div class="flex items-center gap-1">
                      <span>Tanggal Penetapan</span>
                      <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                    </div>
                  </th>
                  <th 
                    @click="handleSortHistory('processed_by_name')" 
                    class="p-3 cursor-pointer hover:bg-brand-cream transition-colors"
                    title="Urutkan berdasarkan petugas"
                  >
                    <div class="flex items-center gap-1">
                      <span>Diproses Oleh</span>
                      <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                    </div>
                  </th>
                  <th class="p-3">Catatan / Rapat</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-brand-border">
                <tr v-if="isLoadingHistory">
                  <td colspan="10" class="p-8 text-center">
                    <div class="loader mx-auto"></div>
                    <p class="text-xs text-brand-muted mt-2">Memuat riwayat promosi...</p>
                  </td>
                </tr>
                <tr v-else-if="filteredPromotionHistory.length === 0">
                  <td colspan="10" class="p-8 text-center text-brand-muted text-xs">
                    <div v-if="isHistoryFilterActive" class="space-y-2">
                      <p>Tidak ada catatan riwayat yang sesuai dengan filter atau kata kunci pencarian.</p>
                      <button 
                        type="button" 
                        @click="resetHistoryFilters" 
                        class="px-3 py-1 rounded-md border border-brand-border bg-white text-xs font-semibold text-brand-dark hover:bg-brand-cream cursor-pointer transition-colors"
                      >
                        Reset Filter
                      </button>
                    </div>
                    <div v-else>
                      <p>Belum ada catatan riwayat promosi kenaikan kelas atau kelulusan yang tersimpan.</p>
                    </div>
                  </td>
                </tr>
                <tr 
                  v-for="(h, idx) in paginatedPromotionHistory" 
                  :key="h.id" 
                  class="hover:bg-brand-cream/30 whitespace-nowrap transition-colors"
                >
                  <td class="p-3 text-center font-mono text-brand-muted">
                    {{ ((historyPage - 1) * historyPageSize) + idx + 1 }}
                  </td>
                  <td class="p-3 font-bold text-brand-dark">{{ h.student_name }}</td>
                  <td class="p-3 font-mono text-brand-muted">{{ h.student_nisn || '-' }}</td>
                  <td class="p-3">
                    <span 
                      v-if="h.action_type === 'promote'" 
                      class="px-2 py-0.5 rounded text-[10px] font-bold bg-emerald-50 text-emerald-800 border border-emerald-200"
                    >
                      Naik Kelas
                    </span>
                    <span 
                      v-else-if="h.action_type === 'graduate'" 
                      class="px-2 py-0.5 rounded text-[10px] font-bold bg-blue-50 text-blue-800 border border-blue-200"
                    >
                      Lulus (Alumni)
                    </span>
                    <span 
                      v-else 
                      class="px-2 py-0.5 rounded text-[10px] font-bold bg-amber-50 text-amber-800 border border-amber-200"
                    >
                      Tinggal Kelas
                    </span>
                  </td>
                  <td class="p-3 text-brand-dark font-medium">{{ h.academic_year_name || '-' }}</td>
                  <td class="p-3 font-medium text-brand-dark">{{ h.from_class_name }}</td>
                  <td class="p-3 font-medium text-brand-dark">{{ h.to_class_name || '-' }}</td>
                  <td class="p-3 text-brand-muted font-mono">{{ h.decision_date }}</td>
                  <td class="p-3 text-brand-dark">{{ h.processed_by_name }}</td>
                  <td class="p-3 text-brand-muted max-w-[200px] truncate" :title="h.notes">
                    {{ h.notes || '-' }}
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <!-- DataTable Footer (Pagination) -->
          <div class="p-3 border-t border-brand-border bg-brand-cream/30 flex flex-col sm:flex-row items-center justify-between gap-2 text-xs">
            <p class="text-brand-muted">
              {{ totalFilteredHistoryCount === 0 
                ? 'Menampilkan 0 riwayat' 
                : `Menampilkan ${((historyPage - 1) * historyPageSize) + 1} sampai ${Math.min(historyPage * historyPageSize, totalFilteredHistoryCount)} dari ${totalFilteredHistoryCount} riwayat` 
              }}
            </p>

            <div v-if="totalHistoryPages > 1" class="flex items-center gap-1">
              <button 
                type="button" 
                @click="historyPage--" 
                :disabled="historyPage <= 1"
                class="px-2.5 py-1 rounded border border-brand-border bg-white text-xs disabled:opacity-50 cursor-pointer hover:bg-brand-cream transition-colors"
                title="Halaman Sebelumnya"
              >
                Sebelumnya
              </button>

              <template v-for="(p, pIdx) in displayedHistoryPageNumbers" :key="pIdx">
                <span v-if="p === '...'" class="px-2 py-1 text-xs text-brand-muted select-none">...</span>
                <button 
                  v-else 
                  type="button" 
                  @click="historyPage = p" 
                  :class="[
                    'px-2.5 py-1 rounded text-xs font-semibold cursor-pointer transition-colors',
                    historyPage === p ? 'bg-brand-primary text-white font-bold' : 'border border-brand-border bg-white text-brand-dark hover:bg-brand-cream'
                  ]"
                >
                  {{ p }}
                </button>
              </template>

              <button 
                type="button" 
                @click="historyPage++" 
                :disabled="historyPage >= totalHistoryPages"
                class="px-2.5 py-1 rounded border border-brand-border bg-white text-xs disabled:opacity-50 cursor-pointer hover:bg-brand-cream transition-colors"
                title="Halaman Selanjutnya"
              >
                Selanjutnya
              </button>
            </div>
          </div>
        </div>
      </div>

    </div>

    <!-- ===================================================================== -->
    <!-- MODAL: Tambah Periode / Rombel Baru (Sesuai academicModal)             -->
    <!-- ===================================================================== -->
    <BaseModal
      :isOpen="isClassModalOpen"
      :title="isEditingClass ? 'Edit Rombongan Belajar' : 'Tambah Periode / Rombel Baru'"
      subtitle="Konfigurasi struktur rombongan belajar dan periode akademik"
      maxWidth="max-w-lg"
      @close="isClassModalOpen = false"
    >
      <form @submit.prevent="handleSaveClass" class="space-y-3.5 text-xs">
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <div>
            <label class="block font-semibold text-brand-dark mb-1">Nama Rombel</label>
            <input 
              type="text" 
              v-model="classFormData.name" 
              required 
              placeholder="Contoh: VII-A, VIII-B" 
              class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
            >
          </div>
          <div>
            <label class="block font-semibold text-brand-dark mb-1">Tingkat Kelas</label>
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
          <label class="block font-semibold text-brand-dark mb-1">Departemen / Jurusan</label>
          <select 
            v-model="classFormData.department_id" 
            class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
          >
            <option v-for="p in programs" :key="p.id" :value="p.id">{{ p.name }}</option>
          </select>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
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
          <div>
            <label class="block font-semibold text-brand-dark mb-1">Kapasitas Maksimal</label>
            <input 
              type="number" 
              v-model="classFormData.quota" 
              min="1" 
              max="45" 
              class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
            >
          </div>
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
            <div v-if="isSubmittingClass" class="loader !w-3.5 !h-3.5"></div>
          </button>
        </div>
      </form>
    </BaseModal>

    <!-- ===================================================================== -->
    <!-- MODAL: Tambah / Edit Mata Pelajaran                                   -->
    <!-- ===================================================================== -->
    <BaseModal
      :isOpen="isSubjectModalOpen"
      :title="isEditingSubject ? 'Edit Mata Pelajaran' : 'Tambah Mata Pelajaran Baru'"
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
            placeholder="Contoh: MULOK-BD, TIK, PAI" 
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
            placeholder="Contoh: Bahasa Daerah (Sunda)" 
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
            <div v-if="isSubmittingSubject" class="loader !w-3.5 !h-3.5"></div>
          </button>
        </div>
      </form>
    </BaseModal>

    <!-- ===================================================================== -->
    <!-- MODAL: Edit Program Keahlian / Departemen (Ketua Program)             -->
    <!-- ===================================================================== -->
    <BaseModal
      :isOpen="isDepartmentModalOpen"
      title="Edit Program Keahlian"
      maxWidth="max-w-md"
      @close="isDepartmentModalOpen = false"
    >
      <div v-if="deptModalError" class="mb-3.5 p-2.5 rounded-md bg-red-50 border border-red-200 text-red-800 text-xs flex items-center gap-2">
        <AlertCircle class="w-4 h-4 shrink-0 text-red-600" />
        <span>{{ deptModalError }}</span>
      </div>

      <form @submit.prevent="handleSaveDepartment" class="space-y-3.5 text-xs">
        <div>
          <label class="block font-semibold text-brand-dark mb-1">Nama Program / Departemen *</label>
          <input 
            type="text" 
            v-model="deptFormData.name" 
            required 
            placeholder="Contoh: Program Reguler" 
            class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white focus:outline-none focus:ring-1 focus:ring-brand-primary"
          >
        </div>

        <div>
          <label class="block font-semibold text-brand-dark mb-1">Ketua Program (Kepala Jurusan)</label>
          <select 
            v-model="deptFormData.head_teacher_id" 
            class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white focus:outline-none focus:ring-1 focus:ring-brand-primary"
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
          <p class="text-[11px] text-brand-muted mt-1">
            Pilih guru yang bertugas sebagai koordinator atau ketua program keahlian ini.
          </p>
        </div>

        <div class="flex items-center justify-end gap-2 pt-3 border-t border-brand-border">
          <button 
            type="button" 
            @click="isDepartmentModalOpen = false" 
            class="px-3.5 py-1.5 rounded-md border border-brand-border text-xs font-semibold text-brand-dark hover:bg-brand-cream cursor-pointer"
          >
            Batal
          </button>
          <button 
            type="submit" 
            :disabled="isSubmittingDept"
            class="px-4 py-1.5 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-dark disabled:opacity-50 cursor-pointer shadow-xs inline-flex items-center gap-2"
          >
            <span>{{ isSubmittingDept ? 'Menyimpan...' : 'Simpan Perubahan' }}</span>
            <div v-if="isSubmittingDept" class="loader !w-3.5 !h-3.5"></div>
          </button>
        </div>
      </form>
    </BaseModal>

    <!-- ===================================================================== -->
    <!-- MODAL: Tambah Tahun Ajaran Baru                                       -->
    <!-- ===================================================================== -->
    <BaseModal
      :isOpen="isYearModalOpen"
      title="Tambah Periode Tahun Ajaran Baru"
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
            placeholder="2027/2028" 
            class="w-full px-3 py-1.5 rounded-md border border-brand-border focus:ring-1 focus:ring-brand-primary focus:outline-none"
          >
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block font-semibold text-brand-dark mb-1">Tanggal Mulai *</label>
            <input 
              type="date" 
              v-model="newYearData.start_date" 
              required 
              class="w-full px-2.5 py-1.5 rounded-md border border-brand-border bg-white"
            >
          </div>
          <div>
            <label class="block font-semibold text-brand-dark mb-1">Tanggal Selesai *</label>
            <input 
              type="date" 
              v-model="newYearData.end_date" 
              required 
              class="w-full px-2.5 py-1.5 rounded-md border border-brand-border bg-white"
            >
          </div>
        </div>

        <div class="p-3 bg-brand-cream/60 rounded-lg border border-brand-border">
          <label class="flex items-center gap-2 cursor-pointer select-none">
            <input 
              type="checkbox" 
              v-model="newYearData.is_active" 
              class="rounded border-brand-border text-brand-primary accent-brand-primary"
            >
            <span class="font-semibold text-brand-dark text-xs">Jadikan sebagai tahun ajaran aktif saat ini</span>
          </label>
          <p class="text-[11px] text-brand-muted mt-1">Sistem otomatis membuat 2 semester (Ganjil & Genap) untuk periode ini.</p>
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
            {{ isSubmittingYear ? 'Membuat...' : 'Buat Periode' }}
          </button>
        </div>
      </form>
    </BaseModal>

    <!-- ===================================================================== -->
    <!-- MODAL: Rincian Siswa Rombel (Mode Baca Sahaja)                        -->
    <!-- ===================================================================== -->
    <BaseModal
      :isOpen="isRombelStudentsModalOpen && !!selectedRombel"
      :title="selectedRombel ? `Daftar Siswa Rombel: ${selectedRombel.name}` : 'Daftar Siswa Rombel'"
      :subtitle="selectedRombel ? `${selectedRombel.department_name} | Wali Kelas: ${selectedRombel.homeroom_teacher_name || '-'}` : ''"
      maxWidth="max-w-2xl"
      @close="isRombelStudentsModalOpen = false"
    >
      <div v-if="selectedRombel" class="space-y-4">
        <!-- Info Ringkas Siswa Aktif Terdaftar -->
        <div class="flex items-center justify-between border-b border-brand-border pb-2.5">
          <div class="flex items-center gap-2">
            <span class="text-xs font-semibold text-brand-dark">Siswa Aktif Terdaftar:</span>
            <span class="px-2 py-0.5 rounded-full text-[10px] font-mono font-bold bg-brand-primary text-white">
              {{ displayedRombelStudents.length }} Siswa
            </span>
          </div>
          <span class="text-[11px] text-brand-muted">
            Kapasitas Maksimal: 36 Siswa
          </span>
        </div>

        <!-- Body Modal / Table -->
        <div>
          <div v-if="isLoadingRombelStudents" class="py-12 text-center">
            <div class="loader mx-auto"></div>
            <p class="text-xs text-brand-muted mt-2">Memuat data siswa...</p>
          </div>

          <div v-else-if="displayedRombelStudents.length > 0">
            <table class="w-full text-left text-xs border-collapse">
              <thead class="bg-brand-cream/60 border-b border-brand-border text-brand-muted font-bold text-[11px] sticky top-0 bg-white">
                <tr>
                  <th class="p-2.5 w-12 text-center">No</th>
                  <th class="p-2.5">Nama Siswa</th>
                  <th class="p-2.5">NISN</th>
                  <th class="p-2.5 text-center">L/P</th>
                  <th class="p-2.5">Status Akademik</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-brand-border">
                <tr v-for="(stu, idx) in displayedRombelStudents" :key="stu.id" class="hover:bg-brand-cream/30">
                  <td class="p-2.5 text-center font-mono text-brand-muted">{{ idx + 1 }}</td>
                  <td class="p-2.5 font-bold text-brand-dark">{{ stu.student_name }}</td>
                  <td class="p-2.5 font-mono text-brand-muted">{{ stu.student_nisn || '-' }}</td>
                  <td class="p-2.5 text-center font-semibold">{{ stu.gender || '-' }}</td>
                  <td class="p-2.5">
                    <span class="px-2 py-0.5 rounded text-[10px] font-semibold bg-emerald-50 text-emerald-800 border border-emerald-200">
                      Aktif
                    </span>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <div v-else class="py-12 text-center text-brand-muted text-xs">
            Belum ada siswa aktif terdaftar di rombel ini. Rombel siap menerima pendaftaran atau kenaikan kelas siswa.
          </div>
        </div>
      </div>

      <template #footer>
        <div class="flex items-center justify-between w-full">
          <span class="text-xs font-semibold text-brand-muted">
            Total Siswa Aktif: {{ displayedRombelStudents.length }} Siswa
          </span>
          <button 
            type="button" 
            @click="isRombelStudentsModalOpen = false" 
            class="px-4 py-1.5 rounded-md border border-brand-border bg-white text-xs font-semibold text-brand-dark hover:bg-brand-cream cursor-pointer"
          >
            Tutup
          </button>
        </div>
      </template>
    </BaseModal>

    <!-- ===================================================================== -->
    <!-- MODAL: Mesin Kenaikan Kelas & Kelulusan (Promotion Wizard)         -->
    <!-- ===================================================================== -->
    <BaseModal
      :isOpen="isPromotionModalOpen"
      title="Mesin Kenaikan Kelas & Kelulusan Siswa"
      maxWidth="max-w-2xl"
      @close="isPromotionModalOpen = false"
    >
      <div class="space-y-4 text-xs">
        <!-- Form Pengaturan Promosi -->
        <div class="p-4 bg-brand-cream/60 rounded-lg border border-brand-border space-y-3">
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <div>
              <label class="block text-[11px] font-bold text-brand-muted uppercase mb-1">Rombel Asal *</label>
              <select 
                v-model="promoData.from_class_id" 
                @change="loadPromotionCandidates" 
                class="w-full px-2.5 py-1.5 rounded-md border border-brand-border bg-white text-xs font-semibold"
              >
                <option v-for="c in classes" :key="c.id" :value="c.id">
                  {{ c.name }} (Kelas {{ c.grade_level }} - {{ c.department_code }})
                </option>
              </select>
            </div>

            <div>
              <label class="block text-[11px] font-bold text-brand-muted uppercase mb-1">Tipe Keputusan Rapat *</label>
              <select 
                v-model="promoData.action_type" 
                class="w-full px-2.5 py-1.5 rounded-md border border-brand-border bg-white text-xs font-semibold"
              >
                <option value="promote">Naik Kelas (Promote)</option>
                <option value="retain">Tinggal Kelas (Retain)</option>
                <option value="graduate">Lulus Sekolah (Graduate)</option>
              </select>
            </div>
          </div>

          <!-- Kelas Tujuan (Khusus Naik Kelas / Mengulang) -->
          <div v-if="promoData.action_type !== 'graduate'" class="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <div>
              <label class="block text-[11px] font-bold text-brand-muted uppercase mb-1">
                Rombel Tujuan <span class="font-normal text-brand-muted">(Opsional / Otomatis)</span>
              </label>
              <select 
                v-model="promoData.to_class_id" 
                class="w-full px-2.5 py-1.5 rounded-md border border-brand-border bg-white text-xs"
              >
                <option value="">Belum Ditentukan (Hanya Update Tingkat Siswa)</option>
                <option v-for="tc in targetClassOptions" :key="tc.id" :value="tc.id">
                  {{ tc.name }} (Kelas {{ tc.grade_level }})
                </option>
              </select>
            </div>

            <div>
              <label class="block text-[11px] font-bold text-brand-muted uppercase mb-1">Tanggal Keputusan *</label>
              <input 
                type="date" 
                v-model="promoData.decision_date" 
                required 
                class="w-full px-2.5 py-1.5 rounded-md border border-brand-border bg-white text-xs"
              >
            </div>
          </div>

          <div v-else>
            <label class="block text-[11px] font-bold text-brand-muted uppercase mb-1">Tanggal Kelulusan Resmi *</label>
            <input 
              type="date" 
              v-model="promoData.decision_date" 
              required 
              class="w-full px-2.5 py-1.5 rounded-md border border-brand-border bg-white text-xs"
            >
          </div>

          <div>
            <label class="block text-[11px] font-bold text-brand-muted uppercase mb-1">Catatan Kenaikan Kelas / Berita Acara</label>
            <input 
              type="text" 
              v-model="promoData.notes" 
              placeholder="Contoh: Rapat Pleno Kenaikan Kelas Akhir Semester Genap" 
              class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white text-xs"
            >
          </div>
        </div>

        <!-- Tabel Seleksi Siswa -->
        <div>
          <div class="flex items-center justify-between mb-2">
            <span class="font-bold text-brand-dark text-xs">Pilih Siswa yang Diproses</span>
            <span class="text-[11px] text-brand-muted">
              Terpilih: <strong>{{ promoData.selected_student_ids.length }}</strong> dari {{ promoCandidates.length }} siswa
            </span>
          </div>

          <div v-if="isLoadingCandidates" class="py-8 text-center">
            <div class="loader mx-auto"></div>
            <p class="text-xs text-brand-muted mt-2">Memuat siswa kelas asal...</p>
          </div>

          <div v-else-if="promoCandidates.length > 0" class="border border-brand-border rounded-lg overflow-hidden max-h-56 overflow-y-auto">
            <table class="w-full text-left text-xs border-collapse">
              <thead class="bg-brand-cream/70 border-b border-brand-border text-[11px] font-bold text-brand-muted sticky top-0 bg-white">
                <tr>
                  <th class="p-2 text-center w-10">
                    <input 
                      type="checkbox" 
                      :checked="isAllStudentsSelected" 
                      @change="toggleSelectAllCandidates" 
                      class="rounded border-brand-border text-brand-primary accent-brand-primary cursor-pointer"
                    >
                  </th>
                  <th class="p-2">Nama Siswa</th>
                  <th class="p-2">NISN</th>
                  <th class="p-2 text-center">Tingkat Saat Ini</th>
                  <th class="p-2 text-center">Status</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-brand-border">
                <tr 
                  v-for="cand in promoCandidates" 
                  :key="cand.student_id" 
                  :class="['hover:bg-brand-cream/40 transition-colors', promoData.selected_student_ids.includes(cand.student_id) ? 'bg-amber-50/40' : '']"
                >
                  <td class="p-2 text-center">
                    <input 
                      type="checkbox" 
                      :value="cand.student_id" 
                      v-model="promoData.selected_student_ids" 
                      class="rounded border-brand-border text-brand-primary accent-brand-primary cursor-pointer"
                    >
                  </td>
                  <td class="p-2 font-bold text-brand-dark">{{ cand.full_name }}</td>
                  <td class="p-2 font-mono text-brand-muted">{{ cand.student_number || '-' }}</td>
                  <td class="p-2 text-center font-semibold">Kelas {{ cand.current_grade_level }}</td>
                  <td class="p-2 text-center capitalize text-brand-muted">{{ cand.academic_status }}</td>
                </tr>
              </tbody>
            </table>
          </div>

          <div v-else class="p-6 text-center bg-brand-cream/30 border border-brand-border rounded-lg text-brand-muted">
            Tidak ada siswa yang terdaftar di kelas rombel asal ini.
          </div>
        </div>
      </div>

      <!-- Wizard Footer -->
      <template #footer>
        <button 
          type="button" 
          @click="isPromotionModalOpen = false" 
          class="px-3.5 py-1.5 rounded-md border border-brand-border text-xs font-semibold text-brand-dark hover:bg-brand-cream cursor-pointer"
        >
          Batal
        </button>
        <button 
          type="button" 
          @click="handleExecutePromotion" 
          :disabled="promoData.selected_student_ids.length === 0 || isExecutingPromotion"
          class="inline-flex items-center gap-2 px-4 py-1.5 rounded-md bg-amber-700 text-white text-xs font-semibold hover:bg-amber-800 disabled:opacity-50 cursor-pointer shadow-xs"
        >
          <div v-if="isExecutingPromotion" class="loader !w-3.5 !h-3.5"></div>
          <span>{{ isExecutingPromotion ? 'Memproses Transaksi...' : 'Eksekusi Keputusan Promosi' }}</span>
        </button>
      </template>
    </BaseModal>

  </AdminLayout>
</template>

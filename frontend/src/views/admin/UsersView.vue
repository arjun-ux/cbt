<script setup>
import { ref, onMounted, watch, computed } from 'vue'
import AdminLayout from '@/layouts/AdminLayout.vue'
import BaseModal from '@/components/common/BaseModal.vue'
import { usersApi } from '@/api/users'
import { dashboardApi } from '@/api/dashboard'
import { useAuthStore } from '@/stores/auth'
import { useToastStore } from '@/stores/toast'
import { useConfirmStore } from '@/stores/confirm'
import {
  UserPlus,
  Search,
  Trash2,
  Edit3,
  Eye,
  X,
  AlertCircle,
  GraduationCap,
  Users,
  ChevronLeft,
  ChevronRight,
  ShieldCheck,
  Download,
  CheckSquare,
  Upload,
  FileSpreadsheet,
  CheckCircle2,
  ArrowLeft,
  Check,
  ArrowUpDown,
  Table as TableIcon,
  LayoutGrid,
  BookOpen,
  Award
} from 'lucide-vue-next'

const authStore = useAuthStore()
const toastStore = useToastStore()
const confirmStore = useConfirmStore()

const users = ref([])
const totalItems = ref(0)
const totalPages = ref(1)
const currentPage = ref(1)
const perPage = ref(10)
const searchQuery = ref('')
const selectedRole = ref('all') // 'all', 'student_active', 'student_graduated', 'teacher', 'admin'
const selectedStatus = ref('all') // 'all', 'active', 'suspended', 'inactive'
const viewMode = ref('table') // 'table' | 'cards'
const sortColumn = ref('full_name')
const sortDirection = ref('asc')
const isLoading = ref(false)

// Konfigurasi pemetaan filter kategori/peran (DRY)
const roleFilterConfig = {
  all: { role: undefined, enrollment_status: undefined },
  student_active: { role: 'student', enrollment_status: 'active' },
  student_graduated: { role: 'student', enrollment_status: 'graduated' },
  teacher: { role: 'teacher', enrollment_status: undefined },
  admin: { role: 'super_admin', enrollment_status: undefined }
}

const getRoleFilterParams = (categoryKey) => {
  return roleFilterConfig[categoryKey] || roleFilterConfig.all
}

// Statistik Ringkas Pengguna
const userStats = ref({
  total: 0,
  students: 0,
  alumni: 0,
  teachers: 0,
  admins: 0
})

// State Seleksi Massal (Checkbox / Selectbox) & Ekspor
const selectedUserIds = ref([])
const isBatchStatusModalOpen = ref(false)
const batchTargetStatus = ref('inactive') // 'active', 'inactive', 'suspended'
const isBatchProcessing = ref(false)
const isExporting = ref(false)

// State Modal Impor Massal CSV
const isImportModalOpen = ref(false)
const importStep = ref(1) // 1: Upload, 2: Pratinjau & Validasi, 3: Selesai
const importRole = ref('student') // 'student' | 'teacher'
const importFile = ref(null)
const importFileName = ref('')
const isValidatingFile = ref(false)
const validationResult = ref(null)
const isExecutingImport = ref(false)
const skipImportErrors = ref(true)
const importResult = ref(null)

const isAllSelected = computed(() => {
  if (users.value.length === 0) return false
  return users.value.every(u => selectedUserIds.value.includes(u.id))
})

const isIndeterminate = computed(() => {
  const selectedCount = users.value.filter(u => selectedUserIds.value.includes(u.id)).length
  return selectedCount > 0 && selectedCount < users.value.length
})

const toggleSelectAll = (e) => {
  if (e.target.checked) {
    const pageIds = users.value.map(u => u.id)
    selectedUserIds.value = Array.from(new Set([...selectedUserIds.value, ...pageIds]))
  } else {
    const pageIdSet = new Set(users.value.map(u => u.id))
    selectedUserIds.value = selectedUserIds.value.filter(id => !pageIdSet.has(id))
  }
}

// Modal Tambah Pengguna
const isCreateModalOpen = ref(false)
const isSubmitting = ref(false)
const modalError = ref('')
const newUserData = ref({
  full_name: '',
  username: '',
  email: '',
  password: 'Password123!',
  phone: '',
  role: 'student', // 'student', 'teacher', 'admin'
  employee_number: '',
  specialization: 'Matematika SMP',
  student_number: '',
  gender: 'L',
  birth_date: '',
  current_grade_level: 7,
  address: ''
})

// Modal Edit Pengguna
const isEditModalOpen = ref(false)
const editUserData = ref({
  id: '',
  full_name: '',
  username: '',
  email: '',
  phone: '',
  status: 'active',
  password: '',
  role: '',
  employee_number: '',
  specialization: '',
  student_number: '',
  gender: 'L',
  birth_date: '',
  current_grade_level: 7,
  enrollment_status: 'active',
  address: ''
})

// Modal Detail Pengguna
const isDetailModalOpen = ref(false)
const selectedUser = ref(null)

const fetchUsers = async () => {
  isLoading.value = true
  try {
    const filter = getRoleFilterParams(selectedRole.value)
    const params = {
      page: currentPage.value,
      limit: perPage.value,
      search: searchQuery.value.trim() || undefined,
      role: filter.role,
      status: selectedStatus.value === 'all' ? undefined : selectedStatus.value,
      enrollment_status: filter.enrollment_status
    }

    const response = await usersApi.getUsers(params)
    const data = response.data.data
    users.value = data.items || []
    totalItems.value = data.meta.total_items
    totalPages.value = data.meta.total_pages
  } catch (err) {
    toastStore.error('Gagal Memuat Data', err.response?.data?.message || 'Tidak dapat menghubungi server API.')
  } finally {
    isLoading.value = false
  }
}

const fetchUserStats = async () => {
  try {
    const [statsRes, adminRes, alumniRes] = await Promise.all([
      dashboardApi.getAdminStats().catch(() => null),
      usersApi.getUsers({ role: 'super_admin', limit: 1 }).catch(() => null),
      usersApi.getUsers({ role: 'student', enrollment_status: 'graduated', limit: 1 }).catch(() => null)
    ])
    if (statsRes?.data?.data) {
      const d = statsRes.data.data
      userStats.value.students = d.total_students || 0
      userStats.value.teachers = d.total_teachers || 0
    }
    if (adminRes?.data?.data?.meta) {
      userStats.value.admins = adminRes.data.data.meta.total_items || 1
    }
    if (alumniRes?.data?.data?.meta) {
      userStats.value.alumni = alumniRes.data.data.meta.total_items || 0
    }
    userStats.value.total = (userStats.value.students || 0) + (userStats.value.alumni || 0) + (userStats.value.teachers || 0) + (userStats.value.admins || 0)
  } catch (err) {
    console.error('Gagal memuat statistik pengguna:', err)
  }
}

onMounted(() => {
  fetchUsers()
  fetchUserStats()
})

watch([selectedRole, selectedStatus, perPage], () => {
  if (currentPage.value === 1) {
    fetchUsers()
  } else {
    currentPage.value = 1
  }
})

watch(currentPage, () => {
  selectedUserIds.value = []
  fetchUsers()
})

const changePage = (newPage) => {
  if (newPage >= 1 && newPage <= totalPages.value && newPage !== currentPage.value) {
    currentPage.value = newPage
  }
}

const paginationPages = computed(() => {
  const current = currentPage.value
  const total = totalPages.value
  if (total <= 7) {
    return Array.from({ length: total }, (_, i) => i + 1)
  }
  if (current <= 4) {
    return [1, 2, 3, 4, 5, '...', total]
  }
  if (current >= total - 3) {
    return [1, '...', total - 4, total - 3, total - 2, total - 1, total]
  }
  return [1, '...', current - 1, current, current + 1, '...', total]
})

const handleSort = (column) => {
  if (sortColumn.value === column) {
    sortDirection.value = sortDirection.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortColumn.value = column
    sortDirection.value = 'asc'
  }
}

const sortedUsers = computed(() => {
  let list = [...users.value]
  if (!sortColumn.value) return list

  list.sort((a, b) => {
    let valA = a[sortColumn.value]
    let valB = b[sortColumn.value]

    if (sortColumn.value === 'unit') {
      valA = a.enrollment_status === 'graduated' ? 'Alumni' : (a.specialization || (a.current_grade_level ? `Kelas ${a.current_grade_level}` : (a.roles?.includes('super_admin') ? 'Biro TI & Data' : '')))
      valB = b.enrollment_status === 'graduated' ? 'Alumni' : (b.specialization || (b.current_grade_level ? `Kelas ${b.current_grade_level}` : (b.roles?.includes('super_admin') ? 'Biro TI & Data' : '')))
    } else if (sortColumn.value === 'role') {
      valA = a.enrollment_status === 'graduated' ? 'Alumni' : (a.roles?.[0] || '')
      valB = b.enrollment_status === 'graduated' ? 'Alumni' : (b.roles?.[0] || '')
    }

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

let searchTimeout = null
const handleSearch = () => {
  clearTimeout(searchTimeout)
  searchTimeout = setTimeout(() => {
    if (currentPage.value === 1) {
      fetchUsers()
    } else {
      currentPage.value = 1
    }
  }, 350)
}

const openCreateModal = () => {
  modalError.value = ''
  newUserData.value = {
    full_name: '',
    username: '',
    email: '',
    password: 'Password123!',
    phone: '',
    role: 'student',
    employee_number: '',
    specialization: 'Matematika SMP',
    student_number: '',
    gender: 'L',
    birth_date: '',
    current_grade_level: 7,
    address: ''
  }
  isCreateModalOpen.value = true
}

const handleCreateUser = async () => {
  modalError.value = ''
  isSubmitting.value = true
  try {
    const payload = {
      full_name: newUserData.value.full_name,
      username: newUserData.value.username,
      email: newUserData.value.email ? newUserData.value.email.trim() : undefined,
      password: newUserData.value.password,
      phone: newUserData.value.phone ? newUserData.value.phone.trim() : undefined,
      role: newUserData.value.role === 'admin' ? 'super_admin' : newUserData.value.role,
    }

    if (newUserData.value.role === 'teacher') {
      payload.employee_number = newUserData.value.employee_number || undefined
      payload.specialization = newUserData.value.specialization || undefined
    } else if (newUserData.value.role === 'student') {
      payload.student_number = newUserData.value.student_number || undefined
      payload.gender = newUserData.value.gender
      payload.birth_date = newUserData.value.birth_date || undefined
      payload.current_grade_level = Number(newUserData.value.current_grade_level)
      payload.address = newUserData.value.address || undefined
    }

    await usersApi.createUser(payload)
    isCreateModalOpen.value = false
    toastStore.success('Pengguna Ditambahkan', `Akun ${newUserData.value.full_name} berhasil disimpan ke sistem.`)
    fetchUsers()
    fetchUserStats()
  } catch (err) {
    modalError.value = err.response?.data?.message || 'Gagal mendaftarkan pengguna baru.'
  } finally {
    isSubmitting.value = false
  }
}

const openEditModal = async (user) => {
  modalError.value = ''
  try {
    const res = await usersApi.getUser(user.id)
    const detail = res.data.data
    editUserData.value = {
      id: detail.id,
      full_name: detail.full_name || '',
      username: detail.username || '',
      email: detail.email || '',
      phone: detail.phone || '',
      status: detail.status || 'active',
      password: '',
      role: detail.roles?.[0] || 'student',
      employee_number: detail.teacher_profile?.employee_number || '',
      specialization: detail.teacher_profile?.specialization || '',
      student_number: detail.student_profile?.student_number || '',
      gender: detail.student_profile?.gender || 'L',
      birth_date: detail.student_profile?.birth_date ? detail.student_profile.birth_date.substring(0, 10) : '',
      current_grade_level: detail.student_profile?.current_grade_level || 7,
      enrollment_status: detail.student_profile?.enrollment_status || 'active',
      address: detail.student_profile?.address || ''
    }
    isEditModalOpen.value = true
  } catch (err) {
    toastStore.error('Gagal', 'Tidak dapat mengambil rincian data untuk diedit.')
  }
}

const handleUpdateUser = async () => {
  modalError.value = ''
  isSubmitting.value = true
  try {
    const payload = {
      full_name: editUserData.value.full_name,
      email: editUserData.value.email ? editUserData.value.email.trim() : undefined,
      phone: editUserData.value.phone ? editUserData.value.phone.trim() : undefined,
      status: editUserData.value.status,
      password: editUserData.value.password ? editUserData.value.password : undefined,
      employee_number: editUserData.value.employee_number || undefined,
      specialization: editUserData.value.specialization || undefined,
      student_number: editUserData.value.student_number || undefined,
      gender: editUserData.value.gender || undefined,
      birth_date: editUserData.value.birth_date || undefined,
      current_grade_level: editUserData.value.current_grade_level ? Number(editUserData.value.current_grade_level) : undefined,
      enrollment_status: editUserData.value.enrollment_status || undefined,
      address: editUserData.value.address || undefined
    }

    await usersApi.updateUser(editUserData.value.id, payload)
    isEditModalOpen.value = false
    toastStore.success('Pengguna Diperbarui', `Perubahan data ${editUserData.value.full_name} berhasil disimpan.`)
    fetchUsers()
    fetchUserStats()
  } catch (err) {
    modalError.value = err.response?.data?.message || 'Gagal memperbarui data pengguna.'
  } finally {
    isSubmitting.value = false
  }
}

const viewUserDetail = async (user) => {
  try {
    const res = await usersApi.getUser(user.id)
    selectedUser.value = res.data.data
    isDetailModalOpen.value = true
  } catch (err) {
    toastStore.error('Gagal', 'Tidak dapat mengambil detail pengguna.')
  }
}

const confirmDelete = async (user) => {
  if (user.id === authStore.user?.id) {
    toastStore.error('Tindakan Ditolak', 'Anda tidak dapat menghapus atau menonaktifkan akun Anda sendiri yang sedang aktif.')
    return
  }

  const isConfirmed = await confirmStore.ask({
    title: 'Konfirmasi Penghapusan Akun',
    message: `Data akun ${user.full_name} (@${user.username}) akan dinonaktifkan/dihapus dari operasional sekolah harian.\n\nCatatan: Jika hanya ingin memblokir akses login sementara tanpa menghapus, Anda dapat mengubah status ke Nonaktif via tombol Edit.`,
    type: 'danger',
    confirmText: 'Ya, Hapus Akun',
    cancelText: 'Batal'
  })

  if (!isConfirmed) return

  isSubmitting.value = true
  try {
    await usersApi.deleteUser(user.id)
    toastStore.info('Pengguna Dihapus', `Data akun ${user.full_name} berhasil dihapus dari sistem operasional.`)
    fetchUsers()
    fetchUserStats()
  } catch (err) {
    toastStore.error('Gagal', err.response?.data?.message || 'Gagal menghapus pengguna.')
  } finally {
    isSubmitting.value = false
  }
}

// Ekspor Data ke CSV
const escapeCSV = (val) => {
  if (val === null || val === undefined) return '""'
  const str = String(val).trim()
  if (str.includes(',') || str.includes('"') || str.includes('\n') || str.includes('\r')) {
    return `"${str.replace(/"/g, '""')}"`
  }
  return `"${str}"`
}

const handleExportCSV = async (onlySelected = false) => {
  isExporting.value = true
  try {
    let exportItems = []

    if (onlySelected && selectedUserIds.value.length > 0) {
      const idSet = new Set(selectedUserIds.value)
      exportItems = users.value.filter(u => idSet.has(u.id))
      // Jika ada yang belum termuat di halaman saat ini, ambil dari server
      if (exportItems.length < selectedUserIds.value.length) {
        const res = await usersApi.getUsers({ limit: 1000 })
        const allLoaded = res.data.data.items || []
        exportItems = allLoaded.filter(u => idSet.has(u.id))
      }
    } else {
      const filter = getRoleFilterParams(selectedRole.value)
      const res = await usersApi.getUsers({
        limit: 1000,
        search: searchQuery.value.trim() || undefined,
        role: filter.role,
        status: selectedStatus.value === 'all' ? undefined : selectedStatus.value,
        enrollment_status: filter.enrollment_status
      })
      exportItems = res.data.data.items || []
    }

    if (exportItems.length === 0) {
      toastStore.warning('Ekspor Dibatalkan', 'Tidak ada data pengguna yang dapat diekspor.')
      return
    }

    const headers = [
      'No',
      'Nomor Induk',
      'Nama Lengkap',
      'Username',
      'Email',
      'Peran',
      'Unit / Spesialisasi',
      'Status Operasional',
      'Tanggal Terdaftar'
    ]

    const rows = exportItems.map((u, index) => {
      let unit = '-'
      if (u.enrollment_status === 'graduated') unit = 'Alumni / Lulus'
      else if (u.specialization) unit = u.specialization
      else if (u.current_grade_level) unit = `Kelas ${u.current_grade_level}`
      else if (u.roles?.includes('super_admin')) unit = 'Biro TI & Data'

      const statusLabel = u.status === 'active' ? 'Aktif' : (u.status === 'suspended' ? 'Ditangguhkan' : 'Nonaktif')
      const roleLabel = getRoleBadge(u.roles, u.enrollment_status).label
      const createdAtStr = u.created_at ? new Date(u.created_at).toLocaleDateString('id-ID') : '-'

      return [
        index + 1,
        escapeCSV(u.identifier_number || '-'),
        escapeCSV(u.full_name),
        escapeCSV('@' + u.username),
        escapeCSV(u.email || '-'),
        escapeCSV(roleLabel),
        escapeCSV(unit),
        escapeCSV(statusLabel),
        escapeCSV(createdAtStr)
      ].join(',')
    })

    const csvContent = '\uFEFF' + [headers.join(','), ...rows].join('\r\n')
    const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' })
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    const dateStr = new Date().toISOString().slice(0, 10)
    link.href = url
    link.setAttribute('download', `data-pengguna-smp-${dateStr}.csv`)
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
    URL.revokeObjectURL(url)

    toastStore.success('Ekspor CSV Selesai', `${exportItems.length} baris data pengguna berhasil diunduh.`)
  } catch (err) {
    toastStore.error('Gagal Ekspor CSV', err.response?.data?.message || 'Terjadi kesalahan saat mengekspor data.')
  } finally {
    isExporting.value = false
  }
}

// Aksi Massal: Hapus
const openBatchDeleteModal = async () => {
  if (selectedUserIds.value.length === 0) return

  let warningNote = ''
  if (selectedUserIds.value.includes(authStore.user?.id)) {
    warningNote = `\n\nCatatan: Akun Anda sendiri (@${authStore.user?.username}) akan otomatis dilewati demi keamanan sesi.`
  }

  const isConfirmed = await confirmStore.ask({
    title: 'Konfirmasi Penghapusan Massal',
    message: `Sebanyak ${selectedUserIds.value.length} akun pengguna yang dipilih akan dinonaktifkan / dihapus dari operasional sekolah.${warningNote}`,
    type: 'danger',
    confirmText: `Hapus ${selectedUserIds.value.length} Akun`,
    cancelText: 'Batal'
  })

  if (!isConfirmed) return

  isBatchProcessing.value = true
  try {
    const res = await usersApi.batchDelete(selectedUserIds.value)
    const affected = res.data.data?.affected || selectedUserIds.value.length
    toastStore.success('Penghapusan Massal Berhasil', `${affected} akun pengguna berhasil dinonaktifkan dari sistem.`)
    selectedUserIds.value = []
    await fetchUsers()
    fetchUserStats()
  } catch (err) {
    toastStore.error('Gagal Hapus Massal', err.response?.data?.message || 'Tidak dapat memproses penghapusan massal.')
  } finally {
    isBatchProcessing.value = false
  }
}

// Aksi Massal: Ubah Status
const openBatchStatusModal = () => {
  if (selectedUserIds.value.length === 0) return
  batchTargetStatus.value = 'inactive'
  isBatchStatusModalOpen.value = true
}

const handleBatchStatusUpdate = async () => {
  isBatchProcessing.value = true
  try {
    const res = await usersApi.batchUpdateStatus(selectedUserIds.value, batchTargetStatus.value)
    const affected = res.data.data?.affected || selectedUserIds.value.length
    const statusLabel = batchTargetStatus.value === 'active' ? 'Aktif' : (batchTargetStatus.value === 'suspended' ? 'Ditangguhkan' : 'Nonaktif')
    toastStore.success('Pembaruan Status Berhasil', `Status ${affected} akun berhasil diubah menjadi ${statusLabel}.`)
    selectedUserIds.value = []
    isBatchStatusModalOpen.value = false
    await fetchUsers()
    fetchUserStats()
  } catch (err) {
    toastStore.error('Gagal Ubah Status Massal', err.response?.data?.message || 'Tidak dapat memperbarui status akun terpilih.')
  } finally {
    isBatchProcessing.value = false
  }
}

// Aksi Impor Massal CSV
const openImportModal = () => {
  importStep.value = 1
  importRole.value = 'student'
  importFile.value = null
  importFileName.value = ''
  validationResult.value = null
  importResult.value = null
  skipImportErrors.value = true
  isImportModalOpen.value = true
}

const handleFileSelect = (event) => {
  const file = event.target.files?.[0]
  if (!file) return
  if (!file.name.toLowerCase().endsWith('.csv')) {
    toastStore.warning('Format Berkas Tidak Sesuai', 'Hanya berkas berformat .csv yang didukung.')
    return
  }
  importFile.value = file
  importFileName.value = file.name
}

const handleDownloadTemplate = async (role) => {
  try {
    const res = await usersApi.downloadTemplate(role)
    const blob = new Blob([res.data], { type: 'text/csv;charset=utf-8;' })
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.setAttribute('download', `template-import-${role === 'teacher' ? 'guru' : 'siswa'}-smp.csv`)
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
    URL.revokeObjectURL(url)
    toastStore.info('Template Diunduh', `Template berkas CSV ${role === 'teacher' ? 'Guru' : 'Siswa'} berhasil diunduh.`)
  } catch (err) {
    toastStore.error('Gagal Mengunduh Template', 'Tidak dapat mengunduh berkas template dari server.')
  }
}

const handleValidateImport = async () => {
  if (!importFile.value) {
    toastStore.warning('Berkas Belum Dipilih', 'Silakan pilih berkas CSV terlebih dahulu sebelum memvalidasi.')
    return
  }

  isValidatingFile.value = true
  try {
    const formData = new FormData()
    formData.append('file', importFile.value)
    formData.append('role', importRole.value)

    const res = await usersApi.validateImport(formData)
    validationResult.value = res.data.data
    importStep.value = 2
  } catch (err) {
    toastStore.error('Validasi Gagal', err.response?.data?.message || 'Terjadi kesalahan saat memvalidasi berkas CSV.')
  } finally {
    isValidatingFile.value = false
  }
}

const handleExecuteImport = async () => {
  if (isExecutingImport.value) return
  if (!validationResult.value || !validationResult.value.rows) return

  isExecutingImport.value = true
  try {
    const payload = {
      role: importRole.value,
      skip_errors: skipImportErrors.value,
      rows: validationResult.value.rows
    }

    const res = await usersApi.executeImport(payload)
    importResult.value = res.data.data
    importStep.value = 3

    if (importResult.value.imported_count > 0 && importResult.value.failed_count === 0) {
      toastStore.success('Impor Berhasil', `${importResult.value.imported_count} akun pengguna baru berhasil didaftarkan.`)
    } else if (importResult.value.imported_count > 0 && importResult.value.failed_count > 0) {
      toastStore.warning('Impor Selesai dengan Sebagian Catatan', `${importResult.value.imported_count} akun berhasil terdaftar, ${importResult.value.failed_count} baris gagal.`)
    } else {
      toastStore.error('Impor Gagal', `Tidak ada akun yang berhasil didaftarkan (${importResult.value.failed_count} baris gagal). Silakan periksa rincian kesalahan.`)
    }

    await fetchUsers()
    fetchUserStats()
  } catch (err) {
    toastStore.error('Gagal Eksekusi Impor', err.response?.data?.message || 'Terjadi kesalahan saat memproses data impor.')
  } finally {
    isExecutingImport.value = false
  }
}

const getRoleBadge = (roles, enrollmentStatus) => {
  if (!roles || roles.length === 0) return { label: 'User', class: 'bg-brand-cream text-brand-dark' }
  if (roles.includes('super_admin')) return { label: 'Admin', class: 'bg-brand-sand text-brand-dark font-bold' }
  if (roles.includes('teacher')) return { label: 'Guru', class: 'bg-emerald-50 text-emerald-800 border border-emerald-200' }
  if (roles.includes('student')) {
    if (enrollmentStatus === 'graduated') {
      return { label: 'Alumni', class: 'bg-purple-50 text-purple-800 border border-purple-200 font-semibold' }
    }
    return { label: 'Siswa', class: 'bg-blue-50 text-blue-800 border border-blue-200' }
  }
  return { label: roles[0], class: 'bg-brand-cream text-brand-dark' }
}

const getEnrollmentStatusLabel = (status) => {
  if (status === 'graduated') return 'Alumni / Lulus'
  if (status === 'active') return 'Aktif'
  if (status === 'transferred') return 'Pindah Sekolah'
  if (status === 'dropped_out') return 'Keluar (DO)'
  return status || '-'
}
</script>

<template>
  <AdminLayout>
    <div class="space-y-5">

      <!-- Page Header & Aksi Utama -->
      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pb-2 border-b border-brand-border">
        <div>
          <h2 class="text-xl font-bold text-brand-dark">Manajemen Pengguna</h2>
          <p class="text-xs text-brand-muted mt-0.5">
            Kelola data akun Guru, Siswa, dan Administrator beserta profil akademiknya secara terpusat.
          </p>
        </div>
        <div class="flex items-center gap-2">
          <button 
            type="button"
            @click="openImportModal"
            class="inline-flex items-center gap-1.5 px-3 py-2 rounded-md border border-brand-border bg-white text-xs font-semibold text-brand-dark hover:bg-brand-cream transition-colors cursor-pointer shadow-xs"
            title="Pendaftaran massal akun Siswa / Guru via berkas CSV"
          >
            <Upload class="w-3.5 h-3.5 text-brand-muted" />
            <span>Impor CSV</span>
          </button>

          <button 
            type="button"
            @click="handleExportCSV(false)"
            :disabled="isExporting"
            class="inline-flex items-center gap-1.5 px-3 py-2 rounded-md border border-brand-border bg-white text-xs font-semibold text-brand-dark hover:bg-brand-cream transition-colors cursor-pointer shadow-xs disabled:opacity-50"
            title="Unduh seluruh data pengguna terfilter ke format CSV"
          >
            <Download class="w-3.5 h-3.5 text-brand-muted" />
            <span>{{ isExporting ? 'Mengekspor...' : 'Ekspor CSV' }}</span>
          </button>

          <button 
            @click="openCreateModal"
            class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark transition-colors cursor-pointer shadow-xs"
          >
            <UserPlus class="w-3.5 h-3.5" />
            <span>Tambah Pengguna</span>
          </button>
        </div>
      </div>

      <!-- Ringkasan Statistik Pengguna Cepat -->
      <div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-5 gap-3">
        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Total Pengguna</span>
            <Users class="w-4 h-4 text-brand-primary" />
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">{{ userStats.total }}</p>
        </div>
        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Siswa Aktif</span>
            <GraduationCap class="w-4 h-4 text-emerald-600" />
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">{{ userStats.students }}</p>
        </div>
        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Alumni / Lulus</span>
            <Award class="w-4 h-4 text-purple-600" />
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">{{ userStats.alumni }}</p>
        </div>
        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Guru Pengampu</span>
            <BookOpen class="w-4 h-4 text-brand-goldDark" />
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">{{ userStats.teachers }}</p>
        </div>
        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Administrator</span>
            <ShieldCheck class="w-4 h-4 text-brand-primary" />
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">{{ userStats.admins }}</p>
        </div>
      </div>

      <!-- Container DataTable / Card View -->
      <div class="bg-brand-surface rounded-lg border border-brand-border overflow-hidden shadow-xs">
        
        <!-- Toolbar Kontrol: Filter, Pencarian, Mode View -->
        <div class="p-3.5 border-b border-brand-border flex flex-col md:flex-row md:items-center justify-between gap-3 bg-brand-cream/30 text-xs">
          
          <div class="flex flex-wrap items-center gap-3">
            <!-- Filter Kategori / Peran Dropdown -->
            <div class="flex items-center gap-1.5 text-brand-muted">
              <span>Kategori:</span>
              <select 
                v-model="selectedRole" 
                class="px-2.5 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
              >
                <option value="all">Semua Pengguna ({{ userStats.total }})</option>
                <option value="student_active">Siswa Aktif ({{ userStats.students }})</option>
                <option value="student_graduated">Alumni / Lulus ({{ userStats.alumni }})</option>
                <option value="teacher">Guru Pengampu ({{ userStats.teachers }})</option>
                <option value="admin">Administrator ({{ userStats.admins }})</option>
              </select>
            </div>

            <!-- Filter Status -->
            <div class="flex items-center gap-1.5 text-brand-muted">
              <span>Status:</span>
              <select 
                v-model="selectedStatus" 
                class="px-2 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
              >
                <option value="all">Semua Status</option>
                <option value="active">Aktif</option>
                <option value="suspended">Ditangguhkan</option>
                <option value="inactive">Nonaktif</option>
              </select>
            </div>

            <!-- Pilihan Jumlah Baris -->
            <div class="flex items-center gap-1.5 text-brand-muted">
              <span>Baris:</span>
              <select 
                v-model="perPage" 
                class="px-2 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
              >
                <option :value="5">5</option>
                <option :value="10">10</option>
                <option :value="25">25</option>
                <option :value="50">50</option>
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
                @input="handleSearch"
                placeholder="Cari nama, NIP, NISN..." 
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

        <!-- Batch Action Selection Notice Bar -->
        <div 
          v-if="selectedUserIds.length > 0" 
          class="m-3 p-3 px-4 bg-brand-cream border border-brand-border rounded-lg flex flex-col sm:flex-row sm:items-center justify-between gap-3 text-xs text-brand-dark shadow-xs transition-all"
        >
          <div class="flex items-center gap-2.5">
            <span class="inline-flex items-center justify-center w-6 h-6 rounded-full bg-brand-primary text-white font-bold text-xs">
              {{ selectedUserIds.length }}
            </span>
            <div>
              <span class="font-bold text-brand-dark">{{ selectedUserIds.length }} akun terpilih</span>
              <span class="text-brand-muted/40 mx-2">•</span>
              <button 
                type="button" 
                @click="selectedUserIds = []" 
                class="text-brand-primary hover:text-brand-dark font-medium underline text-xs cursor-pointer"
              >
                Batalkan Pilihan
              </button>
            </div>
          </div>

          <!-- Tombol Aksi Massal -->
          <div class="flex items-center gap-2 flex-wrap">
            <button 
              type="button" 
              @click="handleExportCSV(true)" 
              :disabled="isExporting"
              class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-md border border-brand-border bg-white text-xs font-semibold text-brand-dark hover:bg-brand-cream cursor-pointer transition-colors shadow-xs"
              title="Unduh data akun yang dipilih ke berkas CSV"
            >
              <Download class="w-3.5 h-3.5 text-brand-muted" />
              <span>Ekspor Terpilih</span>
            </button>

            <button 
              type="button" 
              @click="openBatchStatusModal" 
              class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-md border border-brand-border bg-white text-xs font-semibold text-brand-dark hover:bg-brand-cream cursor-pointer transition-colors shadow-xs"
              title="Ubah status operasional akun yang dipilih sekaligus"
            >
              <CheckSquare class="w-3.5 h-3.5 text-brand-primary" />
              <span>Ubah Status</span>
            </button>

            <button 
              type="button" 
              @click="openBatchDeleteModal" 
              class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-md bg-red-600 text-white text-xs font-semibold hover:bg-red-700 cursor-pointer transition-colors shadow-xs"
              title="Nonaktifkan / Hapus akun terpilih"
            >
              <Trash2 class="w-3.5 h-3.5" />
              <span>Hapus Terpilih</span>
            </button>
          </div>
        </div>

        <!-- TAMPILAN 1: DATATABLE -->
        <div v-if="viewMode === 'table'" class="overflow-x-auto w-full">
          <table class="w-full text-left text-xs border-collapse min-w-[760px]">
            <thead class="bg-brand-cream/70 border-b border-brand-border text-brand-muted text-[11px] font-bold whitespace-nowrap">
              <tr>
                <th class="p-3 w-10 text-center">
                  <input 
                    type="checkbox" 
                    :checked="isAllSelected" 
                    .indeterminate="isIndeterminate"
                    @change="toggleSelectAll" 
                    title="Pilih semua pengguna pada halaman ini"
                    aria-label="Pilih semua pengguna pada halaman ini"
                    class="rounded border-brand-border text-brand-primary focus:ring-brand-primary accent-brand-primary cursor-pointer"
                  >
                </th>
                <th @click="handleSort('full_name')" class="p-3 cursor-pointer select-none hover:text-brand-dark transition-colors">
                  <div class="flex items-center gap-1 whitespace-nowrap">
                    <span>Pengguna</span>
                    <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                  </div>
                </th>
                <th @click="handleSort('role')" class="p-3 cursor-pointer select-none hover:text-brand-dark transition-colors">
                  <div class="flex items-center gap-1 whitespace-nowrap">
                    <span>Peran</span>
                    <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                  </div>
                </th>
                <th @click="handleSort('identifier_number')" class="p-3 cursor-pointer select-none hover:text-brand-dark transition-colors">
                  <div class="flex items-center gap-1 whitespace-nowrap">
                    <span>Nomor Induk (NIP / NISN)</span>
                    <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                  </div>
                </th>
                <th @click="handleSort('unit')" class="p-3 cursor-pointer select-none hover:text-brand-dark transition-colors">
                  <div class="flex items-center gap-1 whitespace-nowrap">
                    <span>Unit / Spesialisasi</span>
                    <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                  </div>
                </th>
                <th @click="handleSort('status')" class="p-3 cursor-pointer select-none hover:text-brand-dark transition-colors">
                  <div class="flex items-center gap-1 whitespace-nowrap">
                    <span>Status</span>
                    <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                  </div>
                </th>
                <th class="p-3 text-right whitespace-nowrap">Aksi</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-brand-border">
              <tr v-if="isLoading">
                <td colspan="7" class="p-10 text-center text-brand-muted">
                  <div class="loader-pine mx-auto"></div>
                  <p class="mt-3 text-xs font-medium">Memuat data pengguna dari database...</p>
                </td>
              </tr>
              <tr v-else-if="sortedUsers.length === 0">
                <td colspan="7" class="p-10 text-center text-brand-muted">
                  Tidak ada data pengguna yang sesuai dengan kriteria filter atau pencarian.
                </td>
              </tr>
              <tr 
                v-for="u in sortedUsers" 
                :key="u.id"
                :class="['hover:bg-brand-cream/30 transition-colors whitespace-nowrap', selectedUserIds.includes(u.id) ? 'bg-brand-cream/50' : '']"
              >
                <td class="p-3 text-center">
                  <input 
                    type="checkbox" 
                    :value="u.id" 
                    v-model="selectedUserIds"
                    :aria-label="'Pilih akun ' + u.full_name"
                    class="rounded border-brand-border text-brand-primary focus:ring-brand-primary accent-brand-primary cursor-pointer"
                  >
                </td>
                <td class="p-3">
                  <div class="font-bold text-brand-dark">{{ u.full_name }}</div>
                  <div class="text-[11px] text-brand-muted flex items-center gap-1.5">
                    <span class="font-medium text-brand-primary">@{{ u.username }}</span>
                    <span class="text-brand-muted/40">•</span>
                    <span v-if="u.email" class="text-brand-muted">{{ u.email }}</span>
                    <span v-else class="text-brand-muted/60 italic">Tanpa email</span>
                  </div>
                </td>
                <td class="p-3">
                  <span :class="['px-2 py-0.5 rounded text-[10px] font-semibold', getRoleBadge(u.roles, u.enrollment_status).class]">
                    {{ getRoleBadge(u.roles, u.enrollment_status).label }}
                  </span>
                </td>
                <td class="p-3 font-mono font-medium text-brand-dark">
                  {{ u.identifier_number || '-' }}
                </td>
                <td class="p-3 text-brand-muted">
                  <span v-if="u.enrollment_status === 'graduated'" class="font-medium text-purple-700">Alumni / Lulus</span>
                  <span v-else-if="u.specialization" class="font-medium text-brand-dark">{{ u.specialization }}</span>
                  <span v-else-if="u.current_grade_level" class="font-medium text-brand-dark">Kelas {{ u.current_grade_level }}</span>
                  <span v-else-if="u.roles?.includes('super_admin')" class="font-medium text-brand-dark">Biro TI & Data</span>
                  <span v-else class="text-brand-muted">-</span>
                </td>
                <td class="p-3">
                  <span 
                    :class="[
                      'px-2 py-0.5 rounded text-[10px] font-semibold capitalize',
                      u.status === 'active' 
                        ? 'bg-emerald-50 text-emerald-800 border border-emerald-200' 
                        : (u.status === 'suspended' ? 'bg-amber-50 text-amber-800 border border-amber-200' : 'bg-red-50 text-red-800 border border-red-200')
                    ]"
                  >
                    {{ u.status === 'active' ? 'Aktif' : (u.status === 'suspended' ? 'Ditangguhkan' : 'Nonaktif') }}
                  </span>
                </td>
                <td class="p-3 text-right">
                  <div class="inline-flex items-center gap-1.5">
                    <span 
                      v-if="u.id === authStore.user?.id" 
                      class="text-[10px] font-bold px-2 py-0.5 rounded bg-brand-sand text-brand-dark select-none"
                      title="Akun Anda yang sedang masuk saat ini"
                    >
                      Akun Anda
                    </span>
                    <button 
                      @click="viewUserDetail(u)"
                      title="Lihat Rincian Akun"
                      class="p-1.5 rounded text-brand-muted hover:text-brand-dark hover:bg-brand-cream transition-colors cursor-pointer"
                    >
                      <Eye class="w-3.5 h-3.5" />
                    </button>
                    <button 
                      @click="openEditModal(u)"
                      title="Edit Data & Ubah Status Akun"
                      class="p-1.5 rounded text-brand-primary hover:text-brand-dark hover:bg-brand-cream transition-colors cursor-pointer"
                    >
                      <Edit3 class="w-3.5 h-3.5" />
                    </button>
                    <button 
                      v-if="u.id !== authStore.user?.id"
                      @click="confirmDelete(u)"
                      title="Hapus Akun Pengguna"
                      class="p-1.5 rounded text-red-600 hover:text-red-800 hover:bg-red-50 transition-colors cursor-pointer"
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
            v-for="u in sortedUsers"
            :key="u.id"
            class="bg-white rounded-lg border border-brand-border p-4 flex flex-col justify-between hover:shadow-md transition-shadow relative"
            :class="selectedUserIds.includes(u.id) ? 'ring-2 ring-brand-primary/50 bg-brand-cream/20' : ''"
          >
            <div>
              <!-- Baris Atas: Checkbox, Status & Peran -->
              <div class="flex items-start justify-between gap-2 mb-3">
                <div class="flex items-center gap-2">
                  <input 
                    type="checkbox" 
                    :value="u.id" 
                    v-model="selectedUserIds"
                    :aria-label="'Pilih akun ' + u.full_name"
                    class="rounded border-brand-border text-brand-primary focus:ring-brand-primary accent-brand-primary cursor-pointer"
                  >
                  <span :class="['px-2 py-0.5 rounded text-[10px] font-semibold', getRoleBadge(u.roles, u.enrollment_status).class]">
                    {{ getRoleBadge(u.roles, u.enrollment_status).label }}
                  </span>
                </div>
                <span 
                  :class="[
                    'px-2 py-0.5 rounded text-[10px] font-semibold capitalize',
                    u.status === 'active' 
                      ? 'bg-emerald-50 text-emerald-800 border border-emerald-200' 
                      : (u.status === 'suspended' ? 'bg-amber-50 text-amber-800 border border-amber-200' : 'bg-red-50 text-red-800 border border-red-200')
                  ]"
                >
                  {{ u.status === 'active' ? 'Aktif' : (u.status === 'suspended' ? 'Ditangguhkan' : 'Nonaktif') }}
                </span>
              </div>

              <!-- Profil Singkat Pengguna: Inisial & Nama -->
              <div class="flex items-center gap-3">
                <div class="w-10 h-10 rounded-full bg-brand-primary/10 text-brand-primary font-bold text-sm flex items-center justify-center shrink-0 border border-brand-primary/20">
                  {{ u.full_name ? u.full_name.charAt(0).toUpperCase() : 'U' }}
                </div>
                <div class="min-w-0 flex-1">
                  <h4 class="font-bold text-sm text-brand-dark line-clamp-1" :title="u.full_name">{{ u.full_name }}</h4>
                  <p class="text-[11px] text-brand-muted flex items-center gap-1.5 truncate">
                    <span class="font-medium text-brand-primary">@{{ u.username }}</span>
                    <span class="text-brand-muted/40">•</span>
                    <span class="truncate">{{ u.email || 'Tanpa email' }}</span>
                  </p>
                </div>
              </div>

              <!-- Detail Informasi Grid -->
              <div class="mt-3.5 pt-3 border-t border-brand-border/60 space-y-1.5 text-xs">
                <div class="flex items-center justify-between text-brand-muted">
                  <span>Nomor Induk:</span>
                  <span class="font-mono font-medium text-brand-dark">{{ u.identifier_number || '-' }}</span>
                </div>
                <div class="flex items-center justify-between text-brand-muted">
                  <span>Unit / Status:</span>
                  <span class="font-medium" :class="u.enrollment_status === 'graduated' ? 'text-purple-700 font-semibold' : 'text-brand-dark'">
                    {{ u.enrollment_status === 'graduated' ? 'Alumni / Lulus' : (u.specialization || (u.current_grade_level ? `Kelas ${u.current_grade_level}` : (u.roles?.includes('super_admin') ? 'Biro TI & Data' : '-'))) }}
                  </span>
                </div>
                <div class="flex items-center justify-between text-brand-muted">
                  <span>Terdaftar:</span>
                  <span class="text-brand-dark">{{ u.created_at ? new Date(u.created_at).toLocaleDateString('id-ID') : '-' }}</span>
                </div>
              </div>
            </div>

            <!-- Footer Aksi Kartu -->
            <div class="mt-4 pt-3 border-t border-brand-border flex items-center justify-between">
              <button
                @click="viewUserDetail(u)"
                class="inline-flex items-center gap-1 text-xs font-semibold text-brand-primary hover:text-brand-primaryDark cursor-pointer"
              >
                <Eye class="w-3.5 h-3.5" />
                <span>Lihat Rincian</span>
              </button>
              <div class="flex items-center gap-1">
                <span 
                  v-if="u.id === authStore.user?.id" 
                  class="text-[10px] font-bold px-2 py-0.5 rounded bg-brand-sand text-brand-dark select-none"
                >
                  Akun Anda
                </span>
                <button
                  @click="openEditModal(u)"
                  class="p-1.5 rounded hover:bg-brand-cream text-brand-muted hover:text-brand-dark transition-colors cursor-pointer"
                  title="Edit Data & Status"
                >
                  <Edit3 class="w-3.5 h-3.5" />
                </button>
                <button
                  v-if="u.id !== authStore.user?.id"
                  @click="confirmDelete(u)"
                  class="p-1.5 rounded hover:bg-red-50 text-red-600 transition-colors cursor-pointer"
                  title="Hapus Akun"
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
            Menampilkan {{ totalItems === 0 ? 0 : (currentPage - 1) * perPage + 1 }}
            sampai {{ Math.min(currentPage * perPage, totalItems) }}
            dari {{ totalItems }} pengguna
          </p>
          <div class="flex items-center gap-1">
            <button
              @click="changePage(currentPage - 1)"
              :disabled="currentPage === 1 || isLoading"
              class="px-2.5 py-1 rounded border border-brand-border bg-white text-brand-muted hover:text-brand-dark disabled:opacity-40 cursor-pointer"
            >
              Sebelumnya
            </button>
            <template v-for="(p, idx) in paginationPages" :key="idx">
              <button
                v-if="p !== '...'"
                @click="changePage(p)"
                class="px-2.5 py-1 rounded cursor-pointer transition-colors"
                :class="p === currentPage ? 'bg-brand-primary text-white font-bold' : 'border border-brand-border bg-white text-brand-dark hover:bg-brand-cream'"
              >
                {{ p }}
              </button>
              <span v-else class="px-1 text-brand-muted">...</span>
            </template>
            <button
              @click="changePage(currentPage + 1)"
              :disabled="currentPage >= totalPages || isLoading"
              class="px-2.5 py-1 rounded border border-brand-border bg-white text-brand-dark hover:bg-brand-cream disabled:opacity-40 cursor-pointer"
            >
              Selanjutnya
            </button>
          </div>
        </div>

      </div>

    </div>

    <!-- Modal Tambah Pengguna Baru -->
    <BaseModal
      :isOpen="isCreateModalOpen"
      title="Pendaftaran Akun Baru"
      subtitle="Daftarkan Guru, Siswa, atau Administrator"
      maxWidth="max-w-lg"
      @close="isCreateModalOpen = false"
    >
      <div v-if="modalError" class="mb-3.5 p-2.5 rounded-md bg-red-50 border border-red-200 text-red-800 text-xs flex items-center gap-2">
        <AlertCircle class="w-4 h-4 shrink-0 text-red-600" />
        <span>{{ modalError }}</span>
      </div>

      <form @submit.prevent="handleCreateUser" class="space-y-3.5">
        <!-- Role Selector -->
        <div>
          <label class="block text-[11px] font-bold text-brand-muted uppercase mb-1">Peran Akun</label>
          <div class="grid grid-cols-3 gap-2">
            <button 
              type="button" 
              @click="newUserData.role = 'student'" 
              :class="[
                'py-1.5 text-xs font-semibold rounded-md border cursor-pointer transition-colors',
                newUserData.role === 'student' ? 'bg-brand-primary text-white border-brand-primary shadow-xs' : 'bg-white border-brand-border text-brand-dark hover:bg-brand-cream'
              ]"
            >
              Siswa
            </button>
            <button 
              type="button" 
              @click="newUserData.role = 'teacher'" 
              :class="[
                'py-1.5 text-xs font-semibold rounded-md border cursor-pointer transition-colors',
                newUserData.role === 'teacher' ? 'bg-brand-primary text-white border-brand-primary shadow-xs' : 'bg-white border-brand-border text-brand-dark hover:bg-brand-cream'
              ]"
            >
              Guru
            </button>
            <button 
              type="button" 
              @click="newUserData.role = 'admin'" 
              :class="[
                'py-1.5 text-xs font-semibold rounded-md border cursor-pointer transition-colors',
                newUserData.role === 'admin' ? 'bg-brand-primary text-white border-brand-primary shadow-xs' : 'bg-white border-brand-border text-brand-dark hover:bg-brand-cream'
              ]"
            >
              Admin
            </button>
          </div>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <div>
            <label class="block text-[11px] font-bold text-brand-muted uppercase mb-1">Nama Lengkap *</label>
            <input 
              type="text" 
              v-model="newUserData.full_name" 
              required 
              placeholder="Contoh: Muhammad Farhan" 
              class="w-full px-3 py-1.5 rounded-md border border-brand-border text-xs focus:ring-1 focus:ring-brand-primary focus:outline-none"
            >
          </div>
          <div>
            <label class="block text-[11px] font-bold text-brand-muted uppercase mb-1">Username *</label>
            <input 
              type="text" 
              v-model="newUserData.username" 
              required 
              placeholder="farhan.smp" 
              class="w-full px-3 py-1.5 rounded-md border border-brand-border text-xs focus:ring-1 focus:ring-brand-primary focus:outline-none"
            >
          </div>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <div>
            <label class="block text-[11px] font-bold text-brand-muted uppercase mb-1">
              Email <span class="font-normal text-brand-muted">(Opsional)</span>
            </label>
            <input 
              type="email" 
              v-model="newUserData.email" 
              placeholder="Dapat dikosongkan" 
              class="w-full px-3 py-1.5 rounded-md border border-brand-border text-xs focus:ring-1 focus:ring-brand-primary focus:outline-none"
            >
            <p class="text-[10px] text-brand-muted mt-0.5">Siswa dapat masuk menggunakan NISN / Username.</p>
          </div>
          <div>
            <label class="block text-[11px] font-bold text-brand-muted uppercase mb-1">Kata Sandi Awal *</label>
            <input 
              type="password" 
              v-model="newUserData.password" 
              required 
              class="w-full px-3 py-1.5 rounded-md border border-brand-border text-xs focus:ring-1 focus:ring-brand-primary focus:outline-none"
            >
          </div>
        </div>

        <!-- Fields Spesifik Guru -->
        <div v-if="newUserData.role === 'teacher'" class="p-3 bg-brand-cream/60 rounded-md border border-brand-border space-y-2.5">
          <span class="text-[10px] font-bold uppercase text-brand-dark">Profil Tenaga Pendidik</span>
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <div>
              <label class="block text-[11px] text-brand-muted mb-0.5">NIP Guru</label>
              <input 
                type="text" 
                v-model="newUserData.employee_number" 
                placeholder="198501012010011002" 
                class="w-full px-2.5 py-1.5 rounded-md border border-brand-border bg-white text-xs"
              >
            </div>
            <div>
              <label class="block text-[11px] text-brand-muted mb-0.5">Spesialisasi Mapel</label>
              <input 
                type="text" 
                v-model="newUserData.specialization" 
                placeholder="Matematika / IPA" 
                class="w-full px-2.5 py-1.5 rounded-md border border-brand-border bg-white text-xs"
              >
            </div>
          </div>
        </div>

        <!-- Fields Spesifik Siswa -->
        <div v-if="newUserData.role === 'student'" class="p-3 bg-brand-cream/60 rounded-md border border-brand-border space-y-2.5">
          <span class="text-[10px] font-bold uppercase text-brand-dark">Profil Siswa</span>
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
            <div>
              <label class="block text-[11px] text-brand-muted mb-0.5">NISN</label>
              <input 
                type="text" 
                v-model="newUserData.student_number" 
                placeholder="0098765432" 
                class="w-full px-2.5 py-1.5 rounded-md border border-brand-border bg-white text-xs"
              >
            </div>
            <div>
              <label class="block text-[11px] text-brand-muted mb-0.5">
                Tanggal Lahir <span class="font-normal text-brand-muted">(Opsional)</span>
              </label>
              <input 
                type="date" 
                v-model="newUserData.birth_date" 
                class="w-full px-2.5 py-1.5 rounded-md border border-brand-border bg-white text-xs"
              >
            </div>
            <div>
              <label class="block text-[11px] text-brand-muted mb-0.5">Tingkat Kelas</label>
              <select 
                v-model="newUserData.current_grade_level" 
                class="w-full px-2.5 py-1.5 rounded-md border border-brand-border bg-white text-xs"
              >
                <option :value="7">Kelas VII (7)</option>
                <option :value="8">Kelas VIII (8)</option>
                <option :value="9">Kelas IX (9)</option>
              </select>
            </div>
            <div>
              <label class="block text-[11px] text-brand-muted mb-0.5">Jenis Kelamin</label>
              <select 
                v-model="newUserData.gender" 
                class="w-full px-2.5 py-1.5 rounded-md border border-brand-border bg-white text-xs"
              >
                <option value="L">Laki-laki</option>
                <option value="P">Perempuan</option>
              </select>
            </div>
          </div>
        </div>

        <div class="flex items-center justify-end gap-2 pt-3 border-t border-brand-border">
          <button 
            type="button" 
            @click="isCreateModalOpen = false" 
            class="px-3.5 py-1.5 rounded-md border border-brand-border text-xs font-semibold text-brand-dark hover:bg-brand-cream cursor-pointer"
          >
            Batal
          </button>
          <button 
            type="submit" 
            :disabled="isSubmitting"
            class="px-4 py-1.5 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-dark disabled:opacity-50 cursor-pointer flex items-center gap-2 shadow-xs"
          >
            <span>{{ isSubmitting ? 'Menyimpan...' : 'Simpan Pengguna' }}</span>
            <div v-if="isSubmitting" class="loader !w-3.5 !h-3.5"></div>
          </button>
        </div>
      </form>
    </BaseModal>

    <!-- Modal Edit Pengguna & Ubah Status -->
    <BaseModal
      :isOpen="isEditModalOpen"
      title="Edit Data & Status Pengguna"
      subtitle="Perbarui profil, nomor induk, status aktif, atau reset kata sandi"
      maxWidth="max-w-lg"
      @close="isEditModalOpen = false"
    >
      <div v-if="modalError" class="mb-3.5 p-2.5 rounded-md bg-red-50 border border-red-200 text-red-800 text-xs flex items-center gap-2">
        <AlertCircle class="w-4 h-4 shrink-0 text-red-600" />
        <span>{{ modalError }}</span>
      </div>

      <form @submit.prevent="handleUpdateUser" class="space-y-3.5">
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <div>
            <label class="block text-[11px] font-bold text-brand-muted uppercase mb-1">Nama Lengkap *</label>
            <input 
              type="text" 
              v-model="editUserData.full_name" 
              required 
              class="w-full px-3 py-1.5 rounded-md border border-brand-border text-xs focus:ring-1 focus:ring-brand-primary focus:outline-none"
            >
          </div>
          <div>
            <label class="block text-[11px] font-bold text-brand-muted uppercase mb-1">Username</label>
            <input 
              type="text" 
              v-model="editUserData.username" 
              disabled 
              class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-brand-cream/60 text-brand-muted text-xs cursor-not-allowed"
            >
          </div>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <div>
            <label class="block text-[11px] font-bold text-brand-muted uppercase mb-1">
              Email <span class="font-normal text-brand-muted">(Opsional)</span>
            </label>
            <input 
              type="email" 
              v-model="editUserData.email" 
              placeholder="Kosongkan jika tidak ada" 
              class="w-full px-3 py-1.5 rounded-md border border-brand-border text-xs focus:ring-1 focus:ring-brand-primary focus:outline-none"
            >
          </div>
          <div>
            <label class="block text-[11px] font-bold text-brand-muted uppercase mb-1">Status Operasional Akun</label>
            <select 
              v-model="editUserData.status" 
              class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white text-xs font-semibold"
            >
              <option value="active">Aktif (Dapat Masuk)</option>
              <option value="inactive">Nonaktif (Akses Ditutup Sementara)</option>
              <option value="suspended">Ditangguhkan / Skorsing</option>
            </select>
          </div>
        </div>

        <!-- Edit Spesifik Guru -->
        <div v-if="editUserData.role === 'teacher'" class="p-3 bg-brand-cream/60 rounded-md border border-brand-border space-y-2.5">
          <span class="text-[10px] font-bold uppercase text-brand-dark">Profil Tenaga Pendidik</span>
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <div>
              <label class="block text-[11px] text-brand-muted mb-0.5">NIP Guru</label>
              <input 
                type="text" 
                v-model="editUserData.employee_number" 
                class="w-full px-2.5 py-1.5 rounded-md border border-brand-border bg-white text-xs"
              >
            </div>
            <div>
              <label class="block text-[11px] text-brand-muted mb-0.5">Spesialisasi Mapel</label>
              <input 
                type="text" 
                v-model="editUserData.specialization" 
                class="w-full px-2.5 py-1.5 rounded-md border border-brand-border bg-white text-xs"
              >
            </div>
          </div>
        </div>

        <!-- Edit Spesifik Siswa -->
        <div v-if="editUserData.role === 'student'" class="p-3 bg-brand-cream/60 rounded-md border border-brand-border space-y-2.5">
          <span class="text-[10px] font-bold uppercase text-brand-dark">Profil Siswa</span>
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
            <div>
              <label class="block text-[11px] text-brand-muted mb-0.5">NISN</label>
              <input 
                type="text" 
                v-model="editUserData.student_number" 
                class="w-full px-2.5 py-1.5 rounded-md border border-brand-border bg-white text-xs"
              >
            </div>
            <div>
              <label class="block text-[11px] text-brand-muted mb-0.5">
                Tanggal Lahir <span class="font-normal text-brand-muted">(Opsional)</span>
              </label>
              <input 
                type="date" 
                v-model="editUserData.birth_date" 
                class="w-full px-2.5 py-1.5 rounded-md border border-brand-border bg-white text-xs"
              >
            </div>
            <div>
              <label class="block text-[11px] text-brand-muted mb-0.5">Tingkat Kelas</label>
              <select 
                v-model="editUserData.current_grade_level" 
                class="w-full px-2.5 py-1.5 rounded-md border border-brand-border bg-white text-xs"
              >
                <option :value="7">Kelas VII (7)</option>
                <option :value="8">Kelas VIII (8)</option>
                <option :value="9">Kelas IX (9)</option>
              </select>
            </div>
            <div>
              <label class="block text-[11px] text-brand-muted mb-0.5">Status Siswa</label>
              <select 
                v-model="editUserData.enrollment_status" 
                class="w-full px-2.5 py-1.5 rounded-md border border-brand-border bg-white text-xs"
              >
                <option value="active">Aktif</option>
                <option value="graduated">Lulus</option>
                <option value="transferred">Pindah Sekolah</option>
                <option value="dropped_out">Keluar (DO)</option>
              </select>
            </div>
          </div>
        </div>

        <div>
          <label class="block text-[11px] font-bold text-brand-muted uppercase mb-1">
            Reset Kata Sandi Baru <span class="font-normal text-brand-muted">(Kosongkan jika tidak diganti)</span>
          </label>
          <input 
            type="password" 
            v-model="editUserData.password" 
            placeholder="Masukkan kata sandi baru (minimal 6 karakter)" 
            class="w-full px-3 py-1.5 rounded-md border border-brand-border text-xs focus:ring-1 focus:ring-brand-primary focus:outline-none"
          >
        </div>

        <div class="flex items-center justify-end gap-2 pt-3 border-t border-brand-border">
          <button 
            type="button" 
            @click="isEditModalOpen = false" 
            class="px-3.5 py-1.5 rounded-md border border-brand-border text-xs font-semibold text-brand-dark hover:bg-brand-cream cursor-pointer"
          >
            Batal
          </button>
          <button 
            type="submit" 
            :disabled="isSubmitting"
            class="px-4 py-1.5 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-dark disabled:opacity-50 cursor-pointer flex items-center gap-2 shadow-xs"
          >
            <span>{{ isSubmitting ? 'Menyimpan...' : 'Simpan Perubahan' }}</span>
            <div v-if="isSubmitting" class="loader !w-3.5 !h-3.5"></div>
          </button>
        </div>
      </form>
    </BaseModal>

    <!-- Modal Detail Pengguna -->
    <BaseModal
      :isOpen="isDetailModalOpen && !!selectedUser"
      title="Rincian Pengguna"
      maxWidth="max-w-md"
      @close="isDetailModalOpen = false"
    >
      <div v-if="selectedUser" class="space-y-2 text-xs">
        <div class="flex justify-between py-1 border-b border-brand-border">
          <span class="text-brand-muted">Nama Lengkap</span>
          <span class="font-bold text-brand-dark">{{ selectedUser.full_name }}</span>
        </div>
        <div class="flex justify-between py-1 border-b border-brand-border">
          <span class="text-brand-muted">Username</span>
          <span class="font-medium text-brand-dark">@{{ selectedUser.username }}</span>
        </div>
        <div class="flex justify-between py-1 border-b border-brand-border">
          <span class="text-brand-muted">Email</span>
          <span v-if="selectedUser.email" class="font-medium text-brand-dark">{{ selectedUser.email }}</span>
          <span v-else class="text-brand-muted italic">Tidak ada email terdaftar</span>
        </div>
        <div class="flex justify-between py-1 border-b border-brand-border">
          <span class="text-brand-muted">Peran</span>
          <span class="font-semibold text-brand-primary capitalize">{{ selectedUser.roles?.join(', ') }}</span>
        </div>
        <div class="flex justify-between py-1 border-b border-brand-border">
          <span class="text-brand-muted">Status Akun</span>
          <span class="font-semibold capitalize text-brand-dark">{{ selectedUser.status }}</span>
        </div>

        <!-- Info Guru -->
        <div v-if="selectedUser.teacher_profile" class="mt-3 p-3 bg-brand-cream/60 rounded-md border border-brand-border space-y-1">
          <div class="font-bold text-brand-dark mb-1">Data Tenaga Pendidik</div>
          <div>NIP: <span class="font-semibold">{{ selectedUser.teacher_profile.employee_number || '-' }}</span></div>
          <div>Bidang: <span class="font-semibold">{{ selectedUser.teacher_profile.specialization || '-' }}</span></div>
        </div>

        <!-- Info Siswa -->
        <div v-if="selectedUser.student_profile" class="mt-3 p-3 bg-brand-cream/60 rounded-md border border-brand-border space-y-1">
          <div class="font-bold text-brand-dark mb-1">Data Siswa</div>
          <div>NISN: <span class="font-semibold">{{ selectedUser.student_profile.student_number || '-' }}</span></div>
          <div>Tingkat Kelas: <span class="font-semibold">Kelas {{ selectedUser.student_profile.current_grade_level }}</span></div>
          <div>Tanggal Lahir: <span class="font-semibold">{{ selectedUser.student_profile.birth_date ? selectedUser.student_profile.birth_date.substring(0, 10) : '-' }}</span></div>
          <div>Status Akademik: <span class="font-semibold">{{ getEnrollmentStatusLabel(selectedUser.student_profile.enrollment_status) }}</span></div>
        </div>
      </div>

      <template #footer>
        <button 
          type="button" 
          @click="isDetailModalOpen = false" 
          class="px-3.5 py-1.5 rounded-md border border-brand-border text-xs font-semibold text-brand-dark hover:bg-brand-cream cursor-pointer"
        >
          Tutup
        </button>
      </template>
    </BaseModal>

    <!-- Modal Ubah Status Massal -->
    <BaseModal
      :isOpen="isBatchStatusModalOpen"
      title="Pembaruan Status Massal"
      :subtitle="`Ubah status operasional ${selectedUserIds.length} akun terpilih`"
      maxWidth="max-w-sm"
      @close="isBatchStatusModalOpen = false"
    >
      <div class="space-y-2 text-xs">
        <label class="block text-[11px] font-bold text-brand-muted uppercase">Pilih Status Baru</label>
        
        <label class="flex items-center gap-3 p-2.5 rounded-lg border border-brand-border hover:bg-brand-cream/60 cursor-pointer transition-colors">
          <input type="radio" value="active" v-model="batchTargetStatus" class="text-brand-primary accent-brand-primary" />
          <div>
            <p class="font-bold text-brand-dark">Aktif</p>
            <p class="text-[10px] text-brand-muted">Pengguna dapat masuk dan menggunakan seluruh fitur LMS.</p>
          </div>
        </label>

        <label class="flex items-center gap-3 p-2.5 rounded-lg border border-brand-border hover:bg-brand-cream/60 cursor-pointer transition-colors">
          <input type="radio" value="inactive" v-model="batchTargetStatus" class="text-brand-primary accent-brand-primary" />
          <div>
            <p class="font-bold text-brand-dark">Nonaktif</p>
            <p class="text-[10px] text-brand-muted">Akses ditutup sementara. Data akademik tetap aman.</p>
          </div>
        </label>

        <label class="flex items-center gap-3 p-2.5 rounded-lg border border-brand-border hover:bg-brand-cream/60 cursor-pointer transition-colors">
          <input type="radio" value="suspended" v-model="batchTargetStatus" class="text-brand-primary accent-brand-primary" />
          <div>
            <p class="font-bold text-brand-dark">Ditangguhkan</p>
            <p class="text-[10px] text-brand-muted">Akun dalam evaluasi disiplin dan dibekukan dari sistem.</p>
          </div>
        </label>
      </div>

      <!-- Proteksi Akun Sendiri jika terpilih dan status != active -->
      <div 
        v-if="batchTargetStatus !== 'active' && selectedUserIds.includes(authStore.user?.id)" 
        class="mt-3 p-2 rounded-md bg-amber-50 border border-amber-200 text-[10px] text-amber-800 flex items-start gap-1.5"
      >
        <AlertCircle class="w-3.5 h-3.5 shrink-0 text-amber-600 mt-0.5" />
        <span>Akun Anda sendiri (@{{ authStore.user?.username }}) akan dikecualikan dari penonaktifan demi keamanan sesi.</span>
      </div>

      <template #footer>
        <button 
          type="button" 
          @click="isBatchStatusModalOpen = false" 
          class="px-3.5 py-1.5 rounded-md border border-brand-border text-xs font-semibold text-brand-dark hover:bg-brand-cream cursor-pointer"
        >
          Batal
        </button>
        <button 
          type="button" 
          @click="handleBatchStatusUpdate" 
          :disabled="isBatchProcessing" 
          class="px-4 py-1.5 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-dark disabled:opacity-50 cursor-pointer flex items-center gap-2 shadow-xs"
        >
          <div v-if="isBatchProcessing" class="loader !w-3.5 !h-3.5"></div>
          <span>{{ isBatchProcessing ? 'Menyimpan...' : 'Perbarui Status' }}</span>
        </button>
      </template>
    </BaseModal>

    <!-- Modal Impor Massal CSV -->
    <BaseModal
      :isOpen="isImportModalOpen"
      title="Impor Massal Pengguna via CSV"
      subtitle="Pendaftaran akun Siswa atau Guru sekaligus melalui berkas spreadsheet"
      maxWidth="max-w-2xl"
      @close="isImportModalOpen = false"
    >
      <div class="space-y-4">
        <!-- Step Indicators -->
        <div class="grid grid-cols-3 gap-2">
          <div 
            :class="[
              'p-2 rounded-lg border text-center transition-colors',
              importStep === 1 ? 'bg-brand-primary text-white border-brand-primary font-bold shadow-xs' : (importStep > 1 ? 'bg-emerald-50 text-emerald-800 border-emerald-200 font-semibold' : 'bg-brand-cream/40 border-brand-border text-brand-muted font-medium')
            ]"
          >
            <div class="text-[10px] uppercase tracking-wider">Tahap 1</div>
            <div class="text-xs">Unggah Berkas</div>
          </div>

          <div 
            :class="[
              'p-2 rounded-lg border text-center transition-colors',
              importStep === 2 ? 'bg-brand-primary text-white border-brand-primary font-bold shadow-xs' : (importStep > 2 ? 'bg-emerald-50 text-emerald-800 border-emerald-200 font-semibold' : 'bg-brand-cream/40 border-brand-border text-brand-muted font-medium')
            ]"
          >
            <div class="text-[10px] uppercase tracking-wider">Tahap 2</div>
            <div class="text-xs">Pratinjau & Validasi</div>
          </div>

          <div 
            :class="[
              'p-2 rounded-lg border text-center transition-colors',
              importStep === 3 ? 'bg-emerald-600 text-white border-emerald-600 font-bold shadow-xs' : 'bg-brand-cream/40 border-brand-border text-brand-muted font-medium'
            ]"
          >
            <div class="text-[10px] uppercase tracking-wider">Tahap 3</div>
            <div class="text-xs">Hasil Impor</div>
          </div>
        </div>

        <!-- Step 1 Content: Unggah & Pilih Peran -->
        <div v-if="importStep === 1" class="space-y-4">
            <!-- Pilihan Peran -->
            <div>
              <label class="block text-[11px] font-bold text-brand-muted uppercase mb-1.5">Kategori Pengguna yang Diimpor</label>
              <div class="grid grid-cols-2 gap-3">
                <button 
                  type="button" 
                  @click="importRole = 'student'" 
                  :class="[
                    'p-3 rounded-lg border text-left cursor-pointer transition-colors flex items-start gap-2.5',
                    importRole === 'student' ? 'border-brand-primary bg-brand-cream/80 ring-1 ring-brand-primary' : 'border-brand-border bg-white hover:bg-brand-cream/40'
                  ]"
                >
                  <GraduationCap class="w-5 h-5 text-brand-primary shrink-0 mt-0.5" />
                  <div>
                    <div class="text-xs font-bold text-brand-dark">Siswa</div>
                    <div class="text-[11px] text-brand-muted leading-tight mt-0.5">Memuat data NISN, nama lengkap, tingkat kelas (7-9), dan jenis kelamin.</div>
                  </div>
                </button>

                <button 
                  type="button" 
                  @click="importRole = 'teacher'" 
                  :class="[
                    'p-3 rounded-lg border text-left cursor-pointer transition-colors flex items-start gap-2.5',
                    importRole === 'teacher' ? 'border-brand-primary bg-brand-cream/80 ring-1 ring-brand-primary' : 'border-brand-border bg-white hover:bg-brand-cream/40'
                  ]"
                >
                  <Users class="w-5 h-5 text-brand-primary shrink-0 mt-0.5" />
                  <div>
                    <div class="text-xs font-bold text-brand-dark">Guru</div>
                    <div class="text-[11px] text-brand-muted leading-tight mt-0.5">Memuat data NIP, spesialisasi mata pelajaran, nama, dan username.</div>
                  </div>
                </button>
              </div>
            </div>

            <!-- Banner Unduh Template Resmi -->
            <div class="p-3 bg-brand-cream/70 border border-brand-border rounded-lg flex flex-col sm:flex-row sm:items-center justify-between gap-2.5">
              <div>
                <p class="text-xs font-bold text-brand-dark">Belum Memiliki Format Berkas?</p>
                <p class="text-[11px] text-brand-muted mt-0.5">Gunakan berkas template resmi agar nama kolom dan tipe data sesuai dengan standar institusi.</p>
              </div>
              <button 
                type="button" 
                @click="handleDownloadTemplate(importRole)" 
                class="inline-flex items-center justify-center gap-1.5 px-3 py-1.5 rounded-md border border-brand-border bg-white text-xs font-semibold text-brand-dark hover:bg-brand-cream transition-colors cursor-pointer shadow-xs shrink-0"
              >
                <Download class="w-3.5 h-3.5 text-brand-muted" />
                <span>Unduh Template {{ importRole === 'teacher' ? 'Guru' : 'Siswa' }}</span>
              </button>
            </div>

            <!-- Area Unggah Berkas Dropzone -->
            <div>
              <label class="block text-[11px] font-bold text-brand-muted uppercase mb-1.5">Pilih Berkas CSV</label>
              
              <div 
                @click="$refs.csvFileInput.click()" 
                class="border-2 border-dashed border-brand-border hover:border-brand-primary rounded-xl p-6 text-center cursor-pointer transition-colors bg-white hover:bg-brand-cream/30"
              >
                <input 
                  type="file" 
                  ref="csvFileInput" 
                  accept=".csv" 
                  @change="handleFileSelect" 
                  class="hidden" 
                />

                <div v-if="!importFile" class="space-y-2">
                  <div class="w-10 h-10 rounded-full bg-brand-cream border border-brand-border mx-auto flex items-center justify-center text-brand-primary">
                    <FileSpreadsheet class="w-5 h-5" />
                  </div>
                  <div>
                    <span class="text-xs font-bold text-brand-dark hover:underline">Klik untuk memilih berkas</span>
                    <span class="text-xs text-brand-muted"> atau seret berkas ke area ini</span>
                  </div>
                  <p class="text-[11px] text-brand-muted">Format: <strong>.csv</strong> (Maksimal 10MB)</p>
                </div>

                <div v-else class="space-y-2">
                  <div class="w-10 h-10 rounded-full bg-emerald-50 border border-emerald-200 mx-auto flex items-center justify-center text-emerald-600">
                    <CheckCircle2 class="w-5 h-5" />
                  </div>
                  <div>
                    <p class="text-xs font-bold text-brand-dark">{{ importFileName }}</p>
                    <p class="text-[11px] text-brand-muted">{{ (importFile.size / 1024).toFixed(1) }} KB</p>
                  </div>
                  <button 
                    type="button" 
                    @click.stop="importFile = null; importFileName = ''" 
                    class="text-[11px] font-semibold text-red-600 hover:underline"
                  >
                    Ganti Berkas
                  </button>
                </div>
              </div>
            </div>

            <!-- Modal Footer Step 1 -->
            <div class="flex items-center justify-end gap-2 pt-3 border-t border-brand-border">
              <button 
                type="button" 
                @click="isImportModalOpen = false" 
                class="px-3.5 py-1.5 rounded-md border border-brand-border text-xs font-semibold text-brand-dark hover:bg-brand-cream cursor-pointer"
              >
                Batal
              </button>
              <button 
                type="button" 
                @click="handleValidateImport" 
                :disabled="!importFile || isValidatingFile" 
                class="px-4 py-1.5 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-dark disabled:opacity-50 cursor-pointer flex items-center gap-2 shadow-xs"
              >
                <div v-if="isValidatingFile" class="loader !w-3.5 !h-3.5"></div>
                <span>{{ isValidatingFile ? 'Memvalidasi Berkas...' : 'Lanjutkan ke Pratinjau' }}</span>
              </button>
            </div>
          </div>

          <!-- Step 2 Content: Pratinjau & Validasi -->
          <div v-else-if="importStep === 2 && validationResult" class="space-y-4">
            <!-- Statistik Hasil Validasi -->
            <div class="grid grid-cols-3 gap-2.5">
              <div class="p-2.5 bg-brand-cream/60 border border-brand-border rounded-lg text-center">
                <div class="text-[10px] uppercase font-bold text-brand-muted">Total Data</div>
                <div class="text-base font-bold text-brand-dark mt-0.5">{{ validationResult.total_rows }}</div>
              </div>
              <div class="p-2.5 bg-emerald-50 border border-emerald-200 rounded-lg text-center">
                <div class="text-[10px] uppercase font-bold text-emerald-800">Siap Diimpor</div>
                <div class="text-base font-bold text-emerald-700 mt-0.5">{{ validationResult.valid_rows }}</div>
              </div>
              <div class="p-2.5 bg-amber-50 border border-amber-200 rounded-lg text-center">
                <div class="text-[10px] uppercase font-bold text-amber-800">Ada Masalah</div>
                <div class="text-base font-bold text-amber-700 mt-0.5">{{ validationResult.invalid_rows }}</div>
              </div>
            </div>

            <!-- Tabel Pratinjau Baris -->
            <div>
              <div class="flex items-center justify-between mb-1.5 text-xs text-brand-muted">
                <span class="font-bold text-brand-dark">Pratinjau Data Calon Pengguna</span>
                <span>Menampilkan seluruh baris berkas</span>
              </div>

              <div class="border border-brand-border rounded-lg overflow-hidden max-h-56 overflow-y-auto">
                <table class="w-full text-left text-xs border-collapse">
                  <thead class="bg-brand-cream/70 border-b border-brand-border text-[11px] font-bold text-brand-muted sticky top-0 bg-white">
                    <tr>
                      <th class="p-2 text-center w-12">Baris</th>
                      <th class="p-2">Nama Lengkap</th>
                      <th class="p-2">Nomor Induk</th>
                      <th class="p-2">Username</th>
                      <th class="p-2">Status Validasi</th>
                    </tr>
                  </thead>
                  <tbody class="divide-y divide-brand-border">
                    <tr 
                      v-for="row in validationResult.rows" 
                      :key="row.row_number"
                      :class="['hover:bg-brand-cream/30 transition-colors', !row.is_valid ? 'bg-red-50/40' : '']"
                    >
                      <td class="p-2 text-center font-mono font-medium text-brand-muted">{{ row.row_number }}</td>
                      <td class="p-2 font-semibold text-brand-dark">
                        {{ row.full_name || '-' }}
                        <div v-if="row.email" class="text-[10px] text-brand-muted font-normal">{{ row.email }}</div>
                      </td>
                      <td class="p-2 font-mono text-brand-dark">
                        {{ row.student_number || row.employee_number || '-' }}
                      </td>
                      <td class="p-2 font-mono text-brand-primary">
                        @{{ row.username }}
                      </td>
                      <td class="p-2">
                        <span 
                          v-if="row.is_valid" 
                          class="px-2 py-0.5 rounded text-[10px] font-semibold bg-emerald-50 text-emerald-800 border border-emerald-200"
                        >
                          Valid
                        </span>
                        <div v-else class="space-y-0.5">
                          <span class="px-2 py-0.5 rounded text-[10px] font-semibold bg-red-50 text-red-800 border border-red-200">
                            Ada Galat
                          </span>
                          <p class="text-[10px] text-red-600 leading-tight">
                            {{ row.validation_errors.join(', ') }}
                          </p>
                        </div>
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </div>

            <!-- Opsi Penanganan Galat -->
            <div v-if="validationResult.invalid_rows > 0" class="p-3 bg-amber-50 border border-amber-200 rounded-lg text-xs space-y-1.5">
              <label class="flex items-start gap-2 cursor-pointer select-none">
                <input 
                  type="checkbox" 
                  v-model="skipImportErrors" 
                  class="rounded border-amber-300 text-brand-primary accent-brand-primary mt-0.5" 
                />
                <span class="text-amber-900 font-medium leading-relaxed">
                  Lewati <strong>{{ validationResult.invalid_rows }} baris yang bermasalah</strong> dan tetap daftarkan <strong>{{ validationResult.valid_rows }} akun yang valid</strong> ke sistem.
                </span>
              </label>
              <p v-if="!skipImportErrors" class="text-[11px] text-red-700 italic">
                Peringatan: Seluruh proses impor akan dibatalkan jika masih terdapat baris bergalat.
              </p>
            </div>

            <!-- Modal Footer Step 2 -->
            <div class="flex items-center justify-between pt-3 border-t border-brand-border">
              <button 
                type="button" 
                @click="importStep = 1" 
                class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-md border border-brand-border text-xs font-semibold text-brand-dark hover:bg-brand-cream cursor-pointer"
              >
                <ArrowLeft class="w-3.5 h-3.5" />
                <span>Kembali / Ganti Berkas</span>
              </button>

              <button 
                type="button" 
                @click="handleExecuteImport" 
                :disabled="validationResult.valid_rows === 0 || (!skipImportErrors && validationResult.invalid_rows > 0) || isExecutingImport" 
                :class="[
                  'px-4 py-1.5 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-dark transition-colors flex items-center gap-2 shadow-xs',
                  isExecutingImport || validationResult.valid_rows === 0 || (!skipImportErrors && validationResult.invalid_rows > 0) ? 'opacity-50 cursor-not-allowed pointer-events-none' : 'cursor-pointer'
                ]"
              >
                <div v-if="isExecutingImport" class="loader !w-3.5 !h-3.5 border-2 border-white border-t-transparent animate-spin rounded-full"></div>
                <span>{{ isExecutingImport ? 'Mendaftarkan Akun...' : 'Daftarkan ' + (skipImportErrors ? validationResult.valid_rows : validationResult.total_rows) + ' Akun' }}</span>
              </button>
            </div>
          </div>

          <!-- Step 3 Content: Laporan Hasil Impor -->
          <div v-else-if="importStep === 3 && importResult" class="space-y-5 text-center py-4">
            <!-- Header Status Sesuai Hasil -->
            <div v-if="importResult.imported_count > 0 && importResult.failed_count === 0" class="w-14 h-14 rounded-full bg-emerald-50 border border-emerald-200 text-emerald-600 flex items-center justify-center mx-auto">
              <CheckCircle2 class="w-8 h-8" />
            </div>
            <div v-else-if="importResult.imported_count > 0 && importResult.failed_count > 0" class="w-14 h-14 rounded-full bg-amber-50 border border-amber-200 text-amber-600 flex items-center justify-center mx-auto">
              <AlertCircle class="w-8 h-8" />
            </div>
            <div v-else class="w-14 h-14 rounded-full bg-red-50 border border-red-200 text-red-800 flex items-center justify-center mx-auto">
              <AlertCircle class="w-8 h-8" />
            </div>

            <div>
              <h4 class="text-base font-bold text-brand-dark">
                {{ importResult.imported_count > 0 && importResult.failed_count === 0 ? 'Impor Massal Selesai Diproses!' : (importResult.imported_count > 0 ? 'Impor Selesai dengan Sebagian Catatan' : 'Pendaftaran Akun Gagal') }}
              </h4>
              <p class="text-xs text-brand-muted mt-1">
                {{ importResult.imported_count > 0 ? 'Data pengguna baru telah terdaftar di basis data institusi.' : 'Seluruh baris calon akun tidak dapat didaftarkan karena kendala validasi atau duplikasi data.' }}
              </p>
            </div>

            <!-- Rekap Hasil -->
            <div class="grid grid-cols-3 gap-3 max-w-md mx-auto text-center">
              <div class="p-3 bg-emerald-50 border border-emerald-200 rounded-lg">
                <div class="text-[11px] font-bold text-emerald-800 uppercase">Berhasil Terdaftar</div>
                <div class="text-xl font-bold text-emerald-700 mt-0.5">{{ importResult.imported_count }}</div>
              </div>
              <div class="p-3 bg-amber-50 border border-amber-200 rounded-lg">
                <div class="text-[11px] font-bold text-amber-800 uppercase">Dilewati</div>
                <div class="text-xl font-bold text-amber-700 mt-0.5">{{ importResult.skipped_count }}</div>
              </div>
              <div class="p-3 bg-red-50 border border-red-200 rounded-lg">
                <div class="text-[11px] font-bold text-red-800 uppercase">Gagal</div>
                <div class="text-xl font-bold text-red-700 mt-0.5">{{ importResult.failed_count }}</div>
              </div>
            </div>

            <!-- Rincian Galat jika ada baris gagal -->
            <div v-if="importResult.errors && importResult.errors.length > 0" class="max-w-md mx-auto p-3 bg-red-50 border border-red-200 rounded-lg text-left text-xs text-red-800 space-y-1">
              <div class="font-bold mb-1">Rincian Baris yang Gagal:</div>
              <ul class="list-disc pl-4 space-y-0.5 text-[11px] max-h-40 overflow-y-auto pr-1">
                <li v-for="(errMsg, idx) in importResult.errors" :key="idx">{{ errMsg }}</li>
              </ul>
            </div>

            <!-- Modal Footer Step 3 -->
            <div class="pt-4 border-t border-brand-border">
              <button 
                type="button" 
                @click="isImportModalOpen = false" 
                class="px-5 py-2 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-dark cursor-pointer transition-colors shadow-xs"
              >
                Selesai & Lihat Data Pengguna
              </button>
            </div>
          </div>
        </div>
      </BaseModal>

  </AdminLayout>
</template>

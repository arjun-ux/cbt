<script setup>
import { ref, computed, onMounted, watch, nextTick } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AdminLayout from '@/layouts/AdminLayout.vue'
import { examCenterApi } from '@/api/examCenter'
import { academicApi } from '@/api/academic'
import { assessmentApi } from '@/api/assessment'
import { useToastStore } from '@/stores/toast'
import { useConfirmStore } from '@/stores/confirm'
import BaseModal from '@/components/common/BaseModal.vue'
import {
  ArrowLeft,
  Building2,
  Clock,
  Download,
  Sparkles,
  RotateCcw,
  RefreshCw,
  Search,
  FileText,
  CheckCircle2,
  Check,
  Users,
  Award,
  Plus,
  Trash2,
  Table as TableIcon,
  LayoutGrid,
  ArrowUpDown,
  AlertCircle,
  Edit3,
  CalendarDays,
  UserCheck,
  BookOpen,
  UserX
} from 'lucide-vue-next'

const route = useRoute()
const router = useRouter()
const toastStore = useToastStore()
const confirmStore = useConfirmStore()

const eventId = route.params.id

// State Tab Detail & View Mode
const activeDetailTab = ref('schedules') // 'schedules' | 'allocations' | 'proctors'
const viewMode = ref('table') // 'table' | 'grid' (Tab Alokasi)
const scheduleViewMode = ref('table') // 'table' | 'cards' (Tab Jadwal, default 'table' konsisten dengan ExamCenterView)

// State Filter & Pagination Jadwal Mapel
const scheduleSearch = ref('')
const scheduleSubjectFilter = ref('all')
const scheduleDateFilter = ref('all')
const scheduleClassFilter = ref('all')
const scheduleCurrentPage = ref(1)
const schedulePageSize = ref(10)

// State Data Utama
const isLoading = ref(false)
const eventDetail = ref(null)
const allocations = ref([])
const schedules = ref([])
const rooms = ref([])
const sessions = ref([])
const subjects = ref([])
const questionBanks = ref([])
const teachers = ref([])
const scheduleRooms = ref([])

// State Filter, Pencarian & Pagination Pengawas Ruangan
const proctorSearch = ref('')
const proctorRoomFilter = ref('all')
const proctorSessionFilter = ref('all')
const proctorClassFilter = ref('all')
const proctorCurrentPage = ref(1)
const proctorPageSize = ref(15)
const proctorSortColumn = ref('schedule_date')
const proctorSortDirection = ref('asc')
const selectedProctorRoomIds = ref([])

// State Modal Penugasan Pengawas
const showAssignProctorModal = ref(false)
const isSavingProctor = ref(false)
const assignProctorModalMode = ref('single') // 'single' | 'batch'
const targetScheduleRoom = ref(null)
const selectedTeacherIdForModal = ref('')

// Filter, Pencarian & Pagination Alokasi
const filterRoom = ref('all')
const filterSession = ref('all')
const searchQuery = ref('')
const currentPage = ref(1)
const perPage = ref(15)
const sortColumn = ref('seat_number')
const sortDirection = ref('asc')

// State Sub-Tab Alokasi & Antrean Belum Terplot
const allocationSubTab = ref('allocated') // 'allocated' | 'unallocated'
const unallocatedStudents = ref([])
const unallocatedClassFilter = ref('all')
const unallocatedSearch = ref('')
const unallocatedCurrentPage = ref(1)
const unallocatedPageSize = ref(15)
const selectedUnallocatedIds = ref([])

// State Modal Plotting Manual Siswa
const showManualAllocateModal = ref(false)
const isSavingManual = ref(false)
const manualAllocForm = ref({
  room_id: '',
  session_id: '',
  seat_mode: 'auto', // 'auto' | 'custom'
  start_seat: 1
})

// State Modal Edit Alokasi Siswa
const showEditAllocationModal = ref(false)
const isSavingEditAlloc = ref(false)
const editingAlloc = ref(null)
const editAllocForm = ref({
  room_id: '',
  session_id: '',
  seat_number: 1
})

// State Modal Tambah/Edit Jadwal Mapel
const showScheduleModal = ref(false)
const isSavingSchedule = ref(false)
const scheduleModalMode = ref('create') // 'create' | 'edit'
const scheduleForm = ref({
  id: '',
  subject_id: '',
  class_ids: [],
  bank_soal_id: '',
  exam_date: new Date().toISOString().split('T')[0],
  start_time: '07:30',
  end_time: '09:00',
  duration_minutes: 90,
  min_duration_minutes: 35,
  passing_grade: 75,
  mc_weight: 100,
  essay_weight: 0,
  randomize_questions: true,
  randomize_options: true,
  allow_student_review: false,
  instructions: 'Kerjakan soal dengan tertib, teliti, dan jujur.'
})

// Load Seluruh Data Event & Master
const fetchEventData = async () => {
  isLoading.value = true
  try {
    const [eventRes, allocRes, unallocRes, schedRes, roomsRes, sessRes, subsRes, banksRes, teachersRes, schedRoomsRes] = await Promise.all([
      examCenterApi.getEvent(eventId),
      examCenterApi.getEventAllocations(eventId),
      examCenterApi.getUnallocatedStudents(eventId),
      examCenterApi.getSchedules(eventId),
      examCenterApi.getRooms(),
      examCenterApi.getSessions(),
      academicApi.getSubjects(),
      assessmentApi.getQuestionBanks(),
      academicApi.getTeachers(),
      examCenterApi.getEventScheduleRooms(eventId)
    ])

    eventDetail.value = eventRes.data?.data || null
    allocations.value = allocRes.data?.data || []
    unallocatedStudents.value = unallocRes.data?.data || []
    schedules.value = schedRes.data?.data || []
    rooms.value = roomsRes.data?.data || []
    sessions.value = sessRes.data?.data || []
    subjects.value = subsRes.data?.data || []
    questionBanks.value = banksRes.data?.data || []
    teachers.value = teachersRes.data?.data || []
    scheduleRooms.value = schedRoomsRes.data?.data || []
  } catch (err) {
    console.error('Gagal memuat detail event ujian:', err)
    toastStore.error('Gagal Memuat Data', 'Terjadi kesalahan saat memuat rincian event ujian.')
  } finally {
    isLoading.value = false
  }
}

onMounted(() => {
  fetchEventData()
})

// Watch filter untuk reset pagination
watch([filterRoom, filterSession, searchQuery, perPage], () => {
  currentPage.value = 1
})

watch([unallocatedClassFilter, unallocatedSearch, unallocatedPageSize], () => {
  unallocatedCurrentPage.value = 1
})

watch([scheduleSearch, scheduleSubjectFilter, scheduleDateFilter, scheduleClassFilter, schedulePageSize], () => {
  scheduleCurrentPage.value = 1
})

watch([proctorRoomFilter, proctorSessionFilter, proctorClassFilter, proctorSearch, proctorPageSize], () => {
  proctorCurrentPage.value = 1
})

// Opsi Filter Kelas untuk Pengawas
const proctorClassOptions = computed(() => {
  if (eventDetail.value?.target_classes && eventDetail.value.target_classes.length > 0) {
    return eventDetail.value.target_classes.map(c => c.name).sort()
  }
  const set = new Set()
  scheduleRooms.value.forEach(sr => {
    if (sr.target_classes) {
      sr.target_classes.split(',').forEach(c => set.add(c.trim()))
    }
  })
  return Array.from(set).filter(Boolean).sort()
})

// Opsi Filter Unik Jadwal Mapel
const uniqueScheduleSubjects = computed(() => {
  const map = new Map()
  schedules.value.forEach(s => {
    if (s.subject_id && !map.has(s.subject_id)) {
      map.set(s.subject_id, { id: s.subject_id, name: s.subject_name || s.subject_code })
    }
  })
  return Array.from(map.values()).sort((a, b) => a.name.localeCompare(b.name))
})

const uniqueScheduleDates = computed(() => {
  const set = new Set(schedules.value.map(s => s.exam_date).filter(Boolean))
  return Array.from(set).sort()
})

const uniqueScheduleClasses = computed(() => {
  const set = new Set()
  schedules.value.forEach(s => {
    (s.target_class_names || []).forEach(cn => set.add(cn))
  })
  return Array.from(set).sort()
})

// Hitung Ruangan Terpakai
const uniqueRoomsCount = computed(() => {
  const set = new Set(allocations.value.map(a => a.room_id).filter(Boolean))
  return set.size
})

// Menghitung durasi sesi standar (dalam menit) sebagai batas aman durasi ujian
const standardSessionDuration = computed(() => {
  if (!sessions.value || sessions.value.length === 0) return 90
  const durations = sessions.value.map(s => {
    if (!s.start_time || !s.end_time) return 90
    const [sh, sm] = s.start_time.split(':').map(Number)
    const [eh, em] = s.end_time.split(':').map(Number)
    const diff = (eh * 60 + em) - (sh * 60 + sm)
    return diff > 0 ? diff : 90
  })
  return Math.min(...durations)
})

// Data Jadwal Mapel Terfilter & Terurut Berdasarkan Tanggal Pelaksanaan Saja
const filteredSchedules = computed(() => {
  let list = schedules.value.filter(sc => {
    const q = scheduleSearch.value.toLowerCase().trim()
    const matchSearch = !q ||
      sc.subject_name?.toLowerCase().includes(q) ||
      sc.subject_code?.toLowerCase().includes(q) ||
      sc.exam_date?.toLowerCase().includes(q) ||
      (sc.target_class_names && sc.target_class_names.some(c => c.toLowerCase().includes(q)))

    const matchSubject = scheduleSubjectFilter.value === 'all' || sc.subject_id === scheduleSubjectFilter.value
    const matchDate = scheduleDateFilter.value === 'all' || sc.exam_date === scheduleDateFilter.value
    const matchClass = scheduleClassFilter.value === 'all' || (sc.target_class_names && sc.target_class_names.includes(scheduleClassFilter.value))

    return matchSearch && matchSubject && matchDate && matchClass
  })

  // Pengurutan data berdasarkan tanggal pelaksanaan saja
  list.sort((a, b) => {
    const dateA = a.exam_date || ''
    const dateB = b.exam_date || ''
    if (dateA !== dateB) {
      return dateA.localeCompare(dateB)
    }
    return (a.subject_name || '').localeCompare(b.subject_name || '')
  })

  return list
})

const totalSchedulePages = computed(() => {
  return Math.ceil(filteredSchedules.value.length / schedulePageSize.value) || 1
})

const paginatedSchedules = computed(() => {
  const start = (scheduleCurrentPage.value - 1) * schedulePageSize.value
  return filteredSchedules.value.slice(start, start + schedulePageSize.value)
})

const handleScheduleSort = (col) => {
  if (scheduleSortColumn.value === col) {
    scheduleSortDirection.value = scheduleSortDirection.value === 'asc' ? 'desc' : 'asc'
  } else {
    scheduleSortColumn.value = col
    scheduleSortDirection.value = 'asc'
  }
}

// Data Alokasi Terfilter & Terurut
const filteredAllocations = computed(() => {
  let list = allocations.value.filter(item => {
    const q = searchQuery.value.toLowerCase().trim()
    const matchSearch = !q ||
      item.student_name?.toLowerCase().includes(q) ||
      item.student_nisn?.toLowerCase().includes(q) ||
      item.student_class?.toLowerCase().includes(q)

    const matchRoom = filterRoom.value === 'all' || item.room_id === filterRoom.value
    const matchSession = filterSession.value === 'all' || item.session_id === filterSession.value

    return matchSearch && matchRoom && matchSession
  })

  list.sort((a, b) => {
    let valA = a[sortColumn.value]
    let valB = b[sortColumn.value]

    if (valA === null || valA === undefined) valA = ''
    if (valB === null || valB === undefined) valB = ''

    if (typeof valA === 'number' && typeof valB === 'number') {
      return sortDirection.value === 'asc' ? valA - valB : valB - valA
    }

    if (typeof valA === 'string') valA = valA.toLowerCase()
    if (typeof valB === 'string') valB = valB.toLowerCase()

    if (valA < valB) return sortDirection.value === 'asc' ? -1 : 1
    if (valA > valB) return sortDirection.value === 'asc' ? 1 : -1
    return 0
  })

  return list
})

const paginatedAllocations = computed(() => {
  const start = (currentPage.value - 1) * perPage.value
  return filteredAllocations.value.slice(start, start + perPage.value)
})

const totalPages = computed(() => {
  return Math.ceil(filteredAllocations.value.length / perPage.value) || 1
})

// Format Helpers
const formatExamType = (type) => {
  const map = {
    pts: 'PTS (Tengah Semester)',
    pas: 'PAS (Akhir Semester)',
    pat: 'PAT (Akhir Tahun)',
    us: 'Ujian Sekolah (US)',
    tryout: 'Tryout / Gladi',
    anbk: 'Simulasi ANBK'
  }
  return map[type] || (type ? type.toUpperCase() : 'Ujian')
}

const formatStatusBadge = (status) => {
  switch (status) {
    case 'ready':
      return { label: 'Ready (Terplot)', class: 'bg-indigo-50 text-indigo-800 border-indigo-200' }
    case 'active':
    case 'ongoing':
      return { label: 'Berlangsung', class: 'bg-emerald-50 text-emerald-800 border-emerald-200' }
    case 'completed':
      return { label: 'Selesai', class: 'bg-blue-50 text-blue-800 border-blue-200' }
    case 'archived':
      return { label: 'Diarsipkan', class: 'bg-stone-100 text-stone-600 border-stone-200' }
    default:
      return { label: 'Draft', class: 'bg-amber-50 text-amber-800 border-amber-200' }
  }
}

const formatScheduleStatusBadge = (status) => {
  switch (status) {
    case 'scheduled':
      return { label: 'Scheduled', class: 'bg-emerald-50 text-emerald-800 border-emerald-200' }
    case 'active':
    case 'ongoing':
      return { label: 'Berlangsung', class: 'bg-indigo-50 text-indigo-800 border-indigo-200' }
    case 'completed':
      return { label: 'Selesai', class: 'bg-blue-50 text-blue-800 border-blue-200' }
    case 'draft':
      return { label: 'Draft', class: 'bg-amber-50 text-amber-800 border-amber-200' }
    default:
      return { label: status ? status.toUpperCase() : 'Scheduled', class: 'bg-stone-50 text-stone-600 border-stone-200' }
  }
}

// Handler Sort Alokasi
const handleSort = (column) => {
  if (sortColumn.value === column) {
    sortDirection.value = sortDirection.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortColumn.value = column
    sortDirection.value = 'asc'
  }
}

const handleClearAllocations = async () => {
  const confirmed = await confirmStore.ask({
    title: 'Reset Alokasi Kursi Event',
    message: 'Apakah Anda yakin ingin mereset seluruh alokasi meja peserta? Siswa harus di-plot ulang untuk event ini.',
    confirmText: 'Reset Alokasi',
    confirmVariant: 'danger'
  })

  if (!confirmed) return

  try {
    await examCenterApi.clearEventAllocations(eventId)
    toastStore.success('Alokasi Direset', 'Seluruh nomor meja peserta event ini telah dikosongkan.')
    await fetchEventData()
  } catch (err) {
    console.error('Gagal mereset alokasi:', err)
    toastStore.error('Gagal Reset', err.response?.data?.message || 'Terjadi kesalahan saat mereset alokasi.')
  }
}

// Data Antrean Siswa Belum Terplot Terfilter & Terurut
const filteredUnallocatedStudents = computed(() => {
  return unallocatedStudents.value.filter(s => {
    const q = unallocatedSearch.value.toLowerCase().trim()
    const matchSearch = !q ||
      s.student_name?.toLowerCase().includes(q) ||
      (s.student_nisn && s.student_nisn.toLowerCase().includes(q)) ||
      s.class_name?.toLowerCase().includes(q)

    const matchClass = unallocatedClassFilter.value === 'all' || s.class_id === unallocatedClassFilter.value

    return matchSearch && matchClass
  })
})

const totalUnallocatedPages = computed(() => {
  return Math.ceil(filteredUnallocatedStudents.value.length / unallocatedPageSize.value) || 1
})

const paginatedUnallocatedStudents = computed(() => {
  const start = (unallocatedCurrentPage.value - 1) * unallocatedPageSize.value
  return filteredUnallocatedStudents.value.slice(start, start + unallocatedPageSize.value)
})

const toggleSelectAllUnallocated = () => {
  if (selectedUnallocatedIds.value.length === filteredUnallocatedStudents.value.length) {
    selectedUnallocatedIds.value = []
  } else {
    selectedUnallocatedIds.value = filteredUnallocatedStudents.value.map(s => s.student_id)
  }
}

const toggleSelectUnallocated = (studentId) => {
  const idx = selectedUnallocatedIds.value.indexOf(studentId)
  if (idx > -1) {
    selectedUnallocatedIds.value.splice(idx, 1)
  } else {
    selectedUnallocatedIds.value.push(studentId)
  }
}

// Menghitung status okupansi meja di suatu ruangan & sesi
const getRoomSessionOccupancy = (roomId, sessionId) => {
  if (!roomId || !sessionId) return { occupied: 0, capacity: 0, remaining: 0 }
  const room = rooms.value.find(r => r.id === roomId)
  const capacity = room?.capacity || 0
  const occupied = allocations.value.filter(a => a.room_id === roomId && a.session_id === sessionId).length
  return {
    occupied,
    capacity,
    remaining: Math.max(0, capacity - occupied)
  }
}

// Handler Plotting Siswa Manual
const openManualAllocateModal = () => {
  if (selectedUnallocatedIds.value.length === 0) {
    toastStore.warning('Pilih Siswa', 'Pilih minimal satu siswa dari antrean untuk di-plot.')
    return
  }
  const activeRooms = rooms.value.filter(r => r.is_active)
  manualAllocForm.value = {
    room_id: activeRooms[0]?.id || '',
    session_id: sessions.value[0]?.id || '',
    seat_mode: 'auto',
    start_seat: 1
  }
  showManualAllocateModal.value = true
}

const openManualAllocateForSingle = (student) => {
  selectedUnallocatedIds.value = [student.student_id]
  openManualAllocateModal()
}

const handleExecuteManualAllocate = async () => {
  if (!manualAllocForm.value.room_id) {
    toastStore.warning('Validasi Gagal', 'Pilih ruangan laboratorium ujian.')
    return
  }
  if (!manualAllocForm.value.session_id) {
    toastStore.warning('Validasi Gagal', 'Pilih sesi waktu ujian.')
    return
  }
  if (selectedUnallocatedIds.value.length === 0) {
    toastStore.warning('Validasi Gagal', 'Pilih minimal satu siswa.')
    return
  }

  const occupancy = getRoomSessionOccupancy(manualAllocForm.value.room_id, manualAllocForm.value.session_id)
  if (selectedUnallocatedIds.value.length > occupancy.remaining) {
    toastStore.warning(
      'Kapasitas Tidak Cukup',
      `Sisa meja tersedia hanya ${occupancy.remaining} kursi, namun Anda memilih ${selectedUnallocatedIds.value.length} siswa.`
    )
    return
  }

  isSavingManual.value = true
  try {
    const payload = {
      room_id: manualAllocForm.value.room_id,
      session_id: manualAllocForm.value.session_id,
      student_ids: selectedUnallocatedIds.value,
      start_seat: manualAllocForm.value.seat_mode === 'custom' ? Number(manualAllocForm.value.start_seat) : 0
    }
    await examCenterApi.manualAllocate(eventId, payload)
    toastStore.success(
      'Plotting Berhasil',
      `Berhasil mengalokasikan ${selectedUnallocatedIds.value.length} siswa ke ruangan terpilih.`
    )
    showManualAllocateModal.value = false
    selectedUnallocatedIds.value = []
    await fetchEventData()
  } catch (err) {
    console.error('Gagal alokasi manual:', err)
    toastStore.error('Gagal Plotting Manual', err.response?.data?.message || 'Terjadi kesalahan sistem saat alokasi siswa.')
  } finally {
    isSavingManual.value = false
  }
}

// Handler Edit Alokasi Siswa
const openEditAllocationModal = (item) => {
  editingAlloc.value = item
  editAllocForm.value = {
    room_id: item.room_id,
    session_id: item.session_id,
    seat_number: item.seat_number
  }
  showEditAllocationModal.value = true
}

const handleSaveEditAllocation = async () => {
  if (!editAllocForm.value.room_id || !editAllocForm.value.session_id) {
    toastStore.warning('Validasi Gagal', 'Ruangan dan sesi wajib dipilih.')
    return
  }
  if (!editAllocForm.value.seat_number || editAllocForm.value.seat_number < 1) {
    toastStore.warning('Validasi Gagal', 'Nomor meja tidak valid.')
    return
  }

  isSavingEditAlloc.value = true
  try {
    const payload = {
      room_id: editAllocForm.value.room_id,
      session_id: editAllocForm.value.session_id,
      seat_number: Number(editAllocForm.value.seat_number)
    }
    await examCenterApi.updateAllocation(eventId, editingAlloc.value.id, payload)
    toastStore.success('Alokasi Diperbarui', `Nomor meja ${editingAlloc.value.student_name} berhasil diperbarui.`)
    showEditAllocationModal.value = false
    await fetchEventData()
  } catch (err) {
    console.error('Gagal update alokasi:', err)
    toastStore.error('Gagal Memperbarui', err.response?.data?.message || 'Terjadi kesalahan saat memperbarui nomor meja.')
  } finally {
    isSavingEditAlloc.value = false
  }
}

// Handler Lepas Alokasi Siswa
const handleDeleteAllocation = async (item) => {
  const confirmed = await confirmStore.ask({
    title: 'Lepas Alokasi Meja Siswa',
    message: `Apakah Anda yakin ingin melepas nomor meja siswa "${item.student_name}"? Siswa akan dikembalikan ke antrean belum terplot.`,
    confirmText: 'Lepas Alokasi',
    confirmVariant: 'danger'
  })

  if (!confirmed) return

  try {
    await examCenterApi.deleteAllocation(eventId, item.id)
    toastStore.success('Alokasi Dilepas', `Alokasi meja "${item.student_name}" berhasil dilepas.`)
    await fetchEventData()
  } catch (err) {
    console.error('Gagal melepas alokasi:', err)
    toastStore.error('Gagal Melepas Alokasi', err.response?.data?.message || 'Terjadi kesalahan saat melepas nomor meja.')
  }
}

// -------------------------------------------------------------
// TAB 2: JADWAL MATA PELAJARAN
// -------------------------------------------------------------
// Helper deteksi jenjang dari kode mapel (misal: MTK-7 -> 7, BIN-8 -> 8, IPA-9 -> 9)
const getGradeFromSubjectCode = (code) => {
  if (!code) return null
  const match = code.match(/-(\d+)$/)
  if (match) {
    return parseInt(match[1], 10)
  }
  return null
}

// Otomatis mencari rombel yang sesuai dengan jenjang mata pelajaran
const getMatchingClassesForSubject = (subjectId) => {
  const sub = subjects.value.find(s => s.id === subjectId)
  if (!sub || !eventDetail.value?.target_classes?.length) {
    return eventDetail.value?.target_classes?.map(c => c.id) || []
  }

  const grade = getGradeFromSubjectCode(sub.code)
  if (grade) {
    const matched = eventDetail.value.target_classes.filter(c => c.grade_level === grade)
    if (matched.length > 0) {
      return matched.map(c => c.id)
    }
  }

  // Jika kode tidak memiliki suffix angka jenjang, default ke semua rombel event
  return eventDetail.value.target_classes.map(c => c.id)
}

// Handler saat mata pelajaran berubah di form modal
const handleSubjectChange = () => {
  scheduleForm.value.class_ids = getMatchingClassesForSubject(scheduleForm.value.subject_id)

  // Reset bank soal jika bank soal terpilih tidak sesuai dengan mapel baru
  const validBank = filteredQuestionBanks.value.some(qb => qb.id === scheduleForm.value.bank_soal_id)
  if (!validBank) {
    scheduleForm.value.bank_soal_id = ''
  }
}

const openCreateScheduleModal = () => {
  scheduleModalMode.value = 'create'
  const initialSubjectId = subjects.value[0]?.id || ''
  const autoClasses = getMatchingClassesForSubject(initialSubjectId)

  scheduleForm.value = {
    id: '',
    subject_id: initialSubjectId,
    class_ids: autoClasses,
    bank_soal_id: '',
    exam_date: eventDetail.value?.start_date || new Date().toISOString().split('T')[0],
    start_time: sessions.value[0]?.start_time || '07:30',
    end_time: sessions.value[sessions.value.length - 1]?.end_time || '12:00',
    duration_minutes: standardSessionDuration.value || 90,
    min_duration_minutes: 35,
    passing_grade: 75,
    mc_weight: 100,
    essay_weight: 0,
    randomize_questions: true,
    randomize_options: true,
    allow_student_review: false,
    status: 'scheduled',
    instructions: 'Kerjakan soal dengan tertib, teliti, dan jujur.'
  }
  showScheduleModal.value = true
}

const openEditScheduleModal = (sc) => {
  scheduleModalMode.value = 'edit'
  let selectedClassIds = []
  if (sc.target_class_ids && sc.target_class_ids.length > 0) {
    selectedClassIds = [...sc.target_class_ids]
  } else if (sc.class_ids && sc.class_ids.length > 0) {
    selectedClassIds = [...sc.class_ids]
  } else if (sc.target_class_names && sc.target_class_names.length > 0 && eventDetail.value?.target_classes) {
    selectedClassIds = eventDetail.value.target_classes
      .filter(c => sc.target_class_names.includes(c.name))
      .map(c => c.id)
  } else {
    selectedClassIds = getMatchingClassesForSubject(sc.subject_id)
  }

  scheduleForm.value = {
    id: sc.id,
    subject_id: sc.subject_id,
    class_ids: selectedClassIds,
    bank_soal_id: sc.bank_soal_id || '',
    exam_date: sc.exam_date,
    start_time: sc.start_time || (sessions.value[0]?.start_time || '07:30'),
    end_time: sc.end_time || (sessions.value[sessions.value.length - 1]?.end_time || '12:00'),
    duration_minutes: sc.duration_minutes || (standardSessionDuration.value || 90),
    min_duration_minutes: sc.min_duration_minutes || 35,
    passing_grade: sc.passing_grade !== undefined && sc.passing_grade !== null ? Number(sc.passing_grade) : 75,
    mc_weight: sc.mc_weight !== undefined && sc.mc_weight !== null ? Number(sc.mc_weight) : 100,
    essay_weight: sc.essay_weight !== undefined && sc.essay_weight !== null ? Number(sc.essay_weight) : 0,
    randomize_questions: sc.randomize_questions,
    randomize_options: sc.randomize_options,
    allow_student_review: sc.allow_student_review,
    status: sc.status || 'scheduled',
    instructions: sc.instructions || ''
  }
  showScheduleModal.value = true
}

const toggleScheduleClass = (classId) => {
  const idx = scheduleForm.value.class_ids.indexOf(classId)
  if (idx > -1) {
    scheduleForm.value.class_ids.splice(idx, 1)
  } else {
    scheduleForm.value.class_ids.push(classId)
  }
}

// Bank soal yang relevan dengan mapel terpilih (Hanya yang berstatus 'rilis')
const filteredQuestionBanks = computed(() => {
  const releasedBanks = questionBanks.value.filter(qb => qb.status === 'rilis')
  if (!scheduleForm.value.subject_id) return releasedBanks
  return releasedBanks.filter(qb => qb.subject_id === scheduleForm.value.subject_id)
})

// Bank soal yang sedang dipilih pada formulir jadwal
const selectedBankSoal = computed(() => {
  if (!scheduleForm.value.bank_soal_id) return null
  return questionBanks.value.find(qb => qb.id === scheduleForm.value.bank_soal_id) || null
})

// Validasi durasi pengerjaan jadwal terhadap sesi lab dan batas minimal
const scheduleDurationError = computed(() => {
  const val = scheduleForm.value.duration_minutes
  if (val === '' || val === null || val === undefined) {
    return 'Durasi pengerjaan wajib diisi (minimal 10 menit).'
  }
  const dur = Number(val)
  if (isNaN(dur) || dur <= 0) {
    return 'Durasi pengerjaan harus lebih besar dari 0 menit.'
  }
  if (dur < 10) {
    return 'Durasi pengerjaan minimal 10 menit.'
  }
  if (standardSessionDuration.value > 0 && dur > standardSessionDuration.value) {
    return `Durasi (${dur} menit) melebihi batas sesi laboratorium (${standardSessionDuration.value} menit).`
  }

  const minVal = scheduleForm.value.min_duration_minutes
  if (minVal === '' || minVal === null || minVal === undefined) {
    return 'Durasi minimal pengerjaan wajib diisi (minimal 1 menit).'
  }
  const minDur = Number(minVal)
  if (isNaN(minDur) || minDur <= 0) {
    return 'Durasi minimal pengerjaan harus lebih besar dari 0 menit.'
  }
  if (minDur > dur) {
    return `Durasi minimal (${minDur} menit) tidak boleh melebihi durasi total (${dur} menit).`
  }

  return null
})

const handleSaveSchedule = async () => {
  if (!scheduleForm.value.subject_id) {
    toastStore.warning('Validasi Gagal', 'Mata Pelajaran wajib dipilih.')
    return
  }
  if (!scheduleForm.value.class_ids || scheduleForm.value.class_ids.length === 0) {
    toastStore.warning('Validasi Gagal', 'Pilih minimal satu rombel kelas sasaran untuk jadwal ujian ini.')
    return
  }
  if (!scheduleForm.value.exam_date) {
    toastStore.warning('Validasi Gagal', 'Tanggal Ujian wajib ditentukan.')
    return
  }

  const duration = Number(scheduleForm.value.duration_minutes) || 0
  if (duration <= 0) {
    toastStore.warning('Validasi Gagal', 'Durasi pengerjaan siswa wajib diisi dan harus lebih besar dari 0 menit.')
    return
  }
  if (duration < 10) {
    toastStore.warning('Validasi Gagal', 'Durasi pengerjaan siswa minimal 10 menit.')
    return
  }
  if (standardSessionDuration.value > 0 && duration > standardSessionDuration.value) {
    toastStore.warning(
      'Durasi Melebihi Sesi Lab',
      `Durasi ujian (${duration} menit) tidak boleh melebihi kapasitas sesi laboratorium (${standardSessionDuration.value} menit) agar pengerjaan siswa tidak menabrak sesi berikutnya.`
    )
    return
  }

  const minDuration = Number(scheduleForm.value.min_duration_minutes) || 35
  if (minDuration <= 0) {
    toastStore.warning('Validasi Gagal', 'Durasi minimal pengerjaan harus lebih besar dari 0 menit.')
    return
  }
  if (minDuration > duration) {
    toastStore.warning('Validasi Gagal', `Durasi minimal (${minDuration} menit) tidak boleh melebihi durasi total (${duration} menit).`)
    return
  }

  isSavingSchedule.value = true
  try {
    const defaultStart = sessions.value[0]?.start_time || '07:30'
    const defaultEnd = sessions.value[sessions.value.length - 1]?.end_time || '12:00'

    const passingGrade = Number(scheduleForm.value.passing_grade) > 0 ? Number(scheduleForm.value.passing_grade) : 75
    const mcWeight = scheduleForm.value.mc_weight !== undefined && scheduleForm.value.mc_weight !== null ? Number(scheduleForm.value.mc_weight) : 100
    const essayWeight = scheduleForm.value.essay_weight !== undefined && scheduleForm.value.essay_weight !== null ? Number(scheduleForm.value.essay_weight) : 0

    if (mcWeight + essayWeight !== 100) {
      toastStore.warning('Bobot Nilai Tidak Valid', 'Total bobot Pilihan Ganda dan Esai harus tepat 100%.')
      return
    }

    const payload = {
      subject_id: scheduleForm.value.subject_id,
      class_ids: scheduleForm.value.class_ids,
      bank_soal_id: scheduleForm.value.bank_soal_id ? scheduleForm.value.bank_soal_id : null,
      exam_date: scheduleForm.value.exam_date,
      start_time: scheduleForm.value.start_time || defaultStart,
      end_time: scheduleForm.value.end_time || defaultEnd,
      duration_minutes: duration,
      min_duration_minutes: minDuration,
      passing_grade: passingGrade,
      mc_weight: mcWeight,
      essay_weight: essayWeight,
      randomize_questions: scheduleForm.value.randomize_questions,
      randomize_options: scheduleForm.value.randomize_options,
      allow_student_review: scheduleForm.value.allow_student_review,
      status: scheduleForm.value.status || 'scheduled',
      instructions: scheduleForm.value.instructions?.trim() || null
    }

    if (scheduleModalMode.value === 'create') {
      await examCenterApi.createSchedule(eventId, payload)
      toastStore.success('Jadwal Ditambahkan', 'Jadwal mata pelajaran baru berhasil dibuat.')
    } else {
      await examCenterApi.updateSchedule(scheduleForm.value.id, payload)
      toastStore.success('Jadwal Diperbarui', 'Data jadwal mata pelajaran berhasil disimpan.')
    }

    showScheduleModal.value = false
    await fetchEventData()
  } catch (err) {
    console.error('Gagal menyimpan jadwal:', err)
    toastStore.error('Gagal Menyimpan', err.response?.data?.message || 'Terjadi kesalahan saat menyimpan jadwal.')
  } finally {
    isSavingSchedule.value = false
  }
}

// Helper Cek Proteksi Penghapusan Jadwal
const isScheduleOngoing = (sc) => {
  if (!sc) return false
  const st = (sc.status || '').toLowerCase()
  // Jadwal yang sudah berstatus selesai tidak lagi berstatus sedang berlangsung
  if (st === 'completed') {
    return false
  }
  if (['ongoing', 'active', 'in_progress'].includes(st)) {
    return true
  }
  if (scheduleRooms.value && scheduleRooms.value.length > 0) {
    return scheduleRooms.value.some(
      r => r.schedule_id === sc.id && (r.room_status === 'in_progress' || (r.in_progress_count && r.in_progress_count > 0))
    )
  }
  return false
}

const isScheduleBlockedFromDelete = (sc) => {
  if (!sc) return false
  if (isScheduleOngoing(sc)) return true
  if (sc.status === 'completed' && !sc.is_grades_recapitulated) return true
  return false
}

const handleDeleteSchedule = async (sc) => {
  if (isScheduleOngoing(sc)) {
    toastStore.warning(
      'Jadwal Sedang Berlangsung',
      `Jadwal "${sc.subject_name}" tidak dapat dihapus karena ujian sedang berlangsung atau masih ada siswa yang aktif di ruangan.`
    )
    return
  }

  if (sc.status === 'completed' && !sc.is_grades_recapitulated) {
    toastStore.warning(
      'Wajib Rekap Nilai',
      `Jadwal "${sc.subject_name}" telah selesai dilaksanakan tetapi belum direkapitulasi nilainya. Harap lakukan "Sahkan Rekap Nilai" di menu Penilaian Ujian terlebih dahulu.`
    )
    return
  }

  const confirmed = await confirmStore.ask({
    title: 'Hapus Jadwal Mapel',
    message: `Apakah Anda yakin ingin menghapus jadwal "${sc.subject_name}" pada tanggal ${sc.exam_date}?`,
    confirmText: 'Hapus Jadwal',
    confirmVariant: 'danger'
  })

  if (!confirmed) return

  try {
    await examCenterApi.deleteSchedule(sc.id)
    toastStore.success('Jadwal Terhapus', 'Jadwal mata pelajaran berhasil dihapus.')
    await fetchEventData()
  } catch (err) {
    console.error('Gagal menghapus jadwal:', err)
    toastStore.error('Gagal Menghapus', err.response?.data?.message || 'Terjadi kesalahan sistem saat menghapus jadwal.')
  }
}

// Handler Panitia Menyelesaikan Jadwal Ujian
const isCompletingSchedule = ref(false)

const handleCompleteSchedule = async (scheduleId, subjectName) => {
  const targetId = scheduleId || scheduleForm.value.id
  if (!targetId) return

  let name = subjectName
  if (!name && scheduleForm.value.subject_id) {
    name = subjects.value.find(s => s.id === scheduleForm.value.subject_id)?.name || 'Jadwal Ujian'
  }
  if (!name) name = 'Jadwal Ujian'

  const confirmed = await confirmStore.ask({
    title: 'Selesaikan Jadwal Ujian',
    message: `Apakah Anda yakin ingin menyelesaikan pelaksanaan jadwal "${name}"?\n\nStatus jadwal akan ditandai Selesai (Completed), seluruh siswa yang masih aktif akan difinalisasi, dan data hasil ujian siap ditarik ke modul Penilaian Ujian.`,
    confirmText: 'Ya, Selesaikan Jadwal',
    confirmVariant: 'primary'
  })

  if (!confirmed) return

  isCompletingSchedule.value = true
  try {
    await examCenterApi.completeSchedule(targetId)
    toastStore.success('Jadwal Diselesaikan', `Pelaksanaan jadwal ${name} berhasil ditandai selesai.`)
    if (showScheduleModal.value) {
      scheduleForm.value.status = 'completed'
      showScheduleModal.value = false
    }
    await fetchEventData()
  } catch (err) {
    console.error('Gagal menyelesaikan jadwal:', err)
    toastStore.error('Gagal Menyelesaikan', err.response?.data?.message || 'Terjadi kesalahan sistem saat menyelesaikan jadwal.')
  } finally {
    isCompletingSchedule.value = false
  }
}

// -------------------------------------------------------------
// TAB: PLOTTING GURU PENGAWAS RUANGAN
// -------------------------------------------------------------
const proctorStats = computed(() => {
  const total = scheduleRooms.value.length
  const assigned = scheduleRooms.value.filter(sr => !!sr.proctor_teacher_id).length
  const unassigned = total - assigned
  const uniqueTeachers = new Set(scheduleRooms.value.map(sr => sr.proctor_teacher_id).filter(Boolean)).size
  return { total, assigned, unassigned, uniqueTeachers }
})

const filteredScheduleRooms = computed(() => {
  let list = scheduleRooms.value.filter(sr => {
    const q = proctorSearch.value.toLowerCase().trim()
    const matchSearch = !q ||
      sr.subject_name?.toLowerCase().includes(q) ||
      sr.subject_code?.toLowerCase().includes(q) ||
      sr.target_classes?.toLowerCase().includes(q) ||
      sr.room_name?.toLowerCase().includes(q) ||
      sr.room_code?.toLowerCase().includes(q) ||
      sr.session_name?.toLowerCase().includes(q) ||
      (sr.proctor_name && sr.proctor_name.toLowerCase().includes(q)) ||
      (sr.proctor_nip && sr.proctor_nip.toLowerCase().includes(q))

    const matchRoom = proctorRoomFilter.value === 'all' || sr.room_id === proctorRoomFilter.value
    const matchSession = proctorSessionFilter.value === 'all' || sr.session_id === proctorSessionFilter.value
    const matchClass = proctorClassFilter.value === 'all' ||
      (sr.target_classes && sr.target_classes.toLowerCase().includes(proctorClassFilter.value.toLowerCase()))

    return matchSearch && matchRoom && matchSession && matchClass
  })

  // Data yang tampil diurutkan berdasarkan tanggal ujian
  list.sort((a, b) => {
    const dateComp = (a.schedule_date || '').localeCompare(b.schedule_date || '')
    if (dateComp !== 0) return dateComp
    const timeComp = (a.start_time || '').localeCompare(b.start_time || '')
    if (timeComp !== 0) return timeComp
    return (a.room_name || '').localeCompare(b.room_name || '')
  })

  return list
})

const totalProctorPages = computed(() => {
  return Math.ceil(filteredScheduleRooms.value.length / proctorPageSize.value) || 1
})

const paginatedScheduleRooms = computed(() => {
  const start = (proctorCurrentPage.value - 1) * proctorPageSize.value
  return filteredScheduleRooms.value.slice(start, start + proctorPageSize.value)
})

const handleProctorSort = (col) => {
  if (proctorSortColumn.value === col) {
    proctorSortDirection.value = proctorSortDirection.value === 'asc' ? 'desc' : 'asc'
  } else {
    proctorSortColumn.value = col
    proctorSortDirection.value = 'asc'
  }
}

const isAllProctorsSelected = computed(() => {
  if (paginatedScheduleRooms.value.length === 0) return false
  return paginatedScheduleRooms.value.every(sr => selectedProctorRoomIds.value.includes(sr.id))
})

const toggleSelectAllProctors = () => {
  if (isAllProctorsSelected.value) {
    const pageIds = paginatedScheduleRooms.value.map(sr => sr.id)
    selectedProctorRoomIds.value = selectedProctorRoomIds.value.filter(id => !pageIds.includes(id))
  } else {
    paginatedScheduleRooms.value.forEach(sr => {
      if (!selectedProctorRoomIds.value.includes(sr.id)) {
        selectedProctorRoomIds.value.push(sr.id)
      }
    })
  }
}

const toggleSelectProctorRoom = (id) => {
  const idx = selectedProctorRoomIds.value.indexOf(id)
  if (idx > -1) {
    selectedProctorRoomIds.value.splice(idx, 1)
  } else {
    selectedProctorRoomIds.value.push(id)
  }
}

const openAssignProctorModal = (sr) => {
  assignProctorModalMode.value = 'single'
  targetScheduleRoom.value = sr
  selectedTeacherIdForModal.value = sr.proctor_teacher_id || ''
  showAssignProctorModal.value = true
}

const openBatchAssignProctorModal = () => {
  if (selectedProctorRoomIds.value.length === 0) {
    toastStore.warning('Pilih Ruangan', 'Pilih minimal satu ruangan untuk ditugaskan pengawas.')
    return
  }
  assignProctorModalMode.value = 'batch'
  targetScheduleRoom.value = null
  selectedTeacherIdForModal.value = ''
  showAssignProctorModal.value = true
}

const handleSaveProctorAssignment = async () => {
  isSavingProctor.value = true
  try {
    const teacherId = selectedTeacherIdForModal.value ? selectedTeacherIdForModal.value : null
    if (assignProctorModalMode.value === 'single' && targetScheduleRoom.value) {
      await examCenterApi.updateScheduleRoomProctor(targetScheduleRoom.value.id, teacherId)
      toastStore.success('Pengawas Disimpan', 'Penugasan guru pengawas berhasil diperbarui.')
    } else if (assignProctorModalMode.value === 'batch') {
      await examCenterApi.batchAssignProctors(selectedProctorRoomIds.value, teacherId)
      toastStore.success('Pengawas Disimpan', `${selectedProctorRoomIds.value.length} ruangan berhasil ditugaskan pengawas.`)
      selectedProctorRoomIds.value = []
    }
    showAssignProctorModal.value = false
    await fetchEventData()
  } catch (err) {
    console.error('Gagal menyimpan pengawas:', err)
    toastStore.error('Gagal Menyimpan', err.response?.data?.message || 'Terjadi kesalahan sistem saat menyimpan pengawas.')
  } finally {
    isSavingProctor.value = false
  }
}

const handleRemoveProctor = async (sr) => {
  const confirmed = await confirmStore.ask({
    title: 'Lepas Penugasan Pengawas',
    message: `Apakah Anda yakin ingin melepas pengawas "${sr.proctor_name}" dari ruang ${sr.room_name} (${sr.session_name})?`,
    confirmText: 'Lepas Pengawas',
    confirmVariant: 'danger'
  })
  if (!confirmed) return

  try {
    await examCenterApi.updateScheduleRoomProctor(sr.id, null)
    toastStore.success('Pengawas Dilepas', 'Penugasan pengawas berhasil dikosongkan.')
    await fetchEventData()
  } catch (err) {
    console.error('Gagal melepas pengawas:', err)
    toastStore.error('Gagal Melepas', err.response?.data?.message || 'Gagal melepas penugasan pengawas.')
  }
}

// Copy Token Helper
const copyTokenToClipboard = (token) => {
  navigator.clipboard.writeText(token)
  toastStore.info('Token Disalin', `Token ${token} telah disalin ke clipboard.`)
}
</script>

<template>
  <AdminLayout>
    <div class="space-y-5">

      <!-- Header & Aksi Utama Event -->
      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pb-2 border-b border-brand-border">
        <div>

          <h2 class="text-xl font-bold text-brand-dark">
            {{ eventDetail?.title || 'Memuat Event Ujian...' }}
          </h2>
          <p class="text-xs text-brand-muted mt-0.5">
            T.A. {{ eventDetail?.academic_year_name || '-' }} Semester {{ eventDetail?.semester_name || '-' }} : Periode {{ eventDetail?.start_date }} s.d. {{ eventDetail?.end_date }}
          </p>
        </div>

        <!-- Tombol Aksi Kanan Konsisten dengan ExamCenterView -->
        <div class="flex items-center gap-2">
          <router-link
            to="/admin/exam-center"
            class="inline-flex items-center gap-1.5 px-3 py-2 rounded-md border border-brand-border bg-white text-brand-dark hover:bg-brand-cream text-xs font-semibold transition-colors cursor-pointer"
          >
            <ArrowLeft class="w-3.5 h-3.5" />
          </router-link>

          <button
            v-if="activeDetailTab === 'schedules'"
            @click="openCreateScheduleModal"
            class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark transition-colors shadow-xs cursor-pointer"
          >
            <Plus class="w-3.5 h-3.5" />
            <span>Tambah Jadwal</span>
          </button>
        </div>
      </div>

      <!-- Ringkasan Statistik Cepat (4 KPI Cards Seragam) -->
      <div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Rombel Terdaftar</span>
            <Users class="w-4 h-4 text-brand-primary" />
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">{{ eventDetail?.target_classes?.length || 0 }}</p>
        </div>

        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Siswa Terplot</span>
            <Award class="w-4 h-4 text-emerald-600" />
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">{{ allocations.length }}</p>
        </div>

        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Jadwal Mapel</span>
            <BookOpen class="w-4 h-4 text-brand-primary" />
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">{{ schedules.length }}</p>
        </div>

        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Ruang Terpakai</span>
            <Building2 class="w-4 h-4 text-brand-goldDark" />
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">{{ uniqueRoomsCount }}</p>
        </div>
      </div>

      <!-- Tab Navigasi Sub-Fitur (Pill Button Style Identik) -->
      <div class="flex items-center gap-1.5 overflow-x-auto pb-1 border-b border-brand-border text-xs">
        <button
          @click="activeDetailTab = 'schedules'"
          :class="[
            'px-3 py-1.5 rounded-md transition-colors cursor-pointer shrink-0 font-semibold',
            activeDetailTab === 'schedules' ? 'bg-brand-primary text-white' : 'text-brand-muted hover:text-brand-dark hover:bg-brand-cream'
          ]"
        >
          Jadwal Mapel ({{ schedules.length }})
        </button>
        <button
          @click="activeDetailTab = 'allocations'"
          :class="[
            'px-3 py-1.5 rounded-md transition-colors cursor-pointer shrink-0 font-semibold flex items-center gap-1.5',
            activeDetailTab === 'allocations' ? 'bg-brand-primary text-white' : 'text-brand-muted hover:text-brand-dark hover:bg-brand-cream'
          ]"
        >
          <span>Plotting Siswa ({{ allocations.length }})</span>
          <span
            v-if="unallocatedStudents.length > 0"
            :class="activeDetailTab === 'allocations' ? 'bg-amber-400 text-stone-900' : 'bg-amber-100 text-amber-800'"
            class="px-1.5 py-0.2 rounded-full text-[10px] font-bold"
          >
            {{ unallocatedStudents.length }} antrean
          </span>
        </button>
        <button
          @click="activeDetailTab = 'proctors'"
          :class="[
            'px-3 py-1.5 rounded-md transition-colors cursor-pointer shrink-0 font-semibold flex items-center gap-1.5',
            activeDetailTab === 'proctors' ? 'bg-brand-primary text-white' : 'text-brand-muted hover:text-brand-dark hover:bg-brand-cream'
          ]"
        >
          <span>Plotting Pengawas ({{ scheduleRooms.length }})</span>
        </button>
      </div>

      <!-- ============================================================= -->
      <!-- TAB 1: JADWAL MATA PELAJARAN (EXAM SCHEDULES)                -->
      <!-- ============================================================= -->
      <div v-if="activeDetailTab === 'schedules'" class="bg-brand-surface rounded-lg border border-brand-border overflow-hidden shadow-xs">

        <!-- Toolbar Kontrol Jadwal: Baris, Filter, Pencarian, Mode View, Tombol Tambah -->
        <div class="p-3.5 border-b border-brand-border flex flex-col md:flex-row md:items-center justify-between gap-3 bg-brand-cream/30 text-xs">
          <div class="flex flex-wrap items-center gap-2.5">
            <!-- Pilihan Jumlah Baris -->
            <div class="flex items-center gap-1.5 text-brand-muted">
              <span>Baris:</span>
              <select
                v-model="schedulePageSize"
                @change="scheduleCurrentPage = 1"
                class="px-2 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
              >
                <option :value="5">5</option>
                <option :value="10">10</option>
                <option :value="25">25</option>
                <option :value="50">50</option>
              </select>
            </div>

            <!-- Filter Mata Pelajaran -->
            <div class="flex items-center gap-1.5 text-brand-muted">
              <span>Mapel:</span>
              <select
                v-model="scheduleSubjectFilter"
                @change="scheduleCurrentPage = 1"
                class="px-2 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none max-w-[140px] truncate"
              >
                <option value="all">Semua Mapel</option>
                <option v-for="sub in uniqueScheduleSubjects" :key="sub.id" :value="sub.id">
                  {{ sub.name }}
                </option>
              </select>
            </div>

            <!-- Filter Tanggal Pelaksanaan -->
            <div class="flex items-center gap-1.5 text-brand-muted">
              <span>Tanggal:</span>
              <select
                v-model="scheduleDateFilter"
                @change="scheduleCurrentPage = 1"
                class="px-2 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
              >
                <option value="all">Semua Tanggal</option>
                <option v-for="d in uniqueScheduleDates" :key="d" :value="d">
                  {{ d }}
                </option>
              </select>
            </div>

            <!-- Filter Rombel Sasaran -->
            <div class="flex items-center gap-1.5 text-brand-muted">
              <span>Rombel:</span>
              <select
                v-model="scheduleClassFilter"
                @change="scheduleCurrentPage = 1"
                class="px-2 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
              >
                <option value="all">Semua Rombel</option>
                <option v-for="c in uniqueScheduleClasses" :key="c" :value="c">
                  {{ c }}
                </option>
              </select>
            </div>
          </div>

          <div class="flex items-center gap-2">
            <!-- Pencarian Cepat -->
            <div class="relative w-full md:w-64">
              <span class="absolute inset-y-0 left-0 flex items-center pl-2.5 text-brand-muted pointer-events-none">
                <Search class="w-3.5 h-3.5" />
              </span>
              <input
                type="text"
                v-model="scheduleSearch"
                @input="scheduleCurrentPage = 1"
                placeholder="Cari mapel, kode, rombel..."
                class="w-full pl-8 pr-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none placeholder:text-brand-muted/70"
              />
            </div>

            <!-- Toggle View Mode: Tabel (Kiri) vs Kartu (Kanan) -->
            <div class="inline-flex rounded border border-brand-border bg-white p-0.5">
              <button
                @click="scheduleViewMode = 'table'"
                :class="scheduleViewMode === 'table' ? 'bg-brand-primary text-white' : 'text-brand-muted hover:text-brand-dark'"
                class="p-1 rounded text-xs transition-colors cursor-pointer"
                title="Tampilan Tabel"
              >
                <TableIcon class="w-3.5 h-3.5" />
              </button>
              <button
                @click="scheduleViewMode = 'cards'"
                :class="scheduleViewMode === 'cards' ? 'bg-brand-primary text-white' : 'text-brand-muted hover:text-brand-dark'"
                class="p-1 rounded text-xs transition-colors cursor-pointer"
                title="Tampilan Kartu"
              >
                <LayoutGrid class="w-3.5 h-3.5" />
              </button>
            </div>
          </div>
        </div>

        <!-- Empty Schedules State -->
        <div
          v-if="filteredSchedules.length === 0"
          class="p-10 text-center space-y-3"
        >
          <CalendarDays class="w-10 h-10 text-brand-muted/40 mx-auto" />
          <h3 class="text-sm font-bold text-brand-dark">
            {{ schedules.length === 0 ? 'Belum Ada Jadwal Mata Pelajaran' : 'Tidak Ada Jadwal yang Cocok' }}
          </h3>
          <p class="text-xs text-brand-muted max-w-md mx-auto">
            {{ schedules.length === 0 ? 'Tambahkan mata pelajaran ke dalam event ini (misal Bahasa Indonesia, Matematika, IPA) beserta tanggal dan bank soal yang ditautkan.' : 'Tidak ditemukan jadwal mata pelajaran yang sesuai dengan kriteria filter atau pencarian.' }}
          </p>
          <button
            v-if="schedules.length === 0"
            @click="openCreateScheduleModal"
            class="inline-flex items-center gap-1.5 px-3.5 py-2 text-xs font-semibold rounded-md bg-brand-primary text-white hover:bg-brand-primaryDark transition-colors shadow-xs cursor-pointer"
          >
            <Plus class="w-3.5 h-3.5" />
            <span>Buat Jadwal Mapel Pertama</span>
          </button>
        </div>

        <!-- TAMPILAN 1: TABEL RINGKAS (DEFAULT - TABLE VIEW) -->
        <div v-else-if="scheduleViewMode === 'table'" class="overflow-x-auto w-full">
          <table class="min-w-[760px] w-full text-left text-xs border-collapse">
            <thead class="bg-brand-cream/70 border-b border-brand-border text-brand-muted text-[11px] font-bold">
              <tr>
                <th @click="handleScheduleSort('subject_name')" class="p-3 cursor-pointer select-none hover:text-brand-dark transition-colors">
                  <div class="flex items-center gap-1 whitespace-nowrap">
                    <span>Mata Pelajaran</span>
                    <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                  </div>
                </th>
                <th @click="handleScheduleSort('exam_date')" class="p-3 cursor-pointer select-none hover:text-brand-dark transition-colors whitespace-nowrap">
                  <div class="flex items-center gap-1">
                    <span>Tanggal Pelaksanaan</span>
                    <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                  </div>
                </th>
                <th @click="handleScheduleSort('duration_minutes')" class="p-3 cursor-pointer select-none hover:text-brand-dark transition-colors whitespace-nowrap">
                  <div class="flex items-center gap-1">
                    <span>Durasi Pengerjaan</span>
                    <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                  </div>
                </th>
                <th class="p-3 whitespace-nowrap">Rombel Sasaran</th>
                <th class="p-3 whitespace-nowrap">Bank Soal Guru</th>
                <th class="p-3 text-center whitespace-nowrap">Status</th>
                <th class="p-3 text-right whitespace-nowrap">Aksi</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-brand-border">
              <tr v-if="paginatedSchedules.length === 0">
                <td colspan="7" class="p-8 text-center text-brand-muted">
                  Tidak ada jadwal ujian yang cocok dengan kriteria filter atau pencarian.
                </td>
              </tr>
              <tr
                v-for="sc in paginatedSchedules"
                :key="sc.id"
                class="hover:bg-brand-cream/30 transition-colors"
              >
                <!-- Kolom Mapel -->
                <td class="p-3">
                  <span class="font-bold text-brand-dark block text-xs">{{ sc.subject_name }}</span>
                  <span class="text-[10px] text-brand-muted font-mono block">{{ sc.subject_code }}</span>
                </td>

                <!-- Kolom Tanggal -->
                <td class="p-3 whitespace-nowrap font-medium text-brand-dark">
                  {{ sc.exam_date }}
                </td>

                <!-- Kolom Durasi -->
                <td class="p-3 whitespace-nowrap">
                  <span class="text-brand-dark font-medium block">{{ sc.duration_minutes }} menit</span>
                  <span class="text-[10px] text-brand-muted block">
                    Min. {{ sc.min_duration_minutes || 35 }} mnt (Kunci submit)
                  </span>
                </td>

                <!-- Kolom Rombel -->
                <td class="p-3">
                  <div class="flex flex-wrap gap-1 max-w-xs">
                    <span
                      v-for="cn in (sc.target_class_names || [])"
                      :key="cn"
                      class="px-1.5 py-0.5 rounded text-[10px] font-semibold bg-brand-cream border border-brand-border text-brand-dark"
                    >
                      {{ cn }}
                    </span>
                    <span v-if="!sc.target_class_names || sc.target_class_names.length === 0" class="text-[11px] text-brand-muted italic">
                      Semua Rombel
                    </span>
                  </div>
                </td>

                <!-- Kolom Bank Soal -->
                <td class="p-3">
                  <span class="font-medium text-brand-dark block truncate max-w-xs">{{ sc.bank_soal_title || '-' }}</span>
                  <span v-if="sc.bank_soal_id" class="text-[10px] text-brand-muted block">
                    {{ sc.bank_soal_total_questions ?? 0 }} butir soal
                  </span>
                </td>

                <!-- Kolom Status -->
                <td class="p-3 text-center whitespace-nowrap">
                  <div class="inline-flex flex-col items-center gap-1">
                    <span
                      class="px-2 py-0.5 rounded text-[10px] font-semibold border uppercase"
                      :class="formatScheduleStatusBadge(sc.status).class"
                    >
                      {{ formatScheduleStatusBadge(sc.status).label }}
                    </span>
                    <span
                      v-if="sc.status === 'completed'"
                      class="px-1.5 py-0.2 rounded text-[9px] font-medium border"
                      :class="sc.is_grades_recapitulated ? 'bg-emerald-50 text-emerald-700 border-emerald-200' : 'bg-amber-50 text-amber-700 border-amber-200'"
                    >
                      {{ sc.is_grades_recapitulated ? 'Nilai Ter-rekap' : 'Belum Rekap Nilai' }}
                    </span>
                  </div>
                </td>

                <!-- Kolom Aksi -->
                <td class="p-3 text-right whitespace-nowrap">
                  <div class="inline-flex items-center justify-end gap-1">
                    <button
                      v-if="sc.status !== 'completed'"
                      @click="handleCompleteSchedule(sc.id, sc.subject_name)"
                      class="p-1.5 rounded hover:bg-emerald-50 text-emerald-700 hover:text-emerald-800 transition-colors cursor-pointer"
                      title="Selesaikan Jadwal Ujian Ini"
                    >
                      <CheckCircle2 class="w-3.5 h-3.5" />
                    </button>
                    <button
                      @click="openEditScheduleModal(sc)"
                      class="p-1.5 rounded hover:bg-brand-cream text-brand-muted hover:text-brand-dark transition-colors cursor-pointer"
                      title="Ubah Jadwal"
                    >
                      <Edit3 class="w-3.5 h-3.5" />
                    </button>
                    <button
                      @click="handleDeleteSchedule(sc)"
                      :class="[
                        'p-1.5 rounded transition-colors cursor-pointer',
                        isScheduleBlockedFromDelete(sc)
                          ? 'text-brand-muted/40 hover:bg-slate-100 cursor-not-allowed'
                          : 'text-red-600 hover:bg-red-50'
                      ]"
                      :title="
                        isScheduleOngoing(sc)
                          ? 'Ujian sedang berlangsung, jadwal tidak dapat dihapus'
                          : (sc.status === 'completed' && !sc.is_grades_recapitulated)
                            ? 'Wajib melakukan rekap nilai di menu Penilaian sebelum jadwal dapat dihapus'
                            : 'Hapus Jadwal'
                      "
                    >
                      <Trash2 class="w-3.5 h-3.5" />
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- TAMPILAN 2: GRID KARTU JADWAL MAPEL -->
        <div v-else class="p-4 grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
          <div
            v-if="paginatedSchedules.length === 0"
            class="col-span-full py-12 text-center text-xs text-brand-muted"
          >
            Tidak ada jadwal ujian yang cocok dengan kriteria filter atau pencarian.
          </div>

          <div
            v-for="sc in paginatedSchedules"
            :key="sc.id"
            class="bg-white rounded-lg border border-brand-border p-4 flex flex-col justify-between hover:shadow-md transition-shadow"
          >
            <div>
              <!-- Header Kartu: Kode Mapel & Status Badge -->
              <div class="flex items-start justify-between gap-2 mb-2">
                <span class="px-2 py-0.5 rounded bg-brand-sand text-brand-dark font-mono font-semibold text-[10px] border border-brand-border uppercase">
                  {{ sc.subject_code }}
                </span>
                <div class="flex flex-col items-end gap-1">
                  <span
                    class="px-2 py-0.5 rounded text-[10px] font-semibold border uppercase"
                    :class="formatScheduleStatusBadge(sc.status).class"
                  >
                    {{ formatScheduleStatusBadge(sc.status).label }}
                  </span>
                  <span
                    v-if="sc.status === 'completed'"
                    class="px-1.5 py-0.2 rounded text-[9px] font-medium border"
                    :class="sc.is_grades_recapitulated ? 'bg-emerald-50 text-emerald-700 border-emerald-200' : 'bg-amber-50 text-amber-700 border-amber-200'"
                  >
                    {{ sc.is_grades_recapitulated ? 'Nilai Ter-rekap' : 'Belum Rekap Nilai' }}
                  </span>
                </div>
              </div>

              <!-- Judul Mata Pelajaran & Info Bank Soal -->
              <h4 class="font-bold text-sm text-brand-dark line-clamp-1" :title="sc.subject_name">
                {{ sc.subject_name }}
              </h4>
              <p class="text-[11px] text-brand-muted mt-0.5 truncate" :title="sc.bank_soal_title || 'Belum ditautkan ke bank soal'">
                <span class="font-medium">Bank Soal:</span> {{ sc.bank_soal_title ? `${sc.bank_soal_title} (${sc.bank_soal_total_questions || 0} butir)` : 'Belum ditautkan' }}
              </p>

              <!-- Meta Spesifikasi Jadwal -->
              <div class="mt-3.5 pt-3 border-t border-brand-border/60 space-y-1.5 text-xs">
                <div class="flex items-center justify-between text-brand-muted">
                  <span>Tanggal Ujian:</span>
                  <span class="font-medium text-brand-dark flex items-center gap-1">
                    <CalendarDays class="w-3.5 h-3.5 text-brand-muted" />
                    {{ sc.exam_date }}
                  </span>
                </div>
                <div class="flex items-center justify-between text-brand-muted">
                  <span>Durasi Pengerjaan:</span>
                  <span class="font-bold text-brand-dark">
                    {{ sc.duration_minutes }} Menit
                    <span v-if="sc.min_duration_minutes" class="text-[11px] font-normal text-brand-muted">
                      (Min. {{ sc.min_duration_minutes }} mnt)
                    </span>
                  </span>
                </div>
                <div class="flex items-center justify-between text-brand-muted">
                  <span>Ruang Lab Terkait:</span>
                  <span class="font-medium text-brand-dark">{{ sc.rooms_assigned_count || 0 }} Lab Sesi</span>
                </div>
                <div class="flex items-start justify-between text-brand-muted gap-2">
                  <span class="shrink-0">Rombel Peserta:</span>
                  <div class="flex flex-wrap justify-end gap-1 max-w-[65%]">
                    <span
                      v-for="cn in (sc.target_class_names || [])"
                      :key="cn"
                      class="px-1.5 py-0.2 rounded text-[10px] font-semibold bg-brand-cream border border-brand-border text-brand-dark"
                    >
                      {{ cn }}
                    </span>
                    <span v-if="!sc.target_class_names || sc.target_class_names.length === 0" class="text-[11px] text-brand-muted italic">
                      Semua Rombel
                    </span>
                  </div>
                </div>
              </div>
            </div>

            <!-- Aksi Kartu -->
            <div class="mt-4 pt-3 border-t border-brand-border flex items-center justify-between">
              <span class="text-[11px] text-brand-muted">
                {{ sc.target_classes ? sc.target_classes.split(',').length : 0 }} Rombel Terdaftar
              </span>
              <div class="flex items-center gap-1">
                <button
                  v-if="sc.status !== 'completed'"
                  @click="handleCompleteSchedule(sc.id, sc.subject_name)"
                  class="p-1.5 rounded hover:bg-emerald-50 text-emerald-700 hover:text-emerald-800 transition-colors cursor-pointer"
                  title="Selesaikan Jadwal Ujian Ini"
                >
                  <CheckCircle2 class="w-3.5 h-3.5" />
                </button>
                <button
                  @click="openEditScheduleModal(sc)"
                  class="p-1.5 rounded hover:bg-brand-cream text-brand-muted hover:text-brand-dark transition-colors cursor-pointer"
                  title="Ubah Jadwal"
                >
                  <Edit3 class="w-3.5 h-3.5" />
                </button>
                <button
                  @click="handleDeleteSchedule(sc)"
                  :class="[
                    'p-1.5 rounded transition-colors cursor-pointer',
                    isScheduleBlockedFromDelete(sc)
                      ? 'text-brand-muted/40 hover:bg-slate-100 cursor-not-allowed'
                      : 'text-red-600 hover:bg-red-50'
                  ]"
                  :title="
                    isScheduleOngoing(sc)
                      ? 'Ujian sedang berlangsung, jadwal tidak dapat dihapus'
                      : (sc.status === 'completed' && !sc.is_grades_recapitulated)
                        ? 'Wajib melakukan rekap nilai di menu Penilaian sebelum jadwal dapat dihapus'
                        : 'Hapus Jadwal'
                  "
                >
                  <Trash2 class="w-3.5 h-3.5" />
                </button>
              </div>
            </div>
          </div>
        </div>

        <!-- Footer Pagination Jadwal Mapel -->
        <div class="p-3.5 border-t border-brand-border bg-brand-cream/30 flex flex-col sm:flex-row items-center justify-between gap-2 text-xs">
          <p class="text-brand-muted">
            Menampilkan {{ filteredSchedules.length === 0 ? 0 : (scheduleCurrentPage - 1) * schedulePageSize + 1 }}
            sampai {{ Math.min(scheduleCurrentPage * schedulePageSize, filteredSchedules.length) }}
            dari {{ filteredSchedules.length }} jadwal mapel
          </p>
          <div class="flex items-center gap-1">
            <button
              @click="scheduleCurrentPage--"
              :disabled="scheduleCurrentPage === 1"
              class="px-2.5 py-1 rounded border border-brand-border bg-white text-brand-muted hover:text-brand-dark disabled:opacity-40 cursor-pointer"
            >
              Sebelumnya
            </button>
            <template v-for="p in totalSchedulePages" :key="p">
              <button
                @click="scheduleCurrentPage = p"
                class="px-2.5 py-1 rounded cursor-pointer transition-colors"
                :class="p === scheduleCurrentPage ? 'bg-brand-primary text-white font-bold' : 'border border-brand-border bg-white text-brand-dark hover:bg-brand-cream'"
              >
                {{ p }}
              </button>
            </template>
            <button
              @click="scheduleCurrentPage++"
              :disabled="scheduleCurrentPage >= totalSchedulePages"
              class="px-2.5 py-1 rounded border border-brand-border bg-white text-brand-dark hover:bg-brand-cream disabled:opacity-40 cursor-pointer"
            >
              Selanjutnya
            </button>
          </div>
        </div>

      </div>

      <!-- ============================================================= -->
      <!-- TAB 2: PLOTTING KURSI SISWA (ALLOCATIONS)                   -->
      <!-- ============================================================= -->
      <div v-if="activeDetailTab === 'allocations'" class="bg-brand-surface rounded-lg border border-brand-border overflow-hidden shadow-xs">

        <!-- Sub-Navigasi Tab Alokasi: Meja Terplot vs Antrean Belum Terplot -->
        <div class="p-3 border-b border-brand-border bg-brand-cream/40 flex flex-col sm:flex-row sm:items-center justify-between gap-3 text-xs">
          <div class="inline-flex rounded-md border border-brand-border bg-white p-0.5">
            <button
              @click="allocationSubTab = 'allocated'"
              :class="allocationSubTab === 'allocated' ? 'bg-brand-primary text-white font-semibold' : 'text-brand-muted hover:text-brand-dark'"
              class="px-3 py-1.5 rounded text-xs transition-colors cursor-pointer flex items-center gap-1.5"
            >
              <Award class="w-3.5 h-3.5" />
              <span>Daftar Meja Terplot ({{ allocations.length }})</span>
            </button>
            <button
              @click="allocationSubTab = 'unallocated'"
              :class="allocationSubTab === 'unallocated' ? 'bg-brand-primary text-white font-semibold' : 'text-brand-muted hover:text-brand-dark'"
              class="px-3 py-1.5 rounded text-xs transition-colors cursor-pointer flex items-center gap-1.5"
            >
              <UserX class="w-3.5 h-3.5" />
              <span>Antrean Belum Terplot</span>
              <span
                v-if="unallocatedStudents.length > 0"
                :class="allocationSubTab === 'unallocated' ? 'bg-white/20 text-white' : 'bg-amber-100 text-amber-800'"
                class="px-1.5 py-0.2 rounded-full text-[10px] font-bold"
              >
                {{ unallocatedStudents.length }}
              </span>
            </button>
          </div>

          <div class="flex items-center gap-2">
            <button
              v-if="allocationSubTab === 'unallocated' && selectedUnallocatedIds.length > 0"
              @click="openManualAllocateModal"
              class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark transition-colors shadow-xs cursor-pointer"
            >
              <Plus class="w-3.5 h-3.5" />
              <span>Plot Terpilih ({{ selectedUnallocatedIds.length }})</span>
            </button>
            <button
              v-if="allocationSubTab === 'allocated' && allocations.length > 0"
              @click="handleClearAllocations"
              class="inline-flex items-center gap-1 px-2.5 py-1.5 text-xs font-semibold rounded border border-red-200 text-red-600 hover:bg-red-50 transition-colors cursor-pointer"
              title="Reset Seluruh Alokasi Meja"
            >
              <RotateCcw class="w-3.5 h-3.5" />
              <span>Reset Semua Meja</span>
            </button>
          </div>
        </div>

        <!-- ============================================================= -->
        <!-- SUB-TAB 1: DAFTAR MEJA TERPLOT                                -->
        <!-- ============================================================= -->
        <div v-if="allocationSubTab === 'allocated'">
          <!-- Toolbar Kontrol Alokasi: Baris, Filter Ruang & Sesi, Pencarian, Mode View, Aksi -->
          <div class="p-3.5 border-b border-brand-border flex flex-col md:flex-row md:items-center justify-between gap-3 bg-brand-cream/30 text-xs">
            <div class="flex flex-wrap items-center gap-3">
              <!-- Pilihan Jumlah Baris -->
              <div class="flex items-center gap-1.5 text-brand-muted">
                <span>Baris:</span>
                <select
                  v-model="perPage"
                  @change="currentPage = 1"
                  class="px-2 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
                >
                  <option :value="15">15</option>
                  <option :value="30">30</option>
                  <option :value="50">50</option>
                  <option :value="100">100</option>
                </select>
              </div>

              <!-- Filter Ruangan -->
              <div class="flex items-center gap-1.5 text-brand-muted">
                <span>Ruang:</span>
                <select
                  v-model="filterRoom"
                  @change="currentPage = 1"
                  class="px-2 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none cursor-pointer"
                >
                  <option value="all">Semua Ruangan</option>
                  <option v-for="r in rooms" :key="r.id" :value="r.id">{{ r.name }} ({{ r.room_code }})</option>
                </select>
              </div>

              <!-- Filter Sesi -->
              <div class="flex items-center gap-1.5 text-brand-muted">
                <span>Sesi:</span>
                <select
                  v-model="filterSession"
                  @change="currentPage = 1"
                  class="px-2 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none cursor-pointer"
                >
                  <option value="all">Semua Sesi</option>
                  <option v-for="s in sessions" :key="s.id" :value="s.id">{{ s.name }}</option>
                </select>
              </div>
            </div>

            <div class="flex items-center gap-2">
              <!-- Pencarian Cepat -->
              <div class="relative w-full md:w-64">
                <span class="absolute inset-y-0 left-0 flex items-center pl-2.5 text-brand-muted pointer-events-none">
                  <Search class="w-3.5 h-3.5" />
                </span>
                <input
                  v-model="searchQuery"
                  @input="currentPage = 1"
                  type="text"
                  placeholder="Cari siswa, NISN, rombel..."
                  class="w-full pl-8 pr-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none placeholder:text-brand-muted/70"
                />
              </div>

              <!-- View Mode Toggle: Tabel (Kiri) vs Denah Meja (Kanan) -->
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
                  @click="viewMode = 'grid'"
                  :class="viewMode === 'grid' ? 'bg-brand-primary text-white' : 'text-brand-muted hover:text-brand-dark'"
                  class="p-1 rounded text-xs transition-colors cursor-pointer"
                  title="Tampilan Denah Meja"
                >
                  <LayoutGrid class="w-3.5 h-3.5" />
                </button>
              </div>
            </div>
          </div>

          <!-- Info Banner Alokasi Meja Siswa -->
          <div class="px-3.5 py-2.5 bg-brand-cream/50 border-b border-brand-border flex flex-col sm:flex-row sm:items-center justify-between gap-2 text-xs text-brand-muted">
            <div class="flex items-center gap-2">
              <AlertCircle class="w-3.5 h-3.5 text-brand-muted shrink-0" />
              <span>
                Nomor meja dan ruangan ujian berlaku <strong>tetap selama sepekan</strong> untuk seluruh mata pelajaran di event ini.
              </span>
            </div>
            <span class="text-xs font-medium text-brand-dark shrink-0">
              Total Terplot: <strong>{{ allocations.length }} Siswa</strong>
            </span>
          </div>

          <!-- Empty State Alokasi -->
          <div
            v-if="allocations.length === 0"
            class="p-10 text-center space-y-3"
          >
            <div class="w-12 h-12 rounded-full bg-brand-cream flex items-center justify-center mx-auto text-brand-muted">
              <LayoutGrid class="w-6 h-6" />
            </div>
            <h3 class="text-sm font-bold text-brand-dark">Belum Ada Meja yang Dialokasikan</h3>
            <p class="text-xs text-brand-muted max-w-md mx-auto">
              Silakan buka tab Antrean Belum Terplot untuk menempatkan peserta ujian ke ruangan laboratorium dan sesi waktu pelaksanaan.
            </p>
            <div class="flex items-center justify-center gap-2 pt-1">
              <button
                v-if="unallocatedStudents.length > 0"
                @click="allocationSubTab = 'unallocated'"
                class="inline-flex items-center gap-1.5 px-4 py-2 text-xs font-semibold rounded-md bg-brand-primary text-white hover:bg-brand-primaryDark transition-colors shadow-xs cursor-pointer"
              >
                <Users class="w-3.5 h-3.5" />
                <span>Buka Antrean Siswa ({{ unallocatedStudents.length }})</span>
              </button>
            </div>
          </div>

          <!-- TAMPILAN 1: TABEL ALOKASI PESERTA -->
          <div v-else-if="viewMode === 'table'" class="overflow-x-auto w-full">
            <table class="min-w-[760px] w-full text-left text-xs border-collapse">
              <thead class="bg-brand-cream/70 border-b border-brand-border text-brand-muted text-[11px] font-bold">
                <tr>
                  <th class="p-3 text-center cursor-pointer select-none hover:text-brand-dark transition-colors" @click="handleSort('seat_number')">
                    <div class="flex items-center justify-center gap-1 whitespace-nowrap">
                      <span>No. Meja</span>
                      <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                    </div>
                  </th>
                  <th class="p-3 cursor-pointer select-none hover:text-brand-dark transition-colors" @click="handleSort('student_name')">
                    <div class="flex items-center gap-1 whitespace-nowrap">
                      <span>Nama Peserta Ujian</span>
                      <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                    </div>
                  </th>
                  <th class="p-3 whitespace-nowrap">NISN / No. Induk</th>
                  <th class="p-3 whitespace-nowrap">Rombel Asal</th>
                  <th class="p-3 whitespace-nowrap">Ruangan Ujian</th>
                  <th class="p-3 whitespace-nowrap">Sesi Waktu</th>
                  <th class="p-3 text-right whitespace-nowrap">Aksi</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-brand-border">
                <tr v-if="paginatedAllocations.length === 0">
                  <td colspan="7" class="p-8 text-center text-brand-muted">
                    Tidak ada peserta ujian yang cocok dengan kriteria filter atau pencarian.
                  </td>
                </tr>
                <tr
                  v-for="item in paginatedAllocations"
                  :key="item.id"
                  class="hover:bg-brand-cream/30 transition-colors"
                >
                  <td class="p-3 text-center whitespace-nowrap">
                    <span class="inline-flex items-center justify-center px-2 py-0.5 rounded font-mono font-bold text-xs bg-brand-sand text-brand-dark border border-brand-border">
                      #{{ item.seat_number }}
                    </span>
                  </td>
                  <td class="p-3">
                    <span class="font-bold text-brand-dark text-xs block">{{ item.student_name }}</span>
                    <span class="text-[10px] text-brand-muted font-mono block">@{{ item.student_username }}</span>
                  </td>
                  <td class="p-3 whitespace-nowrap font-mono text-brand-dark text-xs">
                    {{ item.student_nisn || '-' }}
                  </td>
                  <td class="p-3 whitespace-nowrap">
                    <span class="px-2 py-0.5 rounded font-semibold text-[11px] bg-brand-cream border border-brand-border text-brand-dark">
                      {{ item.student_class }}
                    </span>
                  </td>
                  <td class="p-3 whitespace-nowrap">
                    <span class="font-semibold text-brand-dark block text-xs">{{ item.room_name }}</span>
                    <span class="text-[10px] text-brand-muted font-mono block">{{ item.room_code }}</span>
                  </td>
                  <td class="p-3 whitespace-nowrap">
                    <span class="font-semibold text-brand-dark block text-xs">{{ item.session_name }}</span>
                    <span class="text-[10px] text-brand-muted block">{{ item.start_time }} - {{ item.end_time }} WIB</span>
                  </td>
                  <td class="p-3 text-right whitespace-nowrap">
                    <div class="flex items-center justify-end gap-1">
                      <button
                        @click="openEditAllocationModal(item)"
                        class="p-1.5 rounded hover:bg-brand-cream text-brand-muted hover:text-brand-dark transition-colors cursor-pointer"
                        title="Ubah Ruangan / Sesi / Meja"
                      >
                        <Edit3 class="w-3.5 h-3.5" />
                      </button>
                      <button
                        @click="handleDeleteAllocation(item)"
                        class="p-1.5 rounded hover:bg-red-50 text-brand-muted hover:text-red-600 transition-colors cursor-pointer"
                        title="Lepas Alokasi (Kembalikan ke Antrean)"
                      >
                        <UserX class="w-3.5 h-3.5" />
                      </button>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <!-- TAMPILAN 2: GRID DENAH MEJA -->
          <div v-else class="p-4 grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 gap-3 bg-brand-cream/10">
            <div
              v-for="item in paginatedAllocations"
              :key="item.id"
              class="bg-white border border-brand-border rounded-lg p-3 flex flex-col justify-between shadow-2xs hover:border-brand-primary transition-colors space-y-2"
            >
              <div class="flex items-center justify-between">
                <span class="px-2 py-0.5 rounded font-mono font-bold text-xs bg-brand-sand text-brand-dark border border-brand-border">
                  #{{ item.seat_number }}
                </span>
                <span class="text-[10px] px-1.5 py-0.5 rounded bg-brand-cream font-semibold border border-brand-border text-brand-dark">
                  {{ item.student_class }}
                </span>
              </div>

              <div>
                <div class="font-bold text-brand-dark text-xs truncate" :title="item.student_name">
                  {{ item.student_name }}
                </div>
                <div class="text-[11px] text-brand-muted font-mono truncate">
                  {{ item.student_nisn || '-' }}
                </div>
              </div>

              <div class="pt-2 border-t border-brand-border text-[10px] text-brand-muted flex items-center justify-between">
                <span>{{ item.room_code }}</span>
                <span>{{ item.session_name }}</span>
              </div>

              <!-- Card Action Buttons -->
              <div class="flex items-center justify-end gap-1 pt-1 border-t border-brand-border/40">
                <button
                  @click="openEditAllocationModal(item)"
                  class="px-2 py-0.5 rounded text-[10px] font-semibold border border-brand-border hover:bg-brand-cream text-brand-dark transition-colors cursor-pointer"
                >
                  Edit Meja
                </button>
                <button
                  @click="handleDeleteAllocation(item)"
                  class="px-2 py-0.5 rounded text-[10px] font-semibold text-red-600 hover:bg-red-50 border border-red-200 transition-colors cursor-pointer"
                  title="Kembalikan ke antrean"
                >
                  Lepas
                </button>
              </div>
            </div>
          </div>

          <!-- Footer Pagination Alokasi Terplot -->
          <div
            v-if="allocations.length > 0"
            class="p-3.5 border-t border-brand-border bg-brand-cream/30 flex flex-col sm:flex-row items-center justify-between gap-2 text-xs"
          >
            <p class="text-brand-muted">
              Menampilkan {{ filteredAllocations.length === 0 ? 0 : (currentPage - 1) * perPage + 1 }}
              sampai {{ Math.min(currentPage * perPage, filteredAllocations.length) }}
              dari {{ filteredAllocations.length }} alokasi peserta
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
                  v-if="p === 1 || p === totalPages || (p >= currentPage - 2 && p <= currentPage + 2)"
                  @click="currentPage = p"
                  class="px-2.5 py-1 rounded cursor-pointer transition-colors"
                  :class="p === currentPage ? 'bg-brand-primary text-white font-bold' : 'border border-brand-border bg-white text-brand-dark hover:bg-brand-cream'"
                >
                  {{ p }}
                </button>
                <span
                  v-else-if="p === currentPage - 3 || p === currentPage + 3"
                  class="px-1 text-brand-muted select-none"
                >
                  ...
                </span>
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

        <!-- ============================================================= -->
        <!-- SUB-TAB 2: ANTREAN SISWA BELUM TERPLOT                        -->
        <!-- ============================================================= -->
        <div v-else-if="allocationSubTab === 'unallocated'">
          <!-- Toolbar Antrean: Baris, Filter Rombel, Pencarian, Aksi Massal -->
          <div class="p-3.5 border-b border-brand-border flex flex-col md:flex-row md:items-center justify-between gap-3 bg-brand-cream/30 text-xs">
            <div class="flex flex-wrap items-center gap-3">
              <!-- Pilihan Jumlah Baris -->
              <div class="flex items-center gap-1.5 text-brand-muted">
                <span>Baris:</span>
                <select
                  v-model="unallocatedPageSize"
                  @change="unallocatedCurrentPage = 1"
                  class="px-2 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
                >
                  <option :value="15">15</option>
                  <option :value="30">30</option>
                  <option :value="50">50</option>
                  <option :value="100">100</option>
                </select>
              </div>

              <!-- Filter Rombel -->
              <div class="flex items-center gap-1.5 text-brand-muted">
                <span>Rombel:</span>
                <select
                  v-model="unallocatedClassFilter"
                  @change="unallocatedCurrentPage = 1"
                  class="px-2 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none cursor-pointer"
                >
                  <option value="all">Semua Rombel</option>
                  <option
                    v-for="c in (eventDetail?.target_classes || [])"
                    :key="c.id"
                    :value="c.id"
                  >
                    {{ c.name }} (Tingkat {{ c.grade_level }})
                  </option>
                </select>
              </div>
            </div>

            <div class="flex items-center gap-2">
              <!-- Pencarian Cepat -->
              <div class="relative w-full md:w-64">
                <span class="absolute inset-y-0 left-0 flex items-center pl-2.5 text-brand-muted pointer-events-none">
                  <Search class="w-3.5 h-3.5" />
                </span>
                <input
                  v-model="unallocatedSearch"
                  @input="unallocatedCurrentPage = 1"
                  type="text"
                  placeholder="Cari siswa, NISN, rombel..."
                  class="w-full pl-8 pr-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none placeholder:text-brand-muted/70"
                />
              </div>
            </div>
          </div>

          <!-- Info Antrean -->
          <div class="px-3.5 py-2.5 bg-amber-50/70 border-b border-amber-200/60 flex flex-col sm:flex-row sm:items-center justify-between gap-2 text-xs text-amber-900">
            <div class="flex items-center gap-2">
              <AlertCircle class="w-3.5 h-3.5 text-amber-700 shrink-0" />
              <span>
                Siswa berikut terdaftar di event ini namun <strong>belum memiliki nomor meja dan ruangan ujian</strong>. Centang siswa lalu klik <strong>Plot Siswa Terpilih</strong> untuk menempatkan ke laboratorium yang dikehendaki.
              </span>
            </div>
            <span class="text-xs font-bold text-amber-800 shrink-0">
              Antrean: {{ unallocatedStudents.length }} Siswa
            </span>
          </div>

          <!-- Empty State: Seluruh Siswa Sudah Terplot -->
          <div
            v-if="unallocatedStudents.length === 0"
            class="p-12 text-center space-y-3"
          >
            <div class="w-12 h-12 rounded-full bg-emerald-100 text-emerald-700 flex items-center justify-center mx-auto">
              <CheckCircle2 class="w-6 h-6" />
            </div>
            <h3 class="text-sm font-bold text-brand-dark">Semua Siswa Telah Terplot!</h3>
            <p class="text-xs text-brand-muted max-w-md mx-auto">
              Seluruh siswa aktif dari rombel yang terdaftar di event ini telah memiliki nomor meja dan ruangan ujian masing-masing.
            </p>
            <button
              @click="allocationSubTab = 'allocated'"
              class="inline-flex items-center gap-1.5 px-3.5 py-1.5 text-xs font-semibold rounded-md border border-brand-border bg-white text-brand-dark hover:bg-brand-cream transition-colors cursor-pointer"
            >
              <Award class="w-3.5 h-3.5 text-brand-primary" />
              <span>Lihat Daftar Meja Terplot</span>
            </button>
          </div>

          <!-- Empty State: Filter Tidak Menemukan Hasil -->
          <div
            v-else-if="filteredUnallocatedStudents.length === 0"
            class="p-10 text-center space-y-2 text-xs text-brand-muted"
          >
            <UserX class="w-8 h-8 mx-auto opacity-40 text-brand-dark" />
            <p class="font-semibold text-brand-dark">Tidak Ditemukan Siswa yang Cocok</p>
            <p>Tidak ada siswa dalam antrean yang sesuai dengan kata kunci pencarian atau rombel yang dipilih.</p>
          </div>

          <!-- Tabel Antrean Siswa Belum Terplot -->
          <div v-else class="overflow-x-auto w-full">
            <table class="min-w-[760px] w-full text-left text-xs border-collapse">
              <thead class="bg-brand-cream/70 border-b border-brand-border text-brand-muted text-[11px] font-bold">
                <tr>
                  <th class="p-3 w-10 text-center">
                    <input
                      type="checkbox"
                      :checked="filteredUnallocatedStudents.length > 0 && selectedUnallocatedIds.length === filteredUnallocatedStudents.length"
                      @change="toggleSelectAllUnallocated"
                      class="rounded text-brand-primary focus:ring-1 focus:ring-brand-primary cursor-pointer"
                    />
                  </th>
                  <th class="p-3 w-12 text-center">No</th>
                  <th class="p-3">Nama Peserta Ujian</th>
                  <th class="p-3 whitespace-nowrap">NISN / No. Induk</th>
                  <th class="p-3 whitespace-nowrap">Rombel Asal</th>
                  <th class="p-3 text-center whitespace-nowrap">Status Plotting</th>
                  <th class="p-3 text-right whitespace-nowrap">Aksi Langsung</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-brand-border">
                <tr
                  v-for="(stu, idx) in paginatedUnallocatedStudents"
                  :key="stu.student_id"
                  class="hover:bg-brand-cream/30 transition-colors"
                >
                  <td class="p-3 text-center">
                    <input
                      type="checkbox"
                      :checked="selectedUnallocatedIds.includes(stu.student_id)"
                      @change="toggleSelectUnallocated(stu.student_id)"
                      class="rounded text-brand-primary focus:ring-1 focus:ring-brand-primary cursor-pointer"
                    />
                  </td>
                  <td class="p-3 text-center text-brand-muted font-mono text-[11px]">
                    {{ (unallocatedCurrentPage - 1) * unallocatedPageSize + idx + 1 }}
                  </td>
                  <td class="p-3">
                    <span class="font-bold text-brand-dark text-xs block">{{ stu.student_name }}</span>
                    <span class="text-[10px] text-brand-muted font-mono block">@{{ stu.student_username }}</span>
                  </td>
                  <td class="p-3 whitespace-nowrap font-mono text-brand-dark text-xs">
                    {{ stu.student_nisn || '-' }}
                  </td>
                  <td class="p-3 whitespace-nowrap">
                    <span class="px-2 py-0.5 rounded font-semibold text-[11px] bg-brand-cream border border-brand-border text-brand-dark">
                      {{ stu.class_name }}
                    </span>
                  </td>
                  <td class="p-3 text-center whitespace-nowrap">
                    <span class="px-2 py-0.5 rounded-full text-[10px] font-semibold bg-amber-100 text-amber-800 border border-amber-200">
                      Belum Terplot
                    </span>
                  </td>
                  <td class="p-3 text-right whitespace-nowrap">
                    <button
                      @click="openManualAllocateForSingle(stu)"
                      class="inline-flex items-center gap-1 px-2.5 py-1 text-xs font-semibold rounded bg-brand-primary text-white hover:bg-brand-primaryDark transition-colors shadow-2xs cursor-pointer"
                    >
                      <Plus class="w-3 h-3" />
                      <span>Plot Meja</span>
                    </button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <!-- Footer Pagination Antrean Siswa -->
          <div
            v-if="filteredUnallocatedStudents.length > 0"
            class="p-3.5 border-t border-brand-border bg-brand-cream/30 flex flex-col sm:flex-row items-center justify-between gap-2 text-xs"
          >
            <p class="text-brand-muted">
              Menampilkan {{ (unallocatedCurrentPage - 1) * unallocatedPageSize + 1 }}
              sampai {{ Math.min(unallocatedCurrentPage * unallocatedPageSize, filteredUnallocatedStudents.length) }}
              dari {{ filteredUnallocatedStudents.length }} siswa dalam antrean
              <span v-if="selectedUnallocatedIds.length > 0" class="font-bold text-brand-dark ml-1">
                ({{ selectedUnallocatedIds.length }} dipilih)
              </span>
            </p>
            <div class="flex items-center gap-1">
              <button
                @click="unallocatedCurrentPage--"
                :disabled="unallocatedCurrentPage === 1"
                class="px-2.5 py-1 rounded border border-brand-border bg-white text-brand-muted hover:text-brand-dark disabled:opacity-40 cursor-pointer"
              >
                Sebelumnya
              </button>
              <template v-for="p in totalUnallocatedPages" :key="p">
                <button
                  v-if="p === 1 || p === totalUnallocatedPages || (p >= unallocatedCurrentPage - 2 && p <= unallocatedCurrentPage + 2)"
                  @click="unallocatedCurrentPage = p"
                  class="px-2.5 py-1 rounded cursor-pointer transition-colors"
                  :class="p === unallocatedCurrentPage ? 'bg-brand-primary text-white font-bold' : 'border border-brand-border bg-white text-brand-dark hover:bg-brand-cream'"
                >
                  {{ p }}
                </button>
                <span
                  v-else-if="p === unallocatedCurrentPage - 3 || p === unallocatedCurrentPage + 3"
                  class="px-1 text-brand-muted select-none"
                >
                  ...
                </span>
              </template>
              <button
                @click="unallocatedCurrentPage++"
                :disabled="unallocatedCurrentPage >= totalUnallocatedPages"
                class="px-2.5 py-1 rounded border border-brand-border bg-white text-brand-dark hover:bg-brand-cream disabled:opacity-40 cursor-pointer"
              >
                Selanjutnya
              </button>
            </div>
          </div>
        </div>

      </div>

      <!-- ============================================================= -->
      <!-- TAB: PLOTTING GURU PENGAWAS RUANGAN                           -->
      <!-- ============================================================= -->
      <div v-if="activeDetailTab === 'proctors'" class="space-y-4">

        <div class="bg-brand-surface rounded-lg border border-brand-border overflow-hidden shadow-xs">
          <!-- Toolbar Kontrol Pengawas: Paging, Filter Ruang, Filter Sesi, Filter Kelas, Pencarian, Batch Assign -->
          <div class="p-3.5 border-b border-brand-border flex flex-col md:flex-row md:items-center justify-between gap-3 bg-brand-cream/30 text-xs">
            <div class="flex flex-wrap items-center gap-2.5">
              <!-- Pilihan Jumlah Baris -->
              <div class="flex items-center gap-1.5 text-brand-muted">
                <span>Baris:</span>
                <select
                  v-model="proctorPageSize"
                  @change="proctorCurrentPage = 1"
                  class="px-2 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
                >
                  <option :value="10">10</option>
                  <option :value="15">15</option>
                  <option :value="25">25</option>
                  <option :value="50">50</option>
                </select>
              </div>

              <!-- Filter Ruang Lab -->
              <div class="flex items-center gap-1.5 text-brand-muted">
                <span>Ruang:</span>
                <select
                  v-model="proctorRoomFilter"
                  @change="proctorCurrentPage = 1"
                  class="px-2 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none max-w-[130px] truncate"
                >
                  <option value="all">Semua Ruang</option>
                  <option v-for="r in rooms" :key="r.id" :value="r.id">
                    {{ r.name }}
                  </option>
                </select>
              </div>

              <!-- Filter Sesi -->
              <div class="flex items-center gap-1.5 text-brand-muted">
                <span>Sesi:</span>
                <select
                  v-model="proctorSessionFilter"
                  @change="proctorCurrentPage = 1"
                  class="px-2 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none max-w-[130px] truncate"
                >
                  <option value="all">Semua Sesi</option>
                  <option v-for="s in sessions" :key="s.id" :value="s.id">
                    {{ s.name }}
                  </option>
                </select>
              </div>

              <!-- Filter Kelas -->
              <div class="flex items-center gap-1.5 text-brand-muted">
                <span>Kelas:</span>
                <select
                  v-model="proctorClassFilter"
                  @change="proctorCurrentPage = 1"
                  class="px-2 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none max-w-[130px] truncate"
                >
                  <option value="all">Semua Kelas</option>
                  <option v-for="cName in proctorClassOptions" :key="cName" :value="cName">
                    {{ cName }}
                  </option>
                </select>
              </div>
            </div>

            <div class="flex items-center gap-2">
              <!-- Tombol Batch Assign jika ada yang dicentang -->
              <button
                v-if="selectedProctorRoomIds.length > 0"
                @click="openBatchAssignProctorModal"
                class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark transition-colors shadow-xs cursor-pointer shrink-0"
              >
                <UserCheck class="w-3.5 h-3.5" />
                <span>Tugaskan Pengawas ({{ selectedProctorRoomIds.length }})</span>
              </button>

              <!-- Pencarian Cepat -->
              <div class="relative w-full md:w-56">
                <span class="absolute inset-y-0 left-0 flex items-center pl-2.5 text-brand-muted pointer-events-none">
                  <Search class="w-3.5 h-3.5" />
                </span>
                <input
                  type="text"
                  v-model="proctorSearch"
                  @input="proctorCurrentPage = 1"
                  placeholder="Cari ruang, sesi, kelas, pengawas..."
                  class="w-full pl-8 pr-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none placeholder:text-brand-muted/70"
                />
              </div>
            </div>
          </div>

          <!-- Empty State Ruang Sesi Pengawas -->
          <div
            v-if="scheduleRooms.length === 0"
            class="p-10 text-center space-y-3"
          >
            <Users class="w-10 h-10 text-brand-muted/40 mx-auto" />
            <h3 class="text-sm font-bold text-brand-dark">
              Belum Ada Ruang-Sesi Terjadwal
            </h3>
            <p class="text-xs text-brand-muted max-w-md mx-auto">
              Silakan buat Jadwal Mapel dan lakukan Plotting Siswa terlebih dahulu agar kombinasi ruang laboratorium dan sesi waktu terbentuk secara otomatis.
            </p>
          </div>

          <div
            v-else-if="filteredScheduleRooms.length === 0"
            class="p-10 text-center space-y-2 text-brand-muted text-xs"
          >
            <AlertCircle class="w-8 h-8 text-brand-muted/50 mx-auto" />
            <p class="font-semibold text-brand-dark">Tidak ada data yang sesuai</p>
            <p>Tidak ditemukan ruang sesi ujian yang cocok dengan kriteria filter atau pencarian Anda.</p>
          </div>

          <!-- TABEL PENGAWAS RUANGAN -->
          <div v-else class="overflow-x-auto w-full">
            <table class="min-w-[800px] w-full text-left text-xs border-collapse">
              <thead class="bg-brand-cream/70 border-b border-brand-border text-brand-muted text-[11px] font-bold">
                <tr>
                  <th class="p-3 w-10 text-center">
                    <input
                      type="checkbox"
                      :checked="isAllProctorsSelected"
                      @change="toggleSelectAllProctors"
                      class="rounded border-brand-border text-brand-primary focus:ring-brand-primary cursor-pointer"
                    />
                  </th>
                  <th @click="handleProctorSort('subject_name')" class="p-3 cursor-pointer select-none hover:text-brand-dark transition-colors">
                    <div class="flex items-center gap-1 whitespace-nowrap">
                      <span>Mata Pelajaran & Tanggal</span>
                      <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                    </div>
                  </th>
                  <th @click="handleProctorSort('room_name')" class="p-3 cursor-pointer select-none hover:text-brand-dark transition-colors whitespace-nowrap">
                    <div class="flex items-center gap-1">
                      <span>Ruang Lab</span>
                      <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                    </div>
                  </th>
                  <th @click="handleProctorSort('session_name')" class="p-3 cursor-pointer select-none hover:text-brand-dark transition-colors whitespace-nowrap">
                    <div class="flex items-center gap-1">
                      <span>Sesi Waktu</span>
                      <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                    </div>
                  </th>
                  <th class="p-3 whitespace-nowrap">Guru Pengawas Bertugas</th>
                  <th class="p-3 text-right whitespace-nowrap">Aksi</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-brand-border">
                <tr
                  v-for="sr in paginatedScheduleRooms"
                  :key="sr.id"
                  class="hover:bg-brand-cream/30 transition-colors"
                  :class="{ 'bg-brand-sand/30': selectedProctorRoomIds.includes(sr.id) }"
                >
                  <!-- Checkbox Baris -->
                  <td class="p-3 text-center">
                    <input
                      type="checkbox"
                      :checked="selectedProctorRoomIds.includes(sr.id)"
                      @change="toggleSelectProctorRoom(sr.id)"
                      class="rounded border-brand-border text-brand-primary focus:ring-brand-primary cursor-pointer"
                    />
                  </td>

                  <!-- Mata Pelajaran & Tanggal -->
                  <td class="p-3">
                    <div class="flex items-center gap-2">
                      <span class="font-bold text-brand-dark text-xs">{{ sr.subject_name }}</span>
                    </div>
                    <div class="flex items-center gap-2 text-[11px] text-brand-muted mt-0.5">
                      <span class="flex items-center gap-1">
                        <CalendarDays class="w-3 h-3 text-brand-muted" />
                        {{ sr.schedule_date }}
                      </span>
                      <span v-if="sr.target_classes" class="px-1.5 py-0.2 rounded bg-brand-cream border border-brand-border text-brand-dark text-[10px] font-semibold">
                        Kelas {{ sr.target_classes }}
                      </span>
                    </div>
                  </td>

                  <!-- Ruang Lab -->
                  <td class="p-3 whitespace-nowrap">
                    <span class="font-semibold text-brand-dark block">{{ sr.room_name }}</span>
                    <span class="text-[10px] text-brand-muted block">
                      <span v-if="sr.room_code" class="font-mono">{{ sr.room_code }} &bull; </span>
                      <span class="font-semibold text-brand-dark">{{ sr.total_allocated || 0 }} Siswa Terplot</span>
                    </span>
                  </td>

                  <!-- Sesi Waktu -->
                  <td class="p-3 whitespace-nowrap">
                    <span class="font-semibold text-brand-dark block">{{ sr.session_name }}</span>
                    <span class="text-[10px] text-brand-muted block font-mono">
                      {{ sr.start_time || sr.session_start_time }} - {{ sr.end_time || sr.session_end_time }} WIB
                    </span>
                  </td>

                  <!-- Guru Pengawas -->
                  <td class="p-3">
                    <div v-if="sr.proctor_name" class="flex items-center gap-2">
                      <div>
                        <span class="font-bold text-brand-dark block text-xs">{{ sr.proctor_name }}</span>
                        <span class="text-[10px] text-brand-muted block">NIP: {{ sr.proctor_nip || '-' }}</span>
                      </div>
                    </div>
                    <div v-else class="flex items-center gap-1.5 text-brand-muted italic text-[11px]">
                      <span>Belum Ditugaskan</span>
                    </div>
                  </td>


                  <!-- Aksi -->
                  <td class="p-3 text-right whitespace-nowrap">
                    <div class="flex items-center justify-end gap-1">
                      <button
                        @click="openAssignProctorModal(sr)"
                        class="px-2 py-1 rounded border border-brand-border bg-white hover:bg-brand-cream text-brand-dark text-xs font-medium transition-colors cursor-pointer inline-flex items-center gap-1"
                        :title="sr.proctor_teacher_id ? 'Ganti Pengawas' : 'Tugaskan Pengawas'"
                      >
                        <Edit3 class="w-3 h-3 text-brand-primary" />
                        <span>{{ sr.proctor_teacher_id ? 'Ganti' : 'Plot' }}</span>
                      </button>
                      <button
                        v-if="sr.proctor_teacher_id"
                        @click="handleRemoveProctor(sr)"
                        class="p-1 rounded hover:bg-red-50 text-red-600 transition-colors cursor-pointer"
                        title="Lepas Penugasan Pengawas"
                      >
                        <Trash2 class="w-3.5 h-3.5" />
                      </button>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>


          <!-- Pagination Footer Pengawas -->
          <div
            v-if="filteredScheduleRooms.length > 0"
            class="p-3 border-t border-brand-border flex flex-col sm:flex-row sm:items-center justify-between gap-2 text-xs text-brand-muted bg-brand-cream/20"
          >
            <div>
              Menampilkan
              <span class="font-bold text-brand-dark">{{ ((proctorCurrentPage - 1) * proctorPageSize) + 1 }}</span>
              sampai
              <span class="font-bold text-brand-dark">{{ Math.min(proctorCurrentPage * proctorPageSize, filteredScheduleRooms.length) }}</span>
              dari
              <span class="font-bold text-brand-dark">{{ filteredScheduleRooms.length }}</span>
              ruang sesi
            </div>

            <div class="flex items-center gap-1">
              <button
                @click="proctorCurrentPage--"
                :disabled="proctorCurrentPage <= 1"
                class="px-2.5 py-1 rounded border border-brand-border bg-white text-brand-dark hover:bg-brand-cream disabled:opacity-40 cursor-pointer"
              >
                Sebelumnya
              </button>
              <template v-for="p in totalProctorPages" :key="p">
                <button
                  v-if="p === 1 || p === totalProctorPages || Math.abs(p - proctorCurrentPage) <= 1"
                  @click="proctorCurrentPage = p"
                  :class="[
                    'w-7 h-7 rounded text-xs font-semibold cursor-pointer',
                    p === proctorCurrentPage
                      ? 'bg-brand-primary text-white'
                      : 'border border-brand-border bg-white text-brand-dark hover:bg-brand-cream'
                  ]"
                >
                  {{ p }}
                </button>
                <span
                  v-else-if="p === 2 && proctorCurrentPage > 3"
                  class="px-1 text-brand-muted"
                >
                  ...
                </span>
                <span
                  v-else-if="p === totalProctorPages - 1 && proctorCurrentPage < totalProctorPages - 2"
                  class="px-1 text-brand-muted"
                >
                  ...
                </span>
              </template>
              <button
                @click="proctorCurrentPage++"
                :disabled="proctorCurrentPage >= totalProctorPages"
                class="px-2.5 py-1 rounded border border-brand-border bg-white text-brand-dark hover:bg-brand-cream disabled:opacity-40 cursor-pointer"
              >
                Selanjutnya
              </button>
            </div>
          </div>
        </div>
      </div>

    </div>

    <!-- ============================================================= -->
    <!-- MODAL: FORM JADWAL MATA PELAJARAN                            -->
    <!-- ============================================================= -->
    <BaseModal
      :isOpen="showScheduleModal"
      :title="scheduleModalMode === 'create' ? 'Tambah Jadwal Mapel' : 'Ubah Jadwal Mapel'"
      subtitle="Pengaturan mata pelajaran, tanggal, durasi, rombel sasaran, dan bank soal"
      maxWidth="max-w-2xl"
      @close="showScheduleModal = false"
    >
      <div class="space-y-3.5 text-xs">
        <div>
          <label class="block font-semibold text-brand-dark mb-1">Mata Pelajaran <span class="text-red-500">*</span></label>
          <select
            v-model="scheduleForm.subject_id"
            @change="handleSubjectChange"
            class="w-full px-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none cursor-pointer font-medium"
          >
            <option v-for="sub in subjects" :key="sub.id" :value="sub.id">
              {{ sub.name }} ({{ sub.code }})
            </option>
          </select>
        </div>

        <!-- Rombel / Kelas Sasaran -->
        <div>
          <div class="flex items-center justify-between mb-1.5">
            <div>
              <label class="block font-semibold text-brand-dark">
                Rombel / Kelas Sasaran <span class="text-red-500">*</span>
                <span class="text-[11px] font-normal text-brand-muted ml-1">
                  ({{ scheduleForm.class_ids.length }} kelas terpilih)
                </span>
              </label>
              <span class="text-[10px] text-brand-muted font-normal block mt-0.5">
                Otomatis disesuaikan dengan jenjang kelas mata pelajaran
              </span>
            </div>
            <div class="flex items-center gap-2 text-[11px]">
              <button
                type="button"
                @click="scheduleForm.class_ids = eventDetail?.target_classes?.map(c => c.id) || []"
                class="text-brand-primary font-semibold hover:underline cursor-pointer"
              >
                Pilih Semua
              </button>
              <span class="text-stone-300">|</span>
              <button
                type="button"
                @click="scheduleForm.class_ids = []"
                class="text-red-600 font-semibold hover:underline cursor-pointer"
              >
                Kosongkan
              </button>
            </div>
          </div>

          <div class="p-2.5 bg-white border border-brand-border rounded-md max-h-36 overflow-y-auto space-y-1">
            <div
              v-for="cls in (eventDetail?.target_classes || [])"
              :key="cls.id"
              class="flex items-center justify-between p-1.5 rounded hover:bg-brand-cream/40 transition-colors cursor-pointer"
              @click="toggleScheduleClass(cls.id)"
            >
              <label class="flex items-center gap-2 text-xs text-brand-dark cursor-pointer pointer-events-none">
                <input
                  type="checkbox"
                  :value="cls.id"
                  v-model="scheduleForm.class_ids"
                  class="rounded text-brand-primary focus:ring-1 focus:ring-brand-primary cursor-pointer"
                />
                <span class="font-medium">{{ cls.name }}</span>
                <span class="text-[10px] px-1.5 py-0.2 rounded bg-brand-cream text-brand-muted border border-brand-border/60">
                  Tingkat {{ cls.grade_level }}
                </span>
              </label>
              <span class="text-[11px] text-brand-muted">
                {{ cls.student_count || 0 }} Siswa
              </span>
            </div>
            <div v-if="!eventDetail?.target_classes?.length" class="text-center py-2 text-brand-muted text-xs">
              Belum ada rombel terdaftar pada event ini.
            </div>
          </div>
        </div>

        <div>
          <label class="block font-semibold text-brand-dark mb-1">Tautkan Bank Soal Guru (Hanya Status Rilis)</label>
          <select
            v-model="scheduleForm.bank_soal_id"
            class="w-full px-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none cursor-pointer"
          >
            <option value="">Belum Ditautkan (Jadwal Berstatus Draft)</option>
            <option v-for="qb in filteredQuestionBanks" :key="qb.id" :value="qb.id">
              {{ qb.title }} ({{ qb.question_count ?? qb.total_questions ?? 0 }} butir soal{{ qb.essay_count ? ` • ${qb.essay_count} esai` : '' }})
            </option>
          </select>
          <p class="text-[11px] text-brand-muted mt-1">
            Hanya bank soal dengan status <strong>Rilis</strong> yang dapat ditautkan. Menautkan bank soal akan mengubah jadwal menjadi <strong>Siap Digunakan</strong>.
          </p>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
          <div>
            <label class="block font-semibold text-brand-dark mb-1">Tanggal Ujian <span class="text-red-500">*</span></label>
            <input
              v-model="scheduleForm.exam_date"
              type="date"
              class="w-full px-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none font-medium"
            />
          </div>

          <div>
            <div class="flex items-center justify-between mb-1">
              <label class="block font-semibold text-brand-dark">Durasi Total (Menit) <span class="text-red-500">*</span></label>
            </div>
            <input
              v-model.number="scheduleForm.duration_minutes"
              type="number"
              min="10"
              :max="standardSessionDuration || 180"
              placeholder="Misal: 90"
              :class="[
                'w-full px-3 py-1.5 rounded border text-xs text-brand-dark focus:ring-1 focus:outline-none font-medium',
                scheduleDurationError
                  ? 'border-amber-400 bg-amber-50/20 focus:ring-amber-500'
                  : 'border-brand-border bg-white focus:ring-brand-primary'
              ]"
            />
            <span v-if="standardSessionDuration" class="text-[10px] text-brand-muted block mt-1">
              Kapasitas: {{ standardSessionDuration }} mnt
            </span>
            <span v-else class="text-[10px] text-brand-muted block mt-1">
              Waktu pengerjaan naskah
            </span>
          </div>

          <div>
            <div class="flex items-center justify-between mb-1">
              <label class="block font-semibold text-brand-dark">Durasi Minimal (Menit) <span class="text-red-500">*</span></label>
            </div>
            <input
              v-model.number="scheduleForm.min_duration_minutes"
              type="number"
              min="1"
              :max="scheduleForm.duration_minutes || 180"
              placeholder="Default: 35"
              class="w-full px-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none font-medium"
            />
            <span class="text-[10px] text-brand-muted block mt-1">
              Kunci submit siswa (default 35 mnt)
            </span>
          </div>
        </div>

        <div v-if="scheduleDurationError" class="p-2 rounded bg-amber-50 border border-amber-200 text-[11px] text-amber-800 font-medium">
          {{ scheduleDurationError }}
        </div>

        <!-- Standar Kelulusan & Bobot Nilai Skala 100 -->
        <div class="p-3 bg-stone-50 border border-stone-200 rounded-md space-y-2.5">
          <div class="flex items-center justify-between">
            <label class="block font-semibold text-brand-dark">Standar Kelulusan & Bobot Penilaian (Skala 100)</label>
            <span class="text-[10px] text-brand-muted font-medium">Nilai Akhir: 0 s.d. 100</span>
          </div>

          <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
            <div>
              <label class="block text-[11px] font-semibold text-stone-700 mb-1">
                KKM Mapel <span class="text-red-500">*</span>
              </label>
              <input
                v-model.number="scheduleForm.passing_grade"
                type="number"
                min="0"
                max="100"
                placeholder="Default: 75"
                class="w-full px-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none font-medium"
              />
              <span class="text-[10px] text-brand-muted block mt-0.5">Batas ketuntasan siswa</span>
            </div>

            <div>
              <label class="block text-[11px] font-semibold text-stone-700 mb-1">
                Bobot Pilihan Ganda (%) <span class="text-red-500">*</span>
              </label>
              <input
                v-model.number="scheduleForm.mc_weight"
                type="number"
                min="0"
                max="100"
                @input="scheduleForm.essay_weight = Math.max(0, 100 - (Number(scheduleForm.mc_weight) || 0))"
                class="w-full px-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none font-medium"
              />
              <span class="text-[10px] text-brand-muted block mt-0.5">Proporsional otomatis</span>
            </div>

            <div>
              <label class="block text-[11px] font-semibold text-stone-700 mb-1">
                Bobot Esai (%) <span class="text-red-500">*</span>
              </label>
              <input
                v-model.number="scheduleForm.essay_weight"
                type="number"
                min="0"
                max="100"
                @input="scheduleForm.mc_weight = Math.max(0, 100 - (Number(scheduleForm.essay_weight) || 0))"
                class="w-full px-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none font-medium"
              />
              <span class="text-[10px] text-brand-muted block mt-0.5">Penilaian koreksi guru</span>
            </div>
          </div>

          <!-- Peringatan & Tombol Rekomendasi jika Bank Soal Memiliki Esai tetapi Bobot Esai 0% -->
          <div
            v-if="selectedBankSoal?.essay_count > 0 && (Number(scheduleForm.essay_weight) || 0) === 0"
            class="p-2.5 rounded bg-amber-50 border border-amber-200 text-[11px] text-amber-900 flex flex-col sm:flex-row sm:items-center justify-between gap-2"
          >
            <div class="space-y-0.5">
              <strong class="font-semibold block text-amber-800">Bank Soal ini memuat {{ selectedBankSoal.essay_count }} butir soal esai</strong>
              <p class="text-amber-800/90 leading-relaxed">
                Bobot esai saat ini 0%. Agar nilai koreksi esai diperhitungkan pada Nilai Akhir siswa, silakan atur bobot esai (misal 30% atau 40%).
              </p>
            </div>
            <button
              type="button"
              @click="scheduleForm.mc_weight = 70; scheduleForm.essay_weight = 30"
              class="shrink-0 px-2.5 py-1 rounded bg-amber-600 text-white font-semibold text-[10px] hover:bg-amber-700 transition-colors cursor-pointer self-start sm:self-center"
            >
              Terapkan 70% PG / 30% Esai
            </button>
          </div>

          <div
            v-if="(Number(scheduleForm.mc_weight) || 0) + (Number(scheduleForm.essay_weight) || 0) !== 100"
            class="p-2 rounded bg-red-50 border border-red-200 text-[11px] text-red-700 font-medium"
          >
            Peringatan: Total bobot saat ini {{ (Number(scheduleForm.mc_weight) || 0) + (Number(scheduleForm.essay_weight) || 0) }}%. Total bobot PG dan Esai wajib tepat 100%.
          </div>
        </div>

        <!-- Opsi CBT -->
        <div class="p-3 bg-brand-cream/40 border border-brand-border rounded-md space-y-2">
          <label class="block font-semibold text-brand-dark mb-1">Pengaturan Mesin Ujian (CBT Options)</label>
          <div class="flex flex-col gap-2">
            <label class="flex items-center gap-2 cursor-pointer">
              <input type="checkbox" v-model="scheduleForm.randomize_questions" class="rounded text-brand-primary focus:ring-1 focus:ring-brand-primary" />
              <span>Acak Urutan Butir Soal per Siswa</span>
            </label>
            <label class="flex items-center gap-2 cursor-pointer">
              <input type="checkbox" v-model="scheduleForm.randomize_options" class="rounded text-brand-primary focus:ring-1 focus:ring-brand-primary" />
              <span>Acak Urutan Pilihan Ganda (A, B, C, D)</span>
            </label>
            <label class="flex items-center gap-2 cursor-pointer">
              <input type="checkbox" v-model="scheduleForm.allow_student_review" class="rounded text-brand-primary focus:ring-1 focus:ring-brand-primary" />
              <span>Izinkan Siswa Meninjau Nilai & Pembahasan Setelah Selesai</span>
            </label>
          </div>
        </div>

        <div>
          <label class="block font-semibold text-brand-dark mb-1">Petunjuk Pengerjaan</label>
          <textarea
            v-model="scheduleForm.instructions"
            rows="2"
            placeholder="Petunjuk teknis pengerjaan untuk siswa..."
            class="w-full px-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
          ></textarea>
        </div>
      </div>

      <template #footer>
        <div class="flex items-center justify-between gap-2 w-full">
          <!-- Sisi Kiri: Aksi Status Selesai jika Mode Edit -->
          <div>
            <button
              v-if="scheduleModalMode === 'edit' && scheduleForm.status !== 'completed'"
              type="button"
              @click="handleCompleteSchedule(scheduleForm.id)"
              :disabled="isCompletingSchedule || isSavingSchedule"
              class="inline-flex items-center gap-1.5 px-3 py-1.5 text-xs font-semibold rounded bg-emerald-700 text-white hover:bg-emerald-800 transition-colors shadow-xs cursor-pointer disabled:opacity-50"
              title="Selesaikan pelaksanaan jadwal ujian ini untuk menarik nilai siswa"
            >
              <CheckCircle2 class="w-3.5 h-3.5" />
              <span>{{ isCompletingSchedule ? 'Menyelesaikan...' : 'Selesaikan Jadwal Ujian' }}</span>
            </button>
            <span
              v-else-if="scheduleModalMode === 'edit' && scheduleForm.status === 'completed'"
              class="inline-flex items-center gap-1.5 px-2.5 py-1 text-xs font-semibold rounded bg-blue-50 border border-blue-200 text-blue-800"
            >
              <Check class="w-3.5 h-3.5 text-blue-600" />
              <span>Jadwal Telah Selesai (Completed)</span>
            </span>
          </div>

          <!-- Sisi Kanan: Batal & Simpan Jadwal -->
          <div class="flex items-center justify-end gap-2">
            <button
              @click="showScheduleModal = false"
              class="px-3.5 py-1.5 text-xs font-semibold rounded border border-brand-border bg-white text-brand-dark hover:bg-brand-cream cursor-pointer transition-colors"
            >
              Batal
            </button>
            <button
              @click="handleSaveSchedule"
              :disabled="isSavingSchedule || isCompletingSchedule"
              class="inline-flex items-center gap-1.5 px-4 py-1.5 text-xs font-semibold rounded bg-brand-primary text-white hover:bg-brand-primaryDark transition-colors shadow-xs cursor-pointer disabled:opacity-50"
            >
              <RefreshCw v-if="isSavingSchedule" class="w-3.5 h-3.5 animate-spin" />
              <span>{{ isSavingSchedule ? 'Menyimpan...' : 'Simpan Jadwal' }}</span>
            </button>
          </div>
        </div>
      </template>
    </BaseModal>

    <!-- ============================================================= -->
    <!-- MODAL: PLOTTING MANUAL SISWA KE RUANGAN & SESI               -->
    <!-- ============================================================= -->
    <BaseModal
      :isOpen="showManualAllocateModal"
      title="Plotting Siswa Manual ke Ruangan & Sesi"
      :subtitle="`Alokasikan ${selectedUnallocatedIds.length} siswa terpilih ke ruangan laboratorium dan sesi ujian`"
      maxWidth="max-w-lg"
      @close="showManualAllocateModal = false"
    >
      <div class="space-y-3.5 text-xs">
        <div class="p-3 bg-brand-cream/40 border border-brand-border rounded-md text-brand-muted">
          Pilih ruangan laboratorium dan sesi waktu untuk <strong>{{ selectedUnallocatedIds.length }} siswa</strong> terpilih. Kursi akan dialokasikan secara berurutan sesuai nomor meja kosong yang tersedia.
        </div>

        <div>
          <label class="block font-semibold text-brand-dark mb-1">Ruangan Laboratorium <span class="text-red-500">*</span></label>
          <select
            v-model="manualAllocForm.room_id"
            class="w-full px-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none cursor-pointer font-medium"
          >
            <option value="">-- Pilih Ruangan Laboratorium --</option>
            <option
              v-for="r in rooms.filter(x => x.is_active !== false)"
              :key="r.id"
              :value="r.id"
            >
              {{ r.name }} ({{ r.room_code }}) - Kapasitas: {{ r.capacity }} meja
            </option>
          </select>
        </div>

        <div>
          <label class="block font-semibold text-brand-dark mb-1">Sesi Waktu Pelaksanaan <span class="text-red-500">*</span></label>
          <select
            v-model="manualAllocForm.session_id"
            class="w-full px-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none cursor-pointer font-medium"
          >
            <option value="">-- Pilih Sesi Waktu --</option>
            <option
              v-for="s in sessions"
              :key="s.id"
              :value="s.id"
            >
              {{ s.name }} ({{ s.start_time }} - {{ s.end_time }} WIB)
            </option>
          </select>
        </div>

        <!-- Info Okupansi Ruang & Sesi -->
        <div
          v-if="manualAllocForm.room_id && manualAllocForm.session_id"
          class="p-2.5 rounded-md border flex items-center justify-between"
          :class="getRoomSessionOccupancy(manualAllocForm.room_id, manualAllocForm.session_id).remaining >= selectedUnallocatedIds.length ? 'bg-emerald-50/70 border-emerald-200 text-emerald-800' : 'bg-red-50 border-red-200 text-red-700'"
        >
          <div>
            <span class="font-bold block">Status Kapasitas Meja</span>
            <span class="text-[11px]">
              Kapasitas: {{ getRoomSessionOccupancy(manualAllocForm.room_id, manualAllocForm.session_id).capacity }} |
              Terisi: {{ getRoomSessionOccupancy(manualAllocForm.room_id, manualAllocForm.session_id).occupied }} |
              Tersisa: <strong>{{ getRoomSessionOccupancy(manualAllocForm.room_id, manualAllocForm.session_id).remaining }} Meja</strong>
            </span>
          </div>
          <span
            v-if="getRoomSessionOccupancy(manualAllocForm.room_id, manualAllocForm.session_id).remaining < selectedUnallocatedIds.length"
            class="text-[11px] font-bold px-2 py-0.5 rounded bg-red-100 text-red-800"
          >
            Kapasitas Kurang
          </span>
          <span
            v-else
            class="text-[11px] font-bold px-2 py-0.5 rounded bg-emerald-100 text-emerald-800"
          >
            Tersedia
          </span>
        </div>

        <div>
          <label class="block font-semibold text-brand-dark mb-1">Penomoran Meja Siswa</label>
          <div class="space-y-2 border border-brand-border rounded-md p-2.5 bg-white">
            <label class="flex items-center gap-2 cursor-pointer">
              <input
                type="radio"
                value="auto"
                v-model="manualAllocForm.seat_mode"
                class="text-brand-primary focus:ring-1 focus:ring-brand-primary"
              />
              <div>
                <span class="font-semibold text-brand-dark block">Otomatis Terkecil</span>
                <span class="text-[10px] text-brand-muted block">Mulai dari nomor meja kosong paling awal di ruangan ini</span>
              </div>
            </label>
            <label class="flex items-center gap-2 cursor-pointer pt-1 border-t border-brand-border/60">
              <input
                type="radio"
                value="custom"
                v-model="manualAllocForm.seat_mode"
                class="text-brand-primary focus:ring-1 focus:ring-brand-primary"
              />
              <div class="flex-1">
                <span class="font-semibold text-brand-dark block">Tentukan Nomor Meja Awal</span>
                <div v-if="manualAllocForm.seat_mode === 'custom'" class="mt-1 flex items-center gap-2">
                  <span class="text-brand-muted text-[11px]">Mulai dari nomor meja #</span>
                  <input
                    type="number"
                    min="1"
                    :max="getRoomSessionOccupancy(manualAllocForm.room_id, manualAllocForm.session_id).capacity || 50"
                    v-model.number="manualAllocForm.start_seat"
                    class="w-20 px-2 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark font-mono font-bold focus:ring-1 focus:ring-brand-primary focus:outline-none"
                  />
                </div>
              </div>
            </label>
          </div>
        </div>
      </div>

      <template #footer>
        <div class="flex items-center justify-end gap-2">
          <button
            @click="showManualAllocateModal = false"
            class="px-3.5 py-1.5 text-xs font-semibold rounded border border-brand-border bg-white text-brand-dark hover:bg-brand-cream cursor-pointer transition-colors"
          >
            Batal
          </button>
          <button
            @click="handleExecuteManualAllocate"
            :disabled="isSavingManual"
            class="inline-flex items-center gap-1.5 px-4 py-1.5 text-xs font-semibold rounded bg-brand-primary text-white hover:bg-brand-primaryDark transition-colors shadow-xs cursor-pointer disabled:opacity-50"
          >
            <RefreshCw v-if="isSavingManual" class="w-3.5 h-3.5 animate-spin" />
            <span>{{ isSavingManual ? 'Menyimpan...' : 'Simpan & Plot Meja' }}</span>
          </button>
        </div>
      </template>
    </BaseModal>

    <!-- ============================================================= -->
    <!-- MODAL: UBAH ALOKASI MEJA SISWA                               -->
    <!-- ============================================================= -->
    <BaseModal
      :isOpen="showEditAllocationModal"
      title="Ubah Alokasi Meja Siswa"
      subtitle="Pindahkan peserta ke ruangan, sesi, atau nomor meja lain"
      maxWidth="max-w-md"
      @close="showEditAllocationModal = false"
    >
      <div class="space-y-3.5 text-xs">
        <!-- Info Siswa -->
        <div class="p-3 bg-brand-cream/50 border border-brand-border rounded-md">
          <span class="font-bold text-brand-dark block text-xs">{{ editingAlloc?.student_name }}</span>
          <div class="text-[11px] text-brand-muted mt-0.5 flex items-center gap-2">
            <span>NISN: <strong>{{ editingAlloc?.student_nisn || '-' }}</strong></span>
            <span>-</span>
            <span>Rombel: <strong>{{ editingAlloc?.student_class }}</strong></span>
          </div>
        </div>

        <div>
          <label class="block font-semibold text-brand-dark mb-1">Ruangan Laboratorium <span class="text-red-500">*</span></label>
          <select
            v-model="editAllocForm.room_id"
            class="w-full px-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none cursor-pointer font-medium"
          >
            <option
              v-for="r in rooms.filter(x => x.is_active !== false)"
              :key="r.id"
              :value="r.id"
            >
              {{ r.name }} ({{ r.room_code }}) - Kapasitas: {{ r.capacity }} meja
            </option>
          </select>
        </div>

        <div>
          <label class="block font-semibold text-brand-dark mb-1">Sesi Waktu <span class="text-red-500">*</span></label>
          <select
            v-model="editAllocForm.session_id"
            class="w-full px-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none cursor-pointer font-medium"
          >
            <option
              v-for="s in sessions"
              :key="s.id"
              :value="s.id"
            >
              {{ s.name }} ({{ s.start_time }} - {{ s.end_time }} WIB)
            </option>
          </select>
        </div>

        <div>
          <label class="block font-semibold text-brand-dark mb-1">Nomor Meja Komputer <span class="text-red-500">*</span></label>
          <input
            v-model.number="editAllocForm.seat_number"
            type="number"
            min="1"
            :max="getRoomSessionOccupancy(editAllocForm.room_id, editAllocForm.session_id).capacity || 50"
            class="w-full px-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark font-mono font-bold focus:ring-1 focus:ring-brand-primary focus:outline-none"
          />
          <span class="text-[10px] text-brand-muted block mt-1">
            Maksimal nomor meja: {{ getRoomSessionOccupancy(editAllocForm.room_id, editAllocForm.session_id).capacity }} meja
          </span>
        </div>
      </div>

      <template #footer>
        <div class="flex items-center justify-end gap-2">
          <button
            @click="showEditAllocationModal = false"
            class="px-3.5 py-1.5 text-xs font-semibold rounded border border-brand-border bg-white text-brand-dark hover:bg-brand-cream cursor-pointer transition-colors"
          >
            Batal
          </button>
          <button
            @click="handleSaveEditAllocation"
            :disabled="isSavingEditAlloc"
            class="inline-flex items-center gap-1.5 px-4 py-1.5 text-xs font-semibold rounded bg-brand-primary text-white hover:bg-brand-primaryDark transition-colors shadow-xs cursor-pointer disabled:opacity-50"
          >
            <RefreshCw v-if="isSavingEditAlloc" class="w-3.5 h-3.5 animate-spin" />
            <span>{{ isSavingEditAlloc ? 'Menyimpan...' : 'Simpan Perubahan' }}</span>
          </button>
        </div>
      </template>
    </BaseModal>

    <!-- ============================================================= -->
    <!-- MODAL PENUGASAN PENGAWAS RUANGAN (SINGLE / BATCH)             -->
    <!-- ============================================================= -->
    <BaseModal
      :isOpen="showAssignProctorModal"
      @close="showAssignProctorModal = false"
      :title="assignProctorModalMode === 'batch' ? 'Penugasan Pengawas Massal' : 'Penugasan Guru Pengawas Ruangan'"
    >
      <div class="space-y-4 text-xs">
        <!-- Target Info: Single Mode -->
        <div
          v-if="assignProctorModalMode === 'single' && targetScheduleRoom"
          class="p-3 bg-brand-cream/40 rounded-lg border border-brand-border space-y-1.5"
        >
          <div class="flex items-center justify-between">
            <span class="text-brand-muted">Mata Pelajaran:</span>
            <span class="font-bold text-brand-dark">
              {{ targetScheduleRoom.subject_name }}
              <span v-if="targetScheduleRoom.target_classes" class="font-normal text-brand-muted">
                (Kelas {{ targetScheduleRoom.target_classes }})
              </span>
            </span>
          </div>
          <div class="flex items-center justify-between">
            <span class="text-brand-muted">Tanggal Ujian:</span>
            <span class="font-medium text-brand-dark">{{ targetScheduleRoom.schedule_date }}</span>
          </div>
          <div class="flex items-center justify-between">
            <span class="text-brand-muted">Laboratorium:</span>
            <span class="font-medium text-brand-dark">
              {{ targetScheduleRoom.room_name }}
              <span v-if="targetScheduleRoom.room_code">({{ targetScheduleRoom.room_code }})</span>
              <span class="text-brand-muted font-normal"> &bull; {{ targetScheduleRoom.total_allocated || 0 }} Siswa</span>
            </span>
          </div>
          <div class="flex items-center justify-between">
            <span class="text-brand-muted">Sesi Waktu:</span>
            <span class="font-medium text-brand-dark">
              {{ targetScheduleRoom.session_name }} ({{ targetScheduleRoom.start_time || targetScheduleRoom.session_start_time }} - {{ targetScheduleRoom.end_time || targetScheduleRoom.session_end_time }} WIB)
            </span>
          </div>
        </div>

        <!-- Target Info: Batch Mode -->
        <div
          v-else-if="assignProctorModalMode === 'batch'"
          class="p-3 bg-brand-cream/40 rounded-lg border border-brand-border space-y-1"
        >
          <div class="flex items-center justify-between">
            <span class="text-brand-muted">Ruang Terpilih:</span>
            <span class="font-bold text-brand-dark">{{ selectedProctorRoomIds.length }} Ruang Sesi</span>
          </div>
          <p class="text-[11px] text-brand-muted">
            Guru pengawas yang dipilih akan ditugaskan sekaligus ke seluruh ruang sesi yang dicentang.
          </p>
        </div>

        <!-- Form Pemilihan Guru Pengawas -->
        <div>
          <label class="block font-semibold text-brand-dark mb-1">
            Pilih Guru Pengawas <span class="text-red-500">*</span>
          </label>
          <select
            v-model="selectedTeacherIdForModal"
            class="w-full px-3 py-2 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none cursor-pointer font-medium"
          >
            <option value="">-- Kosongkan / Lepas Penugasan Pengawas --</option>
            <option
              v-for="t in teachers"
              :key="t.id"
              :value="t.id"
            >
              {{ t.full_name }} (NIP: {{ t.employee_number || '-' }})
            </option>
          </select>
          <p class="text-[11px] text-brand-muted mt-1.5 leading-relaxed">
            Guru yang ditugaskan akan otomatis tercantum pada lembar Berita Acara Pelaksanaan (BAP), presensi fisik siswa, dan memiliki kewenangan pengawasan di Proctor Console.
          </p>
        </div>
      </div>

      <template #footer>
        <div class="flex items-center justify-end gap-2">
          <button
            @click="showAssignProctorModal = false"
            class="px-3.5 py-1.5 text-xs font-semibold rounded border border-brand-border bg-white text-brand-dark hover:bg-brand-cream cursor-pointer transition-colors"
          >
            Batal
          </button>
          <button
            @click="handleSaveProctorAssignment"
            :disabled="isSavingProctor"
            class="inline-flex items-center gap-1.5 px-4 py-1.5 text-xs font-semibold rounded bg-brand-primary text-white hover:bg-brand-primaryDark transition-colors shadow-xs cursor-pointer disabled:opacity-50"
          >
            <RefreshCw v-if="isSavingProctor" class="w-3.5 h-3.5 animate-spin" />
            <span>{{ isSavingProctor ? 'Menyimpan...' : 'Simpan Penugasan' }}</span>
          </button>
        </div>
      </template>
    </BaseModal>
  </AdminLayout>
</template>

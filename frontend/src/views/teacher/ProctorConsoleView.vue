<script setup>
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import TeacherLayout from '@/layouts/TeacherLayout.vue'
import { examCenterApi } from '@/api/examCenter'
import { useToastStore } from '@/stores/toast'
import { useConfirmStore } from '@/stores/confirm'
import BaseModal from '@/components/common/BaseModal.vue'
import {
  KeyRound,
  ShieldCheck,
  RefreshCw,
  Users,
  CheckCircle2,
  AlertTriangle,
  RotateCcw,
  FileText,
  Building2,
  Clock,
  BookOpen,
  CalendarDays,
  Copy,
  ChevronRight,
  ChevronLeft,
  UserCheck,
  UserX,
  Lock,
  LogOut,
  HelpCircle,
  Table as TableIcon,
  LayoutGrid,
  Search,
  ArrowUpDown,
  X,
  MoreVertical,
  AlertCircle
} from 'lucide-vue-next'

const toastStore = useToastStore()
const confirmStore = useConfirmStore()

// State Data Pengawas
const isLoadingAssignments = ref(false)
const isLoadingConsole = ref(false)
const assignments = ref([])
const selectedAssignment = ref(null)
const consoleData = ref(null)

// Tampilan: Grid Meja vs Tabel
const viewMode = ref('grid') // 'grid' | 'table'

// State Modal Aksi Reset
const showResetModal = ref(false)
const isSubmittingReset = ref(false)
const targetStudent = ref(null)
const resetActionType = ref('reset_login') // 'reset_login' | 'reset_exam'
const resetReason = ref('')

// State Modal BAP Digital
const showBAPModal = ref(false)
const isSubmittingBAP = ref(false)
const bapNotes = ref('')

// Auto-refresh interval (polling tiap 15 detik selama pengawas aktif di ruangan)
let autoRefreshTimer = null

// Helper Tanggal dan Waktu untuk Seleksi Sesi Otomatis
const getTodayDateString = () => {
  const d = new Date()
  const year = d.getFullYear()
  const month = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  return `${year}-${month}-${day}`
}

const todayDateString = computed(() => getTodayDateString())

const formatIndonesianDate = (dateStr) => {
  if (!dateStr) return '-'
  try {
    const clean = String(dateStr).split(/[T\s]/)[0].trim()
    const parts = clean.split('-')
    if (parts.length !== 3) return dateStr
    const months = [
      'Januari', 'Februari', 'Maret', 'April', 'Mei', 'Juni',
      'Juli', 'Agustus', 'September', 'Oktober', 'November', 'Desember'
    ]
    return `${parseInt(parts[2], 10)} ${months[parseInt(parts[1], 10) - 1]} ${parts[0]}`
  } catch {
    return dateStr
  }
}

const formatDateTimeIndo = (dateTimeStr) => {
  if (!dateTimeStr) return '-'
  try {
    const dateObj = new Date(dateTimeStr)
    if (isNaN(dateObj.getTime())) {
      return formatIndonesianDate(dateTimeStr)
    }
    const d = dateObj.getDate()
    const months = [
      'Januari', 'Februari', 'Maret', 'April', 'Mei', 'Juni',
      'Juli', 'Agustus', 'September', 'Oktober', 'November', 'Desember'
    ]
    const m = months[dateObj.getMonth()]
    const y = dateObj.getFullYear()
    const hh = String(dateObj.getHours()).padStart(2, '0')
    const mm = String(dateObj.getMinutes()).padStart(2, '0')
    return `${d} ${m} ${y}, pukul ${hh}:${mm} WIB`
  } catch {
    return String(dateTimeStr)
  }
}

const timeStrToMinutes = (timeStr) => {
  if (!timeStr) return 0
  const parts = timeStr.split(':')
  const h = parseInt(parts[0], 10) || 0
  const m = parseInt(parts[1], 10) || 0
  return h * 60 + m
}

// Pengelompokan Jadwal Penugasan Guru
const todayAssignments = computed(() => {
  return assignments.value.filter(a => a.exam_date === todayDateString.value)
})

const pastAssignments = computed(() => {
  return assignments.value.filter(a => a.exam_date < todayDateString.value)
})

const upcomingAssignments = computed(() => {
  return assignments.value.filter(a => a.exam_date > todayDateString.value)
})

// Apakah guru memiliki penugasan aktif hari ini
const hasActiveAssignmentToday = computed(() => todayAssignments.value.length > 0)

const findBestAssignment = (todayList) => {
  if (!todayList || todayList.length === 0) return null
  if (todayList.length === 1) return todayList[0]

  const now = new Date()
  const currentMinutes = now.getHours() * 60 + now.getMinutes()

  // 1. Sesi hari ini yang jam mulainya sedang berlangsung
  const ongoing = todayList.find(a => {
    const start = timeStrToMinutes(a.start_time)
    const end = timeStrToMinutes(a.end_time)
    return currentMinutes >= start && currentMinutes <= end
  })
  if (ongoing) return ongoing

  // 2. Sesi hari ini yang paling dekat di jam mendatang
  const upcomingToday = todayList
    .filter(a => timeStrToMinutes(a.start_time) >= currentMinutes)
    .sort((a, b) => timeStrToMinutes(a.start_time) - timeStrToMinutes(b.start_time))[0]
  if (upcomingToday) return upcomingToday

  // 3. Fallback: Sesi pertama hari ini
  return todayList[0]
}

// Active Room ID Shortcut
const activeRoomId = computed(() => {
  return selectedAssignment.value?.schedule_room_id || selectedAssignment.value?.id || ''
})

// Ambil daftar penugasan guru
const fetchAssignments = async () => {
  isLoadingAssignments.value = true
  try {
    const res = await examCenterApi.getMyProctorAssignments()
    assignments.value = res.data?.data || []
    if (todayAssignments.value.length > 0) {
      // Pilih penugasan terbaik hari ini secara otomatis
      const best = findBestAssignment(todayAssignments.value)
      if (best) {
        selectAssignment(best)
      }
    } else {
      selectedAssignment.value = null
      consoleData.value = null
    }
  } catch (err) {
    console.error('Gagal mengambil penugasan pengawas:', err)
    toastStore.error('Gagal Memuat Penugasan', 'Terjadi kesalahan saat memuat jadwal pengawasan Anda.')
  } finally {
    isLoadingAssignments.value = false
  }
}

// Pilih penugasan dan ambil data live konsol ruangan
const selectAssignment = async (assign) => {
  selectedAssignment.value = assign
  if (activeRoomId.value) {
    await fetchConsoleData(activeRoomId.value)
  }
}

// Buka Pratinjau BAP Riwayat Pengawasan Lalu
const viewPastBAP = async (pastAssignment) => {
  selectedAssignment.value = pastAssignment
  await fetchConsoleData(pastAssignment.schedule_room_id || pastAssignment.id)
  showBAPModal.value = true
}

// Ambil data meja dan kehadiran siswa secara langsung
const fetchConsoleData = async (scheduleRoomId) => {
  const targetId = scheduleRoomId || activeRoomId.value
  if (!targetId) return
  isLoadingConsole.value = true
  try {
    const res = await examCenterApi.getProctorConsoleData(targetId)
    consoleData.value = res.data?.data || null
    // Proteksi: jangan menimpa ketikan catatan BAP jika modal BAP sedang terbuka
    if (consoleData.value?.room_detail?.bap_notes && !showBAPModal.value) {
      bapNotes.value = consoleData.value.room_detail.bap_notes
    }
  } catch (err) {
    console.error('Gagal memuat data konsol pengawas:', err)
    toastStore.error('Gagal Memuat Konsol', 'Terjadi kesalahan saat menyinkronkan data ruangan.')
  } finally {
    isLoadingConsole.value = false
  }
}

// Computed shortcut untuk room_detail agar template lebih bersih
const roomDetail = computed(() => consoleData.value?.room_detail || null)
const studentList = computed(() => consoleData.value?.students || [])

onMounted(() => {
  fetchAssignments()
  // Setup auto-refresh live tiap 15 detik HANYA jika guru memiliki penugasan hari ini
  autoRefreshTimer = setInterval(() => {
    if (hasActiveAssignmentToday.value && activeRoomId.value && !isLoadingConsole.value) {
      fetchConsoleData(activeRoomId.value)
    }
  }, 15000)
  document.addEventListener('click', handleClickOutside)
})

onUnmounted(() => {
  if (autoRefreshTimer) {
    clearInterval(autoRefreshTimer)
  }
  document.removeEventListener('click', handleClickOutside)
})

// Rilis Token Ruangan oleh Pengawas
const isReleasingToken = ref(false)
const handleReleaseToken = async () => {
  if (!activeRoomId.value) return
  isReleasingToken.value = true
  try {
    const res = await examCenterApi.releaseRoomToken(activeRoomId.value)
    const token = res.data?.data?.room_token
    toastStore.success('Token Ruangan Dirilis', `Token resmi baru: ${token}. Silakan umumkan ke siswa di ruangan.`)
    await fetchConsoleData(activeRoomId.value)
  } catch (err) {
    console.error('Gagal merilis token:', err)
    toastStore.error('Gagal Merilis Token', err.response?.data?.message || 'Terjadi kesalahan saat merilis token.')
  } finally {
    isReleasingToken.value = false
  }
}

// Salin Token
const copyToken = (tok) => {
  if (!tok) return
  navigator.clipboard.writeText(tok)
  toastStore.info('Token Disalin', `Token ${tok} telah disalin ke clipboard.`)
}

// Update Kehadiran Siswa (Hadir / Tidak Hadir)
const handleToggleAttendance = async (student) => {
  const newStatus = student.attendance_status === 'present' ? 'absent' : 'present'
  try {
    await examCenterApi.updateStudentAttendance(student.attempt_id, { attendance_status: newStatus })
    student.attendance_status = newStatus
    toastStore.success(
      'Kehadiran Diperbarui',
      `${student.student_name} ditandai sebagai: ${newStatus === 'present' ? 'Hadir' : 'Tidak Hadir'}`
    )
    if (activeRoomId.value) {
      fetchConsoleData(activeRoomId.value)
    }
  } catch (err) {
    console.error('Gagal memperbarui status kehadiran:', err)
    toastStore.error('Gagal Memperbarui', 'Terjadi kesalahan saat mengubah status kehadiran.')
  }
}

// Buka Modal Reset Aksi Pengawas
const openResetModal = (student, actionType) => {
  targetStudent.value = student
  resetActionType.value = actionType
  if (actionType === 'unlock_exam') {
    resetReason.value = 'Pengawas menyetujui pembukaan kunci ujian setelah verifikasi workstation.'
  } else if (actionType === 'lock_exam') {
    resetReason.value = 'Pengawas membekukan sesi ujian karena terindikasi pelanggaran di ruangan.'
  } else if (actionType === 'reset_login') {
    resetReason.value = 'Koneksi terputus / browser tertutup secara tiba-tiba.'
  } else if (actionType === 'force_submit') {
    resetReason.value = 'Waktu pengerjaan selesai / siswa telah meninggalkan ruang ujian.'
  } else if (actionType === 'reset_exam') {
    resetReason.value = 'Izin khusus panitia untuk pengerjaan ulang dari awal.'
  } else {
    resetReason.value = ''
  }
  showResetModal.value = true
}

// Submit Aksi Reset Pengawas
const executeResetAction = async () => {
  if (!targetStudent.value?.attempt_id) return
  if (!resetReason.value.trim()) {
    toastStore.warning('Alasan Wajib Diisi', 'Tuliskan alasan tindakan pengawas untuk catatan log integritas.')
    return
  }

  isSubmittingReset.value = true
  try {
    await examCenterApi.proctorResetAction(targetStudent.value.attempt_id, {
      action: resetActionType.value,
      notes: resetReason.value.trim()
    })

    let successMsg = `Aksi pengawas berhasil diterapkan untuk ${targetStudent.value.student_name}.`
    if (resetActionType.value === 'unlock_exam') {
      successMsg = `Kunci ujian ${targetStudent.value.student_name} berhasil dibuka. Siswa dapat langsung melanjutkan pengerjaan.`
    } else if (resetActionType.value === 'reset_login') {
      successMsg = `Ikatan perangkat untuk ${targetStudent.value.student_name} telah dilepas. Siswa dapat login kembali dari komputer baru.`
    } else if (resetActionType.value === 'lock_exam') {
      successMsg = `Sesi ujian ${targetStudent.value.student_name} berhasil dikunci demi integritas.`
    } else if (resetActionType.value === 'force_submit') {
      successMsg = `Lembar ujian ${targetStudent.value.student_name} berhasil diserahkan permanen.`
    } else if (resetActionType.value === 'reset_exam') {
      successMsg = `Ujian ${targetStudent.value.student_name} berhasil direset total dari awal.`
    }

    toastStore.success('Aksi Diterapkan', successMsg)

    showResetModal.value = false
    if (activeRoomId.value) {
      await fetchConsoleData(activeRoomId.value)
    }
  } catch (err) {
    console.error('Gagal menerapkan aksi reset pengawas:', err)
    toastStore.error('Gagal Reset', err.response?.data?.message || 'Terjadi kesalahan saat menerapkan aksi pengawas.')
  } finally {
    isSubmittingReset.value = false
  }
}

// Buka Modal BAP Digital
const openBAPModal = () => {
  if (consoleData.value?.room_detail?.bap_notes) {
    bapNotes.value = consoleData.value.room_detail.bap_notes
  }
  showBAPModal.value = true
}

// Rangkuman Siswa untuk Validasi BAP
const bapInProgressStudents = computed(() => {
  return studentList.value.filter(s => s.attempt_status === 'in_progress' || s.attempt_status === 'locked_disconnect')
})

const bapSubmittedStudents = computed(() => {
  return studentList.value.filter(s => s.attempt_status === 'submitted')
})

const bapPendingAttendanceStudents = computed(() => {
  return studentList.value.filter(s => !s.attendance_status || s.attendance_status === 'pending')
})

// Submit BAP Digital dengan Konfirmasi Keamanan
const handleSubmitBAP = async () => {
  if (!activeRoomId.value) return
  if (!bapNotes.value.trim()) {
    toastStore.warning('Catatan BAP Diperlukan', 'Tuliskan catatan ringkas jalannya ujian sebelum mengesahkan BAP.')
    return
  }

  const activeCount = bapInProgressStudents.value.length
  const pendingCount = bapPendingAttendanceStudents.value.length

  // Skenario 1 (Kritis): Masih ada siswa yang sedang mengerjakan atau terkunci
  if (activeCount > 0) {
    const confirmed = await confirmStore.ask({
      title: 'Peringatan: Siswa Masih Mengerjakan!',
      message: `Terdapat ${activeCount} siswa yang saat ini berstatus 'Sedang Ujian' atau 'Terkunci'. Jika Anda mengesahkan BAP sekarang, sesi ujian ruangan ini akan langsung ditutup permanen dan siswa tidak dapat melanjutkan ujian lagi. Apakah Anda yakin ingin tetap mengesahkan BAP sekarang?`,
      type: 'danger',
      confirmText: 'Ya, Tetap Sahkan & Tutup Ruangan',
      cancelText: 'Batalkan'
    })
    if (!confirmed) return
  } else if (pendingCount > 0) {
    // Skenario 2 (Peringatan): Ada siswa yang status presensinya belum ditentukan
    const confirmed = await confirmStore.ask({
      title: 'Periksa Presensi Siswa',
      message: `Terdapat ${pendingCount} siswa yang status kehadirannya masih 'Pending'. Disarankan menyelesaikan presensi terlebih dahulu agar Berita Acara akurat. Apakah Anda ingin tetap melanjutkan pengesahan BAP?`,
      type: 'warning',
      confirmText: 'Lanjutkan Pengesahan',
      cancelText: 'Periksa Presensi'
    })
    if (!confirmed) return
  } else {
    // Skenario 3 (Normal): Seluruh siswa sudah submit atau tidak hadir
    const confirmed = await confirmStore.ask({
      title: 'Konfirmasi Pengesahan BAP',
      message: 'Apakah Anda yakin ingin mengesahkan dan menandatangani Berita Acara Pelaksanaan (BAP)? Sesi ruangan ini akan resmi ditandai selesai dan ditutup.',
      type: 'primary',
      confirmText: 'Sahkan & Tanda Tangani',
      cancelText: 'Batal'
    })
    if (!confirmed) return
  }

  isSubmittingBAP.value = true
  try {
    await examCenterApi.submitBAP(activeRoomId.value, {
      bap_notes: bapNotes.value.trim()
    })

    toastStore.success('BAP Berhasil Disahkan', 'Berita Acara Pelaksanaan Ujian resmi tersimpan dan tertandatangani.')
    showBAPModal.value = false
    await fetchConsoleData(activeRoomId.value)
  } catch (err) {
    console.error('Gagal mengesahkan BAP:', err)
    toastStore.error('Gagal Mengesahkan BAP', err.response?.data?.message || 'Terjadi kesalahan saat menyimpan BAP.')
  } finally {
    isSubmittingBAP.value = false
  }
}

// Computed Helper untuk Modal Aksi Pengawas
const resetModalTitle = computed(() => {
  switch (resetActionType.value) {
    case 'unlock_exam': return 'Buka Kunci Layar Siswa (Pelanggaran)'
    case 'lock_exam': return 'Kunci Sesi Ujian Siswa (Pelanggaran)'
    case 'reset_login': return 'Reset Login Siswa (Lepas Perangkat)'
    case 'force_submit': return 'Kumpulkan Paksa Ujian Siswa'
    case 'reset_exam': return 'Reset Ujian Siswa dari Awal'
    default: return 'Tindakan Pengawas'
  }
})

const resetSubmitButtonText = computed(() => {
  if (isSubmittingReset.value) return 'Menerapkan...'
  switch (resetActionType.value) {
    case 'unlock_exam': return 'Buka Kunci Layar'
    case 'lock_exam': return 'Kunci Sesi Sekarang'
    case 'reset_login': return 'Reset Login Perangkat'
    case 'force_submit': return 'Selesaikan Ujian'
    case 'reset_exam': return 'Reset Ujian Total'
    default: return 'Terapkan Aksi'
  }
})

const resetSubmitButtonClass = computed(() => {
  switch (resetActionType.value) {
    case 'unlock_exam': return 'bg-emerald-700 hover:bg-emerald-800'
    case 'lock_exam': return 'bg-red-700 hover:bg-red-800'
    case 'reset_login': return 'bg-amber-700 hover:bg-amber-800'
    case 'force_submit': return 'bg-blue-700 hover:bg-blue-800'
    case 'reset_exam': return 'bg-red-800 hover:bg-red-900'
    default: return 'bg-brand-primary hover:bg-brand-primaryDark'
  }
})

// State Dropdown Aksi Siswa
const activeDropdownAttemptId = ref(null)

const toggleDropdown = (attemptId) => {
  if (activeDropdownAttemptId.value === attemptId) {
    activeDropdownAttemptId.value = null
  } else {
    activeDropdownAttemptId.value = attemptId
  }
}

const closeDropdown = () => {
  activeDropdownAttemptId.value = null
}

const handleClickOutside = (event) => {
  if (!event.target.closest('.action-dropdown-container')) {
    activeDropdownAttemptId.value = null
  }
}

// Helper Badge Status Ruangan Ujian (Selaras dengan Admin Monitoring)
const getRoomStatusBadge = () => {
  const status = roomDetail.value?.room_status || selectedAssignment.value?.room_status || 'ready'
  if (status === 'completed' || roomDetail.value?.bap_signed_at) {
    return { label: 'Selesai', class: 'bg-blue-50 text-blue-800 border-blue-200', isActive: false }
  }
  if (status === 'in_progress' || roomDetail.value?.is_token_released) {
    return { label: 'Berlangsung', class: 'bg-emerald-50 text-emerald-800 border-emerald-200 animate-pulse', isActive: true }
  }
  return { label: 'Siap', class: 'bg-brand-cream text-brand-dark border-brand-border', isActive: false }
}

// Format Attempt Status
const formatAttemptBadge = (status) => {
  switch (status) {
    case 'in_progress':
      return { label: 'Mengerjakan', class: 'bg-emerald-50 text-emerald-700 border-emerald-300' }
    case 'locked_disconnect':
      return { label: 'Terkunci', class: 'bg-red-50 text-red-700 border-red-300 font-bold' }
    case 'submitted':
      return { label: 'Selesai', class: 'bg-blue-50 text-blue-700 border-blue-300' }
    case 'terminated':
      return { label: 'Dihentikan', class: 'bg-red-50 text-red-700 border-red-300' }
    default:
      return { label: 'Belum Mulai', class: 'bg-stone-50 text-stone-600 border-stone-200' }
  }
}

// Helper Format Jam (HH:mm:ss)
const formatTimeOnly = (dtStr) => {
  if (!dtStr) return '-'
  try {
    const d = new Date(dtStr)
    if (isNaN(d.getTime())) return '-'
    const h = String(d.getHours()).padStart(2, '0')
    const m = String(d.getMinutes()).padStart(2, '0')
    const s = String(d.getSeconds()).padStart(2, '0')
    return `${h}:${m}:${s}`
  } catch {
    return '-'
  }
}

// Helper Perhitungan Waktu Selesai (Aktual Selesai atau Target Selesai)
const getFormattedFinishTime = (student) => {
  if (!student) return '-'
  if (student.attempt_status === 'submitted') {
    if (student.finished_at) {
      return formatTimeOnly(student.finished_at)
    }
    return 'Selesai'
  }
  if (student.attempt_status === 'in_progress' && student.started_at) {
    try {
      if (student.remaining_seconds > 0) {
        const targetEnd = new Date(Date.now() + student.remaining_seconds * 1000)
        return formatTimeOnly(targetEnd.toISOString())
      }
      const start = new Date(student.started_at)
      const nominalEnd = new Date(start.getTime() + 60 * 60 * 1000)
      let effectiveEnd = nominalEnd
      if (roomDetail.value?.end_time && roomDetail.value?.exam_date) {
        const sEnd = roomDetail.value.end_time.trim()
        const sEndTime = sEnd.length === 5 ? sEnd + ':00' : sEnd
        const sessionEnd = new Date(`${roomDetail.value.exam_date}T${sEndTime}`)
        if (!isNaN(sessionEnd.getTime()) && sessionEnd < nominalEnd) {
          effectiveEnd = sessionEnd
        }
      }
      return formatTimeOnly(effectiveEnd.toISOString())
    } catch {
      return '-'
    }
  }
  return '-'
}

// Helper Format Sisa Waktu (Detik ke MM:SS)
const formatRemainingTime = (seconds) => {
  if (seconds === null || seconds === undefined || seconds < 0) return '-'
  const mins = Math.floor(seconds / 60)
  const secs = seconds % 60
  return `${String(mins).padStart(2, '0')}:${String(secs).padStart(2, '0')}`
}

// ==========================================
// STATE & COMPUTED DATATABLE MEJA & SISWA
// ==========================================
const searchQuery = ref('')
const attendanceFilter = ref('all') // 'all' | 'present' | 'absent'
const statusFilter = ref('all') // 'all' | 'in_progress' | 'locked_disconnect' | 'submitted' | 'not_started'
const sortColumn = ref('seat_number')
const sortDirection = ref('asc')
const currentPage = ref(1)
const perPage = ref(20) // 10, 20, 50, atau 999 (Semua)
const isMarkingAllPresent = ref(false)

// Counter Reaktif Filter
const presentCount = computed(() => studentList.value.filter(s => s.attendance_status === 'present').length)
const absentCount = computed(() => studentList.value.filter(s => s.attendance_status !== 'present').length)
const inProgressCount = computed(() => studentList.value.filter(s => s.attempt_status === 'in_progress').length)
const lockedCount = computed(() => studentList.value.filter(s => s.attempt_status === 'locked_disconnect').length)
const submittedCount = computed(() => studentList.value.filter(s => s.attempt_status === 'submitted').length)

// Handler Urut Kolom
const handleSort = (column) => {
  if (sortColumn.value === column) {
    sortDirection.value = sortDirection.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortColumn.value = column
    sortDirection.value = 'asc'
  }
}

// Filter Siswa (Pencarian & Status)
const filteredStudents = computed(() => {
  const list = [...studentList.value]
  const q = searchQuery.value.toLowerCase().trim()

  return list.filter(stu => {
    if (q) {
      const matchName = stu.student_name?.toLowerCase().includes(q)
      const matchNisn = stu.student_nisn?.toLowerCase().includes(q)
      const matchUsername = stu.student_username?.toLowerCase().includes(q)
      const matchClass = stu.student_class?.toLowerCase().includes(q)
      const seatStr = String(stu.seat_number)
      const matchSeat = seatStr === q || `#${seatStr}` === q || seatStr.includes(q)
      if (!matchName && !matchNisn && !matchUsername && !matchClass && !matchSeat) {
        return false
      }
    }

    if (attendanceFilter.value !== 'all') {
      if (attendanceFilter.value === 'present' && stu.attendance_status !== 'present') return false
      if (attendanceFilter.value === 'absent' && stu.attendance_status === 'present') return false
    }

    if (statusFilter.value !== 'all') {
      if (stu.attempt_status !== statusFilter.value) return false
    }

    return true
  })
})

// Data Siswa Terurut
const sortedStudents = computed(() => {
  const list = [...filteredStudents.value]

  list.sort((a, b) => {
    let valA = a[sortColumn.value]
    let valB = b[sortColumn.value]

    if (valA === null || valA === undefined) valA = ''
    if (valB === null || valB === undefined) valB = ''

    if (typeof valA === 'number' && typeof valB === 'number') {
      return sortDirection.value === 'asc' ? valA - valB : valB - valA
    }

    const strA = String(valA).toLowerCase()
    const strB = String(valB).toLowerCase()

    if (strA < strB) return sortDirection.value === 'asc' ? -1 : 1
    if (strA > strB) return sortDirection.value === 'asc' ? 1 : -1
    return 0
  })

  return list
})

const totalStudents = computed(() => sortedStudents.value.length)

const totalPages = computed(() => {
  if (perPage.value >= 999) return 1
  return Math.ceil(totalStudents.value / perPage.value) || 1
})

const paginatedStudents = computed(() => {
  if (perPage.value >= 999) return sortedStudents.value
  const start = (currentPage.value - 1) * perPage.value
  return sortedStudents.value.slice(start, start + perPage.value)
})

const changePage = (page) => {
  if (page < 1 || page > totalPages.value) return
  currentPage.value = page
}

// Reset halaman saat query/filter berubah
watch([searchQuery, attendanceFilter, statusFilter, perPage], () => {
  currentPage.value = 1
})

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

// Aksi Tandai Semua Hadir Sekaligus
const handleMarkAllPresent = async () => {
  const unmarked = studentList.value.filter(s => s.attendance_status !== 'present')
  if (unmarked.length === 0) {
    toastStore.info('Kehadiran Lengkap', 'Seluruh siswa di ruangan ini telah berstatus Hadir.')
    return
  }

  const confirmed = await confirmStore.ask({
    title: 'Konfirmasi Kehadiran Massal',
    message: `Tandai seluruh ${unmarked.length} siswa yang belum hadir sebagai Hadir di ruangan ini?`,
    confirmText: 'Tandai Hadir Semua',
    confirmVariant: 'primary'
  })
  if (!confirmed) return

  isMarkingAllPresent.value = true
  try {
    for (const stu of unmarked) {
      await examCenterApi.updateStudentAttendance(stu.attempt_id, { attendance_status: 'present' })
      stu.attendance_status = 'present'
    }
    toastStore.success('Kehadiran Diperbarui', `${unmarked.length} siswa berhasil ditandai Hadir.`)
    if (activeRoomId.value) {
      await fetchConsoleData(activeRoomId.value)
    }
  } catch (err) {
    console.error('Gagal memperbarui kehadiran massal:', err)
    toastStore.error('Gagal Memperbarui', 'Terjadi kendala saat memperbarui status kehadiran.')
  } finally {
    isMarkingAllPresent.value = false
  }
}
</script>

<template>
  <TeacherLayout>
    <div class="space-y-6 pb-12">
      <!-- Loading Penugasan -->
      <div v-if="isLoadingAssignments" class="py-16 text-center text-xs text-brand-muted">
        <RefreshCw class="w-5 h-5 animate-spin mx-auto mb-2 text-brand-primary" />
        Memeriksa jadwal penugasan pengawas Anda...
      </div>

      <!-- KONDISI 1: ADA PENUGASAN AKTIF HARI INI (LIVE PROCTOR CONSOLE) -->
      <div v-else-if="hasActiveAssignmentToday" class="space-y-6">
        <!-- Top Header & Banner Sesi Hari Ini -->
        <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 border-b border-brand-border/60 pb-5">
          <div>
            <div class="flex items-center gap-2">
              <h1 class="text-2xl font-bold tracking-tight text-brand-dark">Pengawasan Ujian Sekolah</h1>
              <span class="px-2 py-0.5 rounded text-[10px] font-bold bg-emerald-100 text-emerald-800 border border-emerald-300">
                Sesi Hari Ini
              </span>
            </div>
            <p class="text-xs sm:text-sm text-brand-muted mt-0.5">
              Rilis token ujian ruangan, pantau nomor meja siswa live, tangani kendala login, dan sahkan Berita Acara (BAP).
            </p>
          </div>

          <div class="flex items-center gap-2 self-start sm:self-auto">
            <button
              @click="fetchConsoleData(activeRoomId)"
              class="inline-flex items-center gap-1.5 px-3 py-1.5 text-xs font-semibold rounded-md border border-brand-border bg-brand-surface text-brand-dark hover:bg-brand-cream transition-colors shadow-2xs cursor-pointer"
              title="Muat Ulang Status Live"
            >
              <RefreshCw class="w-3.5 h-3.5" :class="{ 'animate-spin': isLoadingConsole }" />
              <span>Segarkan</span>
            </button>
          </div>
        </div>

        <!-- Selector Penugasan Hari Ini (jika memiliki lebih dari 1 ruangan hari ini) -->
        <div v-if="todayAssignments.length > 1" class="flex flex-wrap items-center gap-2 border-b border-brand-border pb-3">
          <span class="text-xs font-bold text-brand-muted">Pilih Ruang Hari Ini:</span>
          <button
            v-for="asg in todayAssignments"
            :key="asg.schedule_room_id || asg.id"
            @click="selectAssignment(asg)"
            class="px-3 py-1.5 rounded-md text-xs font-semibold transition-colors cursor-pointer border flex items-center gap-1.5"
            :class="activeRoomId === (asg.schedule_room_id || asg.id)
              ? 'bg-brand-primary text-white border-brand-primary shadow-2xs'
              : 'bg-brand-surface text-brand-dark border-brand-border hover:bg-brand-cream'"
          >
            <span>{{ asg.room_name }} - {{ asg.subject_name }} ({{ asg.session_name }})</span>
          </button>
        </div>

        <!-- Banner Info Ruangan & Stasiun Token (TOKEN STATION) -->
        <div class="grid grid-cols-1 lg:grid-cols-12 gap-5">
          <!-- Kolom Kiri: Rincian Jadwal & Ruangan (7 Cols) -->
          <div class="lg:col-span-7 bg-brand-surface border border-brand-border rounded-lg p-5 space-y-4 shadow-2xs">
            <div class="flex items-center justify-between border-b border-brand-border/60 pb-3">
              <div>
                <span class="text-[10px] font-bold uppercase tracking-wider text-brand-muted block">
                  {{ selectedAssignment?.event_title }}
                </span>
                <h2 class="text-lg font-bold text-brand-dark">{{ selectedAssignment?.subject_name }}</h2>
              </div>
              <span
                class="inline-flex items-center px-2.5 py-1 rounded text-[11px] font-bold border tracking-wider"
                :class="getRoomStatusBadge().class"
              >
                <span
                  v-if="getRoomStatusBadge().isActive"
                  class="w-1.5 h-1.5 rounded-full bg-emerald-600 animate-pulse mr-1.5"
                ></span>
                {{ getRoomStatusBadge().label }}
              </span>
            </div>

            <div class="grid grid-cols-2 sm:grid-cols-3 gap-3 text-xs">
              <div>
                <span class="text-[11px] text-brand-muted block">Ruang Ujian:</span>
                <div class="font-bold text-brand-dark flex items-center gap-1 mt-0.5">
                  <span>{{ selectedAssignment?.room_name }}</span>
                </div>
                <span class="text-[10px] text-brand-muted font-mono">{{ selectedAssignment?.room_code }}</span>
              </div>

              <div>
                <span class="text-[11px] text-brand-muted block">Sesi Waktu:</span>
                <div class="font-bold text-brand-dark flex items-center gap-1 mt-0.5">
                  <span>{{ selectedAssignment?.session_name }}</span>
                </div>
                <span class="text-[10px] text-brand-muted">{{ selectedAssignment?.start_time }} - {{ selectedAssignment?.end_time }} WIB</span>
              </div>

              <div>
                <span class="text-[11px] text-brand-muted block">Tanggal:</span>
                <div class="font-bold text-brand-dark flex items-center gap-1 mt-0.5">
                  <span>{{ selectedAssignment?.exam_date }}</span>
                </div>
              </div>
            </div>

            <!-- Mini Summary Counters -->
            <div class="pt-3 border-t border-brand-border grid grid-cols-4 gap-2 text-center text-xs">
              <div class="p-2 rounded bg-brand-cream/50 border border-brand-border/60">
                <span class="text-[10px] text-brand-muted block">Total Meja</span>
                <span class="text-base font-bold text-brand-dark">{{ roomDetail?.total_allocated || 0 }}</span>
              </div>
              <div class="p-2 rounded bg-emerald-50 border border-emerald-200">
                <span class="text-[10px] text-emerald-700 block">Hadir</span>
                <span class="text-base font-bold text-emerald-800">{{ roomDetail?.present_count || 0 }}</span>
              </div>
              <div class="p-2 rounded bg-blue-50 border border-blue-200">
                <span class="text-[10px] text-blue-700 block">Mengerjakan</span>
                <span class="text-base font-bold text-blue-800">{{ roomDetail?.in_progress_count || 0 }}</span>
              </div>
              <div class="p-2 rounded bg-purple-50 border border-purple-200">
                <span class="text-[10px] text-purple-700 block">Selesai</span>
                <span class="text-base font-bold text-purple-800">{{ roomDetail?.submitted_count || 0 }}</span>
              </div>
            </div>
          </div>

          <!-- Kolom Kanan: RILIS TOKEN RUANGAN (5 Cols) -->
          <div class="lg:col-span-5 bg-gradient-to-br from-brand-surface to-brand-cream/70 border-2 border-brand-border rounded-lg p-5 flex flex-col justify-between shadow-2xs space-y-4">
            <div>
              <div class="flex items-center justify-between">
                <div class="flex items-center gap-2">
                  <KeyRound class="w-5 h-5 text-amber-600" />
                  <h3 class="text-sm font-bold text-brand-dark">Stasiun Token Ruangan</h3>
                </div>
                <span
                  v-if="roomDetail?.is_token_released"
                  class="inline-flex items-center gap-1 text-[10px] font-bold px-2 py-0.5 rounded bg-emerald-100 text-emerald-800"
                >
                  <CheckCircle2 class="w-3 h-3" />
                  Token Aktif
                </span>
                <span
                  v-else
                  class="text-[10px] font-bold px-2 py-0.5 rounded bg-amber-100 text-amber-900"
                >
                  Belum Dirilis
                </span>
              </div>

              <!-- Display Kotak Token Besar -->
              <div class="my-4 text-center p-4 rounded-lg bg-white border-2 border-stone-800 shadow-inner">
                <div class="text-[10px] text-stone-500 font-semibold uppercase tracking-wider mb-1">
                  TOKEN UJIAN RUANG INI
                </div>
                <div class="text-3xl sm:text-4xl font-mono font-black tracking-widest text-brand-dark select-all">
                  {{ roomDetail?.room_token || '------' }}
                </div>
                <div class="text-[10px] text-brand-muted mt-2">
                  Bagikan token ini kepada siswa di ruangan ini saat siap memulai pengerjaan.
                </div>
              </div>
            </div>

            <!-- Tombol Aksi Token & BAP -->
            <div class="space-y-2">
              <div class="flex items-center gap-2">
                <button
                  @click="handleReleaseToken"
                  :disabled="isReleasingToken"
                  class="flex-1 py-2 text-xs font-semibold rounded-md bg-amber-600 text-white hover:bg-amber-700 transition-colors shadow-xs cursor-pointer disabled:opacity-50 flex items-center justify-center gap-1.5"
                >
                  <RefreshCw v-if="isReleasingToken" class="w-3.5 h-3.5 animate-spin" />
                  <KeyRound v-else class="w-3.5 h-3.5" />
                  <span>{{ roomDetail?.is_token_released ? 'Perbarui Token' : 'Rilis Token Sekarang' }}</span>
                </button>

                <button
                  @click="copyToken(roomDetail?.room_token)"
                  :disabled="!roomDetail?.room_token"
                  class="p-2 rounded-md border border-brand-border bg-white hover:bg-brand-cream text-brand-dark cursor-pointer disabled:opacity-40"
                  title="Salin Token"
                >
                  <Copy class="w-4 h-4" />
                </button>
              </div>

              <button
                @click="openBAPModal"
                class="w-full py-2 text-xs font-semibold rounded-md border border-brand-border bg-white hover:bg-brand-cream text-brand-dark transition-colors cursor-pointer flex items-center justify-center gap-1.5"
              >
                <FileText class="w-3.5 h-3.5 text-purple-600" />
                <span>{{ roomDetail?.bap_signed_at ? 'Lihat BAP Resmi' : 'Sahkan Berita Acara (BAP)' }}</span>
              </button>
            </div>
          </div>
        </div>

        <!-- CONTAINER DATATABLE DENAH MEJA & KEHADIRAN SISWA -->
        <div class="bg-brand-surface rounded-lg border border-brand-border overflow-hidden shadow-xs">
          <!-- Header DataTable & Tombol Kehadiran Cepat -->
          <div class="p-4 border-b border-brand-border flex flex-col sm:flex-row sm:items-center justify-between gap-3 bg-white">
            <div>
              <div class="flex items-center gap-2">
                <h3 class="text-sm font-bold text-brand-dark">Denah Meja & Kehadiran Siswa</h3>
                <span class="px-2 py-0.5 rounded text-[11px] font-semibold bg-brand-cream border border-brand-border text-brand-dark">
                  {{ filteredStudents.length }} Peserta
                </span>
                <span
                  v-if="lockedCount > 0"
                  class="px-2 py-0.5 rounded text-[11px] font-bold bg-red-100 text-red-800 border border-red-200 animate-pulse"
                >
                  {{ lockedCount }} Siswa Terkunci
                </span>
              </div>
              <p class="text-xs text-brand-muted mt-0.5">
                Pantau progres jawaban, kelola kehadiran, dan lakukan tindakan pemulihan workstation siswa secara langsung.
              </p>
            </div>

            <div class="flex items-center gap-2 shrink-0">
              <button
                type="button"
                @click="handleMarkAllPresent"
                :disabled="isMarkingAllPresent || studentList.length === 0"
                class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-md border border-brand-border bg-brand-cream/60 hover:bg-brand-cream text-brand-dark text-xs font-semibold transition-colors cursor-pointer disabled:opacity-50 shadow-2xs"
                title="Tandai seluruh siswa yang belum hadir sebagai Hadir"
              >
                <RefreshCw v-if="isMarkingAllPresent" class="w-3.5 h-3.5 animate-spin text-brand-primary" />
                <UserCheck v-else class="w-3.5 h-3.5 text-emerald-700" />
                <span>Tandai Semua Hadir</span>
              </button>
            </div>
          </div>

          <!-- Toolbar Kontrol: Filter Kehadiran, Status CBT, Pilihan Baris, Pencarian, Mode View -->
          <div class="p-3.5 border-b border-brand-border flex flex-col md:flex-row md:items-center justify-between gap-3 bg-brand-cream/30 text-xs">
            <div class="flex flex-wrap items-center gap-3">
              <!-- Filter Kehadiran -->
              <div class="flex items-center gap-1.5 text-brand-muted">
                <span>Kehadiran:</span>
                <select
                  v-model="attendanceFilter"
                  class="px-2.5 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
                >
                  <option value="all">Semua Kehadiran ({{ studentList.length }})</option>
                  <option value="present">Hadir ({{ presentCount }})</option>
                  <option value="absent">Absen ({{ absentCount }})</option>
                </select>
              </div>

              <!-- Filter Status CBT -->
              <div class="flex items-center gap-1.5 text-brand-muted">
                <span>Status CBT:</span>
                <select
                  v-model="statusFilter"
                  class="px-2 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
                >
                  <option value="all">Semua Status ({{ studentList.length }})</option>
                  <option value="in_progress">Sedang Mengerjakan ({{ inProgressCount }})</option>
                  <option value="locked_disconnect">Terkunci / Pelanggaran ({{ lockedCount }})</option>
                  <option value="submitted">Selesai Dikumpulkan ({{ submittedCount }})</option>
                  <option value="not_started">Belum Mulai</option>
                </select>
              </div>

              <!-- Pilihan Jumlah Baris -->
              <div class="flex items-center gap-1.5 text-brand-muted">
                <span>Baris:</span>
                <select
                  v-model="perPage"
                  class="px-2 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
                >
                  <option :value="10">10</option>
                  <option :value="20">20</option>
                  <option :value="50">50</option>
                  <option :value="999">Semua</option>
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
                  placeholder="Cari nama, NISN, meja..."
                  class="w-full pl-8 pr-7 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none placeholder:text-brand-muted/70"
                />
                <button
                  v-if="searchQuery"
                  @click="searchQuery = ''"
                  class="absolute inset-y-0 right-0 flex items-center pr-2 text-brand-muted hover:text-brand-dark cursor-pointer"
                  title="Bersihkan Pencarian"
                >
                  <X class="w-3 h-3" />
                </button>
              </div>

              <!-- Toggle View Mode: Denah Meja (Grid) vs Tabel (List) -->
              <div class="inline-flex rounded border border-brand-border bg-white p-0.5 shrink-0">
                <button
                  @click="viewMode = 'grid'"
                  :class="viewMode === 'grid' ? 'bg-brand-primary text-white' : 'text-brand-muted hover:text-brand-dark'"
                  class="p-1 rounded text-xs transition-colors cursor-pointer"
                  title="Tampilan Denah Meja (Grid)"
                >
                  <LayoutGrid class="w-3.5 h-3.5" />
                </button>
                <button
                  @click="viewMode = 'table'"
                  :class="viewMode === 'table' ? 'bg-brand-primary text-white' : 'text-brand-muted hover:text-brand-dark'"
                  class="p-1 rounded text-xs transition-colors cursor-pointer"
                  title="Tampilan Daftar Tabel"
                >
                  <TableIcon class="w-3.5 h-3.5" />
                </button>
              </div>
            </div>
          </div>

          <!-- Empty Students State (Belum ada siswa sama sekali di ruangan) -->
          <div
            v-if="studentList.length === 0"
            class="py-12 text-center text-xs text-brand-muted"
          >
            <div class="w-10 h-10 rounded-full bg-brand-cream flex items-center justify-center mx-auto mb-2 text-brand-muted">
              <Users class="w-5 h-5 text-brand-muted" />
            </div>
            Belum ada data siswa yang dialokasikan di ruangan ini.
          </div>

          <!-- Empty Filter State (Pencarian atau filter menghasilkan 0 data) -->
          <div
            v-else-if="filteredStudents.length === 0"
            class="py-12 text-center text-xs text-brand-muted"
          >
            <div class="w-10 h-10 rounded-full bg-brand-cream flex items-center justify-center mx-auto mb-2 text-brand-muted">
              <Search class="w-5 h-5 text-brand-muted" />
            </div>
            <p class="font-semibold text-brand-dark">Tidak ada data siswa yang cocok</p>
            <p class="text-[11px] text-brand-muted mt-1">Sesuaikan kata kunci pencarian atau reset filter di atas.</p>
            <button
              @click="searchQuery = ''; attendanceFilter = 'all'; statusFilter = 'all'"
              class="mt-3 px-3 py-1.5 rounded-md border border-brand-border bg-white text-xs font-semibold text-brand-dark hover:bg-brand-cream cursor-pointer shadow-2xs"
            >
              Reset Filter
            </button>
          </div>

          <!-- TAMPILAN 1: GRID VIEW (DENAH MEJA LABORATORIUM) -->
          <div v-else-if="viewMode === 'grid'" class="p-4 grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4 gap-3.5 bg-brand-cream/10">
            <div
              v-for="stu in paginatedStudents"
              :key="stu.attempt_id"
              class="bg-brand-surface border rounded-lg p-3.5 flex flex-col justify-between shadow-2xs transition-colors space-y-3"
              :class="stu.attempt_status === 'locked_disconnect'
                ? 'border-red-400 bg-red-50/20 ring-2 ring-red-400/60'
                : stu.attempt_status === 'in_progress'
                ? 'border-emerald-300 ring-1 ring-emerald-200'
                : stu.attempt_status === 'submitted'
                ? 'border-blue-300 bg-blue-50/20'
                : 'border-brand-border'"
            >
              <!-- Meja & Kelas Header -->
              <div class="flex items-center justify-between">
                <span class="w-8 h-8 rounded-md bg-brand-dark text-white font-black text-sm flex items-center justify-center">
                  #{{ stu.seat_number }}
                </span>

                <div class="flex items-center gap-1.5">
                  <span
                    v-if="stu.violation_count > 0"
                    class="text-[9px] font-bold px-1.5 py-0.5 rounded bg-red-100 text-red-800 border border-red-200"
                  >
                    {{ stu.violation_count }}x Pelanggaran
                  </span>
                  <span class="text-[10px] font-semibold px-2 py-0.5 rounded bg-brand-cream border border-brand-border text-brand-dark">
                    {{ stu.student_class }}
                  </span>
                  <span
                    class="text-[9px] font-bold px-1.5 py-0.5 rounded uppercase"
                    :class="stu.attendance_status === 'present' ? 'bg-emerald-100 text-emerald-800' : 'bg-stone-100 text-stone-600'"
                  >
                    {{ stu.attendance_status === 'present' ? 'Hadir' : 'Absen' }}
                  </span>
                </div>
              </div>

              <!-- Identitas Siswa -->
              <div>
                <div class="text-xs font-bold text-brand-dark line-clamp-1" :title="stu.student_name">
                  {{ stu.student_name }}
                </div>
                <div class="text-[10px] text-brand-muted font-mono">
                  NISN: {{ stu.student_nisn || '-' }}
                </div>
              </div>

              <!-- Status Ujian, Sisa Waktu & Progres -->
              <div class="pt-2 border-t border-brand-border/60 space-y-1.5 text-[11px]">
                <div class="flex items-center justify-between">
                  <span
                    class="inline-flex items-center gap-1 px-2 py-0.5 rounded text-[10px] font-bold border"
                    :class="formatAttemptBadge(stu.attempt_status).class"
                  >
                    <span
                      v-if="stu.attempt_status === 'in_progress'"
                      class="w-1.5 h-1.5 rounded-full bg-emerald-600 animate-pulse"
                    ></span>
                    <span>{{ formatAttemptBadge(stu.attempt_status).label }}</span>
                  </span>
                  <span
                    v-if="stu.attempt_status === 'in_progress'"
                    class="text-[10px] font-mono font-bold"
                    :class="stu.remaining_seconds < 600 ? 'text-red-700 animate-pulse' : 'text-brand-dark'"
                  >
                    {{ formatRemainingTime(stu.remaining_seconds) }}
                  </span>
                </div>

                <div v-if="stu.total_questions > 0" class="flex items-center justify-between text-[10px] text-brand-muted">
                  <span>Progres Soal:</span>
                  <span class="font-mono font-semibold text-brand-dark">{{ stu.total_answered }} / {{ stu.total_questions }}</span>
                </div>

              </div>

              <!-- Baris Aksi Pengawas -->
              <div class="pt-2 border-t border-brand-border flex items-center justify-between gap-1 text-[11px]">
                <button
                  type="button"
                  @click="handleToggleAttendance(stu)"
                  class="px-2 py-1 rounded text-[10px] font-semibold border hover:bg-brand-cream transition-colors cursor-pointer"
                  :class="stu.attendance_status === 'present' ? 'text-stone-600 border-stone-200' : 'text-emerald-700 border-emerald-300 bg-emerald-50'"
                >
                  {{ stu.attendance_status === 'present' ? 'Tandai Absen' : 'Tandai Hadir' }}
                </button>

                <div class="flex items-center gap-1.5">
                  <!-- Tombol Cepat: Buka Kunci (Jika Terkunci Pelanggaran) atau Reset Login (Perangkat) -->
                  <button
                    v-if="stu.attempt_status === 'locked_disconnect'"
                    type="button"
                    @click="openResetModal(stu, 'unlock_exam')"
                    class="inline-flex items-center gap-1 px-2.5 py-1 rounded border border-emerald-300 bg-emerald-50 text-[10px] font-bold text-emerald-800 hover:bg-emerald-100 hover:border-emerald-400 transition-colors cursor-pointer shadow-2xs"
                    title="Buka kunci layar ujian siswa yang terkunci karena pelanggaran"
                  >
                    <KeyRound class="w-3 h-3 text-emerald-700" />
                    <span>Buka Kunci Layar</span>
                  </button>
                  <button
                    v-else
                    type="button"
                    @click="openResetModal(stu, 'reset_login')"
                    class="inline-flex items-center gap-1 px-2 py-1 rounded border border-amber-200 bg-amber-50/70 text-[10px] font-semibold text-amber-900 hover:bg-amber-100 hover:border-amber-300 transition-colors cursor-pointer shadow-2xs"
                    title="Reset sesi perangkat login siswa jika PC restart/pindah komputer"
                  >
                    <RotateCcw class="w-3 h-3 text-amber-700" />
                    <span>Reset Login</span>
                  </button>

                  <!-- Menu Dropdown Aksi Lainnya (Titik Tiga) -->
                  <div class="relative action-dropdown-container">
                    <button
                      type="button"
                      @click.stop="toggleDropdown(stu.attempt_id)"
                      class="p-1 rounded border border-brand-border bg-white text-brand-muted hover:text-brand-dark hover:bg-brand-cream transition-colors cursor-pointer shadow-2xs"
                      :class="{ 'bg-brand-cream text-brand-dark border-brand-primary': activeDropdownAttemptId === stu.attempt_id }"
                      title="Aksi Lainnya"
                    >
                      <MoreVertical class="w-3.5 h-3.5" />
                    </button>

                    <!-- Dropdown Menu -->
                    <div
                      v-if="activeDropdownAttemptId === stu.attempt_id"
                      class="absolute right-0 bottom-full mb-1 w-56 bg-white rounded-md shadow-lg border border-brand-border py-1 z-30 text-left"
                    >
                      <!-- Buka Kunci (Jika Terkunci Pelanggaran) -->
                      <button
                        v-if="stu.attempt_status === 'locked_disconnect'"
                        type="button"
                        @click="openResetModal(stu, 'unlock_exam'); closeDropdown()"
                        class="w-full text-left px-3 py-1.5 text-xs text-emerald-800 hover:bg-emerald-50 flex items-center gap-2 cursor-pointer font-medium"
                      >
                        <KeyRound class="w-3.5 h-3.5 text-emerald-600 shrink-0" />
                        <span>Buka Kunci Layar (Pelanggaran)</span>
                      </button>

                      <!-- Kunci Sesi Layar (Jika Sedang Mengerjakan) -->
                      <button
                        v-if="stu.attempt_status === 'in_progress'"
                        type="button"
                        @click="openResetModal(stu, 'lock_exam'); closeDropdown()"
                        class="w-full text-left px-3 py-1.5 text-xs text-red-700 hover:bg-red-50 flex items-center gap-2 cursor-pointer font-medium"
                      >
                        <Lock class="w-3.5 h-3.5 text-red-600 shrink-0" />
                        <span>Kunci Layar (Pelanggaran)</span>
                      </button>

                      <!-- Reset Perangkat / Login Ulang (Bisa untuk semua) -->
                      <button
                        type="button"
                        @click="openResetModal(stu, 'reset_login'); closeDropdown()"
                        class="w-full text-left px-3 py-1.5 text-xs text-amber-900 hover:bg-amber-50 flex items-center gap-2 cursor-pointer font-medium"
                      >
                        <RotateCcw class="w-3.5 h-3.5 text-amber-700 shrink-0" />
                        <span>Reset Login (Lepas Perangkat)</span>
                      </button>

                      <div class="border-t border-brand-border/60 my-1"></div>

                      <!-- Submit Paksa (Hanya aktif jika sedang berlangsung / terputus) -->
                      <button
                        v-if="stu.attempt_status === 'in_progress' || stu.attempt_status === 'locked_disconnect'"
                        type="button"
                        @click="openResetModal(stu, 'force_submit'); closeDropdown()"
                        class="w-full text-left px-3 py-1.5 text-xs text-brand-dark hover:bg-brand-cream flex items-center gap-2 cursor-pointer font-medium"
                      >
                        <CheckCircle2 class="w-3.5 h-3.5 text-blue-600 shrink-0" />
                        <span>Selesaikan Ujian (Submit)</span>
                      </button>

                      <!-- Reset Total Ujian (Hapus Jawaban) -->
                      <button
                        type="button"
                        @click="openResetModal(stu, 'reset_exam'); closeDropdown()"
                        class="w-full text-left px-3 py-1.5 text-xs text-red-700 hover:bg-red-50 flex items-center gap-2 cursor-pointer font-medium"
                      >
                        <AlertCircle class="w-3.5 h-3.5 text-red-600 shrink-0" />
                        <span>Reset Ujian dari Awal</span>
                      </button>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- TAMPILAN 2: TABLE VIEW (DATATABLE LENGKAP) -->
          <div v-else class="overflow-x-auto w-full">
            <table class="min-w-[1050px] w-full text-left border-collapse">
              <thead>
                <tr class="border-b border-brand-border bg-brand-cream/60 text-brand-muted text-[11px] uppercase tracking-wider font-semibold">
                  <th
                    @click="handleSort('seat_number')"
                    class="py-2.5 px-3 text-center w-16 whitespace-nowrap cursor-pointer hover:bg-brand-cream transition-colors"
                  >
                    <div class="flex items-center justify-center gap-1">
                      <span>Meja</span>
                      <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                    </div>
                  </th>
                  <th
                    @click="handleSort('student_name')"
                    class="py-2.5 px-3 min-w-[200px] whitespace-nowrap cursor-pointer hover:bg-brand-cream transition-colors"
                  >
                    <div class="flex items-center gap-1">
                      <span>Nama Siswa</span>
                      <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                    </div>
                  </th>
                  <th
                    @click="handleSort('attendance_status')"
                    class="py-2.5 px-3 text-center min-w-[110px] whitespace-nowrap cursor-pointer hover:bg-brand-cream transition-colors"
                  >
                    <div class="flex items-center justify-center gap-1">
                      <span>Kehadiran</span>
                      <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                    </div>
                  </th>
                  <th
                    @click="handleSort('attempt_status')"
                    class="py-2.5 px-3 text-center min-w-[130px] whitespace-nowrap cursor-pointer hover:bg-brand-cream transition-colors"
                  >
                    <div class="flex items-center justify-center gap-1">
                      <span>Status CBT</span>
                      <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                    </div>
                  </th>
                  <th
                    @click="handleSort('started_at')"
                    class="py-2.5 px-3 text-center min-w-[110px] whitespace-nowrap cursor-pointer hover:bg-brand-cream transition-colors"
                  >
                    <div class="flex items-center justify-center gap-1">
                      <span>Waktu Mulai</span>
                      <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                    </div>
                  </th>
                  <th
                    @click="handleSort('finished_at')"
                    class="py-2.5 px-3 text-center min-w-[120px] whitespace-nowrap cursor-pointer hover:bg-brand-cream transition-colors"
                  >
                    <div class="flex items-center justify-center gap-1">
                      <span>Waktu Selesai</span>
                      <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                    </div>
                  </th>
                  <th
                    @click="handleSort('remaining_seconds')"
                    class="py-2.5 px-3 text-center min-w-[100px] whitespace-nowrap cursor-pointer hover:bg-brand-cream transition-colors"
                  >
                    <div class="flex items-center justify-center gap-1">
                      <span>Sisa Waktu</span>
                      <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                    </div>
                  </th>
                  <th
                    @click="handleSort('total_answered')"
                    class="py-2.5 px-3 text-center min-w-[130px] whitespace-nowrap cursor-pointer hover:bg-brand-cream transition-colors"
                  >
                    <div class="flex items-center justify-center gap-1">
                      <span>Progres Jawaban</span>
                      <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                    </div>
                  </th>
                  <th class="py-2.5 px-3 text-right min-w-[160px] whitespace-nowrap">
                    Aksi Pengawas
                  </th>
                </tr>
              </thead>
              <tbody class="divide-y divide-brand-border text-xs">
                <tr
                  v-for="stu in paginatedStudents"
                  :key="stu.attempt_id"
                  class="hover:bg-brand-cream/30 transition-colors"
                  :class="{ 'bg-amber-50/40': stu.attempt_status === 'locked_disconnect' }"
                >
                  <!-- Nomor Meja -->
                  <td class="py-2.5 px-3 text-center font-mono font-bold text-brand-dark whitespace-nowrap">
                    <span class="inline-block px-1.5 py-0.5 rounded bg-brand-cream border border-brand-border text-[11px]">
                      #{{ stu.seat_number || '-' }}
                    </span>
                  </td>

                  <!-- Identitas Siswa -->
                  <td class="py-2.5 px-3 whitespace-nowrap">
                    <div class="font-semibold text-brand-dark">{{ stu.student_name }}</div>
                    <div class="text-[11px] text-brand-muted font-normal">
                      {{ stu.student_nisn || stu.student_username || '-' }} &bull; {{ stu.student_class || '-' }}
                    </div>
                  </td>

                  <!-- Kehadiran -->
                  <td class="py-2.5 px-3 text-center whitespace-nowrap">
                    <button
                      type="button"
                      @click="handleToggleAttendance(stu)"
                      class="px-2 py-0.5 rounded text-[10px] font-bold border cursor-pointer transition-colors"
                      :class="stu.attendance_status === 'present' ? 'bg-emerald-50 text-emerald-800 border-emerald-300 hover:bg-emerald-100' : 'bg-stone-50 text-stone-600 border-stone-200 hover:bg-stone-100'"
                      title="Klik untuk mengubah status kehadiran siswa"
                    >
                      {{ stu.attendance_status === 'present' ? 'HADIR' : 'ABSEN' }}
                    </button>
                  </td>

                  <!-- Status CBT -->
                  <td class="py-2.5 px-3 text-center whitespace-nowrap">
                    <div class="inline-flex items-center gap-1.5">
                      <span
                        class="inline-flex items-center gap-1 px-2 py-0.5 rounded border text-[11px] font-semibold"
                        :class="formatAttemptBadge(stu.attempt_status).class"
                      >
                        <span
                          v-if="stu.attempt_status === 'in_progress'"
                          class="w-1.5 h-1.5 rounded-full bg-emerald-600 animate-pulse"
                        ></span>
                        <span>{{ formatAttemptBadge(stu.attempt_status).label }}</span>
                      </span>
                      <span
                        v-if="stu.violation_count > 0"
                        class="px-1.5 py-0.5 rounded text-[10px] font-bold bg-red-100 text-red-800 border border-red-200"
                        :title="`${stu.violation_count} kali pelanggaran disiplin terdeteksi`"
                      >
                        {{ stu.violation_count }}x
                      </span>
                    </div>
                  </td>

                  <!-- Waktu Mulai -->
                  <td class="py-2.5 px-3 text-center font-mono text-[11px] text-brand-dark whitespace-nowrap">
                    <span v-if="stu.started_at" class="font-medium">
                      {{ formatTimeOnly(stu.started_at) }}
                    </span>
                    <span v-else class="text-brand-muted">-</span>
                  </td>

                  <!-- Waktu Selesai -->
                  <td class="py-2.5 px-3 text-center font-mono text-[11px] whitespace-nowrap">
                    <span
                      :class="stu.attempt_status === 'submitted'
                        ? 'text-blue-700 font-bold'
                        : (stu.attempt_status === 'in_progress' ? 'text-stone-700 font-medium' : 'text-brand-muted')"
                    >
                      {{ getFormattedFinishTime(stu) }}
                    </span>
                  </td>

                  <!-- Sisa Waktu -->
                  <td class="py-2.5 px-3 text-center font-mono whitespace-nowrap">
                    <span
                      v-if="stu.attempt_status === 'in_progress'"
                      class="text-xs font-bold"
                      :class="stu.remaining_seconds < 600 ? 'text-red-700 animate-pulse' : 'text-brand-dark'"
                    >
                      {{ formatRemainingTime(stu.remaining_seconds) }}
                    </span>
                    <span v-else-if="stu.attempt_status === 'submitted'" class="text-blue-700 text-xs font-semibold">
                      Selesai
                    </span>
                    <span v-else class="text-brand-muted text-xs">
                      -
                    </span>
                  </td>

                  <!-- Progres Jawaban -->
                  <td class="py-2.5 px-3 text-center whitespace-nowrap">
                    <div v-if="stu.total_questions > 0" class="flex flex-col items-center">
                      <span class="font-mono text-xs font-semibold text-brand-dark">
                        {{ stu.total_answered }} / {{ stu.total_questions }}
                      </span>
                      <div class="w-16 bg-gray-200 rounded-full h-1 mt-1 overflow-hidden">
                        <div
                          class="bg-brand-primary h-1 rounded-full transition-all"
                          :style="{ width: `${Math.min(100, Math.round((stu.total_answered / stu.total_questions) * 100))}%` }"
                        ></div>
                      </div>
                    </div>
                    <span v-else class="text-brand-muted text-[11px]">-</span>
                  </td>

                  <!-- Aksi Pengawas -->
                  <td class="py-2.5 px-3 text-right whitespace-nowrap">
                    <div class="flex items-center justify-end gap-1.5">
                      <!-- Tombol Cepat: Buka Kunci (Jika Terkunci Pelanggaran) atau Reset Login (Perangkat) -->
                      <button
                        v-if="stu.attempt_status === 'locked_disconnect'"
                        type="button"
                        @click="openResetModal(stu, 'unlock_exam')"
                        class="inline-flex items-center gap-1 px-2.5 py-1 rounded border border-emerald-300 bg-emerald-50 text-[11px] font-bold text-emerald-800 hover:bg-emerald-100 hover:border-emerald-400 transition-colors cursor-pointer shadow-2xs"
                        title="Buka kunci layar ujian siswa yang terkunci karena pelanggaran"
                      >
                        <KeyRound class="w-3 h-3 text-emerald-700" />
                        <span>Buka Kunci Layar</span>
                      </button>
                      <button
                        v-else
                        type="button"
                        @click="openResetModal(stu, 'reset_login')"
                        class="inline-flex items-center gap-1 px-2 py-1 rounded border border-amber-200 bg-amber-50/70 text-[11px] font-semibold text-amber-900 hover:bg-amber-100 hover:border-amber-300 transition-colors cursor-pointer shadow-2xs"
                        title="Reset sesi perangkat login siswa jika PC restart/pindah komputer"
                      >
                        <RotateCcw class="w-3 h-3 text-amber-700" />
                        <span>Reset Login</span>
                      </button>

                      <!-- Menu Dropdown Aksi Lainnya (Titik Tiga) -->
                      <div class="relative action-dropdown-container">
                        <button
                          type="button"
                          @click.stop="toggleDropdown(stu.attempt_id)"
                          class="p-1 rounded border border-brand-border bg-white text-brand-muted hover:text-brand-dark hover:bg-brand-cream transition-colors cursor-pointer shadow-2xs"
                          :class="{ 'bg-brand-cream text-brand-dark border-brand-primary': activeDropdownAttemptId === stu.attempt_id }"
                          title="Aksi Lainnya"
                        >
                          <MoreVertical class="w-3.5 h-3.5" />
                        </button>

                        <!-- Dropdown Menu -->
                        <div
                          v-if="activeDropdownAttemptId === stu.attempt_id"
                          class="absolute right-0 top-full mt-1 w-56 bg-white rounded-md shadow-lg border border-brand-border py-1 z-30 text-left"
                        >
                          <!-- Buka Kunci (Jika Terkunci Pelanggaran) -->
                          <button
                            v-if="stu.attempt_status === 'locked_disconnect'"
                            type="button"
                            @click="openResetModal(stu, 'unlock_exam'); closeDropdown()"
                            class="w-full text-left px-3 py-1.5 text-xs text-emerald-800 hover:bg-emerald-50 flex items-center gap-2 cursor-pointer font-medium"
                          >
                            <KeyRound class="w-3.5 h-3.5 text-emerald-600 shrink-0" />
                            <span>Buka Kunci Layar (Pelanggaran)</span>
                          </button>

                          <!-- Kunci Sesi Layar (Jika Sedang Mengerjakan) -->
                          <button
                            v-if="stu.attempt_status === 'in_progress'"
                            type="button"
                            @click="openResetModal(stu, 'lock_exam'); closeDropdown()"
                            class="w-full text-left px-3 py-1.5 text-xs text-red-700 hover:bg-red-50 flex items-center gap-2 cursor-pointer font-medium"
                          >
                            <Lock class="w-3.5 h-3.5 text-red-600 shrink-0" />
                            <span>Kunci Layar (Pelanggaran)</span>
                          </button>

                          <!-- Reset Perangkat / Login Ulang (Bisa untuk semua) -->
                          <button
                            type="button"
                            @click="openResetModal(stu, 'reset_login'); closeDropdown()"
                            class="w-full text-left px-3 py-1.5 text-xs text-amber-900 hover:bg-amber-50 flex items-center gap-2 cursor-pointer font-medium"
                          >
                            <RotateCcw class="w-3.5 h-3.5 text-amber-700 shrink-0" />
                            <span>Reset Login (Lepas Perangkat)</span>
                          </button>

                          <div class="border-t border-brand-border/60 my-1"></div>

                          <!-- Submit Paksa (Hanya aktif jika sedang berlangsung / terputus) -->
                          <button
                            v-if="stu.attempt_status === 'in_progress' || stu.attempt_status === 'locked_disconnect'"
                            type="button"
                            @click="openResetModal(stu, 'force_submit'); closeDropdown()"
                            class="w-full text-left px-3 py-1.5 text-xs text-brand-dark hover:bg-brand-cream flex items-center gap-2 cursor-pointer font-medium"
                          >
                            <CheckCircle2 class="w-3.5 h-3.5 text-blue-600 shrink-0" />
                            <span>Selesaikan Ujian (Submit)</span>
                          </button>

                          <!-- Reset Total Ujian (Hapus Jawaban) -->
                          <button
                            type="button"
                            @click="openResetModal(stu, 'reset_exam'); closeDropdown()"
                            class="w-full text-left px-3 py-1.5 text-xs text-red-700 hover:bg-red-50 flex items-center gap-2 cursor-pointer font-medium"
                          >
                            <AlertCircle class="w-3.5 h-3.5 text-red-600 shrink-0" />
                            <span>Reset Ujian dari Awal</span>
                          </button>
                        </div>
                      </div>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <!-- Footer Pagination -->
          <div class="p-3.5 border-t border-brand-border bg-brand-cream/30 flex flex-col sm:flex-row items-center justify-between gap-2 text-xs">
            <p class="text-brand-muted">
              Menampilkan {{ totalStudents === 0 ? 0 : (currentPage - 1) * perPage + 1 }}
              sampai {{ Math.min(currentPage * perPage, totalStudents) }}
              dari {{ totalStudents }} siswa
            </p>
            <div class="flex items-center gap-1">
              <button
                @click="changePage(currentPage - 1)"
                :disabled="currentPage === 1"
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
                :disabled="currentPage >= totalPages"
                class="px-2.5 py-1 rounded border border-brand-border bg-white text-brand-dark hover:bg-brand-cream disabled:opacity-40 cursor-pointer"
              >
                Selanjutnya
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- KONDISI 2: TIDAK ADA JADWAL PENGAWASAN HARI INI (TETAPI MEMILIKI JADWAL/RIWAYAT) -->
      <div v-else-if="assignments.length > 0" class="space-y-6">
        <!-- Header Non-Aktif -->
        <div class="border-b border-brand-border/60 pb-5">
          <h1 class="text-2xl font-bold tracking-tight text-brand-dark">Pengawasan Ujian Sekolah</h1>
          <p class="text-xs sm:text-sm text-brand-muted mt-0.5">
            Stasiun pemantauan live dan rilis token hanya aktif pada hari pelaksanaan ujian yang dijadwalkan.
          </p>
        </div>

        <!-- Kartu Pemberitahuan Ramah -->
        <div class="bg-brand-surface border border-brand-border rounded-lg p-6 sm:p-8 shadow-2xs flex flex-col sm:flex-row items-start sm:items-center gap-5">
          <div class="w-14 h-14 rounded-full bg-brand-cream flex items-center justify-center shrink-0 text-brand-muted border border-brand-border">
            <CalendarDays class="w-7 h-7 text-brand-primary" />
          </div>
          <div class="space-y-1.5 flex-1">
            <div class="flex flex-wrap items-center gap-2">
              <h3 class="text-base font-bold text-brand-dark">Tidak Ada Jadwal Pengawasan Hari Ini</h3>
              <span class="px-2 py-0.5 rounded text-[11px] font-semibold bg-stone-100 text-stone-600 border border-stone-200">
                {{ formatIndonesianDate(todayDateString) }}
              </span>
            </div>
            <p class="text-xs text-brand-muted leading-relaxed max-w-2xl">
              Anda tidak memiliki jadwal pengawasan ujian yang aktif pada hari ini. Workstation nomor meja live, stasiun rilis token, dan kontrol reset siswa akan otomatis aktif saat memasuki tanggal dan sesi ujian yang Anda ampu.
            </p>
          </div>
          <router-link
            to="/teacher"
            class="px-4 py-2 rounded-md text-xs font-semibold text-brand-dark bg-brand-cream border border-brand-border hover:bg-brand-sand transition-colors shadow-2xs cursor-pointer shrink-0"
          >
            Ke Dashboard
          </router-link>
        </div>

        <!-- Jadwal Pengawasan Mendatang (Jika Ada) -->
        <div v-if="upcomingAssignments.length > 0" class="space-y-3">
          <div class="flex items-center gap-2">
            <Clock class="w-4 h-4 text-brand-primary" />
            <h3 class="text-sm font-bold text-brand-dark">Jadwal Pengawasan Mendatang:</h3>
          </div>
          <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-3.5">
            <div
              v-for="asg in upcomingAssignments"
              :key="asg.schedule_room_id || asg.id"
              class="bg-brand-surface border border-brand-border rounded-lg p-4 space-y-2 shadow-2xs"
            >
              <div class="flex items-center justify-between text-xs">
                <span class="font-bold text-brand-primary">{{ asg.subject_name }}</span>
                <span class="px-1.5 py-0.5 rounded text-[10px] font-semibold bg-blue-50 text-blue-700 border border-blue-200">
                  Mendatang
                </span>
              </div>
              <div class="text-xs space-y-1 text-brand-muted">
                <div>Tanggal: <strong class="text-brand-dark">{{ formatIndonesianDate(asg.exam_date) }}</strong></div>
                <div>Ruang: <strong class="text-brand-dark">{{ asg.room_name }}</strong> ({{ asg.room_code }})</div>
                <div>Sesi: <strong class="text-brand-dark">{{ asg.session_name }}</strong> ({{ asg.start_time }} - {{ asg.end_time }} WIB)</div>
              </div>
            </div>
          </div>
        </div>

        <!-- Riwayat Pengawasan Selesai (Jika Ada) -->
        <div v-if="pastAssignments.length > 0" class="space-y-3">
          <div class="flex items-center justify-between">
            <div class="flex items-center gap-2">
              <CheckCircle2 class="w-4 h-4 text-emerald-600" />
              <h3 class="text-sm font-bold text-brand-dark">Riwayat Pengawasan Selesai:</h3>
            </div>
            <span class="text-xs text-brand-muted">{{ pastAssignments.length }} Sesi Pengawasan</span>
          </div>

          <div class="bg-brand-surface border border-brand-border rounded-lg overflow-hidden shadow-2xs">
            <table class="w-full text-left text-xs text-brand-dark">
              <thead class="bg-brand-cream/70 text-brand-muted border-b border-brand-border">
                <tr>
                  <th class="py-2.5 px-3">Tanggal Ujian</th>
                  <th class="py-2.5 px-3">Mata Pelajaran</th>
                  <th class="py-2.5 px-3">Ruangan Lab</th>
                  <th class="py-2.5 px-3">Sesi Waktu</th>
                  <th class="py-2.5 px-3 text-center">Status Sesi</th>
                  <th class="py-2.5 px-3 text-center">Berita Acara (BAP)</th>
                  <th class="py-2.5 px-3 text-right">Aksi</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-brand-border">
                <tr v-for="asg in pastAssignments" :key="asg.schedule_room_id || asg.id" class="hover:bg-brand-cream/30">
                  <td class="py-2.5 px-3 font-semibold text-brand-dark">{{ formatIndonesianDate(asg.exam_date) }}</td>
                  <td class="py-2.5 px-3 font-bold text-brand-dark">{{ asg.subject_name }}</td>
                  <td class="py-2.5 px-3 text-brand-muted">{{ asg.room_name }}</td>
                  <td class="py-2.5 px-3">{{ asg.session_name }} ({{ asg.start_time }} - {{ asg.end_time }} WIB)</td>
                  <td class="py-2.5 px-3 text-center">
                    <span class="px-2 py-0.5 rounded text-[10px] font-bold bg-stone-100 text-stone-700 border border-stone-200 uppercase">
                      Selesai
                    </span>
                  </td>
                  <td class="py-2.5 px-3 text-center">
                    <span
                      v-if="asg.bap_signed_at"
                      class="px-2 py-0.5 rounded text-[10px] font-bold bg-emerald-50 text-emerald-800 border border-emerald-200"
                    >
                      Disahkan
                    </span>
                    <span v-else class="text-stone-400 font-mono">-</span>
                  </td>
                  <td class="py-2.5 px-3 text-right">
                    <button
                      @click="viewPastBAP(asg)"
                      class="px-2.5 py-1 text-[11px] font-semibold rounded border border-brand-border bg-white hover:bg-brand-cream text-brand-dark transition-colors cursor-pointer flex items-center gap-1.5 ml-auto shadow-2xs"
                    >
                      <FileText class="w-3.5 h-3.5 text-purple-600" />
                      <span>Lihat BAP</span>
                    </button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>

      <!-- KONDISI 3: BELUM PERNAH DITUGASKAN SAMA SEKALI -->
      <div
        v-else
        class="bg-brand-surface border border-brand-border rounded-lg p-10 text-center space-y-4 max-w-md mx-auto my-8"
      >
        <div class="w-12 h-12 rounded-full bg-brand-cream flex items-center justify-center mx-auto text-brand-muted">
          <ShieldCheck class="w-6 h-6 text-brand-muted" />
        </div>
        <div class="space-y-1">
          <h3 class="text-sm font-bold text-brand-dark">Tidak Ada Jadwal Pengawasan Aktif</h3>
          <p class="text-xs text-brand-muted leading-relaxed">
            Akun Anda saat ini belum ditugaskan sebagai pengawas ruangan pada jadwal ujian mana pun. Silakan hubungi panitia ujian sekolah jika Anda dijadwalkan mengawas.
          </p>
        </div>
        <div class="pt-2">
          <router-link
            to="/teacher"
            class="inline-flex items-center gap-2 px-4 py-2 rounded-md text-xs font-semibold text-brand-dark bg-brand-cream border border-brand-border hover:bg-brand-sand transition-colors shadow-2xs cursor-pointer"
          >
            Kembali ke Dashboard
          </router-link>
        </div>
      </div>
    </div>

    <!-- MODAL: AKSI RESET PENGAWAS (BUKA KUNCI / RESET LOGIN / FORCE SUBMIT / RESET TOTAL) -->
    <BaseModal
      :isOpen="showResetModal"
      :title="resetModalTitle"
      @close="showResetModal = false"
    >
      <div class="space-y-4 text-xs">
        <div
          class="p-3 rounded-md border"
          :class="resetActionType === 'unlock_exam' ? 'bg-emerald-50 border-emerald-200 text-emerald-900' : resetActionType === 'reset_login' ? 'bg-amber-50 border-amber-200 text-amber-900' : resetActionType === 'force_submit' ? 'bg-blue-50 border-blue-200 text-blue-900' : 'bg-red-50 border-red-200 text-red-900'"
        >
          <div class="font-bold text-sm mb-1">
            {{ targetStudent?.student_name }} (Meja #{{ targetStudent?.seat_number }} - {{ targetStudent?.student_class }})
          </div>
          <p v-if="resetActionType === 'unlock_exam'">
            Aksi ini akan <strong>membuka kembali lembar pengerjaan siswa</strong> yang sebelumnya terkunci di komputernya karena pelanggaran disiplin/layar. Siswa dapat <strong>langsung melanjutkan ujian di komputernya tanpa perlu login ulang atau memasukkan token kembali</strong>. Seluruh jawaban tersimpan aman.
          </p>
          <p v-else-if="resetActionType === 'lock_exam'">
            Aksi ini akan <strong>langsung membekukan lembar ujian siswa</strong> di komputernya menjadi layar merah terkunci karena terdeteksi pelanggaran disiplin di ruangan ujian.
          </p>
          <p v-else-if="resetActionType === 'reset_login'">
            Aksi ini akan <strong>melepaskan ikatan token perangkat (Device Binding & IP)</strong> sebelumnya. Gunakan aksi ini jika <strong>laptop/PC siswa mati, restart, atau siswa berpindah ke komputer lab cadangan</strong>. Siswa kemudian dapat login kembali dari awal di komputer baru. Seluruh jawaban tersimpan TIDAK akan hilang.
          </p>
          <p v-else-if="resetActionType === 'force_submit'">
            Aksi ini akan <strong>mengunci dan mengakhiri sesi pengerjaan siswa secara permanen</strong> dengan seluruh jawaban yang telah tersimpan. Sistem akan otomatis menghitung nilai pilihan ganda. Gunakan aksi ini jika waktu sesi ujian telah berakhir atau siswa telah meninggalkan ruangan.
          </p>
          <p v-else>
            PERINGATAN KERAS: Aksi ini akan <strong>MENGHAPUS SELURUH JAWABAN</strong> siswa dan mengembalikan status ke 'Belum Mulai'. Siswa harus mulai mengerjakan dari nomor 1 kembali.
          </p>
        </div>

        <div>
          <label class="block font-semibold text-brand-dark mb-1">Catatan Alasan Tindakan Pengawas <span class="text-red-500">*</span></label>
          <textarea
            v-model="resetReason"
            rows="3"
            :placeholder="resetActionType === 'unlock_exam' ? 'Contoh: Siswa sudah ditegur dan diizinkan lanjut' : (resetActionType === 'lock_exam' ? 'Contoh: Menyontek catatan di meja' : (resetActionType === 'force_submit' ? 'Contoh: Waktu sesi ujian telah selesai' : 'Contoh: Komputer lab restart mendadak / pindah PC'))"
            class="w-full px-3 py-2 rounded-md bg-brand-cream border border-brand-border focus:outline-none focus:border-brand-primary text-brand-dark"
          ></textarea>
        </div>
      </div>

      <template #footer>
        <div class="flex items-center justify-end gap-2">
          <button
            @click="showResetModal = false"
            class="px-3.5 py-2 text-xs font-semibold rounded-md border border-brand-border text-brand-dark hover:bg-brand-cream cursor-pointer"
          >
            Batal
          </button>
          <button
            @click="executeResetAction"
            :disabled="isSubmittingReset"
            class="inline-flex items-center gap-1.5 px-4 py-2 text-xs font-semibold rounded-md text-white transition-colors cursor-pointer disabled:opacity-50"
            :class="resetSubmitButtonClass"
          >
            <RefreshCw v-if="isSubmittingReset" class="w-3.5 h-3.5 animate-spin" />
            <span>{{ resetSubmitButtonText }}</span>
          </button>
        </div>
      </template>
    </BaseModal>

    <!-- MODAL: BERITA ACARA PELAKSANAAN DIGITAL (BAP) -->
    <BaseModal
      :isOpen="showBAPModal"
      title="Pengesahan Berita Acara Pelaksanaan (BAP Digital)"
      @close="showBAPModal = false"
    >
      <div class="space-y-4 text-xs">
        <div class="p-3 bg-brand-cream/60 border border-brand-border rounded-md space-y-2">
          <div class="font-bold text-brand-dark">Rangkuman Sesi Ruangan Ini:</div>
          <div class="grid grid-cols-2 sm:grid-cols-4 gap-2 pt-1 text-[11px]">
            <div class="p-2 bg-white rounded border border-brand-border/60">
              <span class="text-brand-muted block text-[10px]">Total Peserta</span>
              <strong class="text-brand-dark text-sm">{{ roomDetail?.total_allocated || studentList.length }} Siswa</strong>
            </div>
            <div class="p-2 bg-white rounded border border-brand-border/60">
              <span class="text-brand-muted block text-[10px]">Kehadiran</span>
              <strong class="text-emerald-700 text-sm">{{ roomDetail?.present_count || 0 }} Hadir</strong>
              <span v-if="roomDetail?.absent_count > 0" class="text-red-600 text-[10px] block">({{ roomDetail.absent_count }} absen)</span>
            </div>
            <div class="p-2 bg-white rounded border border-brand-border/60">
              <span class="text-brand-muted block text-[10px]">Selesai Ujian</span>
              <strong class="text-blue-700 text-sm">{{ bapSubmittedStudents.length }} Siswa</strong>
            </div>
            <div class="p-2 bg-white rounded border" :class="bapInProgressStudents.length > 0 ? 'border-amber-400 bg-amber-50/50' : 'border-brand-border/60'">
              <span class="text-brand-muted block text-[10px]">Sedang Ujian</span>
              <strong :class="bapInProgressStudents.length > 0 ? 'text-amber-700 font-bold text-sm' : 'text-stone-600 text-sm'">{{ bapInProgressStudents.length }} Siswa</strong>
            </div>
          </div>
        </div>

        <!-- Banner Peringatan Siswa Aktif -->
        <div v-if="bapInProgressStudents.length > 0" class="p-3 rounded-md bg-red-50 border border-red-300 text-red-900 text-xs flex items-start gap-2.5">
          <AlertTriangle class="w-4 h-4 text-red-600 shrink-0 mt-0.5" />
          <div class="leading-relaxed">
            <span class="font-bold text-red-700">Perhatian Kritis:</span> Masih terdapat <strong>{{ bapInProgressStudents.length }} siswa</strong> yang sedang mengerjakan ujian atau terkunci di ruangan ini. Mengesahkan BAP akan langsung <strong>menutup sesi ruangan</strong> dan siswa tidak dapat melanjutkan ujian lagi.
          </div>
        </div>

        <!-- Banner Peringatan Siswa Belum Diabsen -->
        <div v-else-if="bapPendingAttendanceStudents.length > 0" class="p-3 rounded-md bg-amber-50 border border-amber-300 text-amber-900 text-xs flex items-start gap-2.5">
          <AlertCircle class="w-4 h-4 text-amber-600 shrink-0 mt-0.5" />
          <div class="leading-relaxed">
            <span class="font-bold text-amber-800">Catatan Presensi:</span> Terdapat <strong>{{ bapPendingAttendanceStudents.length }} siswa</strong> yang status kehadirannya belum ditentukan (pending). Pastikan presensi telah lengkap sebelum menandatangani BAP.
          </div>
        </div>

        <div>
          <label class="block font-semibold text-brand-dark mb-1">Catatan Kejadian Pengawasan <span class="text-red-500">*</span></label>
          <textarea
            v-model="bapNotes"
            rows="4"
            placeholder="Contoh: Ujian berjalan tertib dan lancar. 1 siswa mengalami kendala WiFi di meja 4 dan telah direset login."
            class="w-full px-3 py-2 rounded-md bg-brand-cream border border-brand-border focus:outline-none focus:border-brand-primary text-brand-dark"
          ></textarea>
        </div>

        <div v-if="roomDetail?.bap_signed_at" class="p-2.5 rounded bg-emerald-50 border border-emerald-200 text-emerald-800 text-[11px]">
          BAP Digital telah disahkan pada: <strong>{{ formatDateTimeIndo(roomDetail.bap_signed_at) }}</strong>
        </div>
      </div>

      <template #footer>
        <div class="flex items-center justify-end gap-2">
          <button
            @click="showBAPModal = false"
            class="px-3.5 py-2 text-xs font-semibold rounded-md border border-brand-border text-brand-dark hover:bg-brand-cream cursor-pointer"
          >
            Tutup
          </button>
          <button
            @click="handleSubmitBAP"
            :disabled="isSubmittingBAP"
            :class="bapInProgressStudents.length > 0 ? 'bg-amber-700 hover:bg-amber-800' : 'bg-brand-primary hover:bg-brand-primaryDark'"
            class="inline-flex items-center gap-1.5 px-4 py-2 text-xs font-semibold rounded-md text-white transition-colors cursor-pointer disabled:opacity-50"
          >
            <RefreshCw v-if="isSubmittingBAP" class="w-3.5 h-3.5 animate-spin" />
            <span>{{ isSubmittingBAP ? 'Mengesahkan...' : 'Sahkan & Tanda Tangani BAP' }}</span>
          </button>
        </div>
      </template>
    </BaseModal>
  </TeacherLayout>
</template>

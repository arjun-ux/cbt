<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AdminLayout from '@/layouts/AdminLayout.vue'
import { examCenterApi } from '@/api/examCenter'
import { academicApi } from '@/api/academic'
import { settingsApi } from '@/api/settings'
import { useToastStore } from '@/stores/toast'
import OfficialKopSurat from '@/components/common/OfficialKopSurat.vue'
import {
  Printer,
  RefreshCw,
  FileText,
  CalendarCheck,
  Search,
  X
} from 'lucide-vue-next'

const route = useRoute()
const router = useRouter()
const toastStore = useToastStore()

// State Daftar Event Ujian & Event Terpilih
const eventsList = ref([])
const selectedEventId = ref(route.query.event_id || route.params.id || '')

// Data State
const eventDetail = ref(null)
const schoolProfile = ref(null)
const schedules = ref([])
const rooms = ref([])
const sessions = ref([])
const allClasses = ref([])
const eventScheduleRooms = ref([])

// Opsi kelas cetak: target event digabung kelas yang punya jadwal di event ini,
// di-resolve dari master classes agar kelas baru seperti 7B tidak tertinggal.
const sortClassOptions = (list) => [...list].sort((a, b) => {
  const gradeA = Number(a.grade_level || 0)
  const gradeB = Number(b.grade_level || 0)
  if (gradeA !== gradeB) return gradeA - gradeB
  return String(a.name || '').localeCompare(String(b.name || ''), 'id')
})

const classes = computed(() => {
  const normalizeName = (name) => String(name || '').trim().toLowerCase()
  const targetIds = new Set()
  const targetNames = new Set()

  for (const sch of schedules.value) {
    for (const id of sch.target_class_ids || []) targetIds.add(id)
    for (const name of sch.target_class_names || []) targetNames.add(normalizeName(name))
    for (const tc of sch.target_classes || []) {
      if (tc?.id) targetIds.add(tc.id)
      if (tc?.name) targetNames.add(normalizeName(tc.name))
    }
  }

  const eventTargets = eventDetail.value?.target_classes || []
  const merged = new Map()
  for (const cls of eventTargets) merged.set(cls.id, cls)
  for (const cls of allClasses.value) {
    const inEvent = eventTargets.some(c => c.id === cls.id)
    const inSchedule = targetIds.has(cls.id) || targetNames.has(normalizeName(cls.name))
    if (inEvent || inSchedule) merged.set(cls.id, cls)
  }

  return merged.size > 0 ? sortClassOptions([...merged.values()]) : sortClassOptions(allClasses.value)
})

// Active Document & Filters
const activeDocumentType = ref(route.query.type || 'cards')
const classFilter = ref(route.query.class || 'all')
const roomFilter = ref(route.query.room || 'all')
const sessionFilter = ref(route.query.session || 'all')
const selectedScheduleId = ref(route.query.schedule_id || null)
const proctorDateFilter = ref('all')
const cardStudentSearch = ref('')
const selectedCardStudentId = ref('')
const isCardSearchDropdownOpen = ref(false)

// Print Data Records
const printDataCards = ref([])
const printDataLabels = ref([])
const printDataAttendance = ref([])
const printDataBAP = ref([])

// Status
const isLoading = ref(true)
const isFetchingData = ref(false)

// Helper Format Tanggal Indonesia (dd MMMM yyyy)
const formatIndoDate = (dateStr) => {
  if (!dateStr || dateStr === '-') {
    const now = new Date()
    const months = [
      'Januari', 'Februari', 'Maret', 'April', 'Mei', 'Juni',
      'Juli', 'Agustus', 'September', 'Oktober', 'November', 'Desember'
    ]
    const d = String(now.getDate()).padStart(2, '0')
    const m = months[now.getMonth()]
    const y = now.getFullYear()
    return `${d} ${m} ${y}`
  }

  const months = [
    '', 'Januari', 'Februari', 'Maret', 'April', 'Mei', 'Juni',
    'Juli', 'Agustus', 'September', 'Oktober', 'November', 'Desember'
  ]

  // Bersihkan komponen tanggal murni (tangani pemisah spasi, huruf T, jam, dan zona waktu)
  const clean = String(dateStr).split(/[T\s]/)[0].trim()
  const parts = clean.split('-')
  if (parts.length === 3) {
    if (parts[0].length === 4) {
      const y = parts[0]
      const m = parseInt(parts[1], 10)
      const d = parts[2].padStart(2, '0')
      if (m >= 1 && m <= 12) return `${d} ${months[m]} ${y}`
    } else if (parts[2].length === 4) {
      const d = parts[0].padStart(2, '0')
      const m = parseInt(parts[1], 10)
      const y = parts[2]
      if (m >= 1 && m <= 12) return `${d} ${months[m]} ${y}`
    }
  }

  // Fallback parsing via objek Date jika format bukan YYYY-MM-DD
  try {
    const dObj = new Date(dateStr)
    if (!isNaN(dObj.getTime())) {
      const d = String(dObj.getDate()).padStart(2, '0')
      const m = months[dObj.getMonth() + 1]
      const y = dObj.getFullYear()
      return `${d} ${m} ${y}`
    }
  } catch {
    // Abaikan
  }

  return String(dateStr)
}

// Helper Format Hari & Tanggal Indonesia (Hari, dd MMMM yyyy)
const formatIndoDateWithDay = (dateStr) => {
  if (!dateStr || dateStr === '-') return '-'
  const days = ['Minggu', 'Senin', 'Selasa', 'Rabu', 'Kamis', 'Jumat', 'Sabtu']
  const clean = String(dateStr).split(/[T\s]/)[0].trim()
  const parts = clean.split('-')
  if (parts.length === 3) {
    const y = parseInt(parts[0], 10)
    const m = parseInt(parts[1], 10) - 1
    const d = parseInt(parts[2], 10)
    const dateObj = new Date(y, m, d)
    const dayName = isNaN(dateObj.getDay()) ? '' : days[dateObj.getDay()]
    const dateFormatted = formatIndoDate(clean)
    return dayName ? `${dayName}, ${dateFormatted}` : dateFormatted
  }
  return formatIndoDate(clean)
}


// Inisialisasi Data Master
const loadMasterData = async (evId) => {
  const targetId = evId || selectedEventId.value
  if (!targetId) return
  isLoading.value = true
  try {
    const [eventRes, profileRes, schRes, roomRes, sessionRes, classRes, schedRoomsRes] = await Promise.all([
      examCenterApi.getEvent(targetId),
      settingsApi.getSettings().catch(() => ({ data: { data: {} } })),
      examCenterApi.getSchedules(targetId).catch(() => ({ data: { data: [] } })),
      examCenterApi.getRooms().catch(() => ({ data: { data: [] } })),
      examCenterApi.getSessions().catch(() => ({ data: { data: [] } })),
      academicApi.getClasses().catch(() => ({ data: { data: [] } })),
      examCenterApi.getEventScheduleRooms(targetId).catch(() => ({ data: { data: [] } }))
    ])

    eventDetail.value = eventRes.data?.data || null
    schoolProfile.value = profileRes.data?.data || {}
    schedules.value = schRes.data?.data || []
    rooms.value = roomRes.data?.data || []
    sessions.value = sessionRes.data?.data || []
    eventScheduleRooms.value = schedRoomsRes?.data?.data || []
    allClasses.value = classRes.data?.data || []

    if (schedules.value.length > 0 && !selectedScheduleId.value) {
      selectedScheduleId.value = schedules.value[0].id
    }

    await loadDocumentData(activeDocumentType.value)
  } catch (err) {
    console.error('Gagal memuat data master studio cetak:', err)
    toastStore.error('Gagal Memuat', 'Tidak dapat memuat informasi event ujian.')
  } finally {
    isLoading.value = false
  }
}

// Memuat Data Dokumen Spesifik
const loadDocumentData = async (type) => {
  if (!selectedEventId.value) return
  isFetchingData.value = true
  try {
    if (type === 'cards') {
      const res = await examCenterApi.getPrintCards(selectedEventId.value)
      printDataCards.value = res.data?.data || []
    } else if (type === 'labels') {
      const res = await examCenterApi.getPrintLabels(selectedEventId.value)
      printDataLabels.value = res.data?.data || []
    } else if (type === 'attendance') {
      if (!selectedScheduleId.value && schedules.value.length > 0) {
        selectedScheduleId.value = schedules.value[0].id
      }
      if (selectedScheduleId.value) {
        const res = await examCenterApi.getPrintAttendance(selectedScheduleId.value)
        printDataAttendance.value = res.data?.data || []
      }
    } else if (type === 'bap') {
      if (!selectedScheduleId.value && schedules.value.length > 0) {
        selectedScheduleId.value = schedules.value[0].id
      }
      if (selectedScheduleId.value) {
        const res = await examCenterApi.getPrintBAP(selectedScheduleId.value)
        printDataBAP.value = res.data?.data || []
      }
    } else if (type === 'proctors') {
      if (eventScheduleRooms.value.length === 0 && selectedEventId.value) {
        const res = await examCenterApi.getEventScheduleRooms(selectedEventId.value)
        eventScheduleRooms.value = res.data?.data || []
      }
    }
  } catch (err) {
    console.error('Gagal memuat dokumen cetak:', err)
    toastStore.error('Gagal Memuat Dokumen', 'Terjadi kesalahan saat memuat berkas cetak.')
  } finally {
    isFetchingData.value = false
  }
}

// Inisialisasi Halaman Studio Cetak & Daftar Event Ujian
const initPrintStudio = async () => {
  isLoading.value = true
  try {
    const res = await examCenterApi.getEvents()
    eventsList.value = res.data?.data || []

    if (!selectedEventId.value && eventsList.value.length > 0) {
      selectedEventId.value = String(eventsList.value[0].id)
    }

    if (selectedEventId.value) {
      router.replace({ query: { ...route.query, event_id: selectedEventId.value } })
      await loadMasterData(selectedEventId.value)
    }
  } catch (err) {
    console.error('Gagal memuat daftar event ujian:', err)
    toastStore.error('Gagal Memuat Event', 'Tidak dapat mengambil daftar event ujian.')
  } finally {
    isLoading.value = false
  }
}

// Watch pergantian Event Ujian di Dropdown Filter
watch(selectedEventId, async (newVal, oldVal) => {
  if (!newVal || newVal === oldVal) return
  router.replace({ query: { ...route.query, event_id: newVal } })
  selectedScheduleId.value = null
  classFilter.value = 'all'
  roomFilter.value = 'all'
  sessionFilter.value = 'all'
  proctorDateFilter.value = 'all'
  cardStudentSearch.value = ''
  selectedCardStudentId.value = ''
  isCardSearchDropdownOpen.value = false
  printDataCards.value = []
  printDataLabels.value = []
  printDataAttendance.value = []
  printDataBAP.value = []
  await loadMasterData(newVal)
})

// Ganti Dokumen yang Aktif
const switchDocumentType = async (type) => {
  activeDocumentType.value = type
  router.replace({ query: { ...route.query, type } })
  await loadDocumentData(type)
}

watch(selectedScheduleId, async (newVal) => {
  if (!newVal) return
  if (activeDocumentType.value === 'attendance' || activeDocumentType.value === 'bap') {
    await loadDocumentData(activeDocumentType.value)
  }
})

// Filtered Lists
const baseFilteredCards = computed(() => {
  let list = printDataCards.value || []
  if (classFilter.value !== 'all') {
    list = list.filter(c => (c.class_name || c.student_class || '').trim().toLowerCase() === classFilter.value.trim().toLowerCase())
  }
  if (roomFilter.value !== 'all') {
    list = list.filter(c => (c.room_code || c.room_name || '').trim().toLowerCase() === roomFilter.value.trim().toLowerCase())
  }
  if (sessionFilter.value !== 'all') {
    list = list.filter(c => (c.session_name || '').trim().toLowerCase() === sessionFilter.value.trim().toLowerCase())
  }
  return list
})

const matchesCardSearch = (card, query) => {
  const q = query.trim().toLowerCase()
  if (!q) return true
  const name = String(card.student_name || '').toLowerCase()
  const nisn = String(card.student_nisn || '').toLowerCase()
  const username = String(card.student_username || '').toLowerCase()
  return name.includes(q) || nisn.includes(q) || username.includes(q)
}

const cardSearchSuggestions = computed(() => {
  const q = cardStudentSearch.value.trim()
  if (!q || selectedCardStudentId.value) return []
  return baseFilteredCards.value.filter(c => matchesCardSearch(c, q)).slice(0, 8)
})

const selectSingleCardStudent = (card) => {
  selectedCardStudentId.value = card.student_id
  cardStudentSearch.value = card.student_name || ''
  isCardSearchDropdownOpen.value = false
}

const clearCardStudentSearch = () => {
  selectedCardStudentId.value = ''
  cardStudentSearch.value = ''
  isCardSearchDropdownOpen.value = false
}

const handleCardSearchInput = () => {
  selectedCardStudentId.value = ''
  isCardSearchDropdownOpen.value = true
}

const handleCardSearchEnter = () => {
  if (cardSearchSuggestions.value.length > 0) {
    selectSingleCardStudent(cardSearchSuggestions.value[0])
  }
}

watch([classFilter, roomFilter, sessionFilter], () => {
  if (selectedCardStudentId.value && !baseFilteredCards.value.some(c => c.student_id === selectedCardStudentId.value)) {
    selectedCardStudentId.value = ''
  }
})

const filteredCards = computed(() => {
  const list = baseFilteredCards.value
  if (selectedCardStudentId.value) {
    return list.filter(c => c.student_id === selectedCardStudentId.value)
  }
  const q = cardStudentSearch.value.trim()
  if (q) {
    return list.filter(c => matchesCardSearch(c, q))
  }
  return list
})

// Chunk 8 Kartu per Lembar A4 (2 Kolom x 4 Baris)
const chunkedCards = computed(() => {
  const cards = filteredCards.value || []
  const chunks = []
  for (let i = 0; i < cards.length; i += 8) {
    chunks.push(cards.slice(i, i + 8))
  }
  return chunks
})

const filteredLabels = computed(() => {
  let list = printDataLabels.value || []
  if (classFilter.value !== 'all') {
    list = list.filter(l => (l.class_name || l.student_class || '').trim().toLowerCase() === classFilter.value.trim().toLowerCase())
  }
  if (roomFilter.value !== 'all') {
    list = list.filter(l => (l.room_code || l.room_name || '').trim().toLowerCase() === roomFilter.value.trim().toLowerCase())
  }
  if (sessionFilter.value !== 'all') {
    list = list.filter(l => (l.session_name || l.session_code || '').trim().toLowerCase() === sessionFilter.value.trim().toLowerCase())
  }
  return list
})

const filteredAttendance = computed(() => {
  let list = printDataAttendance.value || []
  if (roomFilter.value !== 'all') {
    list = list.filter(s => (s.room_code || s.room_name || '').trim().toLowerCase() === roomFilter.value.trim().toLowerCase())
  }
  if (sessionFilter.value !== 'all') {
    list = list.filter(s => (s.session_name || s.session_code || s.session_id || '').trim().toLowerCase() === sessionFilter.value.trim().toLowerCase())
  }
  if (classFilter.value !== 'all') {
    return list.map(sheet => ({
      ...sheet,
      students: (sheet.students || []).filter(st => (st.class_name || st.student_class || '').trim().toLowerCase() === classFilter.value.trim().toLowerCase())
    })).filter(sheet => sheet.students.length > 0)
  }
  return list
})

const filteredBAP = computed(() => {
  let list = printDataBAP.value || []
  if (roomFilter.value !== 'all') {
    list = list.filter(b => (b.room_code || b.room_name || '').trim().toLowerCase() === roomFilter.value.trim().toLowerCase())
  }
  if (sessionFilter.value !== 'all') {
    list = list.filter(b => (b.session_name || b.session_code || b.session_id || '').trim().toLowerCase() === sessionFilter.value.trim().toLowerCase())
  }
  if (classFilter.value !== 'all') {
    return list.map(b => {
      const matchAtt = filteredAttendance.value.find(a => a.room_code === b.room_code && a.session_name === b.session_name)
      if (matchAtt) {
        const totalReg = matchAtt.students.length
        const totalPres = matchAtt.students.filter(st => st.attendance_status === 'present').length
        return {
          ...b,
          filtered_class_name: classFilter.value,
          total_registered: totalReg,
          total_present: totalPres,
          total_absent: totalReg - totalPres
        }
      }
      return { ...b, filtered_class_name: classFilter.value }
    })
  }
  return list
})

const selectedScheduleInfo = computed(() => {
  return schedules.value.find(s => s.id === selectedScheduleId.value) || null
})

// Filter Cerdas Jadwal Mapel Berdasarkan Kelas dan Ruang Terpilih
const filteredSchedules = computed(() => {
  let list = schedules.value || []

  const normalizeClass = (name) => {
    return String(name || '')
      .trim()
      .toLowerCase()
      .replace(/^kelas\s+/i, '')
  }

  // 1. Filter cerdas berdasarkan Kelas yang dipilih
  if (classFilter.value !== 'all') {
    const selectedClassNorm = normalizeClass(classFilter.value)
    list = list.filter(s => {
      // a. Periksa target_class_names (array of string dari relasi exam_schedule_classes)
      if (s.target_class_names && Array.isArray(s.target_class_names) && s.target_class_names.length > 0) {
        return s.target_class_names.some(cn => normalizeClass(cn) === selectedClassNorm)
      }
      // b. Periksa target_classes (array of object dengan field .name)
      if (s.target_classes && Array.isArray(s.target_classes) && s.target_classes.length > 0) {
        return s.target_classes.some(tc => normalizeClass(tc.name) === selectedClassNorm)
      }
      // c. Periksa relasi target_classes pada scheduleRooms
      const matchingScheduleRooms = eventScheduleRooms.value.filter(sr => sr.schedule_id === s.id)
      if (matchingScheduleRooms.length > 0) {
        const hasMatchingClass = matchingScheduleRooms.some(sr => {
          if (!sr.target_classes) return false
          const classList = sr.target_classes.split(',').map(item => normalizeClass(item))
          return classList.includes(selectedClassNorm)
        })
        if (hasMatchingClass) return true
      }
      // d. Jika jadwal tidak mengunci kelas tertentu (berlaku untuk semua rombel event), tetap sertakan
      if (!s.target_class_names?.length && !s.target_classes?.length) {
        return true
      }
      return false
    })
  }

  // 2. Filter cerdas berdasarkan Ruang yang dipilih
  if (roomFilter.value !== 'all') {
    const selectedRoom = String(roomFilter.value).trim().toLowerCase()
    const allScheduleRooms = eventScheduleRooms.value || []
    if (allScheduleRooms.length > 0) {
      // Ambil seluruh ID jadwal yang dialokasikan ke ruangan ini
      const matchingScheduleIds = new Set(
        allScheduleRooms
          .filter(sr => {
            const rCode = String(sr.room_code || '').trim().toLowerCase()
            const rName = String(sr.room_name || '').trim().toLowerCase()
            const rId = String(sr.room_id || '').trim().toLowerCase()
            return rCode === selectedRoom || rName === selectedRoom || rId === selectedRoom
          })
          .map(sr => sr.schedule_id)
      )

      // Jika ruangan ini memiliki jadwal plotting di database, persempit jadwal
      if (matchingScheduleIds.size > 0) {
        list = list.filter(s => matchingScheduleIds.has(s.id))
      }
    }
  }

  return list
})

// Sinkronkan otomatis jadwal yang aktif saat daftar jadwal terpilih berubah
watch(filteredSchedules, (newSchedules) => {
  if (!newSchedules || newSchedules.length === 0) {
    selectedScheduleId.value = null
    printDataAttendance.value = []
    printDataBAP.value = []
    return
  }

  // Jika jadwal yang sedang dipilih saat ini sudah tidak valid di filter baru:
  const isStillValid = newSchedules.some(s => s.id === selectedScheduleId.value)
  if (!isStillValid) {
    selectedScheduleId.value = newSchedules[0].id
  }
}, { immediate: true })


// Daftar Tanggal Unik Penugasan Pengawas
const proctorAvailableDates = computed(() => {
  const dates = new Set()
  ;(eventScheduleRooms.value || []).forEach(sr => {
    if (sr.schedule_date) dates.add(sr.schedule_date)
  })
  return Array.from(dates).sort()
})

// Filter Penugasan Pengawas Sesuai Ruang dan Tanggal
const filteredProctorScheduleRooms = computed(() => {
  let list = eventScheduleRooms.value || []

  // Filter Ruangan
  if (roomFilter.value !== 'all') {
    const targetRoom = String(roomFilter.value).trim().toLowerCase()
    list = list.filter(sr => {
      const rCode = String(sr.room_code || '').trim().toLowerCase()
      const rName = String(sr.room_name || '').trim().toLowerCase()
      const rId = String(sr.room_id || '').trim().toLowerCase()
      return rCode === targetRoom || rName === targetRoom || rId === targetRoom
    })
  }

  // Filter Sesi
  if (sessionFilter.value !== 'all') {
    const targetSession = String(sessionFilter.value).trim().toLowerCase()
    list = list.filter(sr => {
      const sName = String(sr.session_name || '').trim().toLowerCase()
      const sCode = String(sr.session_code || '').trim().toLowerCase()
      const sId = String(sr.session_id || '').trim().toLowerCase()
      return sName === targetSession || sCode === targetSession || sId === targetSession
    })
  }

  // Filter Hari / Tanggal
  if (proctorDateFilter.value !== 'all') {
    list = list.filter(sr => sr.schedule_date === proctorDateFilter.value)
  }

  return list
})

// Kelompokkan Penugasan Pengawas per Hari/Tanggal Ujian (Lembar Presensi Harian Sepekan)
const proctorSheetsByDate = computed(() => {
  const list = filteredProctorScheduleRooms.value || []
  if (list.length === 0) return []

  const dateGroups = {}
  list.forEach(item => {
    const dateKey = item.schedule_date || 'Tanpa Tanggal'
    if (!dateGroups[dateKey]) {
      dateGroups[dateKey] = []
    }
    dateGroups[dateKey].push(item)
  })

  return Object.keys(dateGroups).sort().map(dateKey => {
    const rawItems = dateGroups[dateKey]

    // Kelompokkan per ruang & sesi agar pengawas cukup tanda tangan 1 kali per shift
    const slotMap = new Map()
    rawItems.forEach(sr => {
      const slotKey = `${sr.room_id}_${sr.session_id}`
      if (!slotMap.has(slotKey)) {
        slotMap.set(slotKey, {
          id: slotKey,
          room_id: sr.room_id,
          room_name: sr.room_name,
          room_code: sr.room_code,
          session_id: sr.session_id,
          session_name: sr.session_name,
          session_code: sr.session_code,
          start_time: sr.start_time,
          end_time: sr.end_time,
          proctor_name: sr.proctor_name,
          proctor_nip: sr.proctor_nip,
          subjects: [],
          target_classes_set: new Set()
        })
      }
      const slot = slotMap.get(slotKey)
      slot.subjects.push({
        name: sr.subject_name,
        code: sr.subject_code,
        order: sr.order_index || 1
      })
      if (sr.target_classes) {
        sr.target_classes.split(',').forEach(c => {
          const tr = c.trim()
          if (tr) slot.target_classes_set.add(tr)
        })
      }
      if (sr.proctor_name && !slot.proctor_name) {
        slot.proctor_name = sr.proctor_name
        slot.proctor_nip = sr.proctor_nip
      }
    })

    const slots = Array.from(slotMap.values()).map(s => {
      s.subjects.sort((a, b) => a.order - b.order)
      return {
        ...s,
        target_classes: Array.from(s.target_classes_set).join(', ')
      }
    })

    slots.sort((a, b) => {
      if (a.start_time !== b.start_time) {
        return (a.start_time || '').localeCompare(b.start_time || '')
      }
      return (a.room_code || '').localeCompare(b.room_code || '')
    })

    return {
      date: dateKey,
      assignments: slots
    }
  })
})

// Counter Label
const documentCountLabel = computed(() => {
  if (activeDocumentType.value === 'cards') {
    const total = filteredCards.value.length
    const sheets = Math.ceil(total / 8) || 0
    return `${total} kartu (${sheets} lembar A4)`
  }
  if (activeDocumentType.value === 'labels') {
    return `${filteredLabels.value.length} label meja`
  }
  if (activeDocumentType.value === 'attendance') {
    return `${filteredAttendance.value.length} lembar presensi`
  }
  if (activeDocumentType.value === 'bap') {
    return `${filteredBAP.value.length} berkas BAP`
  }
  if (activeDocumentType.value === 'proctors') {
    const totalAssignments = filteredProctorScheduleRooms.value.length
    const totalDays = proctorSheetsByDate.value.length
    return `${totalDays} hari presensi (${totalAssignments} penugasan pengawas)`
  }
  return '0 berkas'
})

// CETAK NATIVE BROWSER (Vector PDF murni, tajam, anti-geser)
const printDocumentNative = () => {
  window.print()
}

onMounted(() => {
  initPrintStudio()
})
</script>

<template>
  <AdminLayout>
    <div class="space-y-4">

      <!-- ============================================================= -->
      <!-- TOP SECTION: HEADER HALAMAN & KONTROL (NO-PRINT)              -->
      <!-- ============================================================= -->
      <div class="no-print space-y-4">
        
        <!-- 1. Header Judul & Tombol Aksi Cetak (Sesuai Standar Seluruh Halaman Admin) -->
        <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pb-2 border-b border-brand-border">
          <div>
            <h2 class="text-xl font-bold text-brand-dark leading-tight">
              Cetak Administrasi Ujian
            </h2>
            <p class="text-xs text-brand-muted mt-0.5">
              Studio cetak resmi kartu peserta, label meja, presensi fisik, dan berita acara pelaksanaan (BAP).
            </p>
          </div>

          <div class="flex items-center gap-2 shrink-0">
            <!-- Tombol Dialog Cetak Native Browser (PDF Vektor Tajam & Presisi) -->
            <button
              @click="printDocumentNative"
              :disabled="isLoading || isFetchingData || !selectedEventId"
              class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-md bg-stone-900 text-white hover:bg-black text-xs font-semibold shadow-xs transition-colors cursor-pointer disabled:opacity-40 disabled:cursor-not-allowed"
              title="Cetak langsung menggunakan dialog cetak browser (PDF vektor tajam murni)"
            >
              <Printer class="w-4 h-4 text-brand-accent" />
              <span>Cetak Dokumen</span>
            </button>
          </div>
        </div>

        <!-- 2. Tab Pilihan Jenis Dokumen (Pill Button Style Identik dengan Seluruh Sub-Fitur) -->
        <div class="flex items-center gap-1.5 overflow-x-auto pb-1 border-b border-brand-border text-xs">
          <button
            @click="switchDocumentType('cards')"
            :class="[
              'px-3 py-1.5 rounded-md transition-colors cursor-pointer shrink-0 font-semibold inline-flex items-center gap-1.5',
              activeDocumentType === 'cards' ? 'bg-brand-primary text-white shadow-xs' : 'text-brand-muted hover:text-brand-dark hover:bg-brand-cream'
            ]"
          >
            <span>Kartu Peserta</span>
          </button>

          <button
            @click="switchDocumentType('labels')"
            :class="[
              'px-3 py-1.5 rounded-md transition-colors cursor-pointer shrink-0 font-semibold inline-flex items-center gap-1.5',
              activeDocumentType === 'labels' ? 'bg-brand-primary text-white shadow-xs' : 'text-brand-muted hover:text-brand-dark hover:bg-brand-cream'
            ]"
          >
            <span>Label Meja</span>
          </button>

          <button
            @click="switchDocumentType('attendance')"
            :class="[
              'px-3 py-1.5 rounded-md transition-colors cursor-pointer shrink-0 font-semibold inline-flex items-center gap-1.5',
              activeDocumentType === 'attendance' ? 'bg-brand-primary text-white shadow-xs' : 'text-brand-muted hover:text-brand-dark hover:bg-brand-cream'
            ]"
          >
            <span>Daftar Peserta</span>
          </button>


          <button
            @click="switchDocumentType('proctors')"
            :class="[
              'px-3 py-1.5 rounded-md transition-colors cursor-pointer shrink-0 font-semibold inline-flex items-center gap-1.5',
              activeDocumentType === 'proctors' ? 'bg-brand-primary text-white shadow-xs' : 'text-brand-muted hover:text-brand-dark hover:bg-brand-cream'
            ]"
          >
            <span>Daftar Pengawas</span>
          </button>
          <button
            @click="switchDocumentType('bap')"
            :class="[
              'px-3 py-1.5 rounded-md transition-colors cursor-pointer shrink-0 font-semibold inline-flex items-center gap-1.5',
              activeDocumentType === 'bap' ? 'bg-brand-primary text-white shadow-xs' : 'text-brand-muted hover:text-brand-dark hover:bg-brand-cream'
            ]"
          >
            <span>Berita Acara</span>
          </button>
        </div>

        <!-- 3. Toolbar Kontrol & Filter (Card Terstruktur Rapi) -->
        <div class="bg-brand-surface rounded-lg border border-brand-border p-3.5 shadow-xs space-y-3">
          <!-- Baris 1: Dropdown Pemilih Event Ujian & Informasi Periode -->
          <div class="flex flex-col md:flex-row md:items-center justify-between gap-3">
            <div class="flex flex-col sm:flex-row sm:items-center gap-2 flex-1">
              <label class="text-xs font-semibold text-brand-dark flex items-center gap-1.5 shrink-0">
                <span>Event Ujian:</span>
              </label>
              <div class="relative w-full max-w-lg">
                <select
                  v-model="selectedEventId"
                  class="w-full pl-3 pr-8 py-1.5 rounded-md border border-brand-border bg-white text-xs font-medium text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none cursor-pointer truncate"
                >
                  <option value="" disabled>--- Pilih Event Ujian ---</option>
                  <option v-for="ev in eventsList" :key="ev.id" :value="String(ev.id)">
                    {{ ev.title }} (T.A. {{ ev.academic_year_name || '-' }} - {{ ev.semester_name || '-' }})
                  </option>
                </select>
              </div>
            </div>

            <!-- Informasi Ringkas Event Terpilih & Link Detail -->
            <div v-if="eventDetail" class="flex items-center gap-2 text-xs text-brand-muted shrink-0">
              <span class="px-2.5 py-1 rounded bg-brand-cream border border-brand-border text-brand-dark font-medium text-[11px]">
                Periode: {{ formatIndoDate(eventDetail.start_date) }} s.d. {{ formatIndoDate(eventDetail.end_date) }}
              </span>
            </div>
          </div>

          <!-- Baris 2: Sub-Filter Berdasarkan Dokumen (Kelas, Ruang, Mapel, Reset, Counter) -->
          <div v-if="selectedEventId" class="pt-2.5 border-t border-brand-border/70 flex flex-col sm:flex-row sm:items-center justify-between gap-3 text-xs">
            <div class="flex flex-wrap items-center gap-2.5">
              <!-- Filter Kelas -->
              <div v-if="activeDocumentType !== 'proctors'" class="flex items-center gap-1.5 text-brand-muted">
                <span class="text-[11px] font-medium">Kelas:</span>
                <select
                  v-model="classFilter"
                  class="px-2.5 py-1 rounded border border-brand-border bg-white text-brand-dark text-xs font-medium focus:ring-1 focus:ring-brand-primary focus:outline-none cursor-pointer"
                >
                  <option value="all">Semua Kelas</option>
                  <option v-for="c in classes" :key="c.id" :value="c.name">
                    Kelas {{ c.name }}
                  </option>
                </select>
              </div>


              <!-- Filter Hari / Tanggal Ujian (Khusus Daftar Hadir Pengawas) -->
              <div v-if="activeDocumentType === 'proctors'" class="flex items-center gap-1.5 text-brand-muted">
                <span class="text-[11px] font-medium">Hari/Tgl:</span>
                <select
                  v-model="proctorDateFilter"
                  class="px-2.5 py-1 rounded border border-brand-border bg-white text-brand-dark text-xs font-medium focus:ring-1 focus:ring-brand-primary focus:outline-none max-w-[220px] truncate cursor-pointer"
                >
                  <option value="all">Semua Hari (Sepekan)</option>
                  <option v-for="d in proctorAvailableDates" :key="d" :value="d">
                    {{ formatIndoDateWithDay(d) }}
                  </option>
                </select>
              </div>

              <!-- Filter Ruang -->
              <div class="flex items-center gap-1.5 text-brand-muted">
                <span class="text-[11px] font-medium">Ruang:</span>
                <select
                  v-model="roomFilter"
                  class="px-2.5 py-1 rounded border border-brand-border bg-white text-brand-dark text-xs font-medium focus:ring-1 focus:ring-brand-primary focus:outline-none cursor-pointer"
                >
                  <option value="all">Semua Ruangan</option>
                  <option v-for="r in rooms" :key="r.id" :value="r.room_code || r.code || r.name">
                    {{ r.name }} ({{ r.room_code || r.code || '-' }})
                  </option>
                </select>
              </div>

              <!-- Filter Sesi -->
              <div class="flex items-center gap-1.5 text-brand-muted">
                <span class="text-[11px] font-medium">Sesi:</span>
                <select
                  v-model="sessionFilter"
                  class="px-2.5 py-1 rounded border border-brand-border bg-white text-brand-dark text-xs font-medium focus:ring-1 focus:ring-brand-primary focus:outline-none cursor-pointer"
                >
                  <option value="all">Semua Sesi</option>
                  <option v-for="s in sessions" :key="s.id" :value="s.name">
                    {{ s.name }} ({{ s.start_time }} - {{ s.end_time }})
                  </option>
                </select>
              </div>

              <!-- Filter Mapel Cerdas (Presensi & BAP) -->
              <div v-if="activeDocumentType === 'attendance' || activeDocumentType === 'bap'" class="flex items-center gap-1.5 text-brand-muted">
                <span class="text-[11px] font-medium">Mapel:</span>
                <select
                  v-model="selectedScheduleId"
                  class="px-2.5 py-1 rounded border border-brand-border bg-white text-brand-dark text-xs font-medium focus:ring-1 focus:ring-brand-primary focus:outline-none max-w-[260px] truncate cursor-pointer"
                >
                  <option v-if="filteredSchedules.length === 0" :value="null" disabled>
                    Tidak ada mapel untuk kelas/ruang ini
                  </option>
                  <option v-for="s in filteredSchedules" :key="s.id" :value="s.id">
                    {{ s.subject_name }} ({{ formatIndoDate(s.exam_date) }}){{ s.target_class_names?.length && classFilter === 'all' ? ` [${s.target_class_names.join(', ')}]` : '' }}
                  </option>
                </select>
              </div>

              <!-- Pencarian Nama Siswa (Khusus Kartu Peserta: Cetak 1 Kartu) -->
              <div v-if="activeDocumentType === 'cards'" class="relative flex items-center gap-1.5 text-brand-muted">
                <span class="text-[11px] font-medium shrink-0">Cari Siswa:</span>
                <div class="relative w-52 sm:w-60">
                  <Search class="w-3.5 h-3.5 text-brand-muted absolute left-2.5 top-1/2 -translate-y-1/2 pointer-events-none" />
                  <input
                    v-model="cardStudentSearch"
                    type="text"
                    placeholder="Ketik nama siswa..."
                    @input="handleCardSearchInput"
                    @focus="isCardSearchDropdownOpen = true"
                    @blur="isCardSearchDropdownOpen = false"
                    @keydown.enter.prevent="handleCardSearchEnter"
                    class="w-full pl-8 pr-7 py-1 rounded border border-brand-border bg-white text-brand-dark text-xs font-medium focus:ring-1 focus:ring-brand-primary focus:outline-none placeholder:text-brand-muted/70"
                  />
                  <button
                    v-if="cardStudentSearch || selectedCardStudentId"
                    type="button"
                    @mousedown.prevent="clearCardStudentSearch"
                    class="absolute right-1.5 top-1/2 -translate-y-1/2 p-0.5 rounded hover:bg-brand-cream text-brand-muted hover:text-brand-dark cursor-pointer"
                    title="Hapus pencarian siswa"
                  >
                    <X class="w-3 h-3" />
                  </button>

                  <!-- Dropdown Pilih 1 Siswa Spesifik -->
                  <div
                    v-if="isCardSearchDropdownOpen && !selectedCardStudentId && cardStudentSearch.trim()"
                    class="absolute left-0 right-0 mt-1 bg-white border border-brand-border rounded-md shadow-lg z-30 max-h-56 overflow-y-auto divide-y divide-brand-border/60"
                  >
                    <button
                      v-for="item in cardSearchSuggestions"
                      :key="item.student_id"
                      type="button"
                      @mousedown.prevent="selectSingleCardStudent(item)"
                      class="w-full text-left px-2.5 py-1.5 hover:bg-brand-cream transition-colors cursor-pointer"
                    >
                      <div class="font-semibold text-brand-dark text-xs truncate">{{ item.student_name }}</div>
                      <div class="text-[10px] text-brand-muted truncate">
                        Kelas {{ item.class_name || '-' }} &bull; {{ item.room_name || '-' }} ({{ item.session_name || '-' }})
                      </div>
                    </button>
                    <div
                      v-if="cardSearchSuggestions.length === 0"
                      class="px-2.5 py-2 text-[11px] text-brand-muted italic"
                    >
                      Siswa tidak ditemukan pada filter saat ini.
                    </div>
                  </div>
                </div>
              </div>

              <!-- Tombol Reset Filter -->
              <button
                v-if="(classFilter !== 'all' && activeDocumentType !== 'proctors') || roomFilter !== 'all' || sessionFilter !== 'all' || (proctorDateFilter !== 'all' && activeDocumentType === 'proctors') || (activeDocumentType === 'cards' && (cardStudentSearch.trim() || selectedCardStudentId))"
                @click="classFilter = 'all'; roomFilter = 'all'; sessionFilter = 'all'; proctorDateFilter = 'all'; clearCardStudentSearch()"
                class="px-2 py-1 text-xs text-brand-muted hover:text-brand-dark rounded border border-brand-border bg-white hover:bg-brand-cream cursor-pointer transition-colors"
                title="Reset seluruh filter"
              >
                Reset Filter
              </button>
            </div>

            <!-- Badge Jumlah Dokumen Siap Cetak -->
            <div class="inline-flex items-center gap-1.5 px-3 py-1 rounded bg-brand-cream border border-brand-border text-brand-primary font-bold text-xs shrink-0 self-start sm:self-auto">
              <FileText class="w-3.5 h-3.5" />
              <span>{{ documentCountLabel }}</span>
            </div>
          </div>
        </div>

      </div>

      <!-- AREA LEMBAR KERJA CETAK (CANVAS DOKUMEN WYSIWYG) -->
      <div class="bg-stone-200/50 border border-brand-border/60 rounded-xl p-4 sm:p-8 min-h-[75vh] overflow-x-auto">
        <!-- Loading State -->
        <div v-if="isLoading || isFetchingData" class="py-24 text-center text-xs text-brand-muted space-y-2">
          <RefreshCw class="w-6 h-6 animate-spin mx-auto text-brand-primary" />
          <p>Mempersiapkan lembar cetak dokumen resmi...</p>
        </div>

        <!-- Target Dokumen Siap Cetak -->
        <div v-else-if="selectedEventId" id="printable-document-content" class="mx-auto w-full max-w-[210mm]">

          <!-- 1. KARTU PESERTA (8 KARTU PER LEMBAR A4: 2 KOLOM X 4 BARIS) -->
          <div v-if="activeDocumentType === 'cards'">
            <div v-if="filteredCards.length > 0">
              <div
                v-for="(pageCards, pageIdx) in chunkedCards"
                :key="pageIdx"
                class="a4-sheet-container bg-white p-[6mm_7mm] mx-auto rounded-xs shadow-md mb-8 last:mb-0"
              >
                <!-- Grid 2 Kolom x 4 Baris -->
                <div class="grid grid-cols-2 gap-x-[3.5mm] gap-y-[3mm]">
                  <div
                    v-for="card in pageCards"
                    :key="card.student_id"
                    class="exam-card-item border border-dashed border-stone-400 rounded p-2.5 text-stone-950 bg-white flex flex-col justify-between print-avoid-break shadow-2xs min-h-[64mm]"
                  >
                    <!-- Kop Kartu: Logo • Nama Sekolah & Judul • Badge Meja (Simetris Sempurna) -->
                    <div class="border-b border-stone-900 pb-1 flex items-center justify-between gap-1.5">
                      <!-- Kiri: Logo Sekolah (Sisi Kiri Simetris) -->
                      <div class="w-10 shrink-0 flex items-center justify-start overflow-hidden">
                        <img v-if="schoolProfile?.logo_url" :src="schoolProfile.logo_url" crossorigin="anonymous" alt="Logo" class="w-9 h-9 object-contain" />
                      </div>

                      <!-- Tengah: Nama Sekolah, Judul Ujian, Tahun Ajaran (Presisi Tengah) -->
                      <div class="flex-1 text-center min-w-0 flex flex-col justify-center space-y-0.5 py-0.5 px-1">
                        <div class="text-[11px] font-black uppercase text-stone-950 truncate leading-snug tracking-wide">
                          {{ schoolProfile?.school_name || 'SEKOLAH INDONESIA' }}
                        </div>
                        <div class="text-[9.5px] font-bold uppercase text-stone-900 truncate leading-tight">
                          {{ card.event_title }}
                        </div>
                        <div class="text-[8.5px] font-semibold text-stone-700 leading-tight">
                          T.A. {{ card.academic_year }} • Semester {{ card.semester }}
                        </div>
                      </div>

                      <!-- Kanan: Meja Badge (Sisi Kanan Simetris Penyeimbang) -->
                      <div class="w-10 shrink-0 flex items-center justify-end">
                        <div class="font-mono font-bold text-[10.5px] uppercase text-stone-950 border border-stone-900 px-2 h-6 flex items-center justify-center rounded whitespace-nowrap leading-none">
                          #{{ card.seat_number }}
                        </div>
                      </div>
                    </div>

                    <!-- Badan Kartu: Biodata Siswa (Kiri) + Pas Foto 2x3 (Kanan) -->
                    <div class="flex items-center justify-between gap-2.5 py-2 flex-1">
                      <!-- Tabel Biodata -->
                      <table class="text-[9px] leading-relaxed flex-1">
                        <tbody>
                          <tr>
                            <td class="text-stone-700 w-16 py-0.5 font-semibold leading-tight">Nama</td>
                            <td class="w-1.5 text-stone-500 font-bold leading-tight">:</td>
                            <td class="font-bold text-stone-950 truncate max-w-[130px] leading-tight">{{ card.student_name }}</td>
                          </tr>
                          <tr>
                            <td class="text-stone-700 py-0.5 font-semibold leading-tight">NISN</td>
                            <td class="text-stone-500 font-bold leading-tight">:</td>
                            <td class="font-mono font-bold text-stone-900 leading-tight">{{ card.student_nisn || '-' }}</td>
                          </tr>
                          <tr>
                            <td class="text-stone-700 py-0.5 font-semibold leading-tight">Kelas</td>
                            <td class="text-stone-500 font-bold leading-tight">:</td>
                            <td class="font-bold text-stone-950 leading-tight">{{ card.class_name || card.student_class }}</td>
                          </tr>
                          <tr>
                            <td class="text-stone-700 py-0.5 font-semibold leading-tight">User Login</td>
                            <td class="text-stone-500 font-bold leading-tight">:</td>
                            <td class="font-mono font-bold text-stone-950 leading-tight">{{ card.student_nisn || '-' }}</td>
                          </tr>
                          <tr>
                            <td class="text-stone-700 py-0.5 font-semibold leading-tight">Ruang</td>
                            <td class="text-stone-500 font-bold leading-tight">:</td>
                            <td class="font-bold text-stone-950 leading-tight">{{ card.room_name || '-'}}</td>
                          </tr>
                          <tr>
                            <td class="text-stone-700 py-0.5 font-semibold leading-tight">Sesi</td>
                            <td class="text-stone-500 font-bold leading-tight">:</td>
                            <td class="font-bold text-stone-950 leading-tight">{{ card.session_name || '-' }}</td>
                          </tr>
                        </tbody>
                      </table>

                      <!-- Kotak Pas Foto 2x3 -->
                      <div class="w-12 h-16 border border-dashed border-stone-400 rounded flex flex-col items-center justify-center text-[8px] font-medium text-stone-500 bg-stone-50 shrink-0 select-none shadow-2xs">
                        <span>FOTO</span>
                        <span class="text-[7px] text-stone-400">2x3</span>
                      </div>
                    </div>

                    <!-- Footer Kartu: Catatan (Kiri) dan TTD Pengesahan (Kanan) Tanpa Border Garis -->
                    <div class="pt-1.5 flex justify-between items-end text-[8px]">
                      <!-- Catatan -->
                      <div class="max-w-[130px] text-stone-600 font-medium italic pr-1 text-[8px] leading-snug">
                        Catatan: Wajib membawa kartu ini selama pelaksanaan ujian.
                      </div>

                      <!-- TTD Kepala Sekolah -->
                      <div class="text-right shrink-0 flex flex-col items-end">
                        <div class="text-[8px] text-stone-800 font-semibold leading-tight">
                          {{ schoolProfile?.city_sign || 'Kota' }}, {{ formatIndoDate(card.schedules?.[0]?.exam_date || eventDetail?.start_date) }}
                        </div>
                        <div class="text-[8.5px] font-bold text-stone-950 leading-tight">Kepala Sekolah,</div>
                        <div class="h-6"></div>
                        <div class="font-bold underline text-[9.5px] text-stone-950 leading-tight">
                          {{ schoolProfile?.principal_name || 'Kepala Sekolah' }}
                        </div>
                        <div class="text-[7.5px] text-stone-700 font-mono font-semibold leading-tight">
                          NIP. {{ schoolProfile?.principal_nip || '-' }}
                        </div>
                      </div>
                    </div>
                  </div>
                </div>
                <!-- Pemisah Lembar untuk PDF & Print -->
                <div v-if="pageIdx < chunkedCards.length - 1" class="html2pdf__page-break print-page-break"></div>
              </div>
            </div>
            <div v-else class="py-24 text-center text-brand-muted bg-white rounded-lg border border-brand-border">
              Tidak ada data kartu peserta yang sesuai dengan filter atau nama siswa yang dicari.
            </div>
          </div>

          <!-- 2. LABEL MEJA KOMPUTER -->
          <div v-else-if="activeDocumentType === 'labels'">
            <div v-if="filteredLabels.length > 0" class="bg-white p-6 rounded shadow-md">
              <div class="grid grid-cols-3 gap-3">
                <div
                  v-for="lbl in filteredLabels"
                  :key="lbl.student_id"
                  class="bg-white border-2 border-dashed border-stone-700 rounded p-3 text-stone-900 space-y-1.5 font-sans print-avoid-break"
                >
                  <div class="flex items-center justify-between border-b border-stone-300 pb-1 gap-2">
                    <div class="truncate flex-1">
                      <span class="text-[8px] font-bold text-stone-500 uppercase block truncate leading-tight">{{ schoolProfile?.school_name || 'CBT EXAM' }}</span>
                      <span class="text-[9.5px] font-bold uppercase truncate block leading-tight">{{ lbl.event_title }}</span>
                    </div>
                    <span class="text-[10px] font-mono font-black bg-stone-900 text-white px-1.5 py-0.5 rounded shrink-0">
                      #{{ lbl.seat_number }}
                    </span>
                  </div>

                  <div class="text-xs font-black truncate">{{ lbl.student_name }}</div>
                  <div class="text-[10px] font-mono text-stone-700">NISN: {{ lbl.student_nisn || '-' }}</div>
                  <div class="text-[10px]">Kelas: <strong>{{ lbl.class_name || lbl.student_class }}</strong></div>

                  <div class="pt-1 text-[9px] text-stone-600 border-t border-stone-200 flex justify-between">
                    <span>{{ lbl.room_code }}</span>
                    <span>{{ lbl.session_name }}</span>
                  </div>
                </div>
              </div>
            </div>
            <div v-else class="py-24 text-center text-brand-muted bg-white rounded-lg border border-brand-border">
              Tidak ada label meja komputer yang sesuai dengan filter Kelas dan Ruangan yang dipilih.
            </div>
          </div>

          <!-- 3. PRESENSI FISIK SISWA -->
          <div v-else-if="activeDocumentType === 'attendance'">
            <div v-if="filteredAttendance.length > 0" class="space-y-6">
              <div
                v-for="(sheet, idx) in filteredAttendance"
                :key="idx"
                class="bg-white border border-stone-400 p-8 text-stone-900 space-y-4 font-sans print-page-break print-avoid-break rounded shadow-md mb-8 last:mb-0"
              >
                <!-- Kop Presensi Resmi -->
                <OfficialKopSurat :profile="schoolProfile" size="sm" />

                <!-- Judul & Info Ujian -->
                <div class="text-center pt-1 space-y-0.5">
                  <div class="text-sm font-black uppercase tracking-wider">DAFTAR HADIR PESERTA UJIAN</div>
                  <div class="text-xs font-bold uppercase text-stone-700">{{ sheet.event_title }}</div>
                </div>

                <div class="grid grid-cols-2 gap-x-4 gap-y-1 text-xs py-1.5 border-y border-stone-800 font-sans">
                  <div>Mata Pelajaran: <strong>{{ sheet.subject_name }}</strong></div>
                  <div>Hari, Tanggal: <strong>{{ formatIndoDate(sheet.exam_date) }}</strong></div>
                  <div>Ruang Ujian: <strong>{{ sheet.room_name }} ({{ sheet.room_code }})</strong></div>
                  <div>Waktu / Sesi: <strong>{{ sheet.session_name }} ({{ sheet.session_time }})</strong></div>
                  <div v-if="classFilter !== 'all'" class="col-span-2">Rombongan Belajar: <strong>Kelas {{ classFilter }}</strong></div>
                </div>

                <!-- Tabel Siswa & TTD -->
                <table class="w-full text-left text-xs border border-stone-800">
                  <thead class="bg-stone-200 border-b border-stone-800">
                    <tr>
                      <th class="py-2 px-2 border border-stone-800 text-center w-10">Meja</th>
                      <th class="py-2 px-3 border border-stone-800">Nama Siswa</th>
                      <th class="py-2 px-2 border border-stone-800 text-center w-28">NISN</th>
                      <th class="py-2 px-2 border border-stone-800 text-center w-20">Kelas</th>
                      <th class="py-2 px-3 border border-stone-800 text-center w-36">Tanda Tangan</th>
                    </tr>
                  </thead>
                  <tbody class="divide-y divide-stone-400">
                    <tr v-for="stu in sheet.students" :key="stu.student_id" class="print-avoid-break">
                      <td class="py-2 px-2 border border-stone-800 text-center font-bold">{{ stu.seat_number }}</td>
                      <td class="py-2 px-3 border border-stone-800 font-medium">{{ stu.student_name }}</td>
                      <td class="py-2 px-2 border border-stone-800 text-center font-mono">{{ stu.student_nisn || '-' }}</td>
                      <td class="py-2 px-2 border border-stone-800 text-center">{{ stu.class_name || stu.student_class }}</td>
                      <td class="py-2 px-3 border border-stone-800 text-stone-400 font-mono text-[10px]">
                        {{ stu.signature_placeholder || (stu.seat_number + '. ....................') }}
                      </td>
                    </tr>
                  </tbody>
                </table>

                <!-- Kolom Pengawas & Pengesahan -->
                <div class="pt-4 flex justify-between items-start text-xs font-sans print-avoid-break">
                  <div>
                    <div class="font-medium text-stone-700">Catatan Pengawas Ruang:</div>
                    <div class="border border-stone-300 w-72 h-14 mt-1 p-1 text-[10px] text-stone-400 italic">
                      Catatan ketertiban / siswa berhalangan...
                    </div>
                  </div>
                  <div class="text-right">
                    <div class="text-stone-700">{{ schoolProfile?.city_sign || 'Kota' }}, {{ formatIndoDate(sheet.exam_date) }}</div>
                    <div class="mt-1 font-medium text-stone-800">Guru Pengawas Ruang,</div>
                    <div class="font-bold underline text-stone-900 mt-12">{{ sheet.proctor_name || '....................................' }}</div>
                    <div class="text-[10px] text-stone-600">NIP: {{ sheet.proctor_nip || '-' }}</div>
                  </div>
                </div>
              </div>
            </div>
            <div v-else class="py-24 text-center text-brand-muted bg-white rounded-lg border border-brand-border">
              Tidak ada data lembar presensi yang sesuai dengan filter Kelas dan Ruangan yang dipilih.
            </div>
          </div>

          <!-- 4. BERITA ACARA PELAKSANAAN (BAP) -->
          <div v-else-if="activeDocumentType === 'bap'">
            <div v-if="filteredBAP.length > 0" class="space-y-6">
              <div
                v-for="(bap, idx) in filteredBAP"
                :key="idx"
                class="bg-white border border-stone-400 p-8 text-stone-900 space-y-4 font-sans text-xs print-page-break print-avoid-break rounded shadow-md mb-8 last:mb-0"
              >
                <!-- Kop BAP Resmi -->
                <OfficialKopSurat :profile="schoolProfile" size="sm" />

                <!-- Judul BAP -->
                <div class="text-center pt-1 space-y-0.5">
                  <div class="text-sm font-black uppercase tracking-wider">BERITA ACARA PELAKSANAAN UJIAN (BAP)</div>
                  <div class="text-xs font-bold uppercase text-stone-700">{{ bap.event_title }}</div>
                </div>

                <div class="space-y-3 leading-relaxed">
                  <p>
                    Pada hari ini, tanggal <strong>{{ formatIndoDate(bap.exam_date) }}</strong>, bertempat di <strong>{{ schoolProfile?.school_name || 'Satuan Pendidikan' }}</strong>, telah diselenggarakan Ujian dengan data pelaksanaan sebagai berikut:
                  </p>
                  <table class="w-full text-xs">
                    <tbody>
                      <tr><td class="w-48 py-0.5 font-medium">Mata Pelajaran</td><td class="w-3">:</td><td class="font-bold">{{ bap.subject_name }}</td></tr>
                      <tr><td class="py-0.5 font-medium">Ruang Ujian</td><td>:</td><td class="font-bold">{{ bap.room_name }} ({{ bap.room_code }})</td></tr>
                      <tr><td class="py-0.5 font-medium">Sesi & Waktu Pelaksanaan</td><td>:</td><td class="font-bold">{{ bap.session_name }} ({{ bap.session_time }})</td></tr>
                      <tr v-if="bap.filtered_class_name"><td class="py-0.5 font-medium">Cakupan Rombongan Belajar</td><td>:</td><td class="font-bold">Kelas {{ bap.filtered_class_name }}</td></tr>
                      <tr><td class="py-0.5 font-medium">Jumlah Peserta Terdaftar</td><td>:</td><td class="font-bold">{{ bap.total_registered }} orang</td></tr>
                      <tr><td class="py-0.5 font-medium">Jumlah Peserta Hadir</td><td>:</td><td class="font-bold">{{ bap.total_present }} orang</td></tr>
                      <tr><td class="py-0.5 font-medium">Jumlah Peserta Tidak Hadir</td><td>:</td><td class="font-bold">{{ bap.total_absent }} orang</td></tr>
                    </tbody>
                  </table>

                  <div class="space-y-1">
                    <div class="font-bold">Catatan Kejadian Selama Ujian:</div>
                    <div class="border border-stone-300 p-2.5 min-h-16 rounded bg-stone-50 whitespace-pre-line leading-relaxed">
                      {{ bap.bap_notes || 'Ujian berlangsung dengan tertib, lancar, dan aman sesuai tata tertib pengawasan.' }}
                    </div>
                  </div>

                  <p>
                    Demikian berita acara pelaksanaan ujian ini dibuat dengan sesungguhnya untuk dapat dipergunakan sebagaimana mestinya.
                  </p>

                  <div class="pt-6 flex justify-between items-start text-xs font-sans print-avoid-break">
                    <div class="text-center">
                      <div>Mengetahui,</div>
                      <div class="font-medium text-stone-800">Ketua Panitia Ujian</div>
                      <div class="font-bold underline text-stone-900 mt-12">{{ schoolProfile?.exam_committee_name || '....................................' }}</div>
                      <div class="text-[10px] text-stone-600">NIP: {{ schoolProfile?.exam_committee_nip || '-' }}</div>
                    </div>
                    <div class="text-center">
                      <div>{{ schoolProfile?.city_sign || 'Kota' }}, {{ formatIndoDate(bap.bap_signed_at || bap.exam_date) }}</div>
                      <div class="font-medium text-stone-800">Guru Pengawas Ruangan,</div>
                      <div class="font-bold underline text-stone-900 mt-12">{{ bap.proctor_name || '....................................' }}</div>
                      <div class="text-[10px] text-stone-600">NIP: {{ bap.proctor_nip || '-' }}</div>
                    </div>
                  </div>
                </div>
              </div>
            </div>
            <div v-else class="py-24 text-center text-brand-muted bg-white rounded-lg border border-brand-border">
              Tidak ada data berita acara pelaksanaan (BAP) yang sesuai dengan filter Kelas dan Ruangan yang dipilih.
            </div>
          </div>

          <!-- 5. DAFTAR HADIR PENGAWAS RUANG UJIAN (SEPEKAN) -->
          <div v-else-if="activeDocumentType === 'proctors'">
            <div v-if="proctorSheetsByDate.length > 0" class="space-y-8">
              <div
                v-for="(sheet, sheetIdx) in proctorSheetsByDate"
                :key="sheetIdx"
                class="a4-sheet-container bg-white border border-stone-300 p-8 text-stone-900 space-y-4 font-sans text-xs print-page-break print-avoid-break rounded shadow-md mb-8 last:mb-0"
              >
                <!-- Kop Surat Resmi -->
                <OfficialKopSurat :profile="schoolProfile" size="sm" />

                <!-- Judul Dokumen -->
                <div class="text-center pt-1 space-y-0.5">
                  <div class="text-sm font-black uppercase tracking-wider text-stone-950">
                    DAFTAR HADIR PENGAWAS RUANG UJIAN
                  </div>
                  <div class="text-xs font-bold uppercase text-stone-800">
                    {{ eventDetail?.title || 'PENILAIAN AKHIR SEMESTER' }}
                  </div>
                  <div class="text-[11px] font-medium text-stone-600">
                    Tahun Ajaran {{ eventDetail?.academic_year_name || '-' }} • Semester {{ eventDetail?.semester_name || '-' }}
                  </div>
                </div>

                <!-- Metadata Hari & Tanggal -->
                <div class="flex items-center justify-between text-xs pt-1 border-b border-stone-800 pb-1.5 font-medium">
                  <div>
                    Hari / Tanggal : <strong class="text-stone-950">{{ formatIndoDateWithDay(sheet.date) }}</strong>
                  </div>
                  <div>
                    Tempat : <strong class="text-stone-950">{{ schoolProfile?.school_name || 'Satuan Pendidikan' }}</strong>
                  </div>
                </div>

                <!-- Tabel Daftar Pengawas -->
                <div class="overflow-x-auto">
                  <table class="w-full text-[11px] border-collapse border border-stone-800">
                    <thead>
                      <tr class="bg-stone-100 text-stone-900 font-bold text-center">
                        <th class="border border-stone-800 py-1.5 px-2 w-8">No</th>
                        <th class="border border-stone-800 py-1.5 px-2 w-28">Ruang Ujian</th>
                        <th class="border border-stone-800 py-1.5 px-2 w-32">Sesi & Waktu</th>
                        <th class="border border-stone-800 py-1.5 px-2">Mata Pelajaran</th>
                        <th class="border border-stone-800 py-1.5 px-2">Nama Guru Pengawas</th>
                        <th class="border border-stone-800 py-1.5 px-2 w-28">NIP / NUPTK</th>
                        <th class="border border-stone-800 py-1.5 px-2 w-32">Tanda Tangan</th>
                      </tr>
                    </thead>
                    <tbody>
                      <tr
                        v-for="(item, idx) in sheet.assignments"
                        :key="item.id || idx"
                        class="border border-stone-800 hover:bg-stone-50"
                      >
                        <td class="border border-stone-800 py-2 px-1 text-center font-medium">{{ idx + 1 }}</td>
                        <td class="border border-stone-800 py-2 px-2 font-semibold">
                          {{ item.room_name }}
                          <span class="block text-[10px] text-stone-600 font-mono">({{ item.room_code }})</span>
                        </td>
                        <td class="border border-stone-800 py-2 px-2 text-center">
                          <span class="font-bold">{{ item.session_name }}</span>
                          <span class="block text-[10px] text-stone-600 font-mono">
                            {{ item.start_time }} - {{ item.end_time }}
                          </span>
                        </td>
                        <td class="border border-stone-800 py-2 px-2">
                          <div v-if="item.subjects && item.subjects.length > 0" class="space-y-0.5">
                            <div v-for="(sub, sIdx) in item.subjects" :key="sIdx" class="text-[11px] font-medium leading-tight">
                              <span class="font-bold text-stone-700 font-mono text-[10px]">Jam {{ sub.order }}:</span> {{ sub.name }}
                            </div>
                          </div>
                          <div v-else class="font-bold">{{ item.subject_name }}</div>
                          <div v-if="item.target_classes" class="text-[10px] text-stone-600 mt-0.5">
                            Kelas: {{ item.target_classes }}
                          </div>
                        </td>
                        <td class="border border-stone-800 py-2 px-2">
                          <div class="font-bold text-stone-950">
                            {{ item.proctor_name || '....................................' }}
                          </div>
                        </td>
                        <td class="border border-stone-800 py-2 px-2 font-mono text-[10px] text-center">
                          {{ item.proctor_nip || '-' }}
                        </td>
                        <td class="border border-stone-800 py-2 px-2 text-xs">
                          <!-- Tanda Tangan Zig-zag Khas Presensi Indonesia -->
                          <div :class="idx % 2 === 0 ? 'text-left pl-1' : 'text-right pr-2'">
                            <span class="font-bold text-[10px]">{{ idx + 1 }}.</span>
                            <span class="inline-block border-b border-dotted border-stone-600 w-16 ml-1"></span>
                          </div>
                        </td>
                      </tr>
                    </tbody>
                  </table>
                </div>

                <!-- Catatan & Pengesahan -->
                <div class="pt-4 flex justify-between items-start text-xs font-sans print-avoid-break">
                  <div class="max-w-xs text-[10px] text-stone-600 leading-relaxed italic">
                    <strong>Tata Tertib Pengawas:</strong><br />
                    1. Hadir di ruang pengawas 15 menit sebelum ujian dimulai.<br />
                    2. Mengambil naskah/token dan membagikan ke peserta.<br />
                    3. Menandatangani daftar hadir dan mengisi Berita Acara Ujian.
                  </div>

                  <div class="text-center text-xs">
                    <div class="text-stone-700">
                      {{ schoolProfile?.city_sign || 'Kota' }}, {{ formatIndoDate(sheet.date) }}
                    </div>
                    <div class="mt-0.5 font-bold text-stone-900">
                      Ketua Panitia Ujian,
                    </div>
                    <div class="font-bold underline text-stone-950 mt-12">
                      {{ schoolProfile?.exam_committee_name || schoolProfile?.principal_name || '....................................' }}
                    </div>
                    <div class="text-[10px] text-stone-600 font-mono">
                      NIP. {{ schoolProfile?.exam_committee_nip || schoolProfile?.principal_nip || '-' }}
                    </div>
                  </div>
                </div>
              </div>
            </div>
            <div v-else class="py-24 text-center text-brand-muted bg-white rounded-lg border border-brand-border">
              Tidak ada data penugasan pengawas ruang yang sesuai dengan filter yang dipilih.
            </div>
          </div>

        </div>

        <!-- Empty State jika belum ada event ujian dipilih -->
        <div v-else class="py-24 text-center text-brand-muted bg-white rounded-lg border border-brand-border space-y-2">
          <CalendarCheck class="w-8 h-8 mx-auto text-brand-muted" />
          <p class="font-semibold text-brand-dark text-sm">Pilih Event Ujian Terlebih Dahulu</p>
          <p class="text-xs">Silakan pilih salah satu event ujian pada filter di atas untuk memuat berkas cetak administrasi resmi.</p>
        </div>
      </div>

    </div>
  </AdminLayout>
</template>

<style>
/* CSS ATURAN CETAK DOKUMEN */
.exam-card-item {
  font-family: Arial, "Helvetica Neue", Helvetica, sans-serif !important;
  box-sizing: border-box;
  page-break-inside: avoid;
  break-inside: avoid;
}

.a4-sheet-container {
  width: 100%;
  max-width: 200mm;
  box-sizing: border-box;
  page-break-inside: avoid;
  break-inside: avoid;
}

.print-page-break:not(:last-child),
.html2pdf__page-break {
  page-break-after: always;
  break-after: page;
}

.html2pdf__page-break {
  height: 0;
  display: block;
}

.print-avoid-break {
  page-break-inside: avoid;
  break-inside: avoid;
}

@page {
  size: A4 portrait;
  margin: 5mm;
}

@media print {
  /* Sembunyikan seluruh sidebar, header portal, dan toolbar tombol */
  body * {
    visibility: hidden !important;
  }

  .no-print,
  aside,
  header,
  nav {
    display: none !important;
    visibility: hidden !important;
  }

  /* Tampilkan hanya lembar kerja dokumen cetak */
  #printable-document-content,
  #printable-document-content * {
    visibility: visible !important;
  }

  #printable-document-content {
    position: absolute !important;
    left: 0 !important;
    top: 0 !important;
    width: 100% !important;
    max-width: 100% !important;
    margin: 0 !important;
    padding: 0 !important;
    background: white !important;
  }

  .a4-sheet-container {
    box-shadow: none !important;
    margin: 0 !important;
    padding: 5mm 3mm !important;
    width: 100% !important;
    max-width: 100% !important;
    border: none !important;
  }

  .print-page-break:not(:last-child) {
    page-break-after: always !important;
    break-after: page !important;
  }

  .print-avoid-break {
    page-break-inside: avoid !important;
    break-inside: avoid !important;
  }
}
</style>

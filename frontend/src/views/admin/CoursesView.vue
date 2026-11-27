<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import AdminLayout from '@/layouts/AdminLayout.vue'
import TeacherLayout from '@/layouts/TeacherLayout.vue'
import { coursesApi } from '@/api/courses'
import { academicApi } from '@/api/academic'
import { useAuthStore } from '@/stores/auth'
import { useToastStore } from '@/stores/toast'
import { useConfirmStore } from '@/stores/confirm'
import BaseModal from '@/components/common/BaseModal.vue'
import {
  BookOpen,
  Plus,
  Search,
  ArrowUpDown,
  Edit3,
  Trash2,
  Users,
  RefreshCw,
  Layers,
  CheckCircle2,
  AlertCircle,
  X,
  Table as TableIcon,
  LayoutGrid,
  Award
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
const courses = ref([])
const subjects = ref([])
const classes = ref([])
const teachers = ref([])
const departments = ref([])

// Tampilan: 'table' atau 'cards'
const viewMode = ref('table')

// Filter, Pencarian, & Pagination
const selectedDept = ref('all')
const selectedStatus = ref('all')
const searchQuery = ref('')
const currentPage = ref(1)
const pageSize = ref(10)
const sortColumn = ref('title')
const sortDirection = ref('asc')

// State Modal Kursus
const showCourseModal = ref(false)
const isSavingCourse = ref(false)
const courseModalMode = ref('create') // 'create' | 'edit'
const courseForm = ref({
  id: '',
  subject_id: '',
  class_id: '',
  teacher_id: '',
  title: '',
  description: '',
  status: 'published'
})

const navigateToCourseDetail = (courseId) => {
  if (isTeacherPortal.value) {
    router.push(`/teacher/courses/${courseId}`)
  } else {
    router.push(`/admin/courses/${courseId}`)
  }
}

const navigateToGradebook = (courseId) => {
  if (isTeacherPortal.value) {
    router.push(`/teacher/gradebook?course_id=${courseId}`)
  } else {
    router.push(`/admin/gradebook?course_id=${courseId}`)
  }
}

// Mengambil seluruh master data yang dibutuhkan
const fetchInitialData = async () => {
  isLoading.value = true
  try {
    const [cRes, sRes, clRes, tRes, dRes] = await Promise.all([
      coursesApi.getCourses({ limit: 100 }),
      academicApi.getSubjects(),
      academicApi.getClasses({ limit: 100 }),
      academicApi.getTeachers(),
      academicApi.getDepartments()
    ])

    courses.value = cRes.data?.data?.items || (Array.isArray(cRes.data?.data) ? cRes.data.data : [])
    subjects.value = Array.isArray(sRes.data?.data) ? sRes.data.data : (sRes.data?.data?.items || [])
    classes.value = Array.isArray(clRes.data?.data) ? clRes.data.data : (clRes.data?.data?.items || [])
    teachers.value = Array.isArray(tRes.data?.data) ? tRes.data.data : (tRes.data?.data?.items || [])
    departments.value = Array.isArray(dRes.data?.data) ? dRes.data.data : (dRes.data?.data?.items || [])
  } catch (err) {
    console.error('Gagal memuat data kursus:', err)
    toastStore.error('Gagal Memuat Data', 'Terjadi kesalahan saat memuat data kursus.')
  } finally {
    isLoading.value = false
  }
}

onMounted(() => {
  fetchInitialData()
})

// Ringkasan Statistik Kursus
const statsSummary = computed(() => {
  const total = courses.value.length
  const published = courses.value.filter(c => c.status === 'published').length
  const totalSections = courses.value.reduce((acc, c) => acc + (c.sections_count || 0), 0)
  const totalStudents = courses.value.reduce((acc, c) => acc + (c.students_count || 0), 0)
  return { total, published, totalSections, totalStudents }
})

// Penyaringan dan Pengurutan Data Kursus
const filteredCourses = computed(() => {
  let list = courses.value.filter(item => {
    const matchesDept = selectedDept.value === 'all' ||
      item.department_id === selectedDept.value ||
      item.department_code === selectedDept.value

    const matchesStatus = selectedStatus.value === 'all' || item.status === selectedStatus.value

    const q = searchQuery.value.toLowerCase().trim()
    const matchesSearch = !q ||
      item.title.toLowerCase().includes(q) ||
      (item.subject_name && item.subject_name.toLowerCase().includes(q)) ||
      (item.subject_code && item.subject_code.toLowerCase().includes(q)) ||
      (item.class_name && item.class_name.toLowerCase().includes(q)) ||
      (item.teacher_name && item.teacher_name.toLowerCase().includes(q))

    return matchesDept && matchesStatus && matchesSearch
  })

  list.sort((a, b) => {
    let valA = a[sortColumn.value]
    let valB = b[sortColumn.value]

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
  return Math.ceil(filteredCourses.value.length / pageSize.value) || 1
})

const paginatedCourses = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  return filteredCourses.value.slice(start, start + pageSize.value)
})

const handleSort = (col) => {
  if (sortColumn.value === col) {
    sortDirection.value = sortDirection.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortColumn.value = col
    sortDirection.value = 'asc'
  }
}

// Buka Modal Buat Kursus
const openCreateCourseModal = () => {
  courseModalMode.value = 'create'
  courseForm.value = {
    id: '',
    subject_id: '',
    class_id: '',
    teacher_id: '',
    title: '',
    description: '',
    status: 'published'
  }
  showCourseModal.value = true
}

// Buka Modal Edit Kursus
const openEditCourseModal = (course) => {
  courseModalMode.value = 'edit'
  courseForm.value = {
    id: course.id,
    subject_id: course.subject_id,
    class_id: course.class_id,
    teacher_id: course.teacher_id || '',
    title: course.title,
    description: course.description || '',
    status: course.status
  }
  showCourseModal.value = true
}

// Otomatis berikan saran judul ketika mapel atau rombel dipilih
const onSubjectOrClassChange = () => {
  if (courseModalMode.value === 'create' && courseForm.value.subject_id && courseForm.value.class_id) {
    const s = subjects.value.find(sub => sub.id === courseForm.value.subject_id)
    const c = classes.value.find(cls => cls.id === courseForm.value.class_id)
    if (s && c) {
      courseForm.value.title = `${s.name} Kelas ${c.name}`
    }
  }
}

// Simpan Kursus (Create / Update)
const handleSaveCourse = async () => {
  if (!courseForm.value.subject_id || !courseForm.value.class_id || !courseForm.value.title.trim()) {
    toastStore.error('Validasi Gagal', 'Mata pelajaran, rombel kelas, dan judul kursus wajib diisi.')
    return
  }

  isSavingCourse.value = true
  try {
    const payload = {
      subject_id: courseForm.value.subject_id,
      class_id: courseForm.value.class_id,
      teacher_id: courseForm.value.teacher_id ? courseForm.value.teacher_id : null,
      title: courseForm.value.title.trim(),
      description: courseForm.value.description ? courseForm.value.description.trim() : null,
      status: courseForm.value.status
    }

    if (courseModalMode.value === 'create') {
      const res = await coursesApi.createCourse(payload)
      toastStore.success('Kursus Dibuat', 'Kursus berhasil dibuat dan peserta otomatis didaftarkan.')
      if (res.data?.data) {
        courses.value.unshift(res.data.data)
      } else {
        await refreshCourses()
      }
    } else {
      const res = await coursesApi.updateCourse(courseForm.value.id, payload)
      toastStore.success('Kursus Diperbarui', 'Data kursus berhasil diperbarui.')
      const idx = courses.value.findIndex(c => c.id === courseForm.value.id)
      if (idx !== -1 && res.data?.data) {
        courses.value[idx] = res.data.data
      } else {
        await refreshCourses()
      }
    }

    showCourseModal.value = false
  } catch (err) {
    const msg = err.response?.data?.message || err.message || 'Gagal menyimpan kursus'
    toastStore.error('Gagal Menyimpan', msg)
  } finally {
    isSavingCourse.value = false
  }
}

// Konfirmasi & Hapus Kursus
const openDeleteModal = async (course) => {
  const confirmed = await confirmStore.ask({
    title: 'Hapus Kursus',
    message: `Kursus "${course.title}" akan dihapus secara permanen dari sistem beserta seluruh materi di dalamnya. Tindakan ini tidak dapat dibatalkan.`,
    confirmText: 'Hapus Kursus',
    confirmVariant: 'danger'
  })
  if (!confirmed) return

  try {
    await coursesApi.deleteCourse(course.id)
    courses.value = courses.value.filter(c => c.id !== course.id)
    toastStore.success('Kursus Dihapus', `Kursus ${course.title} berhasil dihapus.`)
  } catch (err) {
    const msg = err.response?.data?.message || err.message || 'Gagal menghapus kursus'
    toastStore.error('Gagal Menghapus', msg)
  }
}

// Sinkronisasi Peserta Rombel ke Kursus
const handleSyncEnrollments = async (course) => {
  try {
    await coursesApi.syncEnrollments(course.id)
    toastStore.success('Sinkronisasi Sukses', `Peserta rombel berhasil disinkronkan ke kursus ${course.title}.`)
    await refreshCourses()
  } catch (err) {
    const msg = err.response?.data?.message || err.message || 'Gagal sinkronisasi peserta'
    toastStore.error('Gagal Sinkronisasi', msg)
  }
}

// Refresh Daftar Kursus
const refreshCourses = async () => {
  try {
    const res = await coursesApi.getCourses({ limit: 100 })
    courses.value = res.data?.data?.items || []
  } catch (err) {
    console.error('Gagal memuat ulang kursus:', err)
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
            {{ isTeacherPortal ? 'Kursus dan Mata Pelajaran Saya' : 'Manajemen Kursus dan Silabus' }}
          </h2>
          <p class="text-xs text-brand-muted mt-0.5">
            {{ isTeacherPortal ? 'Daftar kelas dan mata pelajaran yang Anda ampu pada semester aktif.' : 'Daftar mata pelajaran aktif, guru pengampu, dan pemantauan capaian kurikulum per rombel.' }}
          </p>
        </div>
        <div class="flex items-center gap-2">
          <button
            v-if="!isTeacherPortal && authStore.hasPermission('courses.create')"
            @click="openCreateCourseModal"
            class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark transition-colors shadow-xs cursor-pointer"
          >
            <Plus class="w-3.5 h-3.5" />
            <span>Buat Kursus Baru</span>
          </button>
        </div>
      </div>

      <!-- Ringkasan Statistik Cepat -->
      <div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Total Kursus</span>
            <BookOpen class="w-4 h-4 text-brand-primary" />
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">{{ statsSummary.total }}</p>
        </div>
        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Terpublikasi</span>
            <CheckCircle2 class="w-4 h-4 text-emerald-600" />
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">{{ statsSummary.published }}</p>
        </div>
        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Total Modul/Bab</span>
            <Layers class="w-4 h-4 text-brand-goldDark" />
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">{{ statsSummary.totalSections }}</p>
        </div>
        <div class="bg-brand-surface p-3.5 rounded-lg border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-brand-muted">Siswa Terdaftar</span>
            <Users class="w-4 h-4 text-brand-primary" />
          </div>
          <p class="text-xl font-bold text-brand-dark mt-1">{{ statsSummary.totalStudents }}</p>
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

            <!-- Filter Status -->
            <div class="flex items-center gap-1.5 text-brand-muted">
              <span>Status:</span>
              <select
                v-model="selectedStatus"
                @change="currentPage = 1"
                class="px-2 py-1 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
              >
                <option value="all">Semua Status</option>
                <option value="published">Published</option>
                <option value="draft">Draft</option>
                <option value="archived">Archived</option>
              </select>
            </div>

            <!-- Tab Filter Departemen / Program -->
            <div class="flex items-center gap-1 overflow-x-auto pb-1 md:pb-0">
              <button
                @click="selectedDept = 'all'; currentPage = 1"
                class="px-2.5 py-1 rounded text-xs transition-colors cursor-pointer"
                :class="selectedDept === 'all' ? 'bg-brand-primary text-white font-bold' : 'text-brand-muted hover:text-brand-dark font-semibold'"
              >
                Semua ({{ courses.length }})
              </button>
              <button
                v-for="dept in departments"
                :key="dept.id"
                @click="selectedDept = dept.id; currentPage = 1"
                class="px-2.5 py-1 rounded text-xs transition-colors cursor-pointer whitespace-nowrap"
                :class="selectedDept === dept.id ? 'bg-brand-primary text-white font-bold' : 'text-brand-muted hover:text-brand-dark font-semibold'"
              >
                {{ dept.code || dept.name }}
              </button>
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
                placeholder="Cari mata pelajaran, guru, rombel..."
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
          <table class="min-w-[760px] w-full text-left text-xs border-collapse">
            <thead class="bg-brand-cream/70 border-b border-brand-border text-brand-muted text-[11px] font-bold">
              <tr>
                <th @click="handleSort('title')" class="p-3 cursor-pointer select-none hover:text-brand-dark transition-colors">
                  <div class="flex items-center gap-1 whitespace-nowrap">
                    <span>Mata Pelajaran</span>
                    <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                  </div>
                </th>
                <th @click="handleSort('department_name')" class="p-3 cursor-pointer select-none hover:text-brand-dark transition-colors">
                  <div class="flex items-center gap-1 whitespace-nowrap">
                    <span>Program</span>
                    <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                  </div>
                </th>
                <th @click="handleSort('teacher_name')" class="p-3 cursor-pointer select-none hover:text-brand-dark transition-colors">
                  <div class="flex items-center gap-1 whitespace-nowrap">
                    <span>Guru Pengampu</span>
                    <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                  </div>
                </th>
                <th class="p-3 whitespace-nowrap">Rombel Target</th>
                <th class="p-3 whitespace-nowrap">Peserta</th>
                <th class="p-3 whitespace-nowrap">Silabus & Materi</th>
                <th @click="handleSort('progress')" class="p-3 cursor-pointer select-none hover:text-brand-dark transition-colors">
                  <div class="flex items-center gap-1 whitespace-nowrap">
                    <span>Capaian</span>
                    <ArrowUpDown class="w-3 h-3 text-brand-muted" />
                  </div>
                </th>
                <th class="p-3 whitespace-nowrap">Status</th>
                <th class="p-3 text-right whitespace-nowrap">Aksi</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-brand-border">
              <tr v-if="isLoading">
                <td colspan="9" class="p-8 text-center text-brand-muted">
                  Memuat data kursus...
                </td>
              </tr>
              <tr v-else-if="paginatedCourses.length === 0">
                <td colspan="9" class="p-8 text-center text-brand-muted">
                  Tidak ada kursus yang sesuai dengan kriteria filter atau pencarian.
                </td>
              </tr>
              <tr
                v-for="course in paginatedCourses"
                :key="course.id"
                class="hover:bg-brand-cream/30 transition-colors"
              >
                <!-- Kolom Mata Pelajaran -->
                <td class="p-3">
                  <p
                    @click="navigateToCourseDetail(course.id)"
                    class="font-bold text-brand-dark hover:text-brand-primary transition-colors cursor-pointer"
                  >
                    {{ course.title }}
                  </p>
                  <span class="text-[10px] font-mono text-brand-muted">
                    {{ course.subject_name }} ({{ course.subject_code }})
                  </span>
                </td>

                <!-- Kolom Program / Departemen -->
                <td class="p-3 whitespace-nowrap">
                  <span class="px-2 py-0.5 rounded bg-brand-sand text-brand-dark font-semibold text-[10px] border border-brand-border">
                    {{ course.department_code || course.department_name }}
                  </span>
                </td>

                <!-- Kolom Guru Pengampu -->
                <td class="p-3">
                  <p v-if="course.teacher_name" class="font-medium text-brand-dark">
                    {{ course.teacher_name }}
                  </p>
                  <span v-else class="text-[11px] text-brand-muted italic">
                    Belum ditugaskan
                  </span>
                </td>

                <!-- Kolom Rombel Target -->
                <td class="p-3 whitespace-nowrap text-brand-dark font-medium">
                  Kelas {{ course.class_name }}
                </td>

                <!-- Kolom Peserta & Tombol Sinkronisasi -->
                <td class="p-3 whitespace-nowrap">
                  <div class="flex items-center gap-1.5">
                    <span class="font-bold text-brand-dark">{{ course.students_count }} Siswa</span>
                    <button
                      @click="handleSyncEnrollments(course)"
                      class="p-1 rounded text-brand-muted hover:text-brand-primary hover:bg-brand-cream transition-colors cursor-pointer"
                      title="Sinkronkan Peserta Rombel"
                    >
                      <RefreshCw class="w-3 h-3" />
                    </button>
                  </div>
                </td>

                <!-- Kolom Silabus & Materi -->
                <td class="p-3 whitespace-nowrap">
                  <button
                    @click="navigateToCourseDetail(course.id)"
                    class="inline-flex items-center gap-1.5 text-xs text-brand-primary hover:underline font-semibold cursor-pointer"
                    title="Buka Halaman Silabus & Materi Pembelajaran"
                  >
                    <Layers class="w-3.5 h-3.5" />
                    <span>{{ course.sections_count }} Bab, {{ course.lessons_count }} Materi</span>
                  </button>
                </td>

                <!-- Kolom Progres Capaian -->
                <td class="p-3 whitespace-nowrap">
                  <div class="flex items-center gap-2">
                    <div class="w-16 bg-stone-200 h-1.5 rounded overflow-hidden">
                      <div class="bg-brand-primary h-full rounded" :style="{ width: `${course.progress}%` }"></div>
                    </div>
                    <span class="font-bold text-[11px] text-brand-dark">{{ course.progress }}%</span>
                  </div>
                </td>

                <!-- Kolom Status -->
                <td class="p-3 whitespace-nowrap">
                  <span
                    v-if="course.status === 'published'"
                    class="px-2 py-0.5 rounded bg-emerald-50 text-emerald-800 text-[10px] font-semibold border border-emerald-200"
                  >
                    Published
                  </span>
                  <span
                    v-else-if="course.status === 'draft'"
                    class="px-2 py-0.5 rounded bg-amber-50 text-amber-800 text-[10px] font-semibold border border-amber-200"
                  >
                    Draft
                  </span>
                  <span
                    v-else
                    class="px-2 py-0.5 rounded bg-stone-100 text-stone-600 text-[10px] font-semibold border border-stone-200"
                  >
                    Archived
                  </span>
                </td>

                <!-- Kolom Aksi -->
                <td class="p-3 text-right whitespace-nowrap">
                  <div class="inline-flex items-center justify-end gap-1">
                    <button
                      @click="navigateToGradebook(course.id)"
                      class="p-1.5 rounded hover:bg-brand-cream text-indigo-600 hover:text-indigo-800 transition-colors cursor-pointer"
                      title="Buka Buku Nilai Kelas"
                    >
                      <Award class="w-3.5 h-3.5" />
                    </button>
                    <button
                      @click="navigateToCourseDetail(course.id)"
                      class="p-1.5 rounded hover:bg-brand-cream text-brand-primary transition-colors cursor-pointer"
                      title="Kelola Silabus & Materi"
                    >
                      <BookOpen class="w-3.5 h-3.5" />
                    </button>
                    <button
                      v-if="!isTeacherPortal && authStore.hasPermission('courses.edit')"
                      @click="openEditCourseModal(course)"
                      class="p-1.5 rounded hover:bg-brand-cream text-brand-muted hover:text-brand-dark transition-colors cursor-pointer"
                      title="Ubah Data Kursus"
                    >
                      <Edit3 class="w-3.5 h-3.5" />
                    </button>
                    <button
                      v-if="!isTeacherPortal && authStore.hasPermission('courses.delete')"
                      @click="openDeleteModal(course)"
                      class="p-1.5 rounded hover:bg-red-50 text-red-600 hover:text-red-700 transition-colors cursor-pointer"
                      title="Hapus Kursus"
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
            v-for="course in paginatedCourses"
            :key="course.id"
            class="bg-white rounded-lg border border-brand-border p-4 flex flex-col justify-between hover:shadow-md transition-shadow"
          >
            <div>
              <div class="flex items-start justify-between gap-2 mb-2">
                <span class="px-2 py-0.5 rounded bg-brand-sand text-brand-dark font-semibold text-[10px] border border-brand-border">
                  {{ course.department_code || course.department_name }}
                </span>
                <span
                  v-if="course.status === 'published'"
                  class="px-2 py-0.5 rounded bg-emerald-50 text-emerald-800 text-[10px] font-semibold border border-emerald-200"
                >
                  Published
                </span>
                <span
                  v-else
                  class="px-2 py-0.5 rounded bg-amber-50 text-amber-800 text-[10px] font-semibold border border-amber-200"
                >
                  Draft
                </span>
              </div>

              <h4 class="font-bold text-sm text-brand-dark line-clamp-1">{{ course.title }}</h4>
              <p class="text-[11px] text-brand-muted font-mono mt-0.5">{{ course.subject_name }} - {{ course.subject_code }}</p>

              <p class="text-xs text-brand-muted mt-2 line-clamp-2">
                {{ course.description || 'Tidak ada deskripsi kursus.' }}
              </p>

              <div class="mt-3.5 pt-3 border-t border-brand-border/60 space-y-1.5 text-xs">
                <div class="flex items-center justify-between text-brand-muted">
                  <span>Guru Pengampu:</span>
                  <span class="font-medium text-brand-dark">{{ course.teacher_name || 'Belum ditugaskan' }}</span>
                </div>
                <div class="flex items-center justify-between text-brand-muted">
                  <span>Rombel Sasaran:</span>
                  <span class="font-medium text-brand-dark">Kelas {{ course.class_name }}</span>
                </div>
                <div class="flex items-center justify-between text-brand-muted">
                  <span>Peserta Terdaftar:</span>
                  <span class="font-bold text-brand-dark">{{ course.students_count }} Siswa</span>
                </div>
              </div>

              <!-- Capaian Silabus -->
              <div class="mt-3">
                <div class="flex items-center justify-between text-[11px] font-medium text-brand-muted mb-1">
                  <span>Silabus ({{ course.sections_count }} Bab, {{ course.lessons_count }} Materi)</span>
                  <span class="font-bold text-brand-dark">{{ course.progress }}%</span>
                </div>
                <div class="w-full bg-stone-200 h-1.5 rounded overflow-hidden">
                  <div class="bg-brand-primary h-full rounded" :style="{ width: `${course.progress}%` }"></div>
                </div>
              </div>
            </div>

            <!-- Aksi Kartu -->
            <div class="mt-4 pt-3 border-t border-brand-border flex items-center justify-between">
              <div class="flex items-center gap-2">
                <button
                  @click="navigateToCourseDetail(course.id)"
                  class="inline-flex items-center gap-1 text-xs font-semibold text-brand-primary hover:text-brand-primaryDark cursor-pointer"
                >
                  <Layers class="w-3.5 h-3.5" />
                  <span>Kelola Silabus</span>
                </button>
                <button
                  @click="navigateToGradebook(course.id)"
                  class="inline-flex items-center gap-1 text-xs font-semibold text-indigo-600 hover:text-indigo-800 cursor-pointer ml-1"
                >
                  <Award class="w-3.5 h-3.5" />
                  <span>Buku Nilai</span>
                </button>
              </div>
              <div class="flex items-center gap-1">
                <button
                  v-if="!isTeacherPortal && authStore.hasPermission('courses.edit')"
                  @click="openEditCourseModal(course)"
                  class="p-1.5 rounded hover:bg-brand-cream text-brand-muted hover:text-brand-dark transition-colors cursor-pointer"
                  title="Ubah Kursus"
                >
                  <Edit3 class="w-3.5 h-3.5" />
                </button>
                <button
                  v-if="!isTeacherPortal && authStore.hasPermission('courses.delete')"
                  @click="openDeleteModal(course)"
                  class="p-1.5 rounded hover:bg-red-50 text-red-600 transition-colors cursor-pointer"
                  title="Hapus Kursus"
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
            Menampilkan {{ filteredCourses.length === 0 ? 0 : (currentPage - 1) * pageSize + 1 }}
            sampai {{ Math.min(currentPage * pageSize, filteredCourses.length) }}
            dari {{ filteredCourses.length }} kursus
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

    <!-- MODAL 1: FORM BUAT / UBAH KURSUS -->
    <BaseModal
      :isOpen="showCourseModal"
      :title="courseModalMode === 'create' ? 'Buat Kursus Baru' : 'Ubah Data Kursus'"
      subtitle="Pengaturan mata pelajaran, rombel kelas sasaran, dan guru pengampu"
      maxWidth="max-w-lg"
      @close="showCourseModal = false"
    >
      <form id="courseForm" @submit.prevent="handleSaveCourse" class="space-y-3.5 text-xs">
        <!-- Pilih Mata Pelajaran -->
        <div>
          <label class="block font-semibold text-brand-dark mb-1">Mata Pelajaran</label>
          <select
            v-model="courseForm.subject_id"
            @change="onSubjectOrClassChange"
            required
            class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
          >
            <option value="" disabled>Pilih Mata Pelajaran...</option>
            <option v-for="sub in subjects" :key="sub.id" :value="sub.id">
              {{ sub.name }} ({{ sub.code }})
            </option>
          </select>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <!-- Pilih Rombel Sasaran -->
          <div>
            <label class="block font-semibold text-brand-dark mb-1">Rombel Sasaran</label>
            <select
              v-model="courseForm.class_id"
              @change="onSubjectOrClassChange"
              required
              class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
            >
              <option value="" disabled>Pilih Rombel...</option>
              <option v-for="cls in classes" :key="cls.id" :value="cls.id">
                Kelas {{ cls.name }} (Tingkat {{ cls.grade_level }})
              </option>
            </select>
          </div>

          <!-- Pilih Guru Pengampu -->
          <div>
            <label class="block font-semibold text-brand-dark mb-1">Guru Pengampu</label>
            <select
              v-model="courseForm.teacher_id"
              class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
            >
              <option value="">Belum Ditugaskan</option>
              <option v-for="t in teachers" :key="t.id" :value="t.id">
                {{ t.full_name }} {{ t.specialization ? `(${t.specialization})` : '' }}
              </option>
            </select>
          </div>
        </div>

        <!-- Judul Kursus -->
        <div>
          <label class="block font-semibold text-brand-dark mb-1">Judul Kursus</label>
          <input
            type="text"
            v-model="courseForm.title"
            required
            placeholder="Contoh: Matematika Kelas VII-A"
            class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
          />
        </div>

        <!-- Deskripsi Kursus -->
        <div>
          <label class="block font-semibold text-brand-dark mb-1">Deskripsi Singkat / Silabus Ringkas</label>
          <textarea
            v-model="courseForm.description"
            rows="3"
            placeholder="Penjelasan materi pokok, target capaian belajar, atau referensi..."
            class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
          ></textarea>
        </div>

        <!-- Status Kursus -->
        <div>
          <label class="block font-semibold text-brand-dark mb-1">Status Kursus</label>
          <select
            v-model="courseForm.status"
            class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
          >
            <option value="published">Published (Siswa dapat mengakses kursus)</option>
            <option value="draft">Draft (Hanya dapat dilihat guru dan admin)</option>
            <option value="archived">Archived (Diarsipkan / Selesai)</option>
          </select>
        </div>
      </form>

      <!-- Tombol Aksi Footer -->
      <template #footer>
        <button
          type="button"
          @click="showCourseModal = false"
          class="px-3.5 py-1.5 rounded-md border border-brand-border bg-white text-xs font-semibold text-brand-dark hover:bg-brand-cream transition-colors cursor-pointer"
        >
          Batal
        </button>
        <button
          type="submit"
          form="courseForm"
          :disabled="isSavingCourse"
          class="px-4 py-1.5 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark transition-colors inline-flex items-center gap-2 cursor-pointer disabled:opacity-50"
        >
          <span v-if="isSavingCourse">Menyimpan...</span>
          <span v-else>{{ courseModalMode === 'create' ? 'Simpan Kursus' : 'Simpan Perubahan' }}</span>
        </button>
      </template>
    </BaseModal>

  </component>
</template>

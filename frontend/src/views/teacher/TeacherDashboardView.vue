<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import TeacherLayout from '@/layouts/TeacherLayout.vue'
import { useAuthStore } from '@/stores/auth'
import { academicApi } from '@/api/academic'
import { dashboardApi } from '@/api/dashboard'
import BaseModal from '@/components/common/BaseModal.vue'
import {
  GraduationCap,
  BookOpen,
  BookMarked,
  AlertCircle,
  Search,
  Table as TableIcon,
  LayoutGrid,
  ArrowUpDown,
  Users
} from 'lucide-vue-next'

const authStore = useAuthStore()

const isLoading = ref(true)
const errorMessage = ref('')
const teacherStats = ref(null)

const activeAcademicYear = computed(() => {
  return teacherStats.value?.active_academic_year?.name || '2026/2027'
})

const activeSemester = computed(() => {
  return teacherStats.value?.active_semester?.name || 'Ganjil'
})

// Tampilan Rombel: 'table' (DataTable) atau 'cards' (Kartu Grid)
const rombelViewMode = ref('table')

// Filter, Sort, & Pagination Rombel (Filter via Search Box)
const classesSearch = ref('')
const classesPage = ref(1)
const classesPageSize = ref(10)
const classesSortCol = ref('name') // 'name', 'grade', 'dept', 'teacher', 'count'
const classesSortDir = ref('asc')

const availableClasses = computed(() => {
  return teacherStats.value?.classes || []
})

const totalStudentsDisplay = computed(() => {
  return teacherStats.value?.total_students_count || 0
})

const filteredClasses = computed(() => {
  const q = classesSearch.value.toLowerCase().trim()
  let list = availableClasses.value.filter(item => {
    if (!q) return true
    const teacherName = item.homeroom_teacher || item.homeroom_teacher_name || ''
    return (
      item.name.toLowerCase().includes(q) ||
      (item.department_name && item.department_name.toLowerCase().includes(q)) ||
      (item.department_code && item.department_code.toLowerCase().includes(q)) ||
      teacherName.toLowerCase().includes(q)
    )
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
      valA = (a.homeroom_teacher || a.homeroom_teacher_name || '').toLowerCase()
      valB = (b.homeroom_teacher || b.homeroom_teacher_name || '').toLowerCase()
    } else if (classesSortCol.value === 'count') {
      valA = a.student_count || 0
      valB = b.student_count || 0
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

watch([classesSearch, classesPageSize], () => {
  classesPage.value = 1
})

// Modal Rincian Siswa Rombel
const isRombelStudentsModalOpen = ref(false)
const selectedRombel = ref(null)
const rombelStudents = ref([])
const isLoadingRombelStudents = ref(false)

const displayedRombelStudents = computed(() => {
  return rombelStudents.value.filter(s => s.academic_status === 'active')
})

const openRombelStudentsModal = async (cls) => {
  selectedRombel.value = cls
  isRombelStudentsModalOpen.value = true
  isLoadingRombelStudents.value = true
  try {
    const res = await academicApi.getClassStudents(cls.id)
    rombelStudents.value = res.data?.data || []
  } catch (err) {
    console.error('Gagal mengambil daftar siswa rombel:', err)
  } finally {
    isLoadingRombelStudents.value = false
  }
}

const fetchTeacherStats = async () => {
  isLoading.value = true
  errorMessage.value = ''
  try {
    const res = await dashboardApi.getTeacherStats()
    teacherStats.value = res.data?.data || null
  } catch (err) {
    errorMessage.value = err.response?.data?.message || 'Gagal menghubungi server untuk memuat data dasbor.'
  } finally {
    isLoading.value = false
  }
}

onMounted(() => {
  fetchTeacherStats()
})
</script>

<template>
  <TeacherLayout>
    <div class="space-y-6">

      <!-- Header Selamat Datang -->
      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 pb-2 border-b border-brand-border">
        <div>
          <div class="inline-flex items-center gap-1.5 text-[11px] font-semibold text-brand-muted mb-1">
            <span class="w-2 h-2 rounded-full bg-brand-gold shrink-0"></span>
            Selamat Datang, Bapak/Ibu Guru
          </div>
          <h2 class="text-xl font-bold text-brand-dark">{{ authStore.user?.full_name || 'Guru' }}</h2>
          <p class="text-xs text-brand-muted mt-0.5">
            <span v-if="teacherStats?.nip">NIP: {{ teacherStats.nip }} &#183; </span>
            Bidang Studi:
            <span class="font-semibold text-brand-dark">{{ teacherStats?.specialization || 'Tenaga Pendidik' }}</span>
          </p>
        </div>
        <div class="flex items-center gap-2">
          <router-link
            to="/teacher/courses"
            class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark transition-colors shadow-xs"
          >
            <BookOpen class="w-3.5 h-3.5" />
            <span>Kursus & Mapel Saya</span>
          </router-link>
        </div>
      </div>

      <!-- Error Alert -->
      <div
        v-if="errorMessage"
        class="p-4 rounded-lg bg-red-50 border border-red-200 text-xs text-red-800 flex items-center justify-between"
      >
        <div class="flex items-center gap-2">
          <AlertCircle class="w-4 h-4 text-red-600 shrink-0" />
          <span>{{ errorMessage }}</span>
        </div>
        <button @click="fetchTeacherStats" class="font-semibold underline hover:text-red-900 cursor-pointer">
          Coba Lagi
        </button>
      </div>

      <!-- KPI Stats Grid -->
      <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">

        <!-- Wali Kelas -->
        <div class="bg-brand-surface rounded-lg p-4 border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-xs font-medium text-brand-muted">Kelas Binaan (Wali)</span>
            <div class="w-8 h-8 rounded-md bg-brand-cream flex items-center justify-center text-brand-primary">
              <BookOpen class="w-4 h-4" />
            </div>
          </div>
          <div class="mt-3">
            <div v-if="isLoading" class="h-6 bg-brand-cream/80 animate-pulse rounded w-24 mb-1"></div>
            <div v-else class="text-lg font-bold text-brand-dark">
              {{ availableClasses.length ? `${availableClasses.length} Rombel` : 'Belum Ditugaskan' }}
            </div>
            <div class="text-[11px] text-brand-muted mt-0.5 flex items-center gap-1 truncate">
              <span class="w-1.5 h-1.5 rounded-full shrink-0" :class="availableClasses.length ? 'bg-brand-primary' : 'bg-gray-400'"></span>
              <span class="truncate">
                {{ availableClasses.length ? availableClasses.map(c => `Kelas ${c.name}`).join(', ') : 'Bukan wali kelas aktif' }}
              </span>
            </div>
          </div>
        </div>

        <!-- Total Siswa -->
        <div class="bg-brand-surface rounded-lg p-4 border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-xs font-medium text-brand-muted">Total Siswa Binaan</span>
            <div class="w-8 h-8 rounded-md bg-brand-cream flex items-center justify-center text-brand-primary">
              <GraduationCap class="w-4 h-4" />
            </div>
          </div>
          <div class="mt-3">
            <div v-if="isLoading" class="h-6 bg-brand-cream/80 animate-pulse rounded w-24 mb-1"></div>
            <div v-else class="text-lg font-bold text-brand-dark">
              {{ totalStudentsDisplay }} Siswa
            </div>
            <div class="text-[11px] text-brand-muted mt-0.5 flex items-center gap-1">
              <span class="w-1.5 h-1.5 rounded-full shrink-0" :class="totalStudentsDisplay > 0 ? 'bg-brand-primary' : 'bg-gray-400'"></span>
              <span>{{ totalStudentsDisplay > 0 ? 'Siswa aktif di rombel binaan' : 'Belum ada siswa binaan' }}</span>
            </div>
          </div>
        </div>

        <!-- Periode Aktif -->
        <div class="bg-brand-surface rounded-lg p-4 border border-brand-border shadow-xs">
          <div class="flex items-center justify-between">
            <span class="text-xs font-medium text-brand-muted">Periode Aktif</span>
            <div class="w-8 h-8 rounded-md bg-brand-cream flex items-center justify-center text-brand-primary">
              <BookMarked class="w-4 h-4" />
            </div>
          </div>
          <div class="mt-3">
            <div v-if="!activeAcademicYear && isLoading" class="h-6 bg-brand-cream/80 animate-pulse rounded w-28 mb-1"></div>
            <div v-else class="text-lg font-bold text-brand-dark">
              {{ activeAcademicYear ? `T.A. ${activeAcademicYear}` : 'Belum Diatur' }}
            </div>
            <div class="text-[11px] text-brand-muted mt-0.5 flex items-center gap-1">
              <span class="w-1.5 h-1.5 rounded-full bg-brand-primary shrink-0"></span>
              <span>{{ activeSemester ? `Semester ${activeSemester} (Aktif)` : 'Periode non-aktif' }}</span>
            </div>
          </div>
        </div>

      </div>

      <!-- Kontainer Utama Rombongan Belajar dengan DataTable -->
      <div class="bg-brand-surface rounded-lg border border-brand-border overflow-hidden shadow-xs">
        
        <!-- Header Card Rombel -->
        <div class="px-5 py-4 border-b border-brand-border flex flex-col sm:flex-row sm:items-center justify-between gap-2 bg-brand-cream/20">
          <div>
            <h3 class="text-sm font-bold text-brand-dark">Daftar Rombongan Belajar (Rombel) Binaan</h3>
            <p class="text-xs text-brand-muted mt-0.5">
              Rombongan belajar tempat Anda ditugaskan sebagai wali kelas
              <span v-if="activeAcademicYear">
                pada T.A. {{ activeAcademicYear }}{{ activeSemester ? ` Semester ${activeSemester}` : '' }}
              </span>.
            </p>
          </div>
          <div class="flex items-center gap-2">
            <span class="text-[11px] font-semibold px-2 py-0.5 rounded bg-brand-sand/60 text-brand-dark shrink-0">
              {{ availableClasses.length }} Rombel Aktif
            </span>
          </div>
        </div>

        <!-- Filter & Search Toolbar (Sesuai AcademicView tab Rombongan Belajar) -->
        <div class="p-4 border-b border-brand-border bg-white flex flex-col md:flex-row md:items-center justify-between gap-3 text-xs">
          <div class="flex items-center gap-3 flex-wrap">
            <div class="flex items-center gap-1.5 text-brand-muted">
              <span>Baris:</span>
              <select 
                v-model.number="classesPageSize" 
                class="px-2 py-1 rounded border border-brand-border bg-white text-xs focus:ring-1 focus:ring-brand-primary cursor-pointer"
              >
                <option :value="5">5</option>
                <option :value="10">10</option>
                <option :value="25">25</option>
              </select>
            </div>
          </div>

          <div class="flex items-center gap-2 w-full md:w-auto">
            <!-- Instant Search -->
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

        <!-- Tampilan Mode Tabel -->
        <div v-if="rombelViewMode === 'table'" class="overflow-x-auto w-full">
          <table class="w-full text-left text-xs border-collapse min-w-[700px]">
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
              <tr v-if="isLoading" v-for="i in 3" :key="i" class="animate-pulse">
                <td class="p-3"><div class="h-4 bg-brand-cream rounded w-20"></div></td>
                <td class="p-3"><div class="h-4 bg-brand-cream rounded w-16"></div></td>
                <td class="p-3"><div class="h-4 bg-brand-cream rounded w-32"></div></td>
                <td class="p-3"><div class="h-4 bg-brand-cream rounded w-28"></div></td>
                <td class="p-3"><div class="h-4 bg-brand-cream rounded w-20"></div></td>
                <td class="p-3 text-right"><div class="h-4 bg-brand-cream rounded w-12 ml-auto"></div></td>
              </tr>
              <tr 
                v-else-if="paginatedClasses.length > 0"
                v-for="row in paginatedClasses" 
                :key="row.id" 
                class="hover:bg-brand-cream/30 transition-colors whitespace-nowrap"
              >
                <td class="p-3 font-bold text-brand-dark">Kelas {{ row.name }}</td>
                <td class="p-3 text-brand-muted">Kelas {{ row.grade_level }}</td>
                <td class="p-3 text-brand-dark font-medium">{{ row.department_name || 'Program Reguler' }}</td>
                <td class="p-3 text-brand-dark">{{ row.homeroom_teacher || row.homeroom_teacher_name || 'Belum Ditentukan' }}</td>
                <td 
                  :class="[
                    'p-3 font-semibold',
                    row.student_count >= (row.capacity || 36) ? 'text-amber-800' : 'text-brand-primary'
                  ]"
                >
                  {{ row.student_count }} / {{ row.capacity || 36 }} Siswa {{ row.student_count >= (row.capacity || 36) ? '(Penuh)' : '' }}
                </td>
                <td class="p-3 text-right">
                  <button 
                    type="button" 
                    @click="openRombelStudentsModal(row)" 
                    class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded border border-brand-border bg-white hover:bg-brand-cream text-brand-dark font-medium transition-colors cursor-pointer text-[11px] shadow-2xs" 
                    title="Lihat Daftar Siswa"
                  >
                    <Users class="w-3.5 h-3.5 text-brand-primary" />
                    <span>Daftar Siswa</span>
                  </button>
                </td>
              </tr>
              <tr v-else-if="availableClasses.length === 0">
                <td colspan="6" class="p-8 text-center text-brand-muted">
                  <p class="font-semibold text-brand-dark mb-1">Anda belum ditugaskan sebagai wali kelas</p>
                  <p class="text-xs">Rombongan belajar binaan akan ditampilkan di sini setelah Anda ditugaskan sebagai wali kelas oleh administrator.</p>
                </td>
              </tr>
              <tr v-else>
                <td colspan="6" class="p-8 text-center text-brand-muted">
                  Tidak ada rombongan belajar binaan yang sesuai kriteria pencarian.
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- Tampilan Mode Kartu -->
        <div v-else class="p-4 bg-brand-cream/10">
          <div v-if="isLoading" class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
            <div v-for="i in 3" :key="i" class="bg-brand-surface rounded-lg border border-brand-border p-4 animate-pulse space-y-3">
              <div class="h-4 bg-brand-cream rounded w-24"></div>
              <div class="h-5 bg-brand-cream rounded w-36"></div>
              <div class="h-3 bg-brand-cream rounded w-48"></div>
            </div>
          </div>
          <div v-else-if="paginatedClasses.length > 0" class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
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

                <h4 class="font-bold text-base text-brand-dark mt-2">Kelas {{ c.name }}</h4>
                <p class="text-xs text-brand-muted mt-0.5">{{ c.department_name || 'Program Reguler' }}</p>

                <div class="mt-3 pt-2.5 border-t border-brand-border text-xs space-y-1.5">
                  <p>
                    <span class="text-brand-muted">Wali Kelas:</span> 
                    <span class="font-semibold text-brand-dark ml-1">{{ c.homeroom_teacher || c.homeroom_teacher_name || 'Belum Ditentukan' }}</span>
                  </p>

                  <div class="pt-1">
                    <div class="flex items-center justify-between text-xs">
                      <span class="text-brand-muted">Kapasitas Siswa:</span>
                      <span :class="['font-semibold', c.student_count >= (c.capacity || 36) ? 'text-amber-800' : 'text-brand-primary']">
                        {{ c.student_count }} / {{ c.capacity || 36 }} Siswa
                      </span>
                    </div>
                    <div class="w-full bg-brand-cream border border-brand-border rounded-full h-1.5 overflow-hidden mt-1">
                      <div 
                        class="bg-brand-primary h-1.5 rounded-full transition-all" 
                        :style="{ width: `${Math.min(100, Math.round((c.student_count / (c.capacity || 36)) * 100))}%` }"
                      ></div>
                    </div>
                  </div>
                </div>
              </div>

              <div class="mt-4 pt-2.5 border-t border-brand-border flex items-center justify-between gap-1 text-xs">
                <button 
                  type="button" 
                  @click="openRombelStudentsModal(c)" 
                  class="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded border border-brand-border bg-white font-medium text-brand-dark hover:bg-brand-cream transition-colors cursor-pointer text-[11px] shadow-2xs w-full justify-center"
                >
                  <Users class="w-3.5 h-3.5 text-brand-primary" />
                  <span>Lihat Daftar Siswa</span>
                </button>
              </div>
            </div>
          </div>

          <div v-else-if="availableClasses.length === 0" class="p-8 text-center bg-brand-surface rounded-lg border border-brand-border text-xs text-brand-muted">
            <p class="font-semibold text-brand-dark mb-1">Anda belum ditugaskan sebagai wali kelas</p>
            <p>Rombongan belajar binaan akan ditampilkan di sini setelah Anda ditugaskan sebagai wali kelas oleh administrator.</p>
          </div>
          <div v-else class="p-8 text-center bg-brand-surface rounded-lg border border-brand-border text-xs text-brand-muted">
            Tidak ada rombongan belajar binaan yang sesuai kriteria pencarian.
          </div>
        </div>

        <!-- Table Footer Pagination -->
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
              class="px-2.5 py-1 rounded border border-brand-border bg-white text-xs disabled:opacity-50 cursor-pointer hover:bg-brand-cream transition-colors"
            >
              Sebelumnya
            </button>
            <button 
              v-for="p in totalClassesPages" 
              :key="p" 
              type="button" 
              @click="classesPage = p" 
              :class="[
                'px-2.5 py-1 rounded text-xs font-semibold cursor-pointer transition-colors',
                classesPage === p ? 'bg-brand-primary text-white font-bold' : 'border border-brand-border bg-white text-brand-dark hover:bg-brand-cream'
              ]"
            >
              {{ p }}
            </button>
            <button 
              type="button" 
              @click="classesPage++" 
              :disabled="classesPage >= totalClassesPages"
              class="px-2.5 py-1 rounded border border-brand-border bg-white text-xs disabled:opacity-50 cursor-pointer hover:bg-brand-cream transition-colors"
            >
              Selanjutnya
            </button>
          </div>
        </div>

      </div>

    <!-- Modal Rincian Siswa Rombel (Menggunakan BaseModal yang sama dengan Admin) -->
    <BaseModal
      :isOpen="isRombelStudentsModalOpen && !!selectedRombel"
      :title="selectedRombel ? `Daftar Siswa Rombel: Kelas ${selectedRombel.name}` : 'Daftar Siswa Rombel'"
      :subtitle="selectedRombel ? `${selectedRombel.department_name || 'Program Reguler'} | Wali Kelas: ${selectedRombel.homeroom_teacher || selectedRombel.homeroom_teacher_name || '-'}` : ''"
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

          <div v-else-if="displayedRombelStudents.length > 0" class="overflow-x-auto max-h-[60vh]">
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

          <div v-else class="py-10 text-center text-brand-muted text-xs">
            Belum ada siswa aktif terdaftar dalam rombongan belajar ini.
          </div>
        </div>

        <div class="flex items-center justify-between pt-3 border-t border-brand-border">
          <span class="text-xs font-semibold text-brand-muted">
            Total Siswa Aktif: {{ displayedRombelStudents.length }} Siswa
          </span>
          <button 
            type="button" 
            @click="isRombelStudentsModalOpen = false" 
            class="px-3.5 py-1.5 rounded-md border border-brand-border bg-white text-xs font-semibold text-brand-dark hover:bg-brand-cream transition-colors cursor-pointer"
          >
            Tutup
          </button>
        </div>
      </div>
    </BaseModal>

    </div>
  </TeacherLayout>
</template>

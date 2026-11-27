<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useToastStore } from '@/stores/toast'
import { dashboardApi } from '@/api/dashboard'
import { examCenterApi } from '@/api/examCenter'
import StudentLayout from '@/layouts/StudentLayout.vue'
import {
  Calendar,
  Laptop,
  BookOpen,
  ClipboardList,
  Award,
  UserCheck,
  Sparkles,
  ChevronUp
} from 'lucide-vue-next'

// Import 6 Child Panels
import StudentExamsPanel from './components/StudentExamsPanel.vue'
import StudentCoursesPanel from './components/StudentCoursesPanel.vue'
import StudentAssignmentsPanel from './components/StudentAssignmentsPanel.vue'
import StudentSchedulePanel from './components/StudentSchedulePanel.vue'
import StudentGradesPanel from './components/StudentGradesPanel.vue'
import StudentAttendancePanel from './components/StudentAttendancePanel.vue'

const router = useRouter()
const authStore = useAuthStore()
const toastStore = useToastStore()

const isLoading = ref(true)
const studentStats = ref(null)

// State Panel Aktif: null = hanya menampilkan tombol (default)
const activeSection = ref(null) // 'cbt' | 'courses' | 'assignments' | 'schedule' | 'grades' | 'attendance' | null

// State Hitungan Badge Sesi Ujian Aktif
const todayActiveExamsCount = ref(0)

const getLocalTodayString = () => {
  const now = new Date()
  const year = now.getFullYear()
  const month = String(now.getMonth() + 1).padStart(2, '0')
  const day = String(now.getDate()).padStart(2, '0')
  return `${year}-${month}-${day}`
}

const formatExamDate = (dateStr) => {
  if (!dateStr) return '-'
  try {
    const datePart = dateStr.includes('T') ? dateStr.split('T')[0] : dateStr
    const parts = datePart.split('-')
    if (parts.length === 3) {
      const year = parseInt(parts[0], 10)
      const monthIndex = parseInt(parts[1], 10) - 1
      const day = parseInt(parts[2], 10)
      const dateObj = new Date(year, monthIndex, day)
      return dateObj.toLocaleDateString('id-ID', {
        weekday: 'long',
        day: 'numeric',
        month: 'long',
        year: 'numeric'
      })
    }
    return new Date(dateStr).toLocaleDateString('id-ID', {
      weekday: 'long',
      day: 'numeric',
      month: 'long',
      year: 'numeric'
    })
  } catch {
    return dateStr
  }
}

const fetchStudentStats = async () => {
  isLoading.value = true
  try {
    const res = await dashboardApi.getStudentStats()
    studentStats.value = res.data?.data || null
  } catch (err) {
    console.error('Gagal mengambil statistik siswa:', err)
  } finally {
    isLoading.value = false
  }
}

const fetchExamsBadge = async () => {
  try {
    const res = await examCenterApi.getStudentActiveExams()
    const exams = res.data?.data || []
    const localToday = getLocalTodayString()
    todayActiveExamsCount.value = exams.filter(e => {
      const examDate = e.exam_date?.includes('T') ? e.exam_date.split('T')[0] : e.exam_date
      return examDate === localToday && (e.is_eligible_now || e.attempt_status === 'in_progress')
    }).length
  } catch (err) {
    todayActiveExamsCount.value = 0
  }
}

// Navigasi Shortcut Layanan Siswa
const shortcutLinks = computed(() => [
  {
    id: 'cbt',
    label: 'Ujian',
    icon: Laptop,
    badgeCount: todayActiveExamsCount.value
  },
  {
    id: 'courses',
    label: 'Materi',
    icon: BookOpen,
    badgeCount: 0
  },
  {
    id: 'assignments',
    label: 'Tugas',
    icon: ClipboardList,
    badgeCount: 0
  },
  {
    id: 'schedule',
    label: 'Jadwal',
    icon: Calendar,
    badgeCount: 0
  },
  {
    id: 'grades',
    label: 'Nilai',
    icon: Award,
    badgeCount: 0
  },
  {
    id: 'attendance',
    label: 'Presensi',
    icon: UserCheck,
    badgeCount: 0
  }
])

// Pemetaan Komponen Panel Dinamis
const panelComponents = {
  cbt: StudentExamsPanel,
  courses: StudentCoursesPanel,
  assignments: StudentAssignmentsPanel,
  schedule: StudentSchedulePanel,
  grades: StudentGradesPanel,
  attendance: StudentAttendancePanel
}

const currentPanelComponent = computed(() => {
  return panelComponents[activeSection.value] || null
})

// Toggle Panel: Klik tombol untuk memunculkan atau menyembunyikan panel di tempat
const handleShortcutClick = (sectionId) => {
  if (activeSection.value === sectionId) {
    activeSection.value = null // Toggle tutup jika diklik ulang
  } else {
    activeSection.value = sectionId
  }
}

onMounted(() => {
  fetchStudentStats()
  fetchExamsBadge()
})
</script>

<template>
  <StudentLayout :studentStats="studentStats">
    <div class="max-w-4xl mx-auto space-y-4">

      <!-- 1. HEADER IDENTITAS SISWA -->
      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 pb-3 border-b border-brand-border">
        <div class="flex items-center gap-3.5">
          <!-- Avatar Inisial Siswa -->
          <div class="w-10 h-10 sm:w-11 sm:h-11 rounded-full bg-brand-primary text-white flex items-center justify-center font-bold text-sm shadow-2xs shrink-0">
            {{ authStore.user?.full_name?.substring(0, 2).toUpperCase() || 'SI' }}
          </div>
          <div>
            <div class="flex items-center gap-2">
              <h2 class="text-base sm:text-lg font-bold text-brand-dark leading-tight">
                {{ authStore.user?.full_name || 'Siswa' }}
              </h2>
            </div>
            <!-- Metadata Siswa -->
            <p class="text-xs text-brand-muted mt-0.5 flex flex-wrap items-center gap-x-2.5 gap-y-1">
              <span v-if="studentStats?.nisn">
                NISN: <strong class="text-brand-dark font-medium">{{ studentStats.nisn }}</strong>
              </span>
              <span v-if="studentStats?.nisn" class="text-brand-border">&bull;</span>
              <span>
                Rombel: <strong class="text-brand-dark font-medium">{{ studentStats?.class_name || '-' }}</strong>
              </span>
              <span class="text-brand-border">&bull;</span>
              <span>
                Wali Kelas: <strong class="text-brand-dark font-medium">{{ studentStats?.homeroom_teacher || '-' }}</strong>
              </span>
            </p>
          </div>
        </div>

        <!-- Tanggal & Kalender Akademik -->
        <div class="text-left sm:text-right text-xs shrink-0">
          <div class="text-[11px] text-brand-muted font-medium">T.A. 2026/2027 &bull; Semester Ganjil</div>
          <div class="font-bold text-brand-dark mt-0.5">
            {{ formatExamDate(getLocalTodayString()) }}
          </div>
        </div>
      </div>

      <!-- 2. AREA SHORTCUT INTERAKTIF (TRANSISI SMOOTH & ALAMI) -->
      <div 
        class="shortcut-dock"
        :class="activeSection ? 'py-1 sm:py-2 border-b border-brand-border/60 pb-3' : 'py-6 sm:py-10 border-b border-transparent'"
      >
        <div 
          class="flex flex-wrap items-center justify-center shortcut-row"
          :class="activeSection ? 'gap-2 sm:gap-3' : 'gap-4 sm:gap-7'"
        >
          <button
            v-for="item in shortcutLinks"
            :key="item.id"
            type="button"
            @click="handleShortcutClick(item.id)"
            class="shortcut-btn flex flex-col items-center justify-start group cursor-pointer focus:outline-none select-none shrink-0"
            :class="[
              activeSection ? 'w-10 sm:w-11' : 'w-16 sm:w-20 hover:-translate-y-1'
            ]"
            :title="item.label + (activeSection === item.id ? ' (Aktif - Klik untuk menutup)' : '')"
          >
            <!-- Wadah Lingkaran Ikon (Ukuran & Border Beranimasi Halus di Elemen yang Sama) -->
            <div 
              class="shortcut-circle relative rounded-full flex items-center justify-center shrink-0 shadow-2xs border"
              :class="[
                activeSection
                  ? 'w-10 h-10 sm:w-11 sm:h-11'
                  : 'w-14 h-14 sm:w-16 sm:h-16 group-hover:shadow-sm group-hover:-translate-y-0.5',
                activeSection === item.id
                  ? 'bg-brand-primary text-white border-brand-primary ring-2 ring-brand-primary/25 shadow-xs scale-105'
                  : activeSection
                  ? 'bg-brand-surface border-brand-border text-brand-muted hover:border-brand-primary/40 hover:text-brand-dark hover:bg-brand-cream/80'
                  : 'bg-brand-surface border-brand-border text-brand-dark group-hover:border-brand-primary group-hover:bg-brand-cream/80',
                !activeSection && item.badgeCount > 0 ? 'ring-2 ring-emerald-500/40 border-emerald-500' : ''
              ]"
            >
              <component 
                :is="item.icon" 
                class="shortcut-icon"
                :class="[
                  activeSection ? 'w-4.5 h-4.5 sm:w-5 sm:h-5' : 'w-6 h-6 sm:w-7 sm:h-7',
                  activeSection === item.id
                    ? 'text-white'
                    : activeSection
                    ? 'text-brand-muted group-hover:text-brand-dark'
                    : 'text-brand-dark group-hover:text-brand-primary'
                ]" 
              />

              <!-- Badge Notifikasi jika ada sesi aktif -->
              <span 
                v-if="item.badgeCount > 0"
                class="absolute -top-1 -right-1 font-bold flex items-center justify-center border-2 border-white shadow-xs rounded-full bg-emerald-600 text-white transition-all duration-300"
                :class="[
                  activeSection
                    ? 'w-4 h-4 text-[8px]'
                    : 'w-5 h-5 text-[10px]'
                ]"
              >
                {{ item.badgeCount }}
              </span>
            </div>
            
            <!-- Label Shortcut (Animasi Terpisah Bertahap Agar Tidak Menghentak Saat Melebar) -->
            <div 
              class="overflow-hidden text-center leading-tight flex items-center justify-center w-full"
              :class="activeSection ? 'shortcut-label-hidden' : 'shortcut-label-visible'"
            >
              <span class="text-xs font-medium text-brand-dark group-hover:text-brand-primary transition-colors line-clamp-2">
                {{ item.label }}
              </span>
            </div>
          </button>
        </div>

        <!-- Panduan Awal (Animasi Fade yang Halus) -->
        <div 
          class="overflow-hidden text-center"
          :class="activeSection ? 'shortcut-guide-hidden' : 'shortcut-guide-visible'"
        >
          <p class="text-xs text-brand-muted flex items-center justify-center gap-1.5 font-medium">
            <span>Pilih salah satu menu di atas untuk membuka layanan akademik siswa</span>
          </p>
        </div>
      </div>

      <!-- 3. KONTEN PANEL DINAMIS (MUNCUL DI TEMPAT DENGAN ANIMASI HALUS) -->
      <div class="pt-1">
        <Transition name="panel-smooth" mode="out-in">
          <div v-if="activeSection && currentPanelComponent" :key="activeSection">
            <component 
              :is="currentPanelComponent" 
              @close="activeSection = null" 
            />
          </div>
        </Transition>
      </div>

    </div>
  </StudentLayout>
</template>

<style scoped>
/* Transisi Container Shortcut Dock */
.shortcut-dock {
  transition: padding 0.35s cubic-bezier(0.16, 1, 0.3, 1),
              border-color 0.3s ease;
}

/* Transisi Row Flex Gap */
.shortcut-row {
  transition: gap 0.35s cubic-bezier(0.16, 1, 0.3, 1);
}

/* Transisi Tombol Shortcut */
.shortcut-btn {
  transition: width 0.35s cubic-bezier(0.16, 1, 0.3, 1),
              transform 0.2s cubic-bezier(0.16, 1, 0.3, 1);
  will-change: width, transform;
}

/* Wadah Lingkaran Ikon */
.shortcut-circle {
  transition: width 0.35s cubic-bezier(0.16, 1, 0.3, 1),
              height 0.35s cubic-bezier(0.16, 1, 0.3, 1),
              background-color 0.2s ease,
              border-color 0.2s ease,
              box-shadow 0.2s ease,
              transform 0.25s cubic-bezier(0.16, 1, 0.3, 1);
  will-change: width, height, transform;
}

/* Ikon SVG di Dalam Lingkaran */
.shortcut-icon {
  transition: width 0.35s cubic-bezier(0.16, 1, 0.3, 1),
              height 0.35s cubic-bezier(0.16, 1, 0.3, 1),
              color 0.2s ease;
}

/*
  Animasi Label Teks dengan Efek Bertingkat (Staggered):
  - Saat Membesar (kembali ke normal): teks menunda munculnya (delay 0.12s) sampai tombol cukup lebar.
    Hal ini mencegah teks mematah (re-wrapping) secara kasar di tengah transisi lebar.
  - Saat Mengecil (ke mode ringkas): teks memudar langsung seketika (0.12s tanpa jeda).
*/
.shortcut-label-visible {
  opacity: 1;
  max-height: 2.75rem;
  margin-top: 0.5rem;
  transform: translateY(0);
  transition: opacity 0.22s cubic-bezier(0.16, 1, 0.3, 1) 0.12s,
              max-height 0.32s cubic-bezier(0.16, 1, 0.3, 1),
              margin-top 0.32s cubic-bezier(0.16, 1, 0.3, 1),
              transform 0.22s cubic-bezier(0.16, 1, 0.3, 1) 0.12s;
  will-change: opacity, transform;
}

.shortcut-label-hidden {
  opacity: 0;
  max-height: 0;
  margin-top: 0;
  transform: translateY(-4px);
  pointer-events: none;
  transition: opacity 0.12s ease-out,
              max-height 0.28s cubic-bezier(0.16, 1, 0.3, 1),
              margin-top 0.28s cubic-bezier(0.16, 1, 0.3, 1),
              transform 0.12s ease-out;
}

/* Panduan Awal Siswa */
.shortcut-guide-visible {
  opacity: 1;
  max-height: 3rem;
  margin-top: 1.75rem;
  transition: opacity 0.25s cubic-bezier(0.16, 1, 0.3, 1) 0.12s,
              max-height 0.32s cubic-bezier(0.16, 1, 0.3, 1),
              margin-top 0.32s cubic-bezier(0.16, 1, 0.3, 1);
}

.shortcut-guide-hidden {
  opacity: 0;
  max-height: 0;
  margin-top: 0;
  pointer-events: none;
  transition: opacity 0.12s ease-out,
              max-height 0.28s cubic-bezier(0.16, 1, 0.3, 1),
              margin-top 0.28s cubic-bezier(0.16, 1, 0.3, 1);
}

/* Transisi Panel Konten */
.panel-smooth-enter-active {
  transition: opacity 0.25s cubic-bezier(0.16, 1, 0.3, 1),
              transform 0.28s cubic-bezier(0.16, 1, 0.3, 1);
  will-change: opacity, transform;
}

.panel-smooth-leave-active {
  transition: opacity 0.08s ease-out,
              transform 0.08s ease-out;
  will-change: opacity, transform;
}

.panel-smooth-enter-from {
  opacity: 0;
  transform: translateY(10px) scale(0.995);
}

.panel-smooth-leave-to {
  opacity: 0;
  transform: translateY(-4px) scale(0.995);
}
</style>

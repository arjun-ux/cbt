<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useConfirmStore } from '@/stores/confirm'
import { academicApi } from '@/api/academic'
import {
  GraduationCap,
  X,
  LayoutDashboard,
  Users,
  BookMarked,
  BookOpen,
  LogOut,
  User,
  Settings,
  ChevronDown,
  FileQuestion,
  CalendarCheck,
  ClipboardCheck,
  Compass,
  Printer,
  Activity,
  Award,
  Layers,
  Building2,
  Clock,
  CalendarDays,
  UserCheck,
  ShieldCheck
} from 'lucide-vue-next'

const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()
const confirmStore = useConfirmStore()

const isMobileSidebarOpen = ref(false)
const isProfileDropdownOpen = ref(false)

const activeAcademicYear = ref('2026/2027')
const activeSemester = ref('Ganjil')

const dashboardData = computed(() => ({
  active_academic_year: { name: activeAcademicYear.value },
  active_semester: { name: activeSemester.value }
}))

const fetchActivePeriod = async () => {
  try {
    const res = await academicApi.getAcademicYears()
    const years = res.data?.data || []
    const currentYear = years.find(y => y.is_active)
    if (currentYear) {
      activeAcademicYear.value = currentYear.name
      const currentSem = currentYear.semesters?.find(s => s.is_active)
      if (currentSem) {
        activeSemester.value = currentSem.name
      }
    }
  } catch (err) {
    console.error('Gagal memuat periode akademik aktif di header:', err)
  }
}

onMounted(() => {
  fetchActivePeriod()
})

const navItems = [
  { name: 'Dashboard', to: '/admin', icon: LayoutDashboard },
  { name: 'Pengguna', to: '/admin/users', icon: Users },
  { name: 'Rombongan Belajar', to: '/admin/classes', icon: Layers },
  { name: 'Mata Pelajaran', to: '/admin/subjects', icon: BookOpen },
  { name: 'Ruang Ujian', to: '/admin/rooms', icon: Building2 },
  { name: 'Sesi Ujian', to: '/admin/sessions', icon: Clock },
]

const assessmentNavItems = [
  { name: 'Pusat Ujian', to: '/admin/exam-center', icon: CalendarCheck },
  { name: 'Bank Soal', to: '/admin/question-banks', icon: FileQuestion },
  { name: 'Jadwal Ujian', to: '/admin/exam-schedules', icon: CalendarDays },
  { name: 'Plotting Siswa', to: '/admin/student-allocations', icon: UserCheck },
  { name: 'Plotting Pengawas', to: '/admin/proctor-assignments', icon: ShieldCheck },
  { name: 'Monitoring Ujian', to: '/admin/exam-monitoring', icon: Activity },
  { name: 'Cetak Administrasi', to: '/admin/exam-print', icon: Printer },
]

const penilaiNavItems = [
  { name: 'Penilaian Ujian', to: '/admin/exam-grading', icon: ClipboardCheck },
]

// const guideNavItems = [
//   { name: 'Panduan Alur Sistem', to: '/guide', icon: Compass },
// ]

const settingsNavItems = [
  { name: 'Pengaturan Sistem', to: '/admin/settings', icon: Settings },
]

const isItemActive = (path) => {
  if (path === '/admin') return route.path === '/admin'
  return route.path === path || route.path.startsWith(path + '/')
}

const handleLogout = async () => {
  isProfileDropdownOpen.value = false
  const confirmed = await confirmStore.ask({
    title: 'Konfirmasi Keluar Sesi',
    message: 'Sesi kerja Anda saat ini akan diakhiri. Pastikan seluruh perubahan data telah disimpan sebelum keluar.',
    confirmText: 'Keluar Sesi',
    confirmVariant: 'danger'
  })
  if (confirmed) {
    authStore.logout()
    router.push('/login')
  }
}
</script>

<template>
  <div class="bg-brand-cream text-brand-dark h-screen max-h-screen font-sans antialiased flex flex-col lg:flex-row overflow-hidden">
    
    <!-- Mobile Top Bar Navbar -->
    <header class="lg:hidden h-14 shrink-0 bg-brand-surface border-b border-brand-border px-4 flex items-center justify-between z-30">
      <button 
        @click="isMobileSidebarOpen = true" 
        aria-label="Buka menu navigasi"
        class="w-9 h-9 rounded-md bg-brand-primary flex items-center justify-center text-white hover:bg-brand-primaryDark transition-colors focus:outline-none cursor-pointer"
      >
        <GraduationCap class="w-5 h-5" />
      </button>

      <span class="text-[11px] px-2.5 py-0.5 rounded bg-brand-cream border border-brand-border font-semibold text-brand-dark">
        T.A. {{ dashboardData.active_academic_year?.name || '-' }} {{ dashboardData.active_semester?.name || '-' }}
      </span>

      <!-- Profile Button Mobile -->
      <div class="relative">
        <button 
          @click="isProfileDropdownOpen = !isProfileDropdownOpen"
          class="w-8 h-8 rounded-full bg-brand-primary text-white font-bold text-xs flex items-center justify-center border border-brand-border cursor-pointer select-none"
        >
          {{ authStore.user?.full_name?.substring(0, 2).toUpperCase() || 'AD' }}
        </button>

        <div 
          v-if="isProfileDropdownOpen" 
          class="absolute right-0 mt-2 w-56 bg-brand-surface rounded-lg border border-brand-border shadow-lg py-1.5 z-50"
        >
          <div class="px-3.5 py-2.5 border-b border-brand-border">
            <p class="text-xs font-bold text-brand-dark">{{ authStore.user?.full_name }}</p>
            <p class="text-[11px] text-brand-muted truncate">{{ authStore.user?.email }}</p>
            <span class="mt-1 inline-block text-[10px] px-1.5 py-0.5 rounded bg-brand-sand text-brand-dark font-medium capitalize">
              {{ (authStore.role || 'Admin').replace('_', ' ') }}
            </span>
          </div>
          <div class="border-t border-brand-border pt-1">
            <button 
              type="button"
              @click="handleLogout"
              class="w-full flex items-center gap-2.5 px-3.5 py-2 text-xs text-red-700 hover:bg-red-50 transition-colors text-left font-medium cursor-pointer"
            >
              <LogOut class="w-4 h-4 text-red-600" />
              <span>Keluar Akun</span>
            </button>
          </div>
        </div>
      </div>
    </header>

    <!-- Mobile Backdrop Overlay -->
    <div 
      v-if="isMobileSidebarOpen" 
      @click="isMobileSidebarOpen = false"
      class="fixed inset-0 bg-brand-dark/50 z-40 lg:hidden"
    ></div>

    <!-- Sidebar Navigation Drawer -->
    <aside 
      :class="[
        'fixed inset-y-0 left-0 z-50 w-64 max-w-[85vw] flex flex-col bg-brand-surface border-r border-brand-border lg:static lg:h-full lg:shrink-0 transition-transform duration-200 ease-in-out',
        isMobileSidebarOpen ? 'translate-x-0' : '-translate-x-full lg:translate-x-0'
      ]"
    >
      <!-- Brand Info & Close Button -->
      <div class="h-14 shrink-0 px-4 sm:px-5 border-b border-brand-border flex items-center justify-between">
        <router-link to="/dashboard" class="flex items-center gap-2.5">
          <div class="w-8 h-8 rounded-md bg-brand-primary flex items-center justify-center text-white">
            <GraduationCap class="w-4 h-4" />
          </div>
          <div>
            <h1 class="text-sm font-bold tracking-tight text-brand-dark leading-tight">CBTSchool</h1>
          </div>
        </router-link>
        <button 
          @click="isMobileSidebarOpen = false" 
          aria-label="Tutup menu navigasi"
          class="lg:hidden p-1.5 rounded-md text-brand-muted hover:text-brand-dark hover:bg-brand-cream cursor-pointer"
        >
          <X class="w-5 h-5" />
        </button>
      </div>

      <!-- Navigation Menus -->
      <div class="flex-1 overflow-y-auto px-3 py-4 space-y-4">
        <div>
          <span class="px-2.5 text-[10px] font-bold uppercase tracking-wider text-brand-muted">Master Data</span>
          <nav class="mt-1.5 space-y-1">
            <router-link 
              v-for="item in navItems" 
              :key="item.name" 
              :to="item.to"
              :class="[
                'flex items-center gap-2.5 px-3 py-2 rounded-md text-xs transition-colors',
                isItemActive(item.to) 
                  ? 'bg-brand-primary text-white font-semibold shadow-xs' 
                  : 'text-brand-dark hover:bg-brand-cream font-medium'
              ]"
            >
              <component :is="item.icon" class="w-4 h-4" />
              <span>{{ item.name }}</span>
              <span 
                v-if="item.badge" 
                class="ml-auto text-[10px] px-1.5 py-0.5 rounded bg-brand-sand text-brand-dark font-bold"
              >
                {{ item.badge }}
              </span>
            </router-link>
          </nav>
        </div>

        <div>
          <span class="px-2.5 text-[10px] font-bold uppercase tracking-wider text-brand-muted">Asessment</span>
          <nav class="mt-1.5 space-y-1">
            <router-link 
              v-for="item in assessmentNavItems" 
              :key="item.name" 
              :to="item.to"
              :class="[
                'flex items-center gap-2.5 px-3 py-2 rounded-md text-xs transition-colors',
                isItemActive(item.to) 
                  ? 'bg-brand-primary text-white font-semibold shadow-xs' 
                  : 'text-brand-dark hover:bg-brand-cream font-medium'
              ]"
            >
              <component :is="item.icon" class="w-4 h-4" />
              <span>{{ item.name }}</span>
              <span 
                v-if="item.badge" 
                class="ml-auto text-[10px] px-1.5 py-0.5 rounded bg-brand-sand text-brand-dark font-bold"
              >
                {{ item.badge }}
              </span>
            </router-link>
          </nav>
        </div>

        <div>
          <span class="px-2.5 text-[10px] font-bold uppercase tracking-wider text-brand-muted">Penilaian</span>
          <nav class="mt-1.5 space-y-1">
            <router-link 
              v-for="item in penilaiNavItems" 
              :key="item.name" 
              :to="item.to"
              :class="[
                'flex items-center gap-2.5 px-3 py-2 rounded-md text-xs transition-colors',
                isItemActive(item.to) 
                  ? 'bg-brand-primary text-white font-semibold shadow-xs' 
                  : 'text-brand-dark hover:bg-brand-cream font-medium'
              ]"
            >
              <component :is="item.icon" class="w-4 h-4" />
              <span>{{ item.name }}</span>
              <span 
                v-if="item.badge" 
                class="ml-auto text-[10px] px-1.5 py-0.5 rounded bg-brand-sand text-brand-dark font-bold"
              >
                {{ item.badge }}
              </span>
            </router-link>
          </nav>
        </div>

        <!-- <div>
          <span class="px-2.5 text-[10px] font-bold uppercase tracking-wider text-brand-muted">Bantuan & Alur</span>
          <nav class="mt-1.5 space-y-1">
            <router-link 
              v-for="item in guideNavItems" 
              :key="item.name" 
              :to="item.to"
              :class="[
                'flex items-center gap-2.5 px-3 py-2 rounded-md text-xs transition-colors',
                isItemActive(item.to) 
                  ? 'bg-brand-primary text-white font-semibold shadow-xs' 
                  : 'text-brand-dark hover:bg-brand-cream font-medium'
              ]"
            >
              <component :is="item.icon" class="w-4 h-4" />
              <span>{{ item.name }}</span>
              <span 
                v-if="item.badge" 
                class="ml-auto text-[10px] px-1.5 py-0.5 rounded bg-brand-sand text-brand-dark font-bold"
              >
                {{ item.badge }}
              </span>
            </router-link>
          </nav>
        </div> -->

        <div>
          <span class="px-2.5 text-[10px] font-bold uppercase tracking-wider text-brand-muted">Pengaturan</span>
          <nav class="mt-1.5 space-y-1">
            <router-link 
              v-for="item in settingsNavItems" 
              :key="item.name" 
              :to="item.to"
              :class="[
                'flex items-center gap-2.5 px-3 py-2 rounded-md text-xs transition-colors',
                isItemActive(item.to) 
                  ? 'bg-brand-primary text-white font-semibold shadow-xs' 
                  : 'text-brand-dark hover:bg-brand-cream font-medium'
              ]"
            >
              <component :is="item.icon" class="w-4 h-4" />
              <span>{{ item.name }}</span>
            </router-link>
          </nav>
        </div>
      </div>
    </aside>

    <!-- Main Content Area -->
    <div class="flex-1 flex flex-col min-w-0 min-h-0 h-full overflow-hidden">
      
      <!-- Desktop Top Bar -->
      <header class="hidden lg:flex h-14 shrink-0 bg-brand-surface border-b border-brand-border px-6 z-30 items-center justify-between gap-4">
        <div class="text-xs font-medium text-brand-muted">
          Portal Kerja Administrator
        </div>

        <div class="flex items-center gap-3">
          <span class="text-xs px-2.5 py-1 rounded bg-brand-cream border border-brand-border font-semibold text-brand-dark">
            T.A. {{ dashboardData.active_academic_year?.name || '-' }} {{ dashboardData.active_semester?.name || '-' }}
          </span>

          <!-- Profile Dropdown Button -->
          <div class="relative">
            <button 
              type="button" 
              @click="isProfileDropdownOpen = !isProfileDropdownOpen"
              class="flex items-center gap-2 p-1 rounded-full hover:bg-brand-cream transition-colors cursor-pointer"
            >
              <div class="w-8 h-8 rounded-full bg-brand-primary text-white font-bold text-xs flex items-center justify-center border border-brand-border shadow-xs">
                {{ authStore.user?.full_name?.substring(0, 2).toUpperCase() || 'AD' }}
              </div>
              <span class="text-xs font-semibold text-brand-dark hidden xl:inline">{{ authStore.user?.full_name }}</span>
              <ChevronDown class="w-3.5 h-3.5 text-brand-muted hidden xl:inline" />
            </button>

            <!-- Dropdown Menu -->
            <div 
              v-if="isProfileDropdownOpen" 
              class="absolute right-0 mt-2 w-56 bg-brand-surface rounded-lg border border-brand-border shadow-lg py-1.5 z-50"
            >
              <div class="px-3.5 py-2.5 border-b border-brand-border">
                <p class="text-xs font-bold text-brand-dark">{{ authStore.user?.full_name }}</p>
                <p class="text-[11px] text-brand-muted truncate">{{ authStore.user?.email }}</p>
                <span class="mt-1 inline-block text-[10px] px-1.5 py-0.5 rounded bg-brand-sand text-brand-dark font-medium capitalize">
                  {{ (authStore.role || 'Admin').replace('_', ' ') }}
                </span>
              </div>

              <div class="py-1">
                <div class="px-3.5 py-2 text-xs text-brand-dark">
                  <div class="text-[10px] text-brand-muted uppercase font-bold">Identitas Akun</div>
                  <div class="font-medium text-brand-dark mt-0.5">{{ authStore.user?.identifier || 'N/A' }}</div>
                </div>
              </div>

              <div class="border-t border-brand-border pt-1">
                <button 
                  type="button" 
                  @click="handleLogout"
                  class="w-full flex items-center gap-2.5 px-3.5 py-2 text-xs text-red-700 hover:bg-red-50 transition-colors text-left font-medium cursor-pointer"
                >
                  <LogOut class="w-4 h-4 text-red-600" />
                  <span>Keluar Akun</span>
                </button>
              </div>
            </div>
          </div>
        </div>
      </header>

      <!-- Slot for Child Views -->
      <main class="flex-1 min-h-0 overflow-y-auto p-4 sm:p-6 md:p-8 space-y-6">
        <slot />
      </main>

    </div>

  </div>
</template>

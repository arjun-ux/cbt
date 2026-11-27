<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useToastStore } from '@/stores/toast'
import { useConfirmStore } from '@/stores/confirm'
import { academicApi } from '@/api/academic'
import { examCenterApi } from '@/api/examCenter'
import {
  GraduationCap,
  X,
  LayoutDashboard,
  BookOpen,
  LogOut,
  User,
  Settings,
  ChevronDown,
  FileQuestion,
  Compass,
  ShieldCheck,
  Award
} from 'lucide-vue-next'

const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()
const toastStore = useToastStore()
const confirmStore = useConfirmStore()

const isMobileSidebarOpen = ref(false)
const isProfileDropdownOpen = ref(false)
const profileDropdownRef = ref(null)
const mobileProfileDropdownRef = ref(null)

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
    console.error('Gagal memuat periode akademik aktif di layout guru:', err)
  }
}

const handleNavItemClick = (item) => {
  isMobileSidebarOpen.value = false
  if (item.disabled) {
    toastStore.info('Modul Dalam Pengembangan', `${item.name} sedang dipersiapkan untuk pembaruan sesi berikutnya.`)
    return
  }
  router.push(item.to)
}

const handlePlaceholderAction = (actionName) => {
  isProfileDropdownOpen.value = false
  toastStore.info('Fitur Dalam Pengembangan', `Fitur ${actionName} sedang disiapkan.`)
}

const handleLogout = async () => {
  isProfileDropdownOpen.value = false
  isMobileSidebarOpen.value = false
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

const handleClickOutside = (e) => {
  const isInsideDesktop = profileDropdownRef.value && profileDropdownRef.value.contains(e.target)
  const isInsideMobile = mobileProfileDropdownRef.value && mobileProfileDropdownRef.value.contains(e.target)
  if (!isInsideDesktop && !isInsideMobile) {
    isProfileDropdownOpen.value = false
  }
}

const hasProctorAssignments = ref(false)

const checkProctorAssignments = async () => {
  try {
    const res = await examCenterApi.getMyProctorAssignments({ date: 'today' })
    const list = res.data?.data || []
    hasProctorAssignments.value = list.length > 0
  } catch (err) {
    hasProctorAssignments.value = false
  }
}

onMounted(() => {
  fetchActivePeriod()
  checkProctorAssignments()
  document.addEventListener('click', handleClickOutside)
})

onUnmounted(() => {
  document.removeEventListener('click', handleClickOutside)
})

const navItems = [
  { name: 'Dashboard', to: '/teacher', icon: LayoutDashboard },
  { name: 'Kursus dan Mapel', to: '/teacher/courses', icon: BookOpen },
]

const assessmentNavItems = computed(() => {
  const items = [
    { name: 'Bank Soal', to: '/teacher/question-banks', icon: FileQuestion },
    { name: 'Buku Nilai Siswa', to: '/teacher/gradebook', icon: Award }
  ]
  if (hasProctorAssignments.value) {
    items.push({ name: 'Pengawasan Ujian', to: '/teacher/proctoring', icon: ShieldCheck })
  }
  return items
})

const guideNavItems = [
  { name: 'Panduan Alur Sistem', to: '/guide', icon: Compass },
]

const isItemActive = (path) => {
  if (path === '/teacher') return route.path === '/teacher'
  return route.path === path || route.path.startsWith(path + '/')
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
      <div class="relative" ref="mobileProfileDropdownRef">
        <button 
          @click.stop="isProfileDropdownOpen = !isProfileDropdownOpen"
          aria-label="Menu profil pengguna"
          class="w-9 h-9 min-h-[44px] min-w-[44px] sm:min-h-0 sm:min-w-0 sm:w-8 sm:h-8 rounded-full bg-brand-primary text-white font-bold text-xs flex items-center justify-center border border-brand-border cursor-pointer select-none"
        >
          {{ authStore.user?.full_name?.substring(0, 2).toUpperCase() || 'GR' }}
        </button>

        <div 
          v-if="isProfileDropdownOpen" 
          class="absolute right-0 mt-2 w-56 bg-brand-surface rounded-lg border border-brand-border shadow-lg py-1.5 z-50"
        >
          <div class="px-3.5 py-2.5 border-b border-brand-border">
            <p class="text-xs font-bold text-brand-dark truncate">{{ authStore.user?.full_name }}</p>
            <p class="text-[11px] text-brand-muted truncate">{{ authStore.user?.email || authStore.user?.identifier }}</p>
            <span class="mt-1 inline-block text-[10px] px-1.5 py-0.5 rounded bg-brand-sand text-brand-dark font-medium capitalize">
              Guru Pengampu
            </span>
          </div>

          <div class="py-1">
            <button
              type="button"
              @click="handlePlaceholderAction('Pengaturan Profil')"
              class="w-full flex items-center gap-2.5 px-3.5 py-2 min-h-[40px] text-xs text-brand-dark hover:bg-brand-cream transition-colors text-left font-medium cursor-pointer"
            >
              <User class="w-4 h-4 text-brand-muted" />
              <span>Profil Akun</span>
            </button>
            <button
              type="button"
              @click="handlePlaceholderAction('Ubah Password')"
              class="w-full flex items-center gap-2.5 px-3.5 py-2 min-h-[40px] text-xs text-brand-dark hover:bg-brand-cream transition-colors text-left font-medium cursor-pointer"
            >
              <Settings class="w-4 h-4 text-brand-muted" />
              <span>Ubah Password</span>
            </button>
          </div>

          <div class="border-t border-brand-border pt-1">
            <button 
              type="button" 
              @click="handleLogout"
              class="w-full flex items-center gap-2.5 px-3.5 py-2.5 min-h-[44px] text-xs text-red-700 hover:bg-red-50 transition-colors text-left font-semibold cursor-pointer"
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
        <router-link to="/teacher" class="flex items-center gap-2.5">
          <div class="w-8 h-8 rounded-md bg-brand-primary flex items-center justify-center text-white">
            <GraduationCap class="w-4 h-4" />
          </div>
          <div>
            <h1 class="text-sm font-bold tracking-tight text-brand-dark leading-tight">LMSchool</h1>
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
          <span class="px-2.5 text-[10px] font-bold uppercase tracking-wider text-brand-muted">Modul Guru</span>
          <nav class="mt-1.5 space-y-1">
            <button 
              v-for="item in navItems" 
              :key="item.name" 
              type="button"
              @click="handleNavItemClick(item)"
              :class="[
                'w-full flex items-center gap-2.5 px-3 py-2 rounded-md text-xs transition-colors cursor-pointer text-left',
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
            </button>
          </nav>
        </div>

        <div>
          <span class="px-2.5 text-[10px] font-bold uppercase tracking-wider text-brand-muted">Asesmen</span>
          <nav class="mt-1.5 space-y-1">
            <button 
              v-for="item in assessmentNavItems" 
              :key="item.name" 
              type="button"
              @click="handleNavItemClick(item)"
              :class="[
                'w-full flex items-center gap-2.5 px-3 py-2 rounded-md text-xs transition-colors cursor-pointer text-left',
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
            </button>
          </nav>
        </div>

        <div>
          <span class="px-2.5 text-[10px] font-bold uppercase tracking-wider text-brand-muted">Bantuan & Alur</span>
          <nav class="mt-1.5 space-y-1">
            <button 
              v-for="item in guideNavItems" 
              :key="item.name" 
              type="button"
              @click="handleNavItemClick(item)"
              :class="[
                'w-full flex items-center gap-2.5 px-3 py-2 rounded-md text-xs transition-colors cursor-pointer text-left',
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
            </button>
          </nav>
        </div>
      </div>

      <!-- Area Bawah / Footer Sidebar: Profil Guru & Tombol Keluar (Mode Responsif & Desktop) -->
      <div class="shrink-0 p-3 border-t border-brand-border bg-brand-cream/30 space-y-2">
        <div class="flex items-center gap-2.5 px-2 py-1.5 rounded-md bg-white border border-brand-border shadow-2xs">
          <div class="w-8 h-8 rounded-full bg-brand-primary text-white font-bold text-xs flex items-center justify-center shrink-0 border border-brand-border">
            {{ authStore.user?.full_name?.substring(0, 2).toUpperCase() || 'GR' }}
          </div>
          <div class="min-w-0 flex-1">
            <p class="text-xs font-bold text-brand-dark truncate leading-tight">{{ authStore.user?.full_name || 'Guru' }}</p>
            <p class="text-[10px] text-brand-muted truncate leading-tight mt-0.5">{{ authStore.user?.email || authStore.user?.identifier || 'Guru Pengampu' }}</p>
          </div>
        </div>

        <button
          type="button"
          @click="handleLogout"
          class="w-full flex items-center justify-center gap-2 min-h-[44px] px-3 py-2 rounded-md text-xs font-semibold text-red-700 bg-red-50 hover:bg-red-100 border border-red-200 transition-colors cursor-pointer"
        >
          <LogOut class="w-4 h-4 text-red-600" />
          <span>Keluar Sesi</span>
        </button>
      </div>
    </aside>

    <!-- Main Content Area -->
    <div class="flex-1 flex flex-col min-w-0 min-h-0 h-full overflow-hidden">
      
      <!-- Desktop Top Bar -->
      <header class="hidden lg:flex h-14 shrink-0 bg-brand-surface border-b border-brand-border px-6 z-30 items-center justify-between gap-4">
        <div class="text-xs font-semibold text-brand-muted">
          Portal Kerja Tenaga Pendidik
        </div>

        <div class="flex items-center gap-3">
          <span class="text-xs px-2.5 py-1 rounded bg-brand-cream border border-brand-border font-semibold text-brand-dark">
            T.A. {{ dashboardData.active_academic_year?.name || '-' }} {{ dashboardData.active_semester?.name || '-' }}
          </span>

          <!-- Profile Dropdown Button -->
          <div class="relative" ref="profileDropdownRef">
            <button 
              type="button" 
              @click.stop="isProfileDropdownOpen = !isProfileDropdownOpen"
              class="flex items-center gap-2 p-1 rounded-full hover:bg-brand-cream transition-colors cursor-pointer"
            >
              <div class="w-8 h-8 rounded-full bg-brand-primary text-white font-bold text-xs flex items-center justify-center border border-brand-border shadow-xs">
                {{ authStore.user?.full_name?.substring(0, 2).toUpperCase() || 'GR' }}
              </div>
              <span class="text-xs font-semibold text-brand-dark hidden xl:inline">{{ authStore.user?.full_name }}</span>
              <ChevronDown 
                :class="['w-3.5 h-3.5 text-brand-muted hidden xl:inline transition-transform duration-150', isProfileDropdownOpen ? 'rotate-180' : '']" 
              />
            </button>

            <!-- Dropdown Menu -->
            <div 
              v-if="isProfileDropdownOpen" 
              class="absolute right-0 mt-2 w-56 bg-brand-surface rounded-lg border border-brand-border shadow-lg py-1.5 z-50"
            >
              <div class="px-3.5 py-2.5 border-b border-brand-border">
                <p class="text-xs font-bold text-brand-dark truncate">{{ authStore.user?.full_name }}</p>
                <p class="text-[11px] text-brand-muted truncate">{{ authStore.user?.email || authStore.user?.identifier }}</p>
                <span class="mt-1 inline-block text-[10px] px-1.5 py-0.5 rounded bg-brand-sand text-brand-dark font-medium capitalize">
                  Guru Pengampu
                </span>
              </div>

              <div class="py-1">
                <button
                  type="button"
                  @click="handlePlaceholderAction('Pengaturan Profil')"
                  class="w-full flex items-center gap-2.5 px-3.5 py-2 text-xs text-brand-dark hover:bg-brand-cream transition-colors text-left font-medium cursor-pointer"
                >
                  <User class="w-4 h-4 text-brand-muted" />
                  <span>Profil Akun</span>
                </button>
                <button
                  type="button"
                  @click="handlePlaceholderAction('Ubah Password')"
                  class="w-full flex items-center gap-2.5 px-3.5 py-2 text-xs text-brand-dark hover:bg-brand-cream transition-colors text-left font-medium cursor-pointer"
                >
                  <Settings class="w-4 h-4 text-brand-muted" />
                  <span>Ubah Password</span>
                </button>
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

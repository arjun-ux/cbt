<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useToastStore } from '@/stores/toast'
import { useConfirmStore } from '@/stores/confirm'
import {
  GraduationCap,
  ChevronDown,
  FileText,
  LogOut,
  ShieldCheck
} from 'lucide-vue-next'

const props = defineProps({
  studentStats: {
    type: Object,
    default: null
  }
})

const emit = defineEmits(['navigate-section'])

const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()
const toastStore = useToastStore()
const confirmStore = useConfirmStore()

const isProfileDropdownOpen = ref(false)
const profileDropdownRef = ref(null)

const toggleProfileDropdown = () => {
  isProfileDropdownOpen.value = !isProfileDropdownOpen.value
}

const handleClickOutside = (e) => {
  if (profileDropdownRef.value && !profileDropdownRef.value.contains(e.target)) {
    isProfileDropdownOpen.value = false
  }
}

onMounted(() => {
  window.addEventListener('click', handleClickOutside)
})

onUnmounted(() => {
  window.removeEventListener('click', handleClickOutside)
})

const handleMenuNavigation = (target) => {
  isProfileDropdownOpen.value = false
  if (target === 'dashboard' || target === 'exams') {
    if (route.path !== '/student') {
      router.push('/student')
    } else {
      window.scrollTo({ top: 0, behavior: 'smooth' })
    }
  }
}

const handleLogout = async () => {
  isProfileDropdownOpen.value = false
  const confirmed = await confirmStore.ask({
    title: 'Konfirmasi Keluar Akun',
    message: 'Apakah Anda yakin ingin keluar dari Portal Siswa? Pastikan seluruh pengerjaan telah selesai sebelum keluar.',
    confirmText: 'Keluar Sekarang',
    confirmVariant: 'danger'
  })

  if (confirmed) {
    authStore.logout()
    router.push('/login')
    toastStore.info('Sesi Diakhiri', 'Anda telah berhasil keluar dari akun siswa.')
  }
}
</script>

<template>
  <div class="bg-brand-cream text-brand-dark min-h-screen font-sans antialiased flex flex-col">
    <!-- Top Bar Navigation (Full-width Sticky Header, Tanpa Sidebar) -->
    <header class="h-14 bg-brand-surface border-b border-brand-border px-4 sm:px-6 flex items-center justify-between sticky top-0 z-30 shadow-xs">
      
      <!-- Brand Identitas Portal Siswa -->
      <router-link to="/student" class="flex items-center gap-2.5 hover:opacity-90 transition-opacity">
        <div class="w-8 h-8 rounded-md bg-brand-primary flex items-center justify-center text-white shadow-xs">
          <GraduationCap class="w-4 h-4" />
        </div>
        <div>
          <h1 class="text-sm font-bold text-brand-dark tracking-tight leading-tight">CBTSchool</h1>
        </div>
      </router-link>

      <!-- Area Kanan: Badge Rombel & Tombol Profil Dropdown -->
      <div class="flex items-center gap-3">
        <!-- Badge Kelas / Rombel Siswa -->
        <span 
          v-if="studentStats?.class_name"
          class="text-xs px-2.5 py-1 rounded-md bg-brand-cream border border-brand-border font-semibold text-brand-dark hidden sm:inline-flex items-center gap-1.5"
        >
          <span class="w-1.5 h-1.5 rounded-full bg-emerald-600"></span>
          <span>Kelas {{ studentStats.class_name }}</span>
        </span>

        <!-- Trigger Menu Dropdown Profil Siswa -->
        <div class="relative" ref="profileDropdownRef">
          <button
            type="button"
            @click.stop="toggleProfileDropdown"
            class="flex items-center gap-2 px-2 py-1.5 rounded-full hover:bg-brand-cream hover:border-brand-border transition-colors cursor-pointer select-none"
            :class="{ 'bg-brand-cream border-brand-border': isProfileDropdownOpen }"
            aria-label="Menu navigasi siswa"
          >
            <div class="w-7 h-7 rounded-full bg-brand-primary text-white font-bold text-xs flex items-center justify-center border border-brand-border shrink-0 shadow-2xs">
              {{ authStore.user?.full_name?.substring(0, 2).toUpperCase() || 'SI' }}
            </div>
            <div class="hidden sm:flex flex-col text-left leading-tight">
              <span class="text-xs font-bold text-brand-dark max-w-[130px] truncate">
                {{ authStore.user?.full_name || 'Siswa' }}
              </span>
            </div>
            <ChevronDown class="w-3.5 h-3.5 text-brand-muted transition-transform duration-200" :class="{ 'rotate-180': isProfileDropdownOpen }" />
          </button>

          <!-- Dropdown Menu Siswa -->
          <div
            v-if="isProfileDropdownOpen"
            class="absolute right-0 mt-2 w-64 bg-brand-surface rounded-lg border border-brand-border shadow-lg py-1.5 z-50 animate-in fade-in zoom-in-95 duration-100"
          >
            <!-- Header Kartu Mini Profil -->
            <div class="px-3.5 py-2.5 border-b border-brand-border bg-brand-cream/40">
              <p class="text-xs font-bold text-brand-dark truncate">{{ authStore.user?.full_name }}</p>
              <p class="text-[11px] text-brand-muted truncate mt-0.5">
                {{ studentStats?.nisn ? `NISN: ${studentStats.nisn}` : (authStore.user?.username || '-') }}
              </p>
              <div class="mt-1.5 flex items-center gap-1.5 flex-wrap">
                <span class="text-[10px] px-1.5 py-0.5 rounded bg-emerald-50 text-emerald-800 border border-emerald-200 font-semibold inline-flex items-center gap-1">
                  <ShieldCheck class="w-3 h-3" />
                  <span>Siswa Aktif</span>
                </span>
                <span v-if="studentStats?.class_name" class="text-[10px] px-1.5 py-0.5 rounded bg-brand-surface border border-brand-border text-brand-dark font-medium">
                  Kelas {{ studentStats.class_name }}
                </span>
              </div>
            </div>

            <!-- Daftar Menu Navigasi Siswa -->
            <div class="py-1">
              <button
                type="button"
                @click="handleMenuNavigation('exams')"
                class="w-full flex items-center gap-2.5 px-3.5 py-2 text-xs text-brand-dark hover:bg-brand-cream transition-colors text-left font-medium cursor-pointer"
              >
                <FileText class="w-4 h-4 text-brand-primary" />
                <span>Jadwal Ujian Saya</span>
              </button>
            </div>

            <!-- Footer: Logout Akun -->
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

    <!-- Main Container Konten Dasbor -->
    <main class="flex-1 max-w-6xl w-full mx-auto p-4 sm:p-6 space-y-6">
      <slot />
    </main>
  </div>
</template>

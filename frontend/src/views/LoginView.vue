<script setup>
import { ref, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { settingsApi } from '@/api/settings'
import { 
  GraduationCap, 
  Mail, 
  Lock, 
  Eye, 
  EyeOff, 
  AlertCircle,
  CheckCircle2,
  ArrowRight
} from 'lucide-vue-next'

const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()

// State Formulir
const identifier = ref('')
const password = ref('')
const rememberMe = ref(true)
const showPassword = ref(false)
const errorMessage = ref('')
const successMessage = ref('')

// State Profil Sekolah Dinamis
const schoolName = ref('SMP ROUDLOTUSSALAM')
const appName = ref('CBT School')
const logoUrl = ref('')
const hasLogoError = ref(false)

const handleLogoError = () => {
  hasLogoError.value = true
}

onMounted(async () => {
  try {
    const res = await settingsApi.getSettings()
    const data = res.data?.data
    if (data) {
      if (data.school_name) schoolName.value = data.school_name
      if (data.app_name) appName.value = data.app_name
      if (data.logo_url) logoUrl.value = data.logo_url
    }
  } catch {
    // Fallback default nilai aman
  }
})

const togglePassword = () => {
  showPassword.value = !showPassword.value
}

const handleSubmit = async () => {
  errorMessage.value = ''
  successMessage.value = ''

  if (!identifier.value.trim() || !password.value) {
    errorMessage.value = 'Silakan masukkan email / NIP / NISN dan kata sandi.'
    return
  }

  const result = await authStore.login(identifier.value.trim(), password.value)

  if (result.success) {
    successMessage.value = `Selamat datang, ${result.user.full_name}. Mengalihkan...`
    
    setTimeout(() => {
      if (route.query.redirect) {
        router.push(route.query.redirect)
      } else if (authStore.isSuperAdmin) {
        router.push('/admin')
      } else if (authStore.isTeacher) {
        router.push('/teacher')
      } else if (authStore.isStudent) {
        router.push('/student')
      } else {
        router.push('/dashboard')
      }
    }, 350)
  } else {
    errorMessage.value = result.message || 'Identitas atau kata sandi tidak cocok. Silakan periksa kembali data Anda.'
  }
}
</script>

<template>
  <div class="min-h-screen bg-brand-cream text-brand-dark flex flex-col items-center justify-center p-4 sm:p-6 font-sans antialiased selection:bg-brand-primary selection:text-white">
    
    <!-- Kartu Login Simpel & Terpusat (Single Column) -->
    <div class="w-full max-w-md bg-white rounded-2xl border border-brand-border/80 shadow-lg p-6 sm:p-8 transition-all duration-200">
      
      <!-- Header Identitas Lembaga & Aplikasi -->
      <div class="text-center mb-6">
        <div class="mx-auto mb-3 flex items-center justify-center">
          <!-- Logo Sekolah (Tampil bersih & elegan tanpa background kotak hijau) -->
          <div v-if="logoUrl && !hasLogoError" class="w-16 h-16 flex items-center justify-center">
            <img 
              :src="logoUrl" 
              :alt="schoolName" 
              class="max-w-full max-h-full object-contain"
              @error="handleLogoError"
            />
          </div>
          <!-- Fallback Icon jika logo belum diatur / gagal dimuat -->
          <div v-else class="w-12 h-12 rounded-xl bg-brand-primary flex items-center justify-center text-white shadow-sm shadow-brand-primary/20">
            <GraduationCap class="w-6 h-6 text-brand-sand" />
          </div>
        </div>
        <h1 class="text-lg font-bold text-brand-dark tracking-tight">
          {{ schoolName }}
        </h1>
        <p class="text-xs text-brand-muted mt-0.5">
          {{ appName }} &bull; Portal Masuk Ujian CBT
        </p>
      </div>

      <!-- Alert Notifikasi Error -->
      <div 
        v-if="errorMessage" 
        class="mb-4 p-3 rounded-xl bg-red-50 border border-red-200 text-red-800 text-xs flex items-start gap-2.5 animate-in fade-in duration-200"
      >
        <AlertCircle class="w-4 h-4 shrink-0 text-red-600 mt-0.5" />
        <span class="font-medium leading-relaxed">{{ errorMessage }}</span>
      </div>

      <!-- Alert Notifikasi Berhasil -->
      <div 
        v-if="successMessage" 
        class="mb-4 p-3 rounded-xl bg-emerald-50 border border-emerald-200 text-emerald-800 text-xs flex items-center gap-2.5 animate-in fade-in duration-200"
      >
        <CheckCircle2 class="w-4 h-4 shrink-0 text-emerald-600" />
        <span class="font-medium leading-relaxed">{{ successMessage }}</span>
      </div>

      <!-- Formulir Masuk -->
      <form @submit.prevent="handleSubmit" class="space-y-4">
        
        <!-- Input Identitas (Email / NIP / NISN) -->
        <div>
          <label for="identifier" class="block text-xs font-semibold text-brand-dark mb-1.5">
            Identitas Akun
          </label>
          <div class="relative">
            <span class="absolute inset-y-0 left-0 flex items-center pl-3.5 pointer-events-none text-brand-muted">
              <Mail class="w-4 h-4" />
            </span>
            <input 
              type="text" 
              id="identifier" 
              v-model="identifier" 
              required
              autocomplete="username"
              placeholder="Email, NIP, atau NISN" 
              class="w-full pl-10 pr-3.5 py-2.5 rounded-xl border border-brand-border bg-white text-xs sm:text-sm text-brand-dark font-medium placeholder:text-brand-muted/50 focus:outline-none focus:ring-2 focus:ring-brand-primary/20 focus:border-brand-primary transition-all duration-150"
            >
          </div>
        </div>

        <!-- Input Kata Sandi -->
        <div>
          <label for="password" class="block text-xs font-semibold text-brand-dark mb-1.5">
            Kata Sandi
          </label>
          <div class="relative">
            <span class="absolute inset-y-0 left-0 flex items-center pl-3.5 pointer-events-none text-brand-muted">
              <Lock class="w-4 h-4" />
            </span>
            <input 
              :type="showPassword ? 'text' : 'password'" 
              id="password" 
              v-model="password" 
              required
              autocomplete="current-password"
              placeholder="Masukkan kata sandi" 
              class="w-full pl-10 pr-11 py-2.5 rounded-xl border border-brand-border bg-white text-xs sm:text-sm text-brand-dark font-medium placeholder:text-brand-muted/50 focus:outline-none focus:ring-2 focus:ring-brand-primary/20 focus:border-brand-primary transition-all duration-150"
            >
            <button 
              type="button" 
              @click="togglePassword" 
              aria-label="Tampilkan atau sembunyikan kata sandi" 
              class="absolute inset-y-0 right-0 flex items-center pr-3.5 text-brand-muted hover:text-brand-dark transition-colors cursor-pointer"
            >
              <EyeOff v-if="showPassword" class="w-4 h-4" />
              <Eye v-else class="w-4 h-4" />
            </button>
          </div>
        </div>

        <!-- Ingat Sesi -->
        <div class="flex items-center justify-between pt-0.5">
          <label class="flex items-center gap-2 cursor-pointer select-none">
            <input 
              type="checkbox" 
              v-model="rememberMe" 
              class="w-4 h-4 rounded border-brand-border text-brand-primary focus:ring-brand-primary/20 accent-brand-primary cursor-pointer"
            >
            <span class="text-xs text-brand-muted font-medium hover:text-brand-dark transition-colors">
              Ingat sesi di perangkat ini
            </span>
          </label>
        </div>

        <!-- Tombol Masuk -->
        <div class="pt-2">
          <button 
            type="submit" 
            :disabled="authStore.isLoading" 
            class="w-full py-2.5 px-4 rounded-xl bg-brand-primary hover:bg-brand-dark text-white font-semibold text-xs sm:text-sm transition-all duration-200 flex items-center justify-center gap-2 shadow-sm hover:shadow-md disabled:opacity-75 disabled:cursor-not-allowed cursor-pointer active:scale-[0.99]"
          >
            <span v-if="!authStore.isLoading" class="flex items-center gap-2">
              <span>Masuk ke Sistem</span>
              <ArrowRight class="w-4 h-4" />
            </span>
            <span v-else class="flex items-center gap-2">
              <span>Memverifikasi...</span>
              <div class="w-4 h-4 border-2 border-white/30 border-t-white rounded-full animate-spin"></div>
            </span>
          </button>
        </div>

      </form>

      <!-- Petunjuk Format Masuk Singkat -->
      <div class="mt-6 pt-5 border-t border-brand-border/70 text-center space-y-1 text-[11px] text-brand-muted">
        <p class="text-[10px] text-brand-muted/75 pt-1">
          Butuh bantuan akses? Hubungi Panitia Ujian CBT Sekolah.
        </p>
    </div>

    </div>

    <!-- Footer Copyright Sederhana -->
    <div class="mt-4 text-center text-[11px] text-brand-muted/70">
      &copy; 2026 {{ schoolName }} &bull; CBT Exam Platform
    </div>

  </div>
</template>

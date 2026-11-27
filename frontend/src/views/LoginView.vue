<script setup>
import { ref } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { 
  GraduationCap, 
  FileCheck, 
  Mail, 
  Lock, 
  Eye, 
  EyeOff, 
  AlertCircle,
  CheckCircle2
} from 'lucide-vue-next'

const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()

const identifier = ref('')
const password = ref('')
const rememberMe = ref(true)
const showPassword = ref(false)
const errorMessage = ref('')
const successMessage = ref('')

const togglePassword = () => {
  showPassword.value = !showPassword.value
}

const handleSubmit = async () => {
  errorMessage.value = ''
  successMessage.value = ''

  if (!identifier.value.trim() || !password.value) {
    errorMessage.value = 'Silakan masukkan email/identitas dan kata sandi.'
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
    }, 400)
  } else {
    errorMessage.value = result.message || 'Gagal masuk ke sistem. Silakan periksa kembali data Anda.'
  }
}
</script>

<template>
  <div class="bg-brand-cream text-brand-dark min-h-screen flex items-center justify-center p-4 md:p-6 font-sans antialiased">
    <div class="w-full max-w-4xl bg-brand-surface rounded-lg border border-brand-border overflow-hidden grid grid-cols-1 lg:grid-cols-12 min-h-[520px] shadow-sm">
      
      <!-- Left Panel: Context & Identity -->
      <div class="lg:col-span-5 bg-brand-cream/60 p-6 md:p-8 flex flex-col justify-between border-b lg:border-b-0 lg:border-r border-brand-border">
        <div>
          <div class="inline-flex items-center gap-2.5">
            <div class="w-9 h-9 rounded-md bg-brand-primary flex items-center justify-center text-white">
              <GraduationCap class="w-5 h-5" />
            </div>
            <div>
              <h1 class="text-sm font-bold tracking-tight text-brand-dark">CBT Exam Center</h1>
              <p class="text-[11px] text-brand-muted">Sistem Asesmen Sekolah Mandiri</p>
            </div>
          </div>

          <div class="mt-8 space-y-2.5">
            <div class="inline-flex items-center gap-1.5 px-2 py-0.5 rounded bg-white border border-brand-border text-brand-dark text-xs font-semibold">
              <span class="w-1.5 h-1.5 rounded-full bg-brand-gold"></span>
              School Exam Center 2.0
            </div>
            <h2 class="text-lg md:text-xl font-bold text-brand-dark leading-snug">
              Portal Ujian Berbasis Komputer & Bank Soal
            </h2>
            <p class="text-xs text-brand-muted leading-relaxed">
              Pelaksanaan ujian sekolah terstandar, pengacakan opsi deterministik, pengawasan ruang ujian, dan sinkronisasi lembar jawaban mandiri.
            </p>
          </div>
        </div>

        <div class="mt-6 space-y-2">
          <div class="flex items-center gap-2.5 p-2.5 rounded-md bg-white border border-brand-border text-xs">
            <div class="w-7 h-7 rounded bg-brand-gold/15 text-brand-goldDark flex items-center justify-center font-bold">
              <FileCheck class="w-4 h-4 text-brand-gold" />
            </div>
            <div>
              <p class="font-bold text-brand-dark">CBT & Bank Soal Mandiri</p>
              <p class="text-[10px] text-brand-muted">Import DOCX OMML, token dinamis, & berita acara</p>
            </div>
          </div>
        </div>
      </div>

      <!-- Right Panel: Form Login -->
      <div class="lg:col-span-7 p-6 md:p-8 flex flex-col justify-between bg-white">
        <div>
          <div class="flex items-center justify-between mb-5">
            <div>
              <h3 class="text-lg font-bold text-brand-dark">Masuk ke Akun</h3>
              <p class="text-xs text-brand-muted mt-0.5">Masukkan email atau nomor identitas dan kata sandi Anda.</p>
            </div>
          </div>

          <!-- Alert Notification -->
          <div v-if="errorMessage" class="mb-3 p-2.5 rounded-md bg-red-50 border border-red-200 text-red-800 text-xs flex items-center gap-2">
            <AlertCircle class="w-4 h-4 shrink-0 text-red-600" />
            <span>{{ errorMessage }}</span>
          </div>

          <div v-if="successMessage" class="mb-3 p-2.5 rounded-md bg-emerald-50 border border-emerald-200 text-emerald-800 text-xs flex items-center gap-2">
            <CheckCircle2 class="w-4 h-4 shrink-0 text-emerald-600" />
            <span>{{ successMessage }}</span>
          </div>

          <!-- Form -->
          <form @submit.prevent="handleSubmit" class="space-y-3.5">
            <div>
              <label for="identifier" class="block text-[11px] font-bold text-brand-dark uppercase tracking-wider mb-1">
                Email atau NIP / NISN
              </label>
              <div class="relative">
                <span class="absolute inset-y-0 left-0 flex items-center pl-3 pointer-events-none text-brand-muted">
                  <Mail class="w-3.5 h-3.5" />
                </span>
                <input 
                  type="text" 
                  id="identifier" 
                  v-model="identifier" 
                  required
                  placeholder="nama@institusi.ac.id" 
                  class="w-full pl-9 pr-3 py-2 rounded-md border border-brand-border bg-white focus:outline-none focus:ring-1 focus:ring-brand-primary text-xs text-brand-dark font-medium transition-all"
                >
              </div>
            </div>

            <div>
              <div class="flex items-center justify-between mb-1">
                <label for="password" class="block text-[11px] font-bold text-brand-dark uppercase tracking-wider">
                  Kata Sandi
                </label>
                <!-- <a href="#" class="text-xs font-semibold text-brand-primary hover:underline">
                  Lupa kata sandi?
                </a> -->
              </div>
              <div class="relative">
                <span class="absolute inset-y-0 left-0 flex items-center pl-3 pointer-events-none text-brand-muted">
                  <Lock class="w-3.5 h-3.5" />
                </span>
                <input 
                  :type="showPassword ? 'text' : 'password'" 
                  id="password" 
                  v-model="password" 
                  required
                  placeholder="Kata sandi akun" 
                  class="w-full pl-9 pr-9 py-2 rounded-md border border-brand-border bg-white focus:outline-none focus:ring-1 focus:ring-brand-primary text-xs text-brand-dark font-medium transition-all"
                >
                <button 
                  type="button" 
                  @click="togglePassword" 
                  aria-label="Tampilkan atau sembunyikan kata sandi" 
                  class="absolute inset-y-0 right-0 flex items-center pr-3 text-brand-muted hover:text-brand-dark cursor-pointer"
                >
                  <EyeOff v-if="showPassword" class="w-3.5 h-3.5" />
                  <Eye v-else class="w-3.5 h-3.5" />
                </button>
              </div>
            </div>

            <div class="flex items-center justify-between pt-0.5">
              <label class="flex items-center gap-2 cursor-pointer select-none">
                <input 
                  type="checkbox" 
                  v-model="rememberMe" 
                  class="w-3.5 h-3.5 rounded border-brand-border text-brand-primary focus:ring-brand-primary accent-brand-primary"
                >
                <span class="text-xs text-brand-muted font-medium">Ingat sesi di perangkat ini</span>
              </label>
            </div>

            <div class="pt-1.5">
              <button 
                type="submit" 
                :disabled="authStore.isLoading" 
                class="w-full py-2 px-4 rounded-md bg-brand-primary text-white font-semibold text-xs hover:bg-brand-dark transition-all flex items-center justify-center gap-2 shadow-xs disabled:opacity-75 cursor-pointer"
              >
                <span v-if="!authStore.isLoading">Masuk ke Sistem</span>
                <span v-else class="flex items-center gap-2">
                  <span>Memverifikasi...</span>
                  <div class="loader"></div>
                </span>
              </button>
            </div>
          </form>
        </div>

        <div class="pt-4 mt-4 border-t border-brand-border text-center">
          <p class="text-xs text-brand-muted">
            Bantuan akses akun: hubungi pengelola IT institusi.
          </p>
        </div>
      </div>

    </div>
  </div>
</template>

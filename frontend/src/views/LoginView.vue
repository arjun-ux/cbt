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
  ShieldCheck,
  Clock,
  Laptop,
  ArrowRight,
  Sparkles,
  Info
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

// State Identitas Sekolah Dinamis
const schoolName = ref('SMP ROUDLOTUSSALAM')
const appName = ref('CBT School')
const appSlogan = ref('Sistem Ujian Berbasis Komputer Modern')
const citySign = ref('Banyuwangi')
const logoUrl = ref('')

// Ambil profil sekolah publik saat mount
onMounted(async () => {
  try {
    const res = await settingsApi.getSettings()
    const data = res.data?.data
    if (data) {
      if (data.school_name) schoolName.value = data.school_name
      if (data.app_name) appName.value = data.app_name
      if (data.app_slogan) appSlogan.value = data.app_slogan
      if (data.city_sign) citySign.value = data.city_sign
      if (data.logo_url) logoUrl.value = data.logo_url
    }
  } catch {
    // Fallback default nilai aman jika gagal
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
    successMessage.value = `Selamat datang, ${result.user.full_name}. Mengalihkan ke sistem...`
    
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
  <div class="min-h-screen bg-brand-cream text-brand-dark flex items-center justify-center p-4 sm:p-6 md:p-8 font-sans antialiased selection:bg-brand-primary selection:text-white">
    
    <!-- Kartu Container Utama (2 Kolom Responsif) -->
    <div class="w-full max-w-5xl bg-white rounded-2xl border border-brand-border/80 shadow-xl overflow-hidden grid grid-cols-1 lg:grid-cols-12 min-h-[580px] transition-all duration-300">

      <!-- ===================================================================
           KOLOM KIRI: Visual & Branding Identitas Sekolah (lg:col-span-5)
           =================================================================== -->
      <div class="lg:col-span-5 bg-gradient-to-br from-[#0c2e27] via-brand-dark to-[#1a4f44] text-white p-8 sm:p-10 flex flex-col justify-between relative overflow-hidden border-b lg:border-b-0 lg:border-r border-brand-primary/30">
        
        <!-- Ornamen Latar Elegan (Aksen Cahaya Halus) -->
        <div class="absolute -top-24 -right-24 w-64 h-64 rounded-full bg-brand-primary/25 blur-3xl pointer-events-none"></div>
        <div class="absolute -bottom-24 -left-24 w-64 h-64 rounded-full bg-brand-gold/15 blur-3xl pointer-events-none"></div>

        <!-- Bagian Atas: Badge & Identitas Satuan Pendidikan -->
        <div class="relative z-10">
          <div class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full text-[11px] font-semibold bg-white/10 backdrop-blur-sm border border-white/15 text-brand-sand mb-6">
            <ShieldCheck class="w-3.5 h-3.5 text-brand-gold" />
            <span>Portal Resmi CBT Satuan Pendidikan</span>
          </div>

          <div class="flex items-center gap-3.5 mb-4">
            <div class="w-12 h-12 rounded-xl bg-white/10 backdrop-blur-sm border border-white/20 flex items-center justify-center text-brand-sand shadow-inner shrink-0">
              <img v-if="logoUrl" :src="logoUrl" alt="Logo Sekolah" class="w-8 h-8 object-contain" />
              <GraduationCap v-else class="w-6 h-6 text-brand-gold" />
            </div>
            <div>
              <h1 class="text-base sm:text-lg font-bold tracking-tight text-white leading-snug">
                {{ schoolName }}
              </h1>
              <p class="text-xs text-brand-sand/80 font-medium">
                {{ citySign }}
              </p>
            </div>
          </div>

          <p class="text-xs text-white/70 leading-relaxed max-w-sm mt-3">
            {{ appSlogan }}
          </p>
        </div>

        <!-- Bagian Tengah: 3 Pilar Asesmen Modern -->
        <div class="my-8 relative z-10 space-y-3.5">
          <div class="flex items-start gap-3 p-3 rounded-xl bg-white/5 border border-white/10 backdrop-blur-xs">
            <div class="w-7 h-7 rounded-lg bg-emerald-500/20 text-emerald-300 flex items-center justify-center shrink-0 mt-0.5">
              <Clock class="w-4 h-4" />
            </div>
            <div>
              <h4 class="text-xs font-semibold text-white">Sinkronisasi Waktu Nyata</h4>
              <p class="text-[11px] text-white/65 mt-0.5 leading-normal">
                Timer terstandarisasi server ujian dengan auto-submit otomatis.
              </p>
            </div>
          </div>

          <div class="flex items-start gap-3 p-3 rounded-xl bg-white/5 border border-white/10 backdrop-blur-xs">
            <div class="w-7 h-7 rounded-lg bg-amber-500/20 text-amber-300 flex items-center justify-center shrink-0 mt-0.5">
              <Laptop class="w-4 h-4" />
            </div>
            <div>
              <h4 class="text-xs font-semibold text-white">Multi-Peran Terpadu</h4>
              <p class="text-[11px] text-white/65 mt-0.5 leading-normal">
                Akses khusus Siswa, Guru Pengawas Ruang, dan Tim Administrator.
              </p>
            </div>
          </div>

          <div class="flex items-start gap-3 p-3 rounded-xl bg-white/5 border border-white/10 backdrop-blur-xs">
            <div class="w-7 h-7 rounded-lg bg-sky-500/20 text-sky-300 flex items-center justify-center shrink-0 mt-0.5">
              <Sparkles class="w-4 h-4" />
            </div>
            <div>
              <h4 class="text-xs font-semibold text-white">Kurikulum Merdeka</h4>
              <p class="text-[11px] text-white/65 mt-0.5 leading-normal">
                Dukungan format LaTeX, audio listening, dan butir soal bertingkat.
              </p>
            </div>
          </div>
        </div>

        <!-- Bagian Bawah: Indikator Server Aktif -->
        <div class="relative z-10 pt-4 border-t border-white/10 flex items-center justify-between text-[11px] text-white/60">
          <div class="flex items-center gap-2">
            <span class="w-2 h-2 rounded-full bg-emerald-400 animate-pulse"></span>
            <span>Server Ujian Aktif</span>
          </div>
          <span>{{ appName }} v2.0</span>
        </div>

      </div>

      <!-- ===================================================================
           KOLOM KANAN: Formulir Masuk Pengguna (lg:col-span-7)
           =================================================================== -->
      <div class="lg:col-span-7 p-8 sm:p-10 md:p-12 flex flex-col justify-between bg-white">
        
        <div>
          <!-- Header Form -->
          <div class="mb-6">
            <div class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-md text-[10px] font-bold uppercase tracking-wider bg-brand-cream text-brand-dark border border-brand-border mb-2.5">
              <span>Autentikasi Terenkripsi</span>
            </div>
            <h2 class="text-xl sm:text-2xl font-bold text-brand-dark tracking-tight">
              Masuk ke Akun
            </h2>
            <p class="text-xs sm:text-sm text-brand-muted mt-1 leading-relaxed">
              Masukkan identitas resmi (Email, NIP, atau NISN) beserta kata sandi Anda.
            </p>
          </div>

          <!-- Petunjuk Cepat Format Login (Pills) -->
          <div class="mb-5 p-3 rounded-xl bg-brand-cream/80 border border-brand-border/70 flex items-start gap-2.5 text-xs text-brand-dark">
            <Info class="w-4 h-4 text-brand-primary shrink-0 mt-0.5" />
            <div class="space-y-0.5 text-[11px] text-brand-muted">
              <span class="font-semibold text-brand-dark">Panduan Masuk:</span>
              <p><strong class="text-brand-primary">Siswa:</strong> Gunakan NISN atau Username siswa.</p>
              <p><strong class="text-brand-primary">Guru:</strong> Gunakan NIP atau Email dinas.</p>
              <p><strong class="text-brand-primary">Admin:</strong> Gunakan Email atau Username administrator.</p>
            </div>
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

          <!-- Form Input -->
          <form @submit.prevent="handleSubmit" class="space-y-4">
            
            <!-- Input Identitas (Email / NIP / NISN) -->
            <div>
              <label for="identifier" class="block text-xs font-semibold text-brand-dark mb-1.5">
                Identitas Akun (Email / NIP / NISN)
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
                  placeholder="Contoh: 0081234567 atau admin@cbt.sch.id" 
                  class="w-full pl-10 pr-3.5 py-2.5 rounded-xl border border-brand-border bg-white text-xs sm:text-sm text-brand-dark font-medium placeholder:text-brand-muted/50 focus:outline-none focus:ring-2 focus:ring-brand-primary/20 focus:border-brand-primary transition-all duration-150 shadow-xs"
                >
              </div>
            </div>

            <!-- Input Kata Sandi -->
            <div>
              <div class="flex items-center justify-between mb-1.5">
                <label for="password" class="block text-xs font-semibold text-brand-dark">
                  Kata Sandi
                </label>
              </div>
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
                  placeholder="Masukkan kata sandi akun" 
                  class="w-full pl-10 pr-11 py-2.5 rounded-xl border border-brand-border bg-white text-xs sm:text-sm text-brand-dark font-medium placeholder:text-brand-muted/50 focus:outline-none focus:ring-2 focus:ring-brand-primary/20 focus:border-brand-primary transition-all duration-150 shadow-xs"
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
            <div class="flex items-center justify-between pt-1">
              <label class="flex items-center gap-2.5 cursor-pointer select-none">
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

            <!-- Tombol Submit Masuk -->
            <div class="pt-2">
              <button 
                type="submit" 
                :disabled="authStore.isLoading" 
                class="w-full py-2.5 sm:py-3 px-5 rounded-xl bg-brand-primary hover:bg-brand-dark text-white font-semibold text-xs sm:text-sm transition-all duration-200 flex items-center justify-center gap-2 shadow-md hover:shadow-lg disabled:opacity-75 disabled:cursor-not-allowed cursor-pointer active:scale-[0.99]"
              >
                <span v-if="!authStore.isLoading" class="flex items-center gap-2">
                  <span>Masuk ke Sistem</span>
                  <ArrowRight class="w-4 h-4" />
                </span>
                <span v-else class="flex items-center gap-2">
                  <span>Memverifikasi Akun...</span>
                  <div class="w-4 h-4 border-2 border-white/30 border-t-white rounded-full animate-spin"></div>
                </span>
              </button>
            </div>
          </form>
        </div>

        <!-- Bagian Bawah: Bantuan IT Sekolah -->
        <div class="pt-6 mt-6 border-t border-brand-border/70 text-center">
          <p class="text-xs text-brand-muted">
            Mengalami kendala login atau token ujian? Hubungi 
            <span class="font-semibold text-brand-dark">Panitia Ujian CBT</span> atau admin sekolah.
          </p>
        </div>

      </div>

    </div>

  </div>
</template>

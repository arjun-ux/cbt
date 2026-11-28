<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import AdminLayout from '@/layouts/AdminLayout.vue'
import { dashboardApi } from '@/api/dashboard'
import {
  Users,
  GraduationCap,
  Layers,
  Server,
  ArrowUpRight,
  CheckCircle2,
  Calendar,
  AlertCircle,
  BookOpen,
  ArrowRight,
  UserPlus,
  TrendingUp,
  FileSpreadsheet
} from 'lucide-vue-next'

const router = useRouter()
const isLoading = ref(true)
const errorMessage = ref('')

const dashboardData = ref({
  total_students: 0,
  students_by_grade: {},
  students_summary: 'Memuat data...',
  total_teachers: 0,
  teachers_summary: 'Memuat data...',
  total_classes: 0,
  classes_summary: 'Memuat data...',
  total_subjects: 0,
  total_departments: 0,
  active_academic_year: null,
  active_semester: null,
  classes: [],
  system_status: {
    database: 'SQLite 3 (WAL Dual-Pool)',
    backend: 'Go Chi v5',
    server_status: 'Optimal 100%',
    jwt_status: 'Aktif (HMAC-SHA256)'
  }
})

const fetchDashboardStats = async () => {
  isLoading.value = true
  errorMessage.value = ''
  try {
    const res = await dashboardApi.getAdminStats()
    if (res.data?.data) {
      dashboardData.value = res.data.data
    }
  } catch (err) {
    console.error('Gagal memuat statistik dasbor:', err)
    errorMessage.value = err.response?.data?.message || 'Gagal menghubungi server untuk memuat data dasbor.'
  } finally {
    isLoading.value = false
  }
}

const stats = computed(() => [
  {
    title: 'Total Siswa Aktif',
    value: `${dashboardData.value.total_students} Siswa Terdaftar`,
    change: dashboardData.value.students_summary || 'Kelas VII s/d IX',
    icon: GraduationCap,
    to: '/admin/users'
  },
  {
    title: 'Tenaga Pendidik (Guru)',
    value: `${dashboardData.value.total_teachers} Guru Terdata`,
    change: dashboardData.value.teachers_summary || 'Guru Mata Pelajaran & Staf',
    icon: Users,
    to: '/admin/users'
  },
  {
    title: 'Rombongan Belajar',
    value: `${dashboardData.value.total_classes} Rombel Aktif`,
    change: dashboardData.value.classes_summary || 'Rombel',
    icon: Layers,
    to: '/admin/classes'
  },
  {
    title: 'Tahun Ajaran & Semester',
    value: dashboardData.value.active_academic_year?.name ? `T.A. ${dashboardData.value.active_academic_year.name}` : 'T.A. Belum Diatur',
    change: dashboardData.value.active_semester?.name ? `Semester ${dashboardData.value.active_semester.name} (Aktif)` : 'Semester Non-Aktif',
    icon: Calendar,
    to: '/admin/classes'
  }
])

onMounted(() => {
  fetchDashboardStats()
})
</script>

<template>
  <AdminLayout>
    <div class="space-y-6">

      <!-- Header Section -->
      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pb-2 border-b border-brand-border">
        <div>
          <h2 class="text-xl font-bold text-brand-dark">Dasbor Administrator</h2>
          <p class="text-xs text-brand-muted mt-0.5">
            Ringkasan data operasional akademik, kesiswaan, tenaga pendidik, dan infrastruktur sistem.
          </p>
        </div>
      </div>

      <!-- Error Alert -->
      <div v-if="errorMessage" class="p-4 rounded-lg bg-red-50 border border-red-200 text-xs text-red-800 flex items-center justify-between">
        <div class="flex items-center gap-2">
          <AlertCircle class="w-4 h-4 text-red-600 shrink-0" />
          <span>{{ errorMessage }}</span>
        </div>
        <button 
          @click="fetchDashboardStats" 
          class="font-semibold underline hover:text-red-900 cursor-pointer"
        >
          Coba Lagi
        </button>
      </div>

      <!-- KPI Stats Grid -->
      <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
        <div 
          v-for="stat in stats" 
          :key="stat.title"
          @click="router.push(stat.to)"
          class="bg-brand-surface rounded-lg p-4 border border-brand-border flex flex-col justify-between shadow-xs hover:border-brand-primary/50 transition-colors cursor-pointer group"
        >
          <div class="flex items-center justify-between">
            <span class="text-xs font-medium text-brand-muted">{{ stat.title }}</span>
            <div class="w-8 h-8 rounded-md bg-brand-cream flex items-center justify-center text-brand-primary group-hover:bg-brand-primary group-hover:text-white transition-colors">
              <component :is="stat.icon" class="w-4 h-4" />
            </div>
          </div>
          <div class="mt-3">
            <div v-if="isLoading" class="h-6 bg-brand-cream/80 animate-pulse rounded w-28 mb-1"></div>
            <div v-else class="text-lg font-bold text-brand-dark group-hover:text-brand-primary transition-colors">
              {{ stat.value }}
            </div>

            <div class="text-[11px] text-brand-muted mt-0.5 flex items-center gap-1 truncate">
              <span class="w-1.5 h-1.5 rounded-full bg-brand-primary shrink-0"></span>
              <span class="truncate">{{ stat.change }}</span>
            </div>
          </div>
        </div>
      </div>

      <!-- Main Content Split: Rombel Overview & System Status -->
      <div class="grid grid-cols-1 lg:grid-cols-12 gap-6">
        
        <!-- Left Column: Rombongan Belajar -->
        <div class="lg:col-span-8 bg-brand-surface rounded-lg border border-brand-border overflow-hidden shadow-xs flex flex-col justify-between min-w-0">
          <div>
            <div class="px-5 py-4 border-b border-brand-border flex flex-col sm:flex-row sm:items-center justify-between gap-2 bg-brand-cream/20">
              <div>
                <h3 class="text-sm font-bold text-brand-dark">Daftar Rombongan Belajar (Rombel)</h3>
                <p class="text-xs text-brand-muted mt-0.5">
                  Tahun Ajaran {{ dashboardData.active_academic_year?.name || '-' }} Semester {{ dashboardData.active_semester?.name || '-' }}
                </p>
              </div>
              <div class="flex items-center gap-2">
                <span class="text-[11px] font-semibold px-2 py-0.5 rounded bg-brand-sand/60 text-brand-dark">
                  {{ dashboardData.total_classes }} Rombel Aktif
                </span>
              </div>
            </div>

            <div class="overflow-x-auto w-full">
              <table class="w-full text-left border-collapse text-xs min-w-[600px]">
                <thead>
                  <tr class="border-b border-brand-border bg-brand-cream/40 text-[11px] font-bold text-brand-muted uppercase whitespace-nowrap">
                    <th class="py-2.5 px-4">Kode</th>
                    <th class="py-2.5 px-4">Nama Kelas</th>
                    <th class="py-2.5 px-4">Program</th>
                    <th class="py-2.5 px-4">Wali Kelas</th>
                    <th class="py-2.5 px-4 text-right">Siswa / Kuota</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-brand-border">
                  <tr v-if="isLoading" v-for="i in 3" :key="i" class="animate-pulse">
                    <td class="py-3 px-4"><div class="h-4 bg-brand-cream rounded w-12"></div></td>
                    <td class="py-3 px-4"><div class="h-4 bg-brand-cream rounded w-24"></div></td>
                    <td class="py-3 px-4"><div class="h-4 bg-brand-cream rounded w-32"></div></td>
                    <td class="py-3 px-4"><div class="h-4 bg-brand-cream rounded w-28"></div></td>
                    <td class="py-3 px-4 text-right"><div class="h-4 bg-brand-cream rounded w-16 ml-auto"></div></td>
                  </tr>
                  <tr 
                    v-else-if="dashboardData.classes.length > 0" 
                    v-for="cls in dashboardData.classes" 
                    :key="cls.id" 
                    class="hover:bg-brand-cream/30 transition-colors whitespace-nowrap"
                  >
                    <td class="py-3 px-4 font-bold text-brand-primary font-mono">{{ cls.code }}</td>
                    <td class="py-3 px-4 font-semibold text-brand-dark">Kelas {{ cls.name }}</td>
                    <td class="py-3 px-4">
                      <span class="px-2 py-0.5 rounded text-[10px] font-semibold bg-white border border-brand-border text-brand-dark">
                        {{ cls.department_name || 'Program Reguler' }}
                      </span>
                    </td>
                    <td class="py-3 px-4 text-brand-dark">
                      {{ cls.homeroom_teacher }}
                    </td>
                    <td class="py-3 px-4 text-right font-medium">
                      <span :class="cls.student_count > 0 ? 'text-brand-primary font-bold' : 'text-brand-muted'">
                        {{ cls.student_count }}
                      </span>
                      <span class="text-brand-muted"> / {{ cls.capacity }} Siswa</span>
                    </td>
                  </tr>
                  <tr v-else>
                    <td colspan="5" class="py-6 text-center text-brand-muted text-xs">
                      Belum ada rombongan belajar yang terdaftar pada semester aktif.
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>

          <div class="px-5 py-3 border-t border-brand-border bg-brand-cream/10 flex items-center justify-between text-xs text-brand-muted">
            <span>Total Siswa Terdaftar di Rombel: <strong>{{ dashboardData.total_students }} Siswa</strong></span>
            <router-link to="/admin/classes" class="font-semibold text-brand-primary hover:underline">
              Lihat Detail Lengkap Rombel &rarr;
            </router-link>
          </div>
        </div>

        <!-- Right Column: Quick Actions, Security & System Environment -->
        <div class="lg:col-span-4 space-y-4">

          <!-- Quick Navigation Actions -->
          <div class="bg-brand-surface rounded-lg p-5 border border-brand-border space-y-3 shadow-xs">
            <h3 class="text-sm font-bold text-brand-dark">Aksi Cepat Pengelolaan</h3>
            <div class="grid grid-cols-1 gap-2 text-xs">
              <router-link 
                to="/admin/users" 
                class="flex items-center justify-between p-2.5 rounded-md border border-brand-border bg-white hover:bg-brand-cream/50 transition-colors group cursor-pointer"
              >
                <div class="flex items-center gap-2">
                  <UserPlus class="w-4 h-4 text-brand-primary" />
                  <span class="font-semibold text-brand-dark">Kelola Pengguna (Siswa & Guru)</span>
                </div>
                <ArrowRight class="w-3.5 h-3.5 text-brand-muted group-hover:text-brand-primary transition-colors" />
              </router-link>

              <router-link 
                to="/admin/classes" 
                class="flex items-center justify-between p-2.5 rounded-md border border-brand-border bg-white hover:bg-brand-cream/50 transition-colors group cursor-pointer"
              >
                <div class="flex items-center gap-2">
                  <GraduationCap class="w-4 h-4 text-brand-primary" />
                  <span class="font-semibold text-brand-dark">Rombongan Belajar (Rombel)</span>
                </div>
                <ArrowRight class="w-3.5 h-3.5 text-brand-muted group-hover:text-brand-primary transition-colors" />
              </router-link>

              <router-link 
                to="/admin/subjects" 
                class="flex items-center justify-between p-2.5 rounded-md border border-brand-border bg-white hover:bg-brand-cream/50 transition-colors group cursor-pointer"
              >
                <div class="flex items-center gap-2">
                  <BookOpen class="w-4 h-4 text-brand-goldDark" />
                  <span class="font-semibold text-brand-dark">Master Mata Pelajaran</span>
                </div>
                <ArrowRight class="w-3.5 h-3.5 text-brand-muted group-hover:text-brand-goldDark transition-colors" />
              </router-link>
            </div>
          </div>

          <!-- Security & RBAC Status -->
          <div class="bg-brand-surface rounded-lg p-5 border border-brand-border space-y-3 shadow-xs">
            <h3 class="text-sm font-bold text-brand-dark">Keamanan & RBAC</h3>
            
            <div class="space-y-2.5">
              <div class="flex items-start gap-2.5 p-2.5 rounded-md bg-brand-cream/60 border border-brand-border text-xs">
                <CheckCircle2 class="w-4 h-4 text-emerald-600 shrink-0 mt-0.5" />
                <div>
                  <p class="font-bold text-brand-dark">Token JWT 24 Jam</p>
                  <p class="text-[11px] text-brand-muted">Autentikasi terenkripsi dengan HMAC-SHA256.</p>
                </div>
              </div>

              <div class="flex items-start gap-2.5 p-2.5 rounded-md bg-brand-cream/60 border border-brand-border text-xs">
                <CheckCircle2 class="w-4 h-4 text-emerald-600 shrink-0 mt-0.5" />
                <div>
                  <p class="font-bold text-brand-dark">Bcrypt Password Hash</p>
                  <p class="text-[11px] text-brand-muted">Cost factor 12 melindungi seluruh kredensial akun.</p>
                </div>
              </div>

              <div class="flex items-start gap-2.5 p-2.5 rounded-md bg-brand-cream/60 border border-brand-border text-xs">
                <CheckCircle2 class="w-4 h-4 text-emerald-600 shrink-0 mt-0.5" />
                <div>
                  <p class="font-bold text-brand-dark">Integritas Basis Data Relasional</p>
                  <p class="text-[11px] text-brand-muted">Foreign key cascade & set null mencegah inkonsistensi data.</p>
                </div>
              </div>
            </div>
          </div>

          <!-- System Environment -->
          <div class="bg-brand-surface rounded-lg p-5 border border-brand-border text-xs space-y-2 shadow-xs">
            <span class="text-[10px] font-bold uppercase text-brand-muted tracking-wider">Lingkungan Sistem</span>
            <div class="flex justify-between py-1 border-b border-brand-border">
              <span class="text-brand-muted">Backend Engine</span>
              <span class="font-bold text-brand-dark">{{ dashboardData.system_status.backend }}</span>
            </div>
            <div class="flex justify-between py-1 border-b border-brand-border">
              <span class="text-brand-muted">Database Server</span>
              <span class="font-bold text-brand-dark">{{ dashboardData.system_status.database }}</span>
            </div>
            <div class="flex justify-between py-1 border-b border-brand-border">
              <span class="text-brand-muted">Frontend Client</span>
              <span class="font-bold text-brand-dark">Vue 3 + Vite</span>
            </div>
            <div class="flex justify-between py-1">
              <span class="text-brand-muted">Status Layanan</span>
              <span class="font-bold text-emerald-700">{{ dashboardData.system_status.server_status }}</span>
            </div>
          </div>

        </div>

      </div>
    </div>
  </AdminLayout>
</template>

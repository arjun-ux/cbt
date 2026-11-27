<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useToastStore } from '@/stores/toast'
import { dashboardApi } from '@/api/dashboard'
import { examCenterApi } from '@/api/examCenter'
import StudentLayout from '@/layouts/StudentLayout.vue'
import {
  Laptop,
  CalendarCheck,
  Award,
  Sparkles,
  RefreshCw
} from 'lucide-vue-next'

import StudentExamsPanel from './components/StudentExamsPanel.vue'

const router = useRouter()
const authStore = useAuthStore()
const toastStore = useToastStore()

const isLoading = ref(true)
const studentStats = ref(null)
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

onMounted(() => {
  fetchStudentStats()
  fetchExamsBadge()
})
</script>

<template>
  <StudentLayout :studentStats="studentStats">
    <div class="max-w-4xl mx-auto space-y-5">

      <!-- 1. HEADER IDENTITAS SISWA -->
      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 pb-4 border-b border-brand-border">
        <div class="flex items-center gap-3.5">
          <!-- Avatar Inisial Siswa -->
          <div class="w-11 h-11 rounded-full bg-brand-primary text-white flex items-center justify-center font-bold text-sm shadow-2xs shrink-0">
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
          <div class="text-[11px] text-brand-muted font-medium">CBT Exam Center &bull; Semester Ganjil</div>
          <div class="font-bold text-brand-dark mt-0.5">
            {{ formatExamDate(getLocalTodayString()) }}
          </div>
        </div>
      </div>

      <!-- 2. KONTEN UTAMA: PANEL UJIAN CBT SISWA -->
      <div class="pt-1">
        <StudentExamsPanel />
      </div>

    </div>
  </StudentLayout>
</template>

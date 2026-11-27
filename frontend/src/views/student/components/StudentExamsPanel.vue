<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useToastStore } from '@/stores/toast'
import { examCenterApi } from '@/api/examCenter'
import BaseModal from '@/components/common/BaseModal.vue'
import {
  Laptop,
  Clock,
  KeyRound,
  CheckCircle2,
  RefreshCw,
  AlertCircle,
  CalendarCheck,
  Timer,
  X
} from 'lucide-vue-next'

const emit = defineEmits(['close'])

const router = useRouter()
const toastStore = useToastStore()

const isLoading = ref(true)
const activeExams = ref([])

// State Modal Token Siswa
const showTokenModal = ref(false)
const selectedExam = ref(null)
const inputToken = ref('')
const isVerifyingToken = ref(false)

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

const todayExams = computed(() => {
  const localToday = getLocalTodayString()
  return (activeExams.value || []).filter(exam => {
    const examDate = exam.exam_date?.includes('T') ? exam.exam_date.split('T')[0] : exam.exam_date
    return examDate === localToday
  })
})

const getAttemptStatusBadgeClass = (exam) => {
  if (exam.attempt_status === 'submitted') {
    return 'bg-blue-100 text-blue-800'
  }
  if (exam.attempt_status === 'in_progress') {
    return 'bg-emerald-100 text-emerald-800'
  }
  if (exam.is_eligible_now) {
    return 'bg-emerald-100 text-emerald-800'
  }
  return 'bg-stone-100 text-stone-700'
}

const getAttemptStatusLabel = (exam) => {
  if (exam.attempt_status === 'submitted') {
    return 'Selesai Dikumpulkan'
  }
  if (exam.attempt_status === 'in_progress') {
    return 'Sedang Berlangsung'
  }
  if (exam.is_eligible_now) {
    return 'Siap Dikerjakan'
  }
  return 'Belum Mulai'
}

const fetchActiveExams = async () => {
  isLoading.value = true
  try {
    const res = await examCenterApi.getStudentActiveExams()
    activeExams.value = res.data?.data || []
  } catch (err) {
    console.error('Gagal mengambil jadwal ujian aktif:', err)
  } finally {
    isLoading.value = false
  }
}

const openTokenModal = (exam) => {
  selectedExam.value = exam
  inputToken.value = ''
  showTokenModal.value = true
}

const handleStartOrResumeExam = async (exam) => {
  if (exam.attempt_status === 'in_progress' && exam.attempt_id) {
    if (!document.fullscreenElement) {
      try {
        await document.documentElement.requestFullscreen()
      } catch (err) {
        console.warn('Pemicuan fullscreen dilewati/gagal:', err)
      }
    }
    router.push({ name: 'student-exam-workspace', params: { attemptId: exam.attempt_id } })
    return
  }
  openTokenModal(exam)
}

const handleVerifyAndEnterExam = async () => {
  if (!inputToken.value.trim()) {
    toastStore.warning('Token Wajib Diisi', 'Masukkan 6 karakter token yang diberikan oleh pengawas ruangan.')
    return
  }

  isVerifyingToken.value = true
  try {
    const res = await examCenterApi.enterExamWithToken(selectedExam.value.schedule_id, {
      room_token: inputToken.value.trim().toUpperCase()
    })

    const attempt = res.data?.data

    if (!document.fullscreenElement) {
      try {
        await document.documentElement.requestFullscreen()
      } catch (err) {
        console.warn('Pemicuan fullscreen dilewati/gagal:', err)
      }
    }

    toastStore.success(
      'Token Terverifikasi',
      `Sesi pengerjaan aktif (Sisa waktu: ${Math.round(attempt.remaining_seconds / 60)} menit). Selamat mengerjakan!`
    )
    showTokenModal.value = false
    router.push({ name: 'student-exam-workspace', params: { attemptId: attempt.attempt_id } })
  } catch (err) {
    console.error('Gagal verifikasi token ujian:', err)
    toastStore.error('Verifikasi Gagal', err.response?.data?.message || 'Token ruangan tidak cocok atau waktu sesi belum dibuka.')
  } finally {
    isVerifyingToken.value = false
  }
}

onMounted(() => {
  fetchActiveExams()
})
</script>

<template>
  <div class="bg-brand-surface rounded-2xl border border-brand-border p-5 sm:p-6 shadow-xs space-y-5">
    <!-- Header Panel -->
    <div class="flex items-center justify-between pb-3 border-b border-brand-border">
      <div class="flex items-center gap-2.5">
        <div class="w-8 h-8 rounded-lg bg-emerald-50 text-emerald-700 border border-emerald-200 flex items-center justify-center">
          <Laptop class="w-4 h-4" />
        </div>
        <div>
          <h3 class="text-sm font-bold text-brand-dark">Ujian Berbasis Komputer (CBT)</h3>
          <p class="text-[11px] text-brand-muted">Jadwal pengerjaan evaluasi dan asesmen sumatif resmi</p>
        </div>
      </div>

      <div class="flex items-center gap-2">
        <button
          type="button"
          @click="fetchActiveExams"
          :disabled="isLoading"
          class="p-1.5 rounded-md hover:bg-brand-cream border border-brand-border text-brand-muted hover:text-brand-dark transition-colors cursor-pointer"
          title="Segarkan Jadwal Ujian"
        >
          <RefreshCw class="w-3.5 h-3.5" :class="{ 'animate-spin': isLoading }" />
        </button>
        <button
          type="button"
          @click="emit('close')"
          class="p-1.5 rounded-md hover:bg-brand-cream border border-brand-border text-brand-muted hover:text-brand-dark transition-colors cursor-pointer"
          title="Tutup Panel"
        >
          <X class="w-3.5 h-3.5" />
        </button>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="p-8 text-center text-xs text-brand-muted">
      Memuat jadwal ujian aktif...
    </div>

    <!-- Konten Ujian Hari Ini -->
    <div v-else-if="todayExams && todayExams.length > 0" class="space-y-3">
      <div
        v-for="exam in todayExams"
        :key="exam.schedule_id"
        class="bg-brand-surface rounded-xl border p-4 sm:p-5 shadow-xs transition-all flex flex-col sm:flex-row sm:items-center justify-between gap-4"
        :class="exam.attempt_status === 'submitted'
          ? 'border-blue-200 bg-blue-50/15'
          : (exam.is_eligible_now || exam.attempt_status === 'in_progress')
          ? 'border-emerald-600/70 bg-emerald-50/20 ring-1 ring-emerald-600/30'
          : 'border-brand-border'"
      >
        <!-- Detail Ujian -->
        <div class="space-y-2 flex-1 min-w-0">
          <div class="flex flex-wrap items-center gap-2">
            <span class="text-sm font-bold text-brand-dark leading-snug">
              {{ exam.subject_name }}
            </span>
            <span class="text-[10px] font-medium px-2 py-0.5 rounded bg-brand-cream border border-brand-border text-brand-muted truncate max-w-[200px]">
              {{ exam.event_title }}
            </span>
            <span
              class="text-[10px] font-bold px-2 py-0.5 rounded-full uppercase"
              :class="getAttemptStatusBadgeClass(exam)"
            >
              {{ getAttemptStatusLabel(exam) }}
            </span>
          </div>

          <!-- Baris Informasi: Jam Sesi, Durasi, Ruangan, Sesi & Meja -->
          <div class="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-brand-muted">
            <span class="inline-flex items-center gap-1 font-semibold text-brand-dark">
              <Clock class="w-3.5 h-3.5 text-brand-muted shrink-0" />
              <span>{{ exam.start_time }} - {{ exam.end_time }} WIB</span>
            </span>
            <span class="text-brand-border">&bull;</span>
            <span class="inline-flex items-center gap-1 font-medium text-brand-dark">
              <Timer class="w-3.5 h-3.5 text-brand-muted shrink-0" />
              <span>Durasi {{ exam.duration_minutes }} Menit</span>
            </span>
            <span class="text-brand-border">&bull;</span>
            <span>{{ exam.room_name }} ({{ exam.session_name }})</span>
            <span class="text-brand-border">&bull;</span>
            <span class="font-bold text-brand-dark">Meja #{{ exam.seat_number }}</span>
            <span v-if="exam.total_questions > 0" class="text-brand-border">&bull;</span>
            <span v-if="exam.total_questions > 0">{{ exam.total_questions }} Butir Soal</span>
          </div>
        </div>

        <!-- Sisi Kanan: Aksi & Catatan Kelayakan Masuk -->
        <div class="flex items-center sm:justify-end gap-3 shrink-0 pt-2 sm:pt-0 border-t sm:border-t-0 border-brand-border/60">
          <div v-if="!exam.is_eligible_now && exam.attempt_status !== 'submitted'" class="text-[11px] text-amber-800 flex items-center gap-1.5 max-w-[200px] leading-tight">
            <AlertCircle class="w-3.5 h-3.5 text-amber-600 shrink-0" />
            <span>{{ exam.eligibility_reason || 'Di luar jadwal sesi Anda' }}</span>
          </div>

          <div v-else-if="exam.attempt_status === 'submitted'" class="text-xs font-semibold text-blue-800 flex items-center gap-1.5">
            <CheckCircle2 class="w-4 h-4 text-blue-600 shrink-0" />
            <span>Terkumpul</span>
          </div>

          <button
            v-if="exam.attempt_status !== 'submitted'"
            @click="handleStartOrResumeExam(exam)"
            :disabled="!exam.is_eligible_now"
            class="inline-flex items-center gap-1.5 px-3.5 py-2 text-xs font-semibold rounded-lg text-white transition-colors cursor-pointer disabled:opacity-40 disabled:cursor-not-allowed shadow-xs shrink-0"
            :class="(exam.is_eligible_now || exam.attempt_status === 'in_progress') ? 'bg-emerald-700 hover:bg-emerald-800' : 'bg-stone-500'"
          >
            <KeyRound class="w-3.5 h-3.5" />
            <span>{{ exam.attempt_status === 'in_progress' ? 'Lanjutkan Ujian' : 'Mulai Ujian' }}</span>
          </button>
        </div>
      </div>
    </div>

    <!-- Empty State Ujian Kosong -->
    <div v-else class="bg-brand-cream/30 rounded-xl p-6 border border-brand-border text-center space-y-2">
      <div class="w-10 h-10 rounded-full bg-brand-cream border border-brand-border flex items-center justify-center mx-auto text-brand-muted">
        <CalendarCheck class="w-5 h-5 text-emerald-700" />
      </div>
      <h4 class="text-xs font-bold text-brand-dark">Tidak Ada Jadwal Ujian Hari Ini</h4>
      <p class="text-[11px] text-brand-muted max-w-sm mx-auto leading-relaxed">
        Tidak ada agenda ujian sekolah yang terjadwal untuk sesi hari ini ({{ formatExamDate(getLocalTodayString()) }}).
      </p>
    </div>

    <!-- Modal Token Pengawas -->
    <BaseModal
      :isOpen="showTokenModal"
      title="Verifikasi Token Masuk Ujian"
      @close="showTokenModal = false"
    >
      <div class="space-y-4 text-xs">
        <div class="p-3.5 rounded-md bg-brand-cream border border-brand-border space-y-1 text-center">
          <span class="text-[10px] text-brand-muted uppercase tracking-wider font-semibold">Ujian yang Ditempuh:</span>
          <div class="text-sm font-black text-brand-dark">{{ selectedExam?.subject_name }}</div>
          <div class="text-[11px] text-brand-muted">
            {{ selectedExam?.room_name }} - {{ selectedExam?.session_name }} | Meja #{{ selectedExam?.seat_number }}
          </div>
        </div>

        <div class="space-y-2">
          <label class="block font-semibold text-brand-dark text-center">
            Masukkan 6 Karakter Token dari Pengawas Ruangan:
          </label>
          <input
            v-model="inputToken"
            type="text"
            maxlength="6"
            placeholder="Contoh: AB12CD"
            class="w-full py-3 text-center text-2xl font-mono font-black tracking-widest uppercase rounded-md bg-brand-cream border-2 border-stone-700 focus:outline-none focus:border-brand-primary text-brand-dark"
            autofocus
            @keyup.enter="handleVerifyAndEnterExam"
          />
          <p class="text-[10px] text-stone-500 text-center">
            Minta token ruangan kepada guru pengawas yang sedang bertugas di laboratorium Anda.
          </p>
        </div>
      </div>

      <template #footer>
        <div class="flex items-center justify-end gap-2">
          <button
            @click="showTokenModal = false"
            class="px-3.5 py-2 text-xs font-semibold rounded-md border border-brand-border text-brand-dark hover:bg-brand-cream cursor-pointer"
          >
            Batal
          </button>
          <button
            @click="handleVerifyAndEnterExam"
            :disabled="isVerifyingToken || !inputToken.trim()"
            class="inline-flex items-center gap-1.5 px-4 py-2 text-xs font-semibold rounded-md bg-emerald-700 text-white hover:bg-emerald-800 transition-colors cursor-pointer disabled:opacity-50"
          >
            <RefreshCw v-if="isVerifyingToken" class="w-3.5 h-3.5 animate-spin" />
            <span>{{ isVerifyingToken ? 'Memvalidasi...' : 'Mulai Kerjakan Ujian' }}</span>
          </button>
        </div>
      </template>
    </BaseModal>
  </div>
</template>

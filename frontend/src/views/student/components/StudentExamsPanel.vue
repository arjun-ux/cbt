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
  X,
  History,
  Lock
} from 'lucide-vue-next'

const emit = defineEmits(['close'])

const router = useRouter()
const toastStore = useToastStore()

const isLoading = ref(true)
const activeExams = ref([])
const activeTab = ref('today') // 'today' | 'history'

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

const historyExams = computed(() => {
  const localToday = getLocalTodayString()
  return (activeExams.value || []).filter(exam => {
    const examDate = exam.exam_date?.includes('T') ? exam.exam_date.split('T')[0] : exam.exam_date
    const isSubmitted = exam.attempt_status === 'submitted'
    const isClosed = exam.schedule_status === 'completed' || exam.room_status === 'completed'
    const isPast = examDate < localToday
    return isSubmitted || isClosed || isPast
  })
})

const displayedExams = computed(() => {
  return activeTab.value === 'today' ? todayExams.value : historyExams.value
})

const getAttemptStatusBadgeClass = (exam) => {
  if (exam.attempt_status === 'submitted') {
    return 'bg-blue-100 text-blue-800 border border-blue-200'
  }
  if (exam.attempt_status === 'disqualified' || exam.attempt_status === 'terminated') {
    return 'bg-red-100 text-red-800 border border-red-200'
  }
  if (exam.attempt_status === 'locked_disconnect') {
    return 'bg-red-100 text-red-800 border border-red-300'
  }
  if (exam.schedule_status === 'completed' || exam.room_status === 'completed') {
    return 'bg-slate-100 text-slate-700 border border-slate-300'
  }
  if (exam.attempt_status === 'in_progress') {
    return 'bg-emerald-100 text-emerald-800 border border-emerald-300 animate-pulse'
  }
  if (exam.is_eligible_now) {
    return 'bg-emerald-100 text-emerald-800 border border-emerald-200'
  }
  return 'bg-stone-100 text-stone-700 border border-stone-200'
}

const getAttemptStatusLabel = (exam) => {
  if (exam.attempt_status === 'submitted') {
    return 'Selesai Dikumpulkan'
  }
  if (exam.attempt_status === 'disqualified' || exam.attempt_status === 'terminated') {
    return 'Didiskualifikasi'
  }
  if (exam.attempt_status === 'locked_disconnect') {
    return 'Terkunci'
  }
  if (exam.schedule_status === 'completed' || exam.room_status === 'completed') {
    return 'Selesai / Ditutup Pengawas'
  }
  if (exam.attempt_status === 'in_progress') {
    return 'Sedang Berlangsung'
  }
  if (exam.is_eligible_now) {
    return 'Siap Dikerjakan'
  }
  return 'Belum Mulai'
}

const enforceUnexpectedWorkspaceExitLocks = async (exams) => {
  for (const exam of exams) {
    if (!exam.attempt_id) continue
    const markerKey = `cbt_exam_workspace_open_${exam.attempt_id}`
    let hasActiveMarker = false
    try {
      hasActiveMarker = !!localStorage.getItem(markerKey)
    } catch {}
    if (!hasActiveMarker) continue

    const isClosed = exam.schedule_status === 'completed' || exam.room_status === 'completed'
    if (exam.attempt_status === 'in_progress' && !isClosed) {
      let nextViolations = 2
      try {
        const stored = parseInt(localStorage.getItem(`cbt_exam_violations_${exam.attempt_id}`) || '0', 10) || 0
        nextViolations = Math.max(stored + 1, 2)
        localStorage.setItem(`cbt_exam_violations_${exam.attempt_id}`, String(nextViolations))
      } catch {}

      try {
        await examCenterApi.reportExamViolationLock(exam.attempt_id, {
          violation_count: nextViolations,
          reason: 'Terdeteksi meninggalkan halaman ujian dan membuka halaman dashboard/tab lain saat ujian berlangsung.',
          remaining_seconds: 0
        })
        exam.attempt_status = 'locked_disconnect'
        exam.is_eligible_now = false
        exam.eligibility_reason = 'Sesi ujian Anda terkunci karena keluar dari halaman ujian. Hubungi pengawas untuk membuka kunci'
        try {
          localStorage.removeItem(markerKey)
        } catch {}
        toastStore.error(
          'Sesi Ujian Terkunci',
          `Ujian ${exam.subject_name} dikunci otomatis karena keluar dari halaman ujian. Hubungi pengawas ruangan untuk membuka kunci.`
        )
      } catch (err) {
        console.warn('Gagal mengunci sesi yang ditinggalkan dari dashboard:', err)
      }
    } else {
      // Sudah terkunci/selesai di server: bersihkan penanda agar setelah pengawas membuka kunci bisa lanjut normal
      try {
        localStorage.removeItem(markerKey)
      } catch {}
    }
  }
}

const fetchActiveExams = async () => {
  isLoading.value = true
  try {
    const res = await examCenterApi.getStudentActiveExams()
    const list = res.data?.data || []
    await enforceUnexpectedWorkspaceExitLocks(list)
    activeExams.value = list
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
  if (exam.attempt_status === 'locked_disconnect' && exam.attempt_id) {
    router.replace({ name: 'student-exam-workspace', params: { attemptId: exam.attempt_id } })
    return
  }
  if (exam.attempt_status === 'in_progress' && exam.attempt_id) {
    if (!document.fullscreenElement) {
      try {
        await document.documentElement.requestFullscreen()
      } catch (err) {
        console.warn('Pemicuan fullscreen dilewati/gagal:', err)
      }
    }
    router.replace({ name: 'student-exam-workspace', params: { attemptId: exam.attempt_id } })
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
    router.replace({ name: 'student-exam-workspace', params: { attemptId: attempt.attempt_id } })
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

    <!-- Tab Toggle: Jadwal Hari Ini vs Riwayat Ujian Selesai -->
    <div class="flex items-center gap-1.5 p-1 bg-brand-cream/60 rounded-xl border border-brand-border w-fit">
      <button
        type="button"
        @click="activeTab = 'today'"
        class="inline-flex items-center gap-1.5 px-3 py-1.5 text-xs font-semibold rounded-lg transition-all cursor-pointer"
        :class="activeTab === 'today'
          ? 'bg-white text-emerald-800 shadow-xs border border-brand-border/60'
          : 'text-brand-muted hover:text-brand-dark'"
      >
        <Laptop class="w-3.5 h-3.5" />
        <span>Ujian Hari Ini</span>
        <span class="px-1.5 py-0.2 text-[10px] rounded-full bg-emerald-100 text-emerald-800 font-bold">
          {{ todayExams.length }}
        </span>
      </button>

      <button
        type="button"
        @click="activeTab = 'history'"
        class="inline-flex items-center gap-1.5 px-3 py-1.5 text-xs font-semibold rounded-lg transition-all cursor-pointer"
        :class="activeTab === 'history'
          ? 'bg-white text-brand-dark shadow-xs border border-brand-border/60'
          : 'text-brand-muted hover:text-brand-dark'"
      >
        <History class="w-3.5 h-3.5" />
        <span>Riwayat Selesai</span>
        <span class="px-1.5 py-0.2 text-[10px] rounded-full bg-stone-200 text-stone-700 font-bold">
          {{ historyExams.length }}
        </span>
      </button>
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="p-8 text-center text-xs text-brand-muted">
      Memuat jadwal ujian CBT...
    </div>

    <!-- Konten Ujian (Displayed Exams) -->
    <div v-else-if="displayedExams && displayedExams.length > 0" class="space-y-3">
      <div
        v-for="exam in displayedExams"
        :key="exam.schedule_id"
        class="bg-brand-surface rounded-xl border p-4 sm:p-5 shadow-xs transition-all flex flex-col sm:flex-row sm:items-center justify-between gap-4"
        :class="exam.attempt_status === 'submitted'
          ? 'border-blue-200 bg-blue-50/15'
          : exam.attempt_status === 'locked_disconnect'
          ? 'border-red-300 bg-red-50/25'
          : (exam.schedule_status === 'completed' || exam.room_status === 'completed')
          ? 'border-stone-200 bg-stone-50/40 opacity-80'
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

          <!-- Baris Informasi: Tanggal, Jam Sesi, Durasi, Ruangan, Sesi & Meja -->
          <div class="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-brand-muted">
            <span class="inline-flex items-center gap-1 font-medium text-brand-dark">
              <CalendarCheck class="w-3.5 h-3.5 text-brand-muted shrink-0" />
              <span>{{ formatExamDate(exam.exam_date) }}</span>
            </span>
            <span class="text-brand-border">&bull;</span>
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
          <!-- Kondisi 1: Selesai Dikumpulkan -->
          <div v-if="exam.attempt_status === 'submitted'" class="text-xs font-semibold text-blue-800 flex items-center gap-1.5">
            <CheckCircle2 class="w-4 h-4 text-blue-600 shrink-0" />
            <span>Terkumpul</span>
          </div>

          <!-- Kondisi 2: Jadwal / Ruangan Selesai Ditutup Pengawas (Belum sempat ikut / selesai) -->
          <div v-else-if="exam.schedule_status === 'completed' || exam.room_status === 'completed'" class="flex items-center gap-2">
            <span class="text-[11px] text-stone-500 italic hidden sm:inline">Ditutup pengawas</span>
            <div class="inline-flex items-center gap-1.5 px-3 py-1.5 text-xs font-semibold rounded-lg bg-stone-100 text-stone-500 border border-stone-200 cursor-not-allowed">
              <Lock class="w-3.5 h-3.5" />
              <span>Sesi Ditutup</span>
            </div>
          </div>

          <!-- Kondisi 2b: Sesi Terkunci Pelanggaran / Keluar Paksa -->
          <div v-else-if="exam.attempt_status === 'locked_disconnect'" class="flex items-center gap-2">
            <span class="text-[11px] text-red-700 font-medium hidden sm:inline">Hubungi pengawas</span>
            <button
              @click="handleStartOrResumeExam(exam)"
              class="inline-flex items-center gap-1.5 px-3 py-1.5 text-xs font-semibold rounded-lg bg-red-600 hover:bg-red-700 text-white transition-colors cursor-pointer shadow-xs shrink-0"
              title="Buka layar status kunci untuk menunggu pembukaan dari pengawas"
            >
              <Lock class="w-3.5 h-3.5" />
              <span>Terkunci</span>
            </button>
          </div>

          <!-- Kondisi 3: Di Luar Jadwal / Belum Eligible -->
          <div v-else-if="!exam.is_eligible_now" class="text-[11px] text-amber-800 flex items-center gap-1.5 max-w-[200px] leading-tight">
            <AlertCircle class="w-3.5 h-3.5 text-amber-600 shrink-0" />
            <span>{{ exam.eligibility_reason || 'Di luar jadwal sesi Anda' }}</span>
          </div>

          <!-- Kondisi 4: Siap Mulai atau Lanjutkan -->
          <button
            v-else
            @click="handleStartOrResumeExam(exam)"
            class="inline-flex items-center gap-1.5 px-3.5 py-2 text-xs font-semibold rounded-lg text-white transition-colors cursor-pointer shadow-xs shrink-0 bg-emerald-700 hover:bg-emerald-800"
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
        <component :is="activeTab === 'today' ? CalendarCheck : History" class="w-5 h-5 text-emerald-700" />
      </div>
      <h4 class="text-xs font-bold text-brand-dark">
        {{ activeTab === 'today' ? 'Tidak Ada Jadwal Ujian Hari Ini' : 'Belum Ada Riwayat Ujian Selesai' }}
      </h4>
      <p class="text-[11px] text-brand-muted max-w-sm mx-auto leading-relaxed">
        {{ activeTab === 'today'
          ? `Tidak ada agenda ujian sekolah yang terjadwal untuk sesi hari ini (${formatExamDate(getLocalTodayString())}).`
          : 'Kartu ujian yang telah selesai dikerjakan atau resmi ditutup oleh pengawas akan diarsipkan di sini.'
        }}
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

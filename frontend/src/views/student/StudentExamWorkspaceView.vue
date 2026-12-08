<script setup>
import { ref, computed, onMounted, onUnmounted, nextTick } from 'vue'
import { useRoute, useRouter, onBeforeRouteLeave } from 'vue-router'
import { examCenterApi } from '@/api/examCenter'
import { useToastStore } from '@/stores/toast'
import { renderMathAndText } from '@/utils/mathRenderer'
import BaseModal from '@/components/common/BaseModal.vue'
import {
  Clock,
  ChevronLeft,
  ChevronRight,
  CheckCircle2,
  AlertTriangle,
  Wifi,
  WifiOff,
  Maximize2,
  Grid,
  Send,
  Flag,
  RotateCcw,
  ZoomIn,
  X,
  Volume2,
  ShieldAlert,
  Check,
  Info,
  Lock,
  RefreshCw
} from 'lucide-vue-next'

const route = useRoute()
const router = useRouter()
const toastStore = useToastStore()

const attemptId = computed(() => route.params.attemptId)

// State Data Lembar Ujian
const isLoadingSheet = ref(true)
const sheetData = ref(null)
const questions = ref([])
const currentQuestionIndex = ref(0)
const answersMap = ref({}) // { [question_id]: { question_id, question_type, selected_key, student_answer, is_doubtful, answered_at, dirty } }

// State Timer & Waktu (Zero-Write Math Timer)
const remainingSeconds = ref(0)
const deadlineAt = ref(null)
const timerInterval = ref(null)
const isTimeUp = ref(false)

// State Durasi Minimal
const startedAtTime = ref(null)
const minDurationMinutes = ref(0)
const minDurationRemainingSeconds = ref(0)
const minDurationInterval = ref(null)

// State Sinkronisasi & Jaringan
const isOnline = ref(navigator.onLine)
const syncStatus = ref('synced') // 'synced', 'syncing', 'dirty', 'offline', 'error'
const lastSyncedAt = ref(null)
const syncVersion = ref(0)
const debounceSyncTimer = ref(null)
const periodicSyncTimer = ref(null)
let syncRetryTimer = null
let syncConflictRetries = 0

// Grace WiFi: jangan langsung mengunci siswa saat koneksi sempat putus.
const OFFLINE_GRACE_MS = 12000
const offlineGraceSeconds = ref(0)
let offlineGraceTimer = null
let lockReportedToServer = false
let reportingLockToServer = false

// Pemulihan jawaban lokal setelah F5 / crash browser.
const showLocalRecoveryModal = ref(false)
const localRecoveryCount = ref(0)
let pendingLocalAnswers = {}

// State Keamanan Ujian (Auto-Fullscreen, Tab Switching, Pelanggaran)
const violationCount = ref(0)
const showTabViolationModal = ref(false)
const isFullscreen = ref(false)
const isWindowUnfocused = ref(false)
const isDisqualified = ref(false)
const disqualificationReason = ref('')

// State Hard Lockout Integritas Pelanggaran Ujian
const isHardLocked = ref(false)
const lockoutReason = ref('')
const warningCountdown = ref(3)
let warningCountdownTimer = null
let heartbeatLockTimer = null
let blurEscalationTimer = null

// State Tampilan & Aksesibilitas
const showPaletteDrawer = ref(false)
const fontSizeMode = ref('normal') // 'normal', 'large', 'xl'
const zoomedImage = ref(null)
const questionScrollContainer = ref(null)

// State Modal Selesai Ujian
const showFinishModal = ref(false)
const isFinishConfirmed = ref(false)
const isSubmittingFinish = ref(false)

// Kunci Cache LocalStorage
const storageKey = computed(() => `cbt_exam_answers_${attemptId.value}`)
const violationStorageKey = computed(() => `cbt_exam_violations_${attemptId.value}`)
const activeWorkspaceKey = computed(() => `cbt_exam_workspace_open_${attemptId.value}`)

let allowRouteLeave = false

const leaveWorkspaceOfficially = () => {
  allowRouteLeave = true
  clearBlurEscalation()
  clearOfflineGrace()
  try {
    localStorage.removeItem(activeWorkspaceKey.value)
  } catch {}
  exitFullscreenSafely()
  router.replace({ name: 'student-dashboard' })
}

// Soal yang sedang aktif
const currentQuestion = computed(() => {
  if (!questions.value || questions.value.length === 0) return null
  return questions.value[currentQuestionIndex.value] || null
})

// Jawaban untuk soal yang aktif
const currentAnswer = computed(() => {
  if (!currentQuestion.value) return null
  return answersMap.value[currentQuestion.value.id] || null
})

// Statistik Jawaban
const totalQuestions = computed(() => questions.value.length)

const answeredCount = computed(() => {
  let count = 0
  for (const q of questions.value) {
    const ans = answersMap.value[q.id]
    if (ans) {
      if (ans.question_type === 'multiple_choice' && ans.selected_key) count++
      else if (ans.question_type === 'essay' && ans.student_answer && ans.student_answer.trim()) count++
    }
  }
  return count
})

const doubtfulCount = computed(() => {
  let count = 0
  for (const q of questions.value) {
    const ans = answersMap.value[q.id]
    if (ans && ans.is_doubtful) count++
  }
  return count
})

const unansweredCount = computed(() => {
  return Math.max(0, totalQuestions.value - answeredCount.value)
})

const progressPercentage = computed(() => {
  if (totalQuestions.value === 0) return 0
  return Math.round((answeredCount.value / totalQuestions.value) * 100)
})

// Format Waktu Sisa (JJ:MM:DD atau MM:DD)
const formattedRemainingTime = computed(() => {
  const total = remainingSeconds.value
  if (total <= 0) return '00:00'
  const hours = Math.floor(total / 3600)
  const minutes = Math.floor((total % 3600) / 60)
  const seconds = total % 60

  const pad = (n) => String(n).padStart(2, '0')
  if (hours > 0) {
    return `${pad(hours)}:${pad(minutes)}:${pad(seconds)}`
  }
  return `${pad(minutes)}:${pad(seconds)}`
})

// Format Sisa Waktu Tunggu Durasi Minimal
const formattedMinWaitTime = computed(() => {
  const total = minDurationRemainingSeconds.value
  if (total <= 0) return '0 detik'
  const mins = Math.floor(total / 60)
  const secs = total % 60
  if (mins > 0) return `${mins} menit ${secs} detik`
  return `${secs} detik`
})

const canFinishExam = computed(() => {
  return minDurationRemainingSeconds.value <= 0
})

// Kelas Ukuran Teks Dinamis
const fontClass = computed(() => {
  if (fontSizeMode.value === 'xl') return 'text-xl leading-relaxed'
  if (fontSizeMode.value === 'large') return 'text-lg leading-relaxed'
  return 'text-base leading-normal'
})

// Warna Timer Berdasarkan Waktu
const timerBadgeClass = computed(() => {
  if (remainingSeconds.value <= 300) {
    return 'bg-red-50 text-red-700 border-red-300 ring-1 ring-red-400'
  }
  if (remainingSeconds.value <= 900) {
    return 'bg-amber-50 text-amber-800 border-amber-300'
  }
  return 'bg-slate-50 text-slate-800 border-slate-200'
})

const syncIndicatorText = computed(() => {
  if (!isOnline.value) return 'Lokal'
  if (syncStatus.value === 'synced') return 'Tersimpan'
  if (syncStatus.value === 'syncing') return 'Sinkron...'
  if (syncStatus.value === 'error') return 'Gagal Kirim'
  return 'Lokal'
})

const syncIndicatorTitle = computed(() => {
  if (!isOnline.value) {
    return offlineGraceSeconds.value > 0
      ? `Koneksi terputus. Toleransi ${offlineGraceSeconds.value} detik sebelum sesi ditandai terkunci; jawaban aman di perangkat.`
      : 'Koneksi terputus. Jawaban aman di perangkat lokal dan akan dikirim saat koneksi pulih.'
  }
  if (syncStatus.value === 'synced') {
    return lastSyncedAt.value
      ? `Tersimpan aman di server pukul ${lastSyncedAt.value.toLocaleTimeString('id-ID')}`
      : 'Tersimpan aman di server'
  }
  if (syncStatus.value === 'syncing') return 'Sedang mengirim jawaban ke server'
  if (syncStatus.value === 'error') return 'Pengiriman gagal. Sistem mencoba ulang otomatis; jawaban tetap aman di perangkat.'
  return 'Tersimpan di perangkat lokal, menunggu pengiriman ke server'
})

// ============================================================================
// 1. INISIALISASI & RESTORE DATA (HYBRID OFFLINE-FIRST)
// ============================================================================

const loadExamSheet = async () => {
  isLoadingSheet.value = true
  try {
    const res = await examCenterApi.getExamSheet(attemptId.value)
    const data = res.data?.data
    sheetData.value = data
    questions.value = data.questions || []
    deadlineAt.value = data.deadline_at
    minDurationMinutes.value = data.min_duration_minutes || 0
    syncVersion.value = data.sync_version || 1
    syncConflictRetries = 0

    // Pulihkan hitungan pelanggaran agar refresh (F5) tidak me-reset toleransi peringatan ke-1
    try {
      if (data.attempt_status === 'not_started' && !(data.violation_count > 0)) {
        localStorage.removeItem(violationStorageKey.value)
        violationCount.value = 0
      } else {
        const storedViolations = parseInt(localStorage.getItem(violationStorageKey.value) || '0', 10) || 0
        violationCount.value = Math.max(data.violation_count || 0, storedViolations)
        if (violationCount.value > 0) {
          localStorage.setItem(violationStorageKey.value, String(violationCount.value))
        }
      }
    } catch {
      violationCount.value = data.violation_count || 0
    }

    if (data.started_at) {
      startedAtTime.value = new Date(data.started_at)
    } else {
      startedAtTime.value = new Date()
    }

    // 1. Ambil jawaban tersimpan dari server
    const serverAnswers = data.saved_answers || []
    const mapped = {}
    for (const ans of serverAnswers) {
      mapped[ans.question_id] = {
        ...ans,
        dirty: false
      }
    }

    // 2. Bandingkan cache lokal dengan snapshot server. Jika ada jawaban lokal
    //    yang lebih baru, minta keputusan siswa sebelum menimpanya.
    const newerLocal = {}
    try {
      const cached = localStorage.getItem(storageKey.value)
      if (cached) {
        const parsed = JSON.parse(cached)
        for (const [qId, localAns] of Object.entries(parsed)) {
          if (localAns && localAns.answered_at) {
            const serverAns = mapped[qId]
            if (!serverAns || new Date(localAns.answered_at) > new Date(serverAns.answered_at || 0)) {
              newerLocal[qId] = localAns
            }
          }
        }
      }
    } catch (e) {
      console.warn('Gagal memuat cache lokal:', e)
    }

    pendingLocalAnswers = newerLocal
    localRecoveryCount.value = Object.keys(newerLocal).length
    showLocalRecoveryModal.value = localRecoveryCount.value > 0

    // Pastikan setiap butir soal memiliki entri data
    for (const q of questions.value) {
      if (!mapped[q.id]) {
        mapped[q.id] = {
          question_id: q.id,
          question_type: q.type,
          selected_key: '',
          selected_option_id: '',
          student_answer: '',
          is_doubtful: false,
          answered_at: '',
          dirty: false
        }
      }
    }

    answersMap.value = mapped
    // Jangan timpa cache lokal sebelum siswa memutuskan pemulihan jawaban.
    if (localRecoveryCount.value === 0) saveToLocalStorage()

    // Preload bertahap media stimulus (windowed 4 soal pertama) untuk efisiensi bandwidth
    preloadWindowMedia(0, 4)
    startTrickleBackgroundQueue()

    // Periksa apakah sesi pengerjaan terkunci dari server. Jika terkunci,
    // jawaban lokal langsung dipulihkan agar tidak tertahan di balik overlay kunci.
    if (data.attempt_status === 'locked_disconnect') {
      if (localRecoveryCount.value > 0) applyLocalRecovery()
      triggerHardLockout('Sesi pengerjaan Anda dalam kondisi terkunci karena pelanggaran disiplin ujian.')
    }

    initZeroWriteMathTimer()
    initMinDurationTracker()
    startPeriodicSync()

    // Tandai workspace sedang aktif agar akses dashboard/tab baru saat masih in_progress terdeteksi
    if (remainingSeconds.value > 0 && !isDisqualified.value) {
      try {
        localStorage.setItem(activeWorkspaceKey.value, String(Date.now()))
      } catch {}
    }
  } catch (err) {
    console.error('Gagal memuat lembar ujian:', err)
    const msg = err.response?.data?.message || 'Gagal memuat lembar soal ujian'
    toastStore.error('Akses Ujian Ditolak', msg)
    leaveWorkspaceOfficially()
  } finally {
    isLoadingSheet.value = false
  }
}

const saveToLocalStorage = () => {
  try {
    localStorage.setItem(storageKey.value, JSON.stringify(answersMap.value))
  } catch (e) {
    console.warn('Gagal menyimpan ke LocalStorage:', e)
  }
}

const applyLocalRecovery = async () => {
  let restored = 0
  for (const [qId, localAns] of Object.entries(pendingLocalAnswers)) {
    const serverAns = answersMap.value[qId]
    if (!serverAns || !serverAns.answered_at || new Date(localAns.answered_at) >= new Date(serverAns.answered_at)) {
      answersMap.value[qId] = { ...localAns, dirty: true }
      restored++
    }
  }
  pendingLocalAnswers = {}
  localRecoveryCount.value = 0
  showLocalRecoveryModal.value = false
  answersMap.value = { ...answersMap.value }
  saveToLocalStorage()

  if (restored > 0) {
    syncStatus.value = 'dirty'
    triggerDebouncedSync()
    toastStore.success(
      'Jawaban Lokal Dipulihkan',
      `${restored} jawaban dari perangkat ini lebih baru dan akan segera disinkronkan ke server.`
    )
  }
}

const discardLocalRecovery = () => {
  pendingLocalAnswers = {}
  localRecoveryCount.value = 0
  showLocalRecoveryModal.value = false
  saveToLocalStorage()
  toastStore.info('Menggunakan Data Server', 'Cache lokal lama dibuang. Lembar ujian sekarang mengikuti data terbaru di server.')
}

// ============================================================================
// 1b. OFFLINE MEDIA PRELOADER & ASSET CACHING (CACHE STORAGE & BROWSER CACHE)
// ============================================================================

const isPreloadingMedia = ref(false)
const preloadedMediaCount = ref(0)
const totalMediaCount = ref(0)

const resolveMediaUrl = (url) => {
  if (!url || typeof url !== 'string') return ''
  let clean = url.trim().replace(/\\/g, '/')
  if (clean.startsWith('http://') || clean.startsWith('https://') || clean.startsWith('data:') || clean.startsWith('blob:')) {
    return clean
  }
  if (!clean.startsWith('/')) {
    clean = '/' + clean
  }
  return clean
}

const isAudioMedia = (q) => {
  if (!q) return false
  if (q.media_type === 'audio') return true
  const url = q.media_url || ''
  return /\.(mp3|wav|ogg|m4a|aac)(\?.*)?$/i.test(url)
}

const hasMedia = (q) => {
  if (!q || !q.media_url || typeof q.media_url !== 'string') return false
  const clean = q.media_url.trim()
  if (!clean || clean === 'none' || clean === 'null') return false
  return true
}

const cachedUrlsSet = new Set()

const extractMediaUrlsFromQuestion = (q) => {
  if (!q) return []
  const urls = []
  const imgRegex = /!\[.*?\]\((.*?)\)/g
  const htmlImgRegex = /<img\s+[^>]*src=["']([^"']+)["']/gi

  if (q.media_url && typeof q.media_url === 'string' && q.media_url.trim()) {
    urls.push(resolveMediaUrl(q.media_url.trim()))
  }
  if (q.prompt && typeof q.prompt === 'string') {
    let match
    while ((match = imgRegex.exec(q.prompt)) !== null) {
      if (match[1]) urls.push(resolveMediaUrl(match[1].trim()))
    }
    while ((match = htmlImgRegex.exec(q.prompt)) !== null) {
      if (match[1]) urls.push(resolveMediaUrl(match[1].trim()))
    }
  }
  if (Array.isArray(q.options)) {
    for (const opt of q.options) {
      if (opt.image_url && typeof opt.image_url === 'string' && opt.image_url.trim()) {
        urls.push(resolveMediaUrl(opt.image_url.trim()))
      }
    }
  }
  return urls.filter(url => url && !url.startsWith('javascript:'))
}

// 1. Prapemuatan Prioritas Utama (Sliding Window):
// Mengunduh media instan untuk jendela nomor soal aktif + 3 soal ke depan.
const preloadWindowMedia = async (startIndex = 0, count = 4) => {
  if (!questions.value || questions.value.length === 0) return

  const targetQuestions = questions.value.slice(startIndex, startIndex + count)
  const urlsToFetch = []

  for (const q of targetQuestions) {
    const urls = extractMediaUrlsFromQuestion(q)
    for (const u of urls) {
      if (!cachedUrlsSet.has(u)) {
        cachedUrlsSet.add(u)
        urlsToFetch.push(u)
      }
    }
  }

  if (urlsToFetch.length === 0) return

  let cacheStorage = null
  if ('caches' in window) {
    try {
      cacheStorage = await caches.open('cbt_exam_media_cache')
    } catch (e) {
      console.warn('CacheStorage tidak tersedia di browser ini:', e)
    }
  }

  await Promise.allSettled(
    urlsToFetch.map(async (url) => {
      try {
        if (cacheStorage) {
          const matched = await cacheStorage.match(url)
          if (!matched) {
            const resp = await fetch(url)
            const contentType = resp.headers.get('content-type') || ''
            if (resp.ok && (contentType.startsWith('image/') || contentType.startsWith('audio/') || contentType.startsWith('video/'))) {
              await cacheStorage.put(url, resp)
            }
          }
        }
      } catch (err) {
        console.warn('Gagal preload aset media bertahap:', url, err)
      }
    })
  )
}

// 2. Prapemuatan Sekunder Antrean Santai (Trickle Background Cache):
// Mengunduh sisa seluruh gambar satu per satu dengan jeda santai 3.5 detik per berkas.
// Menjamin 100% gambar tersimpan offline jika internet terputus di tengah jalan, tanpa membebani WiFi.
let trickleQueueTimer = null
let isTrickleRunning = false

const stopTrickleQueue = () => {
  if (trickleQueueTimer) {
    clearTimeout(trickleQueueTimer)
    trickleQueueTimer = null
  }
  isTrickleRunning = false
}

const getRemainingMediaUrls = () => {
  if (!questions.value || questions.value.length === 0) return []
  const remaining = []
  for (const q of questions.value) {
    const urls = extractMediaUrlsFromQuestion(q)
    for (const u of urls) {
      if (!cachedUrlsSet.has(u) && !remaining.includes(u)) {
        remaining.push(u)
      }
    }
  }
  return remaining
}

const processNextTrickleItem = async () => {
  if (!navigator.onLine || remainingSeconds.value <= 0 || isDisqualified.value || isHardLocked.value || showFinishModal.value) {
    isTrickleRunning = false
    return
  }

  const remaining = getRemainingMediaUrls()
  if (remaining.length === 0) {
    isTrickleRunning = false
    return
  }

  const nextUrl = remaining[0]
  cachedUrlsSet.add(nextUrl)

  try {
    let cacheStorage = null
    if ('caches' in window) {
      try {
        cacheStorage = await caches.open('cbt_exam_media_cache')
      } catch (e) {
        console.warn('CacheStorage tidak tersedia:', e)
      }
    }

    if (cacheStorage) {
      const matched = await cacheStorage.match(nextUrl)
      if (!matched) {
        const resp = await fetch(nextUrl)
        const contentType = resp.headers.get('content-type') || ''
        if (resp.ok && (contentType.startsWith('image/') || contentType.startsWith('audio/') || contentType.startsWith('video/'))) {
          await cacheStorage.put(nextUrl, resp)
        }
      }
    }
  } catch (err) {
    console.warn('Gagal trickle preload media:', nextUrl, err)
  }

  // Lanjutkan berkas berikutnya dengan jeda santai 3500ms (3.5 detik)
  // Jeda ini memastikan bandwidth WiFi sekolah tidak terbebani sama sekali
  if (getRemainingMediaUrls().length > 0) {
    trickleQueueTimer = setTimeout(() => {
      processNextTrickleItem()
    }, 3500)
  } else {
    isTrickleRunning = false
  }
}

const startTrickleBackgroundQueue = () => {
  if (isTrickleRunning) return
  isTrickleRunning = true
  trickleQueueTimer = setTimeout(() => {
    processNextTrickleItem()
  }, 4000)
}

const handleMediaLoadError = async (event, rawUrl) => {
  if (!rawUrl) return
  const resolved = resolveMediaUrl(rawUrl)
  if (event.target.src !== resolved && event.target.src !== window.location.origin + resolved) {
    event.target.src = resolved
    return
  }

  // Fallback offline: jika elemen img gagal dimuat (misal WiFi terputus), ambil dari CacheStorage
  if ('caches' in window) {
    try {
      const cache = await caches.open('cbt_exam_media_cache')
      const cachedResponse = await cache.match(resolved)
      if (cachedResponse) {
        const contentType = cachedResponse.headers.get('content-type') || ''
        if (contentType.startsWith('image/') || contentType.startsWith('audio/')) {
          const blob = await cachedResponse.blob()
          event.target.src = URL.createObjectURL(blob)
        }
      }
    } catch (e) {
      console.warn('Gagal memuat fallback media dari CacheStorage:', e)
    }
  }
}

// ============================================================================
// 2. ZERO-WRITE MATH TIMER & DURASI MINIMAL
// ============================================================================

const initZeroWriteMathTimer = () => {
  if (timerInterval.value) clearInterval(timerInterval.value)
  if (!deadlineAt.value) return

  const target = new Date(deadlineAt.value).getTime()

  const tick = () => {
    const now = Date.now()
    const diff = Math.max(0, Math.floor((target - now) / 1000))
    remainingSeconds.value = diff

    if (diff <= 0) {
      if (timerInterval.value) clearInterval(timerInterval.value)
      isTimeUp.value = true
      handleTimeUpAutoSubmit()
    }
  }

  tick()
  timerInterval.value = setInterval(tick, 1000)
}

const initMinDurationTracker = () => {
  if (minDurationInterval.value) clearInterval(minDurationInterval.value)
  if (!startedAtTime.value || minDurationMinutes.value <= 0) {
    minDurationRemainingSeconds.value = 0
    return
  }

  const minDurationTarget = new Date(startedAtTime.value.getTime() + minDurationMinutes.value * 60 * 1000).getTime()

  const tickMin = () => {
    const now = Date.now()
    const diff = Math.max(0, Math.floor((minDurationTarget - now) / 1000))
    minDurationRemainingSeconds.value = diff
  }

  tickMin()
  minDurationInterval.value = setInterval(tickMin, 1000)
}

// ============================================================================
// 3. LOGIKA JAWABAN & BATCH SINKRONISASI (ZERO SERVER STRAIN)
// ============================================================================

const selectOption = (key) => {
  if (!currentQuestion.value) return
  const qId = currentQuestion.value.id
  const prev = answersMap.value[qId] || {}
  const nowStr = new Date().toISOString()

  // Toggle pembatalan jika opsi yang sama diklik kembali
  const newKey = prev.selected_key === key ? '' : key

  answersMap.value[qId] = {
    ...prev,
    question_id: qId,
    question_type: 'multiple_choice',
    selected_key: newKey,
    answered_at: nowStr,
    dirty: true
  }

  saveToLocalStorage()
  syncStatus.value = 'dirty'
  triggerDebouncedSync()
}

const clearCurrentOption = () => {
  if (!currentQuestion.value) return
  const qId = currentQuestion.value.id
  const prev = answersMap.value[qId] || {}
  const nowStr = new Date().toISOString()

  answersMap.value[qId] = {
    ...prev,
    selected_key: '',
    answered_at: nowStr,
    dirty: true
  }

  saveToLocalStorage()
  syncStatus.value = 'dirty'
  triggerDebouncedSync()
}

const updateEssayAnswer = (val) => {
  if (!currentQuestion.value) return
  const qId = currentQuestion.value.id
  const prev = answersMap.value[qId] || {}
  const nowStr = new Date().toISOString()

  // PENTING: Saat mengetik esai, simpan instan ke LocalStorage tanpa mengirim request HTTP ke server.
  // Request jaringan baru dikirim saat berpindah soal atau pada interval periodik jitter (35-45 detik).
  answersMap.value[qId] = {
    ...prev,
    question_id: qId,
    question_type: 'essay',
    student_answer: val,
    answered_at: nowStr,
    dirty: true
  }

  saveToLocalStorage()
  syncStatus.value = 'dirty'
}

const toggleDoubtful = () => {
  if (!currentQuestion.value) return
  const qId = currentQuestion.value.id
  const prev = answersMap.value[qId] || {}
  const currentDoubt = !!prev.is_doubtful
  const nowStr = new Date().toISOString()

  answersMap.value[qId] = {
    ...prev,
    is_doubtful: !currentDoubt,
    answered_at: nowStr,
    dirty: true
  }

  saveToLocalStorage()
  syncStatus.value = 'dirty'
  triggerDebouncedSync()
}

const triggerDebouncedSync = () => {
  if (debounceSyncTimer.value) clearTimeout(debounceSyncTimer.value)
  debounceSyncTimer.value = setTimeout(() => {
    performSync(false)
  }, 4000)
}

const scheduleSyncRetry = () => {
  if (syncRetryTimer) return
  const delay = 2000 + Math.floor(Math.random() * 1500)
  syncRetryTimer = setTimeout(() => {
    syncRetryTimer = null
    if (navigator.onLine && !isHardLocked.value && !isDisqualified.value) {
      performSync(true)
    }
  }, delay)
}

const rebaseAfterConflict = (conflict) => {
  const serverAnswers = conflict?.saved_answers || []
  for (const ans of serverAnswers) {
    const local = answersMap.value[ans.question_id]
    if (!local || !local.answered_at || new Date(ans.answered_at || 0) >= new Date(local.answered_at)) {
      answersMap.value[ans.question_id] = { ...ans, dirty: false }
    }
  }
  if (conflict?.sync_version) syncVersion.value = conflict.sync_version
  saveToLocalStorage()
}

const performSync = async (forceAll = false) => {
  if (!navigator.onLine) {
    syncStatus.value = 'offline'
    return
  }

  const dirtyAnswers = []
  for (const q of questions.value) {
    const ans = answersMap.value[q.id]
    if (ans && (ans.dirty || forceAll)) {
      dirtyAnswers.push({
        question_id: ans.question_id,
        question_type: ans.question_type,
        selected_key: ans.selected_key || '',
        selected_option_id: ans.selected_option_id || '',
        student_answer: ans.student_answer || '',
        is_doubtful: !!ans.is_doubtful,
        answered_at: ans.answered_at || new Date().toISOString()
      })
    }
  }

  if (dirtyAnswers.length === 0 && !forceAll) {
    syncStatus.value = 'synced'
    return
  }

  syncStatus.value = 'syncing'
  try {
    const payload = {
      answers: dirtyAnswers,
      total_answered: answeredCount.value,
      current_question_index: currentQuestionIndex.value,
      violation_count: violationCount.value,
      remaining_seconds: remainingSeconds.value,
      expected_sync_version: syncVersion.value
    }

    const res = await examCenterApi.syncExamAnswersBatch(attemptId.value, payload)
    const data = res.data?.data

    syncConflictRetries = 0
    if (syncRetryTimer) {
      clearTimeout(syncRetryTimer)
      syncRetryTimer = null
    }
    if (!isOnline.value) {
      isOnline.value = true
      clearOfflineGrace()
      toastStore.success('Server Terhubung Kembali', 'Jawaban berhasil dikirim ulang ke server.')
    } else {
      clearOfflineGrace()
    }
    if (data?.sync_version) syncVersion.value = data.sync_version

    for (const item of dirtyAnswers) {
      if (answersMap.value[item.question_id]) {
        answersMap.value[item.question_id].dirty = false
      }
    }
    saveToLocalStorage()

    lastSyncedAt.value = new Date()
    syncStatus.value = 'synced'

    if (data?.proctor_action === 'disqualified') {
      isDisqualified.value = true
      disqualificationReason.value = 'Akses ujian Anda telah dihentikan oleh pengawas ruangan.'
    } else if (data?.proctor_action === 'submitted') {
      await finalizeClosedSession('Sesi ujian telah resmi diselesaikan dan ditutup oleh pengawas ruangan.')
    } else if (data?.proctor_action === 'reset_required') {
      triggerHardLockout('Sesi pengerjaan Anda telah dikunci oleh Pengawas Ruang / Sistem Keamanan Ujian.')
    } else if (data?.proctor_action === 'active' && isHardLocked.value) {
      handleProctorUnlock()
    }
  } catch (err) {
    if (err.response?.status === 409) {
      rebaseAfterConflict(err.response?.data?.data)
      syncConflictRetries++
      if (syncConflictRetries <= 2) {
        syncStatus.value = 'syncing'
        debounceSyncTimer.value = setTimeout(() => {
          debounceSyncTimer.value = null
          performSync(true)
        }, 300 + Math.floor(Math.random() * 300))
      } else {
        syncStatus.value = 'error'
        toastStore.warning(
          'Sinkronisasi Perlu Perhatian',
          'Versi jawaban terus berubah. Jawaban lokal tetap aman dan dikirim ulang saat koneksi stabil.'
        )
      }
      return
    }

    console.warn('Gagal sinkronisasi batch ke backend:', err)
    // navigator.onLine bisa tetap true saat WiFi berhubung tapi server tidak
    // terjangkau. Perlakukan error jaringan tanpa respons sebagai koneksi putus.
    if (!err.response && !isHardLocked.value && !isDisqualified.value && !offlineGraceTimer) {
      isOnline.value = false
      syncStatus.value = 'offline'
      startOfflineGrace()
      toastStore.warning('Server Tidak Terjangkau', 'Jawaban aman di perangkat lokal. Toleransi koneksi dimulai.')
    } else if (!isOnline.value || !navigator.onLine) {
      syncStatus.value = 'offline'
    } else {
      syncStatus.value = 'error'
      scheduleSyncRetry()
    }
  }
}

const startPeriodicSync = () => {
  if (periodicSyncTimer.value) clearInterval(periodicSyncTimer.value)
  // Jitter interval 35-45 detik untuk meratakan beban 1000 siswa bersamaan
  const jitterMs = 35000 + Math.floor(Math.random() * 10000)
  periodicSyncTimer.value = setInterval(() => {
    performSync(false)
  }, jitterMs)
}

// ============================================================================
// 4. NAVIGASI SOAL & KISI NOMOR
// ============================================================================

const scrollToTop = () => {
  nextTick(() => {
    if (questionScrollContainer.value) {
      questionScrollContainer.value.scrollTop = 0
    }
  })
}

const goToQuestion = (idx) => {
  if (idx < 0 || idx >= totalQuestions.value) return
  if (idx !== currentQuestionIndex.value) {
    // Sinkronkan perubahan sebelum berpindah soal
    triggerDebouncedSync()
  }
  currentQuestionIndex.value = idx
  showPaletteDrawer.value = false
  scrollToTop()
  preloadWindowMedia(idx, 4)
}

const nextQuestion = () => {
  triggerDebouncedSync()
  if (currentQuestionIndex.value < totalQuestions.value - 1) {
    currentQuestionIndex.value++
    scrollToTop()
    preloadWindowMedia(currentQuestionIndex.value, 4)
  } else {
    openFinishModal()
  }
}

const prevQuestion = () => {
  triggerDebouncedSync()
  if (currentQuestionIndex.value > 0) {
    currentQuestionIndex.value--
    scrollToTop()
    preloadWindowMedia(Math.max(0, currentQuestionIndex.value - 2), 4)
  }
}

const getPaletteItemState = (q, idx) => {
  const ans = answersMap.value[q.id]
  const isCurrent = idx === currentQuestionIndex.value
  const isDoubt = ans && ans.is_doubtful
  const isAnswered = ans && (
    (ans.question_type === 'multiple_choice' && ans.selected_key) ||
    (ans.question_type === 'essay' && ans.student_answer && ans.student_answer.trim())
  )

  let badge = ''
  if (ans && ans.question_type === 'multiple_choice' && ans.selected_key) {
    badge = ans.selected_key
  }

  let styleClass = 'border transition-all cursor-pointer relative flex items-center justify-center font-bold '
  if (isCurrent) {
    styleClass += 'ring-2 ring-slate-900 ring-offset-1 font-black '
  }

  if (isDoubt) {
    styleClass += 'bg-amber-400 border-amber-500 text-slate-950 shadow-2xs'
  } else if (isAnswered) {
    styleClass += 'bg-emerald-600 border-emerald-600 text-white shadow-2xs'
  } else {
    styleClass += 'bg-slate-50 border-slate-300 text-slate-700 hover:border-slate-400 hover:bg-white'
  }

  return { styleClass, badge, isCurrent, isDoubt, isAnswered }
}

// ============================================================================
// 5. PENYELESAIAN UJIAN (ATOMIC SINGLE-FLIGHT FINISH)
// ============================================================================

const getAllCurrentAnswers = () => {
  const result = []
  for (const q of questions.value) {
    const ans = answersMap.value[q.id]
    if (ans) {
      result.push({
        question_id: ans.question_id,
        question_type: ans.question_type,
        selected_key: ans.selected_key || '',
        selected_option_id: ans.selected_option_id || '',
        student_answer: ans.student_answer || '',
        is_doubtful: !!ans.is_doubtful,
        answered_at: ans.answered_at || new Date().toISOString()
      })
    }
  }
  return result
}

const openFinishModal = () => {
  isFinishConfirmed.value = false
  showFinishModal.value = true
}

const sleepMs = (ms) => new Promise((resolve) => setTimeout(resolve, ms))

// Server submit bersifat idempoten, sehingga retry aman jika WiFi putus tepat
// setelah server menyimpan nilai. Hanya error jaringan/5xx/408/429 yang diulang.
const finishExamWithRetry = async (payload) => {
  const delays = [0, 500, 1500, 3000]
  let lastError = null

  for (let attempt = 0; attempt < delays.length; attempt += 1) {
    if (delays[attempt] > 0) {
      await sleepMs(delays[attempt] + Math.floor(Math.random() * 400))
    }

    try {
      return await examCenterApi.finishExam(attemptId.value, payload)
    } catch (err) {
      lastError = err
      const status = err.response?.status
      const retryable = !status || status === 408 || status === 429 || status >= 500
      if (!retryable) throw err
    }
  }

  throw lastError
}

// Sinyal "submitted" bisa berarti attempt sudah dikirim ATAU ruangan ditutup
// pengawas. Pastikan submit berhasil lebih dulu sebelum cache lokal dihapus.
const finalizeClosedSession = async (message) => {
  if (periodicSyncTimer.value) clearInterval(periodicSyncTimer.value)
  if (timerInterval.value) clearInterval(timerInterval.value)
  if (minDurationInterval.value) clearInterval(minDurationInterval.value)
  stopTrickleQueue()

  try {
    await finishExamWithRetry({
      answers: getAllCurrentAnswers(),
      violation_count: violationCount.value
    })
  } catch (err) {
    console.warn('Gagal memfinalisasi sesi tertutup:', err)
    toastStore.error(
      'Penyerahan Terkendala',
      'Sesi ditutup pengawas, tetapi pengiriman gagal. Jawaban tetap tersimpan di perangkat ini.'
    )
    startPeriodicSync()
    return
  }

  try {
    localStorage.removeItem(storageKey.value)
    localStorage.removeItem(violationStorageKey.value)
  } catch {}
  toastStore.info('Ujian Telah Selesai', message)
  leaveWorkspaceOfficially()
}

const submitFinishExam = async () => {
  if (isSubmittingFinish.value) return
  if (!canFinishExam.value) {
    toastStore.warning(
      'Durasi Belum Terpenuhi',
      `Anda harus mengerjakan ujian minimal ${minDurationMinutes.value} menit sebelum mengumpulkan.`
    )
    return
  }

  isSubmittingFinish.value = true

  // Hentikan timer debounce, periodic, dan antrean trickle di awal agar tidak ada request liar terlambat
  stopTrickleQueue()
  if (debounceSyncTimer.value) clearTimeout(debounceSyncTimer.value)
  if (periodicSyncTimer.value) clearInterval(periodicSyncTimer.value)

  try {
    const allAnswers = getAllCurrentAnswers()
    const payload = {
      answers: allAnswers,
      violation_count: violationCount.value
    }

    // PENGIRIMAN ATOMIK TUNGGAL + RETRY AMAN (server idempoten)
    const res = await finishExamWithRetry(payload)
    const result = res.data?.data

    // Hentikan seluruh interval timer ujian
    if (timerInterval.value) clearInterval(timerInterval.value)
    if (minDurationInterval.value) clearInterval(minDurationInterval.value)

    // Bersihkan cache lokal HANYA jika server berhasil memproses (200 OK)
    try {
      localStorage.removeItem(storageKey.value)
      localStorage.removeItem(violationStorageKey.value)
    } catch {}

    toastStore.success('Ujian Selesai', result?.message || 'Lembar jawaban berhasil dikirimkan.')
    showFinishModal.value = false
    leaveWorkspaceOfficially()
  } catch (err) {
    console.error('Gagal menyelesaikan ujian:', err)
    const msg = err.response?.data?.message || 'Terjadi kendala saat mengirimkan lembar ujian'
    toastStore.error('Gagal Kirim Ujian', `${msg}. Seluruh jawaban tetap tersimpan aman di perangkat lokal. Silakan coba kirim kembali.`)

    // Pulihkan interval periodik jika gagal agar sistem tetap mencoba menyinkronkan data di latar belakang
    startPeriodicSync()
  } finally {
    isSubmittingFinish.value = false
  }
}

const handleTimeUpAutoSubmit = async () => {
  toastStore.warning('Waktu Habis', 'Waktu ujian telah berakhir. Lembar ujian Anda sedang diserahkan ke server...')

  // Hentikan seluruh timer di awal
  stopTrickleQueue()
  if (debounceSyncTimer.value) clearTimeout(debounceSyncTimer.value)
  if (periodicSyncTimer.value) clearInterval(periodicSyncTimer.value)
  if (timerInterval.value) clearInterval(timerInterval.value)
  if (minDurationInterval.value) clearInterval(minDurationInterval.value)

  try {
    const allAnswers = getAllCurrentAnswers()
    await finishExamWithRetry({
      answers: allAnswers,
      violation_count: violationCount.value
    })
    try {
      localStorage.removeItem(storageKey.value)
      localStorage.removeItem(violationStorageKey.value)
    } catch {}
    leaveWorkspaceOfficially()
  } catch (err) {
    console.error('Auto submit error:', err)
    toastStore.error('Penyerahan Waktu Habis Terkendala', 'Jawaban tetap tersimpan di perangkat lokal. Mengarahkan ke portal...')
    leaveWorkspaceOfficially()
  }
}

// ============================================================================
// 6. PENERAPAN KEAMANAN CBT (AUTO FULLSCREEN, INTEGRITY LOCK, SHORTCUTS)
// ============================================================================

const exitFullscreenSafely = () => {
  try {
    if (document.fullscreenElement && document.exitFullscreen) {
      document.exitFullscreen().catch(() => {})
    }
  } catch {}
}

const isFullscreenRequiredModalVisible = computed(() => {
  return !isFullscreen.value && !isLoadingSheet.value && !isDisqualified.value && !isHardLocked.value && remainingSeconds.value > 0
})

const enterFullscreen = async () => {
  try {
    if (!document.fullscreenElement) {
      await document.documentElement.requestFullscreen()
      isFullscreen.value = true
    }
    // Aktifkan Keyboard Lock API jika didukung oleh Chromium/ChromeOS
    if (navigator.keyboard && typeof navigator.keyboard.lock === 'function') {
      try {
        await navigator.keyboard.lock(['Escape', 'F11', 'KeyN', 'KeyT', 'KeyW', 'KeyQ'])
      } catch (kbErr) {
        console.warn('Keyboard lock tidak diizinkan atau tidak didukung:', kbErr)
      }
    }
  } catch (err) {
    console.warn('Fullscreen gesture error:', err)
  }
}

const handleFullscreenChange = () => {
  if (!document.fullscreenElement) {
    isFullscreen.value = false
    if (navigator.keyboard && typeof navigator.keyboard.unlock === 'function') {
      try {
        navigator.keyboard.unlock()
      } catch {}
    }
  } else {
    isFullscreen.value = true
    if (navigator.keyboard && typeof navigator.keyboard.lock === 'function') {
      try {
        navigator.keyboard.lock(['Escape', 'F11', 'KeyN', 'KeyT', 'KeyW', 'KeyQ']).catch(() => {})
      } catch {}
    }
  }
}

const setFontSize = (size) => {
  fontSizeMode.value = size
}

const reportLockoutToServer = async () => {
  if (!isHardLocked.value || lockReportedToServer || reportingLockToServer) return
  reportingLockToServer = true
  try {
    await examCenterApi.reportExamViolationLock(attemptId.value, {
      violation_count: violationCount.value,
      reason: lockoutReason.value,
      remaining_seconds: remainingSeconds.value
    })
    lockReportedToServer = true
  } catch (err) {
    // Saat WiFi putus, laporan ditunda sampai handleOnline dipanggil.
    console.warn('Gagal melaporkan lockout ke server:', err)
  } finally {
    reportingLockToServer = false
  }
}

const triggerHardLockout = async (reason) => {
  if (isHardLocked.value) return
  isHardLocked.value = true
  lockReportedToServer = false
  lockoutReason.value = reason || 'Terdeteksi pelanggaran disiplin ujian.'
  showTabViolationModal.value = false

  await reportLockoutToServer()
  startLockHeartbeat()
}

const startLockHeartbeat = () => {
  stopLockHeartbeat()
  heartbeatLockTimer = setInterval(async () => {
    if (!isHardLocked.value) {
      stopLockHeartbeat()
      return
    }
    try {
      const res = await examCenterApi.syncExamAnswersBatch(attemptId.value, {
        answers: [],
        total_answered: answeredCount.value,
        current_question_index: currentQuestionIndex.value,
        violation_count: violationCount.value,
        remaining_seconds: remainingSeconds.value
      })
      const data = res.data?.data
      if (data?.proctor_action === 'active') {
        // Jangan anggap sudah dibuka sebelum server menerima laporan kunci.
        if (lockReportedToServer) {
          handleProctorUnlock()
        } else {
          await reportLockoutToServer()
        }
      } else if (data?.proctor_action === 'submitted') {
        await finalizeClosedSession('Sesi ujian telah resmi diselesaikan dan ditutup oleh pengawas ruangan.')
      } else if (data?.proctor_action === 'disqualified') {
        stopLockHeartbeat()
        isHardLocked.value = false
        isDisqualified.value = true
        disqualificationReason.value = 'Akses ujian Anda telah dihentikan oleh pengawas ruangan.'
      }
    } catch {
      // Abaikan error jaringan sementara saat polling status
    }
  }, 3000)
}

const stopLockHeartbeat = () => {
  if (heartbeatLockTimer) {
    clearInterval(heartbeatLockTimer)
    heartbeatLockTimer = null
  }
}

const handleProctorUnlock = () => {
  stopLockHeartbeat()
  isHardLocked.value = false
  lockReportedToServer = false
  lockoutReason.value = ''
  toastStore.success('Ujian Dibuka Kembali', 'Pengawas telah membuka kunci ujian Anda. Selamat melanjutkan pengerjaan.')
  try {
    if (!document.fullscreenElement && document.documentElement.requestFullscreen) {
      document.documentElement.requestFullscreen().catch(() => {})
    }
  } catch {}
}

const isCheckingLock = ref(false)

const checkLockStatusNow = async () => {
  if (isCheckingLock.value) return
  isCheckingLock.value = true
  try {
    const res = await examCenterApi.syncExamAnswersBatch(attemptId.value, {
      answers: [],
      total_answered: answeredCount.value,
      current_question_index: currentQuestionIndex.value,
      violation_count: violationCount.value,
      remaining_seconds: remainingSeconds.value
    })
    const data = res.data?.data
    if (data?.proctor_action === 'active') {
      if (lockReportedToServer) {
        handleProctorUnlock()
      } else {
        await reportLockoutToServer()
        toastStore.info('Menunggu Pengawas', 'Laporan kunci sedang dikirim ulang. Harap lapor ke pengawas di ruangan.')
      }
    } else if (data?.proctor_action === 'submitted') {
      await finalizeClosedSession('Sesi ujian telah resmi diselesaikan dan ditutup oleh pengawas ruangan.')
    } else {
      toastStore.info('Masih Terkunci', 'Pengawas belum menyetujui pembukaan kunci di konsol pengawas. Harap lapor ke pengawas di ruangan.')
    }
  } catch (err) {
    toastStore.error('Gagal Memeriksa', err.response?.data?.message || 'Gagal terhubung ke server')
  } finally {
    isCheckingLock.value = false
  }
}

const openWarningModal = () => {
  showTabViolationModal.value = true
  warningCountdown.value = 3
  if (warningCountdownTimer) clearInterval(warningCountdownTimer)
  warningCountdownTimer = setInterval(() => {
    if (warningCountdown.value > 0) {
      warningCountdown.value--
    } else {
      clearInterval(warningCountdownTimer)
      warningCountdownTimer = null
    }
  }, 1000)
}

let lastViolationRecordedAt = 0

const clearBlurEscalation = () => {
  if (blurEscalationTimer) {
    clearTimeout(blurEscalationTimer)
    blurEscalationTimer = null
  }
}

const saveViolationCountLocally = (count) => {
  try {
    localStorage.setItem(violationStorageKey.value, String(count))
  } catch {}
}

const isViolationGuardActive = () => {
  return !isHardLocked.value && !isDisqualified.value && !isLoadingSheet.value && remainingSeconds.value > 0 && !showFinishModal.value
}

const recordViolation = (reason) => {
  if (!isViolationGuardActive()) {
    return
  }

  const now = Date.now()
  if (now - lastViolationRecordedAt < 1200) {
    // Hindari duplikasi penghitungan jika blur dan visibilitychange terpicu bersamaan
    return
  }
  lastViolationRecordedAt = now

  violationCount.value++
  saveViolationCountLocally(violationCount.value)
  if (violationCount.value === 1) {
    openWarningModal()
    triggerDebouncedSync()
  } else {
    clearBlurEscalation()
    triggerHardLockout(reason || `Terdeteksi meninggalkan jendela ujian (berpindah tab / aplikasi) sebanyak ${violationCount.value} kali.`)
  }
}

// Kunci otomatis bila jendela lain tetap berada di depan layar ujian lebih dari 4 detik
const scheduleSustainedBlurEscalation = (reason) => {
  if (blurEscalationTimer || !isViolationGuardActive()) return
  blurEscalationTimer = setTimeout(() => {
    blurEscalationTimer = null
    if (!isViolationGuardActive()) return
    if (document.hidden || !document.hasFocus()) {
      violationCount.value = Math.max(violationCount.value + 1, 2)
      saveViolationCountLocally(violationCount.value)
      triggerHardLockout(reason || 'Jendela ujian tertutup aplikasi/jendela lain terlalu lama.')
    }
  }, 4000)
}

const handleVisibilityChange = () => {
  if (document.hidden) {
    isWindowUnfocused.value = true
    const reason = `Terdeteksi meninggalkan jendela ujian (berpindah tab / aplikasi) sebanyak ${violationCount.value + 1} kali.`
    recordViolation(reason)
    scheduleSustainedBlurEscalation(reason)
  } else if (document.hasFocus()) {
    isWindowUnfocused.value = false
    clearBlurEscalation()
  }
}

const handleWindowBlur = () => {
  isWindowUnfocused.value = true
  const reason = `Terdeteksi kehilangan fokus jendela ujian (membuka jendela lain / split screen) sebanyak ${violationCount.value + 1} kali.`
  recordViolation(reason)
  scheduleSustainedBlurEscalation(reason)
}

const handleWindowFocus = () => {
  isWindowUnfocused.value = false
  clearBlurEscalation()
}

const blockShortcut = (e, reason, { record = true, warnMessage = null } = {}) => {
  e.preventDefault()
  e.stopPropagation()
  if (isHardLocked.value) return false
  if (record && reason) {
    recordViolation(reason)
  } else if (warnMessage) {
    toastStore.warning(warnMessage.title, warnMessage.body)
  }
  return false
}

const handleKeyDown = (e) => {
  const keyLower = (e.key || '').toLowerCase()
  const code = e.code || ''

  // 1. Blokir F12 (Developer Tools) dan F11 (keluar fullscreen via keyboard)
  if (keyLower === 'f12' || code === 'F12') {
    return blockShortcut(e, 'Terdeteksi mencoba mengakses Developer Tools (F12) selama ujian.')
  }
  if (keyLower === 'f11' || code === 'F11') {
    return blockShortcut(e, 'Terdeteksi mencoba mengubah mode layar penuh (F11) selama ujian.')
  }

  // 2. Blokir PrintScreen
  if (keyLower === 'printscreen' || code === 'PrintScreen') {
    return blockShortcut(e, 'Terdeteksi mencoba mengambil tangkapan layar (PrintScreen) selama ujian.')
  }

  // 3. Blokir kombinasi tombol Super / Windows / Command (Meta+...)
  if (e.metaKey && keyLower !== 'meta' && keyLower !== 'os') {
    return blockShortcut(e, `Terdeteksi mencoba menekan kombinasi tombol sistem terlarang (Meta+${(e.key || code).toUpperCase()}).`)
  }

  // 4. Blokir kombinasi Ctrl+Shift (ChromeOS & Browser Shortcuts, termasuk Ctrl+Shift+R dan Ctrl+Shift+Tab)
  if (e.ctrlKey && e.shiftKey) {
    const blockedCtrlShift = ['i', 'j', 'c', 'n', 't', 'w', 'q', 'm', 'b', 'o', 'r', 's', 'k', 'e', 'delete', 'tab']
    if (blockedCtrlShift.includes(keyLower) || code === 'Tab') {
      return blockShortcut(e, `Terdeteksi mencoba menekan kombinasi tombol terlarang (Ctrl+Shift+${(e.key || code).toUpperCase()}).`)
    }
  }

  // 5. Blokir kombinasi Ctrl biasa (tanpa Shift/Alt): tab, cetak, simpan, address bar, cari, pindah tab 1-9
  if (e.ctrlKey && !e.shiftKey && !e.altKey) {
    const blockedCtrl = ['n', 't', 'w', 'u', 'q', 'o', 'h', 'j', 'p', 's', 'l', 'k', 'e', 'f', 'g', 'tab', 'pageup', 'pagedown']
    const isTabNumber = /^[1-9]$/.test(keyLower) || /^Digit[1-9]$/.test(code)
    if (blockedCtrl.includes(keyLower) || code === 'Tab' || isTabNumber) {
      return blockShortcut(e, `Terdeteksi mencoba menekan shortcut browser terlarang (Ctrl+${(e.key || code).toUpperCase()}).`)
    }
  }

  // 6. Blokir Alt+Tab / Alt+F4 / Alt+D / Alt+Panah Navigasi
  if (e.altKey) {
    if (keyLower === 'tab' || code === 'Tab' || keyLower === 'f4' || code === 'F4' || keyLower === 'd') {
      return blockShortcut(e, `Terdeteksi mencoba beralih jendela atau address bar (Alt+${(e.key || code).toUpperCase()}).`)
    }
    if (['arrowleft', 'arrowright', 'home'].includes(keyLower)) {
      return blockShortcut(e, null, {
        record: false,
        warnMessage: { title: 'Navigasi Dicegah', body: 'Tombol navigasi browser dinonaktifkan selama ujian.' }
      })
    }
  }

  // 7. Cegah F5 / Ctrl+R biasa (Pemuatan Ulang Tidak Sengaja)
  if (keyLower === 'f5' || code === 'F5' || (e.ctrlKey && !e.shiftKey && keyLower === 'r')) {
    return blockShortcut(e, null, {
      record: false,
      warnMessage: { title: 'Pemuatan Ulang Dicegah', body: 'Jangan memuat ulang halaman saat sesi ujian berlangsung.' }
    })
  }
}

const handleKeyUp = (e) => {
  const keyLower = (e.key || '').toLowerCase()
  if (keyLower === 'printscreen' || e.code === 'PrintScreen') {
    blockShortcut(e, 'Terdeteksi mencoba mengambil tangkapan layar (PrintScreen) selama ujian.')
    if (navigator.clipboard && typeof navigator.clipboard.writeText === 'function') {
      navigator.clipboard.writeText('').catch(() => {})
    }
  }
}

const handleContextMenu = (e) => {
  e.preventDefault()
}

const handleCopy = (e) => {
  if (!['TEXTAREA', 'INPUT'].includes(e.target?.tagName)) {
    e.preventDefault()
  }
}

const handlePaste = (e) => {
  e.preventDefault()
  toastStore.warning('Tempel Teks Dicegah', 'Menempel teks dari clipboard dilarang selama ujian berlangsung.')
}

const clearOfflineGrace = () => {
  if (offlineGraceTimer) {
    clearInterval(offlineGraceTimer)
    offlineGraceTimer = null
  }
  offlineGraceSeconds.value = 0
}

const startOfflineGrace = () => {
  clearOfflineGrace()
  const startedAt = Date.now()
  offlineGraceSeconds.value = Math.ceil(OFFLINE_GRACE_MS / 1000)
  offlineGraceTimer = setInterval(() => {
    const elapsed = Date.now() - startedAt
    const remaining = Math.max(0, Math.ceil((OFFLINE_GRACE_MS - elapsed) / 1000))
    offlineGraceSeconds.value = remaining
    if (elapsed >= OFFLINE_GRACE_MS) {
      clearOfflineGrace()
      if (!isHardLocked.value && !isDisqualified.value) {
        triggerHardLockout('Koneksi ujian terputus lebih dari 12 detik. Hubungi pengawas ruangan setelah jaringan pulih.')
      }
    }
  }, 500)
}

const handleOnline = () => {
  isOnline.value = true
  clearOfflineGrace()
  toastStore.success('Koneksi Pulih', 'Perangkat kembali terhubung. Menyinkronkan jawaban ke server...')
  if (isHardLocked.value && !lockReportedToServer) reportLockoutToServer()
  performSync(true)
  startTrickleBackgroundQueue()
}

const handleOffline = () => {
  isOnline.value = false
  syncStatus.value = 'offline'
  stopTrickleQueue()
  toastStore.warning(
    'Koneksi Terputus',
    `Bekerja dalam Mode Offline. Jawaban aman di perangkat lokal; toleransi ${OFFLINE_GRACE_MS / 1000} detik sebelum sesi ditandai terkunci.`
  )
  if (!isHardLocked.value && !isDisqualified.value) startOfflineGrace()
}

const handleBeforeUnload = (e) => {
  if (!allowRouteLeave && sheetData.value && remainingSeconds.value > 0 && !isDisqualified.value) {
    e.preventDefault()
    e.returnValue = ''
  }
}

// Opsi A: Jika siswa memaksa tutup tab / reload / mengetik URL lain di address bar,
// kirim sinyal kunci sesi ke server dengan keepalive agar tidak bisa keluar-masuk bebas.
const handlePageHide = () => {
  if (allowRouteLeave || isDisqualified.value || isLoadingSheet.value || !sheetData.value || remainingSeconds.value <= 0) {
    return
  }
  if (isHardLocked.value && lockReportedToServer) {
    return
  }

  const nextViolations = Math.max(violationCount.value + 1, 2)
  saveViolationCountLocally(nextViolations)
  try {
    const token = localStorage.getItem('cbt_token')
    const headers = { 'Content-Type': 'application/json' }
    if (token) {
      headers.Authorization = `Bearer ${token}`
    }
    fetch(`/api/v1/exam-center/student/attempts/${attemptId.value}/lock-violation`, {
      method: 'POST',
      headers,
      body: JSON.stringify({
        violation_count: nextViolations,
        reason: 'Terdeteksi menutup tab atau keluar paksa dari halaman ujian.',
        remaining_seconds: remainingSeconds.value
      }),
      keepalive: true
    }).catch(() => {})
  } catch {}
}

// Blokir tombol Back / Previous Page (SPA Vue Router) selama ujian masih aktif
onBeforeRouteLeave(() => {
  if (allowRouteLeave || isDisqualified.value || isLoadingSheet.value || !sheetData.value || remainingSeconds.value <= 0) {
    return true
  }
  if (isHardLocked.value) {
    toastStore.error('Ujian Terkunci', 'Halaman ujian terkunci dan tidak dapat ditinggalkan sebelum pengawas membuka kunci.')
    return false
  }
  recordViolation('Terdeteksi mencoba keluar dari halaman ujian melalui tombol Back / navigasi browser.')
  toastStore.warning('Navigasi Diblokir', 'Anda tidak diperbolehkan kembali ke halaman sebelumnya selama ujian berlangsung.')
  return false
})

onMounted(() => {
  loadExamSheet()

  // Coba aktifkan mode layar penuh langsung tanpa modal pop-up konfirmasi
  if (!document.fullscreenElement) {
    try {
      document.documentElement.requestFullscreen().then(() => {
        isFullscreen.value = true
      }).catch(() => {
        isFullscreen.value = false
      })
    } catch {
      isFullscreen.value = false
    }
  } else {
    isFullscreen.value = true
  }

  document.addEventListener('fullscreenchange', handleFullscreenChange)
  window.addEventListener('keydown', handleKeyDown, { capture: true })
  window.addEventListener('keyup', handleKeyUp, { capture: true })
  window.addEventListener('blur', handleWindowBlur)
  window.addEventListener('focus', handleWindowFocus)
  document.addEventListener('contextmenu', handleContextMenu)
  document.addEventListener('copy', handleCopy)
  document.addEventListener('paste', handlePaste)
  window.addEventListener('online', handleOnline)
  window.addEventListener('offline', handleOffline)
  window.addEventListener('beforeunload', handleBeforeUnload)
  window.addEventListener('pagehide', handlePageHide)
  document.addEventListener('visibilitychange', handleVisibilityChange)
})

onUnmounted(() => {
  exitFullscreenSafely()
  stopLockHeartbeat()
  stopTrickleQueue()
  if (navigator.keyboard && typeof navigator.keyboard.unlock === 'function') {
    try {
      navigator.keyboard.unlock()
    } catch {}
  }
  if (warningCountdownTimer) clearInterval(warningCountdownTimer)
  if (timerInterval.value) clearInterval(timerInterval.value)
  if (minDurationInterval.value) clearInterval(minDurationInterval.value)
  if (debounceSyncTimer.value) clearTimeout(debounceSyncTimer.value)
  if (periodicSyncTimer.value) clearInterval(periodicSyncTimer.value)
  if (syncRetryTimer) clearTimeout(syncRetryTimer)
  clearBlurEscalation()
  clearOfflineGrace()
  document.removeEventListener('fullscreenchange', handleFullscreenChange)
  window.removeEventListener('keydown', handleKeyDown, { capture: true })
  window.removeEventListener('keyup', handleKeyUp, { capture: true })
  window.removeEventListener('blur', handleWindowBlur)
  window.removeEventListener('focus', handleWindowFocus)
  document.removeEventListener('contextmenu', handleContextMenu)
  document.removeEventListener('copy', handleCopy)
  document.removeEventListener('paste', handlePaste)
  window.removeEventListener('online', handleOnline)
  window.removeEventListener('offline', handleOffline)
  window.removeEventListener('beforeunload', handleBeforeUnload)
  window.removeEventListener('pagehide', handlePageHide)
  document.removeEventListener('visibilitychange', handleVisibilityChange)
})
</script>

<template>
  <div class="h-screen w-screen overflow-hidden bg-slate-100 flex flex-col font-sans select-none text-slate-900">
    <!-- 1. BANNER STATUS OFFLINE -->
    <div
      v-if="!isOnline"
      class="bg-amber-500 text-slate-950 font-semibold px-4 py-1.5 text-xs flex items-center justify-between shrink-0 z-50 shadow-xs"
    >
      <div class="flex items-center gap-2">
        <WifiOff class="w-4 h-4 shrink-0 animate-pulse" />
        <span v-if="offlineGraceSeconds > 0">
          Mode Offline: jawaban aman di perangkat. Toleransi koneksi {{ offlineGraceSeconds }} detik sebelum sesi ditandai terkunci; sambungkan WiFi sekarang untuk menghindari kunci.
        </span>
        <span v-else>
          Mode Offline: Koneksi server terputus. Seluruh jawaban dan stimulus soal tetap tersimpan aman di perangkat lokal.
        </span>
      </div>
      <span class="text-[11px] font-bold uppercase tracking-wider bg-amber-600/30 px-2 py-0.5 rounded">
        {{ offlineGraceSeconds > 0 ? `Grace ${offlineGraceSeconds}s` : 'Offline Cache Aktif' }}
      </span>
    </div>

    <!-- BANNER PERINGATAN LAYAR PENUH TERLEPAS (NON-BLOCKING) -->
    <!-- <div
      v-if="!isFullscreen && !isDisqualified && sheetData"
      class="bg-emerald-600 text-white font-semibold px-4 py-1.5 text-xs flex items-center justify-between shrink-0 z-50 shadow-xs"
    >
      <div class="flex items-center gap-2">
        <Maximize2 class="w-4 h-4 shrink-0" />
        <span>Ujian wajib dikerjakan dalam mode layar penuh. Klik tombol di samping untuk mengaktifkan kembali.</span>
      </div>
      <button
        @click="enterFullscreen"
        class="text-[11px] font-bold uppercase tracking-wider bg-white text-emerald-700 hover:bg-emerald-50 px-2.5 py-0.5 rounded transition-colors cursor-pointer"
      >
        Aktifkan Layar Penuh
      </button>
    </div> -->

    <!-- 2. TOP BAR CBT (FOCUS, CALM, UNIFIED) -->
    <header class="bg-white border-b border-slate-200 h-14 sm:h-15 shrink-0 z-40 px-3 sm:px-6 flex items-center justify-between gap-2.5 sm:gap-3 shadow-2xs">
      <!-- Sisi Kiri: Identitas Ujian Ringkas -->
      <div class="flex items-center gap-2.5 min-w-0">
        <div class="w-8 h-8 rounded-lg bg-emerald-600 text-white font-black flex items-center justify-center shrink-0 text-xs shadow-2xs tracking-wider">
          CBT
        </div>
        <div class="min-w-0">
          <h1 class="text-xs sm:text-sm font-bold text-slate-900 truncate">
            {{ sheetData?.subject_name || 'Ujian Sekolah' }}
          </h1>
          <p class="text-[11px] text-slate-500 truncate hidden sm:block">
            {{ sheetData?.event_title }}
          </p>
        </div>
      </div>

      <!-- Sisi Tengah: COUNTDOWN TIMER OTORITATIF -->
      <!-- <div class="shrink-0 flex items-center gap-2">
        
      </div> -->

      <!-- Sisi Kanan: BADGE SINKRONISASI, TOMBOL LAYAR PENUH & TOMBOL SOAL (MOBILE) -->
      <div class="flex items-center gap-2 shrink-0">
        <!-- Tombol Masuk Layar Penuh (Tampil hanya jika siswa belum dalam mode fullscreen) -->
        <button
          v-if="!isFullscreen"
          @click="enterFullscreen"
          class="flex items-center gap-1.5 text-xs font-bold px-2.5 py-1 rounded-lg border border-emerald-300 bg-emerald-50 text-emerald-700 hover:bg-emerald-100 transition-colors cursor-pointer shadow-2xs"
          title="Aktifkan Mode Layar Penuh"
        >
          <Maximize2 class="w-3.5 h-3.5 text-emerald-600" />
          <span class="hidden sm:inline">Layar Penuh</span>
        </button>

        <!-- Sisi Tengah: COUNTDOWN TIMER OTORITATIF -->
        <div
          class="px-3 sm:px-3.5 py-1.5 rounded-xl border font-mono font-extrabold text-xs sm:text-base flex items-center gap-1.5 sm:gap-2 transition-all shadow-2xs"
          :class="timerBadgeClass"
          title="Sisa Waktu Pengerjaan"
        >
          <Clock class="w-3.5 h-3.5 sm:w-4 sm:h-4 shrink-0" :class="{ 'animate-pulse text-red-600': remainingSeconds <= 300 }" />
          <span class="tracking-wide">{{ formattedRemainingTime }}</span>
        </div>

        <!-- Status Sync: TAMPIL DI SEMUA RESOLUSI (DESKTOP & MOBILE) -->
        <div
          class="flex items-center gap-1.5 text-xs font-semibold px-2.5 py-1 rounded-lg border bg-slate-50 border-slate-200 text-slate-700 shadow-2xs"
          :title="syncIndicatorTitle"
        >
          <span
            class="w-2 h-2 rounded-full shrink-0"
            :class="!isOnline || syncStatus === 'error' ? 'bg-amber-500 animate-pulse' : syncStatus === 'synced' ? 'bg-emerald-500' : syncStatus === 'syncing' ? 'bg-emerald-500 animate-pulse' : 'bg-amber-500'"
          ></span>
          <span class="text-[11px] hidden xs:inline">
            {{ syncIndicatorText }}
          </span>
        </div>

        <!-- Tombol Lembar Nomor Soal (Muncul di Layar Tablet & HP < xl) -->
        <button
          @click="showPaletteDrawer = true"
          class="xl:hidden flex items-center gap-1.5 px-2.5 sm:px-3 py-1.5 text-xs font-bold rounded-lg border border-emerald-200 bg-emerald-50 text-emerald-700 hover:bg-emerald-100 transition-colors cursor-pointer shadow-2xs"
        >
          <Grid class="w-4 h-4 text-emerald-600" />
          <span class="hidden xs:inline">Soal</span>
          <span class="px-1.5 py-0.2 rounded-full bg-emerald-600 text-white text-[10px] font-black">
            {{ answeredCount }}/{{ totalQuestions }}
          </span>
        </button>
      </div>
    </header>

    <!-- 3. WORKSPACE UTAMA: SPLIT STAGE CBT NATURAL -->
    <div class="flex-1 flex overflow-hidden bg-slate-100/70">
      <!-- KOLOM KIRI (FLEX-1): LEMBAR UJIAN TERFOKUS -->
      <main class="flex-1 h-full flex flex-col overflow-hidden">
        <!-- Area Kanvas Lembar Soal (Scrollable Vertikal) -->
        <div ref="questionScrollContainer" class="flex-1 overflow-y-auto p-3 sm:p-5 lg:p-6">
          <div class="max-w-4xl mx-auto space-y-4">
            <!-- LEMBAR SOAL KERTAS PUTIH (ELEVATED DOCUMENT CARD) -->
            <div class="bg-white rounded-2xl border border-slate-200 shadow-xs p-5 sm:p-8 lg:p-9 space-y-6">
              <!-- Header Terintegrasi Lembar Soal -->
              <div class="flex flex-wrap items-center justify-between gap-3 pb-4 border-b border-slate-100">
                <!-- Sisi Kiri: Nomor & Tipe Soal -->
                <div class="flex items-center gap-2 sm:gap-3">
                  <span class="inline-flex items-center px-3 py-1 rounded-lg bg-slate-900 text-white font-extrabold text-xs tracking-wide shadow-2xs">
                    Nomor {{ currentQuestionIndex + 1 }}
                  </span>
                  <span class="text-xs text-slate-400 font-medium hidden xs:inline">dari {{ totalQuestions }} soal</span>
                  <span class="text-slate-200 hidden xs:inline">&bull;</span>
                  <span
                    class="text-[11px] font-bold px-2.5 py-0.5 rounded-md uppercase"
                    :class="currentQuestion?.type === 'multiple_choice' ? 'bg-emerald-50 text-emerald-700 border border-emerald-100' : 'bg-purple-50 text-purple-700 border border-purple-100'"
                  >
                    {{ currentQuestion?.type === 'multiple_choice' ? 'PG' : 'Esai' }}
                  </span>
                </div>

                <!-- Sisi Kanan: Kontrol Zoom Font Di Atas Soal & Status Jawaban -->
                <div class="flex items-center gap-2 sm:gap-3">
                  <!-- Kontrol Zoom Huruf Di Atas Soal (Tampil di Desktop & Mobile) -->
                  <div class="flex items-center border border-slate-200 rounded-lg overflow-hidden bg-slate-50 text-xs shadow-2xs">
                    <button
                      @click="setFontSize('normal')"
                      class="px-2.5 py-1 font-bold transition-colors cursor-pointer"
                      :class="fontSizeMode === 'normal' ? 'bg-slate-800 text-white' : 'text-slate-600 hover:bg-slate-200'"
                      title="Ukuran Huruf Standar"
                    >
                      A
                    </button>
                    <button
                      @click="setFontSize('large')"
                      class="px-2.5 py-1 font-bold transition-colors cursor-pointer"
                      :class="fontSizeMode === 'large' ? 'bg-slate-800 text-white' : 'text-slate-600 hover:bg-slate-200'"
                      title="Ukuran Huruf Sedang"
                    >
                      A+
                    </button>
                    <button
                      @click="setFontSize('xl')"
                      class="px-2.5 py-1 font-bold transition-colors cursor-pointer"
                      :class="fontSizeMode === 'xl' ? 'bg-slate-800 text-white' : 'text-slate-600 hover:bg-slate-200'"
                      title="Ukuran Huruf Besar"
                    >
                      A++
                    </button>
                  </div>

                  <!-- Status Jawaban -->
                  <span v-if="currentAnswer?.is_doubtful" class="text-xs font-bold text-amber-900 bg-amber-50 border border-amber-200 px-2.5 py-1 rounded-lg flex items-center gap-1.5">
                    <span>Ragu-Ragu</span>
                  </span>
                  <span v-else-if="currentAnswer?.selected_key" class="text-xs font-bold text-emerald-700 bg-emerald-50 border border-emerald-100 px-2.5 py-1 rounded-lg flex items-center gap-1.5">
                    <span>{{ currentAnswer.selected_key }}</span>
                  </span>
                  <span v-else class="text-xs text-slate-400 font-medium hidden sm:inline">
                    Belum dijawab
                  </span>

                  <!-- Tombol Hapus Pilihan Cepat -->
                  <button
                    v-if="currentAnswer?.selected_key"
                    @click="clearCurrentOption"
                    class="p-1 text-slate-400 hover:text-red-600 hover:bg-red-50 rounded-md transition-colors cursor-pointer"
                    title="Hapus Pilihan Jawaban"
                  >
                    <RotateCcw class="w-3.5 h-3.5" />
                  </button>
                </div>
              </div>

              <!-- Media Stimulus Soal (Jika Ada) -->
              <div v-if="hasMedia(currentQuestion)" class="p-4 rounded-xl bg-slate-50 border border-slate-200 space-y-3">
                <div class="flex items-center gap-1.5 text-xs font-bold uppercase tracking-wider text-slate-500">
                  <Info class="w-3.5 h-3.5 text-slate-400" />
                  <span>Lampiran Stimulus Soal</span>
                </div>

                <!-- Audio Stimulus -->
                <div v-if="isAudioMedia(currentQuestion)" class="flex items-center gap-3">
                  <div class="w-9 h-9 rounded-lg bg-emerald-100 text-emerald-700 flex items-center justify-center shrink-0">
                    <Volume2 class="w-4 h-4" />
                  </div>
                  <audio
                    :src="resolveMediaUrl(currentQuestion.media_url)"
                    controls
                    class="w-full max-w-md h-9"
                    @error="handleMediaLoadError($event, currentQuestion.media_url)"
                  ></audio>
                </div>

                <!-- Gambar Stimulus -->
                <div v-else class="relative inline-block max-w-full">
                  <img
                    :src="resolveMediaUrl(currentQuestion.media_url)"
                    alt="Stimulus Soal"
                    class="rounded-lg border border-slate-200 max-h-80 w-auto object-contain cursor-zoom-in bg-white p-1 hover:shadow-xs transition-shadow"
                    @click="zoomedImage = resolveMediaUrl(currentQuestion.media_url)"
                    @error="handleMediaLoadError($event, currentQuestion.media_url)"
                  />
                  <button
                    type="button"
                    @click="zoomedImage = resolveMediaUrl(currentQuestion.media_url)"
                    class="mt-2 text-xs font-semibold text-emerald-600 hover:text-emerald-800 flex items-center gap-1 cursor-pointer"
                  >
                    <ZoomIn class="w-3.5 h-3.5" />
                    <span>Klik untuk memperbesar gambar</span>
                  </button>
                </div>
              </div>

              <!-- Teks Pertanyaan (Prompt dengan KaTeX & BiDi) -->
              <div
                class="text-slate-900 font-normal select-text leading-relaxed py-1"
                :class="fontClass"
                dir="auto"
                v-html="renderMathAndText(currentQuestion?.prompt || '')"
              ></div>

              <!-- Opsi Pilihan Ganda -->
              <div v-if="currentQuestion?.type === 'multiple_choice'" class="space-y-3 pt-2">
                <div
                  v-for="opt in currentQuestion.options"
                  :key="opt.key"
                  @click="selectOption(opt.key)"
                  class="p-4 rounded-xl border-2 transition-all cursor-pointer flex items-start gap-3.5 text-left group select-none"
                  :class="currentAnswer?.selected_key === opt.key
                    ? 'border-emerald-600 bg-emerald-50/60 shadow-2xs'
                    : 'border-slate-200 bg-white hover:border-slate-300 hover:bg-slate-50/80'"
                >
                  <!-- Badge Huruf Opsi -->
                  <div
                    class="w-8 h-8 rounded-lg font-extrabold text-sm flex items-center justify-center shrink-0 transition-all mt-0.5"
                    :class="currentAnswer?.selected_key === opt.key
                      ? 'bg-emerald-600 text-white shadow-2xs'
                      : 'bg-slate-100 text-slate-700 border border-slate-200 group-hover:bg-slate-200'"
                  >
                    {{ opt.key }}
                  </div>

                  <!-- Teks Isi Opsi -->
                  <div class="flex-1 min-w-0 pt-0.5">
                    <div
                      class="text-slate-800"
                      :class="fontClass"
                      dir="auto"
                      v-html="renderMathAndText(opt.text)"
                    ></div>
                    <div v-if="opt.image_url" class="mt-2.5">
                      <img
                        :src="resolveMediaUrl(opt.image_url)"
                        alt="Gambar Opsi"
                        class="max-h-48 rounded-lg border border-slate-200 object-contain bg-white p-1"
                        @error="handleMediaLoadError($event, opt.image_url)"
                      />
                    </div>
                  </div>

                  <!-- Indikator Centang Terpilih -->
                  <div v-if="currentAnswer?.selected_key === opt.key" class="shrink-0 text-emerald-600 pt-1">
                    <CheckCircle2 class="w-5 h-5 fill-emerald-600 text-white" />
                  </div>
                </div>
              </div>

              <!-- Input Jawaban Esai -->
              <div v-else-if="currentQuestion?.type === 'essay'" class="space-y-2 pt-2">
                <label class="block text-xs font-bold uppercase tracking-wider text-slate-600">
                  Lembar Jawaban Uraian:
                </label>
                <textarea
                  :value="currentAnswer?.student_answer || ''"
                  @input="updateEssayAnswer($event.target.value)"
                  rows="9"
                  dir="auto"
                  placeholder="Ketikkan uraian jawaban Anda secara runtut dan jelas di sini..."
                  class="w-full rounded-xl border border-slate-300 p-4 font-normal text-slate-900 focus:outline-hidden focus:ring-2 focus:ring-emerald-600 focus:border-emerald-600 transition-all bg-white"
                  :class="fontClass"
                ></textarea>
                <div class="flex items-center justify-end text-xs text-slate-500 pt-1">
                  <span class="font-semibold">{{ (currentAnswer?.student_answer || '').length }} karakter</span>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- DOCKED NAVIGATION BOTTOM BAR (RESPONSIF, ERGONOMIS) -->
        <footer class="h-16 border-t border-slate-200 bg-white px-4 sm:px-8 flex items-center justify-between gap-2 shrink-0 shadow-2xs z-30">
          <!-- Tombol Sebelumnya -->
          <button
            @click="prevQuestion"
            :disabled="currentQuestionIndex === 0"
            class="inline-flex items-center gap-1.5 sm:gap-2 px-3.5 sm:px-5 py-2.5 rounded-xl border border-slate-300 bg-white text-slate-700 font-bold text-xs hover:bg-slate-50 disabled:opacity-30 disabled:cursor-not-allowed transition-colors cursor-pointer shadow-2xs"
          >
            <ChevronLeft class="w-4 h-4" />
          </button>

          <!-- Tombol Ragu-Ragu (Khas CBT Resmi) -->
          <button
            @click="toggleDoubtful"
            class="inline-flex items-center gap-1.5 sm:gap-2 px-4 sm:px-6 py-2.5 rounded-xl text-xs font-bold border transition-all cursor-pointer shadow-2xs"
            :class="currentAnswer?.is_doubtful
              ? 'bg-amber-400 border-amber-500 text-slate-950 font-black ring-1 ring-amber-500'
              : 'bg-white border-slate-300 text-slate-700 hover:bg-slate-50'"
          >
            <Flag class="w-4 h-4" :class="{ 'fill-slate-950': currentAnswer?.is_doubtful }" />
            <span>{{ currentAnswer?.is_doubtful ? 'Ragu-Ragu' : 'Tandai Ragu' }}</span>
          </button>

          <!-- Tombol Selanjutnya / Kumpulkan Ujian -->
          <button
            @click="nextQuestion"
            class="inline-flex items-center gap-1.5 sm:gap-2 px-4 sm:px-6 py-2.5 rounded-xl text-white font-bold text-xs transition-all cursor-pointer shadow-2xs"
            :class="currentQuestionIndex === totalQuestions - 1
              ? 'bg-emerald-600 hover:bg-emerald-700 shadow-emerald-600/20'
              : 'bg-emerald-600 hover:bg-emerald-700 shadow-emerald-600/20'"
          >
            <span>{{ currentQuestionIndex === totalQuestions - 1 ? 'Selesai' : '' }}</span>
            <ChevronRight v-if="currentQuestionIndex < totalQuestions - 1" class="w-4 h-4" />
          </button>
        </footer>
      </main>

      <!-- KOLOM KANAN (DESKTOP >= xl / 1280px): CBT CONTROL SIDEBAR -->
      <aside class="hidden xl:flex w-84 h-full border-l border-slate-200 bg-white flex-col shrink-0 overflow-y-auto">
        <!-- 1. IDENTITAS PESERTA & RUANG UJIAN -->
        <div class="p-4 border-b border-slate-100 bg-slate-50/50 space-y-2.5">
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-bold uppercase tracking-wider text-slate-500">Identitas Peserta</span>
            <span class="text-[10px] font-bold px-2 py-0.5 rounded bg-emerald-50 text-emerald-700 border border-emerald-200">
              Sesi Aktif
            </span>
          </div>
          <div class="space-y-1">
            <p class="text-xs font-bold text-slate-900 truncate">{{ sheetData?.student_name }}</p>
            <div class="flex items-center gap-2 text-[11px] text-slate-500">
              <span>Ruang: {{ sheetData?.room_name || 'Lab Komputer' }}</span>
              <span>&bull;</span>
              <span>Meja #{{ sheetData?.seat_number || '-' }}</span>
            </div>
          </div>
        </div>

        <!-- 2. KEMAJUAN PENGERJAAN (BERSIH TANPA KOTAK FILTER) -->
        <div class="p-4 border-b border-slate-100 space-y-2.5">
          <div class="flex items-center justify-between text-xs font-bold text-slate-800">
            <span>Kemajuan Pengerjaan</span>
            <span class="text-emerald-700">{{ answeredCount }} / {{ totalQuestions }} ({{ progressPercentage }}%)</span>
          </div>
          <div class="w-full bg-slate-100 h-2 rounded-full overflow-hidden">
            <div
              class="bg-emerald-600 h-full transition-all duration-300 rounded-full"
              :style="{ width: progressPercentage + '%' }"
            ></div>
          </div>
        </div>

        <!-- 3. KISI NOMOR SOAL LENGKAP -->
        <div class="flex-1 overflow-y-auto p-4 space-y-2">
          <div class="flex items-center justify-between text-xs font-bold text-slate-700">
            <span>Daftar Nomor Soal</span>
            <span class="text-[11px] font-normal text-slate-400">Pilih untuk melompat</span>
          </div>

          <div class="grid grid-cols-5 gap-2 pt-1">
            <button
              v-for="(q, idx) in questions"
              :key="q.id"
              @click="goToQuestion(idx)"
              class="h-11 rounded-xl text-xs transition-all relative flex items-center justify-center cursor-pointer"
              :class="getPaletteItemState(q, idx).styleClass"
              :title="`Buka Soal #${idx + 1}`"
            >
              <span>{{ idx + 1 }}</span>
              <span
                v-if="getPaletteItemState(q, idx).badge"
                class="absolute bottom-0.5 right-1 text-[9px] font-black uppercase opacity-90"
              >
                {{ getPaletteItemState(q, idx).badge }}
              </span>
            </button>
          </div>
        </div>

        <!-- 4. KETERANGAN STATUS WARNA -->
        <div class="p-3.5 border-t border-slate-100 bg-slate-50/40 text-xs text-slate-600 space-y-1.5 shrink-0">
          <div class="flex items-center justify-between">
            <div class="flex items-center gap-2">
              <span class="w-3 h-3 rounded bg-emerald-600"></span>
              <span>Sudah Dijawab</span>
            </div>
            <span class="font-bold text-slate-800">{{ answeredCount }}</span>
          </div>
          <div class="flex items-center justify-between">
            <div class="flex items-center gap-2">
              <span class="w-3 h-3 rounded bg-amber-400 border border-amber-500"></span>
              <span>Ragu-Ragu</span>
            </div>
            <span class="font-bold text-slate-800">{{ doubtfulCount }}</span>
          </div>
          <div class="flex items-center justify-between">
            <div class="flex items-center gap-2">
              <span class="w-3 h-3 rounded bg-slate-100 border border-slate-300"></span>
              <span>Belum Dijawab</span>
            </div>
            <span class="font-bold text-slate-800">{{ unansweredCount }}</span>
          </div>
        </div>

        <!-- 5. PANEL AKSI & KUMPULKAN UJIAN UTAMA -->
        <div class="p-4 border-t border-slate-200 bg-white space-y-3 shrink-0">
          <button
            @click="openFinishModal"
            class="w-full py-3 rounded-xl font-bold text-xs text-white transition-all flex items-center justify-center gap-2 cursor-pointer shadow-xs"
            :class="canFinishExam ? 'bg-emerald-600 hover:bg-emerald-700 shadow-emerald-600/20' : 'bg-slate-400 hover:bg-slate-500'"
          >
            <span>Selesai</span>
          </button>
        </div>
      </aside>
    </div>

    <!-- 4. SLIDE-OVER DRAWER KISI SOAL (MOBILE & TABLET < xl) -->
    <div
      v-if="showPaletteDrawer"
      class="fixed inset-0 z-50 flex justify-end bg-slate-900/40 backdrop-blur-2xs xl:hidden"
      @click.self="showPaletteDrawer = false"
    >
      <div class="w-80 max-w-[85vw] bg-white h-full shadow-2xl flex flex-col justify-between">
        <!-- Header Drawer -->
        <div class="p-4 border-b border-slate-200 flex items-center justify-between shrink-0 bg-slate-50/60">
          <div>
            <h2 class="text-xs font-bold uppercase tracking-wider text-slate-900">
              Daftar Nomor Soal
            </h2>
            <p class="text-[11px] text-slate-500">
              {{ answeredCount }} dari {{ totalQuestions }} terjawab ({{ progressPercentage }}%)
            </p>
          </div>
          <button
            @click="showPaletteDrawer = false"
            class="p-1 rounded-lg hover:bg-slate-200 text-slate-500 cursor-pointer"
          >
            <X class="w-5 h-5" />
          </button>
        </div>

        <!-- Identitas Peserta di Drawer Mobile (RESPONSIVE ENHANCEMENT) -->
        <div class="p-4 border-b border-slate-100 bg-slate-50/70 space-y-2 shrink-0">
          <div class="flex items-center justify-between">
            <span class="text-[10px] font-bold uppercase tracking-wider text-slate-500">Identitas Peserta</span>
            <span class="text-[10px] font-bold px-2 py-0.5 rounded bg-emerald-50 text-emerald-700 border border-emerald-200">
              Sesi Aktif
            </span>
          </div>
          <div class="space-y-0.5">
            <p class="text-xs font-bold text-slate-900 truncate">{{ sheetData?.student_name }}</p>
            <div class="flex items-center gap-2 text-[11px] text-slate-500">
              <span>Ruang: {{ sheetData?.room_name || 'Lab Komputer' }}</span>
              <span>&bull;</span>
              <span>Meja #{{ sheetData?.seat_number || '-' }}</span>
            </div>
          </div>
        </div>

        <!-- Kemajuan Pengerjaan di Drawer Mobile (BERSIH TANPA KOTAK FILTER) -->
        <div class="px-4 py-3 border-b border-slate-100 bg-white shrink-0 space-y-2">
          <div class="flex items-center justify-between text-xs font-bold text-slate-800">
            <span>Kemajuan Pengerjaan</span>
            <span class="text-emerald-700">{{ progressPercentage }}%</span>
          </div>
          <div class="w-full bg-slate-100 h-2 rounded-full overflow-hidden">
            <div
              class="bg-emerald-600 h-full transition-all duration-300 rounded-full"
              :style="{ width: progressPercentage + '%' }"
            ></div>
          </div>
        </div>

        <!-- Kisi Soal Mobile -->
        <div class="flex-1 overflow-y-auto p-4">
          <div class="grid grid-cols-5 gap-2">
            <button
              v-for="(q, idx) in questions"
              :key="q.id"
              @click="goToQuestion(idx)"
              class="h-11 rounded-xl text-xs transition-all relative flex items-center justify-center cursor-pointer"
              :class="getPaletteItemState(q, idx).styleClass"
            >
              <span>{{ idx + 1 }}</span>
              <span
                v-if="getPaletteItemState(q, idx).badge"
                class="absolute bottom-0.5 right-1 text-[9px] font-black uppercase opacity-90"
              >
                {{ getPaletteItemState(q, idx).badge }}
              </span>
            </button>
          </div>
        </div>

        <!-- Footer Drawer Mobile -->
        <div class="p-4 border-t border-slate-200 bg-slate-50/50 space-y-3 shrink-0"> 
          <div class="space-y-1 text-xs text-slate-600">
            <div class="flex items-center justify-between">
              <span class="flex items-center gap-2">
                <span class="w-3 h-3 rounded bg-emerald-600"></span>
                <span>Sudah Dijawab</span>
              </span>
              <span class="font-bold text-slate-800">{{ answeredCount }}</span>
            </div>
            <div class="flex items-center justify-between">
              <span class="flex items-center gap-2">
                <span class="w-3 h-3 rounded bg-amber-400 border border-amber-500"></span>
                <span>Ragu-Ragu</span>
              </span>
              <span class="font-bold text-slate-800">{{ doubtfulCount }}</span>
            </div>
            <div class="flex items-center justify-between">
              <span class="flex items-center gap-2">
                <span class="w-3 h-3 rounded bg-slate-100 border border-slate-300"></span>
                <span>Belum Dijawab</span>
              </span>
              <span class="font-bold text-slate-800">{{ unansweredCount }}</span>
            </div>
          </div>

          <button
            @click="showPaletteDrawer = false; openFinishModal()"
            class="w-full py-2.5 rounded-xl text-xs font-bold text-white bg-emerald-600 hover:bg-emerald-700 transition-colors flex items-center justify-center gap-2 cursor-pointer shadow-xs"
          >
            <span>Selesai</span>
          </button>
        </div>
      </div>
    </div>



    <!-- 6. MODAL KONFIRMASI SELESAI UJIAN -->
    <BaseModal
      :show="showFinishModal"
      @close="showFinishModal = false"
      maxWidth="max-w-lg"
      :title="canFinishExam ? 'Konfirmasi Pengumpulan Ujian' : 'Durasi Minimal Belum Terpenuhi'"
    >
      <!-- Kasus 1: Durasi Minimal Belum Terpenuhi -->
      <div v-if="!canFinishExam" class="space-y-4">
        <div class="p-4 rounded-xl bg-amber-50 border border-amber-200 text-amber-900 flex items-start gap-3">
          <AlertTriangle class="w-5 h-5 text-amber-600 shrink-0 mt-0.5" />
          <div class="text-xs leading-relaxed space-y-1">
            <p class="font-bold text-sm text-amber-950">Ujian Belum Dapat Dikumpulkan</p>
            <p>
              Panitia menetapkan aturan durasi minimal pengerjaan adalah <strong>{{ minDurationMinutes }} menit</strong>. Anda baru dapat menyerahkan lembar ujian setelah waktu minimal ini terpenuhi.
            </p>
          </div>
        </div>

        <div class="p-4 rounded-xl border border-slate-200 bg-slate-50 text-center space-y-1">
          <span class="text-xs text-slate-500 font-medium">Sisa Waktu Tunggu Minimal:</span>
          <div class="font-mono font-extrabold text-2xl text-slate-900">
            {{ formattedMinWaitTime }}
          </div>
        </div>
      </div>

      <!-- Kasus 2: Durasi Minimal Terpenuhi (Siap Kirim) -->
      <div v-else class="space-y-5">
        <div class="grid grid-cols-3 gap-3 text-center">
          <div class="p-3 rounded-xl bg-emerald-50 border border-emerald-200">
            <span class="text-[11px] text-emerald-700 font-semibold block">Terjawab</span>
            <span class="text-xl font-extrabold text-emerald-900">{{ answeredCount }}</span>
          </div>
          <div class="p-3 rounded-xl bg-amber-50 border border-amber-200">
            <span class="text-[11px] text-amber-700 font-semibold block">Ragu-Ragu</span>
            <span class="text-xl font-extrabold text-amber-900">{{ doubtfulCount }}</span>
          </div>
          <div class="p-3 rounded-xl bg-slate-100 border border-slate-200">
            <span class="text-[11px] text-slate-600 font-semibold block">Belum Dijawab</span>
            <span class="text-xl font-extrabold text-slate-800">{{ unansweredCount }}</span>
          </div>
        </div>

        <!-- Peringatan jika ada soal belum dijawab atau masih ragu -->
        <div v-if="unansweredCount > 0 || doubtfulCount > 0" class="p-3.5 rounded-xl bg-amber-50 border border-amber-200 text-amber-900 text-xs flex items-start gap-2.5">
          <AlertTriangle class="w-4 h-4 text-amber-600 shrink-0 mt-0.5" />
          <div class="leading-snug">
            <span class="font-bold">Perhatian:</span> Masih ada <strong>{{ unansweredCount }} soal belum dijawab</strong> dan <strong>{{ doubtfulCount }} soal ditandai ragu-ragu</strong>. Pastikan Anda telah meninjau kembali lembar jawaban Anda.
          </div>
        </div>

        <!-- Checkbox Persetujuan Pengiriman -->
        <label class="flex items-start gap-3 p-3.5 rounded-xl border border-slate-200 bg-slate-50 cursor-pointer">
          <input
            type="checkbox"
            v-model="isFinishConfirmed"
            class="mt-0.5 rounded border-slate-300 text-emerald-600 focus:ring-emerald-500 cursor-pointer w-4 h-4"
          />
          <span class="text-xs text-slate-700 leading-normal select-none">
            Saya telah memeriksa seluruh jawaban dan secara sadar mengonfirmasi untuk menyelesaikan serta mengumpulkan lembar ujian ini. Setelah diserahkan, lembar ujian tidak dapat diubah kembali.
          </span>
        </label>
      </div>

      <template #footer>
        <div v-if="!canFinishExam" class="flex justify-end w-full">
          <button
            type="button"
            @click="showFinishModal = false"
            class="px-5 py-2.5 rounded-xl text-xs font-bold text-white bg-slate-800 hover:bg-slate-900 transition-colors cursor-pointer shadow-xs"
          >
            Lanjutkan Mengerjakan
          </button>
        </div>
        <div v-else class="flex items-center justify-end gap-3 w-full">
          <button
            type="button"
            @click="showFinishModal = false"
            class="px-4 py-2.5 rounded-xl text-xs font-bold text-slate-700 bg-slate-100 hover:bg-slate-200 transition-colors cursor-pointer"
          >
            Kembali Memeriksa
          </button>
          <button
            type="button"
            @click="submitFinishExam"
            :disabled="!isFinishConfirmed || isSubmittingFinish"
            class="px-5 py-2.5 rounded-xl text-xs font-bold text-white bg-emerald-600 hover:bg-emerald-700 disabled:opacity-40 disabled:cursor-not-allowed transition-colors cursor-pointer shadow-xs inline-flex items-center gap-2"
          >
            <span v-if="isSubmittingFinish">Mengirimkan Jawaban...</span>
            <span v-else>Ya, Kirim Lembar Ujian</span>
          </button>
        </div>
      </template>
    </BaseModal>

    <!-- LAYAR PELINDUNG SAAT JENDELA KEHILANGAN FOKUS / PERINGATAN AKTIF -->
    <div
      v-if="!isHardLocked && !isDisqualified && sheetData && (isWindowUnfocused || showTabViolationModal)"
      class="fixed inset-0 z-[44] bg-slate-950/95 backdrop-blur-md flex items-center justify-center p-4 select-none"
    >
      <div class="max-w-md w-full bg-slate-900 border border-amber-500/50 rounded-2xl p-6 text-center text-white space-y-3 shadow-2xl">
        <ShieldAlert class="w-10 h-10 text-amber-400 mx-auto" />
        <h3 class="text-base font-bold text-white">Soal Disembunyikan Sementara</h3>
        <p class="text-xs text-slate-300 leading-relaxed">
          Jendela ujian kehilangan fokus. Kembalikan fokus ke halaman ujian segera sebelum sesi terkunci otomatis.
        </p>
      </div>
    </div>

    <!-- 7. MODAL PERINGATAN DISIPLIN UJIAN (PERINGATAN PERTAMA) -->
    <BaseModal
      :show="showTabViolationModal && !isHardLocked"
      :closeOnEsc="false"
      :showCloseButton="false"
      @close="warningCountdown === 0 ? (showTabViolationModal = false) : null"
      maxWidth="max-w-md"
      title="Peringatan Disiplin Ujian (1 dari 2)"
    >
      <div class="space-y-4">
        <div class="p-4 rounded-xl bg-amber-50 border border-amber-200 text-amber-950 flex items-start gap-3">
          <ShieldAlert class="w-5 h-5 text-amber-600 shrink-0 mt-0.5" />
          <div class="text-xs leading-relaxed space-y-1">
            <p class="font-bold text-sm text-amber-950">Peringatan Pertama: Berpindah Jendela / Aplikasi</p>
            <p>
              Sistem mencatat Anda meninggalkan jendela ujian. Kejadian ini telah dicatat di log server pengawas ruangan.
            </p>
            <div class="p-2.5 rounded-lg bg-red-50 border border-red-200 text-red-900 mt-2 font-semibold">
              Perhatian: Ini adalah satu-satunya kesempatan toleransi Anda. Jika Anda berpindah tab atau keluar aplikasi sekali lagi, lembar ujian akan LANGSUNG TERKUNCI PERMANEN dan hanya dapat dibuka oleh Pengawas Ruang.
            </div>
          </div>
        </div>
      </div>

      <template #footer>
        <div class="flex justify-end w-full">
          <button
            type="button"
            @click="showTabViolationModal = false"
            :disabled="warningCountdown > 0"
            class="px-5 py-2.5 rounded-xl text-xs font-bold text-white transition-colors cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed"
            :class="warningCountdown > 0 ? 'bg-slate-400' : 'bg-slate-900 hover:bg-black'"
          >
            {{ warningCountdown > 0 ? `Memahami Peringatan (${warningCountdown}s)` : 'Saya Mengerti & Berjanji Disiplin' }}
          </button>
        </div>
      </template>
    </BaseModal>

    <!-- HARD LOCKOUT OVERLAY (INTEGRITAS PELANGGARAN UJIAN) -->
    <div
      v-if="isHardLocked"
      class="fixed inset-0 z-50 bg-slate-950/95 backdrop-blur-md flex items-center justify-center p-4 sm:p-6 select-none"
    >
      <div class="max-w-lg w-full bg-slate-900 border-2 border-red-600/80 rounded-2xl shadow-2xl p-6 sm:p-8 text-center text-white space-y-6">
        <!-- Icon Gembok Terkunci Berkedip -->
        <div class="relative w-20 h-20 mx-auto flex items-center justify-center">
          <div class="absolute inset-0 rounded-full bg-red-600/20 animate-ping"></div>
          <div class="relative w-20 h-20 rounded-full bg-red-600/30 border-2 border-red-500 flex items-center justify-center shadow-lg">
            <Lock class="w-10 h-10 text-red-400" />
          </div>
        </div>

        <!-- Judul & Subjudul -->
        <div class="space-y-2">
          <span class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full text-xs font-black tracking-widest uppercase bg-red-500/20 text-red-300 border border-red-500/40">
            Sesi Dibekukan Sistem
          </span>
          <h2 class="text-xl sm:text-2xl font-black tracking-tight text-white">
            Ujian Terkunci Karena Pelanggaran
          </h2>
          <p class="text-xs sm:text-sm text-slate-300 leading-relaxed">
            Sistem mendeteksi aktivitas yang melanggar disiplin ujian sekolah. Lembar pengerjaan dibekukan sementara demi menjaga keadilan ujian.
          </p>
        </div>

        <!-- Rincian Workstation Siswa -->
        <div class="bg-slate-950/80 rounded-xl border border-slate-800 p-4 text-xs space-y-2.5 text-left">
          <div class="flex items-center justify-between border-b border-slate-800 pb-2">
            <span class="text-slate-400">Nomor Meja:</span>
            <span class="font-bold text-amber-400 text-sm">#{{ sheetData?.seat_number || '-' }}</span>
          </div>
          <div class="flex items-center justify-between border-b border-slate-800 pb-2">
            <span class="text-slate-400">Peserta:</span>
            <span class="font-semibold text-white">{{ sheetData?.student_name }} ({{ sheetData?.class_name }})</span>
          </div>
          <div class="flex items-center justify-between border-b border-slate-800 pb-2">
            <span class="text-slate-400">Ruangan & Sesi:</span>
            <span class="text-slate-200">{{ sheetData?.room_name }} - {{ sheetData?.session_name }}</span>
          </div>
          <div class="flex items-start justify-between pt-0.5">
            <span class="text-slate-400 shrink-0">Alasan Kunci:</span>
            <span class="font-bold text-red-400 text-right text-[11px]">{{ lockoutReason }}</span>
          </div>
        </div>

        <!-- Indikator Polling Live Otomatis & Tombol Cek Manual -->
        <div class="pt-2 flex flex-col sm:flex-row items-center justify-center gap-3 text-xs text-slate-400">
          <div class="flex items-center gap-2">
            <RefreshCw class="w-3.5 h-3.5 animate-spin text-emerald-400" />
            <span>Memeriksa otomatis tiap 3 detik...</span>
          </div>
          <button
            type="button"
            @click="checkLockStatusNow"
            :disabled="isCheckingLock"
            class="px-3.5 py-1.5 rounded-lg bg-slate-800 hover:bg-slate-700 text-slate-200 border border-slate-700 font-medium transition-colors cursor-pointer text-xs flex items-center gap-1.5 disabled:opacity-50"
          >
            <RefreshCw class="w-3 h-3" :class="{ 'animate-spin': isCheckingLock }" />
            <span>Periksa Ulang Sekarang</span>
          </button>
        </div>
      </div>
    </div>

    <!-- PEMULIHAN JAWABAN LOKAL SETELAH F5 / BROWSER CRASH -->
    <BaseModal
      :show="showLocalRecoveryModal"
      @close="discardLocalRecovery"
      maxWidth="max-w-md"
      title="Pulihkan Jawaban dari Perangkat Ini?"
    >
      <div class="space-y-4">
        <div class="p-4 rounded-xl bg-amber-50 border border-amber-200 text-amber-950 flex items-start gap-3">
          <RotateCcw class="w-5 h-5 text-amber-600 shrink-0 mt-0.5" />
          <div class="text-xs leading-relaxed space-y-1">
            <p class="font-bold text-sm">Ditemukan {{ localRecoveryCount }} jawaban lokal yang lebih baru.</p>
            <p>
              Jawaban ini kemungkinan berasal dari sesi sebelum halaman dimuat ulang atau koneksi terputus. Pilih
              <strong>Gunakan Jawaban Perangkat</strong> agar jawaban tersebut dikirim ulang ke server.
            </p>
          </div>
        </div>
        <p class="text-[11px] text-slate-500 leading-relaxed">
          Jika Anda memilih data server, cache lokal yang lebih lama akan dibuang dan tidak dapat dipulihkan.
        </p>
      </div>

      <template #footer>
        <div class="flex flex-col sm:flex-row justify-end gap-2 w-full">
          <button
            type="button"
            @click="discardLocalRecovery"
            class="px-4 py-2.5 rounded-xl text-xs font-bold text-slate-700 bg-slate-100 hover:bg-slate-200 transition-colors cursor-pointer"
          >
            Abaikan, Pakai Data Server
          </button>
          <button
            type="button"
            @click="applyLocalRecovery"
            class="px-4 py-2.5 rounded-xl text-xs font-bold text-white bg-emerald-600 hover:bg-emerald-700 transition-colors cursor-pointer shadow-xs"
          >
            Gunakan Jawaban Perangkat
          </button>
        </div>
      </template>
    </BaseModal>

    <!-- 8. OVERLAY ZOOM GAMBAR STIMULUS -->
    <div
      v-if="zoomedImage"
      class="fixed inset-0 z-50 flex items-center justify-center bg-slate-950/80 backdrop-blur-2xs p-4"
      @click.self="zoomedImage = null"
    >
      <div class="relative max-w-4xl max-h-[90vh] bg-white rounded-2xl p-2 shadow-2xl">
        <button
          @click="zoomedImage = null"
          class="absolute top-4 right-4 w-9 h-9 rounded-full bg-slate-900 text-white flex items-center justify-center hover:bg-slate-800 cursor-pointer shadow-md z-10"
        >
          <X class="w-5 h-5" />
        </button>
        <img
          :src="resolveMediaUrl(zoomedImage)"
          alt="Perbesaran Gambar"
          class="max-w-full max-h-[85vh] rounded-xl object-contain"
          @error="handleMediaLoadError($event, zoomedImage)"
        />
      </div>
    </div>

    <!-- 9. OVERLAY DISKUALIFIKASI PENGAWAS -->
    <div
      v-if="isDisqualified"
      class="fixed inset-0 z-50 flex items-center justify-center bg-slate-950/95 p-4 text-white"
    >
      <div class="max-w-md w-full bg-slate-900 border border-red-500/50 rounded-2xl p-6 text-center space-y-4 shadow-2xl">
        <div class="w-16 h-16 rounded-full bg-red-500/20 text-red-400 mx-auto flex items-center justify-center border border-red-500/30">
          <ShieldAlert class="w-8 h-8" />
        </div>
        <h2 class="text-lg font-bold text-white">Sesi Ujian Dinonaktifkan</h2>
        <p class="text-xs text-slate-300 leading-relaxed">
          {{ disqualificationReason || 'Akses ujian Anda telah dihentikan oleh pengawas ruangan.' }}
        </p>
        <div class="pt-3">
          <button
            @click="leaveWorkspaceOfficially"
            class="px-5 py-2.5 rounded-xl text-xs font-bold bg-slate-800 hover:bg-slate-700 text-white transition-colors cursor-pointer border border-slate-700"
          >
            Kembali ke Portal Siswa
          </button>
        </div>
      </div>
    </div>
    <!-- 10. OVERLAY MODE LAYAR PENUH WAJIB -->
    <div
      v-if="isFullscreenRequiredModalVisible"
      class="fixed inset-0 z-45 bg-slate-950/90 backdrop-blur-xs flex items-center justify-center p-4 select-none"
    >
      <div class="max-w-md w-full bg-slate-900 border border-slate-700 rounded-2xl p-6 text-center text-white space-y-5 shadow-2xl">
        <div class="w-16 h-16 rounded-full bg-emerald-500/20 text-emerald-400 mx-auto flex items-center justify-center border border-emerald-500/30">
          <Maximize2 class="w-8 h-8" />
        </div>
        <div class="space-y-2">
          <h3 class="text-lg font-bold text-white">Mode Layar Penuh Diperlukan</h3>
          <p class="text-xs text-slate-300 leading-relaxed">
            Untuk menjaga ketertiban, keadilan, dan fokus ujian CBT, lembar pengerjaan soal hanya dapat diakses dalam mode Layar Penuh (Full Screen).
          </p>
        </div>
        <button
          type="button"
          @click="enterFullscreen"
          class="w-full py-3 px-4 rounded-xl text-xs font-bold bg-emerald-600 hover:bg-emerald-500 text-white transition-all cursor-pointer shadow-lg flex items-center justify-center gap-2"
        >
          <Maximize2 class="w-4 h-4" />
          <span>Aktifkan Layar Penuh Sekarang</span>
        </button>
      </div>
    </div>
  </div>
</template>

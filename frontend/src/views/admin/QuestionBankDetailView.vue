<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AdminLayout from '@/layouts/AdminLayout.vue'
import TeacherLayout from '@/layouts/TeacherLayout.vue'
import { assessmentApi } from '@/api/assessment'
import { uploadApi } from '@/api/upload'
import { useAuthStore } from '@/stores/auth'
import { useToastStore } from '@/stores/toast'
import { useConfirmStore } from '@/stores/confirm'
import BaseModal from '@/components/common/BaseModal.vue'
import {
  renderMathAndText,
  renderLatexOnly,
  ARABIC_PRESETS,
  JAVANESE_PRESETS,
  JAVANESE_PALETTE,
  transliterateLatinToJavanese,
  MATH_CATEGORIES
} from '@/utils/mathRenderer'
import {
  ArrowLeft,
  Plus,
  Edit3,
  Trash2,
  BookOpen,
  CheckCircle2,
  Image as ImageIcon,
  Check,
  X,
  FileText,
  Upload,
  Copy,
  Search,
  Layers,
  Download,
  FileSpreadsheet,
  AlertCircle,
  AlertTriangle,
  FolderArchive,
  RefreshCw,
  HelpCircle,
  Languages,
  Calculator,
  Table as TableIcon,
  LayoutGrid,
  Lock,
  Unlock
} from 'lucide-vue-next'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const toastStore = useToastStore()
const confirmStore = useConfirmStore()

// Dynamic Layout & Role Portal
const isTeacherPortal = computed(() => {
  return route.path.startsWith('/teacher') || (authStore.isTeacher && !authStore.isSuperAdmin)
})

const activeLayout = computed(() => {
  return isTeacherPortal.value ? TeacherLayout : AdminLayout
})

const banksBasePath = computed(() => {
  return isTeacherPortal.value ? '/teacher/question-banks' : '/admin/question-banks'
})

const bankId = computed(() => route.params.id)

// State Data Utama
const isLoading = ref(true)
const bankDetail = ref(null)

// Filter & Pencarian Butir Soal
const questionSearch = ref('')
const selectedTypeFilter = ref('all') // 'all' | 'multiple_choice' | 'essay'
const viewMode = ref('cards') // 'cards' | 'table'

// Helper ekstraksi & pembersihan tag gambar Markdown ![alt](url) pada teks soal/opsi
const MARKDOWN_IMAGE_REGEX = /!\[[^\]]*\]\(([^)]+)\)/g

const splitTextAndMarkdownImages = (rawText) => {
  if (!rawText || typeof rawText !== 'string') {
    return { text: '', images: [] }
  }
  const images = []
  const cleaned = rawText
    .replace(MARKDOWN_IMAGE_REGEX, (_, url) => {
      const cleanUrl = (url || '').trim()
      if (cleanUrl) images.push(cleanUrl)
      return ''
    })
    .replace(/\n{3,}/g, '\n\n')
    .trim()
  return { text: cleaned, images }
}

const stripMarkdownImages = (rawText) => splitTextAndMarkdownImages(rawText).text

const hasQuestionImage = (q) => {
  if (!q) return false
  if (q.media_type === 'image' && q.media_url) return true
  const p = q.prompt || ''
  return /!\[[^\]]*\]\([^)]+\)|<img\s+[^>]*src=/i.test(p)
}

const appendMarkdownImages = (baseText, extraImages = []) => {
  const cleanText = (baseText || '').trim()
  const validExtra = (extraImages || []).map(u => (u || '').trim()).filter(Boolean)
  if (validExtra.length === 0) return cleanText
  const mdBlock = validExtra.map(url => `![](${url})`).join('\n\n')
  return cleanText ? `${cleanText}\n\n${mdBlock}` : mdBlock
}

// Helper Mendapatkan Opsi Jawaban Benar untuk Ringkasan Tabel
const getCorrectOption = (q) => {
  if (q.type !== 'multiple_choice' || !q.options) return null
  return q.options.find(o => o.is_correct) || null
}

// State Modal Form Soal
const showQuestionModal = ref(false)
const isSavingQuestion = ref(false)
const questionModalMode = ref('create') // 'create' | 'edit'
const activeTab = ref('editor') // 'editor' | 'preview'
const promptTextareaRef = ref(null)

const createDefaultOptions = () => ([
  { key: 'A', text: '', is_correct: true, image_url: '', images: [] },
  { key: 'B', text: '', is_correct: false, image_url: '', images: [] },
  { key: 'C', text: '', is_correct: false, image_url: '', images: [] },
  { key: 'D', text: '', is_correct: false, image_url: '', images: [] }
])

// State Form Soal
const questionForm = ref({
  id: '',
  type: 'multiple_choice',
  prompt: '',
  media_type: 'none',
  media_url: '',
  stimulus_images: [],
  options: createDefaultOptions(),
  explanation: ''
})

// Upload State & Pelacak Upload Sesi Modal (untuk membersihkan berkas batal/terhapus sebelum simpan)
const isUploadingMedia = ref(false)
const isInsertingPromptImage = ref(false)
const isUploadingOptionImage = ref(null)
const sessionUploadedUrls = ref([])

// State & Modal Rumus KaTeX
const showMathHelperModal = ref(false)
const mathActiveTab = ref('shortcuts') // 'shortcuts', 'categories', 'playground'
const mathPlaygroundInput = ref('\\frac{-b \\pm \\sqrt{b^2 - 4ac}}{2a}')

// Pintasan Rumus KaTeX
const mathShortcuts = [
  { label: 'Pecahan', formula: '\\frac{a}{b}', snippet: '$\\frac{a}{b}$' },
  { label: 'Akar', formula: '\\sqrt{x}', snippet: '$\\sqrt{x}$' },
  { label: 'Pangkat', formula: 'x^2', snippet: '$x^2$' },
  { label: 'Subskrip', formula: 'x_1', snippet: '$x_1$' },
  { label: 'Pi', formula: '\\pi', snippet: '$\\pi$' },
  { label: 'Plus Minus', formula: '\\pm', snippet: '$\\pm$' },
  { label: 'Kurang Sama', formula: '\\le', snippet: '$\\le$' },
  { label: 'Lebih Sama', formula: '\\ge', snippet: '$\\ge$' },
  { label: 'Derajat', formula: '^{\\circ}', snippet: '$^{\\circ}$' },
  { label: 'Tak Hingga', formula: '\\infty', snippet: '$\\infty$' },
  { label: 'Kali', formula: '\\times', snippet: '$\\times$' },
  { label: 'Bagi', formula: '\\div', snippet: '$\\div$' },
  { label: 'Sudut', formula: '\\angle ABC', snippet: '$\\angle ABC$' },
  { label: 'Integral', formula: '\\int f(x) dx', snippet: '$\\int f(x) dx$' },
  { label: 'Blok Rumus', formula: 'f(x) = ax^2 + bx + c', snippet: '\n$$\nf(x) = ax^2 + bx + c\n$$\n' }
]

// State & Helper Aksara Arab
const showArabicHelperModal = ref(false)
const hasArabic = (text) => /[\u0600-\u06FF\u0750-\u077F\u0870-\u08FF\uFB50-\uFDFF\uFE70-\uFEFF]/.test(text || '')

const insertArabicPhrase = (item) => {
  const snippet = ` ${item.text} `
  const el = promptTextareaRef.value
  if (!el) {
    questionForm.value.prompt = (questionForm.value.prompt || '') + snippet
    return
  }
  const start = el.selectionStart ?? (questionForm.value.prompt || '').length
  const end = el.selectionEnd ?? (questionForm.value.prompt || '').length
  const current = questionForm.value.prompt || ''
  questionForm.value.prompt = current.slice(0, start) + snippet + current.slice(end)
  toastStore.success('Aksara Arab Disisipkan', `Lafadz "${item.label}" disisipkan ke butir soal.`)
  setTimeout(() => {
    el.focus()
    const newPos = start + snippet.length
    el.setSelectionRange(newPos, newPos)
  }, 50)
}

// State & Helper Aksara Jawa
const showJavaneseHelperModal = ref(false)
const javaneseActiveTab = ref('keyboard') // 'keyboard', 'transliteration', 'presets'
const latinInputForJavanese = ref('')
const transliteratedJavanese = computed(() => transliterateLatinToJavanese(latinInputForJavanese.value))
const javaneseVirtualInput = ref('')

const insertJavaneseText = (textToInsert) => {
  if (!textToInsert) return
  const snippet = ` ${textToInsert} `
  const el = promptTextareaRef.value
  if (!el) {
    questionForm.value.prompt = (questionForm.value.prompt || '') + snippet
    return
  }
  const start = el.selectionStart ?? (questionForm.value.prompt || '').length
  const end = el.selectionEnd ?? (questionForm.value.prompt || '').length
  const current = questionForm.value.prompt || ''
  questionForm.value.prompt = current.slice(0, start) + snippet + current.slice(end)
  toastStore.success('Aksara Jawa Disisipkan', `Teks aksara Jawa disisipkan ke butir soal.`)
  setTimeout(() => {
    el.focus()
    const newPos = start + snippet.length
    el.setSelectionRange(newPos, newPos)
  }, 50)
}

const appendToJavaneseVirtual = (char) => {
  javaneseVirtualInput.value += char
}

const clearJavaneseVirtual = () => {
  javaneseVirtualInput.value = ''
}

const backspaceJavaneseVirtual = () => {
  javaneseVirtualInput.value = javaneseVirtualInput.value.slice(0, -1)
}

const insertFromVirtualKeyboard = () => {
  if (!javaneseVirtualInput.value.trim()) return
  insertJavaneseText(javaneseVirtualInput.value.trim())
  javaneseVirtualInput.value = ''
  showJavaneseHelperModal.value = false
}

const insertFromTransliteration = () => {
  if (!transliteratedJavanese.value.trim()) return
  insertJavaneseText(transliteratedJavanese.value.trim())
  latinInputForJavanese.value = ''
  showJavaneseHelperModal.value = false
}

// Muat Detail Bank Soal & Daftar Soal
const fetchBankDetail = async () => {
  isLoading.value = true
  try {
    const res = await assessmentApi.getQuestionBank(bankId.value)
    bankDetail.value = res.data?.data || null
  } catch (err) {
    toastStore.error('Gagal Memuat Detail', 'Terjadi kesalahan saat memuat detail bank soal.')
    router.push('/admin/question-banks')
  } finally {
    isLoading.value = false
  }
}

onMounted(() => {
  fetchBankDetail()
})

// Ringkasan Soal
const questionStats = computed(() => {
  const list = bankDetail.value?.questions || []
  const total = list.length
  const mcCount = list.filter(q => q.type === 'multiple_choice').length
  const essayCount = list.filter(q => q.type === 'essay').length
  const mediaCount = list.filter(q => hasQuestionImage(q) || (q.media_type && q.media_type !== 'none')).length
  return { total, mcCount, essayCount, mediaCount }
})

// Filter Butir Soal
const filteredQuestions = computed(() => {
  const list = bankDetail.value?.questions || []
  return list.filter(q => {
    const matchesType = selectedTypeFilter.value === 'all' || q.type === selectedTypeFilter.value
    const query = questionSearch.value.toLowerCase().trim()
    const matchesSearch = !query ||
      q.prompt.toLowerCase().includes(query) ||
      (q.explanation && q.explanation.toLowerCase().includes(query)) ||
      (q.options && q.options.some(o => o.text && o.text.toLowerCase().includes(query)))
    return matchesType && matchesSearch
  })
})

// Toggle Status Bank Soal (Draft <-> Rilis)
const isTogglingStatus = ref(false)
const handleToggleStatus = async () => {
  if (!bankDetail.value) return
  if (bankDetail.value.is_locked) {
    toastStore.warning(
      'Bank Soal Terkunci',
      'Bank soal ini sedang ditautkan pada jadwal ujian aktif/selesai sehingga tidak dapat diubah ke draft.'
    )
    return
  }

  const nextStatus = bankDetail.value.status === 'rilis' ? 'draft' : 'rilis'
  const actionLabel = nextStatus === 'rilis' ? 'Rilis Bank Soal' : 'Kembalikan ke Draft'
  const message = nextStatus === 'rilis'
    ? `Rilis bank soal "${bankDetail.value.title}" agar siap ditautkan ke jadwal ujian sekolah?`
    : `Kembalikan bank soal "${bankDetail.value.title}" ke status Draft? Bank soal tidak akan muncul pada pilihan jadwal ujian.`

  const confirmed = await confirmStore.ask({
    title: actionLabel,
    message,
    confirmText: actionLabel,
    confirmVariant: nextStatus === 'rilis' ? 'primary' : 'warning'
  })
  if (!confirmed) return

  isTogglingStatus.value = true
  try {
    await assessmentApi.updateQuestionBankStatus(bankDetail.value.id, nextStatus)
    bankDetail.value.status = nextStatus
    toastStore.success('Status Diperbarui', `Bank soal kini berstatus ${nextStatus.toUpperCase()}.`)
  } catch (err) {
    toastStore.error('Gagal Mengubah Status', err.response?.data?.message || 'Terjadi kesalahan sistem saat mengubah status.')
  } finally {
    isTogglingStatus.value = false
  }
}

const hydrateQuestionToForm = (q, { asDuplicate = false } = {}) => {
  // Pertahankan posisi gambar Markdown ![...](...) di dalam prompt agar letaknya di awal/tengah/antar-paragraf tidak berubah saat edit/duplikasi
  const stimulusImages = []
  if (q.media_url && typeof q.media_url === 'string' && q.media_url.trim()) {
    stimulusImages.push(q.media_url.trim())
  }

  let opts = []
  if (q.options && q.options.length > 0) {
    opts = JSON.parse(JSON.stringify(q.options)).map(opt => {
      const parsedOpt = splitTextAndMarkdownImages(opt.text || '')
      const optImages = []
      if (opt.image_url && typeof opt.image_url === 'string' && opt.image_url.trim()) {
        optImages.push(opt.image_url.trim())
      }
      for (const imgUrl of parsedOpt.images) {
        if (!optImages.includes(imgUrl)) {
          optImages.push(imgUrl)
        }
      }
      return {
        ...opt,
        text: parsedOpt.text,
        image_url: optImages[0] || '',
        images: optImages
      }
    })
  } else {
    opts = createDefaultOptions()
  }

  return {
    id: asDuplicate ? '' : q.id,
    type: q.type,
    prompt: q.prompt || '',
    media_type: (q.media_type === 'image' && stimulusImages.length > 0) ? 'image' : 'none',
    media_url: stimulusImages[0] || '',
    stimulus_images: stimulusImages,
    options: opts,
    explanation: q.explanation || ''
  }
}

// Buka Modal Tambah Soal
const openCreateQuestionModal = () => {
  if (bankDetail.value?.is_locked) {
    toastStore.warning('Bank Soal Terkunci', 'Butir soal tidak dapat ditambahkan karena sedang digunakan jadwal ujian resmi.')
    return
  }
  questionModalMode.value = 'create'
  activeTab.value = 'editor'
  sessionUploadedUrls.value = []
  questionForm.value = {
    id: '',
    type: 'multiple_choice',
    prompt: '',
    media_type: 'none',
    media_url: '',
    stimulus_images: [],
    options: createDefaultOptions(),
    explanation: ''
  }
  showQuestionModal.value = true
}

// Buka Modal Edit Soal
const openEditQuestionModal = (q) => {
  if (bankDetail.value?.is_locked) {
    toastStore.warning('Bank Soal Terkunci', 'Butir soal tidak dapat diubah karena sedang digunakan jadwal ujian resmi.')
    return
  }
  questionModalMode.value = 'edit'
  activeTab.value = 'editor'
  sessionUploadedUrls.value = []
  questionForm.value = hydrateQuestionToForm(q, { asDuplicate: false })
  showQuestionModal.value = true
}

// Duplikasi / Salin Soal
const handleDuplicateQuestion = (q) => {
  if (bankDetail.value?.is_locked) {
    toastStore.warning('Bank Soal Terkunci', 'Butir soal tidak dapat disalin karena bank soal sedang digunakan jadwal ujian resmi.')
    return
  }
  questionModalMode.value = 'create'
  activeTab.value = 'editor'
  sessionUploadedUrls.value = []
  questionForm.value = hydrateQuestionToForm(q, { asDuplicate: true })
  showQuestionModal.value = true
  toastStore.info('Soal Disalin', 'Data butir soal disalin ke formulir pembuatan baru.')
}

// Tambah Opsi Jawaban
const addOption = () => {
  const letters = ['A', 'B', 'C', 'D', 'E', 'F']
  const nextKey = letters[questionForm.value.options.length] || `Opt${questionForm.value.options.length + 1}`
  questionForm.value.options.push({
    key: nextKey,
    text: '',
    is_correct: false,
    image_url: '',
    images: []
  })
}

// Hapus Opsi Jawaban
const removeOption = (idx) => {
  if (questionForm.value.options.length <= 2) {
    toastStore.error('Validasi Gagal', 'Minimal harus ada 2 pilihan jawaban.')
    return
  }
  const wasCorrect = questionForm.value.options[idx].is_correct
  questionForm.value.options.splice(idx, 1)

  const letters = ['A', 'B', 'C', 'D', 'E', 'F']
  questionForm.value.options.forEach((opt, i) => {
    opt.key = letters[i] || `Opt${i + 1}`
  })

  if (wasCorrect && questionForm.value.options.length > 0) {
    questionForm.value.options[0].is_correct = true
  }
}

// Set Kunci Jawaban Benar
const setCorrectOption = (idx) => {
  questionForm.value.options.forEach((opt, i) => {
    opt.is_correct = i === idx
  })
}

// Sisipkan Formula LaTeX ke Prompt di Posisi Kursor Aktif
const insertMathFormula = (snippet) => {
  const el = promptTextareaRef.value
  if (!el) {
    questionForm.value.prompt = (questionForm.value.prompt || '') + snippet
    showMathHelperModal.value = false
    toastStore.success('Rumus Disisipkan', 'Rumus KaTeX berhasil disisipkan.')
    return
  }

  const start = el.selectionStart || 0
  const end = el.selectionEnd || 0
  const text = questionForm.value.prompt || ''

  questionForm.value.prompt = text.substring(0, start) + snippet + text.substring(end)
  showMathHelperModal.value = false
  toastStore.success('Rumus Disisipkan', 'Rumus KaTeX berhasil disisipkan.')

  setTimeout(() => {
    el.focus()
    const newPos = start + snippet.length
    el.setSelectionRange(newPos, newPos)
  }, 50)
}

// Upload Banyak Gambar ke Array Target secara Berurutan & catat ke sesi modal
const uploadMultipleImages = async (files) => {
  const uploadedUrls = []
  let failedCount = 0
  for (const file of files) {
    try {
      const res = await uploadApi.uploadImage(file, 'questions')
      const url = res.data?.data?.url
      if (url) {
        uploadedUrls.push(url)
        if (!sessionUploadedUrls.value.includes(url)) {
          sessionUploadedUrls.value.push(url)
        }
      } else {
        failedCount++
      }
    } catch {
      failedCount++
    }
  }
  return { uploadedUrls, failedCount }
}

// Hapus berkas baru yang batal dipakai pada sesi modal saat ini (tidak pernah menyentuh gambar soal lama / hasil duplikasi)
const cleanupUnusedSessionUploads = async (usedUrlsSet = new Set()) => {
  const candidates = sessionUploadedUrls.value.filter(url => url && !usedUrlsSet.has(url))
  sessionUploadedUrls.value = []
  if (candidates.length === 0) return
  await Promise.allSettled(candidates.map(url => uploadApi.deleteFile(url)))
}

const closeQuestionModal = async () => {
  showQuestionModal.value = false
  await cleanupUnusedSessionUploads(new Set())
}

// Sisipkan 1 atau banyak gambar langsung di posisi kursor teks pertanyaan
const handleInsertPromptImages = async (event) => {
  const files = Array.from(event.target.files || [])
  if (files.length === 0) return

  const el = promptTextareaRef.value
  const currentText = questionForm.value.prompt || ''
  const start = el ? (el.selectionStart ?? currentText.length) : currentText.length
  const end = el ? (el.selectionEnd ?? currentText.length) : currentText.length

  isInsertingPromptImage.value = true
  try {
    const { uploadedUrls, failedCount } = await uploadMultipleImages(files)
    if (uploadedUrls.length > 0) {
      const snippet = uploadedUrls.map(url => `![](${url})`).join(' ')
      const latestText = questionForm.value.prompt || ''
      questionForm.value.prompt = latestText.slice(0, start) + snippet + latestText.slice(end)
      toastStore.success('Gambar Disisipkan', `${uploadedUrls.length} gambar disisipkan ke posisi kursor teks soal.`)
      setTimeout(() => {
        if (el) {
          el.focus()
          const newPos = start + snippet.length
          el.setSelectionRange(newPos, newPos)
        }
      }, 50)
    }
    if (failedCount > 0) {
      toastStore.error('Sebagian Gagal', `${failedCount} berkas gambar gagal diunggah.`)
    }
  } finally {
    isInsertingPromptImage.value = false
    event.target.value = ''
  }
}

const promptInlineImages = computed(() => {
  return splitTextAndMarkdownImages(questionForm.value.prompt || '').images
})

const removePromptInlineImage = (targetIdx) => {
  let currentIdx = 0
  const updated = (questionForm.value.prompt || '').replace(MARKDOWN_IMAGE_REGEX, (match) => {
    const shouldRemove = currentIdx === targetIdx
    currentIdx++
    return shouldRemove ? '' : match
  })
  questionForm.value.prompt = updated
    .replace(/[ \t]{2,}/g, ' ')
    .replace(/\n{3,}/g, '\n\n')
    .trim()
}

// Upload Media Stimulus Gambar (Mendukung >1 Gambar)
const handleUploadStimulusMedia = async (event) => {
  const files = Array.from(event.target.files || [])
  if (files.length === 0) return

  isUploadingMedia.value = true
  try {
    if (questionForm.value.media_type === 'image') {
      const { uploadedUrls, failedCount } = await uploadMultipleImages(files)
      if (uploadedUrls.length > 0) {
        questionForm.value.stimulus_images.push(...uploadedUrls)
        questionForm.value.media_url = questionForm.value.stimulus_images[0] || ''
        toastStore.success('Unggah Berhasil', `${uploadedUrls.length} gambar stimulus berhasil diunggah.`)
      }
      if (failedCount > 0) {
        toastStore.error('Sebagian Gagal', `${failedCount} berkas gambar stimulus gagal diunggah.`)
      }
    }
  } finally {
    isUploadingMedia.value = false
    event.target.value = ''
  }
}

const removeStimulusImage = (imgIdx) => {
  questionForm.value.stimulus_images.splice(imgIdx, 1)
  questionForm.value.media_url = questionForm.value.stimulus_images[0] || ''
}

const clearAllStimulusImages = () => {
  questionForm.value.stimulus_images = []
  questionForm.value.media_url = ''
}

// Upload Gambar untuk Opsi Jawaban (Mendukung >1 Gambar per Opsi)
const handleUploadOptionImage = async (event, optIdx) => {
  const files = Array.from(event.target.files || [])
  if (files.length === 0) return

  isUploadingOptionImage.value = optIdx
  try {
    const { uploadedUrls, failedCount } = await uploadMultipleImages(files)
    const targetOpt = questionForm.value.options[optIdx]
    if (targetOpt && uploadedUrls.length > 0) {
      if (!Array.isArray(targetOpt.images)) targetOpt.images = []
      targetOpt.images.push(...uploadedUrls)
      targetOpt.image_url = targetOpt.images[0] || ''
      toastStore.success('Unggah Berhasil', `${uploadedUrls.length} gambar opsi ${targetOpt.key} berhasil diunggah.`)
    }
    if (failedCount > 0) {
      toastStore.error('Sebagian Gagal', `${failedCount} gambar opsi gagal diunggah.`)
    }
  } finally {
    isUploadingOptionImage.value = null
    event.target.value = ''
  }
}

const removeOptionImage = (optIdx, imgIdx) => {
  const targetOpt = questionForm.value.options[optIdx]
  if (!targetOpt || !Array.isArray(targetOpt.images)) return
  targetOpt.images.splice(imgIdx, 1)
  targetOpt.image_url = targetOpt.images[0] || ''
}

// Susun Payload Butir Soal (untuk Pratinjau Modal dan Simpan ke Server)
const buildQuestionPayload = () => {
  const activeStimulusImages = questionForm.value.media_type === 'image'
    ? (questionForm.value.stimulus_images || []).map(u => (u || '').trim()).filter(Boolean)
    : []

  const serializedOptions = questionForm.value.type === 'multiple_choice'
    ? questionForm.value.options.map(opt => {
        const optImages = (opt.images || []).map(u => (u || '').trim()).filter(Boolean)
        return {
          key: opt.key,
          text: appendMarkdownImages(opt.text, optImages.slice(1)),
          image_url: optImages[0] || '',
          is_correct: Boolean(opt.is_correct)
        }
      })
    : []

  return {
    type: questionForm.value.type,
    prompt: appendMarkdownImages(questionForm.value.prompt, activeStimulusImages.slice(1)),
    media_type: activeStimulusImages.length > 0 ? 'image' : 'none',
    media_url: activeStimulusImages[0] || null,
    options: serializedOptions,
    explanation: questionForm.value.explanation ? questionForm.value.explanation.trim() : null
  }
}

const previewQuestionPayload = computed(() => buildQuestionPayload())

// Simpan Butir Soal
const handleSaveQuestion = async () => {
  if (!questionForm.value.prompt.trim()) {
    toastStore.error('Validasi Gagal', 'Pertanyaan atau teks soal wajib diisi.')
    return
  }

  if (questionForm.value.type === 'multiple_choice') {
    const hasEmptyOption = questionForm.value.options.some(
      o => !o.text.trim() && (!o.images || o.images.length === 0)
    )
    if (hasEmptyOption) {
      toastStore.error('Validasi Gagal', 'Seluruh opsi jawaban harus memiliki teks atau gambar.')
      return
    }
    const hasCorrect = questionForm.value.options.some(o => o.is_correct)
    if (!hasCorrect) {
      toastStore.error('Validasi Gagal', 'Tentukan satu kunci jawaban yang benar.')
      return
    }
  }

  isSavingQuestion.value = true
  try {
    const payload = buildQuestionPayload()

    if (questionModalMode.value === 'create') {
      await assessmentApi.createQuestion(bankId.value, payload)
      toastStore.success('Soal Ditambahkan', 'Butir soal baru berhasil ditambahkan.')
    } else {
      await assessmentApi.updateQuestion(questionForm.value.id, payload)
      toastStore.success('Soal Diperbarui', 'Butir soal berhasil diperbarui.')
    }

    // Bersihkan berkas yang baru diunggah di sesi ini tetapi sempat dihapus sebelum tombol Simpan ditekan
    const usedUrls = new Set()
    if (payload.media_url) usedUrls.add(payload.media_url)
    for (const imgUrl of splitTextAndMarkdownImages(payload.prompt).images) {
      usedUrls.add(imgUrl)
    }
    for (const opt of payload.options || []) {
      if (opt.image_url) usedUrls.add(opt.image_url)
      for (const imgUrl of splitTextAndMarkdownImages(opt.text).images) {
        usedUrls.add(imgUrl)
      }
    }
    await cleanupUnusedSessionUploads(usedUrls)

    showQuestionModal.value = false
    await fetchBankDetail()
  } catch (err) {
    const msg = err.response?.data?.message || err.message || 'Gagal menyimpan butir soal'
    toastStore.error('Gagal Menyimpan', msg)
  } finally {
    isSavingQuestion.value = false
  }
}

// Hapus Butir Soal
const handleDeleteQuestion = async (q, index) => {
  if (bankDetail.value?.is_locked) {
    toastStore.warning('Bank Soal Terkunci', 'Butir soal tidak dapat dihapus karena sedang digunakan jadwal ujian resmi.')
    return
  }
  const confirmed = await confirmStore.ask({
    title: 'Hapus Butir Soal',
    message: `Apakah Anda yakin ingin menghapus Soal #${index + 1}? Tindakan ini bersifat permanen.`,
    confirmText: 'Hapus Soal',
    confirmVariant: 'danger'
  })

  if (!confirmed) return

  try {
    await assessmentApi.deleteQuestion(q.id)
    toastStore.success('Soal Dihapus', 'Butir soal berhasil dihapus.')
    await fetchBankDetail()
  } catch (err) {
    toastStore.error('Gagal Menghapus', 'Gagal menghapus butir soal.')
  }
}

// ==========================================
// IMPOR SOAL (FASE 5B)
// ==========================================

const showImportModal = ref(false)
const importStep = ref(1) // 1: Unggah, 2: Pratinjau & Validasi, 3: Selesai
const importMode = ref('append') // 'append' | 'replace'
const selectedImportFile = ref(null)
const isDraggingFile = ref(false)
const isValidatingImport = ref(false)
const isExecutingImport = ref(false)
const validationResult = ref(null)
const skipErrors = ref(true)
const importSummary = ref(null)
const importFileInputRef = ref(null)

// Helper unduh blob berkas
const downloadBlob = (blob, filename) => {
  const url = window.URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  document.body.appendChild(a)
  a.click()
  window.URL.revokeObjectURL(url)
  document.body.removeChild(a)
}

// Unduh berkas template Word .docx resmi
const handleDownloadTemplate = async () => {
  try {
    const res = await assessmentApi.downloadQuestionTemplate()
    const blob = new Blob([res.data], {
      type: 'application/vnd.openxmlformats-officedocument.wordprocessingml.document'
    })
    downloadBlob(blob, 'template_impor_bank_soal.docx')
    toastStore.success('Template Diunduh', 'Berkas template resmi Microsoft Word (.docx) berhasil diunduh.')
  } catch (err) {
    toastStore.error('Gagal Mengunduh', 'Gagal mengunduh berkas template impor soal.')
  }
}

// Ekspor seluruh butir soal ke berkas Word .docx
const isExporting = ref(false)
const handleExportBank = async () => {
  if (!bankDetail.value) return
  isExporting.value = true
  try {
    const res = await assessmentApi.exportQuestionBank(bankId.value)
    const blob = new Blob([res.data], {
      type: 'application/vnd.openxmlformats-officedocument.wordprocessingml.document'
    })
    const safeTitle = (bankDetail.value.title || 'bank_soal').replace(/[^a-zA-Z0-9_\-]+/g, '_')
    downloadBlob(blob, `bank_soal_${safeTitle}.docx`)
    toastStore.success('Ekspor Berhasil', `Bank soal "${bankDetail.value.title}" berhasil diekspor ke dokumen Word (.docx).`)
  } catch (err) {
    toastStore.error('Gagal Mengekspor', 'Terjadi kesalahan saat mengekspor butir soal ke Word.')
  } finally {
    isExporting.value = false
  }
}

// Buka modal impor
const openImportModal = () => {
  if (bankDetail.value?.is_locked) {
    toastStore.warning('Bank Soal Terkunci', 'Impor soal dinonaktifkan karena bank soal sedang digunakan jadwal ujian resmi.')
    return
  }
  importStep.value = 1
  importMode.value = 'append'
  selectedImportFile.value = null
  validationResult.value = null
  importSummary.value = null
  skipErrors.value = true
  showImportModal.value = true
}

// Tutup / reset modal impor
const closeImportModal = () => {
  if (importStep.value === 3) {
    fetchBankDetail()
  }
  showImportModal.value = false
}

// Handler pemilihan berkas
const handleFileSelect = (event) => {
  const file = event.target?.files?.[0]
  if (!file) return
  processSelectedFile(file)
}

const handleFileDrop = (event) => {
  isDraggingFile.value = false
  const file = event.dataTransfer?.files?.[0]
  if (!file) return
  processSelectedFile(file)
}

const processSelectedFile = (file) => {
  const ext = file.name.split('.').pop().toLowerCase()
  if (ext !== 'docx') {
    toastStore.error('Format Tidak Didukung', 'Harap pilih berkas naskah Microsoft Word dengan format .docx.')
    return
  }
  selectedImportFile.value = file
}

const formatFileSize = (bytes) => {
  if (!bytes) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

// Tahap 1 -> Tahap 2: Jalankan validasi dry-run
const handleStartValidation = async () => {
  if (!selectedImportFile.value) {
    toastStore.error('Pilih Berkas', 'Silakan pilih berkas naskah Word (.docx) terlebih dahulu.')
    return
  }

  isValidatingImport.value = true
  try {
    const formData = new FormData()
    formData.append('file', selectedImportFile.value)

    const res = await assessmentApi.validateQuestionImport(bankId.value, formData)
    validationResult.value = res.data?.data || null
    importStep.value = 2
    toastStore.success('Validasi Selesai', `Terdeteksi ${validationResult.value?.total_rows || 0} baris butir soal.`)
  } catch (err) {
    const msg = err.response?.data?.message || err.message || 'Gagal memvalidasi berkas unggahan.'
    toastStore.error('Validasi Gagal', msg)
  } finally {
    isValidatingImport.value = false
  }
}

// Tahap 2 -> Tahap 3: Eksekusi simpan ke database
const handleExecuteImport = async () => {
  if (!validationResult.value || !validationResult.value.rows?.length) {
    toastStore.error('Data Kosong', 'Tidak ada butir soal yang dapat diimpor.')
    return
  }

  if (!skipErrors.value && validationResult.value.invalid_rows > 0) {
    toastStore.error('Terdapat Galat', 'Masih terdapat baris yang belum valid. Aktifkan opsi lewati baris galat atau perbaiki berkas.')
    return
  }

  isExecutingImport.value = true
  try {
    const payload = {
      session_id: validationResult.value.session_id,
      skip_errors: skipErrors.value,
      mode: importMode.value,
      rows: validationResult.value.rows
    }

    const res = await assessmentApi.executeQuestionImport(bankId.value, payload)
    importSummary.value = res.data?.data || null
    importStep.value = 3
    toastStore.success('Impor Berhasil', `${importSummary.value?.imported_count || 0} butir soal berhasil disimpan.`)
    await fetchBankDetail()
  } catch (err) {
    const msg = err.response?.data?.message || err.message || 'Gagal mengeksekusi impor soal.'
    toastStore.error('Gagal Eksekusi Impor', msg)
  } finally {
    isExecutingImport.value = false
  }
}
</script>

<template>
  <component :is="activeLayout">
    <div class="space-y-5">

      <!-- Header Atas: Navigasi Kembali & Judul Bank Soal -->
      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 pb-3 border-b border-brand-border">
        <div class="flex items-center gap-3">
          <div>
            <div class="flex items-center gap-2">
              <span class="px-2 py-0.5 rounded bg-emerald-50 text-emerald-800 text-[10px] font-semibold border border-emerald-200">
                {{ questionStats.total }} Butir Soal
              </span>
              <span class="px-2 py-0.5 rounded bg-indigo-50 text-indigo-800 text-[10px] font-bold border border-indigo-200 font-mono">
                Bobot: {{ bankDetail?.mc_weight ?? 100 }}% PG / {{ bankDetail?.essay_weight ?? 0 }}% Esai
              </span>
              <span
                class="inline-flex items-center gap-1 px-2 py-0.5 rounded text-[10px] font-bold border select-none"
                :class="bankDetail?.status === 'rilis'
                  ? 'bg-emerald-50 text-emerald-800 border-emerald-200'
                  : 'bg-amber-50 text-amber-800 border-amber-200'"
                :title="bankDetail?.status === 'rilis' ? 'Status: Rilis' : 'Status: Draft'"
              >
                <span class="w-1.5 h-1.5 rounded-full" :class="bankDetail?.status === 'rilis' ? 'bg-emerald-600' : 'bg-amber-600'"></span>
                <span>{{ bankDetail?.status === 'rilis' ? 'Rilis' : 'Draft' }}</span>
              </span>
              <span
                v-if="bankDetail?.is_locked"
                class="inline-flex items-center gap-1 px-2 py-0.5 rounded text-[10px] font-bold bg-blue-50 text-blue-800 border border-blue-200"
                title="Terkunci oleh jadwal ujian resmi"
              >
                <Lock class="w-3 h-3" />
                <span>Terkunci</span>
              </span>
            </div>
            <h2 class="text-md font-bold text-brand-dark mt-1" dir="auto" v-html="renderMathAndText(bankDetail?.title || 'Memuat Bank Soal...')"></h2>
          </div>
        </div>

        <div class="flex flex-wrap items-center gap-2">
          <!-- tombol kembali -->
          <router-link
            :to="banksBasePath"
            class="p-2 rounded-md border border-brand-border bg-white text-brand-dark hover:bg-brand-cream transition-colors"
            title="Kembali ke Manajemen Bank Soal"
          >
            <ArrowLeft class="w-4 h-4" />
          </router-link>
          <!-- Tombol Ekspor Naskah Soal ke Word -->
          <button
            @click="handleExportBank"
            type="button"
            :disabled="isExporting || !bankDetail?.questions?.length"
            class="inline-flex items-center gap-1.5 px-3 py-2 rounded-md border border-brand-border bg-white text-brand-dark text-xs font-semibold hover:bg-brand-cream transition-colors shadow-xs cursor-pointer disabled:opacity-40 disabled:cursor-not-allowed"
            title="Ekspor seluruh butir soal ke dokumen Microsoft Word (.docx)"
          >
            <Download class="w-3.5 h-3.5 text-brand-muted" />
            <span>{{ isExporting ? 'Mengekspor...' : 'Ekspor Word' }}</span>
          </button>

          <!-- Tombol Impor Soal Massal -->
          <button
            @click="openImportModal"
            type="button"
            :disabled="bankDetail?.is_locked"
            class="inline-flex items-center gap-1.5 px-3 py-2 rounded-md border border-indigo-200 bg-indigo-50 text-indigo-900 text-xs font-semibold hover:bg-indigo-100 transition-colors shadow-xs cursor-pointer disabled:opacity-40 disabled:cursor-not-allowed"
            :title="bankDetail?.is_locked ? 'Impor dinonaktifkan (bank soal sedang digunakan jadwal ujian)' : 'Impor massal butir soal dari dokumen Microsoft Word (.docx)'"
          >
            <Upload class="w-3.5 h-3.5 text-indigo-700" />
            <span>Impor Soal</span>
          </button>

          <!-- Tombol Tambah Soal Manual -->
          <button
            @click="openCreateQuestionModal"
            type="button"
            :disabled="bankDetail?.is_locked"
            class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark transition-colors shadow-xs cursor-pointer disabled:opacity-40 disabled:cursor-not-allowed"
            :title="bankDetail?.is_locked ? 'Penambahan butir soal dinonaktifkan (bank soal sedang digunakan ujian)' : 'Tambah Butir Soal Baru'"
          >
            <Plus class="w-3.5 h-3.5" />
            <span>Tambah Butir Soal</span>
          </button>
        </div>
      </div>

      <!-- Banner Peringatan Jika Bank Soal Terkunci oleh Jadwal Ujian -->
      <div
        v-if="bankDetail?.is_locked"
        class="p-3.5 rounded-lg border border-blue-200 bg-blue-50/70 text-blue-900 flex items-start gap-2.5 text-xs shadow-xs"
      >
        <Lock class="w-4 h-4 text-blue-700 shrink-0 mt-0.5" />
        <div class="space-y-0.5">
          <h4 class="font-bold text-blue-950">Bank Soal Terkunci (Read-Only)</h4>
          <p class="text-blue-800 leading-relaxed">
            Bank soal ini sedang ditautkan pada {{ bankDetail?.linked_schedules_count || 1 }} jadwal ujian aktif atau selesai. Penambahan, pengubahan, dan penghapusan butir pertanyaan dinonaktifkan guna menjaga integritas pelaksanaan asesmen sekolah.
          </p>
        </div>
      </div>

      <!-- Kartu Ringkasan Informasi Bank Soal -->
      <div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
        <div class="bg-brand-surface p-4 rounded-lg border border-brand-border shadow-xs">
          <span class="text-[11px] font-semibold text-brand-muted">Mata Pelajaran & Target</span>
          <p class="text-sm font-bold text-brand-dark mt-1">{{ bankDetail?.subject_name }}</p>
          <p class="text-[10px] font-medium text-brand-muted">
            {{ bankDetail?.class_name ? `Kelas ${bankDetail?.class_name}` : 'Semua Rombel' }}
          </p>
        </div>

        <div class="bg-brand-surface p-4 rounded-lg border border-brand-border shadow-xs">
          <span class="text-[11px] font-semibold text-brand-muted">Penyusun / Guru</span>
          <p class="text-sm font-bold text-brand-dark mt-1">
            {{ bankDetail?.teacher_name || 'Terpusat (Sekolah)' }}
          </p>
          <p class="text-[10px] text-brand-muted">Master Repository</p>
        </div>

        <div class="bg-brand-surface p-4 rounded-lg border border-brand-border shadow-xs">
          <span class="text-[11px] font-semibold text-brand-muted">Komposisi & Bobot Nilai</span>
          <p class="text-sm font-bold text-brand-dark mt-1">
            {{ questionStats.mcCount }} PG, {{ questionStats.essayCount }} Esai
          </p>
          <p class="text-[10px] font-mono font-medium text-brand-primary">
            Bobot: {{ bankDetail?.mc_weight ?? 100 }}% PG / {{ bankDetail?.essay_weight ?? 0 }}% Esai
          </p>
        </div>

        <div class="bg-brand-surface p-4 rounded-lg border border-brand-border shadow-xs">
          <span class="text-[11px] font-semibold text-brand-muted">Stimulus Gambar</span>
          <p class="text-sm font-bold text-brand-dark mt-1">
            {{ questionStats.mediaCount }} Soal Bergambar
          </p>
          <p class="text-[10px] text-brand-muted">Grafik, bagan & ilustrasi</p>
        </div>
      </div>

      <!-- Container Daftar Butir Soal -->
      <div class="bg-brand-surface rounded-lg border border-brand-border overflow-hidden shadow-xs">

        <!-- Toolbar Kontrol: Pencarian dan Filter Tipe -->
        <div class="p-3.5 border-b border-brand-border flex flex-col sm:flex-row sm:items-center justify-between gap-3 bg-brand-cream/30 text-xs">
          <div class="flex items-center gap-1 overflow-x-auto pb-1 sm:pb-0">
            <button
              @click="selectedTypeFilter = 'all'"
              class="px-2.5 py-1 rounded text-xs transition-colors cursor-pointer whitespace-nowrap"
              :class="selectedTypeFilter === 'all' ? 'bg-brand-primary text-white font-bold' : 'text-brand-muted hover:text-brand-dark font-semibold'"
            >
              Semua ({{ questionStats.total }})
            </button>
            <button
              @click="selectedTypeFilter = 'multiple_choice'"
              class="px-2.5 py-1 rounded text-xs transition-colors cursor-pointer whitespace-nowrap"
              :class="selectedTypeFilter === 'multiple_choice' ? 'bg-brand-primary text-white font-bold' : 'text-brand-muted hover:text-brand-dark font-semibold'"
            >
              Pilihan Ganda ({{ questionStats.mcCount }})
            </button>
            <button
              @click="selectedTypeFilter = 'essay'"
              class="px-2.5 py-1 rounded text-xs transition-colors cursor-pointer whitespace-nowrap"
              :class="selectedTypeFilter === 'essay' ? 'bg-brand-primary text-white font-bold' : 'text-brand-muted hover:text-brand-dark font-semibold'"
            >
              Esai ({{ questionStats.essayCount }})
            </button>
          </div>

          <div class="flex items-center gap-2">
            <!-- Input Pencarian Cepat -->
            <div class="relative w-full sm:w-64">
              <span class="absolute inset-y-0 left-0 flex items-center pl-2.5 text-brand-muted pointer-events-none">
                <Search class="w-3.5 h-3.5" />
              </span>
              <input
                type="text"
                v-model="questionSearch"
                placeholder="Cari kata kunci pada pertanyaan, opsi..."
                class="w-full pl-8 pr-3 py-1.5 rounded border border-brand-border bg-white text-xs text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none placeholder:text-brand-muted/70"
              />
            </div>

            <!-- Toggle View Mode: Tabel vs Kartu -->
            <div class="inline-flex rounded border border-brand-border bg-white p-0.5 shrink-0">
              <button
                type="button"
                @click="viewMode = 'table'"
                :class="viewMode === 'table' ? 'bg-brand-primary text-white' : 'text-brand-muted hover:text-brand-dark'"
                class="p-1 rounded text-xs transition-colors cursor-pointer"
                title="Tampilan Tabel (Ringkas)"
              >
                <TableIcon class="w-3.5 h-3.5" />
              </button>
              <button
                type="button"
                @click="viewMode = 'cards'"
                :class="viewMode === 'cards' ? 'bg-brand-primary text-white' : 'text-brand-muted hover:text-brand-dark'"
                class="p-1 rounded text-xs transition-colors cursor-pointer"
                title="Tampilan Kartu (Detail)"
              >
                <LayoutGrid class="w-3.5 h-3.5" />
              </button>
            </div>
          </div>
        </div>

        <!-- Loading State -->
        <div v-if="isLoading" class="p-8 text-center text-brand-muted text-xs">
          Memuat daftar butir pertanyaan...
        </div>

        <!-- Empty State Kosong -->
        <div v-else-if="!bankDetail?.questions || bankDetail.questions.length === 0" class="p-12 text-center space-y-3">
          <div class="w-10 h-10 rounded-full bg-brand-sand/30 text-brand-dark flex items-center justify-center mx-auto">
            <Layers class="w-5 h-5 text-brand-muted" />
          </div>
          <h4 class="font-bold text-sm text-brand-dark">Bank Soal Masih Kosong</h4>
          <p class="text-xs text-brand-muted max-w-sm mx-auto">
            Mulai tambahkan butir pertanyaan pilihan ganda atau esai. Anda dapat menyisipkan formula matematika KaTeX serta berkas gambar stimulus.
          </p>
          <button
            @click="openCreateQuestionModal"
            class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark transition-colors shadow-xs cursor-pointer"
          >
            <Plus class="w-3.5 h-3.5" />
            <span>Tambah Soal Pertama</span>
          </button>
        </div>

        <!-- Empty Filter State -->
        <div v-else-if="filteredQuestions.length === 0" class="p-8 text-center text-brand-muted text-xs">
          Tidak ada butir pertanyaan yang sesuai dengan filter atau pencarian.
        </div>

        <!-- Daftar Butir Pertanyaan -->
        <div v-else>
          <!-- MODE 1: TAMPILAN TABEL (RINGKAS) -->
          <div v-if="viewMode === 'table'" class="overflow-x-auto">
            <table class="w-full text-left text-xs border-collapse">
              <thead class="bg-brand-sand border-b border-brand-border text-brand-muted font-bold text-[10px] uppercase tracking-wider">
                <tr>
                  <th class="p-3 text-center w-12">No</th>
                  <th class="p-3 w-28">Tipe Soal</th>
                  <th class="p-3 min-w-[280px]">Butir Pertanyaan</th>
                  <th class="p-3 w-32">Stimulus Media</th>
                  <th class="p-3 w-48">Kunci Jawaban</th>
                  <th class="p-3 text-right w-28">Aksi</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-brand-border bg-white">
                <tr
                  v-for="(q, idx) in filteredQuestions"
                  :key="q.id"
                  class="hover:bg-brand-cream/20 transition-colors"
                >
                  <td class="p-3 text-center">
                    <span class="w-6 h-6 rounded bg-brand-primary/10 text-brand-primary font-bold text-xs inline-flex items-center justify-center">
                      {{ idx + 1 }}
                    </span>
                  </td>
                  <td class="p-3 whitespace-nowrap">
                    <span
                      class="px-2 py-0.5 rounded text-[10px] font-semibold border"
                      :class="q.type === 'multiple_choice' ? 'bg-blue-50 text-blue-800 border-blue-200' : 'bg-purple-50 text-purple-800 border-purple-200'"
                    >
                      {{ q.type === 'multiple_choice' ? 'Pilihan Ganda' : 'Esai' }}
                    </span>
                  </td>
                  <td class="p-3 text-brand-dark">
                    <div
                      class="line-clamp-2 leading-relaxed font-sans"
                      dir="auto"
                      v-html="renderMathAndText(q.prompt)"
                    ></div>
                  </td>
                  <td class="p-3 whitespace-nowrap">
                    <span
                      v-if="hasQuestionImage(q)"
                      class="px-2 py-0.5 rounded bg-purple-50 text-purple-700 text-[10px] font-semibold border border-purple-200 inline-flex items-center gap-1"
                    >
                      <ImageIcon class="w-3 h-3 text-purple-600" />
                      Gambar
                    </span>
                    <span v-else class="text-brand-muted text-xs">-</span>
                  </td>
                  <td class="p-3 whitespace-nowrap">
                    <div v-if="q.type === 'multiple_choice'">
                      <span
                        v-if="getCorrectOption(q)"
                        class="inline-flex items-center gap-1.5 px-2 py-0.5 rounded bg-emerald-100 text-emerald-800 text-[11px] font-bold"
                      >
                        <Check class="w-3 h-3 text-emerald-700 shrink-0" />
                        <span>Kunci: {{ getCorrectOption(q).key }}</span>
                        <span v-if="stripMarkdownImages(getCorrectOption(q).text)" class="font-normal text-emerald-900 truncate max-w-[140px] text-[10px]">
                          - {{ stripMarkdownImages(getCorrectOption(q).text) }}
                        </span>
                      </span>
                      <span v-else class="text-amber-700 text-[10px] font-semibold">Belum diset</span>
                    </div>
                    <span v-else class="text-brand-muted text-[11px] italic">Pedoman Esai</span>
                  </td>
                  <td class="p-3 whitespace-nowrap text-right">
                    <div class="inline-flex items-center justify-end gap-1">
                      <button
                        @click="handleDuplicateQuestion(q)"
                        type="button"
                        :disabled="bankDetail?.is_locked"
                        class="p-1.5 rounded hover:bg-brand-cream text-brand-muted hover:text-brand-dark transition-colors cursor-pointer disabled:opacity-40 disabled:cursor-not-allowed"
                        :title="bankDetail?.is_locked ? 'Dinonaktifkan (bank soal terkunci untuk ujian resmi)' : 'Duplikasi Butir Soal'"
                      >
                        <Copy class="w-3.5 h-3.5" />
                      </button>
                      <button
                        @click="openEditQuestionModal(q)"
                        type="button"
                        :disabled="bankDetail?.is_locked"
                        class="p-1.5 rounded hover:bg-brand-cream text-brand-muted hover:text-brand-dark transition-colors cursor-pointer disabled:opacity-40 disabled:cursor-not-allowed"
                        :title="bankDetail?.is_locked ? 'Dinonaktifkan (bank soal terkunci untuk ujian resmi)' : 'Ubah Butir Soal'"
                      >
                        <Edit3 class="w-3.5 h-3.5" />
                      </button>
                      <button
                        @click="handleDeleteQuestion(q, idx)"
                        type="button"
                        :disabled="bankDetail?.is_locked"
                        class="p-1.5 rounded hover:bg-red-50 text-red-600 transition-colors cursor-pointer disabled:opacity-40 disabled:cursor-not-allowed"
                        :title="bankDetail?.is_locked ? 'Dinonaktifkan (bank soal terkunci untuk ujian resmi)' : 'Hapus Butir Soal'"
                      >
                        <Trash2 class="w-3.5 h-3.5" />
                      </button>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <!-- MODE 2: TAMPILAN KARTU (DETAIL) -->
          <div v-else class="divide-y divide-brand-border">
          <div
            v-for="(q, idx) in filteredQuestions"
            :key="q.id"
            class="p-4 sm:p-5 hover:bg-brand-cream/20 transition-colors space-y-3"
          >
            <!-- Baris Header Butir Soal -->
            <div class="flex items-center justify-between pb-2.5 border-b border-brand-border/60">
              <div class="flex items-center gap-2">
                <span class="w-6 h-6 rounded bg-brand-primary text-white text-xs font-bold flex items-center justify-center">
                  {{ idx + 1 }}
                </span>
                <span class="px-2 py-0.5 rounded bg-brand-sand text-brand-dark font-semibold text-[10px] border border-brand-border">
                  {{ q.type === 'multiple_choice' ? 'Pilihan Ganda' : 'Esai' }}
                </span>
                <span v-if="hasQuestionImage(q)" class="px-2 py-0.5 rounded bg-purple-50 text-purple-700 text-[10px] font-semibold border border-purple-200 inline-flex items-center gap-1">
                  <ImageIcon class="w-3 h-3 text-purple-600" />
                  <span>Bergambar</span>
                </span>
              </div>

              <!-- Aksi Butir Soal -->
              <div class="inline-flex items-center gap-1">
                <button
                  @click="handleDuplicateQuestion(q)"
                  :disabled="bankDetail?.is_locked"
                  class="p-1.5 rounded hover:bg-brand-cream text-brand-muted hover:text-brand-dark transition-colors cursor-pointer disabled:opacity-40 disabled:cursor-not-allowed"
                  :title="bankDetail?.is_locked ? 'Dinonaktifkan (bank soal terkunci untuk ujian resmi)' : 'Duplikasi Butir Soal'"
                >
                  <Copy class="w-3.5 h-3.5" />
                </button>
                <button
                  @click="openEditQuestionModal(q)"
                  :disabled="bankDetail?.is_locked"
                  class="p-1.5 rounded hover:bg-brand-cream text-brand-muted hover:text-brand-dark transition-colors cursor-pointer disabled:opacity-40 disabled:cursor-not-allowed"
                  :title="bankDetail?.is_locked ? 'Dinonaktifkan (bank soal terkunci untuk ujian resmi)' : 'Ubah Butir Soal'"
                >
                  <Edit3 class="w-3.5 h-3.5" />
                </button>
                <button
                  @click="handleDeleteQuestion(q, idx)"
                  :disabled="bankDetail?.is_locked"
                  class="p-1.5 rounded hover:bg-red-50 text-red-600 transition-colors cursor-pointer disabled:opacity-40 disabled:cursor-not-allowed"
                  :title="bankDetail?.is_locked ? 'Dinonaktifkan (bank soal terkunci untuk ujian resmi)' : 'Hapus Butir Soal'"
                >
                  <Trash2 class="w-3.5 h-3.5" />
                </button>
              </div>
            </div>

            <!-- Stimulus Media -->
            <div v-if="q.media_url && q.media_type === 'image'" class="p-3 bg-brand-cream/50 rounded-md border border-brand-border">
              <div class="space-y-1">
                <span class="text-[10px] font-semibold text-brand-muted uppercase">Stimulus Gambar:</span>
                <div>
                  <img :src="q.media_url" alt="Stimulus Pertanyaan" class="max-h-60 rounded border border-brand-border bg-white object-contain" />
                </div>
              </div>
            </div>

            <!-- Teks Pertanyaan / Prompt -->
            <div class="text-xs sm:text-sm text-brand-dark leading-relaxed font-sans" dir="auto" v-html="renderMathAndText(q.prompt)"></div>

            <!-- Pilihan Jawaban (Jika Pilihan Ganda) -->
            <div v-if="q.type === 'multiple_choice' && q.options?.length" class="space-y-1.5 pt-1">
              <div
                v-for="opt in q.options"
                :key="opt.key"
                class="flex items-start gap-2.5 p-2 rounded-md border text-xs transition-colors"
                :class="opt.is_correct ? 'bg-emerald-50/70 border-emerald-300 text-brand-dark font-medium' : 'bg-brand-cream/20 border-brand-border text-brand-dark'"
              >
                <div class="w-5 h-5 rounded-full flex items-center justify-center font-bold shrink-0 text-[11px]"
                     :class="opt.is_correct ? 'bg-emerald-600 text-white' : 'bg-brand-sand/40 text-brand-dark'">
                  {{ opt.key }}
                </div>

                <div class="flex-1 space-y-1">
                  <div class="text-xs" dir="auto" v-html="renderMathAndText(opt.text)"></div>
                  <img v-if="opt.image_url" :src="opt.image_url" alt="Opsi" class="max-h-20 rounded border border-brand-border bg-white object-contain mt-1" />
                </div>

                <span v-if="opt.is_correct" class="inline-flex items-center gap-1 text-[10px] font-semibold text-emerald-800 bg-emerald-100 px-2 py-0.5 rounded shrink-0">
                  <Check class="w-3 h-3 text-emerald-700" />
                  Kunci Jawaban
                </span>
              </div>
            </div>

            <!-- Penjelasan / Pembahasan -->
            <div v-if="q.explanation" class="p-2.5 bg-amber-50/60 rounded-md border border-amber-200/60 text-xs text-brand-dark space-y-0.5">
              <span class="font-bold text-amber-800 uppercase text-[10px]">Pembahasan:</span>
              <div dir="auto" v-html="renderMathAndText(q.explanation)"></div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>

    <!-- MODAL: FORM BUAT / UBAH BUTIR SOAL -->
    <BaseModal
      :isOpen="showQuestionModal"
      :title="questionModalMode === 'create' ? 'Tambah Butir Soal Baru' : 'Ubah Butir Soal'"
      subtitle="Penyusunan stimulus bacaan, butir pertanyaan KaTeX, dan pilihan jawaban"
      maxWidth="max-w-6xl"
      @close="closeQuestionModal"
    >
      <form id="questionFormModal" @submit.prevent="handleSaveQuestion" class="space-y-4 text-xs">
        <!-- Pilihan Tipe Soal -->
        <div>
          <label class="block font-semibold text-brand-dark mb-1">Tipe Butir Soal</label>
          <div class="grid grid-cols-2 gap-2">
            <button
              type="button"
              @click="questionForm.type = 'multiple_choice'"
              class="px-3 py-2 rounded-md border text-xs font-semibold transition-colors flex items-center justify-center gap-2 cursor-pointer"
              :class="questionForm.type === 'multiple_choice' ? 'bg-brand-primary text-white border-brand-primary shadow-xs' : 'bg-white border-brand-border text-brand-dark hover:bg-brand-cream'"
            >
              <CheckCircle2 class="w-3.5 h-3.5" />
              <span>Pilihan Ganda</span>
            </button>
            <button
              type="button"
              @click="questionForm.type = 'essay'"
              class="px-3 py-2 rounded-md border text-xs font-semibold transition-colors flex items-center justify-center gap-2 cursor-pointer"
              :class="questionForm.type === 'essay' ? 'bg-brand-primary text-white border-brand-primary shadow-xs' : 'bg-white border-brand-border text-brand-dark hover:bg-brand-cream'"
            >
              <FileText class="w-3.5 h-3.5" />
              <span>Esai / Uraian</span>
            </button>
          </div>
        </div>

        <!-- Teks Soal & Tab Editor / Pratinjau -->
        <div class="space-y-2">
          <div class="flex items-center justify-between">
            <label class="block font-semibold text-brand-dark">
              Teks Pertanyaan / Soal <span class="text-red-500">*</span>
            </label>

            <!-- Tab Editor vs Pratinjau Utuh -->
            <div class="inline-flex rounded border border-brand-border bg-white p-0.5">
              <button
                type="button"
                @click="activeTab = 'editor'"
                class="px-2.5 py-1 text-[11px] rounded transition-colors cursor-pointer"
                :class="activeTab === 'editor' ? 'bg-brand-primary text-white font-bold' : 'text-brand-muted hover:text-brand-dark'"
              >
                Editor
              </button>
              <button
                type="button"
                @click="activeTab = 'preview'"
                class="px-2.5 py-1 text-[11px] rounded transition-colors cursor-pointer"
                :class="activeTab === 'preview' ? 'bg-brand-primary text-white font-bold' : 'text-brand-muted hover:text-brand-dark'"
              >
                Pratinjau
              </button>
            </div>
          </div>

          <!-- Tampilan Tab Editor -->
          <div v-if="activeTab === 'editor'" class="space-y-2">
            <!-- Toolbar Asisten Format (Sisipkan Gambar, Rumus Matematika, Aksara Arab, Aksara Jawa) -->
            <div class="flex items-center justify-between gap-2 p-2 bg-brand-cream/30 border border-brand-border rounded-md flex-wrap">
              <span class="text-[11px] font-semibold text-brand-muted">Sisip Media &amp; Format Khusus:</span>
              <div class="flex items-center gap-1.5 flex-wrap">
                <label
                  class="inline-flex items-center gap-1.5 px-2.5 py-1 bg-purple-50 border border-purple-200 text-purple-900 rounded text-xs font-semibold hover:bg-purple-100 transition-colors cursor-pointer shadow-2xs"
                  :class="isInsertingPromptImage ? 'opacity-60 pointer-events-none' : ''"
                  title="Sisipkan 1 atau banyak gambar sekaligus di posisi kursor teks soal"
                >
                  <ImageIcon class="w-3.5 h-3.5 text-purple-600" />
                  <span>{{ isInsertingPromptImage ? 'Mengunggah...' : 'Sisipkan Gambar' }}</span>
                  <input
                    type="file"
                    accept="image/*"
                    multiple
                    class="hidden"
                    :disabled="isInsertingPromptImage"
                    @change="handleInsertPromptImages"
                  />
                </label>
                <button
                  type="button"
                  @click="showMathHelperModal = true"
                  class="inline-flex items-center gap-1.5 px-2.5 py-1 bg-white border border-brand-border text-brand-dark rounded text-xs font-semibold hover:bg-brand-cream hover:border-brand-primary transition-colors cursor-pointer shadow-2xs"
                  title="Buka panduan rumus matematika & simbol KaTeX"
                >
                  <Calculator class="w-3.5 h-3.5 text-blue-600" />
                  <span>Rumus Matematika</span>
                </button>
                <button
                  type="button"
                  @click="showArabicHelperModal = true"
                  class="inline-flex items-center gap-1.5 px-2.5 py-1 bg-emerald-50 border border-emerald-200 text-emerald-900 rounded text-xs font-semibold hover:bg-emerald-100 transition-colors cursor-pointer shadow-2xs"
                  title="Buka panduan aksara Arab dan lafadz siap pakai"
                >
                  <Languages class="w-3.5 h-3.5 text-emerald-600" />
                  <span>Aksara Arab</span>
                </button>
                <button
                  type="button"
                  @click="showJavaneseHelperModal = true"
                  class="inline-flex items-center gap-1.5 px-2.5 py-1 bg-amber-50 border border-amber-200 text-amber-900 rounded text-xs font-semibold hover:bg-amber-100 transition-colors cursor-pointer shadow-2xs"
                  title="Buka papan ketik & transliterasi aksara Jawa"
                >
                  <Languages class="w-3.5 h-3.5 text-amber-600" />
                  <span>Aksara Jawa</span>
                </button>
              </div>
            </div>

            <textarea
              ref="promptTextareaRef"
              v-model="questionForm.prompt"
              rows="10"
              required
              dir="auto"
              placeholder="Tuliskan stimulus bacaan atau butir pertanyaan di sini. Letakkan kursor di awal, tengah, atau antar-paragraf lalu klik 'Sisipkan Gambar' untuk menaruh gambar langsung di dalam teks..."
              class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary text-xs sm:text-sm"
              style="font-family: 'Lexend', 'Plus Jakarta Sans', 'Noto Sans Javanese', 'Amiri', 'Traditional Arabic', sans-serif; line-height: 1.85;"
            ></textarea>

            <!-- Daftar Thumbnail Gambar yang Tersisip di Dalam Teks Soal -->
            <div v-if="promptInlineImages.length > 0" class="p-2.5 rounded-md border border-purple-200/80 bg-purple-50/40 space-y-2">
              <div class="flex items-center justify-between text-[11px]">
                <span class="font-semibold text-purple-900">
                  Gambar di dalam teks soal ({{ promptInlineImages.length }}) — urutan &amp; letak mengikuti posisi pada teks
                </span>
                <button
                  type="button"
                  @click="activeTab = 'preview'"
                  class="text-purple-700 font-semibold hover:underline cursor-pointer"
                >
                  Lihat di Tab Pratinjau &rarr;
                </button>
              </div>
              <div class="flex flex-wrap gap-2">
                <div
                  v-for="(imgUrl, imgIdx) in promptInlineImages"
                  :key="`${imgUrl}-${imgIdx}`"
                  class="relative rounded border border-brand-border bg-white p-1 shadow-2xs"
                >
                  <span class="absolute top-1 left-1 px-1 py-0.5 rounded bg-slate-900/75 text-white text-[9px] font-bold">
                    #{{ imgIdx + 1 }}
                  </span>
                  <button
                    type="button"
                    @click="removePromptInlineImage(imgIdx)"
                    class="absolute -top-1.5 -right-1.5 w-4 h-4 rounded-full bg-red-600 text-white flex items-center justify-center hover:bg-red-700 cursor-pointer shadow-2xs"
                    :title="`Hapus gambar #${imgIdx + 1} dari teks soal`"
                  >
                    <X class="w-2.5 h-2.5" />
                  </button>
                  <img :src="imgUrl" :alt="`Gambar Teks #${imgIdx + 1}`" class="h-16 w-auto max-w-[120px] rounded object-contain" />
                </div>
              </div>
            </div>
          </div>

          <!-- Tampilan Tab Pratinjau Utuh Soal -->
          <div v-else class="p-3.5 bg-white border border-brand-border rounded-md space-y-3">
            <div class="flex items-center justify-between pb-2 border-b border-brand-border">
              <span class="px-2 py-0.5 rounded text-[10px] font-bold bg-brand-sand text-brand-dark">
                {{ questionForm.type === 'multiple_choice' ? 'Pilihan Ganda' : 'Esai' }}
              </span>
              <span v-if="previewQuestionPayload.media_type !== 'none' || promptInlineImages.length > 0" class="text-[11px] text-purple-700 font-medium">
                Lampiran: {{ (previewQuestionPayload.media_type === 'image' ? questionForm.stimulus_images.length : 0) + promptInlineImages.length }} gambar
              </span>
            </div>

            <!-- Pratinjau Media -->
            <div v-if="previewQuestionPayload.media_url && previewQuestionPayload.media_type === 'image'" class="p-2.5 bg-brand-cream/40 rounded border border-brand-border">
              <div>
                <img :src="previewQuestionPayload.media_url" alt="Stimulus" class="max-h-40 rounded object-contain mx-auto" />
              </div>
            </div>

            <!-- Pratinjau Prompt -->
            <div class="text-xs text-brand-dark leading-relaxed" dir="auto" v-html="renderMathAndText(previewQuestionPayload.prompt || 'Belum ada teks pertanyaan...')"></div>

            <!-- Pratinjau Opsi (Jika PG) -->
            <div v-if="questionForm.type === 'multiple_choice'" class="space-y-1.5 pt-1">
              <div
                v-for="opt in previewQuestionPayload.options"
                :key="opt.key"
                class="flex items-start gap-2 p-2 rounded border text-xs"
                :class="opt.is_correct ? 'bg-emerald-50/70 border-emerald-300' : 'bg-brand-cream/20 border-brand-border'"
              >
                <div class="w-5 h-5 rounded-full flex items-center justify-center font-bold shrink-0 text-[11px]"
                     :class="opt.is_correct ? 'bg-emerald-600 text-white' : 'bg-brand-sand/40 text-brand-dark'">
                  {{ opt.key }}
                </div>
                <div class="flex-1 space-y-1">
                  <div v-if="opt.text || !opt.image_url" dir="auto" v-html="renderMathAndText(opt.text || '(Belum ada teks opsi)')"></div>
                  <img v-if="opt.image_url" :src="opt.image_url" alt="Opsi" class="max-h-16 rounded object-contain" />
                </div>
                <span v-if="opt.is_correct" class="text-[10px] font-bold text-emerald-800 bg-emerald-100 px-1.5 py-0.5 rounded shrink-0">
                  Kunci Benar
                </span>
              </div>
            </div>

            <!-- Pratinjau Pembahasan -->
            <div v-if="questionForm.explanation" class="p-2 bg-amber-50/60 rounded border border-amber-200/60 text-xs">
              <strong class="text-amber-800 uppercase text-[10px] block mb-0.5">Pembahasan:</strong>
              <div dir="auto" v-html="renderMathAndText(questionForm.explanation)"></div>
            </div>
          </div>
        </div>

        <!-- Lampiran Media Stimulus (Mendukung >1 Gambar / Ilustrasi) -->
        <div class="space-y-2.5 p-3 bg-brand-cream/40 rounded-md border border-brand-border">
          <div class="flex items-center justify-between">
            <label class="font-semibold text-brand-dark">Lampiran Media Stimulus</label>
            <select
              v-model="questionForm.media_type"
              class="px-2 py-1 bg-white border border-brand-border rounded text-xs text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary cursor-pointer"
            >
              <option value="none">Tidak Ada Media</option>
              <option value="image">Gambar (Diagram / Grafik / Foto)</option>
            </select>
          </div>

          <!-- Unggah Multi-Gambar Stimulus -->
          <div v-if="questionForm.media_type === 'image'" class="space-y-2.5">
            <div class="flex flex-wrap items-center gap-2">
              <label
                class="inline-flex items-center gap-1.5 px-3 py-1.5 bg-white border border-brand-border rounded-md text-xs font-semibold text-brand-dark hover:bg-brand-cream transition-colors cursor-pointer"
                :class="isUploadingMedia ? 'opacity-60 pointer-events-none' : ''"
              >
                <Upload class="w-3.5 h-3.5" />
                <span>
                  {{ isUploadingMedia ? 'Mengunggah...' : (questionForm.stimulus_images.length ? 'Tambah Gambar Lagi' : 'Pilih Berkas Gambar') }}
                </span>
                <input
                  type="file"
                  accept="image/*"
                  multiple
                  class="hidden"
                  @change="handleUploadStimulusMedia"
                  :disabled="isUploadingMedia"
                />
              </label>
              <span class="text-[11px] text-brand-muted">
                Dapat memilih lebih dari 1 gambar sekaligus.
              </span>
              <button
                v-if="questionForm.stimulus_images.length > 0"
                type="button"
                @click="clearAllStimulusImages"
                class="ml-auto text-xs text-red-600 hover:underline cursor-pointer"
              >
                Hapus Semua ({{ questionForm.stimulus_images.length }})
              </button>
            </div>
            <div v-if="questionForm.stimulus_images.length > 0" class="flex flex-wrap gap-2.5 pt-1">
              <div
                v-for="(imgUrl, imgIdx) in questionForm.stimulus_images"
                :key="`${imgUrl}-${imgIdx}`"
                class="relative group rounded-md border border-brand-border bg-white p-1.5 shadow-2xs"
              >
                <span class="absolute top-1 left-1 px-1.5 py-0.5 rounded bg-slate-900/75 text-white text-[10px] font-bold">
                  #{{ imgIdx + 1 }}
                </span>
                <button
                  type="button"
                  @click="removeStimulusImage(imgIdx)"
                  class="absolute -top-2 -right-2 w-5 h-5 rounded-full bg-red-600 text-white flex items-center justify-center hover:bg-red-700 shadow-xs cursor-pointer"
                  :title="`Hapus gambar #${imgIdx + 1}`"
                >
                  <X class="w-3 h-3" />
                </button>
                <img :src="imgUrl" :alt="`Pratinjau Stimulus ${imgIdx + 1}`" class="h-28 w-auto max-w-[180px] rounded object-contain" />
              </div>
            </div>
          </div>
        </div>

        <!-- Pilihan Ganda: Form Opsi Jawaban Dinamis -->
        <div v-if="questionForm.type === 'multiple_choice'" class="space-y-2.5">
          <div class="flex items-center justify-between">
            <label class="font-semibold text-brand-dark">
              Pilihan Jawaban (Tandai radio untuk kunci jawaban benar)
            </label>
            <button
              v-if="questionForm.options.length < 5"
              type="button"
              @click="addOption"
              class="inline-flex items-center gap-1 text-[11px] font-semibold text-brand-primary hover:underline cursor-pointer"
            >
              <Plus class="w-3.5 h-3.5" />
              <span>Tambah Opsi {{ ['A', 'B', 'C', 'D', 'E'][questionForm.options.length] }}</span>
            </button>
          </div>

          <div class="space-y-2">
            <div
              v-for="(opt, idx) in questionForm.options"
              :key="idx"
              class="p-2 rounded-md border transition-colors space-y-1.5"
              :class="opt.is_correct ? 'bg-emerald-50/70 border-emerald-300' : 'bg-brand-cream/20 border-brand-border'"
            >
              <div class="flex items-center gap-2">
                <input
                  type="radio"
                  name="correctOption"
                  :checked="opt.is_correct"
                  @change="setCorrectOption(idx)"
                  title="Pilih sebagai kunci jawaban yang benar"
                  class="w-3.5 h-3.5 text-emerald-600 focus:ring-emerald-500 cursor-pointer"
                />

                <span class="w-5 h-5 rounded-full flex items-center justify-center font-bold text-[11px] shrink-0"
                      :class="opt.is_correct ? 'bg-emerald-600 text-white' : 'bg-brand-sand/50 text-brand-dark'">
                  {{ opt.key }}
                </span>

                <input
                  v-model="opt.text"
                  type="text"
                  dir="auto"
                  style="font-family: 'Lexend', 'Plus Jakarta Sans', 'Noto Sans Javanese', 'Amiri', 'Traditional Arabic', sans-serif;"
                  :placeholder="`Teks jawaban opsi ${opt.key}...`"
                  class="flex-1 px-3 py-1.5 rounded-md border border-brand-border bg-white text-xs text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
                />

                <label
                  class="p-1.5 text-brand-muted hover:text-brand-dark rounded hover:bg-white border border-brand-border cursor-pointer shrink-0 inline-flex items-center gap-1"
                  :class="isUploadingOptionImage === idx ? 'opacity-50 pointer-events-none' : ''"
                  :title="opt.images?.length ? `${opt.images.length} gambar terpasang (klik untuk tambah)` : 'Unggah gambar opsi (bisa lebih dari 1)'"
                >
                  <ImageIcon class="w-3.5 h-3.5" :class="opt.images?.length ? 'text-emerald-600' : ''" />
                  <span v-if="opt.images?.length" class="text-[10px] font-bold text-emerald-700">{{ opt.images.length }}</span>
                  <input
                    type="file"
                    accept="image/*"
                    multiple
                    class="hidden"
                    :disabled="isUploadingOptionImage === idx"
                    @change="e => handleUploadOptionImage(e, idx)"
                  />
                </label>

                <button
                  v-if="questionForm.options.length > 2"
                  type="button"
                  @click="removeOption(idx)"
                  class="p-1.5 text-brand-muted hover:text-red-600 rounded hover:bg-red-50 transition-colors cursor-pointer shrink-0"
                  title="Hapus pilihan ini"
                >
                  <X class="w-3.5 h-3.5" />
                </button>
              </div>

              <!-- Pratinjau Rumus Inline atau Aksara Arab jika mengandung $ atau Arab -->
              <div v-if="opt.text && (opt.text.includes('$') || hasArabic(opt.text))" class="ml-11 px-2.5 py-1 bg-white rounded border border-brand-border text-xs" dir="auto">
                <span class="text-[10px] text-brand-muted font-bold mr-1.5 uppercase">Pratinjau:</span>
                <span v-html="renderMathAndText(opt.text)"></span>
              </div>

              <!-- Pratinjau Multi-Gambar Opsi jika diunggah -->
              <div v-if="opt.images?.length" class="ml-11 flex flex-wrap items-center gap-2 pt-0.5">
                <div
                  v-for="(optImgUrl, optImgIdx) in opt.images"
                  :key="`${optImgUrl}-${optImgIdx}`"
                  class="relative rounded border border-brand-border bg-white p-1"
                >
                  <img :src="optImgUrl" :alt="`Gambar Opsi ${opt.key} #${optImgIdx + 1}`" class="max-h-16 rounded object-contain" />
                  <button
                    type="button"
                    @click="removeOptionImage(idx, optImgIdx)"
                    class="absolute -top-1.5 -right-1.5 w-4 h-4 rounded-full bg-red-600 text-white flex items-center justify-center hover:bg-red-700 cursor-pointer shadow-2xs"
                    :title="`Hapus gambar ${opt.key} #${optImgIdx + 1}`"
                  >
                    <X class="w-2.5 h-2.5" />
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Penjelasan / Pembahasan -->
        <div>
          <label class="block font-semibold text-brand-dark mb-1">
            Penjelasan / Pembahasan Soal (Opsional)
          </label>
          <textarea
            v-model="questionForm.explanation"
            rows="2"
            dir="auto"
            style="font-family: 'Lexend', 'Plus Jakarta Sans', 'Noto Sans Javanese', 'Amiri', 'Traditional Arabic', sans-serif;"
            placeholder="Keterangan langkah penyelesaian atau rujukan materi untuk siswa..."
            class="w-full px-3 py-1.5 rounded-md border border-brand-border bg-white text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary"
          ></textarea>
        </div>
      </form>

      <!-- Tombol Aksi Footer -->
      <template #footer>
        <button
          type="button"
          @click="closeQuestionModal"
          class="px-3.5 py-1.5 rounded-md border border-brand-border bg-white text-xs font-semibold text-brand-dark hover:bg-brand-cream transition-colors cursor-pointer"
        >
          Batal
        </button>
        <button
          type="submit"
          form="questionFormModal"
          :disabled="isSavingQuestion"
          class="px-4 py-1.5 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark transition-colors inline-flex items-center gap-2 cursor-pointer disabled:opacity-50"
        >
          <span v-if="isSavingQuestion">Menyimpan...</span>
          <span v-else>{{ questionModalMode === 'create' ? 'Simpan Butir Soal' : 'Simpan Perubahan' }}</span>
        </button>
      </template>
    </BaseModal>

    <!-- Modal Wizard Impor Butir Soal (3 Langkah) -->
    <BaseModal
      :isOpen="showImportModal"
      title="Impor Butir Soal Massal"
      max-width="max-w-4xl"
      @close="closeImportModal"
    >
      <div class="space-y-4">
        <!-- Wizard Step Indicator -->
        <div class="flex items-center justify-between border-b border-brand-border pb-3">
          <div class="flex items-center gap-2">
            <span
              :class="[
                'w-6 h-6 rounded-full flex items-center justify-center text-xs font-bold transition-colors',
                importStep === 1 ? 'bg-brand-primary text-white' : 'bg-emerald-100 text-emerald-800'
              ]"
            >
              1
            </span>
            <span :class="['text-xs font-bold', importStep === 1 ? 'text-brand-dark' : 'text-brand-muted']">
              Unggah Berkas
            </span>
          </div>

          <div class="w-8 h-0.5 bg-brand-border"></div>

          <div class="flex items-center gap-2">
            <span
              :class="[
                'w-6 h-6 rounded-full flex items-center justify-center text-xs font-bold transition-colors',
                importStep === 2 ? 'bg-brand-primary text-white' : (importStep > 2 ? 'bg-emerald-100 text-emerald-800' : 'bg-brand-sand text-brand-muted')
              ]"
            >
              2
            </span>
            <span :class="['text-xs font-bold', importStep === 2 ? 'text-brand-dark' : 'text-brand-muted']">
              Pratinjau & Validasi
            </span>
          </div>

          <div class="w-8 h-0.5 bg-brand-border"></div>

          <div class="flex items-center gap-2">
            <span
              :class="[
                'w-6 h-6 rounded-full flex items-center justify-center text-xs font-bold transition-colors',
                importStep === 3 ? 'bg-emerald-600 text-white' : 'bg-brand-sand text-brand-muted'
              ]"
            >
              3
            </span>
            <span :class="['text-xs font-bold', importStep === 3 ? 'text-brand-dark' : 'text-brand-muted']">
              Selesai
            </span>
          </div>
        </div>

        <!-- TAHAP 1: UNGGAH BERKAS -->
        <div v-if="importStep === 1" class="space-y-4 py-2">
          <!-- Dropzone Area -->
          <div
            @dragover.prevent="isDraggingFile = true"
            @dragleave.prevent="isDraggingFile = false"
            @drop.prevent="handleFileDrop"
            :class="[
              'border-2 border-dashed rounded-lg p-6 text-center transition-colors cursor-pointer',
              isDraggingFile ? 'border-brand-primary bg-indigo-50/50' : 'border-brand-border hover:border-brand-primary/60 bg-brand-surface'
            ]"
            @click="importFileInputRef?.click()"
          >
            <input
              ref="importFileInputRef"
              type="file"
              accept=".docx"
              class="hidden"
              @change="handleFileSelect"
            />
            <div class="flex flex-col items-center justify-center gap-2">
              <div class="p-3 rounded-full bg-blue-50 text-blue-700">
                <Upload class="w-6 h-6" />
              </div>
              <div>
                <p class="text-xs font-bold text-brand-dark">
                  Klik untuk memilih berkas atau seret berkas ke area ini
                </p>
                <p class="text-[11px] text-brand-muted mt-0.5">
                  Mendukung format dokumen Microsoft Word (.docx)
                </p>
              </div>
            </div>
          </div>

          <!-- Berkas Terpilih -->
          <div
            v-if="selectedImportFile"
            class="flex items-center justify-between p-3 rounded-md border border-brand-border bg-white shadow-xs"
          >
            <div class="flex items-center gap-2.5 min-w-0">
              <div class="p-2 rounded bg-blue-50 text-blue-700">
                <FileText class="w-4 h-4 text-blue-700" />
              </div>
              <div class="min-w-0">
                <p class="text-xs font-bold text-brand-dark truncate">
                  {{ selectedImportFile.name }}
                </p>
                <p class="text-[10px] text-brand-muted font-medium">
                  {{ formatFileSize(selectedImportFile.size) }}
                </p>
              </div>
            </div>
            <button
              type="button"
              @click.stop="selectedImportFile = null"
              class="p-1 rounded text-brand-muted hover:text-red-600 transition-colors cursor-pointer"
              title="Batalkan pilihan berkas"
            >
              <X class="w-4 h-4" />
            </button>
          </div>

          <!-- Petunjuk & Tombol Template -->
          <div class="p-3 rounded-md border border-brand-border bg-brand-sand/50 text-brand-dark space-y-2">
            <div class="flex items-start gap-2">
              <HelpCircle class="w-4 h-4 text-brand-muted shrink-0 mt-0.5" />
              <div class="text-[11px] leading-relaxed">
                <p class="font-bold text-brand-dark mb-1">Panduan Pengunggahan Berkas:</p>
                <ul class="list-disc pl-4 space-y-0.5 text-brand-muted">
                  <li>Gunakan berkas dokumen Microsoft Word <strong>.docx</strong> resmi dari tombol unduh di bawah ini.</li>
                  <li>Anda dapat langsung menyalin (Copy-Paste) atau menyisipkan gambar ke dalam sel tabel Word pada soal maupun opsi jawaban.</li>
                  <li>Sistem akan mengekstrak otomatis seluruh gambar stimulus tanpa perlu membungkus berkas ke dalam ZIP.</li>
                  <li>Sistem akan memvalidasi butir soal terlebih dahulu sebelum disimpan ke database.</li>
                </ul>
              </div>
            </div>
            <div class="pt-1 flex items-center justify-end">
              <button
                type="button"
                @click="handleDownloadTemplate"
                class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded border border-brand-border bg-white text-[11px] font-semibold text-brand-dark hover:bg-brand-cream transition-colors cursor-pointer"
              >
                <Download class="w-3.5 h-3.5 text-brand-muted" />
                <span>Unduh Template Soal Resmi (.docx)</span>
              </button>
            </div>
          </div>
        </div>

        <!-- TAHAP 2: PRATINJAU & VALIDASI HASIL (DRY-RUN) -->
        <div v-if="importStep === 2" class="space-y-3 py-1">
          <!-- Ringkasan Validasi -->
          <div class="grid grid-cols-2 sm:grid-cols-4 gap-2">
            <div class="p-2.5 rounded-md border border-brand-border bg-brand-surface">
              <span class="text-[10px] font-semibold text-brand-muted uppercase">Total Butir</span>
              <p class="text-base font-bold text-brand-dark mt-0.5">{{ validationResult?.total_rows || 0 }}</p>
            </div>
            <div class="p-2.5 rounded-md border border-emerald-200 bg-emerald-50">
              <span class="text-[10px] font-semibold text-emerald-800 uppercase">Siap Diimpor</span>
              <p class="text-base font-bold text-emerald-900 mt-0.5">{{ validationResult?.valid_rows || 0 }}</p>
            </div>
            <div class="p-2.5 rounded-md border border-red-200 bg-red-50">
              <span class="text-[10px] font-semibold text-red-800 uppercase">Baris Galat</span>
              <p class="text-base font-bold text-red-900 mt-0.5">{{ validationResult?.invalid_rows || 0 }}</p>
            </div>
            <div class="p-2.5 rounded-md border border-brand-border bg-brand-surface">
              <span class="text-[10px] font-semibold text-brand-muted uppercase">Lampiran Gambar</span>
              <p class="text-xs font-bold text-brand-dark mt-1">
                {{ validationResult?.has_images ? 'Terdeteksi (Gambar)' : 'Teks Murni' }}
              </p>
            </div>
          </div>

          <!-- Pilihan Mode Impor: Tambah (Append) vs Timpa (Replace) -->
          <div class="p-3 rounded-md border border-brand-border bg-brand-surface space-y-2">
            <label class="block text-xs font-bold text-brand-dark">Pilihan Mode Impor:</label>
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
              <label
                class="flex items-start gap-2.5 p-2.5 rounded-md border cursor-pointer transition-colors"
                :class="importMode === 'append' ? 'border-brand-primary bg-brand-primary/5' : 'border-brand-border bg-white hover:bg-brand-cream/30'"
              >
                <input
                  type="radio"
                  value="append"
                  v-model="importMode"
                  class="mt-0.5 text-brand-primary focus:ring-brand-primary cursor-pointer"
                />
                <div>
                  <p class="text-xs font-bold text-brand-dark">Mode Tambah (Append)</p>
                  <p class="text-[11px] text-brand-muted mt-0.5 leading-relaxed">
                    Menambahkan butir soal baru tanpa menghapus naskah lama (cocok untuk mencicil soal).
                  </p>
                </div>
              </label>

              <label
                class="flex items-start gap-2.5 p-2.5 rounded-md border cursor-pointer transition-colors"
                :class="importMode === 'replace' ? 'border-amber-500 bg-amber-50/50' : 'border-brand-border bg-white hover:bg-brand-cream/30'"
              >
                <input
                  type="radio"
                  value="replace"
                  v-model="importMode"
                  class="mt-0.5 text-amber-600 focus:ring-amber-500 cursor-pointer"
                />
                <div>
                  <p class="text-xs font-bold text-brand-dark">Mode Timpa (Replace / Overwrite)</p>
                  <p class="text-[11px] text-brand-muted mt-0.5 leading-relaxed">
                    Mengosongkan butir soal lama dan menggantinya dengan naskah baru. Mencegah duplikasi.
                  </p>
                </div>
              </label>
            </div>

            <!-- Catatan Peringatan Jika Mode Timpa Dipilih -->
            <div v-if="importMode === 'replace'" class="flex items-start gap-2 p-2 rounded bg-amber-50 border border-amber-200 text-amber-900 text-[11px] leading-relaxed">
              <AlertTriangle class="w-4 h-4 text-amber-700 shrink-0 mt-0.5" />
              <div>
                <span class="font-bold">Peringatan:</span>
                Sebanyak <strong>{{ questionStats.total }}</strong> butir soal lama yang tersimpan di bank soal ini akan dihapus permanen dan digantikan oleh data dari berkas impor baru.
              </div>
            </div>
          </div>

          <!-- Opsi Lewati Baris Galat -->
          <div v-if="validationResult?.invalid_rows > 0" class="flex items-center justify-between p-2.5 rounded-md border border-amber-200 bg-amber-50">
            <div class="flex items-center gap-2">
              <AlertTriangle class="w-4 h-4 text-amber-700 shrink-0" />
              <label for="skipErrorsToggle" class="text-xs font-semibold text-amber-900 cursor-pointer">
                Lewati baris yang memuat galat dan tetap impor {{ validationResult?.valid_rows || 0 }} butir soal yang valid
              </label>
            </div>
            <input
              id="skipErrorsToggle"
              type="checkbox"
              v-model="skipErrors"
              class="w-4 h-4 text-brand-primary rounded border-brand-border focus:ring-brand-primary cursor-pointer"
            />
          </div>

          <!-- Tabel Pratinjau Baris Soal -->
          <div class="border border-brand-border rounded-md overflow-hidden max-h-72 overflow-y-auto">
            <table class="w-full text-left text-xs border-collapse">
              <thead class="bg-brand-sand sticky top-0 z-10 border-b border-brand-border text-brand-muted font-bold text-[10px] uppercase tracking-wider">
                <tr>
                  <th class="p-2 text-center w-12">Baris</th>
                  <th class="p-2 w-20">Status</th>
                  <th class="p-2 w-24">Tipe</th>
                  <th class="p-2 min-w-[200px]">Teks Pertanyaan</th>
                  <th class="p-2 w-24">Gambar</th>
                  <th class="p-2 w-28">Kunci / Opsi</th>
                  <th class="p-2 min-w-[150px]">Keterangan</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-brand-border bg-white">
                <tr
                  v-for="row in validationResult?.rows || []"
                  :key="row.row_number"
                  :class="row.is_valid ? 'hover:bg-brand-surface' : 'bg-red-50/40 hover:bg-red-50/70'"
                >
                  <td class="p-2 text-center font-bold text-brand-muted">
                    #{{ row.row_number }}
                  </td>
                  <td class="p-2 whitespace-nowrap">
                    <span
                      v-if="row.is_valid"
                      class="px-1.5 py-0.5 rounded text-[10px] font-bold bg-emerald-100 text-emerald-800"
                    >
                      Valid
                    </span>
                    <span
                      v-else
                      class="px-1.5 py-0.5 rounded text-[10px] font-bold bg-red-100 text-red-800"
                    >
                      Galat
                    </span>
                  </td>
                  <td class="p-2 whitespace-nowrap text-[11px] font-medium text-brand-dark">
                    {{ row.type === 'multiple_choice' ? 'Pilihan Ganda' : 'Esai' }}
                  </td>
                  <td class="p-2 text-brand-dark">
                    <div class="line-clamp-2" dir="auto" v-html="renderMathAndText(row.prompt)"></div>
                  </td>
                  <td class="p-2 whitespace-nowrap text-[10px] text-brand-muted">
                    <span v-if="row.image_file" class="px-1 py-0.5 rounded bg-brand-sand font-mono">
                      {{ row.image_file }}
                    </span>
                    <span v-else>-</span>
                  </td>
                  <td class="p-2 whitespace-nowrap text-brand-dark">
                    <div v-if="row.type === 'multiple_choice'" class="flex items-center gap-1.5">
                      <span class="px-1.5 py-0.5 rounded bg-indigo-100 text-indigo-800 font-bold text-[10px]">
                        Kunci: {{ row.correct_key || '-' }}
                      </span>
                    </div>
                    <span v-else class="text-brand-muted text-[10px]">-</span>
                  </td>
                  <td class="p-2 text-[11px]">
                    <div v-if="!row.is_valid" class="text-red-700 space-y-0.5">
                      <div v-for="(errMsg, errIdx) in row.errors" :key="errIdx" class="flex items-start gap-1">
                        <span class="text-red-500 font-bold">•</span>
                        <span>{{ errMsg }}</span>
                      </div>
                    </div>
                    <span v-else class="text-emerald-700 text-[10px] font-medium">Siap disimpan</span>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <!-- TAHAP 3: SELESAI / RINGKASAN SUKSES -->
        <div v-if="importStep === 3" class="py-6 text-center space-y-3">
          <div class="w-12 h-12 rounded-full bg-emerald-100 text-emerald-700 flex items-center justify-center mx-auto">
            <CheckCircle2 class="w-7 h-7" />
          </div>
          <div>
            <h3 class="text-base font-bold text-brand-dark">
              {{ importMode === 'replace' ? 'Butir Soal Berhasil Digantikan' : 'Impor Butir Soal Berhasil Disimpan' }}
            </h3>
            <p class="text-xs text-brand-muted mt-1">
              {{ importMode === 'replace' ? 'Seluruh butir soal lama telah digantikan secara bersih dengan naskah baru.' : 'Data butir soal telah berhasil ditambahkan ke bank soal ini.' }}
            </p>
          </div>

          <div class="inline-flex items-center gap-4 p-3 rounded-lg border border-brand-border bg-brand-surface text-xs font-semibold text-brand-dark">
            <div>
              <span class="text-emerald-700 font-bold text-sm">{{ importSummary?.imported_count || 0 }}</span>
              <span class="text-brand-muted ml-1">Soal Disimpan</span>
            </div>
            <div class="w-px h-4 bg-brand-border"></div>
            <div>
              <span class="text-brand-muted font-bold text-sm">{{ importSummary?.skipped_count || 0 }}</span>
              <span class="text-brand-muted ml-1">Soal Dilewati</span>
            </div>
          </div>
        </div>
      </div>

      <!-- Footer Tombol Aksi Modal Impor -->
      <template #footer>
        <div class="flex items-center justify-between w-full">
          <div>
            <button
              v-if="importStep === 2"
              type="button"
              @click="importStep = 1"
              :disabled="isExecutingImport"
              class="px-3 py-1.5 rounded border border-brand-border bg-white text-xs font-semibold text-brand-dark hover:bg-brand-cream transition-colors cursor-pointer"
            >
              Pilih Berkas Lain
            </button>
          </div>

          <div class="flex items-center gap-2">
            <button
              type="button"
              @click="closeImportModal"
              :disabled="isValidatingImport || isExecutingImport"
              class="px-3.5 py-1.5 rounded-md border border-brand-border bg-white text-xs font-semibold text-brand-dark hover:bg-brand-cream transition-colors cursor-pointer"
            >
              {{ importStep === 3 ? 'Tutup' : 'Batal' }}
            </button>

            <!-- Tombol Validasi (Tahap 1) -->
            <button
              v-if="importStep === 1"
              type="button"
              @click="handleStartValidation"
              :disabled="!selectedImportFile || isValidatingImport"
              class="px-4 py-1.5 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark transition-colors inline-flex items-center gap-1.5 cursor-pointer disabled:opacity-50"
            >
              <RefreshCw v-if="isValidatingImport" class="w-3.5 h-3.5 animate-spin" />
              <span>{{ isValidatingImport ? 'Memeriksa Format...' : 'Mulai Validasi Berkas' }}</span>
            </button>

            <!-- Tombol Eksekusi Simpan (Tahap 2) -->
            <button
              v-if="importStep === 2"
              type="button"
              @click="handleExecuteImport"
              :disabled="
                isExecutingImport ||
                validationResult?.valid_rows === 0 ||
                (!skipErrors && validationResult?.invalid_rows > 0)
              "
              class="px-4 py-1.5 rounded-md text-white text-xs font-semibold transition-colors inline-flex items-center gap-1.5 cursor-pointer disabled:opacity-50"
              :class="importMode === 'replace' ? 'bg-amber-600 hover:bg-amber-700' : 'bg-emerald-700 hover:bg-emerald-800'"
            >
              <RefreshCw v-if="isExecutingImport" class="w-3.5 h-3.5 animate-spin" />
              <span>
                {{ isExecutingImport ? 'Menyimpan...' : (importMode === 'replace' ? `Timpa & Simpan ${validationResult?.valid_rows || 0} Soal` : `Tambahkan ${validationResult?.valid_rows || 0} Soal`) }}
              </span>
            </button>

            <!-- Tombol Selesai (Tahap 3) -->
            <button
              v-if="importStep === 3"
              type="button"
              @click="closeImportModal"
              class="px-4 py-1.5 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark transition-colors cursor-pointer"
            >
              Tutup & Muat Bank Soal
            </button>
          </div>
        </div>
      </template>
    </BaseModal>

    <!-- MODAL BANTUAN RUMUS MATEMATIKA (KATEX) -->
    <BaseModal
      :isOpen="showMathHelperModal"
      maxWidth="max-w-4xl"
      @close="showMathHelperModal = false"
    >
      <template #header>
        <div class="px-5 py-4 border-b border-brand-border flex items-center justify-between shrink-0 bg-white">
          <div class="flex items-center gap-3">
            <div>
              <h3 class="text-sm font-bold text-brand-dark leading-tight flex items-center gap-2">
                <Calculator class="w-4 h-4 text-brand-primary" />
                <span>Panduan & Koleksi Rumus Matematika (KaTeX)</span>
              </h3>
              <p class="text-xs text-brand-muted mt-0.5">
                Pilih simbol cepat, rumus terstruktur mapel Matematika/Fisika, atau gunakan playground untuk uji coba rumus KaTeX.
              </p>
            </div>
          </div>
          <button
            type="button"
            @click="showMathHelperModal = false"
            aria-label="Tutup jendela modal"
            class="p-1 rounded text-brand-muted hover:text-brand-dark hover:bg-brand-cream transition-colors cursor-pointer"
          >
            <X class="w-4 h-4" />
          </button>
        </div>
      </template>

      <!-- Isi Modal -->
      <div class="space-y-4 text-sm">
        <!-- Tab Navigasi -->
        <div class="flex items-center gap-2 border-b border-brand-border pb-2">
          <button
            type="button"
            @click="mathActiveTab = 'shortcuts'"
            :class="['px-3 py-1.5 rounded-md text-xs font-semibold transition-colors cursor-pointer', mathActiveTab === 'shortcuts' ? 'bg-brand-primary text-white' : 'bg-brand-cream text-brand-dark hover:bg-brand-sand']"
          >
            Simbol & Notasi Cepat
          </button>
          <button
            type="button"
            @click="mathActiveTab = 'categories'"
            :class="['px-3 py-1.5 rounded-md text-xs font-semibold transition-colors cursor-pointer', mathActiveTab === 'categories' ? 'bg-brand-primary text-white' : 'bg-brand-cream text-brand-dark hover:bg-brand-sand']"
          >
            Formula Mapel (SMP & SMA)
          </button>
          <button
            type="button"
            @click="mathActiveTab = 'playground'"
            :class="['px-3 py-1.5 rounded-md text-xs font-semibold transition-colors cursor-pointer', mathActiveTab === 'playground' ? 'bg-brand-primary text-white' : 'bg-brand-cream text-brand-dark hover:bg-brand-sand']"
          >
            Uji Coba & Playground KaTeX
          </button>
        </div>

        <!-- TAB 1: Simbol & Notasi Cepat -->
        <div v-if="mathActiveTab === 'shortcuts'" class="space-y-3.5">
          <p class="text-xs text-brand-muted">
            Klik salah satu simbol atau rumus dasar di bawah ini untuk langsung menyisipkannya ke butir pertanyaan soal:
          </p>
          <div class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-5 gap-2.5">
            <button
              v-for="sym in mathShortcuts"
              :key="sym.label"
              type="button"
              @click="insertMathFormula(sym.snippet)"
              class="flex flex-col items-center justify-center p-3 rounded-lg border border-brand-border bg-white hover:border-brand-primary hover:bg-brand-cream/50 transition-all text-center group cursor-pointer shadow-2xs"
            >
              <div class="h-9 flex items-center justify-center text-brand-dark text-base" v-html="renderLatexOnly(sym.formula)"></div>
              <span class="text-xs font-semibold text-brand-dark mt-1">{{ sym.label }}</span>
              <span class="text-[10px] font-mono text-brand-muted truncate max-w-full px-1">{{ sym.snippet.trim() }}</span>
            </button>
          </div>
        </div>

        <!-- TAB 2: Formula Mapel (SMP & SMA) -->
        <div v-else-if="mathActiveTab === 'categories'" class="space-y-5">
          <div v-for="cat in MATH_CATEGORIES" :key="cat.category" class="space-y-2.5">
            <div class="flex items-center gap-2 border-b border-brand-border/60 pb-1.5">
              <span class="w-2 h-2 rounded-full bg-brand-primary"></span>
              <h4 class="text-xs sm:text-sm font-bold text-brand-dark uppercase tracking-wider">{{ cat.category }}</h4>
            </div>
            <div class="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 gap-3">
              <div
                v-for="f in cat.items"
                :key="f.label"
                class="p-3 bg-white rounded-lg border border-brand-border hover:border-brand-primary/80 transition-all flex flex-col justify-between shadow-2xs"
              >
                <div>
                  <div class="flex items-center justify-between">
                    <span class="text-xs font-bold text-brand-dark">{{ f.label }}</span>
                    <span v-if="f.isBlock" class="text-[9px] px-1.5 py-0.5 rounded bg-brand-cream text-brand-muted font-mono">Blok</span>
                    <span v-else class="text-[9px] px-1.5 py-0.5 rounded bg-brand-cream text-brand-muted font-mono">Inline</span>
                  </div>
                  <p class="text-[11px] text-brand-muted mt-0.5 line-clamp-1">{{ f.tip }}</p>
                  <div
                    class="my-2.5 p-2 bg-brand-cream/30 rounded border border-brand-border/50 flex items-center justify-center min-h-[44px] overflow-x-auto text-sm text-brand-dark"
                    v-html="renderLatexOnly(f.latex, f.isBlock)"
                  ></div>
                </div>
                <button
                  type="button"
                  @click="insertMathFormula(f.isBlock ? `\n$$\n${f.latex}\n$$\n` : `$${f.latex}$`)"
                  class="w-full mt-2 py-1 px-2.5 bg-brand-primary/10 hover:bg-brand-primary text-brand-primary hover:text-white rounded text-xs font-semibold transition-colors cursor-pointer text-center"
                >
                  Sisipkan Rumus
                </button>
              </div>
            </div>
          </div>
        </div>

        <!-- TAB 3: Uji Coba & Playground KaTeX -->
        <div v-else-if="mathActiveTab === 'playground'" class="space-y-4">
          <p class="text-xs text-brand-muted">
            Tuliskan kode LaTeX pada kolom input di bawah ini untuk melihat pratinjau langsung rumus matematika secara instan sebelum disisipkan:
          </p>

          <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div class="space-y-2">
              <label class="block text-xs font-bold text-brand-dark uppercase tracking-wider">
                Input Kode LaTeX:
              </label>
              <textarea
                v-model="mathPlaygroundInput"
                rows="6"
                placeholder="Contoh: \frac{-b \pm \sqrt{b^2 - 4ac}}{2a}"
                class="w-full px-3 py-2 rounded-md border border-brand-border bg-white text-brand-dark font-mono text-xs sm:text-sm focus:outline-none focus:ring-1 focus:ring-brand-primary"
              ></textarea>
              <div class="flex flex-wrap gap-1.5 text-[11px]">
                <span class="text-brand-muted">Contoh cepat:</span>
                <button
                  type="button"
                  @click="mathPlaygroundInput = '\\int_{0}^{\\pi} \\sin(x) \\, dx = 2'"
                  class="text-brand-primary hover:underline cursor-pointer"
                >
                  Integral
                </button>
                <span>&bull;</span>
                <button
                  type="button"
                  @click="mathPlaygroundInput = '\\lim_{x \\to 0} \\frac{\\sin x}{x} = 1'"
                  class="text-brand-primary hover:underline cursor-pointer"
                >
                  Limit
                </button>
                <span>&bull;</span>
                <button
                  type="button"
                  @click="mathPlaygroundInput = '\\begin{pmatrix} a & b \\\\ c & d \\end{pmatrix}'"
                  class="text-brand-primary hover:underline cursor-pointer"
                >
                  Matriks
                </button>
              </div>
            </div>

            <div class="space-y-2">
              <label class="block text-xs font-bold text-brand-dark uppercase tracking-wider">
                Pratinjau Hasil KaTeX:
              </label>
              <div class="p-4 bg-brand-cream/30 rounded-md border border-brand-border min-h-[148px] flex items-center justify-center overflow-x-auto">
                <div
                  v-if="mathPlaygroundInput && mathPlaygroundInput.trim()"
                  class="text-base sm:text-lg text-brand-dark"
                  v-html="renderLatexOnly(mathPlaygroundInput, true)"
                ></div>
                <span v-else class="text-xs text-brand-muted italic">Ketikkan formula di sisi kiri untuk melihat pratinjau</span>
              </div>
            </div>
          </div>

          <div class="flex items-center justify-end gap-2 pt-2 border-t border-brand-border">
            <button
              type="button"
              @click="insertMathFormula(`$${mathPlaygroundInput.trim()}$`)"
              :disabled="!mathPlaygroundInput || !mathPlaygroundInput.trim()"
              class="px-3.5 py-1.5 rounded-md border border-brand-border bg-white text-brand-dark text-xs font-semibold hover:bg-brand-cream transition-colors cursor-pointer disabled:opacity-50"
            >
              Sisipkan Inline ($...$)
            </button>
            <button
              type="button"
              @click="insertMathFormula(`\n$$\n${mathPlaygroundInput.trim()}\n$$\n`)"
              :disabled="!mathPlaygroundInput || !mathPlaygroundInput.trim()"
              class="px-4 py-1.5 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark transition-colors cursor-pointer disabled:opacity-50"
            >
              Sisipkan Blok ($$...$$)
            </button>
          </div>
        </div>
      </div>

      <!-- Footer Modal -->
      <template #footer>
        <div class="flex items-center justify-between w-full">
          <p class="text-xs text-brand-muted">
            Gunakan tanda dollar tunggal <code class="px-1 py-0.5 bg-brand-cream rounded text-brand-dark font-mono text-[11px]">$...$</code> untuk rumus inline atau ganda <code class="px-1 py-0.5 bg-brand-cream rounded text-brand-dark font-mono text-[11px]">$$...$$</code> untuk rumus blok.
          </p>
          <button
            type="button"
            @click="showMathHelperModal = false"
            class="px-4 py-1.5 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark transition-colors cursor-pointer"
          >
            Tutup Panduan
          </button>
        </div>
      </template>
    </BaseModal>

    <!-- MODAL PANDUAN TIPOGRAFI AKSARA ARAB -->
    <BaseModal
      :isOpen="showArabicHelperModal"
      maxWidth="max-w-4xl"
      @close="showArabicHelperModal = false"
    >
      <template #header>
        <div class="px-5 py-4 border-b border-brand-border flex items-center justify-between shrink-0 bg-white">
          <div class="flex items-center gap-3">
            <div>
              <h3 class="text-sm font-bold text-brand-dark leading-tight flex items-center gap-2">
                <Languages class="w-4 h-4 text-emerald-600" />
                <span>Panduan Penulisan & Kumpulan Aksara Arab</span>
              </h3>
              <p class="text-xs text-brand-muted mt-0.5">
                Dukungan tipografi otomatis: sistem mengenali aksara Arab, menerapkan font Amiri, ukuran proporsional, dan isolasi arah dua arah (BiDi).
              </p>
            </div>
          </div>
          <button
            type="button"
            @click="showArabicHelperModal = false"
            aria-label="Tutup jendela modal"
            class="p-1 rounded text-brand-muted hover:text-brand-dark hover:bg-brand-cream transition-colors cursor-pointer"
          >
            <X class="w-4 h-4" />
          </button>
        </div>
      </template>

      <!-- Isi Modal -->
      <div class="space-y-6 text-sm">
        <!-- Bagian 1: Cara Penggunaan & Fitur Otomatis -->
        <div class="p-4 sm:p-5 bg-white rounded-lg border border-brand-border space-y-3.5 shadow-xs">
          <h4 class="text-sm sm:text-base font-bold uppercase tracking-wider text-brand-dark flex items-center gap-2">
            <BookOpen class="w-4 h-4 text-emerald-600" />
            <span>1. Cara Penulisan & Deteksi Otomatis</span>
          </h4>
          <p class="text-xs sm:text-sm text-brand-dark leading-relaxed">
            Anda dapat langsung mengetik atau menempelkan (copy-paste) teks Arab dari kitab, Al-Quran, atau dokumen lainnya tanpa memerlukan kode atau tag khusus:
          </p>

          <div class="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
            <div class="p-3.5 bg-emerald-50/50 rounded-lg border border-emerald-200/80 space-y-2">
              <div class="flex items-center gap-2 font-bold text-sm text-emerald-950">
                <span class="w-2.5 h-2.5 rounded-full bg-emerald-600"></span>
                <span>Kalimat Campuran (Arab & Latin)</span>
              </div>
              <p class="text-emerald-900/80 text-xs sm:text-sm leading-relaxed">
                Teks Arab di dalam kalimat pertanyaan atau opsi jawaban otomatis diisolasi secara dua arah (BiDi). Tanda baca seperti tanda tanya, kurung, dan titik tidak akan tertukar posisinya.
              </p>
              <div class="p-2.5 bg-white rounded-md border border-emerald-200 font-sans text-xs sm:text-sm text-brand-dark">
                Lafadz <span class="font-arabic font-bold text-emerald-800 text-sm">كَتَبَ</span> (kataba) artinya dia telah menulis.
              </div>
            </div>

            <div class="p-3.5 bg-emerald-50/50 rounded-lg border border-emerald-200/80 space-y-2">
              <div class="flex items-center gap-2 font-bold text-sm text-emerald-950">
                <span class="w-2.5 h-2.5 rounded-full bg-emerald-600"></span>
                <span>Font Khusus & Skala Ukuran</span>
              </div>
              <p class="text-emerald-900/80 text-xs sm:text-sm leading-relaxed">
                Aksara Arab otomatis ditampilkan dengan font <strong>Amiri</strong>, skala font diperbesar 1.25x lipat, serta spasi baris longgar agar harakat fathah, kasrah, dan shaddah tampak jelas.
              </p>
              <div class="p-2.5 bg-white rounded-md border border-emerald-200 font-arabic text-right text-base text-brand-dark" dir="rtl">
                بِسْمِ اللَّهِ الرَّحْمَٰنِ الرَّحِيمِ
              </div>
            </div>
          </div>
        </div>

        <!-- Bagian 2: Kumpulan Frasa Arab Siap Pakai -->
        <div class="space-y-3">
          <div class="flex items-center justify-between pb-1.5 border-b border-brand-border">
            <h4 class="text-sm sm:text-base font-bold uppercase tracking-wider text-brand-dark">
              Kumpulan Lafadz & Frasa Arab Siap Pakai
            </h4>
            <span class="text-xs font-normal text-brand-muted">
              Klik "Sisipkan" untuk memasukkan lafadz ke butir soal
            </span>
          </div>

          <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <div
              v-for="item in ARABIC_PRESETS"
              :key="item.label"
              class="p-3.5 rounded-lg border border-brand-border bg-white hover:border-emerald-500/60 transition-colors flex flex-col justify-between gap-3 shadow-xs"
            >
              <div class="flex items-start justify-between gap-2.5">
                <div>
                  <span class="font-bold text-brand-dark text-sm sm:text-base block">{{ item.label }}</span>
                  <span class="text-xs text-brand-muted block mt-0.5">{{ item.tip }}</span>
                </div>
                <button
                  type="button"
                  @click="insertArabicPhrase(item)"
                  class="px-3 py-1.5 rounded-md bg-emerald-600 text-white text-xs font-semibold hover:bg-emerald-700 transition-colors cursor-pointer shrink-0 inline-flex items-center gap-1.5 shadow-xs"
                >
                  <Plus class="w-3.5 h-3.5" />
                  <span>Sisipkan</span>
                </button>
              </div>

              <!-- Tampilan Visual Arab -->
              <div class="p-3 bg-emerald-50/30 rounded-md border border-emerald-100 flex items-center justify-end overflow-x-auto min-h-[48px]">
                <span class="font-arabic text-lg sm:text-xl text-emerald-950 font-normal leading-loose" dir="rtl">
                  {{ item.text }}
                </span>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Footer Modal -->
      <template #footer>
        <div class="flex items-center justify-between w-full">
          <p class="text-xs text-brand-muted">
            Hasil penulisan dapat dipratinjau langsung pada tab <strong>Pratinjau Soal</strong> di samping tab editor.
          </p>
          <button
            type="button"
            @click="showArabicHelperModal = false"
            class="px-4 py-1.5 rounded-md bg-emerald-600 text-white text-xs font-semibold hover:bg-emerald-700 transition-colors cursor-pointer"
          >
            Tutup Panduan
          </button>
        </div>
      </template>
    </BaseModal>

    <!-- MODAL PANDUAN & PAPAN KETIK AKSARA JAWA -->
    <BaseModal
      :isOpen="showJavaneseHelperModal"
      maxWidth="max-w-4xl"
      @close="showJavaneseHelperModal = false"
    >
      <template #header>
        <div class="px-5 py-4 border-b border-brand-border flex items-center justify-between shrink-0 bg-white">
          <div class="flex items-center gap-3">
            <div>
              <h3 class="text-sm font-bold text-brand-dark leading-tight flex items-center gap-2">
                <Languages class="w-4 h-4 text-amber-600" />
                <span>Papan Ketik Virtual & Asisten Aksara Jawa</span>
              </h3>
              <p class="text-xs text-brand-muted mt-0.5">
                Ketik aksara Jawa menggunakan papan ketik visual, konversi cepat Latin ke Carakan, atau sisipkan frasa siap pakai.
              </p>
            </div>
          </div>
          <button
            type="button"
            @click="showJavaneseHelperModal = false"
            aria-label="Tutup jendela modal"
            class="p-1 rounded text-brand-muted hover:text-brand-dark hover:bg-brand-cream transition-colors cursor-pointer"
          >
            <X class="w-4 h-4" />
          </button>
        </div>
      </template>

      <!-- Isi Modal -->
      <div class="space-y-4 text-sm">
        <!-- Tab Navigasi -->
        <div class="flex items-center gap-2 border-b border-brand-border pb-2">
          <button
            type="button"
            @click="javaneseActiveTab = 'keyboard'"
            :class="['px-3 py-1.5 rounded-md text-xs font-semibold transition-colors cursor-pointer', javaneseActiveTab === 'keyboard' ? 'bg-amber-600 text-white' : 'bg-brand-cream text-brand-dark hover:bg-brand-sand']"
          >
            Papan Ketik (Keyboard)
          </button>
          <button
            type="button"
            @click="javaneseActiveTab = 'transliteration'"
            :class="['px-3 py-1.5 rounded-md text-xs font-semibold transition-colors cursor-pointer', javaneseActiveTab === 'transliteration' ? 'bg-amber-600 text-white' : 'bg-brand-cream text-brand-dark hover:bg-brand-sand']"
          >
            Konverter Cepat (Latin &rarr; Jawa)
          </button>
          <button
            type="button"
            @click="javaneseActiveTab = 'presets'"
            :class="['px-3 py-1.5 rounded-md text-xs font-semibold transition-colors cursor-pointer', javaneseActiveTab === 'presets' ? 'bg-amber-600 text-white' : 'bg-brand-cream text-brand-dark hover:bg-brand-sand']"
          >
            Frasa & Paribasan Siap Pakai
          </button>
        </div>

        <!-- TAB 1: Papan Ketik Virtual -->
        <div v-if="javaneseActiveTab === 'keyboard'" class="space-y-3.5">
          <!-- Textbox Hasil Papan Ketik -->
          <div class="p-3 bg-amber-50/50 rounded-lg border border-amber-200">
            <div class="flex items-center justify-between mb-1.5">
              <span class="text-xs font-semibold text-amber-900">Hasil Pengetikan Aksara Jawa:</span>
              <div class="flex items-center gap-2">
                <button
                  type="button"
                  @click="backspaceJavaneseVirtual"
                  class="px-2 py-0.5 rounded text-xs font-medium text-brand-dark bg-white border border-brand-border hover:bg-brand-cream cursor-pointer"
                  title="Hapus 1 karakter terakhir"
                >
                  &larr; Hapus (Backspace)
                </button>
                <button
                  type="button"
                  @click="clearJavaneseVirtual"
                  class="px-2 py-0.5 rounded text-xs font-medium text-red-600 bg-white border border-red-200 hover:bg-red-50 cursor-pointer"
                >
                  Bersihkan
                </button>
              </div>
            </div>
            <div class="min-h-[50px] p-2.5 bg-white rounded border border-amber-300 text-lg sm:text-xl font-javanese text-brand-dark flex items-center overflow-x-auto">
              <span v-if="javaneseVirtualInput">{{ javaneseVirtualInput }}</span>
              <span v-else class="text-brand-muted text-xs font-sans italic">Klik tombol huruf atau sandhangan di bawah untuk merangkai aksara Jawa...</span>
            </div>
            <div class="mt-2 flex justify-end">
              <button
                type="button"
                @click="insertFromVirtualKeyboard"
                :disabled="!javaneseVirtualInput.trim()"
                class="px-3.5 py-1.5 rounded-md bg-amber-600 text-white text-xs font-semibold hover:bg-amber-700 disabled:opacity-50 cursor-pointer shadow-xs inline-flex items-center gap-1.5"
              >
                <Plus class="w-3.5 h-3.5" />
                <span>Sisipkan ke Butir Soal</span>
              </button>
            </div>
          </div>

          <!-- Palet Tombol Keyboard Berkelompok -->
          <div class="space-y-3 max-h-[350px] overflow-y-auto pr-1">
            <!-- Aksara Nglegena (20 Dasar) -->
            <div>
              <span class="text-[11px] font-bold uppercase tracking-wider text-brand-muted">Aksara Nglegena (20 Huruf Utama)</span>
              <div class="grid grid-cols-5 sm:grid-cols-10 gap-1.5 mt-1.5">
                <button
                  v-for="item in JAVANESE_PALETTE.nglegena"
                  :key="item.char"
                  type="button"
                  @click="appendToJavaneseVirtual(item.char)"
                  class="p-2 rounded border border-brand-border bg-white hover:bg-amber-50 hover:border-amber-400 text-center transition-colors shadow-2xs cursor-pointer"
                >
                  <span class="block text-base sm:text-lg font-javanese font-bold text-brand-dark">{{ item.char }}</span>
                  <span class="block text-[10px] text-brand-muted font-sans">{{ item.name }}</span>
                </button>
              </div>
            </div>

            <!-- Sandhangan Swara -->
            <div>
              <span class="text-[11px] font-bold uppercase tracking-wider text-brand-muted">Sandhangan Swara (Bunyi Vokal)</span>
              <div class="grid grid-cols-2 sm:grid-cols-5 gap-1.5 mt-1.5">
                <button
                  v-for="item in JAVANESE_PALETTE.sandhanganSwara"
                  :key="item.name"
                  type="button"
                  @click="appendToJavaneseVirtual(item.char)"
                  class="p-2 rounded border border-brand-border bg-white hover:bg-amber-50 hover:border-amber-400 text-center transition-colors shadow-2xs cursor-pointer"
                >
                  <span class="block text-base sm:text-lg font-javanese font-bold text-amber-800">ꦲ{{ item.char }}</span>
                  <span class="block text-[10px] font-semibold text-brand-dark font-sans">{{ item.name }}</span>
                  <span class="block text-[9px] text-brand-muted font-sans">{{ item.desc }}</span>
                </button>
              </div>
            </div>

            <!-- Sandhangan Panyigeg & Wyanjana -->
            <div>
              <span class="text-[11px] font-bold uppercase tracking-wider text-brand-muted">Sandhangan Panyigeg & Sisipan</span>
              <div class="grid grid-cols-2 sm:grid-cols-4 gap-1.5 mt-1.5">
                <button
                  v-for="item in [...JAVANESE_PALETTE.sandhanganPanyigeg, ...JAVANESE_PALETTE.sandhanganWyanjana]"
                  :key="item.name"
                  type="button"
                  @click="appendToJavaneseVirtual(item.char)"
                  class="p-2 rounded border border-brand-border bg-white hover:bg-amber-50 hover:border-amber-400 text-center transition-colors shadow-2xs cursor-pointer"
                >
                  <span class="block text-base sm:text-lg font-javanese font-bold text-amber-800">ꦲ{{ item.char }}</span>
                  <span class="block text-[10px] font-semibold text-brand-dark font-sans">{{ item.name }}</span>
                  <span class="block text-[9px] text-brand-muted font-sans">{{ item.desc }}</span>
                </button>
              </div>
            </div>

            <!-- Pasangan -->
            <div>
              <span class="text-[11px] font-bold uppercase tracking-wider text-brand-muted">Pasangan Aksara (Pangkon + Huruf)</span>
              <div class="grid grid-cols-5 sm:grid-cols-10 gap-1.5 mt-1.5">
                <button
                  v-for="item in JAVANESE_PALETTE.pasangan"
                  :key="item.char"
                  type="button"
                  @click="appendToJavaneseVirtual(item.char)"
                  class="p-2 rounded border border-brand-border bg-white hover:bg-amber-50 hover:border-amber-400 text-center transition-colors shadow-2xs cursor-pointer"
                >
                  <span class="block text-sm sm:text-base font-javanese text-purple-800 font-semibold">{{ item.char }}</span>
                  <span class="block text-[9px] text-brand-muted font-sans truncate">{{ item.name }}</span>
                </button>
              </div>
            </div>

            <!-- Angka Jawa & Tanda Baca -->
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
              <div>
                <span class="text-[11px] font-bold uppercase tracking-wider text-brand-muted">Angka Jawa (0-9)</span>
                <div class="grid grid-cols-5 gap-1.5 mt-1.5">
                  <button
                    v-for="item in JAVANESE_PALETTE.angka"
                    :key="item.char"
                    type="button"
                    @click="appendToJavaneseVirtual(item.char)"
                    class="p-1.5 rounded border border-brand-border bg-white hover:bg-amber-50 hover:border-amber-400 text-center transition-colors shadow-2xs cursor-pointer"
                  >
                    <span class="block text-base font-javanese font-bold text-brand-dark">{{ item.char }}</span>
                    <span class="block text-[10px] text-brand-muted font-sans">{{ item.name }}</span>
                  </button>
                </div>
              </div>
              <div>
                <span class="text-[11px] font-bold uppercase tracking-wider text-brand-muted">Tanda Baca (Pada)</span>
                <div class="grid grid-cols-2 gap-1.5 mt-1.5">
                  <button
                    v-for="item in JAVANESE_PALETTE.tandaBaca"
                    :key="item.name"
                    type="button"
                    @click="appendToJavaneseVirtual(item.char)"
                    class="p-1.5 rounded border border-brand-border bg-white hover:bg-amber-50 hover:border-amber-400 text-center transition-colors shadow-2xs cursor-pointer"
                  >
                    <span class="block text-base font-javanese font-bold text-brand-dark">{{ item.char }}</span>
                    <span class="block text-[10px] font-semibold text-brand-dark font-sans">{{ item.name }}</span>
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- TAB 2: Konverter Cepat (Latin -> Jawa) -->
        <div v-else-if="javaneseActiveTab === 'transliteration'" class="space-y-4">
          <div class="space-y-1">
            <label class="block text-xs font-semibold text-brand-dark">Ketik Teks Huruf Latin:</label>
            <input
              type="text"
              v-model="latinInputForJavanese"
              placeholder="Contoh: sugeng rawuh, tut wuri handayani, tuku buku, mangan sega..."
              class="w-full px-3 py-2 rounded-md border border-brand-border bg-white text-xs sm:text-sm focus:outline-none focus:ring-1 focus:ring-amber-500"
            />
            <p class="text-[11px] text-brand-muted">
              Tips: Gunakan e biasa untuk e pepet (sega) dan é untuk e taling (sate, témpe).
            </p>
          </div>

          <div class="p-3.5 bg-amber-50/50 rounded-lg border border-amber-200 space-y-2">
            <span class="text-xs font-semibold text-amber-900">Hasil Konversi Aksara Jawa Otomatis:</span>
            <div class="min-h-[60px] p-3 bg-white rounded border border-amber-300 text-xl font-javanese text-brand-dark flex items-center overflow-x-auto">
              <span v-if="transliteratedJavanese">{{ transliteratedJavanese }}</span>
              <span v-else class="text-brand-muted text-xs font-sans italic">Hasil konversi aksara Jawa akan langsung muncul di sini...</span>
            </div>
            <div class="flex justify-end pt-1">
              <button
                type="button"
                @click="insertFromTransliteration"
                :disabled="!transliteratedJavanese.trim()"
                class="px-4 py-1.5 rounded-md bg-amber-600 text-white text-xs font-semibold hover:bg-amber-700 disabled:opacity-50 cursor-pointer shadow-xs inline-flex items-center gap-1.5"
              >
                <Plus class="w-3.5 h-3.5" />
                <span>Sisipkan ke Butir Soal</span>
              </button>
            </div>
          </div>
        </div>

        <!-- TAB 3: Kumpulan Frasa & Tembung Siap Pakai -->
        <div v-else-if="javaneseActiveTab === 'presets'" class="space-y-3">
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-3 max-h-[360px] overflow-y-auto pr-1">
            <div
              v-for="item in JAVANESE_PRESETS"
              :key="item.label"
              class="p-3.5 rounded-lg border border-brand-border bg-white hover:border-amber-500/60 transition-colors flex flex-col justify-between gap-2.5 shadow-xs"
            >
              <div class="flex items-start justify-between gap-2.5">
                <div>
                  <h5 class="font-bold text-xs text-brand-dark">{{ item.label }}</h5>
                  <p class="text-[11px] text-brand-muted">{{ item.tip }}</p>
                </div>
                <button
                  type="button"
                  @click="insertJavaneseText(item.text); showJavaneseHelperModal = false"
                  class="px-2.5 py-1 rounded-md bg-amber-600 text-white text-[11px] font-semibold hover:bg-amber-700 transition-colors cursor-pointer shrink-0 inline-flex items-center gap-1 shadow-xs"
                >
                  <Plus class="w-3 h-3" />
                  <span>Sisipkan</span>
                </button>
              </div>
              <div class="p-2.5 bg-amber-50/40 rounded border border-amber-200/80 flex items-center min-h-[44px]">
                <span class="font-javanese text-lg text-amber-950 font-normal">
                  {{ item.text }}
                </span>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Footer Modal -->
      <template #footer>
        <div class="flex items-center justify-between w-full">
          <p class="text-xs text-brand-muted">
            Teks Aksara Jawa akan otomatis diformat dengan font <strong>Noto Sans Javanese</strong> dan spasi proporsional pada pratinjau dan lembar ujian.
          </p>
          <button
            type="button"
            @click="showJavaneseHelperModal = false"
            class="px-4 py-1.5 rounded-md bg-amber-600 text-white text-xs font-semibold hover:bg-amber-700 transition-colors cursor-pointer"
          >
            Tutup
          </button>
        </div>
      </template>
    </BaseModal>

  </component>
</template>

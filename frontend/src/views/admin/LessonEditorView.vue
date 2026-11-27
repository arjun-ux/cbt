<script setup>
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AdminLayout from '@/layouts/AdminLayout.vue'
import TeacherLayout from '@/layouts/TeacherLayout.vue'
import { coursesApi } from '@/api/courses'
import { uploadApi } from '@/api/upload'
import { useAuthStore } from '@/stores/auth'
import { useToastStore } from '@/stores/toast'
import BaseModal from '@/components/common/BaseModal.vue'
import {
  ArrowLeft,
  Save,
  FileText,
  Video,
  FileCode,
  Link as LinkIcon,
  CheckCircle2,
  AlertCircle,
  Eye,
  Edit3,
  Layers,
  BookOpen,
  Info,
  Calculator,
  HelpCircle,
  X,
  Plus,
  Image as ImageIcon,
  UploadCloud,
  Globe,
  Trash2,
  Loader2,
  Languages
} from 'lucide-vue-next'
import { renderCourseContent, renderLatexOnly, MATH_CATEGORIES, ARABIC_PRESETS } from '@/utils/mathRenderer'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const toastStore = useToastStore()

const isTeacherPortal = computed(() => {
  return route.path.startsWith('/teacher') || (authStore.isTeacher && !authStore.isSuperAdmin)
})

const activeLayout = computed(() => {
  return isTeacherPortal.value ? TeacherLayout : AdminLayout
})

const courseId = route.params.id
const lessonId = route.params.lessonId || null
const isEditMode = computed(() => !!lessonId)

const courseDetailPath = computed(() => {
  return isTeacherPortal.value ? `/teacher/courses/${courseId}` : `/admin/courses/${courseId}`
})

// State Form Materi
const isLoading = ref(false)
const isSaving = ref(false)
const savingStepText = ref('')
const courseDetail = ref(null)
const activeTab = ref('write') // 'write' | 'preview'
const showMathHelperModal = ref(false)
const showArabicHelperModal = ref(false)

// State Modal Sisipkan Gambar & Staging Memori Klien
const showImageModal = ref(false)
const imageModalTab = ref('upload') // 'upload' | 'url'
const selectedFile = ref(null)
const filePreviewUrl = ref('')
const fileInputRef = ref(null)
const imageCaption = ref('')
const webImageUrl = ref('')
const textareaRef = ref(null)
const isDraggingOver = ref(false)

// Map penampung berkas biner gambar yang belum dikirim ke server: Map<blobUrl, File>
const stagedImages = new Map()

onBeforeUnmount(() => {
  for (const [blobUrl] of stagedImages.entries()) {
    URL.revokeObjectURL(blobUrl)
  }
  stagedImages.clear()
})

const form = ref({
  section_id: route.query.section_id || '',
  title: '',
  type: 'text', // 'text' | 'video' | 'document' | 'embed'
  content: '',
  video_url: '',
  document_url: '',
  order_index: 1,
  is_mandatory: true
})

// Pratinjau Konten dengan Render KaTeX Matematika & Fisika serta Tipografi Arab Otomatis
const renderedContent = computed(() => {
  return renderCourseContent(form.value.content || '')
})

// Helper Sisipkan Teks di Posisi Kursor Textarea
const insertAtCursor = (textToInsert) => {
  const el = textareaRef.value
  if (!el) {
    form.value.content = (form.value.content || '') + textToInsert
    return
  }
  const start = el.selectionStart ?? (form.value.content || '').length
  const end = el.selectionEnd ?? (form.value.content || '').length
  const currentContent = form.value.content || ''
  form.value.content = currentContent.slice(0, start) + textToInsert + currentContent.slice(end)

  setTimeout(() => {
    el.focus()
    const newPos = start + textToInsert.length
    el.setSelectionRange(newPos, newPos)
  }, 50)
}

// Sisipkan template rumus LaTeX ke dalam teks materi pada posisi kursor
const insertMathFormula = (item) => {
  const snippet = item.isBlock ? `\n\n$$${item.latex}$$\n\n` : ` $${item.latex}$ `
  insertAtCursor(snippet)
  toastStore.success('Rumus Disisipkan', `Rumus "${item.label}" berhasil dimasukkan ke teks materi.`)
}

// Sisipkan template lafadz/frasa Arab ke dalam teks materi pada posisi kursor
const insertArabicPhrase = (item) => {
  const snippet = ` ${item.text} `
  insertAtCursor(snippet)
  toastStore.success('Aksara Arab Disisipkan', `Lafadz "${item.label}" berhasil disisipkan ke materi.`)
}

// Buka Modal Sisipkan Gambar
const openImageModal = () => {
  imageModalTab.value = 'upload'
  selectedFile.value = null
  if (filePreviewUrl.value) {
    URL.revokeObjectURL(filePreviewUrl.value)
    filePreviewUrl.value = ''
  }
  imageCaption.value = ''
  webImageUrl.value = ''
  showImageModal.value = true
}

// Tutup Modal Sisipkan Gambar
const closeImageModal = () => {
  if (filePreviewUrl.value) {
    URL.revokeObjectURL(filePreviewUrl.value)
    filePreviewUrl.value = ''
  }
  showImageModal.value = false
}

// Handler Pemilihan Berkas dari Komputer
const onFileSelected = (event) => {
  const files = event.target.files || event.dataTransfer?.files
  if (!files || files.length === 0) return

  const file = files[0]
  if (!file.type.startsWith('image/')) {
    toastStore.error('Berkas Tidak Valid', 'Silakan pilih berkas gambar (JPG, PNG, WEBP, GIF, SVG).')
    return
  }

  if (file.size > 5 * 1024 * 1024) {
    toastStore.error('Ukuran Terlalu Besar', 'Batas maksimal ukuran berkas gambar adalah 5 MB.')
    return
  }

  selectedFile.value = file
  if (filePreviewUrl.value) {
    URL.revokeObjectURL(filePreviewUrl.value)
  }
  filePreviewUrl.value = URL.createObjectURL(file)

  // Otomatis sarankan judul keterangan jika masih kosong
  if (!imageCaption.value) {
    const rawName = file.name.replace(/\.[^/.]+$/, '').replace(/[-_]/g, ' ')
    imageCaption.value = rawName.charAt(0).toUpperCase() + rawName.slice(1)
  }
}

// Batalkan berkas yang dipilih di modal
const removeSelectedFile = () => {
  selectedFile.value = null
  if (filePreviewUrl.value) {
    URL.revokeObjectURL(filePreviewUrl.value)
    filePreviewUrl.value = ''
  }
  if (fileInputRef.value) {
    fileInputRef.value.value = ''
  }
}

// Sisipkan Berkas Gambar ke Draf Materi (Disimpan sementara di memori browser kustomer)
const handleInsertStagedFile = () => {
  if (!selectedFile.value) {
    toastStore.error('Pilih Berkas', 'Silakan pilih berkas gambar terlebih dahulu.')
    return
  }

  const file = selectedFile.value
  const blobUrl = URL.createObjectURL(file)
  stagedImages.set(blobUrl, file)

  const caption = imageCaption.value.trim() || file.name.replace(/\.[^/.]+$/, '')
  const markdownImage = `\n\n![${caption}](${blobUrl})\n\n`
  insertAtCursor(markdownImage)

  toastStore.success('Gambar Disisipkan', `Gambar "${caption}" disisipkan ke draf materi (akan diunggah saat simpan).`)
  closeImageModal()
}

// Sisipkan Gambar dari Tautan Web URL
const handleInsertWebUrl = () => {
  const url = webImageUrl.value.trim()
  if (!url) {
    toastStore.error('URL Kosong', 'Silakan masukkan tautan URL gambar.')
    return
  }

  if (!/^https?:\/\//i.test(url) && !url.startsWith('/uploads/')) {
    toastStore.error('URL Tidak Valid', 'Alamat URL gambar harus diawali dengan http:// atau https://')
    return
  }

  const caption = imageCaption.value.trim() || 'Gambar Materi'
  const markdownImage = `\n\n![${caption}](${url})\n\n`
  insertAtCursor(markdownImage)

  toastStore.success('Gambar Disisipkan', 'Tautan gambar berhasil disematkan ke teks materi.')
  closeImageModal()
}

// Penanganan Paste Langsung dari Clipboard (Ctrl + V pada Textarea) - Disimpan di memori browser
const handlePaste = (event) => {
  const items = event.clipboardData?.items
  if (!items) return

  for (let i = 0; i < items.length; i++) {
    const item = items[i]
    if (item.type.indexOf('image') !== -1) {
      event.preventDefault()
      const blob = item.getAsFile()
      if (!blob) continue

      if (blob.size > 5 * 1024 * 1024) {
        toastStore.error('Ukuran Terlalu Besar', 'Gambar clipboard melebihi batas 5 MB.')
        return
      }

      const blobUrl = URL.createObjectURL(blob)
      stagedImages.set(blobUrl, blob)

      const defaultCaption = `Gambar Tangkapan Layar ${new Date().toLocaleTimeString('id-ID')}`
      const markdownImage = `\n\n![${defaultCaption}](${blobUrl})\n\n`
      insertAtCursor(markdownImage)
      toastStore.success('Gambar Ditempel', 'Tangkapan layar disisipkan ke draf (akan diunggah saat simpan).')
      return
    }
  }
}

// Penanganan Drag & Drop Gambar Langsung ke Textarea - Disimpan di memori browser
const handleDrop = (event) => {
  isDraggingOver.value = false
  const files = event.dataTransfer?.files
  if (!files || files.length === 0) return

  const file = files[0]
  if (file.type.startsWith('image/')) {
    event.preventDefault()
    if (file.size > 5 * 1024 * 1024) {
      toastStore.error('Ukuran Terlalu Besar', 'Batas maksimal ukuran berkas gambar adalah 5 MB.')
      return
    }

    const blobUrl = URL.createObjectURL(file)
    stagedImages.set(blobUrl, file)

    const caption = file.name.replace(/\.[^/.]+$/, '').replace(/[-_]/g, ' ')
    const markdownImage = `\n\n![${caption}](${blobUrl})\n\n`
    insertAtCursor(markdownImage)
    toastStore.success('Gambar Disisipkan', `Berkas "${file.name}" disisipkan ke draf materi.`)
  }
}

// Fetch Course Data & Lesson Data (if edit)
const fetchData = async () => {
  isLoading.value = true
  try {
    const cRes = await coursesApi.getCourse(courseId)
    courseDetail.value = cRes.data?.data || null

    // Jika section_id belum dipilih dan kursus punya sections, pilih section pertama
    if (!form.value.section_id && courseDetail.value?.sections?.length > 0) {
      form.value.section_id = courseDetail.value.sections[0].id
    }

    if (isEditMode.value) {
      const lRes = await coursesApi.getLesson(lessonId)
      const lData = lRes.data?.data
      if (lData) {
        form.value.section_id = lData.section_id
        form.value.title = lData.title
        form.value.type = lData.type || 'text'
        form.value.content = lData.content || ''
        form.value.order_index = lData.order_index || 1
        form.value.is_mandatory = lData.is_mandatory ?? true

        // Ekstraksi video URL atau document URL jika tipe video/doc
        if (lData.type === 'video' && lData.content) {
          form.value.video_url = lData.content
        } else if (lData.type === 'document' && lData.content) {
          form.value.document_url = lData.content
        }
      }
    } else {
      // Hitung saran order_index berdasarkan jumlah materi di section terpilih
      updateSuggestedOrder()
    }
  } catch (err) {
    console.error('Gagal memuat data editor materi:', err)
    toastStore.error('Gagal Memuat', 'Data kursus atau materi tidak dapat dimuat.')
    router.push(courseDetailPath.value)
  } finally {
    isLoading.value = false
  }
}

const updateSuggestedOrder = () => {
  if (!courseDetail.value?.sections) return
  const currentSection = courseDetail.value.sections.find(s => s.id === form.value.section_id)
  if (currentSection && currentSection.lessons) {
    form.value.order_index = currentSection.lessons.length + 1
  }
}

onMounted(() => {
  fetchData()
})

// Embed URL Video Helper (YouTube / Vimeo / Direct)
const embedVideoUrl = computed(() => {
  const url = form.value.video_url?.trim()
  if (!url) return ''

  // YouTube match: v=ID or youtu.be/ID
  const ytMatch = url.match(/(?:youtu\.be\/|youtube\.com\/(?:embed\/|v\/|watch\?v=|watch\?.+&v=))([\w-]{11})/)
  if (ytMatch && ytMatch[1]) {
    return `https://www.youtube.com/embed/${ytMatch[1]}`
  }

  // Vimeo match
  const vimeoMatch = url.match(/vimeo\.com\/(\d+)/)
  if (vimeoMatch && vimeoMatch[1]) {
    return `https://player.vimeo.com/video/${vimeoMatch[1]}`
  }

  return url
})

// Simpan Materi Pembelajaran
const handleSave = async () => {
  if (!form.value.title.trim()) {
    toastStore.error('Validasi Gagal', 'Judul materi pembelajaran wajib diisi.')
    return
  }

  if (!form.value.section_id) {
    toastStore.error('Validasi Gagal', 'Silakan pilih bab atau modul sasaran.')
    return
  }

  isSaving.value = true
  savingStepText.value = 'Menyiapkan materi...'
  try {
    let finalContent = form.value.content || ''

    // 1. Deteksi seluruh URL blob:... yang benar-benar masih ada di dalam teks materi
    const blobRegex = /(blob:https?:\/\/[^\s\)\"\']+)/g
    const matches = [...finalContent.matchAll(blobRegex)]
    const blobUrlsInText = [...new Set(matches.map(m => m[1]))]

    if (blobUrlsInText.length > 0) {
      let uploadedCount = 0
      for (const blobUrl of blobUrlsInText) {
        const file = stagedImages.get(blobUrl)
        if (file) {
          uploadedCount++
          savingStepText.value = `Mengunggah media (${uploadedCount}/${blobUrlsInText.length})...`
          const res = await uploadApi.uploadImage(file)
          const serverUrl = res.data?.data?.url
          if (serverUrl) {
            // Gantikan seluruh kemunculan blobUrl ini di teks dengan URL server permanen
            finalContent = finalContent.replaceAll(blobUrl, serverUrl)
          }
        }
        // Bersihkan blob URL dari memori peramban
        URL.revokeObjectURL(blobUrl)
        stagedImages.delete(blobUrl)
      }
    }

    // 2. Bersihkan sisa stagedImages yang tidak terpakai di teks (draf yang dihapus guru sebelum simpan)
    for (const [unusedBlobUrl] of stagedImages.entries()) {
      URL.revokeObjectURL(unusedBlobUrl)
    }
    stagedImages.clear()

    savingStepText.value = 'Menyimpan ke basis data...'

    if (form.value.type === 'video' && form.value.video_url.trim()) {
      finalContent = form.value.video_url.trim()
    } else if (form.value.type === 'document' && form.value.document_url.trim()) {
      finalContent = form.value.document_url.trim()
    }

    // Sinkronkan form.value.content dengan URL server permanen
    form.value.content = finalContent

    const payload = {
      title: form.value.title.trim(),
      type: form.value.type,
      content: finalContent.trim() || null,
      order_index: Number(form.value.order_index) || 1,
      is_mandatory: form.value.is_mandatory
    }

    if (isEditMode.value) {
      await coursesApi.updateLesson(lessonId, payload)
      toastStore.success('Materi Diperbarui', `Materi "${form.value.title}" berhasil diperbarui.`)
    } else {
      await coursesApi.createLesson(form.value.section_id, payload)
      toastStore.success('Materi Dibuat', `Materi "${form.value.title}" berhasil ditambahkan ke silabus.`)
    }

    router.push(courseDetailPath.value)
  } catch (err) {
    const msg = err.response?.data?.message || err.message || 'Gagal menyimpan materi pembelajaran.'
    toastStore.error('Gagal Menyimpan', msg)
  } finally {
    isSaving.value = false
    savingStepText.value = ''
  }
}
</script>

<template>
  <component :is="activeLayout">
    <div class="space-y-5">

      <!-- Bar Navigasi Atas & Tombol Kembali -->
      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pb-3 border-b border-brand-border">
        <div class="flex items-center gap-3">
          <div>
            <div class="flex items-center gap-2 text-[11px] text-brand-muted">
              <span>Kursus: {{ courseDetail?.title || 'Memuat...' }}</span>
              <span>/</span>
              <span class="font-semibold text-brand-dark">
                {{ isEditMode ? 'Ubah Materi' : 'Buat Materi Baru' }}
              </span>
            </div>
            <h3 class="text-md font-bold text-brand-dark mt-0.5">
              {{ isEditMode ? 'Studio Pengeditan Materi' : 'Studio Pembuatan Materi Baru' }}
            </h3>
          </div>
        </div>

        <div class="flex items-center gap-2">
          <router-link
            :to="courseDetailPath"
            class="px-3.5 py-2 rounded-md border border-brand-border bg-white text-xs font-semibold text-brand-dark hover:bg-brand-cream transition-colors"
          >
            Batal
          </router-link>
          <button
            @click="handleSave"
            :disabled="isSaving || isLoading"
            class="inline-flex items-center gap-1.5 px-4 py-2 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark transition-colors shadow-xs cursor-pointer disabled:opacity-50"
          >
            <Loader2 v-if="isSaving" class="w-4 h-4 animate-spin" />
            <Save v-else class="w-4 h-4" />
            <span v-if="isSaving">{{ savingStepText || 'Menyimpan...' }}</span>
            <span v-else>{{ isEditMode ? 'Simpan Perubahan' : 'Publikasikan Materi' }}</span>
          </button>
        </div>
      </div>

      <!-- Loading State -->
      <div v-if="isLoading" class="p-12 text-center text-xs text-brand-muted bg-brand-surface rounded-lg border border-brand-border">
        Memuat data editor...
      </div>

      <!-- Layout Studio Editor 2 Kolom Luas -->
      <div v-else class="grid grid-cols-1 lg:grid-cols-3 gap-5">

        <!-- Kolom Kiri: Area Penulisan & Editor Konten Utama (2/3 Luas) -->
        <div class="lg:col-span-2 space-y-5">

          <!-- Card Judul & Tipe Konten -->
          <div class="bg-brand-surface p-5 rounded-lg border border-brand-border shadow-xs space-y-4">
            <div>
              <div class="flex items-center justify-between mb-1.5">
                <label class="block text-xs font-bold uppercase tracking-wider text-brand-dark">
                  Judul Materi Pembelajaran
                </label>
                <button
                  type="button"
                  @click="showArabicHelperModal = true"
                  class="text-[11px] font-semibold text-emerald-700 hover:text-emerald-800 inline-flex items-center gap-1 hover:underline cursor-pointer"
                  title="Buka panduan aksara Arab dan lafadz siap pakai"
                >
                  <Languages class="w-3.5 h-3.5 text-emerald-600" />
                  <span>Bantuan Aksara Arab</span>
                </button>
              </div>
              <input
                type="text"
                v-model="form.title"
                required
                dir="auto"
                placeholder="Contoh: Operasi Penjumlahan dan Pengurangan atau الدَّرْسُ الأَوَّلُ"
                class="w-full px-3.5 py-2.5 rounded-md border border-brand-border bg-white text-brand-dark font-medium text-sm focus:outline-none focus:ring-1 focus:ring-brand-primary placeholder:text-brand-muted/60"
                style="font-family: 'Lexend', 'Plus Jakarta Sans', 'Amiri', 'Traditional Arabic', sans-serif;"
              />
              <!-- Mini Pratinjau Tipografi Judul Materi jika diisi -->
              <div v-if="form.title" class="mt-2 p-2 px-3 bg-brand-cream/40 rounded border border-brand-border/60 flex items-center justify-between gap-2">
                <span class="text-[10px] font-bold uppercase tracking-wider text-brand-muted shrink-0">Pratinjau Judul:</span>
                <div
                  class="text-xs sm:text-sm font-bold text-brand-dark text-right truncate"
                  dir="auto"
                  v-html="renderCourseContent(form.title)"
                ></div>
              </div>
            </div>

            <!-- Selektor Tipe Konten Berbasis Kartu Visual -->
            <div>
              <label class="block text-xs font-bold uppercase tracking-wider text-brand-dark mb-2">
                Pilih Tipe Konten Materi
              </label>
              <div class="grid grid-cols-2 sm:grid-cols-4 gap-2.5">
                <!-- Teks & Artikel -->
                <button
                  type="button"
                  @click="form.type = 'text'"
                  :class="form.type === 'text' ? 'border-brand-primary bg-brand-cream/80 text-brand-dark font-bold ring-1 ring-brand-primary' : 'border-brand-border bg-white text-brand-muted hover:border-brand-primary/50'"
                  class="p-3 rounded-lg border text-left flex flex-col justify-between transition-all cursor-pointer"
                >
                  <FileText class="w-5 h-5 text-brand-primary mb-2" />
                  <div>
                    <p class="text-xs font-semibold leading-tight">Teks / Artikel</p>
                    <p class="text-[10px] text-brand-muted mt-0.5">Bacaan & instruksi</p>
                  </div>
                </button>

                <!-- Video Pembelajaran -->
                <button
                  type="button"
                  @click="form.type = 'video'"
                  :class="form.type === 'video' ? 'border-brand-primary bg-brand-cream/80 text-brand-dark font-bold ring-1 ring-brand-primary' : 'border-brand-border bg-white text-brand-muted hover:border-brand-primary/50'"
                  class="p-3 rounded-lg border text-left flex flex-col justify-between transition-all cursor-pointer"
                >
                  <Video class="w-5 h-5 text-blue-600 mb-2" />
                  <div>
                    <p class="text-xs font-semibold leading-tight">Video Belajar</p>
                    <p class="text-[10px] text-brand-muted mt-0.5">YouTube atau link MP4</p>
                  </div>
                </button>

                <!-- Dokumen PDF -->
                <button
                  type="button"
                  @click="form.type = 'document'"
                  :class="form.type === 'document' ? 'border-brand-primary bg-brand-cream/80 text-brand-dark font-bold ring-1 ring-brand-primary' : 'border-brand-border bg-white text-brand-muted hover:border-brand-primary/50'"
                  class="p-3 rounded-lg border text-left flex flex-col justify-between transition-all cursor-pointer"
                >
                  <FileCode class="w-5 h-5 text-amber-600 mb-2" />
                  <div>
                    <p class="text-xs font-semibold leading-tight">Dokumen / PDF</p>
                    <p class="text-[10px] text-brand-muted mt-0.5">Berkas modul & hand-out</p>
                  </div>
                </button>

                <!-- Embed Interaktif -->
                <button
                  type="button"
                  @click="form.type = 'embed'"
                  :class="form.type === 'embed' ? 'border-brand-primary bg-brand-cream/80 text-brand-dark font-bold ring-1 ring-brand-primary' : 'border-brand-border bg-white text-brand-muted hover:border-brand-primary/50'"
                  class="p-3 rounded-lg border text-left flex flex-col justify-between transition-all cursor-pointer"
                >
                  <LinkIcon class="w-5 h-5 text-emerald-600 mb-2" />
                  <div>
                    <p class="text-xs font-semibold leading-tight">Embed / Interaktif</p>
                    <p class="text-[10px] text-brand-muted mt-0.5">Lab online & simulasi</p>
                  </div>
                </button>
              </div>
            </div>

            <!-- Input Khusus Video URL jika tipe Video -->
            <div v-if="form.type === 'video'" class="p-3.5 bg-blue-50/50 rounded-lg border border-blue-200/80 space-y-2">
              <label class="block text-xs font-semibold text-blue-900">
                Tautan Video Pembelajaran (YouTube / Video URL)
              </label>
              <input
                type="url"
                v-model="form.video_url"
                placeholder="Contoh: https://www.youtube.com/watch?v=dQw4w9WgXcQ"
                class="w-full px-3 py-1.5 rounded-md border border-blue-200 bg-white text-xs text-brand-dark focus:outline-none focus:ring-1 focus:ring-blue-500"
              />
              <div v-if="embedVideoUrl" class="mt-3 aspect-video rounded overflow-hidden border border-blue-200 bg-black">
                <iframe
                  :src="embedVideoUrl"
                  class="w-full h-full"
                  frameborder="0"
                  allowfullscreen
                ></iframe>
              </div>
            </div>

            <!-- Input Khusus Dokumen jika tipe Document -->
            <div v-if="form.type === 'document'" class="p-3.5 bg-amber-50/50 rounded-lg border border-amber-200/80 space-y-2">
              <label class="block text-xs font-semibold text-amber-900">
                Tautan Dokumen / Modul PDF
              </label>
              <input
                type="text"
                v-model="form.document_url"
                placeholder="Contoh: https://storage.school.sch.id/modul-matematika-bab1.pdf"
                class="w-full px-3 py-1.5 rounded-md border border-amber-200 bg-white text-xs text-brand-dark focus:outline-none focus:ring-1 focus:ring-amber-500"
              />
              <p class="text-[11px] text-amber-800">
                Siswa dapat langsung mengunduh atau membaca pratinjau dokumen melalui tautan ini.
              </p>
            </div>
          </div>

          <!-- Card Area Editor Teks Luas & Live Preview -->
          <div class="bg-brand-surface rounded-lg border border-brand-border shadow-xs overflow-hidden">
            <!-- Header Tab Editor & Preview -->
            <div class="px-5 py-3 border-b border-brand-border flex flex-col sm:flex-row sm:items-center justify-between gap-2 bg-brand-cream/30">
              <div class="flex items-center gap-2">
                <button
                  type="button"
                  @click="activeTab = 'write'"
                  :class="activeTab === 'write' ? 'bg-brand-primary text-white font-bold shadow-xs' : 'text-brand-muted hover:text-brand-dark font-medium'"
                  class="px-3 py-1 rounded text-xs transition-colors cursor-pointer inline-flex items-center gap-1.5"
                >
                  <Edit3 class="w-3.5 h-3.5" />
                  <span>Editor</span>
                </button>
                <button
                  type="button"
                  @click="activeTab = 'preview'"
                  :class="activeTab === 'preview' ? 'bg-brand-primary text-white font-bold shadow-xs' : 'text-brand-muted hover:text-brand-dark font-medium'"
                  class="px-3 py-1 rounded text-xs transition-colors cursor-pointer inline-flex items-center gap-1.5"
                >
                  <Eye class="w-3.5 h-3.5" />
                  <span>Pratinjau</span>
                </button>
              </div>

              <!-- Tombol Bantuan & Kumpulan Rumus LaTeX, Aksara Arab & Gambar -->
              <div class="flex items-center gap-2">
                <button
                  type="button"
                  @click="openImageModal"
                  class="px-2.5 py-1 rounded text-xs font-semibold bg-white border border-brand-border text-brand-dark hover:bg-brand-cream inline-flex items-center gap-1.5 transition-colors cursor-pointer shadow-xs"
                  title="Sisipkan gambar dari komputer atau tautan web"
                >
                  <ImageIcon class="w-3.5 h-3.5 text-brand-primary" />
                  <span>Sisipkan Gambar</span>
                </button>
                <button
                  type="button"
                  @click="showMathHelperModal = true"
                  class="px-2.5 py-1 rounded text-xs font-semibold bg-white border border-brand-border text-brand-dark hover:bg-brand-cream inline-flex items-center gap-1.5 transition-colors cursor-pointer shadow-xs"
                  title="Buka panduan penulisan dan kumpulan rumus matematika & fisika"
                >
                  <Calculator class="w-3.5 h-3.5 text-brand-primary" />
                  <span>Rumus LaTeX</span>
                </button>
                <button
                  type="button"
                  @click="showArabicHelperModal = true"
                  class="px-2.5 py-1 rounded text-xs font-semibold bg-white border border-brand-border text-brand-dark hover:bg-brand-cream inline-flex items-center gap-1.5 transition-colors cursor-pointer shadow-xs"
                  title="Buka panduan aksara Arab dan kumpulan lafadz siap pakai"
                >
                  <Languages class="w-3.5 h-3.5 text-emerald-600" />
                  <span>Aksara Arab</span>
                </button>
                <span class="text-[11px] text-brand-muted hidden sm:inline ml-1">
                  {{ form.content ? form.content.length : 0 }} Karakter
                </span>
              </div>
            </div>

            <!-- Tab 1: Area Textarea Editor Luas (Bersih, Fokus & Leluasa) -->
            <div
              v-show="activeTab === 'write'"
              class="p-5 relative"
              :class="{ 'ring-2 ring-brand-primary ring-inset bg-brand-cream/30': isDraggingOver }"
              @dragover.prevent="isDraggingOver = true"
              @dragleave.prevent="isDraggingOver = false"
              @drop="handleDrop"
            >
              <textarea
                ref="textareaRef"
                v-model="form.content"
                dir="auto"
                rows="19"
                @paste="handlePaste"
                placeholder="Tulis uraian lengkap materi pembelajaran di sini...
Untuk menyisipkan gambar, klik tombol 'Sisipkan Gambar' di atas, seret & lepas berkas ke sini, atau tekan Ctrl + V untuk menempelkan gambar tangkapan layar.
Untuk menyisipkan rumus matematika/fisika, klik tombol 'Panduan & Rumus LaTeX'.
Untuk menulis aksara Arab, Anda dapat langsung mengetik atau menempelkan (Ctrl + V) tulisan Arab. Sistem otomatis mendeteksi font Amiri dan ukuran proporsional."
                class="w-full p-4 rounded-md border border-brand-border bg-white text-brand-dark text-xs sm:text-sm leading-relaxed focus:outline-none focus:ring-1 focus:ring-brand-primary placeholder:text-brand-muted/60 resize-y min-h-[420px]"
                style="font-family: 'Lexend', 'Plus Jakarta Sans', 'Amiri', 'Traditional Arabic', sans-serif; line-height: 1.85;"
              ></textarea>

              <div
                v-if="isDraggingOver"
                class="absolute inset-5 bg-brand-primary/10 border-2 border-dashed border-brand-primary rounded-md flex items-center justify-center pointer-events-none z-10"
              >
                <div class="text-center p-4 bg-white/95 rounded-lg shadow-md border border-brand-primary">
                  <UploadCloud class="w-8 h-8 text-brand-primary mx-auto mb-1 animate-bounce" />
                  <p class="text-xs font-bold text-brand-dark">Lepaskan berkas gambar di sini untuk mengunggah</p>
                </div>
              </div>
            </div>

            <!-- Tab 2: Pratinjau Tampilan Siswa -->
            <div v-show="activeTab === 'preview'" class="p-6 min-h-[380px] bg-brand-cream/20">
              <div class="max-w-2xl mx-auto space-y-4">
                <h3
                  class="text-lg font-bold text-brand-dark border-b border-brand-border pb-2"
                  dir="auto"
                  v-html="renderCourseContent(form.title || 'Judul Materi Pembelajaran')"
                ></h3>
                <div
                  v-if="form.content"
                  v-html="renderedContent"
                  dir="auto"
                  class="text-xs sm:text-sm text-brand-dark leading-relaxed font-sans"
                ></div>
                <div v-else class="text-xs text-brand-muted italic text-center py-12">
                  Belum ada konten materi yang ditulis. Beralih ke tab Editor Materi untuk mengisi.
                </div>
              </div>
            </div>
          </div>

        </div>

        <!-- Kolom Kanan: Pengaturan Bab, Urutan & Info Kursus (1/3 Luas) -->
        <div class="space-y-5">

          <!-- Card Penempatan Silabus -->
          <div class="bg-brand-surface p-5 rounded-lg border border-brand-border shadow-xs space-y-4">
            <h4 class="text-xs font-bold uppercase tracking-wider text-brand-dark flex items-center gap-1.5">
              <Layers class="w-4 h-4 text-brand-primary" />
              <span>Penempatan Silabus</span>
            </h4>

            <!-- Pilihan Bab / Modul -->
            <div>
              <label class="block text-xs font-semibold text-brand-dark mb-1">Bab / Modul Sasaran</label>
              <select
                v-model="form.section_id"
                @change="updateSuggestedOrder"
                required
                class="w-full px-3 py-2 rounded-md border border-brand-border bg-white text-brand-dark text-xs focus:outline-none focus:ring-1 focus:ring-brand-primary"
              >
                <option value="" disabled>Pilih Bab Silabus...</option>
                <option
                  v-for="(sec, idx) in courseDetail?.sections"
                  :key="sec.id"
                  :value="sec.id"
                >
                  Bab {{ idx + 1 }}: {{ sec.title }}
                </option>
              </select>
            </div>

            <!-- Nomor Urutan -->
            <div>
              <label class="block text-xs font-semibold text-brand-dark mb-1">Urutan Tampil Materi</label>
              <input
                type="number"
                v-model.number="form.order_index"
                min="1"
                class="w-full px-3 py-2 rounded-md border border-brand-border bg-white text-brand-dark text-xs focus:outline-none focus:ring-1 focus:ring-brand-primary"
              />
              <p class="text-[10px] text-brand-muted mt-1">
                Menentukan letak urutan materi di dalam modul pembelajaran siswa.
              </p>
            </div>

            <!-- Wajib Selesai Toggle -->
            <div class="pt-2 border-t border-brand-border">
              <label class="flex items-start gap-2.5 cursor-pointer text-xs">
                <input
                  type="checkbox"
                  v-model="form.is_mandatory"
                  class="mt-0.5 rounded text-brand-primary focus:ring-brand-primary"
                />
                <div>
                  <span class="font-semibold text-brand-dark block">Materi Wajib Diselesaikan</span>
                  <span class="text-[11px] text-brand-muted leading-tight block mt-0.5">
                    Siswa wajib membuka dan membaca materi ini agar tercatat tuntas pada progres kurikulum.
                  </span>
                </div>
              </label>
            </div>
          </div>

          <!-- Card Informasi Kursus Terkait -->
          <div class="bg-brand-surface p-5 rounded-lg border border-brand-border shadow-xs space-y-3">
            <h4 class="text-xs font-bold uppercase tracking-wider text-brand-dark flex items-center gap-1.5">
              <BookOpen class="w-4 h-4 text-brand-primary" />
              <span>Informasi Kursus</span>
            </h4>

            <div class="space-y-2 text-xs">
              <div class="flex items-center justify-between text-brand-muted">
                <span>Mata Pelajaran:</span>
                <span class="font-semibold text-brand-dark">{{ courseDetail?.subject_name }}</span>
              </div>
              <div class="flex items-center justify-between text-brand-muted">
                <span>Rombel Sasaran:</span>
                <span class="font-semibold text-brand-dark">Kelas {{ courseDetail?.class_name }}</span>
              </div>
              <div class="flex items-center justify-between text-brand-muted">
                <span>Guru Pengampu:</span>
                <span class="font-semibold text-brand-dark">{{ courseDetail?.teacher_name || 'Belum ditugaskan' }}</span>
              </div>
              <div class="flex items-center justify-between text-brand-muted">
                <span>Siswa Terdaftar:</span>
                <span class="font-bold text-brand-dark">{{ courseDetail?.students_count || 0 }} Siswa</span>
              </div>
            </div>
          </div>

          <!-- Tombol Aksi Simpan Cepat -->
          <div class="space-y-2">
            <button
              @click="handleSave"
              :disabled="isSaving || isLoading"
              class="w-full py-2.5 px-4 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark transition-colors shadow-xs flex items-center justify-center gap-2 cursor-pointer disabled:opacity-50"
            >
              <Loader2 v-if="isSaving" class="w-4 h-4 animate-spin" />
              <Save v-else class="w-4 h-4" />
              <span v-if="isSaving">{{ savingStepText || 'Menyimpan Materi...' }}</span>
              <span v-else>{{ isEditMode ? 'Simpan Perubahan' : 'Publikasikan Materi' }}</span>
            </button>
            <router-link
              :to="courseDetailPath"
              class="w-full py-2 px-4 rounded-md border border-brand-border bg-white text-xs font-semibold text-brand-dark hover:bg-brand-cream transition-colors text-center block"
            >
              Batal & Kembali
            </router-link>
          </div>

        </div>

      </div>

    </div>

    <!-- MODAL PANDUAN & KUMPULAN RUMUS LATEX -->
    <BaseModal
      :isOpen="showMathHelperModal"
      maxWidth="max-w-4xl"
      @close="showMathHelperModal = false"
    >
      <template #header>
        <div class="px-5 py-4 border-b border-brand-border flex items-center justify-between shrink-0 bg-white">
          <div class="flex items-center gap-3">
            <div>
              <h3 class="text-sm font-bold text-brand-dark leading-tight">Panduan Penulisan & Kumpulan Rumus (LaTeX)</h3>
              <p class="text-xs text-brand-muted mt-0.5">
                Pelajari aturan penulisan dan klik tombol rumus untuk menyisipkannya langsung ke editor materi.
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
      <div class="space-y-6 text-sm">
        <!-- Bagian 1: Cara Penggunaan / Aturan Sintaks -->
        <div class="p-4 sm:p-5 bg-white rounded-lg border border-brand-border space-y-3.5 shadow-xs">
          <h4 class="text-sm sm:text-base font-bold uppercase tracking-wider text-brand-dark flex items-center gap-2">
            <BookOpen class="w-4 h-4 text-brand-primary" />
            <span>1. Cara Penggunaan Rumus Matematika & Fisika</span>
          </h4>
          <p class="text-xs sm:text-sm text-brand-dark leading-relaxed">
            Platform ini menggunakan format standar <strong>LaTeX</strong> yang otomatis di-render secara visual oleh mesin KaTeX. Terdapat 2 mode penulisan rumus:
          </p>

          <div class="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
            <div class="p-3.5 bg-brand-cream/40 rounded-lg border border-brand-border/60 space-y-2">
              <div class="flex items-center gap-2 font-bold text-sm text-brand-dark">
                <span class="w-2.5 h-2.5 rounded-full bg-brand-primary"></span>
                <span>Rumus Sejajar Teks (Inline)</span>
              </div>
              <p class="text-brand-muted text-xs sm:text-sm leading-relaxed">
                Gunakan pembatas satu tanda dollar <code>$ ... $</code> agar rumus mengalir di dalam kalimat.
              </p>
              <div class="p-2.5 bg-white rounded-md border border-brand-border/50 font-mono text-xs sm:text-sm text-brand-dark">
                Kecepatan dihitung dengan $v = \frac{s}{t}$ m/s.
              </div>
            </div>

            <div class="p-3.5 bg-brand-cream/40 rounded-lg border border-brand-border/60 space-y-2">
              <div class="flex items-center gap-2 font-bold text-sm text-brand-dark">
                <span class="w-2.5 h-2.5 rounded-full bg-blue-600"></span>
                <span>Rumus Baris Baru / Terpusat (Block)</span>
              </div>
              <p class="text-brand-muted text-xs sm:text-sm leading-relaxed">
                Gunakan pembatas dua tanda dollar <code>$$ ... $$</code> agar rumus berukuran besar di baris baru.
              </p>
              <div class="p-2.5 bg-white rounded-md border border-brand-border/50 font-mono text-xs sm:text-sm text-brand-dark">
                $$E_k = \frac{1}{2} m v^2$$
              </div>
            </div>
          </div>
        </div>

        <!-- Bagian 2: Kategori Rumus Siap Pakai & Contoh Visual KaTeX -->
        <div v-for="cat in MATH_CATEGORIES" :key="cat.category" class="space-y-3">
          <div class="flex items-center justify-between pb-1.5 border-b border-brand-border">
            <h4 class="text-sm sm:text-base font-bold uppercase tracking-wider text-brand-dark">
              {{ cat.category }}
            </h4>
            <span class="text-xs font-normal text-brand-muted">
              Klik "Sisipkan" untuk memasukkan template ke editor
            </span>
          </div>

          <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <div
              v-for="item in cat.items"
              :key="item.label"
              class="p-3.5 rounded-lg border border-brand-border bg-white hover:border-brand-primary/60 transition-colors flex flex-col justify-between gap-3 shadow-xs"
            >
              <div class="flex items-start justify-between gap-2.5">
                <div>
                  <span class="font-bold text-brand-dark text-sm sm:text-base block">{{ item.label }}</span>
                  <span class="text-xs text-brand-muted block mt-0.5">{{ item.tip }}</span>
                </div>
                <button
                  type="button"
                  @click="insertMathFormula(item)"
                  class="px-3 py-1.5 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark transition-colors cursor-pointer shrink-0 inline-flex items-center gap-1.5 shadow-xs"
                >
                  <Plus class="w-3.5 h-3.5" />
                  <span>Sisipkan</span>
                </button>
              </div>

              <!-- Tampilan Visual Nyata Rumus via KaTeX -->
              <div class="p-3 bg-brand-cream/30 rounded-md border border-brand-border/40 flex items-center justify-center overflow-x-auto min-h-[48px] text-base sm:text-lg">
                <span v-html="renderLatexOnly(item.latex, item.isBlock)"></span>
              </div>

              <div class="text-xs font-mono text-brand-muted truncate bg-stone-50 px-2.5 py-1.5 rounded-md border border-stone-200">
                {{ item.isBlock ? `$$${item.latex}$$` : `$${item.latex}$` }}
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Footer Modal -->
      <template #footer>
        <div class="flex items-center justify-between w-full">
          <p class="text-xs text-brand-muted">
            Hasil rumus dapat dipratinjau langsung pada tab <strong>Pratinjau Siswa</strong> di samping tab editor.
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
                Teks Arab di dalam kalimat bahasa Indonesia otomatis diisolasi secara dua arah (BiDi). Tanda baca seperti kurung, koma, dan titik tidak akan tertukar posisinya.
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
              Klik "Sisipkan" untuk memasukkan lafadz ke teks materi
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
            Hasil penulisan dapat dipratinjau langsung pada tab <strong>Pratinjau Siswa</strong> di samping tab editor.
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

    <!-- MODAL SISIPKAN GAMBAR -->
    <BaseModal
      :isOpen="showImageModal"
      maxWidth="max-w-xl"
      @close="closeImageModal"
    >
      <template #header>
        <div class="border-b border-brand-border bg-white shrink-0">
          <div class="px-5 py-4 flex items-center justify-between">
            <h3 class="text-sm font-bold text-brand-dark leading-tight">Sisipkan Gambar Materi</h3>
            <button
              type="button"
              @click="closeImageModal"
              aria-label="Tutup jendela modal"
              class="p-1 rounded text-brand-muted hover:text-brand-dark hover:bg-brand-cream transition-colors cursor-pointer"
            >
              <X class="w-4 h-4" />
            </button>
          </div>
          <!-- Tab Pilihan Mode: Unggah Berkas vs Tautan URL -->
          <div class="flex border-t border-brand-border bg-stone-50 px-5 pt-2 gap-2">
            <button
              type="button"
              @click="imageModalTab = 'upload'"
              :class="imageModalTab === 'upload' ? 'border-b-2 border-brand-primary font-bold text-brand-primary bg-white' : 'text-brand-muted hover:text-brand-dark font-medium'"
              class="px-3.5 py-1.5 text-xs rounded-t-md transition-colors cursor-pointer inline-flex items-center gap-1.5"
            >
              <UploadCloud class="w-3.5 h-3.5" />
              <span>Unggah Berkas Gambar</span>
            </button>
            <button
              type="button"
              @click="imageModalTab = 'url'"
              :class="imageModalTab === 'url' ? 'border-b-2 border-brand-primary font-bold text-brand-primary bg-white' : 'text-brand-muted hover:text-brand-dark font-medium'"
              class="px-3.5 py-1.5 text-xs rounded-t-md transition-colors cursor-pointer inline-flex items-center gap-1.5"
            >
              <Globe class="w-3.5 h-3.5" />
              <span>Tautan URL Web</span>
            </button>
          </div>
        </div>
      </template>

      <!-- Konten Modal Sesuai Tab -->
      <div class="space-y-4">
        <!-- TAB 1: UNGGAH DARI KOMPUTER -->
        <div v-show="imageModalTab === 'upload'" class="space-y-4">
          <!-- Dropzone / Input Berkas -->
          <div
            v-if="!selectedFile"
            @click="fileInputRef?.click()"
            class="border-2 border-dashed border-brand-border hover:border-brand-primary/80 rounded-lg p-6 text-center cursor-pointer transition-colors bg-white hover:bg-brand-cream/20 flex flex-col items-center justify-center gap-2"
          >
            <div class="w-12 h-12 rounded-full bg-brand-cream flex items-center justify-center text-brand-primary mb-1">
              <UploadCloud class="w-6 h-6" />
            </div>
            <div>
              <p class="text-xs sm:text-sm font-semibold text-brand-dark">
                Klik untuk memilih berkas gambar, atau seret berkas ke sini
              </p>
              <p class="text-[11px] text-brand-muted mt-1">
                Format yang didukung: JPG, PNG, WEBP, GIF, SVG (Maksimal 5 MB)
              </p>
            </div>
            <input
              ref="fileInputRef"
              type="file"
              accept="image/jpeg,image/png,image/webp,image/gif,image/svg+xml"
              class="hidden"
              @change="onFileSelected"
            />
          </div>

          <!-- Pratinjau Berkas Terpilih -->
          <div v-else class="p-3.5 bg-white rounded-lg border border-brand-border space-y-3">
            <div class="flex items-center justify-between">
              <div class="flex items-center gap-3 overflow-hidden">
                <img
                  :src="filePreviewUrl"
                  alt="Pratinjau Berkas"
                  class="w-16 h-16 rounded-md object-cover border border-brand-border bg-stone-100 shrink-0"
                />
                <div class="min-w-0">
                  <p class="text-xs font-bold text-brand-dark truncate">{{ selectedFile.name }}</p>
                  <p class="text-[11px] text-brand-muted mt-0.5">
                    Ukuran: {{ (selectedFile.size / 1024).toFixed(1) }} KB
                  </p>
                </div>
              </div>
              <button
                type="button"
                @click="removeSelectedFile"
                class="p-2 rounded-md text-red-600 hover:bg-red-50 cursor-pointer shrink-0 transition-colors"
                title="Ganti Berkas"
              >
                <Trash2 class="w-4 h-4" />
              </button>
            </div>
          </div>

          <!-- Input Keterangan Gambar -->
          <div>
            <label class="block text-xs font-bold text-brand-dark mb-1">
              Keterangan Gambar / Teks Rujukan
            </label>
            <input
              type="text"
              v-model="imageCaption"
              placeholder="Contoh: Diagram Rangka Manusia Bagian Dada"
              class="w-full px-3 py-2 rounded-md border border-brand-border bg-white text-xs text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary placeholder:text-brand-muted/60"
            />
            <p class="text-[10px] text-brand-muted mt-1">
              Keterangan ini akan tampil tepat di bawah gambar materi sebagai panduan siswa.
            </p>
          </div>
        </div>

        <!-- TAB 2: TAUTAN URL WEB -->
        <div v-show="imageModalTab === 'url'" class="space-y-4">
          <div>
            <label class="block text-xs font-bold text-brand-dark mb-1">
              Alamat URL Gambar Web
            </label>
            <input
              type="url"
              v-model="webImageUrl"
              placeholder="https://domain.sch.id/assets/diagram-sel.png"
              class="w-full px-3 py-2 rounded-md border border-brand-border bg-white text-xs text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary placeholder:text-brand-muted/60"
            />
            <p class="text-[10px] text-brand-muted mt-1">
              Gunakan URL langsung berkas gambar yang diawali http:// atau https://
            </p>
          </div>

          <div>
            <label class="block text-xs font-bold text-brand-dark mb-1">
              Keterangan Gambar / Teks Rujukan
            </label>
            <input
              type="text"
              v-model="imageCaption"
              placeholder="Contoh: Peta Sebaran Wilayah Tropis"
              class="w-full px-3 py-2 rounded-md border border-brand-border bg-white text-xs text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary placeholder:text-brand-muted/60"
            />
          </div>

          <!-- Pratinjau Cepat URL Gambar jika diisi -->
          <div v-if="webImageUrl && /^https?:\/\//i.test(webImageUrl)" class="p-3 bg-white rounded-lg border border-brand-border text-center">
            <p class="text-[11px] font-semibold text-brand-muted mb-2 text-left">Pratinjau Gambar URL:</p>
            <img
              :src="webImageUrl"
              alt="Pratinjau Web"
              class="max-h-36 max-w-full mx-auto rounded object-contain border border-brand-border/60"
              @error="$event.target.style.display='none'"
            />
          </div>
        </div>

        <!-- Petunjuk Pintasan Keyboard & Sistem Unggah Ditunda -->
        <div class="p-3 bg-brand-cream/50 rounded-lg border border-brand-border/60 text-[11px] text-brand-dark flex items-start gap-2">
          <Info class="w-4 h-4 text-brand-primary shrink-0 mt-0.5" />
          <span>
            <strong>Sistem Unggah Efisien:</strong> Gambar akan disimpan sementara di memori browser Anda agar penulisan materi berjalan instan tanpa jeda jaringan, dan baru akan otomatis diunggah ke server saat Anda menekan tombol <strong>Simpan/Publikasikan</strong>. Anda juga dapat menekan <code>Ctrl + V</code> langsung di area editor untuk menempelkan gambar tangkapan layar.
          </span>
        </div>
      </div>

      <!-- Footer Modal -->
      <template #footer>
        <div class="flex items-center justify-between w-full">
          <button
            type="button"
            @click="closeImageModal"
            class="px-3.5 py-1.5 rounded-md border border-brand-border bg-white text-xs font-semibold text-brand-dark hover:bg-brand-cream transition-colors cursor-pointer"
          >
            Batal
          </button>

          <div>
            <button
              v-if="imageModalTab === 'upload'"
              type="button"
              @click="handleInsertStagedFile"
              :disabled="!selectedFile"
              class="px-4 py-1.5 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark transition-colors cursor-pointer inline-flex items-center gap-1.5 shadow-xs disabled:opacity-50 disabled:cursor-not-allowed"
            >
              <Plus class="w-3.5 h-3.5" />
              <span>Sisipkan ke Draf Materi</span>
            </button>

            <button
              v-else
              type="button"
              @click="handleInsertWebUrl"
              :disabled="!webImageUrl.trim()"
              class="px-4 py-1.5 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark transition-colors cursor-pointer inline-flex items-center gap-1.5 shadow-xs disabled:opacity-50 disabled:cursor-not-allowed"
            >
              <ImageIcon class="w-3.5 h-3.5" />
              <span>Sisipkan ke Materi</span>
            </button>
          </div>
        </div>
      </template>
    </BaseModal>

  </component>
</template>

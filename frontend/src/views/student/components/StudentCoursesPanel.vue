<script setup>
import { ref, computed, onMounted } from 'vue'
import { academicApi } from '@/api/academic'
import { coursesApi } from '@/api/courses'
import {
  BookOpen,
  Search,
  Layers,
  User,
  GraduationCap,
  ExternalLink,
  RefreshCw,
  X,
  FileText
} from 'lucide-vue-next'

const emit = defineEmits(['close'])

const isLoading = ref(true)
const courses = ref([])
const searchQuery = ref('')

const fetchCourses = async () => {
  isLoading.value = true
  try {
    const res = await coursesApi.getCourses({ limit: 50 })
    courses.value = res.data?.data?.items || res.data?.data || []
    if (courses.value.length === 0) {
      // Fallback ke subjects jika courses belum terisi
      const subRes = await academicApi.getSubjects()
      const subs = subRes.data?.data || []
      courses.value = subs.map(s => ({
        id: s.id,
        title: s.name,
        code: s.code,
        teacher_name: 'Guru Mata Pelajaran',
        description: s.description || 'Kurikulum Merdeka Belajar',
        lessons_count: 0
      }))
    }
  } catch (err) {
    console.error('Gagal mengambil materi kursus siswa:', err)
  } finally {
    isLoading.value = false
  }
}

const filteredCourses = computed(() => {
  const q = searchQuery.value.toLowerCase().trim()
  if (!q) return courses.value
  return courses.value.filter(c =>
    (c.title && c.title.toLowerCase().includes(q)) ||
    (c.code && c.code.toLowerCase().includes(q)) ||
    (c.teacher_name && c.teacher_name.toLowerCase().includes(q))
  )
})

onMounted(() => {
  fetchCourses()
})
</script>

<template>
  <div class="bg-brand-surface rounded-2xl border border-brand-border p-5 sm:p-6 shadow-xs space-y-5">
    <!-- Header Panel -->
    <div class="flex items-center justify-between pb-3 border-b border-brand-border">
      <div class="flex items-center gap-2.5">
        <div class="w-8 h-8 rounded-lg bg-blue-50 text-blue-700 border border-blue-200 flex items-center justify-center">
          <BookOpen class="w-4 h-4" />
        </div>
        <div>
          <h3 class="text-sm font-bold text-brand-dark">Materi Belajar & Modul</h3>
          <p class="text-[11px] text-brand-muted">Bahan ajar digital dan ringkasan materi kompetensi kelas</p>
        </div>
      </div>

      <div class="flex items-center gap-2">
        <button
          type="button"
          @click="fetchCourses"
          :disabled="isLoading"
          class="p-1.5 rounded-md hover:bg-brand-cream border border-brand-border text-brand-muted hover:text-brand-dark transition-colors cursor-pointer"
          title="Segarkan Materi"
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

    <!-- Filter & Pencarian -->
    <div class="relative max-w-sm">
      <Search class="w-3.5 h-3.5 absolute left-3 top-1/2 -translate-y-1/2 text-brand-muted" />
      <input
        v-model="searchQuery"
        type="text"
        placeholder="Cari mata pelajaran atau pengampu..."
        class="w-full pl-8 pr-3 py-1.5 text-xs rounded-lg border border-brand-border bg-brand-cream/30 focus:outline-none focus:ring-1 focus:ring-brand-primary text-brand-dark"
      />
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="p-8 text-center text-xs text-brand-muted">
      Memuat daftar materi mata pelajaran...
    </div>

    <!-- Grid Kartu Materi -->
    <div v-else-if="filteredCourses.length > 0" class="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 gap-3.5">
      <div
        v-for="course in filteredCourses"
        :key="course.id"
        class="bg-brand-cream/30 rounded-xl border border-brand-border p-4 hover:border-brand-primary/40 hover:shadow-xs transition-all flex flex-col justify-between space-y-3"
      >
        <div class="space-y-1.5">
          <div class="flex items-center justify-between gap-2">
            <span class="text-[10px] font-bold px-2 py-0.5 rounded bg-brand-surface border border-brand-border text-brand-muted uppercase">
              {{ course.code || 'MAPEL' }}
            </span>
            <span class="text-[10px] text-emerald-800 font-semibold px-1.5 py-0.5 rounded bg-emerald-50 border border-emerald-200">
              Aktif
            </span>
          </div>

          <h4 class="text-xs font-bold text-brand-dark line-clamp-1">
            {{ course.title }}
          </h4>
          <p class="text-[11px] text-brand-muted line-clamp-2">
            {{ course.description || 'Modul pembelajaran aktif Kurikulum Merdeka.' }}
          </p>
        </div>

        <div class="pt-2.5 border-t border-brand-border/60 flex items-center justify-between text-[11px] text-brand-muted">
          <div class="flex items-center gap-1.5 truncate max-w-[180px]">
            <User class="w-3 h-3 text-brand-muted shrink-0" />
            <span class="truncate">{{ course.teacher_name || 'Bapak/Ibu Guru' }}</span>
          </div>
          <span class="font-semibold text-brand-dark shrink-0">
            {{ course.sections_count || course.lessons_count || 1 }} Bab
          </span>
        </div>
      </div>
    </div>

    <!-- Empty State -->
    <div v-else class="p-8 text-center bg-brand-cream/20 rounded-xl border border-brand-border space-y-1.5">
      <FileText class="w-8 h-8 text-brand-muted mx-auto" />
      <p class="text-xs font-bold text-brand-dark">Tidak Ditemukan Materi</p>
      <p class="text-[11px] text-brand-muted">Tidak ada mata pelajaran yang cocok dengan pencarian Anda.</p>
    </div>
  </div>
</template>

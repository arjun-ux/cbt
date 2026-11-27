<script setup>
import { ref, computed } from 'vue'
import {
  ClipboardList,
  Calendar,
  Clock,
  CheckCircle2,
  AlertCircle,
  FileCheck,
  X,
  RefreshCw
} from 'lucide-vue-next'

const emit = defineEmits(['close'])

const selectedTab = ref('pending') // 'pending' | 'submitted' | 'all'

const assignments = ref([
  {
    id: 'asg-1',
    title: 'Latihan Soal Struktur Aljabar & Linear',
    subject: 'Matematika',
    due_date: '2026-10-20T23:59:00',
    status: 'pending',
    points: 100,
    instructions: 'Kerjakan 5 butir soal latihan di buku catatan lalu unggah scan PDF.'
  },
  {
    id: 'asg-2',
    title: 'Resensi Artikel Pencemaran Lingkungan',
    subject: 'Ilmu Pengetahuan Alam (IPA)',
    due_date: '2026-10-22T23:59:00',
    status: 'pending',
    points: 100,
    instructions: 'Tulis telaah kritis artikel pencemaran sungai sebanyak 300 kata.'
  },
  {
    id: 'asg-3',
    title: 'Teks Observasi Lingkungan Sekolah',
    subject: 'Bahasa Indonesia',
    due_date: '2026-10-15T23:59:00',
    status: 'submitted',
    score: 88,
    points: 100,
    instructions: 'Laporan observasi flora fauna halaman perpustakaan SMP.'
  }
])

const filteredAssignments = computed(() => {
  if (selectedTab.value === 'pending') {
    return assignments.value.filter(a => a.status === 'pending')
  }
  if (selectedTab.value === 'submitted') {
    return assignments.value.filter(a => a.status === 'submitted')
  }
  return assignments.value
})

const formatDueDate = (dateStr) => {
  try {
    return new Date(dateStr).toLocaleDateString('id-ID', {
      weekday: 'short',
      day: 'numeric',
      month: 'short',
      hour: '2-digit',
      minute: '2-digit'
    })
  } catch {
    return dateStr
  }
}
</script>

<template>
  <div class="bg-brand-surface rounded-2xl border border-brand-border p-5 sm:p-6 shadow-xs space-y-5">
    <!-- Header Panel -->
    <div class="flex items-center justify-between pb-3 border-b border-brand-border">
      <div class="flex items-center gap-2.5">
        <div class="w-8 h-8 rounded-lg bg-amber-50 text-amber-700 border border-amber-200 flex items-center justify-center">
          <ClipboardList class="w-4 h-4" />
        </div>
        <div>
          <h3 class="text-sm font-bold text-brand-dark">Tugas & Lembar Kerja Siswa</h3>
          <p class="text-[11px] text-brand-muted">Pengumpulan tugas mandiri dan penugasan terstruktur dari pendidik</p>
        </div>
      </div>

      <div class="flex items-center gap-2">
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

    <!-- Filter Tab Status -->
    <div class="flex items-center gap-2 border-b border-brand-border pb-2 text-xs">
      <button
        type="button"
        @click="selectedTab = 'pending'"
        class="px-3 py-1.5 rounded-md font-semibold transition-colors cursor-pointer"
        :class="selectedTab === 'pending' ? 'bg-brand-primary text-white shadow-xs' : 'text-brand-muted hover:bg-brand-cream'"
      >
        Perlu Dikerjakan ({{ assignments.filter(a => a.status === 'pending').length }})
      </button>
      <button
        type="button"
        @click="selectedTab = 'submitted'"
        class="px-3 py-1.5 rounded-md font-semibold transition-colors cursor-pointer"
        :class="selectedTab === 'submitted' ? 'bg-brand-primary text-white shadow-xs' : 'text-brand-muted hover:bg-brand-cream'"
      >
        Sudah Terkumpul ({{ assignments.filter(a => a.status === 'submitted').length }})
      </button>
      <button
        type="button"
        @click="selectedTab = 'all'"
        class="px-3 py-1.5 rounded-md font-semibold transition-colors cursor-pointer"
        :class="selectedTab === 'all' ? 'bg-brand-primary text-white shadow-xs' : 'text-brand-muted hover:bg-brand-cream'"
      >
        Semua Tugas ({{ assignments.length }})
      </button>
    </div>

    <!-- Daftar Tugas -->
    <div v-if="filteredAssignments.length > 0" class="space-y-3">
      <div
        v-for="item in filteredAssignments"
        :key="item.id"
        class="p-4 rounded-xl border border-brand-border bg-brand-cream/20 hover:border-brand-primary/30 transition-all flex flex-col sm:flex-row sm:items-center justify-between gap-3"
      >
        <div class="space-y-1.5 flex-1 min-w-0">
          <div class="flex items-center gap-2 flex-wrap">
            <span class="text-[10px] font-bold px-2 py-0.5 rounded bg-brand-sand text-brand-dark border border-brand-border">
              {{ item.subject }}
            </span>
            <span
              v-if="item.status === 'pending'"
              class="text-[10px] font-semibold px-2 py-0.5 rounded bg-amber-50 text-amber-800 border border-amber-200"
            >
              Belum Mengumpulkan
            </span>
            <span
              v-else
              class="text-[10px] font-semibold px-2 py-0.5 rounded bg-blue-50 text-blue-800 border border-blue-200"
            >
              Telah Dikumpulkan
            </span>
          </div>

          <h4 class="text-xs font-bold text-brand-dark leading-snug">
            {{ item.title }}
          </h4>
          <p class="text-[11px] text-brand-muted line-clamp-1">
            {{ item.instructions }}
          </p>

          <div class="flex items-center gap-3 text-[11px] text-brand-muted pt-1">
            <span class="inline-flex items-center gap-1">
              <Clock class="w-3.5 h-3.5 text-brand-muted" />
              <span>Batas: {{ formatDueDate(item.due_date) }}</span>
            </span>
            <span v-if="item.score !== undefined" class="text-brand-dark font-bold">
              Nilai: {{ item.score }} / {{ item.points }}
            </span>
          </div>
        </div>

        <div class="shrink-0 flex items-center sm:justify-end">
          <span
            v-if="item.status === 'submitted'"
            class="text-xs font-bold text-emerald-700 bg-emerald-50 border border-emerald-200 px-3 py-1.5 rounded-lg inline-flex items-center gap-1.5"
          >
            <CheckCircle2 class="w-3.5 h-3.5" />
            <span>Terkumpul</span>
          </span>
          <button
            v-else
            type="button"
            class="px-3.5 py-1.5 text-xs font-semibold rounded-lg bg-brand-primary text-white hover:bg-brand-primaryDark transition-colors shadow-xs cursor-pointer inline-flex items-center gap-1.5"
          >
            <FileCheck class="w-3.5 h-3.5" />
            <span>Kirim Tugas</span>
          </button>
        </div>
      </div>
    </div>

    <!-- Empty State -->
    <div v-else class="p-8 text-center bg-brand-cream/20 rounded-xl border border-brand-border space-y-1.5">
      <CheckCircle2 class="w-8 h-8 text-emerald-600 mx-auto" />
      <p class="text-xs font-bold text-brand-dark">Semua Tugas Selesai</p>
      <p class="text-[11px] text-brand-muted">Tidak ada tugas yang tertunda pada kategori ini.</p>
    </div>
  </div>
</template>

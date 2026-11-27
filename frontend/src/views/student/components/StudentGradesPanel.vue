<script setup>
import { ref } from 'vue'
import {
  Award,
  TrendingUp,
  CheckCircle2,
  AlertTriangle,
  X,
  FileSpreadsheet
} from 'lucide-vue-next'

const emit = defineEmits(['close'])

const gradesSummary = ref({
  average: 84.6,
  predicate: 'Amat Baik (A)',
  totalSubjects: 10,
  passedSubjects: 10
})

const subjectGrades = ref([
  { code: 'PAI', name: 'Pendidikan Agama & Budi Pekerti', kkm: 75, formatif: 85, sumatif: 88, final: 87, status: 'Tuntas' },
  { code: 'PPKN', name: 'Pendidikan Pancasila (PPKn)', kkm: 75, formatif: 82, sumatif: 80, final: 81, status: 'Tuntas' },
  { code: 'IND', name: 'Bahasa Indonesia', kkm: 75, formatif: 88, sumatif: 86, final: 87, status: 'Tuntas' },
  { code: 'MAT', name: 'Matematika', kkm: 70, formatif: 80, sumatif: 82, final: 81, status: 'Tuntas' },
  { code: 'IPA', name: 'Ilmu Pengetahuan Alam (IPA)', kkm: 72, formatif: 86, sumatif: 84, final: 85, status: 'Tuntas' },
  { code: 'IPS', name: 'Ilmu Pengetahuan Sosial (IPS)', kkm: 75, formatif: 84, sumatif: 86, final: 85, status: 'Tuntas' },
  { code: 'ING', name: 'Bahasa Inggris', kkm: 75, formatif: 80, sumatif: 85, final: 83, status: 'Tuntas' },
  { code: 'PJOK', name: 'PJOK', kkm: 75, formatif: 90, sumatif: 88, final: 89, status: 'Tuntas' },
  { code: 'SBK', name: 'Seni Budaya', kkm: 75, formatif: 85, sumatif: 87, final: 86, status: 'Tuntas' },
  { code: 'INF', name: 'Informatika', kkm: 75, formatif: 88, sumatif: 90, final: 89, status: 'Tuntas' }
])
</script>

<template>
  <div class="bg-brand-surface rounded-2xl border border-brand-border p-5 sm:p-6 shadow-xs space-y-5">
    <!-- Header Panel -->
    <div class="flex items-center justify-between pb-3 border-b border-brand-border">
      <div class="flex items-center gap-2.5">
        <div class="w-8 h-8 rounded-lg bg-emerald-50 text-emerald-700 border border-emerald-200 flex items-center justify-center">
          <Award class="w-4 h-4" />
        </div>
        <div>
          <h3 class="text-sm font-bold text-brand-dark">Capaian Akademik & Rapor Nilai</h3>
          <p class="text-[11px] text-brand-muted">Rekapitulasi asesmen formatif, asesmen sumatif, dan ketuntasan KKM</p>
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

    <!-- Ringkasan Statistik Cepat -->
    <div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
      <div class="p-3.5 rounded-xl border border-brand-border bg-brand-cream/30">
        <span class="text-[10px] font-bold text-brand-muted uppercase">Rata-rata Nilai</span>
        <div class="text-xl font-bold text-brand-primary mt-1">{{ gradesSummary.average }}</div>
      </div>
      <div class="p-3.5 rounded-xl border border-brand-border bg-brand-cream/30">
        <span class="text-[10px] font-bold text-brand-muted uppercase">Predikat Umum</span>
        <div class="text-sm font-bold text-brand-dark mt-1">{{ gradesSummary.predicate }}</div>
      </div>
      <div class="p-3.5 rounded-xl border border-brand-border bg-brand-cream/30">
        <span class="text-[10px] font-bold text-brand-muted uppercase">Total Mapel</span>
        <div class="text-xl font-bold text-brand-dark mt-1">{{ gradesSummary.totalSubjects }}</div>
      </div>
      <div class="p-3.5 rounded-xl border border-brand-border bg-brand-cream/30">
        <span class="text-[10px] font-bold text-brand-muted uppercase">Status Kelulusan</span>
        <div class="text-sm font-bold text-emerald-700 mt-1 flex items-center gap-1">
          <CheckCircle2 class="w-4 h-4" />
          <span>Tuntas KKM</span>
        </div>
      </div>
    </div>

    <!-- Tabel Rekap Nilai -->
    <div class="overflow-x-auto rounded-xl border border-brand-border">
      <table class="w-full text-left text-xs border-collapse">
        <thead class="bg-brand-sand border-b border-brand-border text-brand-muted font-bold text-[10px] uppercase tracking-wider">
          <tr>
            <th class="p-3">Mata Pelajaran</th>
            <th class="p-3 text-center w-16">KKM</th>
            <th class="p-3 text-center w-20">Formatif</th>
            <th class="p-3 text-center w-20">Sumatif</th>
            <th class="p-3 text-center w-20">Nilai Akhir</th>
            <th class="p-3 text-center w-24">Keterangan</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-brand-border">
          <tr
            v-for="sub in subjectGrades"
            :key="sub.code"
            class="hover:bg-brand-cream/30 transition-colors"
          >
            <td class="p-3">
              <span class="font-bold text-brand-dark">{{ sub.name }}</span>
              <span class="ml-1.5 text-[10px] text-brand-muted">({{ sub.code }})</span>
            </td>
            <td class="p-3 text-center font-medium text-brand-muted">{{ sub.kkm }}</td>
            <td class="p-3 text-center font-medium text-brand-dark">{{ sub.formatif }}</td>
            <td class="p-3 text-center font-medium text-brand-dark">{{ sub.sumatif }}</td>
            <td class="p-3 text-center font-bold text-brand-primary text-sm">{{ sub.final }}</td>
            <td class="p-3 text-center">
              <span class="text-[10px] font-bold px-2 py-0.5 rounded bg-emerald-50 text-emerald-800 border border-emerald-200">
                {{ sub.status }}
              </span>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

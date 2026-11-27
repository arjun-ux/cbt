<script setup>
import { ref } from 'vue'
import {
  UserCheck,
  CheckCircle2,
  Clock,
  AlertCircle,
  X,
  Calendar
} from 'lucide-vue-next'

const emit = defineEmits(['close'])

const attendanceSummary = ref({
  percentage: 98.2,
  present: 42,
  sick: 1,
  permit: 0,
  unexcused: 0,
  totalDays: 43
})

const recentAttendance = ref([
  { date: '2026-10-16', agenda: 'Pembelajaran Tatap Muka Terjadwal', status: 'Hadir', note: 'Tepat Waktu' },
  { date: '2026-10-15', agenda: 'Pembelajaran Tatap Muka Terjadwal', status: 'Hadir', note: 'Tepat Waktu' },
  { date: '2026-10-14', agenda: 'Pembelajaran Tatap Muka Terjadwal', status: 'Hadir', note: 'Tepat Waktu' },
  { date: '2026-10-13', agenda: 'Pembelajaran Tatap Muka Terjadwal', status: 'Sakit', note: 'Surat Keterangan Dokter' },
  { date: '2026-10-10', agenda: 'Pembelajaran Tatap Muka Terjadwal', status: 'Hadir', note: 'Tepat Waktu' }
])
</script>

<template>
  <div class="bg-brand-surface rounded-2xl border border-brand-border p-5 sm:p-6 shadow-xs space-y-5">
    <!-- Header Panel -->
    <div class="flex items-center justify-between pb-3 border-b border-brand-border">
      <div class="flex items-center gap-2.5">
        <div class="w-8 h-8 rounded-lg bg-teal-50 text-teal-700 border border-teal-200 flex items-center justify-center">
          <UserCheck class="w-4 h-4" />
        </div>
        <div>
          <h3 class="text-sm font-bold text-brand-dark">Presensi & Kehadiran Siswa</h3>
          <p class="text-[11px] text-brand-muted">Rekapitulasi absensi harian dan kehadiran sesi pembelajaran</p>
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

    <!-- Ringkasan Statistik Presensi -->
    <div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
      <div class="p-3.5 rounded-xl border border-brand-border bg-brand-cream/30">
        <span class="text-[10px] font-bold text-brand-muted uppercase">Tingkat Kehadiran</span>
        <div class="text-xl font-bold text-emerald-700 mt-1">{{ attendanceSummary.percentage }}%</div>
      </div>
      <div class="p-3.5 rounded-xl border border-brand-border bg-brand-cream/30">
        <span class="text-[10px] font-bold text-brand-muted uppercase">Hadir (Hari)</span>
        <div class="text-xl font-bold text-brand-dark mt-1">{{ attendanceSummary.present }} / {{ attendanceSummary.totalDays }}</div>
      </div>
      <div class="p-3.5 rounded-xl border border-brand-border bg-brand-cream/30">
        <span class="text-[10px] font-bold text-brand-muted uppercase">Sakit & Izin</span>
        <div class="text-xl font-bold text-amber-700 mt-1">{{ attendanceSummary.sick + attendanceSummary.permit }} Hari</div>
      </div>
      <div class="p-3.5 rounded-xl border border-brand-border bg-brand-cream/30">
        <span class="text-[10px] font-bold text-brand-muted uppercase">Tanpa Keterangan</span>
        <div class="text-xl font-bold text-stone-700 mt-1">{{ attendanceSummary.unexcused }} Hari</div>
      </div>
    </div>

    <!-- Log Riwayat Presensi Terkini -->
    <div class="overflow-x-auto rounded-xl border border-brand-border">
      <table class="w-full text-left text-xs border-collapse">
        <thead class="bg-brand-sand border-b border-brand-border text-brand-muted font-bold text-[10px] uppercase tracking-wider">
          <tr>
            <th class="p-3 w-32">Tanggal</th>
            <th class="p-3">Agenda / Aktivitas</th>
            <th class="p-3 text-center w-28">Status</th>
            <th class="p-3">Keterangan</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-brand-border">
          <tr
            v-for="(log, idx) in recentAttendance"
            :key="idx"
            class="hover:bg-brand-cream/30 transition-colors"
          >
            <td class="p-3 font-semibold text-brand-dark">{{ log.date }}</td>
            <td class="p-3 text-brand-muted">{{ log.agenda }}</td>
            <td class="p-3 text-center">
              <span
                class="text-[10px] font-bold px-2 py-0.5 rounded"
                :class="log.status === 'Hadir' ? 'bg-emerald-50 text-emerald-800 border border-emerald-200' : 'bg-amber-50 text-amber-800 border border-amber-200'"
              >
                {{ log.status }}
              </span>
            </td>
            <td class="p-3 text-brand-muted text-[11px]">{{ log.note }}</td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

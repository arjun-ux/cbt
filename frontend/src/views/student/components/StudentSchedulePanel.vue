<script setup>
import { ref } from 'vue'
import {
  Calendar,
  Clock,
  User,
  MapPin,
  X
} from 'lucide-vue-next'

const emit = defineEmits(['close'])

const activeDay = ref('Senin')
const days = ['Senin', 'Selasa', 'Rabu', 'Kamis', 'Jumat']

const scheduleData = {
  Senin: [
    { time: '07:00 - 07:45', subject: 'Upacara Bendera', teacher: 'Pembina Upacara', room: 'Lapangan Utama' },
    { time: '07:45 - 09:15', subject: 'Pendidikan Agama & Budi Pekerti', teacher: 'Drs. Budi Santoso, M.Pd.', room: 'Ruang Kelas 7-A' },
    { time: '09:30 - 11:00', subject: 'Bahasa Indonesia', teacher: 'Siti Aminah, S.Pd.', room: 'Ruang Kelas 7-A' },
    { time: '11:15 - 12:45', subject: 'Matematika', teacher: 'Ahmad Fauzi, S.Pd.', room: 'Ruang Kelas 7-A' }
  ],
  Selasa: [
    { time: '07:15 - 08:45', subject: 'Ilmu Pengetahuan Alam (IPA)', teacher: 'Dra. Endang Wahyuni', room: 'Laboratorium IPA' },
    { time: '09:00 - 10:30', subject: 'Bahasa Inggris', teacher: 'Rizky Pratama, S.Kom.', room: 'Ruang Kelas 7-A' },
    { time: '10:45 - 12:15', subject: 'Pendidikan Pancasila (PPKn)', teacher: 'Drs. Budi Santoso, M.Pd.', room: 'Ruang Kelas 7-A' }
  ],
  Rabu: [
    { time: '07:15 - 09:15', subject: 'Pendidikan Jasmani & Olahraga (PJOK)', teacher: 'Guru PJOK', room: 'Gedung Olahraga' },
    { time: '09:30 - 11:00', subject: 'Ilmu Pengetahuan Sosial (IPS)', teacher: 'Siti Aminah, S.Pd.', room: 'Ruang Kelas 7-A' },
    { time: '11:15 - 12:45', subject: 'Seni Budaya & Prakarya', teacher: 'Ahmad Fauzi, S.Pd.', room: 'Ruang Kesenian' }
  ],
  Kamis: [
    { time: '07:15 - 08:45', subject: 'Matematika', teacher: 'Ahmad Fauzi, S.Pd.', room: 'Ruang Kelas 7-A' },
    { time: '09:00 - 10:30', subject: 'Informatika & Literasi Digital', teacher: 'Rizky Pratama, S.Kom.', room: 'Laboratorium Komputer' },
    { time: '10:45 - 12:15', subject: 'Bahasa Daerah / Muatan Lokal', teacher: 'Dra. Endang Wahyuni', room: 'Ruang Kelas 7-A' }
  ],
  Jumat: [
    { time: '07:00 - 08:00', subject: 'Senam Pagi & Pembiasaan Karakter', teacher: 'Wali Kelas & Guru', room: 'Lapangan Utama' },
    { time: '08:15 - 09:45', subject: 'Bimbingan Konseling (BK)', teacher: 'Guru BK SMP', room: 'Ruang Konseling' },
    { time: '10:00 - 11:30', subject: 'Projek Penguatan Pelajar Pancasila (P5)', teacher: 'Tim Fasilitator P5', room: 'Aula Sekolah' }
  ]
}
</script>

<template>
  <div class="bg-brand-surface rounded-2xl border border-brand-border p-5 sm:p-6 shadow-xs space-y-5">
    <!-- Header Panel -->
    <div class="flex items-center justify-between pb-3 border-b border-brand-border">
      <div class="flex items-center gap-2.5">
        <div class="w-8 h-8 rounded-lg bg-indigo-50 text-indigo-700 border border-indigo-200 flex items-center justify-center">
          <Calendar class="w-4 h-4" />
        </div>
        <div>
          <h3 class="text-sm font-bold text-brand-dark">Jadwal Pembelajaran Kelas</h3>
          <p class="text-[11px] text-brand-muted">Agenda tatap muka dan ruang kelas mingguan Semester Ganjil 2026/2027</p>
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

    <!-- Tab Hari -->
    <div class="flex items-center gap-1.5 overflow-x-auto pb-1">
      <button
        v-for="d in days"
        :key="d"
        type="button"
        @click="activeDay = d"
        class="px-3.5 py-1.5 rounded-lg text-xs font-semibold transition-colors cursor-pointer shrink-0"
        :class="activeDay === d ? 'bg-brand-primary text-white shadow-xs' : 'bg-brand-cream/50 text-brand-muted hover:bg-brand-cream'"
      >
        {{ d }}
      </button>
    </div>

    <!-- Timeline Jadwal Pelajaran -->
    <div class="space-y-2.5">
      <div
        v-for="(slot, idx) in scheduleData[activeDay]"
        :key="idx"
        class="p-3.5 rounded-xl border border-brand-border bg-brand-cream/20 flex flex-col sm:flex-row sm:items-center justify-between gap-2.5 hover:border-brand-primary/30 transition-all"
      >
        <div class="flex items-center gap-3">
          <div class="px-2.5 py-1 rounded bg-brand-sand border border-brand-border text-brand-dark font-bold text-[11px] shrink-0 inline-flex items-center gap-1">
            <Clock class="w-3 h-3 text-brand-muted" />
            <span>{{ slot.time }}</span>
          </div>
          <div>
            <h4 class="text-xs font-bold text-brand-dark">{{ slot.subject }}</h4>
            <p class="text-[11px] text-brand-muted flex items-center gap-1 mt-0.5">
              <User class="w-3 h-3 text-brand-muted" />
              <span>{{ slot.teacher }}</span>
            </p>
          </div>
        </div>

        <div class="text-[11px] text-brand-muted flex items-center gap-1 self-start sm:self-auto px-2 py-0.5 rounded bg-brand-surface border border-brand-border">
          <MapPin class="w-3 h-3 text-brand-primary" />
          <span>{{ slot.room }}</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { Building2 } from 'lucide-vue-next'

const props = defineProps({
  profile: {
    type: Object,
    default: () => ({})
  },
  size: {
    type: String,
    default: 'md' // 'sm' | 'md' | 'lg'
  },
  showLogo: {
    type: Boolean,
    default: true
  },
  showPlaceholder: {
    type: Boolean,
    default: false
  }
})

// Deteksi apakah slot logo aktif (ada URL logo atau diizinkan menampilkan placeholder)
const hasLogo = computed(() => {
  if (!props.showLogo) return false
  return Boolean(props.profile?.logo_url || props.showPlaceholder)
})
</script>

<template>
  <div class="font-sans text-stone-900 w-full">
    <div class="flex items-center gap-3 sm:gap-4 pb-2.5">
      <!-- Sisi Kiri: Logo Sekolah / Instansi -->
      <div
        v-if="hasLogo"
        :class="[
          'shrink-0 rounded flex items-center justify-center overflow-hidden',
          size === 'sm' ? 'w-12 h-12' : (size === 'lg' ? 'w-20 h-20' : 'w-16 h-16')
        ]"
      >
        <img
          v-if="profile?.logo_url"
          :src="profile?.logo_url"
          crossorigin="anonymous"
          alt="Logo Sekolah"
          class="w-full h-full object-contain"
        />
        <Building2
          v-else-if="showPlaceholder"
          :class="size === 'sm' ? 'w-6 h-6 text-stone-400' : 'w-8 h-8 text-stone-400'"
        />
      </div>

      <!-- Sisi Tengah: Teks Kop Surat Resmi (Presisi 100% Pas Tengah Halaman) -->
      <div class="flex-1 text-center space-y-0.5 min-w-0 px-1">
        <div
          v-if="profile?.parent_entity"
          :class="[
            'font-bold uppercase tracking-wider text-stone-700',
            size === 'sm' ? 'text-[9px]' : 'text-[11px]'
          ]"
        >
          {{ profile.parent_entity }}
        </div>
        <div
          :class="[
            'font-black uppercase tracking-tight text-stone-950',
            size === 'sm' ? 'text-xs' : 'text-sm md:text-base'
          ]"
        >
          {{ profile?.school_name || 'SEKOLAH INDONESIA' }}
        </div>
        <div
          v-if="profile?.npsn || profile?.accreditation"
          :class="[
            'font-medium text-stone-700',
            size === 'sm' ? 'text-[9px]' : 'text-[11px]'
          ]"
        >
          <span v-if="profile.npsn">NPSN: {{ profile.npsn }}</span>
          <span v-if="profile.npsn && profile.accreditation"> • </span>
          <span v-if="profile.accreditation">Akreditasi: {{ profile.accreditation }}</span>
        </div>
        <div
          v-if="profile?.address"
          :class="[
            'text-stone-600 leading-tight',
            size === 'sm' ? 'text-[8.5px]' : 'text-[10px]'
          ]"
        >
          {{ profile.address }}
          <span v-if="profile.subdistrict">, {{ profile.subdistrict }}</span>
          <span v-if="profile.city">, {{ profile.city }}</span>
          <span v-if="profile.province">, {{ profile.province }}</span>
          <span v-if="profile.postal_code"> {{ profile.postal_code }}</span>
        </div>
        <div
          v-if="profile?.phone || profile?.email || profile?.website"
          :class="[
            'text-stone-500',
            size === 'sm' ? 'text-[8px]' : 'text-[9px]'
          ]"
        >
          <span v-if="profile.phone">Telp: {{ profile.phone }}</span>
          <span v-if="profile.phone && profile.email"> | </span>
          <span v-if="profile.email">Email: {{ profile.email }}</span>
          <span v-if="(profile.phone || profile.email) && profile.website"> | </span>
          <span v-if="profile.website">Web: {{ profile.website }}</span>
        </div>
      </div>

      <!-- Sisi Kanan: Penyeimbang Simetris Identik (Dummy Spacer) -->
      <!-- Menjamin posisi teks kop surat tepat 100% di tengah horizontal dokumen/kertas -->
      <div
        v-if="hasLogo"
        aria-hidden="true"
        :class="[
          'shrink-0 invisible pointer-events-none select-none',
          size === 'sm' ? 'w-12 h-12' : (size === 'lg' ? 'w-20 h-20' : 'w-16 h-16')
        ]"
      ></div>
    </div>

    <!-- Double Border Resmi Dokumen Dinas / Sekolah -->
    <div class="border-b-2 border-stone-900"></div>
    <div class="border-b border-stone-900 mt-[1.5px]"></div>
  </div>
</template>

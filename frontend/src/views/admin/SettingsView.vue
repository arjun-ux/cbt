<script setup>
import { ref, computed, onMounted } from 'vue'
import AdminLayout from '@/layouts/AdminLayout.vue'
import { settingsApi } from '@/api/settings'
import { uploadApi } from '@/api/upload'
import OfficialKopSurat from '@/components/common/OfficialKopSurat.vue'
import { useToastStore } from '@/stores/toast'
import { useConfirmStore } from '@/stores/confirm'
import { RefreshCw } from 'lucide-vue-next'

const toastStore = useToastStore()
const confirmStore = useConfirmStore()

// State Data Pengaturan
const isLoading = ref(false)
const isSaving = ref(false)
const activeTab = ref('school') // 'school' | 'officials' | 'app'

const form = ref({
  school_name: '',
  parent_entity: '',
  npsn: '',
  accreditation: 'A',
  address: '',
  subdistrict: '',
  city: '',
  province: '',
  postal_code: '',
  phone: '',
  email: '',
  website: '',
  logo_url: '',
  principal_name: '',
  principal_nip: '',
  exam_committee_name: '',
  exam_committee_nip: '',
  city_sign: '',
  app_name: 'EduPlatform LMS',
  app_slogan: 'Sistem Pembelajaran & Ujian Berbasis Komputer'
})

// Format Tanggal Hari Ini untuk Pratinjau Dokumen
const currentDateFormatted = computed(() => {
  const now = new Date()
  const months = [
    'Januari', 'Februari', 'Maret', 'April', 'Mei', 'Juni',
    'Juli', 'Agustus', 'September', 'Oktober', 'November', 'Desember'
  ]
  return `${now.getDate()} ${months[now.getMonth()]} ${now.getFullYear()}`
})

// Load Data Pengaturan dari Server
const fetchSettings = async () => {
  isLoading.value = true
  try {
    const res = await settingsApi.getSettings()
    const data = res.data?.data
    if (data) {
      form.value = {
        school_name: data.school_name || '',
        parent_entity: data.parent_entity || '',
        npsn: data.npsn || '',
        accreditation: data.accreditation || 'A',
        address: data.address || '',
        subdistrict: data.subdistrict || '',
        city: data.city || '',
        province: data.province || '',
        postal_code: data.postal_code || '',
        phone: data.phone || '',
        email: data.email || '',
        website: data.website || '',
        logo_url: data.logo_url || '',
        principal_name: data.principal_name || '',
        principal_nip: data.principal_nip || '',
        exam_committee_name: data.exam_committee_name || '',
        exam_committee_nip: data.exam_committee_nip || '',
        city_sign: data.city_sign || '',
        app_name: data.app_name || 'EduPlatform LMS',
        app_slogan: data.app_slogan || 'Sistem Pembelajaran & Ujian Berbasis Komputer'
      }
    }
  } catch (err) {
    console.error('Gagal memuat pengaturan:', err)
    toastStore.error('Gagal Memuat', 'Tidak dapat mengambil konfigurasi pengaturan sistem.')
  } finally {
    isLoading.value = false
  }
}

// Simpan Pengaturan
const handleSave = async () => {
  if (!form.value.school_name.trim()) {
    toastStore.warning('Validasi Gagal', 'Nama sekolah / instansi wajib diisi.')
    activeTab.value = 'school'
    return
  }

  isSaving.value = true
  try {
    const res = await settingsApi.updateSettings(form.value)
    if (res.data?.success) {
      toastStore.success('Pengaturan Disimpan', 'Konfigurasi profil sekolah dan sistem berhasil diperbarui.')
    }
  } catch (err) {
    console.error('Gagal menyimpan pengaturan:', err)
    toastStore.error('Gagal Menyimpan', err.response?.data?.message || 'Terjadi kesalahan saat menyimpan pengaturan.')
  } finally {
    isSaving.value = false
  }
}

// Reset ke Nilai Terakhir
const handleReset = async () => {
  const confirmed = await confirmStore.ask({
    title: 'Batalkan Perubahan?',
    message: 'Seluruh isian formulir yang belum disimpan akan dikembalikan ke data terakhir dari server.',
    confirmText: 'Kembalikan Data',
    cancelText: 'Lanjutkan Edit',
    type: 'warning'
  })

  if (confirmed) {
    await fetchSettings()
    toastStore.info('Data Dikembalikan', 'Formulir telah di-reset ke nilai tersimpan.')
  }
}

// State & Handler Unggah Logo
const isUploadingLogo = ref(false)
const fileInputRef = ref(null)

const triggerLogoUpload = () => {
  if (fileInputRef.value) {
    fileInputRef.value.click()
  }
}

const handleLogoFileChange = async (event) => {
  const file = event.target.files?.[0]
  if (!file) return

  // Validasi ukuran berkas (maks 5 MB)
  const maxSize = 5 * 1024 * 1024
  if (file.size > maxSize) {
    toastStore.warning('Berkas Terlalu Besar', 'Ukuran berkas logo maksimal 5 MB.')
    event.target.value = ''
    return
  }

  // Validasi tipe berkas gambar
  const allowedTypes = ['image/jpeg', 'image/png', 'image/webp', 'image/gif', 'image/svg+xml']
  if (!allowedTypes.includes(file.type)) {
    toastStore.warning('Format Tidak Didukung', 'Format gambar yang didukung: PNG, JPG, WEBP, GIF, SVG.')
    event.target.value = ''
    return
  }

  isUploadingLogo.value = true
  try {
    const oldUrl = form.value.logo_url
    const res = await uploadApi.uploadImage(file, 'branding')
    if (res.data?.success && res.data?.data?.url) {
      // Hapus berkas lama jika sebelumnya sudah ada unggahan di folder uploads/branding
      if (oldUrl && oldUrl.startsWith('/uploads/') && oldUrl !== res.data.data.url) {
        try {
          await uploadApi.deleteFile(oldUrl)
        } catch (e) {
          console.warn('Pembersihan berkas logo lama diabaikan:', e)
        }
      }

      form.value.logo_url = res.data.data.url
      toastStore.success('Logo Berhasil Diunggah', 'Logo sekolah berhasil diunggah dan terpasang pada pratinjau kop.')
    }
  } catch (err) {
    console.error('Gagal mengunggah logo:', err)
    toastStore.error('Gagal Unggah', err.response?.data?.message || 'Terjadi kesalahan saat mengunggah berkas logo.')
  } finally {
    isUploadingLogo.value = false
    event.target.value = ''
  }
}

const handleRemoveLogo = async () => {
  const oldUrl = form.value.logo_url
  if (oldUrl && oldUrl.startsWith('/uploads/')) {
    try {
      await uploadApi.deleteFile(oldUrl)
    } catch (err) {
      console.warn('Gagal menghapus berkas fisik logo:', err)
    }
  }

  form.value.logo_url = ''
  if (fileInputRef.value) {
    fileInputRef.value.value = ''
  }
  toastStore.info('Logo Dihapus', 'Berkas logo fisik telah dihapus dari server. Klik "Simpan Pengaturan" untuk menyimpan perubahan.')
}

onMounted(() => {
  fetchSettings()
})
</script>

<template>
  <AdminLayout>
    <div class="space-y-5">
      <!-- Header Breadcrumb & Judul -->
      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pb-2 border-b border-brand-border">
        <div>
          <h2 class="text-xl font-bold text-brand-dark">Pengaturan Sistem & Profil Sekolah</h2>
          <p class="text-xs text-brand-muted mt-0.5">
            Kelola profil instansi pendidikan, format kop surat cetak fisik, data pejabat penanggung jawab, dan nama platform.
          </p>
        </div>

        <!-- Tombol Aksi Simpan & Reset -->
        <div class="flex items-center gap-2">
          <button
            type="button"
            @click="handleReset"
            :disabled="isLoading || isSaving"
            class="px-3 py-2 rounded-md border border-brand-border bg-white text-brand-dark hover:bg-brand-cream text-xs font-semibold transition-colors cursor-pointer disabled:opacity-50"
          >
            Reset
          </button>
          <button
            type="button"
            @click="handleSave"
            :disabled="isLoading || isSaving"
            class="inline-flex items-center gap-1.5 px-4 py-2 rounded-md bg-brand-primary text-white hover:bg-brand-primaryDark text-xs font-semibold shadow-xs transition-colors cursor-pointer disabled:opacity-50"
          >
            <RefreshCw v-if="isSaving" class="w-3.5 h-3.5 animate-spin" />
            <span>{{ isSaving ? 'Menyimpan...' : 'Simpan Pengaturan' }}</span>
          </button>
        </div>
      </div>

      <!-- Loading State -->
      <div v-if="isLoading" class="py-16 text-center text-xs text-brand-muted">
        <RefreshCw class="w-6 h-6 animate-spin mx-auto mb-2 text-brand-primary" />
        Memuat konfigurasi sistem...
      </div>

      <div v-else class="space-y-5">
        <!-- Live Preview Kop Surat Dokumen Resmi -->
        <div class="bg-brand-surface border border-brand-border rounded-lg overflow-hidden shadow-xs">
          <div class="p-3 border-b border-brand-border bg-brand-cream/40 flex items-center justify-between text-xs">
            <span class="font-bold text-brand-dark">Pratinjau Kop Surat Resmi (Kertas A4 / Dokumen Fisik)</span>
            <span class="text-[11px] text-brand-muted">Otomatis sinkron ke Kartu Ujian, Presensi & BAP</span>
          </div>

          <div class="p-5 bg-white">
            <div class="max-w-3xl mx-auto border border-stone-200 rounded p-6 bg-white shadow-2xs">
              <!-- Kop Surat Resmi -->
              <OfficialKopSurat :profile="form" :showPlaceholder="true" />

              <!-- Simulasi Titimangsa & TTD -->
              <div class="mt-6 flex justify-between text-[11px] font-sans">
                <div>
                  <span class="text-stone-400 text-[10px] block">Ketua Panitia Ujian:</span>
                  <div class="font-bold underline text-stone-800 mt-8">{{ form.exam_committee_name || '....................................' }}</div>
                  <div class="text-[10px] text-stone-600">NIP: {{ form.exam_committee_nip || '-' }}</div>
                </div>
                <div class="text-right">
                  <div class="text-stone-700">{{ form.city_sign || form.city || 'Kota' }}, {{ currentDateFormatted }}</div>
                  <span class="text-stone-400 text-[10px] block">Kepala Sekolah,</span>
                  <div class="font-bold underline text-stone-800 mt-8">{{ form.principal_name || '....................................' }}</div>
                  <div class="text-[10px] text-stone-600">NIP: {{ form.principal_nip || '-' }}</div>
                </div>
              </div>
            </div>

            <!-- Petunjuk Pengaturan Titimangsa & Pejabat -->
            <div class="max-w-3xl mx-auto mt-3 p-3 rounded bg-brand-cream/30 border border-brand-border text-[11px] text-brand-muted leading-relaxed">
              <strong>Keterangan Titimangsa & Pengesahan:</strong>
              Titimangsa kota (saat ini: <span class="font-bold text-brand-dark">{{ form.city_sign || form.city || 'Kota' }}</span>), nama Kepala Sekolah, NIP, serta Ketua Panitia Ujian dapat diubah pada tab <strong>2. Pejabat & Titimangsa Dokumen</strong> di bawah. Pada lembar ujian riil (Kartu Peserta, Daftar Hadir, dan BAP), tanggal akan otomatis disesuaikan dengan tanggal jadwal ujian bersangkutan.
            </div>
          </div>
        </div>

        <!-- Tab Navigasi Pengaturan (Tanpa Ikon) -->
        <div class="flex items-center gap-1 border-b border-brand-border text-xs font-semibold">
          <button
            type="button"
            @click="activeTab = 'school'"
            :class="[
              'px-4 py-2.5 border-b-2 transition-colors cursor-pointer',
              activeTab === 'school'
                ? 'border-brand-primary text-brand-dark bg-brand-surface'
                : 'border-transparent text-brand-muted hover:text-brand-dark hover:border-brand-border'
            ]"
          >
            1. Profil Satuan Pendidikan
          </button>

          <button
            type="button"
            @click="activeTab = 'officials'"
            :class="[
              'px-4 py-2.5 border-b-2 transition-colors cursor-pointer',
              activeTab === 'officials'
                ? 'border-brand-primary text-brand-dark bg-brand-surface'
                : 'border-transparent text-brand-muted hover:text-brand-dark hover:border-brand-border'
            ]"
          >
            2. Pejabat & Titimangsa Dokumen
          </button>

          <button
            type="button"
            @click="activeTab = 'app'"
            :class="[
              'px-4 py-2.5 border-b-2 transition-colors cursor-pointer',
              activeTab === 'app'
                ? 'border-brand-primary text-brand-dark bg-brand-surface'
                : 'border-transparent text-brand-muted hover:text-brand-dark hover:border-brand-border'
            ]"
          >
            3. Identitas Aplikasi LMS
          </button>
        </div>

        <!-- Form Tab 1: Profil Satuan Pendidikan -->
        <div v-if="activeTab === 'school'" class="bg-brand-surface border border-brand-border rounded-lg p-5 space-y-4 text-xs">
          <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div>
              <label class="block font-semibold text-brand-dark mb-1">
                Nama Sekolah / Instansi <span class="text-red-500">*</span>
              </label>
              <input
                type="text"
                v-model="form.school_name"
                placeholder="Contoh: SMP Negeri 1 Cibinong"
                class="w-full px-3 py-2 rounded border border-brand-border bg-white text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
              />
              <span class="text-[10px] text-brand-muted mt-1 block">Tampil pada baris utama kop surat dan identitas kartu peserta.</span>
            </div>

            <div>
              <label class="block font-semibold text-brand-dark mb-1">
                Lembaga Naungan / Dinas Pendidikan
              </label>
              <input
                type="text"
                v-model="form.parent_entity"
                placeholder="Contoh: PEMERINTAH KABUPATEN BOGOR - DINAS PENDIDIKAN"
                class="w-full px-3 py-2 rounded border border-brand-border bg-white text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
              />
              <span class="text-[10px] text-brand-muted mt-1 block">Tampil pada baris teratas kop surat dinas/yayasan.</span>
            </div>

            <div>
              <label class="block font-semibold text-brand-dark mb-1">
                Nomor Pokok Sekolah Nasional (NPSN)
              </label>
              <input
                type="text"
                v-model="form.npsn"
                placeholder="Contoh: 20201234"
                class="w-full px-3 py-2 rounded border border-brand-border bg-white text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
              />
            </div>

            <div>
              <label class="block font-semibold text-brand-dark mb-1">
                Status Akreditasi
              </label>
              <select
                v-model="form.accreditation"
                class="w-full px-3 py-2 rounded border border-brand-border bg-white text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none cursor-pointer"
              >
                <option value="A">A (Unggul / Sangat Baik)</option>
                <option value="B">B (Baik)</option>
                <option value="C">C (Cukup)</option>
                <option value="-">Belum Terakreditasi</option>
              </select>
            </div>
          </div>

          <!-- Bagian Alamat Lengkap -->
          <div class="pt-2 border-t border-brand-border/60">
            <h4 class="font-bold text-brand-dark mb-2">Alamat Lengkap Satuan Pendidikan</h4>
            <div class="grid grid-cols-1 md:grid-cols-3 gap-3">
              <div class="md:col-span-3">
                <label class="block font-medium text-brand-dark mb-1">Jalan & Nomor Bangunan</label>
                <input
                  type="text"
                  v-model="form.address"
                  placeholder="Contoh: Jl. Mayor Oking Jaya Atmaja No. 12"
                  class="w-full px-3 py-2 rounded border border-brand-border bg-white text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
                />
              </div>

              <div>
                <label class="block font-medium text-brand-dark mb-1">Kecamatan</label>
                <input
                  type="text"
                  v-model="form.subdistrict"
                  placeholder="Contoh: Kecamatan Cibinong"
                  class="w-full px-3 py-2 rounded border border-brand-border bg-white text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
                />
              </div>

              <div>
                <label class="block font-medium text-brand-dark mb-1">Kabupaten / Kota</label>
                <input
                  type="text"
                  v-model="form.city"
                  placeholder="Contoh: Kabupaten Bogor"
                  class="w-full px-3 py-2 rounded border border-brand-border bg-white text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
                />
                <span class="text-[10px] text-brand-muted mt-1 block">Kota instansi. Titimangsa surat khusus dapat diatur di tab Pejabat & Titimangsa.</span>
              </div>

              <div>
                <label class="block font-medium text-brand-dark mb-1">Provinsi & Kode Pos</label>
                <div class="flex gap-2">
                  <input
                    type="text"
                    v-model="form.province"
                    placeholder="Jawa Barat"
                    class="w-2/3 px-3 py-2 rounded border border-brand-border bg-white text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
                  />
                  <input
                    type="text"
                    v-model="form.postal_code"
                    placeholder="16911"
                    class="w-1/3 px-3 py-2 rounded border border-brand-border bg-white text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
                  />
                </div>
              </div>
            </div>
          </div>

          <!-- Bagian Kontak Resmi -->
          <div class="pt-2 border-t border-brand-border/60">
            <h4 class="font-bold text-brand-dark mb-2">Kontak & Saluran Resmi</h4>
            <div class="grid grid-cols-1 md:grid-cols-3 gap-3">
              <div>
                <label class="block font-medium text-brand-dark mb-1">Telepon / Fax</label>
                <input
                  type="text"
                  v-model="form.phone"
                  placeholder="(021) 8751234"
                  class="w-full px-3 py-2 rounded border border-brand-border bg-white text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
                />
              </div>
              <div>
                <label class="block font-medium text-brand-dark mb-1">Email Resmi</label>
                <input
                  type="email"
                  v-model="form.email"
                  placeholder="info@smpn1cibinong.sch.id"
                  class="w-full px-3 py-2 rounded border border-brand-border bg-white text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
                />
              </div>
              <div>
                <label class="block font-medium text-brand-dark mb-1">Website Resmi</label>
                <input
                  type="text"
                  v-model="form.website"
                  placeholder="https://smpn1cibinong.sch.id"
                  class="w-full px-3 py-2 rounded border border-brand-border bg-white text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
                />
              </div>
            </div>
          </div>

          <!-- Bagian Unggah Logo -->
          <div class="pt-2 border-t border-brand-border/60">
            <h4 class="font-bold text-brand-dark mb-2">Logo Resmi Sekolah / Instansi</h4>

            <div class="flex flex-col sm:flex-row items-start sm:items-center gap-4 p-4 border border-brand-border rounded-lg bg-brand-cream/20">
              <!-- Kotak Pratinjau Logo -->
              <div class="w-20 h-20 rounded-lg border-2 border-dashed border-stone-300 bg-white flex items-center justify-center p-1.5 relative overflow-hidden shrink-0 shadow-2xs">
                <img
                  v-if="form.logo_url"
                  :src="form.logo_url"
                  alt="Pratinjau Logo"
                  class="w-full h-full object-contain"
                  @error="form.logo_url = ''"
                />
                <span v-else class="text-[9px] text-stone-400 font-medium text-center leading-tight">Belum ada logo</span>
              </div>

              <!-- Kontrol Aksi Unggah -->
              <div class="flex-1 space-y-2">
                <div class="flex flex-wrap items-center gap-2">
                  <input
                    ref="fileInputRef"
                    type="file"
                    accept="image/png,image/jpeg,image/webp,image/gif,image/svg+xml"
                    class="hidden"
                    @change="handleLogoFileChange"
                  />
                  <button
                    type="button"
                    @click="triggerLogoUpload"
                    :disabled="isUploadingLogo"
                    class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-md bg-brand-primary text-white hover:bg-brand-primaryDark text-xs font-semibold shadow-xs transition-colors cursor-pointer disabled:opacity-50"
                  >
                    <RefreshCw v-if="isUploadingLogo" class="w-3.5 h-3.5 animate-spin" />
                    <span>{{ isUploadingLogo ? 'Mengunggah...' : (form.logo_url ? 'Ganti Berkas Logo' : 'Unggah Berkas Logo') }}</span>
                  </button>

                  <button
                    v-if="form.logo_url"
                    type="button"
                    @click="handleRemoveLogo"
                    class="px-3 py-1.5 rounded-md border border-red-200 text-red-600 hover:bg-red-50 text-xs font-medium transition-colors cursor-pointer"
                  >
                    Hapus Logo
                  </button>
                </div>

                <div class="text-[11px] text-brand-muted leading-tight">
                  Format yang didukung: <strong>PNG (disarankan transparan), JPG, WEBP, SVG</strong>. Ukuran maksimal <strong>5 MB</strong>.
                </div>

                <div v-if="form.logo_url" class="text-[10px] text-stone-500 font-mono truncate max-w-lg">
                  Tersimpan di: {{ form.logo_url }}
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Form Tab 2: Pejabat & Titimangsa Dokumen -->
        <div v-else-if="activeTab === 'officials'" class="bg-brand-surface border border-brand-border rounded-lg p-5 space-y-4 text-xs">
          <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <!-- Kepala Sekolah -->
            <div class="space-y-3 p-3.5 bg-brand-cream/30 border border-brand-border rounded-md">
              <h4 class="font-bold text-brand-dark">Kepala Satuan Pendidikan (Kepala Sekolah)</h4>
              <div>
                <label class="block font-medium text-brand-dark mb-1">Nama Lengkap & Gelar</label>
                <input
                  type="text"
                  v-model="form.principal_name"
                  placeholder="Drs. H. Ahmad Sudrajat, M.Pd."
                  class="w-full px-3 py-2 rounded border border-brand-border bg-white text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
                />
              </div>
              <div>
                <label class="block font-medium text-brand-dark mb-1">Nomor Induk Pegawai (NIP)</label>
                <input
                  type="text"
                  v-model="form.principal_nip"
                  placeholder="19750815 200003 1 002"
                  class="w-full px-3 py-2 rounded border border-brand-border bg-white text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
                />
                <span class="text-[10px] text-brand-muted mt-1 block">Dicetak di bawah tanda tangan pengesahan Kepala Sekolah pada Kartu Ujian.</span>
              </div>
            </div>

            <!-- Ketua Panitia Ujian -->
            <div class="space-y-3 p-3.5 bg-brand-cream/30 border border-brand-border rounded-md">
              <h4 class="font-bold text-brand-dark">Ketua Panitia Pelaksana Ujian</h4>
              <div>
                <label class="block font-medium text-brand-dark mb-1">Nama Lengkap & Gelar</label>
                <input
                  type="text"
                  v-model="form.exam_committee_name"
                  placeholder="Budi Santoso, S.Pd."
                  class="w-full px-3 py-2 rounded border border-brand-border bg-white text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
                />
              </div>
              <div>
                <label class="block font-medium text-brand-dark mb-1">Nomor Induk Pegawai (NIP)</label>
                <input
                  type="text"
                  v-model="form.exam_committee_nip"
                  placeholder="19820412 200801 1 015"
                  class="w-full px-3 py-2 rounded border border-brand-border bg-white text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
                />
                <span class="text-[10px] text-brand-muted mt-1 block">Dicetak di bawah tanda tangan pengesahan pada Berita Acara Ujian (BAP).</span>
              </div>
            </div>
          </div>

          <!-- Kota Titimangsa Dokumen -->
          <div class="pt-2 border-t border-brand-border/60">
            <div class="p-3.5 bg-brand-cream/30 border border-brand-border rounded-md">
              <label class="block font-semibold text-brand-dark mb-1">
                Kota Titimangsa Surat / Dokumen Fisik
              </label>
              <input
                type="text"
                v-model="form.city_sign"
                placeholder="Contoh: Cibinong, Bogor, atau Jakarta"
                class="w-full md:w-1/2 px-3 py-2 rounded border border-brand-border bg-white text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
              />
              <span class="text-[10px] text-brand-muted mt-1.5 block leading-normal">
                Nama kota yang dicetak sebelum tanggal pada dokumen fisik (contoh: <em>{{ form.city_sign || form.city || 'Kota' }}, {{ currentDateFormatted }}</em>). Isian ini otomatis diterapkan pada Kartu Peserta, Daftar Hadir, dan Berita Acara Ujian.
              </span>
            </div>
          </div>
        </div>

        <!-- Form Tab 3: Identitas Aplikasi LMS -->
        <div v-else-if="activeTab === 'app'" class="bg-brand-surface border border-brand-border rounded-lg p-5 space-y-4 text-xs">
          <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div>
              <label class="block font-semibold text-brand-dark mb-1">
                Nama Aplikasi LMS
              </label>
              <input
                type="text"
                v-model="form.app_name"
                placeholder="EduPlatform LMS"
                class="w-full px-3 py-2 rounded border border-brand-border bg-white text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
              />
              <span class="text-[10px] text-brand-muted mt-1 block">Tampil pada header antarmuka sistem dan title bar peramban.</span>
            </div>

            <div>
              <label class="block font-semibold text-brand-dark mb-1">
                Slogan / Deskripsi Singkat
              </label>
              <input
                type="text"
                v-model="form.app_slogan"
                placeholder="Sistem Pembelajaran & Ujian Berbasis Komputer"
                class="w-full px-3 py-2 rounded border border-brand-border bg-white text-brand-dark focus:ring-1 focus:ring-brand-primary focus:outline-none"
              />
              <span class="text-[10px] text-brand-muted mt-1 block">Tampil pada halaman login dan pengantar sistem.</span>
            </div>
          </div>
        </div>
      </div>
    </div>
  </AdminLayout>
</template>

import apiClient from './client'
import { optimizeImageToWebP } from '@/utils/imageOptimizer'

export const uploadApi = {
  /**
   * Mengunggah berkas gambar ke server (otomatis dikonversi ke WebP untuk efisiensi bandwidth)
   * @param {File|Blob} file Berkas gambar yang dipilih atau dari clipboard
   * @param {string} category Kategori subdirektori penyimpanan (default: 'questions')
   */
  async uploadImage(file, category = 'questions') {
    const optimizedFile = await optimizeImageToWebP(file)
    const formData = new FormData()
    formData.append('image', optimizedFile)
    return apiClient.post(`/uploads/images?category=${encodeURIComponent(category)}`, formData, {
      headers: {
        'Content-Type': 'multipart/form-data'
      }
    })
  },

  /**
   * Mengunggah berkas audio listening ke server (MP3, WAV, M4A, OGG, AAC)
   * @param {File|Blob} file Berkas audio
   */
  uploadAudio(file) {
    const formData = new FormData()
    formData.append('audio', file)
    return apiClient.post('/uploads/audio', formData, {
      headers: {
        'Content-Type': 'multipart/form-data'
      }
    })
  },

  /**
   * Menghapus berkas fisik yang tersimpan di direktori server
   * @param {string} url Path atau URL berkas (misal: /uploads/branding/img-xxx.png)
   */
  deleteFile(url) {
    return apiClient.delete(`/uploads/file?url=${encodeURIComponent(url)}`)
  }
}

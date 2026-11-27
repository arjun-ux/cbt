/**
 * Utilitas Optimasi Gambar Klien (Client-Side Image Optimizer)
 * Mengonversi gambar mentah (JPEG, PNG, dsb.) ke format WebP berkualitas tinggi
 * serta menyesuaikan resolusi maksimal agar hemat bandwidth hingga 85-95%.
 */

/**
 * Mengoptimalkan dan mengonversi berkas gambar ke format WebP sebelum diunggah ke server.
 * @param {File|Blob} file Berkas gambar asli dari input form atau clipboard
 * @param {Object} options Opsi penyesuaian dimensi dan kualitas kompresi
 * @param {number} [options.maxWidth=1400] Batas lebar maksimal dalam piksel
 * @param {number} [options.maxHeight=1400] Batas tinggi maksimal dalam piksel
 * @param {number} [options.quality=0.82] Kualitas kompresi WebP (0.1 - 1.0)
 * @returns {Promise<File|Blob>} Berkas gambar WebP terkompresi
 */
export async function optimizeImageToWebP(file, options = {}) {
  const {
    maxWidth = 1400,
    maxHeight = 1400,
    quality = 0.82
  } = options

  // Jika bukan berkas gambar atau objek tidak valid, kembalikan apa adanya
  if (!file || !(file instanceof Blob) || !file.type || !file.type.startsWith('image/')) {
    return file
  }

  // Berkas SVG (vektor) dan GIF (animasi/frame jamak) tetap dipertahankan format aslinya
  if (file.type === 'image/svg+xml' || file.type === 'image/gif') {
    return file
  }

  // Periksa apakah peramban mendukung HTML5 Canvas toBlob
  if (typeof document === 'undefined' || !document.createElement) {
    return file
  }

  return new Promise((resolve) => {
    const reader = new FileReader()

    reader.onerror = () => {
      console.warn('[ImageOptimizer] Gagal membaca berkas gambar, menggunakan berkas asli.')
      resolve(file)
    }

    reader.onload = (readerEvent) => {
      const img = new Image()

      img.onerror = () => {
        console.warn('[ImageOptimizer] Format gambar tidak dapat didekode oleh browser, menggunakan berkas asli.')
        resolve(file)
      }

      img.onload = () => {
        let width = img.naturalWidth || img.width
        let height = img.naturalHeight || img.height

        // Hitung penskalaan proporsional agar tidak melebihi maxWidth/maxHeight
        if (width > maxWidth || height > maxHeight) {
          const ratio = Math.min(maxWidth / width, maxHeight / height)
          width = Math.round(width * ratio)
          height = Math.round(height * ratio)
        }

        const canvas = document.createElement('canvas')
        canvas.width = width
        canvas.height = height

        const ctx = canvas.getContext('2d', { alpha: true })
        if (!ctx) {
          resolve(file)
          return
        }

        // Gambar ulang ke canvas dengan dimensi teroptimasi
        ctx.drawImage(img, 0, 0, width, height)

        canvas.toBlob(
          (blob) => {
            if (!blob) {
              resolve(file)
              return
            }

            // Ganti ekstensi nama berkas menjadi .webp
            const originalName = file.name || 'image.jpg'
            const baseName = originalName.replace(/\.[^/.]+$/, '')
            const webpFilename = `${baseName}.webp`

            const optimizedFile = new File([blob], webpFilename, {
              type: 'image/webp',
              lastModified: Date.now()
            })

            // Jika hasil konversi WebP lebih kecil atau berkas aslinya bukan WebP, gunakan hasil optimasi
            if (optimizedFile.size < file.size || file.type !== 'image/webp') {
              resolve(optimizedFile)
            } else {
              resolve(file)
            }
          },
          'image/webp',
          quality
        )
      }

      img.src = readerEvent.target.result
    }

    reader.readAsDataURL(file)
  })
}

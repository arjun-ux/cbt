package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"lms-backend/internal/models"
)

type UploadHandler struct {
	uploadDir string
}

func NewUploadHandler(uploadDir string) *UploadHandler {
	return &UploadHandler{
		uploadDir: uploadDir,
	}
}

// UploadImage menangani pengunggahan berkas gambar (JPG, PNG, WEBP, GIF, SVG) hingga batas maksimal 5 MB
func (h *UploadHandler) UploadImage(w http.ResponseWriter, r *http.Request) {
	// Batasi pembacaan memori multipart form hingga 10 MB
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Ukuran form request terlalu besar atau format tidak valid", err.Error())
		return
	}

	// Cari file dari form key 'image' atau 'file'
	file, header, err := r.FormFile("image")
	if err != nil {
		file, header, err = r.FormFile("file")
		if err != nil {
			models.RespondError(w, http.StatusBadRequest, "Berkas gambar tidak ditemukan pada form input ('image' atau 'file')", nil)
			return
		}
	}
	defer file.Close()

	// 1. Validasi Batas Ukuran Berkas (Maksimal 5 MB)
	const maxFileSize = 5 * 1024 * 1024 // 5 MB
	if header.Size > maxFileSize {
		models.RespondError(w, http.StatusBadRequest, "Ukuran berkas melebihi batas maksimal 5 MB", nil)
		return
	}

	// 2. Validasi Ekstensi Berkas
	ext := strings.ToLower(filepath.Ext(header.Filename))
	allowedExtensions := map[string]bool{
		".jpg":  true,
		".jpeg": true,
		".png":  true,
		".webp": true,
		".gif":  true,
		".svg":  true,
	}

	if !allowedExtensions[ext] {
		models.RespondError(w, http.StatusBadRequest, "Format berkas tidak didukung. Format yang didukung: JPG, PNG, WEBP, GIF, SVG", nil)
		return
	}

	// 3. Validasi Konten MIME Type melalui pembacaan 512 byte pertama
	buf := make([]byte, 512)
	n, readErr := file.Read(buf)
	if readErr != nil && readErr != io.EOF {
		models.RespondError(w, http.StatusBadRequest, "Gagal membaca berkas gambar yang diunggah", readErr.Error())
		return
	}

	detectedMime := http.DetectContentType(buf[:n])
	// Kembalikan pointer pembacaan ke awal berkas
	if seeker, ok := file.(io.Seeker); ok {
		_, _ = seeker.Seek(0, io.SeekStart)
	}

	isSvg := ext == ".svg" && (strings.Contains(detectedMime, "xml") || strings.Contains(detectedMime, "svg") || strings.Contains(detectedMime, "text/plain"))
	isImage := strings.HasPrefix(detectedMime, "image/") || isSvg

	if !isImage {
		models.RespondError(w, http.StatusBadRequest, "Isi berkas bukan merupakan gambar yang valid", nil)
		return
	}

	// 4. Tentukan Subdirektori Sasaran (default: 'lessons')
	category := r.URL.Query().Get("category")
	allowedCategories := map[string]bool{
		"lessons":     true,
		"questions":   true,
		"assignments": true,
		"branding":    true,
		"school":      true,
	}
	if !allowedCategories[category] {
		category = "lessons"
	}

	targetDir := filepath.Join(h.uploadDir, category)
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal menyiapkan direktori penyimpanan berkas di server", err.Error())
		return
	}

	// 5. Buat Nama Berkas Unik berbasis UUID
	newFilename := fmt.Sprintf("img-%s%s", uuid.New().String(), ext)
	destPath := filepath.Join(targetDir, newFilename)

	// 6. Tulis Berkas ke Disk
	destFile, err := os.Create(destPath)
	if err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal membuat berkas penyimpanan di server", err.Error())
		return
	}
	defer destFile.Close()

	if _, err := io.Copy(destFile, file); err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal menyimpan berkas ke media penyimpanan server", err.Error())
		return
	}

	// 7. Berikan Response Sukses dengan URL Berkas
	publicURL := fmt.Sprintf("/uploads/%s/%s", category, newFilename)
	models.RespondCreated(w, "Gambar berhasil diunggah", map[string]interface{}{
		"url":           publicURL,
		"filename":      newFilename,
		"original_name": header.Filename,
		"size":          header.Size,
		"mime_type":     detectedMime,
	})
}

// UploadAudio menangani pengunggahan berkas audio (MP3, WAV, M4A, OGG, AAC) hingga batas maksimal 15 MB
func (h *UploadHandler) UploadAudio(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(15 << 20); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Ukuran form request audio terlalu besar atau format tidak valid", err.Error())
		return
	}

	file, header, err := r.FormFile("audio")
	if err != nil {
		file, header, err = r.FormFile("file")
		if err != nil {
			models.RespondError(w, http.StatusBadRequest, "Berkas audio tidak ditemukan pada form input ('audio' atau 'file')", nil)
			return
		}
	}
	defer file.Close()

	const maxFileSize = 15 * 1024 * 1024 // 15 MB
	if header.Size > maxFileSize {
		models.RespondError(w, http.StatusBadRequest, "Ukuran berkas audio melebihi batas maksimal 15 MB", nil)
		return
	}

	ext := strings.ToLower(filepath.Ext(header.Filename))
	allowedExtensions := map[string]bool{
		".mp3": true,
		".wav": true,
		".m4a": true,
		".ogg": true,
		".aac": true,
	}

	if !allowedExtensions[ext] {
		models.RespondError(w, http.StatusBadRequest, "Format audio tidak didukung. Format yang didukung: MP3, WAV, M4A, OGG, AAC", nil)
		return
	}

	targetDir := filepath.Join(h.uploadDir, "audio")
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal menyiapkan direktori penyimpanan audio di server", err.Error())
		return
	}

	newFilename := fmt.Sprintf("audio-%s%s", uuid.New().String(), ext)
	destPath := filepath.Join(targetDir, newFilename)

	destFile, err := os.Create(destPath)
	if err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal membuat berkas penyimpanan di server", err.Error())
		return
	}
	defer destFile.Close()

	if _, err := io.Copy(destFile, file); err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal menyimpan berkas audio", err.Error())
		return
	}

	publicURL := fmt.Sprintf("/uploads/audio/%s", newFilename)
	models.RespondCreated(w, "Audio berhasil diunggah", map[string]interface{}{
		"url":           publicURL,
		"filename":      newFilename,
		"original_name": header.Filename,
		"size":          header.Size,
	})
}

// DeleteFile menghapus berkas fisik yang tersimpan di direktori uploads
func (h *UploadHandler) DeleteFile(w http.ResponseWriter, r *http.Request) {
	fileURL := r.URL.Query().Get("url")
	if fileURL == "" {
		var body struct {
			URL string `json:"url"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		fileURL = body.URL
	}

	if fileURL == "" {
		models.RespondError(w, http.StatusBadRequest, "Parameter 'url' berkas wajib disertakan", nil)
		return
	}

	if !strings.HasPrefix(fileURL, "/uploads/") {
		models.RespondError(w, http.StatusBadRequest, "URL berkas tidak valid", nil)
		return
	}

	relPath := strings.TrimPrefix(fileURL, "/uploads/")
	cleanRelPath := filepath.Clean(relPath)
	if strings.HasPrefix(cleanRelPath, "..") || strings.Contains(cleanRelPath, "\\..") {
		models.RespondError(w, http.StatusBadRequest, "Path berkas tidak diizinkan", nil)
		return
	}

	fullPath := filepath.Join(h.uploadDir, cleanRelPath)
	if err := os.Remove(fullPath); err != nil {
		if os.IsNotExist(err) {
			models.RespondSuccess(w, "Berkas sudah tidak ada di server", nil)
			return
		}
		models.RespondError(w, http.StatusInternalServerError, "Gagal menghapus berkas fisik di server", err.Error())
		return
	}

	models.RespondSuccess(w, "Berkas fisik berhasil dihapus dari server", nil)
}

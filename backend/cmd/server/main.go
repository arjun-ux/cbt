package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"cbt-backend/internal/config"
	"cbt-backend/internal/database"
	"cbt-backend/internal/handler"
	"cbt-backend/internal/middleware"
	"cbt-backend/internal/models"
	"cbt-backend/internal/repository"
	"cbt-backend/internal/service"
)

func main() {
	log.Println("==================================================")
	log.Println("  Inisialisasi Backend CBT Exam Center (Golang)   ")
	log.Println("==================================================")

	// 1. Muat Konfigurasi
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("[FATAL] Gagal memuat konfigurasi: %v", err)
	}

	// 2. Hubungkan ke Basis Data SQLite (Mode WAL, Dual-Pool)
	db, err := database.NewSQLiteDB(cfg.DBPath)
	if err != nil {
		log.Fatalf("[FATAL] Gagal menghubungkan ke SQLite: %v", err)
	}
	defer db.Close()

	// 3. Inisialisasi Layer Repository, Service, dan Handler
	userRepo := repository.NewUserRepository(db)
	authService := service.NewAuthService(userRepo, cfg)
	loginLimiter := middleware.NewLoginLimiter(cfg.LoginMaxPerIP, cfg.LoginMaxPerUser, cfg.LoginRateWindow)
	authHandler := handler.NewAuthHandler(authService, loginLimiter)

	userService := service.NewUserService(userRepo, cfg)
	userHandler := handler.NewUserHandler(userService)

	academicRepo := repository.NewAcademicRepository(db)
	academicService := service.NewAcademicService(academicRepo)
	academicHandler := handler.NewAcademicHandler(academicService)

	dashboardRepo := repository.NewDashboardRepository(db)
	dashboardService := service.NewDashboardService(dashboardRepo)
	dashboardHandler := handler.NewDashboardHandler(dashboardService)

	// Cari direktori root proyek untuk aset dan unggahan
	var projectRoot string
	if _, err := os.Stat("frontend"); err == nil {
		projectRoot, _ = filepath.Abs(".")
	} else if _, err := os.Stat(filepath.Join("..", "frontend")); err == nil {
		projectRoot, _ = filepath.Abs("..")
	} else if _, err := os.Stat("uploads"); err == nil {
		projectRoot, _ = filepath.Abs(".")
	} else if _, err := os.Stat(filepath.Join("..", "uploads")); err == nil {
		projectRoot, _ = filepath.Abs("..")
	} else {
		projectRoot, _ = filepath.Abs("..")
	}

	uploadsDir := filepath.Join(projectRoot, "uploads")
	for _, sub := range []string{"questions", "audio", "branding"} {
		if err := os.MkdirAll(filepath.Join(uploadsDir, sub), 0755); err != nil {
			log.Printf("[WARNING] Gagal membuat direktori uploads/%s: %v", sub, err)
		}
	}

	uploadHandler := handler.NewUploadHandler(uploadsDir)

	assessmentRepo := repository.NewAssessmentRepository(db, uploadsDir)
	assessmentService := service.NewAssessmentService(assessmentRepo)
	assessmentHandler := handler.NewAssessmentHandler(assessmentService)

	examCenterRepo := repository.NewExamCenterRepository(db)
	examCenterService := service.NewExamCenterService(examCenterRepo)
	examCenterHandler := handler.NewExamCenterHandler(examCenterService)

	// Lakukan evaluasi awal & jadwalkan background ticker setiap 30 detik untuk menutup otomatis ruangan & jadwal yang sesi waktunya telah berakhir
	_ = examCenterRepo.AutoCloseExpiredSchedulesAndRooms(context.Background())
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			_ = examCenterRepo.AutoCloseExpiredSchedulesAndRooms(context.Background())
		}
	}()

	systemSettingsRepo := repository.NewSystemSettingsRepository(db, uploadsDir)
	systemSettingsService := service.NewSystemSettingsService(systemSettingsRepo)
	systemSettingsHandler := handler.NewSystemSettingsHandler(systemSettingsService)

	// 4. Setup Router HTTP menggunakan Chi
	r := chi.NewRouter()

	// Middlewares Bawaan
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(chimw.Timeout(60 * time.Second))

	// CORS Configuration.
	// Frontend disajikan same-origin lewat nginx (produksi) atau Vite proxy
	// (development), sehingga daftar origin boleh kosong. Origin ditambahkan
	// hanya bila frontend benar-benar di-host di domain lain.
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   cfg.CORSAllowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	// Health Check Endpoint
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		models.RespondSuccess(w, "CBT Exam Center API Server beroperasi secara normal", map[string]interface{}{
			"status":    "UP",
			"timestamp": time.Now().UTC(),
			"version":   "2.0.0",
			"database":  "SQLite 3 WAL Dual-Pool (Connected)",
		})
	})

	// Rute API v1
	r.Route("/api/v1", func(r chi.Router) {
		// Rute Autentikasi Publik
		r.Route("/auth", func(r chi.Router) {
			r.Post("/login", authHandler.Login)

			// Rute Autentikasi Terproteksi (Memerlukan Token JWT)
			r.Group(func(r chi.Router) {
				r.Use(middleware.AuthMiddleware(cfg))
				r.Get("/me", authHandler.GetMe)
				r.Post("/logout", authHandler.Logout)
				r.Put("/password", authHandler.ChangePassword)
			})
		})

		// Rute Manajemen Pengguna (Terproteksi RBAC)
		r.Route("/users", func(r chi.Router) {
			r.Use(middleware.AuthMiddleware(cfg))

			// Aksi massal pengguna (Batch Actions)
			r.With(middleware.RequirePermission("users.delete")).Post("/batch-delete", userHandler.BatchDeleteUsers)
			r.With(middleware.RequirePermission("users.edit")).Post("/batch-status", userHandler.BatchUpdateUserStatus)

			// Impor massal CSV (Bulk Import)
			r.With(middleware.RequirePermission("users.create")).Post("/import/validate", userHandler.ValidateImport)
			r.With(middleware.RequirePermission("users.create")).Post("/import/execute", userHandler.ExecuteImport)
			r.With(middleware.RequirePermission("users.create")).Get("/import/template", userHandler.DownloadTemplate)

			// Melihat daftar pengguna & detail pengguna
			r.With(middleware.RequirePermission("users.view")).Get("/", userHandler.ListUsers)
			r.With(middleware.RequirePermission("users.view")).Get("/{id}", userHandler.GetUser)

			// Membuat pengguna baru (Admin, Guru, Siswa)
			r.With(middleware.RequirePermission("users.create")).Post("/", userHandler.CreateUser)

			// Mengedit data pengguna
			r.With(middleware.RequirePermission("users.edit")).Put("/{id}", userHandler.UpdateUser)

			// Menonaktifkan akun pengguna
			r.With(middleware.RequirePermission("users.delete")).Delete("/{id}", userHandler.DeleteUser)
		})

		// Rute Struktur Akademik (Terproteksi RBAC)
		r.Route("/academic", func(r chi.Router) {
			r.Use(middleware.AuthMiddleware(cfg))

			// Tahun Ajaran & Semester
			r.With(middleware.RequirePermission("academic.view")).Get("/years", academicHandler.GetAcademicYears)
			r.With(middleware.RequirePermission("academic.manage")).Post("/years", academicHandler.CreateAcademicYear)
			r.With(middleware.RequirePermission("academic.manage")).Put("/years/{id}/activate", academicHandler.SetActiveAcademicYear)
			r.With(middleware.RequirePermission("academic.manage")).Put("/semesters/{id}/activate", academicHandler.SetActiveSemester)

			// Rombongan Belajar (Classes)
			r.With(middleware.RequirePermission("academic.view")).Get("/classes", academicHandler.GetClasses)
			r.With(middleware.RequirePermission("academic.view")).Get("/classes/{id}", academicHandler.GetClass)
			r.With(middleware.RequirePermission("academic.manage")).Post("/classes", academicHandler.CreateClass)
			r.With(middleware.RequirePermission("academic.manage")).Put("/classes/{id}", academicHandler.UpdateClass)
			r.With(middleware.RequirePermission("academic.manage")).Delete("/classes/{id}", academicHandler.DeleteClass)
			r.With(middleware.RequirePermission("academic.view")).Get("/teachers", academicHandler.GetTeachers)

			// Siswa dalam Rombel
			r.With(middleware.RequirePermission("academic.view")).Get("/classes/{id}/students", academicHandler.GetClassStudents)
			r.With(middleware.RequirePermission("academic.view")).Get("/classes/{id}/available-students", academicHandler.GetAvailableStudents)
			r.With(middleware.RequirePermission("academic.manage")).Post("/classes/{id}/students", academicHandler.EnrollStudents)
			r.With(middleware.RequirePermission("academic.manage")).Delete("/classes/{id}/students/{student_id}", academicHandler.RemoveStudentFromClass)

			// Mata Pelajaran (Subjects)
			r.With(middleware.RequirePermission("academic.view")).Get("/subjects", academicHandler.GetSubjects)
			r.With(middleware.RequirePermission("academic.manage")).Post("/subjects", academicHandler.CreateSubject)
			r.With(middleware.RequirePermission("academic.manage")).Put("/subjects/{id}", academicHandler.UpdateSubject)
			r.With(middleware.RequirePermission("academic.manage")).Delete("/subjects/{id}", academicHandler.DeleteSubject)
		})

		// Rute Dasbor (Terproteksi RBAC)
		r.Route("/dashboard", func(r chi.Router) {
			r.Use(middleware.AuthMiddleware(cfg))
			r.With(middleware.RequirePermission("academic.view")).Get("/admin", dashboardHandler.GetAdminStats)
			r.With(middleware.RequireRole("teacher", "super_admin")).Get("/teacher", dashboardHandler.GetTeacherStats)
			r.With(middleware.RequireRole("student", "super_admin")).Get("/student", dashboardHandler.GetStudentStats)
		})

		// Rute Bank Soal & Butir Pertanyaan (Terproteksi RBAC)
		r.Route("/question-banks", func(r chi.Router) {
			r.Use(middleware.AuthMiddleware(cfg))
			r.With(middleware.RequirePermission("question_banks.view")).Get("/", assessmentHandler.ListQuestionBanks)
			r.With(middleware.RequirePermission("question_banks.view")).Get("/import-template", assessmentHandler.DownloadQuestionImportTemplate)
			r.With(middleware.RequirePermission("question_banks.view")).Get("/{id}", assessmentHandler.GetQuestionBank)
			r.With(middleware.RequireRole("super_admin", "academic_admin")).Post("/", assessmentHandler.CreateQuestionBank)
			r.With(middleware.RequireRole("super_admin", "academic_admin")).Put("/{id}", assessmentHandler.UpdateQuestionBank)
			r.With(middleware.RequireRole("super_admin", "academic_admin")).Patch("/{id}/status", assessmentHandler.UpdateQuestionBankStatus)
			r.With(middleware.RequireRole("super_admin", "academic_admin")).Delete("/{id}", assessmentHandler.DeleteQuestionBank)

			// Impor & Ekspor Butir Soal Word DOCX
			r.With(middleware.RequirePermission("question_banks.manage")).Post("/{id}/import/validate", assessmentHandler.ValidateQuestionImport)
			r.With(middleware.RequirePermission("question_banks.manage")).Post("/{id}/import/execute", assessmentHandler.ExecuteQuestionImport)
			r.With(middleware.RequirePermission("question_banks.view")).Get("/{id}/export", assessmentHandler.ExportQuestionBank)

			// Butir Soal di Bank Soal
			r.With(middleware.RequirePermission("question_banks.manage")).Post("/{bankId}/questions", assessmentHandler.CreateQuestion)
		})

		r.Route("/questions", func(r chi.Router) {
			r.Use(middleware.AuthMiddleware(cfg))
			r.With(middleware.RequirePermission("question_banks.view")).Get("/{id}", assessmentHandler.GetQuestion)
			r.With(middleware.RequirePermission("question_banks.manage")).Put("/{id}", assessmentHandler.UpdateQuestion)
			r.With(middleware.RequirePermission("question_banks.manage")).Delete("/{id}", assessmentHandler.DeleteQuestion)
		})

		// Rute Upload Berkas & Media (Terproteksi Otentikasi)
		r.Route("/uploads", func(r chi.Router) {
			r.Use(middleware.AuthMiddleware(cfg))
			r.Post("/images", uploadHandler.UploadImage)
			r.Post("/audio", uploadHandler.UploadAudio)
			r.Delete("/file", uploadHandler.DeleteFile)
		})

		// Rute Pusat Ujian Sekolah 2.0 (School Exam Center 2.0)
		r.Route("/exam-center", func(r chi.Router) {
			r.Use(middleware.AuthMiddleware(cfg))

			// Master Ruang Ujian (Exam Rooms)
			r.With(middleware.RequireRole("super_admin", "academic_admin", "teacher")).Get("/rooms", examCenterHandler.ListRooms)
			r.With(middleware.RequireRole("super_admin", "academic_admin")).Post("/rooms", examCenterHandler.CreateRoom)
			r.With(middleware.RequireRole("super_admin", "academic_admin")).Put("/rooms/{id}", examCenterHandler.UpdateRoom)
			r.With(middleware.RequireRole("super_admin", "academic_admin")).Delete("/rooms/{id}", examCenterHandler.DeleteRoom)

			// Master Sesi Waktu Ujian (Exam Sessions)
			r.With(middleware.RequireRole("super_admin", "academic_admin", "teacher")).Get("/sessions", examCenterHandler.ListSessions)
			r.With(middleware.RequireRole("super_admin", "academic_admin")).Post("/sessions", examCenterHandler.CreateSession)
			r.With(middleware.RequireRole("super_admin", "academic_admin")).Put("/sessions/{id}", examCenterHandler.UpdateSession)
			r.With(middleware.RequireRole("super_admin", "academic_admin")).Delete("/sessions/{id}", examCenterHandler.DeleteSession)

			// Induk Kegiatan Ujian Sekolah (Exam Events)
			r.With(middleware.RequireRole("super_admin", "academic_admin", "teacher")).Get("/events", examCenterHandler.ListEvents)
			r.With(middleware.RequireRole("super_admin", "academic_admin", "teacher")).Get("/events/{id}", examCenterHandler.GetEventDetail)
			r.With(middleware.RequireRole("super_admin", "academic_admin")).Post("/events", examCenterHandler.CreateEvent)
			r.With(middleware.RequireRole("super_admin", "academic_admin")).Put("/events/{id}", examCenterHandler.UpdateEvent)
			r.With(middleware.RequireRole("super_admin", "academic_admin")).Delete("/events/{id}", examCenterHandler.DeleteEvent)

			// Plotting & Alokasi Meja Peserta Event
			r.With(middleware.RequireRole("super_admin", "academic_admin", "teacher")).Get("/events/{id}/allocations", examCenterHandler.ListEventAllocations)
			r.With(middleware.RequireRole("super_admin", "academic_admin")).Delete("/events/{id}/allocations", examCenterHandler.ClearEventAllocations)
			r.With(middleware.RequireRole("super_admin", "academic_admin", "teacher")).Get("/events/{id}/unallocated-students", examCenterHandler.GetUnallocatedStudents)
			r.With(middleware.RequireRole("super_admin", "academic_admin")).Post("/events/{id}/allocations/manual", examCenterHandler.ManualAllocateStudents)
			r.With(middleware.RequireRole("super_admin", "academic_admin")).Put("/events/{id}/allocations/{allocationId}", examCenterHandler.UpdateStudentAllocation)
			r.With(middleware.RequireRole("super_admin", "academic_admin")).Delete("/events/{id}/allocations/{allocationId}", examCenterHandler.DeleteStudentAllocation)

			// Jadwal Mata Pelajaran (Exam Schedules)
			r.With(middleware.RequireRole("super_admin", "academic_admin", "teacher")).Get("/schedules", examCenterHandler.ListAllSchedules)
			r.With(middleware.RequireRole("super_admin", "academic_admin")).Post("/schedules", examCenterHandler.CreateSchedule)
			r.With(middleware.RequireRole("super_admin", "academic_admin", "teacher")).Get("/events/{id}/schedules", examCenterHandler.ListSchedules)
			r.With(middleware.RequireRole("super_admin", "academic_admin")).Post("/events/{id}/schedules", examCenterHandler.CreateSchedule)
			r.With(middleware.RequireRole("super_admin", "academic_admin")).Put("/schedules/{scheduleId}", examCenterHandler.UpdateSchedule)
			r.With(middleware.RequireRole("super_admin", "academic_admin")).Post("/schedules/{scheduleId}/complete", examCenterHandler.CompleteSchedule)
			r.With(middleware.RequireRole("super_admin", "academic_admin")).Delete("/schedules/{scheduleId}", examCenterHandler.DeleteSchedule)

			// Kontrol Ruangan, Pengawas & Token per Jadwal Mapel
			r.With(middleware.RequireRole("super_admin", "academic_admin", "teacher")).Get("/events/{id}/schedule-rooms", examCenterHandler.ListEventScheduleRooms)
			r.With(middleware.RequireRole("super_admin", "academic_admin", "teacher")).Get("/schedules/{scheduleId}/rooms", examCenterHandler.ListScheduleRooms)
			r.With(middleware.RequireRole("super_admin", "academic_admin")).Post("/schedules/{scheduleId}/proctors", examCenterHandler.AssignProctor)
			r.With(middleware.RequireRole("super_admin", "academic_admin")).Put("/schedule-rooms/{scheduleRoomId}/proctor", examCenterHandler.UpdateScheduleRoomProctor)
			r.With(middleware.RequireRole("super_admin", "academic_admin")).Post("/schedule-rooms/batch-proctors", examCenterHandler.BatchAssignProctors)
			r.With(middleware.RequireRole("super_admin", "academic_admin", "teacher")).Post("/schedule-rooms/{scheduleRoomId}/release-token", examCenterHandler.ReleaseRoomToken)

			// Konsol Pengawas Ruang (Proctor Console di Portal Guru)
			r.With(middleware.RequireRole("super_admin", "academic_admin", "teacher")).Get("/proctor/assignments", examCenterHandler.ListTeacherProctorAssignments)
			r.With(middleware.RequireRole("super_admin", "academic_admin", "teacher")).Get("/proctor/console/{scheduleRoomId}", examCenterHandler.GetProctorConsoleData)
			r.With(middleware.RequireRole("super_admin", "academic_admin", "teacher")).Put("/proctor/attempts/{attemptId}/attendance", examCenterHandler.UpdateStudentAttendance)
			r.With(middleware.RequireRole("super_admin", "academic_admin", "teacher")).Post("/proctor/attempts/{attemptId}/reset", examCenterHandler.ProctorResetAction)
			r.With(middleware.RequireRole("super_admin", "academic_admin", "teacher")).Post("/proctor/attempts/bulk-unlock", examCenterHandler.BulkProctorUnlock)
			r.With(middleware.RequireRole("super_admin", "academic_admin", "teacher")).Post("/proctor/console/{scheduleRoomId}/submit-bap", examCenterHandler.SubmitBAP)

			// Portal Siswa: Ujian Aktif & Masuk Token
			r.With(middleware.RequireRole("super_admin", "student")).Get("/student/active-exams", examCenterHandler.GetStudentActiveExams)
			r.With(middleware.RequireRole("super_admin", "student")).Post("/student/schedules/{scheduleId}/enter", examCenterHandler.VerifyStudentEntranceToken)

			// Workspace Lembar Pengerjaan Ujian Siswa (CBT Student Workspace)
			r.With(middleware.RequireRole("super_admin", "student")).Get("/student/attempts/{attemptId}/sheet", examCenterHandler.GetStudentExamSheet)
			r.With(middleware.RequireRole("super_admin", "student")).Post("/student/attempts/{attemptId}/sync-batch", examCenterHandler.SyncStudentAnswersBatch)
			r.With(middleware.RequireRole("super_admin", "student")).Post("/student/attempts/{attemptId}/finish", examCenterHandler.FinishStudentExam)
			r.With(middleware.RequireRole("super_admin", "student")).Post("/student/attempts/{attemptId}/lock-violation", examCenterHandler.ReportStudentViolationLock)

			// Print Studio (Dokumen Cetak Siap Pakai)
			r.With(middleware.RequireRole("super_admin", "academic_admin")).Get("/events/{id}/print/cards", examCenterHandler.GetPrintCards)
			r.With(middleware.RequireRole("super_admin", "academic_admin")).Get("/events/{id}/print/labels", examCenterHandler.GetPrintLabels)
			r.With(middleware.RequireRole("super_admin", "academic_admin", "teacher")).Get("/schedules/{scheduleId}/print/attendance", examCenterHandler.GetPrintAttendance)
			r.With(middleware.RequireRole("super_admin", "academic_admin", "teacher")).Get("/schedules/{scheduleId}/print/bap", examCenterHandler.GetPrintBAP)

			// Penilaian & Koreksi Ujian (Exam Grading & Essay Assessment)
			r.With(middleware.RequireRole("super_admin", "academic_admin", "teacher")).Get("/grading/schedules/{scheduleId}/students", examCenterHandler.GetGradingStudents)
			r.With(middleware.RequireRole("super_admin", "academic_admin", "teacher")).Get("/grading/attempts/{attemptId}/essay-detail", examCenterHandler.GetStudentEssayDetail)
			r.With(middleware.RequireRole("super_admin", "academic_admin", "teacher")).Get("/grading/attempts/{attemptId}/mc-detail", examCenterHandler.GetStudentEssayDetail)
			r.With(middleware.RequireRole("super_admin", "academic_admin", "teacher")).Put("/grading/attempts/{attemptId}/essay-grade", examCenterHandler.SaveStudentEssayGrade)
			r.With(middleware.RequireRole("super_admin", "academic_admin", "teacher")).Post("/grading/schedules/{scheduleId}/recap-grades", examCenterHandler.RecapScheduleGrades)

			// Monitoring Ujian Admin (Command Center)
			r.With(middleware.RequireRole("super_admin", "academic_admin")).Get("/events/{eventId}/monitoring", examCenterHandler.GetEventMonitoring)
			r.With(middleware.RequireRole("super_admin", "academic_admin")).Post("/events/{eventId}/release-all-tokens", examCenterHandler.ReleaseAllEventTokens)
			r.With(middleware.RequireRole("super_admin", "academic_admin")).Get("/schedules/{scheduleId}/monitoring", examCenterHandler.GetScheduleMonitoring)
			r.With(middleware.RequireRole("super_admin", "academic_admin")).Post("/schedules/{scheduleId}/release-all-tokens", examCenterHandler.ReleaseAllScheduleTokens)
		})

		// Rute Pengaturan Sistem & Profil Sekolah (System Settings)
		r.Route("/settings", func(r chi.Router) {
			r.Get("/", systemSettingsHandler.GetSettings)

			r.Group(func(r chi.Router) {
				r.Use(middleware.AuthMiddleware(cfg))
				r.With(middleware.RequireRole("super_admin")).Put("/", systemSettingsHandler.UpdateSettings)
			})
		})
	})

	// Static File Server (Menyajikan template, aset visual, dan unggahan berkas)
	templatesDir := filepath.Join(projectRoot, "templates")
	assetsDir := filepath.Join(projectRoot, "assets")

	if _, err := os.Stat(templatesDir); err == nil {
		fileServer(r, "/templates", http.Dir(templatesDir))
		log.Printf("[STATIC] Menyajikan templates dari: %s", templatesDir)
	}

	if _, err := os.Stat(assetsDir); err == nil {
		fileServer(r, "/assets", http.Dir(assetsDir))
		log.Printf("[STATIC] Menyajikan assets dari: %s", assetsDir)
	}

	if _, err := os.Stat(uploadsDir); err == nil {
		fileServer(r, "/uploads", http.Dir(uploadsDir))
		log.Printf("[STATIC] Menyajikan uploads dari: %s", uploadsDir)
	}

	// Root URL handler
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"online","message":"CBT Exam Center Backend API Active"}`))
	})

	// 5. Jalankan Server HTTP
	serverAddr := fmt.Sprintf(":%s", cfg.AppPort)
	server := &http.Server{
		Addr:         serverAddr,
		Handler:      r,
		ReadTimeout:  60 * time.Second,
		WriteTimeout: 120 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	go func() {
		log.Printf("[SERVER] CBT Server aktif berjalan di http://localhost%s", serverAddr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("[FATAL] Server HTTP berhenti karena error: %v", err)
		}
	}()

	// 6. Graceful Shutdown Listener
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("\n[SERVER] Memulai proses mematikan server secara graceful...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Printf("[ERROR] Kegagalan saat shutdown server: %v", err)
	}
	log.Println("[SERVER] CBT Server berhasil dimatikan dengan aman.")
}

func fileServer(r chi.Router, path string, root http.FileSystem) {
	if path != "/" && path[len(path)-1] != '/' {
		r.Get(path, http.RedirectHandler(path+"/", http.StatusMovedPermanently).ServeHTTP)
		path += "/"
	}
	path += "*"

	r.Get(path, func(w http.ResponseWriter, r *http.Request) {
		rctx := chi.RouteContext(r.Context())
		pathPrefix := rctx.RoutePattern()
		if len(pathPrefix) > 1 && pathPrefix[len(pathPrefix)-1] == '*' {
			pathPrefix = pathPrefix[:len(pathPrefix)-1]
		}

		if strings.HasPrefix(pathPrefix, "/uploads") || strings.HasPrefix(pathPrefix, "/assets") {
			w.Header().Set("Cache-Control", "public, max-age=86400, immutable")
		} else {
			w.Header().Set("Cache-Control", "public, max-age=3600")
		}

		fs := http.StripPrefix(pathPrefix, http.FileServer(root))
		fs.ServeHTTP(w, r)
	})
}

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

	"lms-backend/internal/config"
	"lms-backend/internal/database"
	"lms-backend/internal/handler"
	"lms-backend/internal/middleware"
	"lms-backend/internal/models"
	"lms-backend/internal/repository"
	"lms-backend/internal/service"
)

func main() {
	log.Println("==================================================")
	log.Println("    Inisialisasi Backend Server LMS (Golang)      ")
	log.Println("==================================================")

	// 1. Muat Konfigurasi
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("[FATAL] Gagal memuat konfigurasi: %v", err)
	}

	// 2. Hubungkan ke Basis Data PostgreSQL
	db, err := database.NewPostgresPool(cfg)
	if err != nil {
		log.Fatalf("[FATAL] Gagal menghubungkan ke PostgreSQL: %v", err)
	}
	defer db.Close()

	// 3. Inisialisasi Layer Repository, Service, dan Handler
	userRepo := repository.NewUserRepository(db)
	authService := service.NewAuthService(userRepo, cfg)
	authHandler := handler.NewAuthHandler(authService)

	userService := service.NewUserService(userRepo)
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
	for _, sub := range []string{"lessons", "questions", "audio", "assignments", "branding"} {
		if err := os.MkdirAll(filepath.Join(uploadsDir, sub), 0755); err != nil {
			log.Printf("[WARNING] Gagal membuat direktori uploads/%s: %v", sub, err)
		}
	}

	uploadHandler := handler.NewUploadHandler(uploadsDir)

	courseRepo := repository.NewCourseRepository(db, uploadsDir)
	courseService := service.NewCourseService(courseRepo)
	courseHandler := handler.NewCourseHandler(courseService)

	assessmentRepo := repository.NewAssessmentRepository(db, uploadsDir)
	assessmentService := service.NewAssessmentService(assessmentRepo)
	assessmentHandler := handler.NewAssessmentHandler(assessmentService)

	examCenterRepo := repository.NewExamCenterRepository(db)
	examCenterService := service.NewExamCenterService(examCenterRepo)
	examCenterHandler := handler.NewExamCenterHandler(examCenterService)

	systemSettingsRepo := repository.NewSystemSettingsRepository(db, uploadsDir)
	systemSettingsService := service.NewSystemSettingsService(systemSettingsRepo)
	systemSettingsHandler := handler.NewSystemSettingsHandler(systemSettingsService)

	gradebookRepo := repository.NewGradebookRepository(db)
	gradebookService := service.NewGradebookService(gradebookRepo)
	gradebookHandler := handler.NewGradebookHandler(gradebookService)

	// 4. Setup Router HTTP menggunakan Chi
	r := chi.NewRouter()

	// Middlewares Bawaan
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(chimw.Timeout(60 * time.Second))

	// CORS Configuration (Mendukung akses lokal dan browser)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	// Health Check Endpoint
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		models.RespondSuccess(w, "LMS API Server beroperasi secara normal", map[string]interface{}{
			"status":    "UP",
			"timestamp": time.Now().UTC(),
			"version":   "1.0.0",
			"database":  "PostgreSQL 18 (Connected)",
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

		// Rute Struktur Akademik & Mesin Promosi SMP (Terproteksi RBAC)
		r.Route("/academic", func(r chi.Router) {
			r.Use(middleware.AuthMiddleware(cfg))

			// Tahun Ajaran & Semester
			r.With(middleware.RequirePermission("academic.view")).Get("/years", academicHandler.GetAcademicYears)
			r.With(middleware.RequirePermission("academic.manage")).Post("/years", academicHandler.CreateAcademicYear)
			r.With(middleware.RequirePermission("academic.manage")).Put("/years/{id}/activate", academicHandler.SetActiveAcademicYear)
			r.With(middleware.RequirePermission("academic.manage")).Put("/semesters/{id}/activate", academicHandler.SetActiveSemester)

			// Program Sekolah / Departemen
			r.With(middleware.RequirePermission("academic.view")).Get("/departments", academicHandler.GetDepartments)
			r.With(middleware.RequirePermission("academic.view")).Get("/programs", academicHandler.GetDepartments)
			r.With(middleware.RequirePermission("academic.manage")).Post("/programs", academicHandler.CreateDepartment)
			r.With(middleware.RequirePermission("academic.manage")).Put("/departments/{id}", academicHandler.UpdateDepartment)
			r.With(middleware.RequirePermission("academic.manage")).Put("/programs/{id}", academicHandler.UpdateDepartment)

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

			// Mesin Kenaikan Kelas & Kelulusan SMP (Promotion Engine)
			r.With(middleware.RequirePermission("academic.view")).Get("/promotions/candidates", academicHandler.GetPromotionCandidates)
			r.With(middleware.RequirePermission("academic.manage")).Post("/promotions/execute", academicHandler.ExecutePromotion)
			r.With(middleware.RequirePermission("academic.view")).Get("/promotions/history", academicHandler.GetPromotionHistory)
		})

		// Rute Dasbor (Terproteksi RBAC)
		r.Route("/dashboard", func(r chi.Router) {
			r.Use(middleware.AuthMiddleware(cfg))
			r.With(middleware.RequirePermission("academic.view")).Get("/admin", dashboardHandler.GetAdminStats)
			r.With(middleware.RequireRole("teacher", "super_admin")).Get("/teacher", dashboardHandler.GetTeacherStats)
			r.With(middleware.RequireRole("student", "super_admin")).Get("/student", dashboardHandler.GetStudentStats)
		})

		// Rute Kursus dan Silabus Pembelajaran (Fase 4 - Terproteksi RBAC)
		r.Route("/courses", func(r chi.Router) {
			r.Use(middleware.AuthMiddleware(cfg))

			r.With(middleware.RequirePermission("courses.view")).Get("/", courseHandler.ListCourses)
			r.With(middleware.RequirePermission("courses.view")).Get("/{id}", courseHandler.GetCourse)
			r.With(middleware.RequirePermission("courses.create")).Post("/", courseHandler.CreateCourse)
			r.With(middleware.RequirePermission("courses.edit")).Put("/{id}", courseHandler.UpdateCourse)
			r.With(middleware.RequirePermission("courses.delete")).Delete("/{id}", courseHandler.DeleteCourse)
			r.With(middleware.RequirePermission("courses.edit")).Post("/{id}/sync-enrollments", courseHandler.SyncEnrollments)

			// Silabus: Bab & Materi
			r.With(middleware.RequirePermission("courses.edit")).Post("/{id}/sections", courseHandler.CreateSection)
			r.With(middleware.RequirePermission("courses.edit")).Put("/sections/{sectionId}", courseHandler.UpdateSection)
			r.With(middleware.RequirePermission("courses.edit")).Delete("/sections/{sectionId}", courseHandler.DeleteSection)
			r.With(middleware.RequirePermission("courses.edit")).Post("/sections/{sectionId}/lessons", courseHandler.CreateLesson)
			r.With(middleware.RequirePermission("courses.view")).Get("/lessons/{lessonId}", courseHandler.GetLesson)
			r.With(middleware.RequirePermission("courses.edit")).Put("/lessons/{lessonId}", courseHandler.UpdateLesson)
			r.With(middleware.RequirePermission("courses.edit")).Delete("/lessons/{lessonId}", courseHandler.DeleteLesson)
		})

		// Rute Asesmen Formatif: Bank Soal & Butir Pertanyaan (Terproteksi RBAC)
		r.Route("/question-banks", func(r chi.Router) {
			r.Use(middleware.AuthMiddleware(cfg))
			r.With(middleware.RequirePermission("question_banks.view")).Get("/", assessmentHandler.ListQuestionBanks)
			r.With(middleware.RequirePermission("question_banks.view")).Get("/import-template", assessmentHandler.DownloadQuestionImportTemplate)
			r.With(middleware.RequirePermission("question_banks.view")).Get("/{id}", assessmentHandler.GetQuestionBank)
			r.With(middleware.RequirePermission("question_banks.manage")).Post("/", assessmentHandler.CreateQuestionBank)
			r.With(middleware.RequirePermission("question_banks.manage")).Put("/{id}", assessmentHandler.UpdateQuestionBank)
			r.With(middleware.RequirePermission("question_banks.manage")).Patch("/{id}/status", assessmentHandler.UpdateQuestionBankStatus)
			r.With(middleware.RequirePermission("question_banks.manage")).Delete("/{id}", assessmentHandler.DeleteQuestionBank)

			// Impor & Ekspor Butir Soal (Fase 5B)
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

		// Rute Asesmen Formatif: Tugas Pembelajaran
		r.Route("/courses/{courseId}/assignments", func(r chi.Router) {
			r.Use(middleware.AuthMiddleware(cfg))
			r.With(middleware.RequirePermission("assignments.view")).Get("/", assessmentHandler.ListAssignmentsByCourse)
			r.With(middleware.RequirePermission("assignments.manage")).Post("/", assessmentHandler.CreateAssignment)
		})

		r.Route("/assignments", func(r chi.Router) {
			r.Use(middleware.AuthMiddleware(cfg))
			r.With(middleware.RequirePermission("assignments.view")).Get("/{id}", assessmentHandler.GetAssignment)
			r.With(middleware.RequirePermission("assignments.manage")).Put("/{id}", assessmentHandler.UpdateAssignment)
			r.With(middleware.RequirePermission("assignments.manage")).Delete("/{id}", assessmentHandler.DeleteAssignment)
			r.With(middleware.RequirePermission("assignments.view")).Get("/{id}/submissions", assessmentHandler.GetSubmissions)
			r.With(middleware.RequirePermission("assignments.manage")).Put("/submissions/{submissionId}/grade", assessmentHandler.GradeSubmission)
		})

		// Rute Asesmen Formatif: Kuis Kelas
		r.Route("/courses/{courseId}/quizzes", func(r chi.Router) {
			r.Use(middleware.AuthMiddleware(cfg))
			r.With(middleware.RequirePermission("quizzes.view")).Get("/", assessmentHandler.ListQuizzesByCourse)
			r.With(middleware.RequirePermission("quizzes.manage")).Post("/", assessmentHandler.CreateQuiz)
		})

		r.Route("/quizzes", func(r chi.Router) {
			r.Use(middleware.AuthMiddleware(cfg))
			r.With(middleware.RequirePermission("quizzes.view")).Get("/{id}", assessmentHandler.GetQuiz)
			r.With(middleware.RequirePermission("quizzes.manage")).Put("/{id}", assessmentHandler.UpdateQuiz)
			r.With(middleware.RequirePermission("quizzes.manage")).Delete("/{id}", assessmentHandler.DeleteQuiz)
			r.With(middleware.RequirePermission("quizzes.manage")).Post("/{id}/questions", assessmentHandler.AddQuestionToQuiz)
			r.With(middleware.RequirePermission("quizzes.manage")).Delete("/{id}/questions/{questionId}", assessmentHandler.RemoveQuestionFromQuiz)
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

			// Plotting & Alokasi Meja Peserta Event (Tetap 1 kali per event)
			r.With(middleware.RequireRole("super_admin", "academic_admin", "teacher")).Get("/events/{id}/allocations", examCenterHandler.ListEventAllocations)
			r.With(middleware.RequireRole("super_admin", "academic_admin")).Delete("/events/{id}/allocations", examCenterHandler.ClearEventAllocations)
			r.With(middleware.RequireRole("super_admin", "academic_admin", "teacher")).Get("/events/{id}/unallocated-students", examCenterHandler.GetUnallocatedStudents)
			r.With(middleware.RequireRole("super_admin", "academic_admin")).Post("/events/{id}/allocations/manual", examCenterHandler.ManualAllocateStudents)
			r.With(middleware.RequireRole("super_admin", "academic_admin")).Put("/events/{id}/allocations/{allocationId}", examCenterHandler.UpdateStudentAllocation)
			r.With(middleware.RequireRole("super_admin", "academic_admin")).Delete("/events/{id}/allocations/{allocationId}", examCenterHandler.DeleteStudentAllocation)

			// Jadwal Mata Pelajaran (Exam Schedules) di dalam Event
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
			r.With(middleware.RequireRole("super_admin", "academic_admin", "teacher")).Put("/grading/attempts/{attemptId}/essay-grade", examCenterHandler.SaveStudentEssayGrade)
			r.With(middleware.RequireRole("super_admin", "academic_admin", "teacher")).Post("/grading/schedules/{scheduleId}/recap-grades", examCenterHandler.RecapScheduleGrades)

			// Monitoring Ujian Admin (Command Center)
			r.With(middleware.RequireRole("super_admin", "academic_admin")).Get("/events/{eventId}/monitoring", examCenterHandler.GetEventMonitoring)
			r.With(middleware.RequireRole("super_admin", "academic_admin")).Post("/events/{eventId}/release-all-tokens", examCenterHandler.ReleaseAllEventTokens)
			r.With(middleware.RequireRole("super_admin", "academic_admin")).Get("/schedules/{scheduleId}/monitoring", examCenterHandler.GetScheduleMonitoring)
			r.With(middleware.RequireRole("super_admin", "academic_admin")).Post("/schedules/{scheduleId}/release-all-tokens", examCenterHandler.ReleaseAllScheduleTokens)
		})

		// Modul Buku Nilai & Rekap Rapor (Gradebook Engine)
		r.Route("/gradebook", func(r chi.Router) {
			r.Use(middleware.AuthMiddleware(cfg))
			r.Use(middleware.RequireRole("super_admin", "academic_admin", "teacher"))

			r.Get("/courses", gradebookHandler.GetSelectorCourses)
			r.Get("/courses/{courseId}/overview", gradebookHandler.GetOverview)
			r.Put("/courses/{courseId}/settings", gradebookHandler.UpdateSettings)
			r.Post("/items", gradebookHandler.CreateItem)
			r.Put("/items/{itemId}", gradebookHandler.UpdateItem)
			r.Delete("/items/{itemId}", gradebookHandler.DeleteItem)
			r.Post("/grades/batch", gradebookHandler.BatchSaveGrades)
			r.Get("/courses/{courseId}/available-cbt", gradebookHandler.GetAvailableCBTExams)
			r.Post("/courses/{courseId}/sync-cbt", gradebookHandler.SyncCBT)
			r.Get("/courses/{courseId}/available-assignments", gradebookHandler.GetAvailableAssignments)
			r.Post("/courses/{courseId}/sync-assignment", gradebookHandler.SyncAssignment)
			r.Post("/curve", gradebookHandler.CurveGrades)
		})

		// Rute Pengaturan Sistem & Profil Sekolah (System Settings)
		r.Route("/settings", func(r chi.Router) {
			// Mendapatkan profil sekolah & pengaturan kop resmi
			r.Get("/", systemSettingsHandler.GetSettings)

			// Memperbarui pengaturan sistem & profil sekolah (Khusus Super Admin)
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

	// Root URL handler (Redirect ke login template jika ada, atau tampilkan status API)
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		if _, err := os.Stat(templatesDir); err == nil {
			http.Redirect(w, r, "/templates/login.html", http.StatusFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"online","message":"LMS Backend API Server Active"}`))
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
		log.Printf("[SERVER] Server LMS aktif berjalan di http://localhost%s", serverAddr)
		if _, err := os.Stat(templatesDir); err == nil {
			log.Printf("[SERVER] Akses aplikasi template di: http://localhost%s/templates/login.html", serverAddr)
		}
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
	log.Println("[SERVER] Server LMS berhasil dimatikan dengan aman.")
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

		// Tambahkan header Cache-Control untuk efisiensi transfer & ketahanan offline
		if strings.HasPrefix(pathPrefix, "/uploads") || strings.HasPrefix(pathPrefix, "/assets") {
			w.Header().Set("Cache-Control", "public, max-age=86400, immutable")
		} else {
			w.Header().Set("Cache-Control", "public, max-age=3600")
		}

		fs := http.StripPrefix(pathPrefix, http.FileServer(root))
		fs.ServeHTTP(w, r)
	})
}

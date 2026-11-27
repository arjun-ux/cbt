package repository

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"
	"lms-backend/internal/database"
	"lms-backend/internal/models"
)

var lessonImageRegex = regexp.MustCompile(`/uploads/lessons/([a-zA-Z0-9_\-\.]+)`)

type CourseRepository struct {
	db        *database.DB
	uploadDir string
}

func NewCourseRepository(db *database.DB, uploadDir string) *CourseRepository {
	return &CourseRepository{
		db:        db,
		uploadDir: uploadDir,
	}
}

// extractLessonImages mengambil daftar nama berkas gambar internal dari konten markdown materi
func extractLessonImages(content string) []string {
	if content == "" {
		return nil
	}
	matches := lessonImageRegex.FindAllStringSubmatch(content, -1)
	if len(matches) == 0 {
		return nil
	}
	seen := make(map[string]bool)
	var filenames []string
	for _, m := range matches {
		if len(m) > 1 {
			fn := filepath.Base(m[1])
			if strings.HasPrefix(fn, "img-") && !seen[fn] {
				seen[fn] = true
				filenames = append(filenames, fn)
			}
		}
	}
	return filenames
}

// cleanupOrphanImages menghapus berkas fisik gambar di folder uploads/lessons jika tidak lagi dirujuk oleh materi manapun
func (r *CourseRepository) cleanupOrphanImages(ctx context.Context, filenames []string) {
	if len(filenames) == 0 || r.uploadDir == "" {
		return
	}

	for _, fn := range filenames {
		if !strings.HasPrefix(fn, "img-") {
			continue
		}

		// Periksa apakah ada materi lain di seluruh database yang masih memuat nama berkas ini
		var count int
		query := `SELECT COUNT(*) FROM lessons WHERE content LIKE '%' || $1 || '%'`
		err := r.db.Pool.QueryRow(ctx, query, fn).Scan(&count)
		if err == nil && count == 0 {
			filePath := filepath.Join(r.uploadDir, "lessons", fn)
			if err := os.Remove(filePath); err == nil {
				log.Printf("[CLEANUP] Berkas gambar materi berhasil dihapus permanen dari penyimpanan: %s", filePath)
			} else if !os.IsNotExist(err) {
				log.Printf("[WARNING] Gagal menghapus berkas gambar materi (%s): %v", filePath, err)
			}
		}
	}
}

// ListCourses mengambil daftar kursus dengan filter, pencarian, dan pagination
func (r *CourseRepository) ListCourses(ctx context.Context, filter models.CourseFilterQuery) ([]models.CourseListItem, int64, error) {
	var conditions []string
	var args []interface{}
	argIdx := 1

	conditions = append(conditions, "c.deleted_at IS NULL")

	if filter.DepartmentID != "" {
		conditions = append(conditions, fmt.Sprintf("cl.department_id = $%d", argIdx))
		args = append(args, filter.DepartmentID)
		argIdx++
	}

	if filter.DepartmentCode != "" {
		conditions = append(conditions, fmt.Sprintf("d.code = $%d", argIdx))
		args = append(args, filter.DepartmentCode)
		argIdx++
	}

	if filter.ClassID != "" {
		conditions = append(conditions, fmt.Sprintf("c.class_id = $%d", argIdx))
		args = append(args, filter.ClassID)
		argIdx++
	}

	if filter.TeacherID != "" {
		conditions = append(conditions, fmt.Sprintf("(c.teacher_id::text = $%d OR tp.user_id::text = $%d)", argIdx, argIdx))
		args = append(args, filter.TeacherID)
		argIdx++
	}

	if filter.Status != "" {
		conditions = append(conditions, fmt.Sprintf("c.status = $%d", argIdx))
		args = append(args, filter.Status)
		argIdx++
	}

	if filter.Search != "" {
		pattern := "%" + strings.ToLower(filter.Search) + "%"
		conditions = append(conditions, fmt.Sprintf(
			"(LOWER(c.title) LIKE $%d OR LOWER(s.name) LIKE $%d OR LOWER(cl.name) LIKE $%d OR LOWER(COALESCE(u.full_name, '')) LIKE $%d)",
			argIdx, argIdx, argIdx, argIdx,
		))
		args = append(args, pattern)
		argIdx++
	}

	whereClause := "WHERE " + strings.Join(conditions, " AND ")

	// Hitung total item
	countQuery := fmt.Sprintf(`
		SELECT COUNT(DISTINCT c.id)
		FROM courses c
		JOIN subjects s ON c.subject_id = s.id
		JOIN classes cl ON c.class_id = cl.id
		JOIN departments d ON cl.department_id = d.id
		LEFT JOIN teacher_profiles tp ON c.teacher_id = tp.id
		LEFT JOIN users u ON tp.user_id = u.id
		%s;
	`, whereClause)

	var totalItems int64
	if err := r.db.Pool.QueryRow(ctx, countQuery, args...).Scan(&totalItems); err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total kursus: %w", err)
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 10
	}
	page := filter.Page
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * limit

	query := fmt.Sprintf(`
		SELECT 
			c.id,
			c.subject_id,
			s.name AS subject_name,
			s.code AS subject_code,
			c.class_id,
			cl.name AS class_name,
			cl.grade_level,
			cl.department_id,
			d.name AS department_name,
			d.code AS department_code,
			c.teacher_id::text,
			u.full_name AS teacher_name,
			tp.employee_number AS teacher_nip,
			c.title,
			c.description,
			c.thumbnail_url,
			c.status,
			COUNT(DISTINCT e.id) AS students_count,
			COUNT(DISTINCT cs.id) AS sections_count,
			COUNT(DISTINCT l.id) AS lessons_count,
			c.created_at,
			c.updated_at
		FROM courses c
		JOIN subjects s ON c.subject_id = s.id
		JOIN classes cl ON c.class_id = cl.id
		JOIN departments d ON cl.department_id = d.id
		LEFT JOIN teacher_profiles tp ON c.teacher_id = tp.id
		LEFT JOIN users u ON tp.user_id = u.id
		LEFT JOIN enrollments e ON c.id = e.course_id AND e.status = 'active'
		LEFT JOIN course_sections cs ON c.id = cs.course_id
		LEFT JOIN lessons l ON cs.id = l.section_id
		%s
		GROUP BY c.id, s.id, cl.id, d.id, tp.id, u.id
		ORDER BY c.created_at DESC
		LIMIT $%d OFFSET $%d;
	`, whereClause, argIdx, argIdx+1)

	queryArgs := append(args, limit, offset)
	rows, err := r.db.Pool.Query(ctx, query, queryArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil daftar kursus: %w", err)
	}
	defer rows.Close()

	items := make([]models.CourseListItem, 0)
	for rows.Next() {
		var item models.CourseListItem
		var teacherID *string
		if err := rows.Scan(
			&item.ID,
			&item.SubjectID,
			&item.SubjectName,
			&item.SubjectCode,
			&item.ClassID,
			&item.ClassName,
			&item.GradeLevel,
			&item.DepartmentID,
			&item.DepartmentName,
			&item.DepartmentCode,
			&teacherID,
			&item.TeacherName,
			&item.TeacherNIP,
			&item.Title,
			&item.Description,
			&item.ThumbnailURL,
			&item.Status,
			&item.StudentsCount,
			&item.SectionsCount,
			&item.LessonsCount,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("gagal membaca baris kursus: %w", err)
		}
		item.TeacherID = teacherID

		// Estimasi progres pembelajaran berdasarkan jumlah materi yang terisi
		if item.SectionsCount > 0 && item.LessonsCount > 0 {
			item.Progress = (item.LessonsCount * 15)
			if item.Progress > 100 {
				item.Progress = 100
			}
		} else {
			item.Progress = 0
		}

		items = append(items, item)
	}

	return items, totalItems, nil
}

// GetCourseByID mengambil detail kursus lengkap beserta struktur silabus (sections dan lessons)
func (r *CourseRepository) GetCourseByID(ctx context.Context, id string) (*models.CourseDetailResponse, error) {
	queryCourse := `
		SELECT 
			c.id,
			c.subject_id,
			s.name AS subject_name,
			s.code AS subject_code,
			c.class_id,
			cl.name AS class_name,
			cl.grade_level,
			cl.department_id,
			d.name AS department_name,
			d.code AS department_code,
			c.teacher_id::text,
			u.full_name AS teacher_name,
			tp.employee_number AS teacher_nip,
			c.title,
			c.description,
			c.thumbnail_url,
			c.status,
			COUNT(DISTINCT e.id) AS students_count,
			COUNT(DISTINCT cs.id) AS sections_count,
			COUNT(DISTINCT l.id) AS lessons_count,
			c.created_at,
			c.updated_at
		FROM courses c
		JOIN subjects s ON c.subject_id = s.id
		JOIN classes cl ON c.class_id = cl.id
		JOIN departments d ON cl.department_id = d.id
		LEFT JOIN teacher_profiles tp ON c.teacher_id = tp.id
		LEFT JOIN users u ON tp.user_id = u.id
		LEFT JOIN enrollments e ON c.id = e.course_id AND e.status = 'active'
		LEFT JOIN course_sections cs ON c.id = cs.course_id
		LEFT JOIN lessons l ON cs.id = l.section_id
		WHERE c.id = $1 AND c.deleted_at IS NULL
		GROUP BY c.id, s.id, cl.id, d.id, tp.id, u.id;
	`

	var detail models.CourseDetailResponse
	var teacherID *string
	if err := r.db.Pool.QueryRow(ctx, queryCourse, id).Scan(
		&detail.ID,
		&detail.SubjectID,
		&detail.SubjectName,
		&detail.SubjectCode,
		&detail.ClassID,
		&detail.ClassName,
		&detail.GradeLevel,
		&detail.DepartmentID,
		&detail.DepartmentName,
		&detail.DepartmentCode,
		&teacherID,
		&detail.TeacherName,
		&detail.TeacherNIP,
		&detail.Title,
		&detail.Description,
		&detail.ThumbnailURL,
		&detail.Status,
		&detail.StudentsCount,
		&detail.SectionsCount,
		&detail.LessonsCount,
		&detail.CreatedAt,
		&detail.UpdatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("kursus tidak ditemukan")
		}
		return nil, fmt.Errorf("gagal mengambil detail kursus: %w", err)
	}
	detail.TeacherID = teacherID

	// Ambil daftar sections
	querySections := `
		SELECT id, course_id, title, order_index, created_at, updated_at
		FROM course_sections
		WHERE course_id = $1
		ORDER BY order_index ASC;
	`
	secRows, err := r.db.Pool.Query(ctx, querySections, id)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil bab kursus: %w", err)
	}
	defer secRows.Close()

	sections := make([]models.CourseSectionDetail, 0)
	sectionIDs := make([]string, 0)
	sectionIndexMap := make(map[string]int)

	for secRows.Next() {
		var sec models.CourseSectionDetail
		if err := secRows.Scan(&sec.ID, &sec.CourseID, &sec.Title, &sec.OrderIndex, &sec.CreatedAt, &sec.UpdatedAt); err != nil {
			return nil, err
		}
		sec.Lessons = make([]models.LessonDetail, 0)
		sec.Assignments = make([]models.AssignmentListItem, 0)
		sec.Quizzes = make([]models.QuizListItem, 0)
		sectionIndexMap[sec.ID] = len(sections)
		sectionIDs = append(sectionIDs, sec.ID)
		sections = append(sections, sec)
	}

	if len(sectionIDs) > 0 {
		// Ambil semua lessons untuk sections terkait
		queryLessons := `
			SELECT id, section_id, title, type, content, order_index, is_mandatory, created_at, updated_at
			FROM lessons
			WHERE section_id = ANY($1)
			ORDER BY order_index ASC;
		`
		lesRows, err := r.db.Pool.Query(ctx, queryLessons, sectionIDs)
		if err != nil {
			return nil, fmt.Errorf("gagal mengambil materi pembelajaran: %w", err)
		}
		defer lesRows.Close()

		lessonIDs := make([]string, 0)
		lessonMap := make(map[string]*models.LessonDetail)

		for lesRows.Next() {
			var les models.LessonDetail
			if err := lesRows.Scan(
				&les.ID,
				&les.SectionID,
				&les.Title,
				&les.Type,
				&les.Content,
				&les.OrderIndex,
				&les.IsMandatory,
				&les.CreatedAt,
				&les.UpdatedAt,
			); err != nil {
				return nil, err
			}
			les.Attachments = make([]models.AttachmentResponse, 0)

			if sIdx, exists := sectionIndexMap[les.SectionID]; exists {
				sections[sIdx].Lessons = append(sections[sIdx].Lessons, les)
				lessonMap[les.ID] = &sections[sIdx].Lessons[len(sections[sIdx].Lessons)-1]
				lessonIDs = append(lessonIDs, les.ID)
			}
		}

		if len(lessonIDs) > 0 {
			// Ambil lampiran file
			queryAttachments := `
				SELECT id, lesson_id, file_name, file_path, file_size, mime_type, created_at
				FROM attachments
				WHERE lesson_id = ANY($1)
				ORDER BY created_at ASC;
			`
			attRows, err := r.db.Pool.Query(ctx, queryAttachments, lessonIDs)
			if err == nil {
				defer attRows.Close()
				for attRows.Next() {
					var att models.AttachmentResponse
					if err := attRows.Scan(&att.ID, &att.LessonID, &att.FileName, &att.FilePath, &att.FileSize, &att.MimeType, &att.CreatedAt); err == nil {
						if att.LessonID != nil {
							if lPtr, exists := lessonMap[*att.LessonID]; exists {
								lPtr.Attachments = append(lPtr.Attachments, att)
							}
						}
					}
				}
			}
		}

		// Ambil assignments untuk sections terkait
		queryAssignments := `
			SELECT a.id, a.course_id, a.section_id, a.title, a.instructions, a.max_score, a.due_date,
			       (SELECT COUNT(*) FROM assignment_submissions WHERE assignment_id = a.id),
			       (SELECT COUNT(*) FROM enrollments WHERE course_id = a.course_id),
			       a.created_at, a.updated_at
			FROM assignments a
			WHERE a.section_id = ANY($1)
			ORDER BY a.created_at ASC;
		`
		asgRows, err := r.db.Pool.Query(ctx, queryAssignments, sectionIDs)
		if err == nil {
			defer asgRows.Close()
			for asgRows.Next() {
				var asg models.AssignmentListItem
				if err := asgRows.Scan(
					&asg.ID, &asg.CourseID, &asg.SectionID, &asg.Title, &asg.Instructions, &asg.MaxScore, &asg.DueDate,
					&asg.SubmissionsCount, &asg.TotalStudents, &asg.CreatedAt, &asg.UpdatedAt,
				); err == nil {
					if asg.SectionID != nil {
						if sIdx, exists := sectionIndexMap[*asg.SectionID]; exists {
							sections[sIdx].Assignments = append(sections[sIdx].Assignments, asg)
						}
					}
				}
			}
		}

		// Ambil quizzes untuk sections terkait
		queryQuizzes := `
			SELECT q.id, q.course_id, q.section_id, q.title, q.description, q.duration_minutes, q.start_time, q.end_time, q.shuffle_questions,
			       (SELECT COUNT(*) FROM quiz_questions WHERE quiz_id = q.id) AS question_count,
			       COALESCE((SELECT SUM(points) FROM quiz_questions WHERE quiz_id = q.id), 0) AS total_points,
			       (SELECT COUNT(*) FROM quiz_attempts WHERE quiz_id = q.id) AS attempts_count,
			       q.created_at, q.updated_at
			FROM quizzes q
			WHERE q.section_id = ANY($1)
			ORDER BY q.created_at ASC;
		`
		qzRows, err := r.db.Pool.Query(ctx, queryQuizzes, sectionIDs)
		if err == nil {
			defer qzRows.Close()
			for qzRows.Next() {
				var qz models.QuizListItem
				if err := qzRows.Scan(
					&qz.ID, &qz.CourseID, &qz.SectionID, &qz.Title, &qz.Description,
					&qz.DurationMinutes, &qz.StartTime, &qz.EndTime, &qz.ShuffleQuestions,
					&qz.QuestionCount, &qz.TotalPoints, &qz.AttemptsCount,
					&qz.CreatedAt, &qz.UpdatedAt,
				); err == nil {
					if qz.SectionID != nil {
						if sIdx, exists := sectionIndexMap[*qz.SectionID]; exists {
							sections[sIdx].Quizzes = append(sections[sIdx].Quizzes, qz)
						}
					}
				}
			}
		}
	}

	detail.Sections = sections
	return &detail, nil
}

// CreateCourse membuat data kursus baru dan otomatis mendaftarkan seluruh siswa aktif rombel
func (r *CourseRepository) CreateCourse(ctx context.Context, req *models.CreateCourseRequest) (*models.CourseListItem, error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("gagal memulai transaksi: %w", err)
	}
	defer tx.Rollback(ctx)

	status := req.Status
	if status == "" {
		status = "published"
	}

	var newID string
	insertQuery := `
		INSERT INTO courses (subject_id, class_id, teacher_id, title, description, thumbnail_url, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id;
	`
	if err := tx.QueryRow(ctx, insertQuery,
		req.SubjectID,
		req.ClassID,
		req.TeacherID,
		req.Title,
		req.Description,
		req.ThumbnailURL,
		status,
	).Scan(&newID); err != nil {
		if strings.Contains(err.Error(), "courses_subject_id_class_id_key") {
			return nil, errors.New("mata pelajaran ini sudah terdaftar untuk rombel yang dipilih")
		}
		return nil, fmt.Errorf("gagal menyimpan data kursus: %w", err)
	}

	// Otomatis daftarkan seluruh siswa aktif pada kelas rombel tersebut ke enrollments
	enrollQuery := `
		INSERT INTO enrollments (course_id, student_id, status)
		SELECT $1, cs.student_id, 'active'
		FROM class_students cs
		WHERE cs.class_id = $2 AND cs.academic_status = 'active'
		ON CONFLICT (course_id, student_id) DO NOTHING;
	`
	if _, err := tx.Exec(ctx, enrollQuery, newID, req.ClassID); err != nil {
		return nil, fmt.Errorf("gagal mendaftarkan siswa rombel ke kursus: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("gagal commit transaksi kursus: %w", err)
	}

	// Ambil representasi CourseListItem untuk respons
	courses, _, err := r.ListCourses(ctx, models.CourseFilterQuery{ClassID: req.ClassID})
	if err == nil {
		for _, c := range courses {
			if c.ID == newID {
				return &c, nil
			}
		}
	}

	detail, err := r.GetCourseByID(ctx, newID)
	if err != nil {
		return nil, err
	}
	return &detail.CourseListItem, nil
}

// UpdateCourse memperbarui data kursus yang ada
func (r *CourseRepository) UpdateCourse(ctx context.Context, id string, req *models.UpdateCourseRequest) (*models.CourseListItem, error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("gagal memulai transaksi: %w", err)
	}
	defer tx.Rollback(ctx)

	updateQuery := `
		UPDATE courses
		SET subject_id = $1, class_id = $2, teacher_id = $3, title = $4, description = $5, thumbnail_url = $6, status = $7, updated_at = CURRENT_TIMESTAMP
		WHERE id = $8 AND deleted_at IS NULL;
	`
	res, err := tx.Exec(ctx, updateQuery,
		req.SubjectID,
		req.ClassID,
		req.TeacherID,
		req.Title,
		req.Description,
		req.ThumbnailURL,
		req.Status,
		id,
	)
	if err != nil {
		if strings.Contains(err.Error(), "courses_subject_id_class_id_key") {
			return nil, errors.New("mata pelajaran ini sudah terdaftar untuk rombel yang dipilih")
		}
		return nil, fmt.Errorf("gagal memperbarui kursus: %w", err)
	}
	if res.RowsAffected() == 0 {
		return nil, errors.New("kursus tidak ditemukan")
	}

	// Sinkronisasi siswa pada rombel baru/yang diperbarui
	enrollQuery := `
		INSERT INTO enrollments (course_id, student_id, status)
		SELECT $1, cs.student_id, 'active'
		FROM class_students cs
		WHERE cs.class_id = $2 AND cs.academic_status = 'active'
		ON CONFLICT (course_id, student_id) DO NOTHING;
	`
	if _, err := tx.Exec(ctx, enrollQuery, id, req.ClassID); err != nil {
		return nil, fmt.Errorf("gagal sinkronisasi siswa ke kursus: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("gagal commit pembaruan kursus: %w", err)
	}

	detail, err := r.GetCourseByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &detail.CourseListItem, nil
}

// DeleteCourse menghapus kursus secara permanen (hard delete) beserta seluruh relasi modul, materi, dan enrollment (CASCADE)
func (r *CourseRepository) DeleteCourse(ctx context.Context, id string) error {
	// Kumpulkan seluruh berkas gambar dari seluruh materi di dalam kursus ini sebelum dihapus
	queryImages := `
		SELECT l.content
		FROM lessons l
		JOIN course_sections cs ON l.section_id = cs.id
		WHERE cs.course_id = $1 AND l.content IS NOT NULL
	`
	rows, err := r.db.Pool.Query(ctx, queryImages, id)
	var images []string
	if err == nil {
		defer rows.Close()
		seen := make(map[string]bool)
		for rows.Next() {
			var cnt string
			if scanErr := rows.Scan(&cnt); scanErr == nil {
				for _, img := range extractLessonImages(cnt) {
					if !seen[img] {
						seen[img] = true
						images = append(images, img)
					}
				}
			}
		}
	}

	query := `DELETE FROM courses WHERE id = $1;`
	res, err := r.db.Pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("gagal menghapus kursus: %w", err)
	}
	if res.RowsAffected() == 0 {
		return errors.New("kursus tidak ditemukan")
	}

	// Hapus berkas fisik gambar yang sudah tidak digunakan lagi di kursus manapun
	if len(images) > 0 {
		r.cleanupOrphanImages(ctx, images)
	}

	return nil
}

// SyncEnrollments memperbarui daftar enrollment siswa berdasarkan rombel kelas
func (r *CourseRepository) SyncEnrollments(ctx context.Context, courseID string) (int64, error) {
	var classID string
	err := r.db.Pool.QueryRow(ctx, "SELECT class_id FROM courses WHERE id = $1 AND deleted_at IS NULL", courseID).Scan(&classID)
	if err != nil {
		return 0, errors.New("kursus tidak ditemukan")
	}

	syncQuery := `
		INSERT INTO enrollments (course_id, student_id, status)
		SELECT $1, cs.student_id, 'active'
		FROM class_students cs
		WHERE cs.class_id = $2 AND cs.academic_status = 'active'
		ON CONFLICT (course_id, student_id) DO NOTHING;
	`
	res, err := r.db.Pool.Exec(ctx, syncQuery, courseID, classID)
	if err != nil {
		return 0, fmt.Errorf("gagal sinkronisasi peserta kursus: %w", err)
	}
	return res.RowsAffected(), nil
}

// ============================================================================
// SILABUS: SECTIONS & LESSONS
// ============================================================================

// CreateSection menambahkan bab / modul baru pada silabus kursus
func (r *CourseRepository) CreateSection(ctx context.Context, courseID string, req *models.CreateSectionRequest) (*models.CourseSectionDetail, error) {
	orderIndex := req.OrderIndex
	if orderIndex <= 0 {
		var maxOrder *int
		_ = r.db.Pool.QueryRow(ctx, "SELECT MAX(order_index) FROM course_sections WHERE course_id = $1", courseID).Scan(&maxOrder)
		if maxOrder != nil {
			orderIndex = *maxOrder + 1
		} else {
			orderIndex = 1
		}
	}

	var sec models.CourseSectionDetail
	query := `
		INSERT INTO course_sections (course_id, title, order_index)
		VALUES ($1, $2, $3)
		RETURNING id, course_id, title, order_index, created_at, updated_at;
	`
	if err := r.db.Pool.QueryRow(ctx, query, courseID, req.Title, orderIndex).Scan(
		&sec.ID,
		&sec.CourseID,
		&sec.Title,
		&sec.OrderIndex,
		&sec.CreatedAt,
		&sec.UpdatedAt,
	); err != nil {
		return nil, fmt.Errorf("gagal membuat bab kursus: %w", err)
	}
	sec.Lessons = make([]models.LessonDetail, 0)
	return &sec, nil
}

// UpdateSection memperbarui bab silabus
func (r *CourseRepository) UpdateSection(ctx context.Context, sectionID string, req *models.UpdateSectionRequest) (*models.CourseSectionDetail, error) {
	var sec models.CourseSectionDetail
	query := `
		UPDATE course_sections
		SET title = $1, order_index = COALESCE(NULLIF($2, 0), order_index), updated_at = CURRENT_TIMESTAMP
		WHERE id = $3
		RETURNING id, course_id, title, order_index, created_at, updated_at;
	`
	if err := r.db.Pool.QueryRow(ctx, query, req.Title, req.OrderIndex, sectionID).Scan(
		&sec.ID,
		&sec.CourseID,
		&sec.Title,
		&sec.OrderIndex,
		&sec.CreatedAt,
		&sec.UpdatedAt,
	); err != nil {
		return nil, fmt.Errorf("gagal memperbarui bab silabus: %w", err)
	}
	sec.Lessons = make([]models.LessonDetail, 0)
	return &sec, nil
}

// DeleteSection menghapus bab silabus beserta materinya (CASCADE)
func (r *CourseRepository) DeleteSection(ctx context.Context, sectionID string) error {
	// Kumpulkan seluruh berkas gambar dari materi di dalam bab ini sebelum dihapus
	rows, err := r.db.Pool.Query(ctx, "SELECT content FROM lessons WHERE section_id = $1 AND content IS NOT NULL", sectionID)
	var images []string
	if err == nil {
		defer rows.Close()
		seen := make(map[string]bool)
		for rows.Next() {
			var cnt string
			if scanErr := rows.Scan(&cnt); scanErr == nil {
				for _, img := range extractLessonImages(cnt) {
					if !seen[img] {
						seen[img] = true
						images = append(images, img)
					}
				}
			}
		}
	}

	res, err := r.db.Pool.Exec(ctx, "DELETE FROM course_sections WHERE id = $1", sectionID)
	if err != nil {
		return fmt.Errorf("gagal menghapus bab silabus: %w", err)
	}
	if res.RowsAffected() == 0 {
		return errors.New("bab silabus tidak ditemukan")
	}

	// Hapus berkas gambar yang sudah tidak digunakan di materi manapun
	if len(images) > 0 {
		r.cleanupOrphanImages(ctx, images)
	}

	return nil
}

// CreateLesson menambahkan materi baru ke dalam bab
func (r *CourseRepository) CreateLesson(ctx context.Context, sectionID string, req *models.CreateLessonRequest) (*models.LessonDetail, error) {
	orderIndex := req.OrderIndex
	if orderIndex <= 0 {
		var maxOrder *int
		_ = r.db.Pool.QueryRow(ctx, "SELECT MAX(order_index) FROM lessons WHERE section_id = $1", sectionID).Scan(&maxOrder)
		if maxOrder != nil {
			orderIndex = *maxOrder + 1
		} else {
			orderIndex = 1
		}
	}

	isMandatory := true
	if req.IsMandatory != nil {
		isMandatory = *req.IsMandatory
	}

	var les models.LessonDetail
	query := `
		INSERT INTO lessons (section_id, title, type, content, order_index, is_mandatory)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, section_id, title, type, content, order_index, is_mandatory, created_at, updated_at;
	`
	if err := r.db.Pool.QueryRow(ctx, query,
		sectionID,
		req.Title,
		req.Type,
		req.Content,
		orderIndex,
		isMandatory,
	).Scan(
		&les.ID,
		&les.SectionID,
		&les.Title,
		&les.Type,
		&les.Content,
		&les.OrderIndex,
		&les.IsMandatory,
		&les.CreatedAt,
		&les.UpdatedAt,
	); err != nil {
		return nil, fmt.Errorf("gagal membuat materi pembelajaran: %w", err)
	}
	les.Attachments = make([]models.AttachmentResponse, 0)
	return &les, nil
}

// UpdateLesson memperbarui materi pembelajaran
func (r *CourseRepository) UpdateLesson(ctx context.Context, lessonID string, req *models.UpdateLessonRequest) (*models.LessonDetail, error) {
	// Ambil konten lama untuk memeriksa apakah ada gambar yang dihapus saat pengeditan teks
	var oldContent *string
	_ = r.db.Pool.QueryRow(ctx, "SELECT content FROM lessons WHERE id = $1", lessonID).Scan(&oldContent)

	isMandatory := true
	if req.IsMandatory != nil {
		isMandatory = *req.IsMandatory
	}

	var les models.LessonDetail
	query := `
		UPDATE lessons
		SET title = $1, type = $2, content = $3, order_index = COALESCE(NULLIF($4, 0), order_index), is_mandatory = $5, updated_at = CURRENT_TIMESTAMP
		WHERE id = $6
		RETURNING id, section_id, title, type, content, order_index, is_mandatory, created_at, updated_at;
	`
	if err := r.db.Pool.QueryRow(ctx, query,
		req.Title,
		req.Type,
		req.Content,
		req.OrderIndex,
		isMandatory,
		lessonID,
	).Scan(
		&les.ID,
		&les.SectionID,
		&les.Title,
		&les.Type,
		&les.Content,
		&les.OrderIndex,
		&les.IsMandatory,
		&les.CreatedAt,
		&les.UpdatedAt,
	); err != nil {
		return nil, fmt.Errorf("gagal memperbarui materi: %w", err)
	}
	les.Attachments = make([]models.AttachmentResponse, 0)

	// Deteksi gambar yang dihilangkan oleh guru saat pembaruan teks materi
	if oldContent != nil {
		oldImages := extractLessonImages(*oldContent)
		var newContentStr string
		if req.Content != nil {
			newContentStr = *req.Content
		}
		newImages := extractLessonImages(newContentStr)
		newSet := make(map[string]bool)
		for _, img := range newImages {
			newSet[img] = true
		}

		var removedImages []string
		for _, img := range oldImages {
			if !newSet[img] {
				removedImages = append(removedImages, img)
			}
		}

		if len(removedImages) > 0 {
			r.cleanupOrphanImages(ctx, removedImages)
		}
	}

	return &les, nil
}

// DeleteLesson menghapus materi pembelajaran
func (r *CourseRepository) DeleteLesson(ctx context.Context, lessonID string) error {
	// Ambil konten materi terlebih dahulu untuk mendeteksi berkas gambar internal
	var content *string
	_ = r.db.Pool.QueryRow(ctx, "SELECT content FROM lessons WHERE id = $1", lessonID).Scan(&content)

	var images []string
	if content != nil {
		images = extractLessonImages(*content)
	}

	res, err := r.db.Pool.Exec(ctx, "DELETE FROM lessons WHERE id = $1", lessonID)
	if err != nil {
		return fmt.Errorf("gagal menghapus materi: %w", err)
	}
	if res.RowsAffected() == 0 {
		return errors.New("materi pembelajaran tidak ditemukan")
	}

	// Bersihkan berkas fisik yang tidak lagi dirujuk oleh materi lain
	if len(images) > 0 {
		r.cleanupOrphanImages(ctx, images)
	}

	return nil
}

// GetLessonByID mengambil detail satu materi pembelajaran
func (r *CourseRepository) GetLessonByID(ctx context.Context, lessonID string) (*models.LessonDetail, error) {
	var les models.LessonDetail
	query := `
		SELECT id, section_id, title, type, content, order_index, is_mandatory, created_at, updated_at
		FROM lessons
		WHERE id = $1;
	`
	if err := r.db.Pool.QueryRow(ctx, query, lessonID).Scan(
		&les.ID,
		&les.SectionID,
		&les.Title,
		&les.Type,
		&les.Content,
		&les.OrderIndex,
		&les.IsMandatory,
		&les.CreatedAt,
		&les.UpdatedAt,
	); err != nil {
		return nil, errors.New("materi tidak ditemukan")
	}
	les.Attachments = make([]models.AttachmentResponse, 0)
	return &les, nil
}


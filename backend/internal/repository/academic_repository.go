package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"lms-backend/internal/database"
	"lms-backend/internal/models"
)

type AcademicRepository struct {
	db *database.DB
}

func NewAcademicRepository(db *database.DB) *AcademicRepository {
	return &AcademicRepository{db: db}
}

// ============================================================================
// 1. TAHUN AJARAN & SEMESTER
// ============================================================================

func (r *AcademicRepository) GetAcademicYears(ctx context.Context) ([]models.AcademicYear, error) {
	queryYears := `
		SELECT id, name, start_date, end_date, is_active, created_at, created_at
		FROM academic_years
		ORDER BY start_date DESC;
	`
	rows, err := r.db.Pool.Query(ctx, queryYears)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil tahun ajaran: %w", err)
	}
	defer rows.Close()

	var years []models.AcademicYear
	yearMap := make(map[string]int)

	for rows.Next() {
		var y models.AcademicYear
		if err := rows.Scan(&y.ID, &y.Name, &y.StartDate, &y.EndDate, &y.IsActive, &y.CreatedAt, &y.UpdatedAt); err != nil {
			return nil, err
		}
		y.Semesters = []models.Semester{}
		yearMap[y.ID] = len(years)
		years = append(years, y)
	}

	if len(years) == 0 {
		return years, nil
	}

	querySemesters := `
		SELECT id, academic_year_id, name, start_date, end_date, is_active, created_at, created_at
		FROM semesters
		ORDER BY start_date ASC;
	`
	semRows, err := r.db.Pool.Query(ctx, querySemesters)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil semester: %w", err)
	}
	defer semRows.Close()

	for semRows.Next() {
		var s models.Semester
		if err := semRows.Scan(&s.ID, &s.AcademicYearID, &s.Name, &s.StartDate, &s.EndDate, &s.IsActive, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		if idx, ok := yearMap[s.AcademicYearID]; ok {
			years[idx].Semesters = append(years[idx].Semesters, s)
		}
	}

	return years, nil
}

func (r *AcademicRepository) CreateAcademicYear(ctx context.Context, req *models.CreateAcademicYearRequest) (*models.AcademicYear, error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	if req.IsActive {
		_, _ = tx.Exec(ctx, `UPDATE academic_years SET is_active = 0;`)
		_, _ = tx.Exec(ctx, `UPDATE semesters SET is_active = 0;`)
	}

	isActiveInt := 0
	if req.IsActive {
		isActiveInt = 1
	}

	newID := uuid.New().String()
	insertYearSQL := `
		INSERT INTO academic_years (id, name, start_date, end_date, is_active)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, name, start_date, end_date, is_active, created_at, created_at;
	`
	var newYear models.AcademicYear
	if err := tx.QueryRow(ctx, insertYearSQL, newID, req.Name, req.StartDate, req.EndDate, isActiveInt).
		Scan(&newYear.ID, &newYear.Name, &newYear.StartDate, &newYear.EndDate, &newYear.IsActive, &newYear.CreatedAt, &newYear.UpdatedAt); err != nil {
		return nil, fmt.Errorf("gagal menyimpan tahun ajaran: %w", err)
	}

	// Buat default semester Ganjil dan Genap
	insertSemesterSQL := `
		INSERT INTO semesters (id, academic_year_id, name, start_date, end_date, is_active)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, academic_year_id, name, start_date, end_date, is_active, created_at, created_at;
	`
	var sem1, sem2 models.Semester
	sem1Active := 0
	if req.IsActive {
		sem1Active = 1
	}

	sem1ID := uuid.New().String()
	sem2ID := uuid.New().String()

	if err := tx.QueryRow(ctx, insertSemesterSQL, sem1ID, newYear.ID, "Ganjil", req.StartDate, req.EndDate, sem1Active).
		Scan(&sem1.ID, &sem1.AcademicYearID, &sem1.Name, &sem1.StartDate, &sem1.EndDate, &sem1.IsActive, &sem1.CreatedAt, &sem1.UpdatedAt); err != nil {
		return nil, fmt.Errorf("gagal membuat semester ganjil: %w", err)
	}

	if err := tx.QueryRow(ctx, insertSemesterSQL, sem2ID, newYear.ID, "Genap", req.StartDate, req.EndDate, 0).
		Scan(&sem2.ID, &sem2.AcademicYearID, &sem2.Name, &sem2.StartDate, &sem2.EndDate, &sem2.IsActive, &sem2.CreatedAt, &sem2.UpdatedAt); err != nil {
		return nil, fmt.Errorf("gagal membuat semester genap: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("gagal commit tahun ajaran: %w", err)
	}

	newYear.Semesters = []models.Semester{sem1, sem2}
	return &newYear, nil
}

func (r *AcademicRepository) SetActiveAcademicYear(ctx context.Context, yearID string) error {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `UPDATE academic_years SET is_active = 0;`)
	if err != nil {
		return err
	}

	res, err := tx.Exec(ctx, `UPDATE academic_years SET is_active = 1 WHERE id = $1;`, yearID)
	if err != nil {
		return err
	}
	if res.RowsAffected() == 0 {
		return errors.New("tahun ajaran tidak ditemukan")
	}

	_, err = tx.Exec(ctx, `UPDATE semesters SET is_active = 0;`)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `
		UPDATE semesters SET is_active = 1 
		WHERE id = (
			SELECT id FROM semesters 
			WHERE academic_year_id = $1 
			ORDER BY CASE WHEN name = 'Ganjil' THEN 1 ELSE 2 END 
			LIMIT 1
		);
	`, yearID)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *AcademicRepository) SetActiveSemester(ctx context.Context, semesterID string) error {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var yearID string
	err = tx.QueryRow(ctx, `SELECT academic_year_id FROM semesters WHERE id = $1;`, semesterID).Scan(&yearID)
	if err != nil {
		if errors.Is(err, database.ErrNoRows) {
			return errors.New("semester tidak ditemukan")
		}
		return err
	}

	_, _ = tx.Exec(ctx, `UPDATE academic_years SET is_active = 0;`)
	_, err = tx.Exec(ctx, `UPDATE academic_years SET is_active = 1 WHERE id = $1;`, yearID)
	if err != nil {
		return err
	}

	_, _ = tx.Exec(ctx, `UPDATE semesters SET is_active = 0;`)
	res, err := tx.Exec(ctx, `UPDATE semesters SET is_active = 1 WHERE id = $1;`, semesterID)
	if err != nil {
		return err
	}
	if res.RowsAffected() == 0 {
		return errors.New("semester tidak ditemukan")
	}

	return tx.Commit(ctx)
}

// ============================================================================
// 2. ROMBONGAN BELAJAR (CLASSES)
// ============================================================================

func (r *AcademicRepository) resolveTeacherProfileID(ctx context.Context, inputID *string) *string {
	if inputID == nil || strings.TrimSpace(*inputID) == "" {
		return nil
	}
	cleanID := strings.TrimSpace(*inputID)
	var resolvedID string
	query := `SELECT id FROM teacher_profiles WHERE id = $1 OR user_id = $1 LIMIT 1;`
	if err := r.db.Pool.QueryRow(ctx, query, cleanID).Scan(&resolvedID); err == nil {
		return &resolvedID
	}
	return nil
}

func (r *AcademicRepository) GetTeachers(ctx context.Context) ([]models.TeacherOption, error) {
	query := `
		SELECT tp.id, tp.user_id, u.full_name, COALESCE(tp.employee_number, ''), COALESCE(tp.specialization, '')
		FROM teacher_profiles tp
		JOIN users u ON tp.user_id = u.id
		WHERE u.status = 'active'
		ORDER BY u.full_name ASC;
	`
	rows, err := r.db.Pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil daftar guru: %w", err)
	}
	defer rows.Close()

	var teachers []models.TeacherOption
	for rows.Next() {
		var t models.TeacherOption
		if err := rows.Scan(&t.ID, &t.UserID, &t.FullName, &t.EmployeeNumber, &t.Specialization); err != nil {
			return nil, err
		}
		teachers = append(teachers, t)
	}
	return teachers, nil
}

func (r *AcademicRepository) GetClasses(ctx context.Context, semesterID string, gradeLevel int) ([]models.Class, error) {
	query := `
		SELECT 
			c.id, c.semester_id, c.homeroom_teacher_id, c.grade_level, c.name,
			c.created_at,
			s.name as semester_name, ay.name as academic_year_name,
			COALESCE(u.full_name, '') as homeroom_teacher_name,
			COALESCE(tp.employee_number, '') as homeroom_teacher_nip,
			COUNT(DISTINCT cs.id) as student_count
		FROM classes c
		JOIN semesters s ON c.semester_id = s.id
		JOIN academic_years ay ON s.academic_year_id = ay.id
		LEFT JOIN teacher_profiles tp ON c.homeroom_teacher_id = tp.id
		LEFT JOIN users u ON tp.user_id = u.id
		LEFT JOIN class_students cs ON c.id = cs.class_id AND cs.academic_status = 'active'
		WHERE 1=1
	`
	var args []interface{}
	idx := 1

	if semesterID != "" {
		query += fmt.Sprintf(" AND c.semester_id = $%d", idx)
		args = append(args, semesterID)
		idx++
	}
	if gradeLevel > 0 {
		query += fmt.Sprintf(" AND c.grade_level = $%d", idx)
		args = append(args, gradeLevel)
		idx++
	}

	query += `
		GROUP BY c.id, c.semester_id, c.homeroom_teacher_id, c.grade_level, c.name,
		         c.created_at, s.name, ay.name, u.full_name, tp.employee_number
		ORDER BY c.grade_level ASC, c.name ASC;
	`

	rows, err := r.db.Pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil rombel kelas: %w", err)
	}
	defer rows.Close()

	var classes []models.Class
	for rows.Next() {
		var c models.Class
		if err := rows.Scan(
			&c.ID, &c.SemesterID, &c.HomeroomTeacherID, &c.GradeLevel, &c.Name,
			&c.CreatedAt,
			&c.SemesterName, &c.AcademicYearName,
			&c.HomeroomTeacherName, &c.HomeroomTeacherNIP,
			&c.StudentCount,
		); err != nil {
			return nil, err
		}
		classes = append(classes, c)
	}
	return classes, nil
}

func (r *AcademicRepository) GetClassByID(ctx context.Context, id string) (*models.Class, error) {
	query := `
		SELECT 
			c.id, c.semester_id, c.homeroom_teacher_id, c.grade_level, c.name,
			c.created_at,
			s.name as semester_name, ay.name as academic_year_name,
			COALESCE(u.full_name, '') as homeroom_teacher_name,
			COALESCE(tp.employee_number, '') as homeroom_teacher_nip,
			COUNT(DISTINCT cs.id) as student_count
		FROM classes c
		JOIN semesters s ON c.semester_id = s.id
		JOIN academic_years ay ON s.academic_year_id = ay.id
		LEFT JOIN teacher_profiles tp ON c.homeroom_teacher_id = tp.id
		LEFT JOIN users u ON tp.user_id = u.id
		LEFT JOIN class_students cs ON c.id = cs.class_id AND cs.academic_status = 'active'
		WHERE c.id = $1
		GROUP BY c.id, c.semester_id, c.homeroom_teacher_id, c.grade_level, c.name,
		         c.created_at, s.name, ay.name, u.full_name, tp.employee_number;
	`
	var c models.Class
	if err := r.db.Pool.QueryRow(ctx, query, id).Scan(
		&c.ID, &c.SemesterID, &c.HomeroomTeacherID, &c.GradeLevel, &c.Name,
		&c.CreatedAt,
		&c.SemesterName, &c.AcademicYearName,
		&c.HomeroomTeacherName, &c.HomeroomTeacherNIP,
		&c.StudentCount,
	); err != nil {
		if errors.Is(err, database.ErrNoRows) {
			return nil, errors.New("kelas rombel tidak ditemukan")
		}
		return nil, err
	}
	return &c, nil
}

func (r *AcademicRepository) CreateClass(ctx context.Context, req *models.CreateClassRequest) (*models.Class, error) {
	teacherID := r.resolveTeacherProfileID(ctx, req.HomeroomTeacherID)
	newID := uuid.New().String()

	query := `
		INSERT INTO classes (id, semester_id, homeroom_teacher_id, grade_level, name)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id;
	`
	var id string
	if err := r.db.Pool.QueryRow(ctx, query, newID, req.SemesterID, teacherID, req.GradeLevel, strings.TrimSpace(req.Name)).Scan(&id); err != nil {
		return nil, fmt.Errorf("gagal membuat rombel kelas: %w", err)
	}

	return r.GetClassByID(ctx, id)
}

func (r *AcademicRepository) UpdateClass(ctx context.Context, id string, req *models.UpdateClassRequest) (*models.Class, error) {
	teacherID := r.resolveTeacherProfileID(ctx, req.HomeroomTeacherID)

	var query string
	var args []interface{}

	if req.Name != nil && strings.TrimSpace(*req.Name) != "" {
		query = `UPDATE classes SET homeroom_teacher_id = $1, name = $2 WHERE id = $3;`
		args = []interface{}{teacherID, strings.TrimSpace(*req.Name), id}
	} else {
		query = `UPDATE classes SET homeroom_teacher_id = $1 WHERE id = $2;`
		args = []interface{}{teacherID, id}
	}

	res, err := r.db.Pool.Exec(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("gagal memperbarui rombel kelas: %w", err)
	}
	if res.RowsAffected() == 0 {
		return nil, errors.New("kelas rombel tidak ditemukan")
	}

	return r.GetClassByID(ctx, id)
}

func (r *AcademicRepository) DeleteClass(ctx context.Context, id string) error {
	var className string
	err := r.db.Pool.QueryRow(ctx, `SELECT name FROM classes WHERE id = $1;`, id).Scan(&className)
	if err != nil {
		if errors.Is(err, database.ErrNoRows) {
			return errors.New("kelas rombel tidak ditemukan")
		}
		return err
	}

	// Cek apakah ada jadwal ujian aktif atau selesai yang mengunci rombel ini
	var scheduleCount int
	err = r.db.Pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM exam_schedule_classes esc
		JOIN exam_schedules es ON esc.schedule_id = es.id
		WHERE esc.class_id = $1 AND es.status IN ('ready', 'ongoing', 'completed')
	`, id).Scan(&scheduleCount)
	if err == nil && scheduleCount > 0 {
		return fmt.Errorf("kelas %s tidak dapat dihapus karena telah terdaftar pada %d jadwal ujian", className, scheduleCount)
	}

	res, err := r.db.Pool.Exec(ctx, `DELETE FROM classes WHERE id = $1;`, id)
	if err != nil {
		return fmt.Errorf("gagal menghapus rombel %s: %w", className, err)
	}
	if res.RowsAffected() == 0 {
		return errors.New("kelas rombel tidak ditemukan")
	}
	return nil
}

func (r *AcademicRepository) GetClassStudents(ctx context.Context, classID string) ([]models.ClassStudent, error) {
	query := `
		SELECT 
			cs.id, cs.class_id, cs.student_id, cs.academic_status, cs.enrolled_at, '' AS notes,
			u.full_name, COALESCE(sp.student_number, ''), COALESCE(sp.gender, '-'), sp.current_grade_level
		FROM class_students cs
		JOIN student_profiles sp ON cs.student_id = sp.id
		JOIN users u ON sp.user_id = u.id
		WHERE cs.class_id = $1
		ORDER BY u.full_name ASC;
	`
	rows, err := r.db.Pool.Query(ctx, query, classID)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil daftar siswa rombel: %w", err)
	}
	defer rows.Close()

	var students = make([]models.ClassStudent, 0)
	for rows.Next() {
		var s models.ClassStudent
		var enrolledAtStr string
		if err := rows.Scan(
			&s.ID, &s.ClassID, &s.StudentID, &s.AcademicStatus, &enrolledAtStr, &s.Notes,
			&s.StudentName, &s.StudentNISN, &s.Gender, &s.GradeLevel,
		); err != nil {
			return nil, err
		}
		if t, err := time.Parse("2006-01-02 15:04:05", enrolledAtStr); err == nil {
			s.EnrolledAt = t
		} else if t, err := time.Parse(time.RFC3339, enrolledAtStr); err == nil {
			s.EnrolledAt = t
		} else {
			s.EnrolledAt = time.Now()
		}
		students = append(students, s)
	}
	return students, nil
}

func (r *AcademicRepository) EnrollStudents(ctx context.Context, classID string, studentProfileIDs []string) (int, error) {
	if len(studentProfileIDs) == 0 {
		return 0, nil
	}

	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	query := `
		INSERT INTO class_students (id, class_id, student_id, academic_status, enrolled_at)
		VALUES ($1, $2, $3, 'active', datetime('now'))
		ON CONFLICT (class_id, student_id) DO UPDATE SET academic_status = 'active';
	`
	count := 0
	for _, sid := range studentProfileIDs {
		if strings.TrimSpace(sid) == "" {
			continue
		}
		newID := uuid.New().String()
		if _, err := tx.Exec(ctx, query, newID, classID, sid); err == nil {
			count++
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return count, nil
}

func (r *AcademicRepository) RemoveStudentFromClass(ctx context.Context, classID, studentProfileID string) error {
	query := `DELETE FROM class_students WHERE class_id = $1 AND student_id = $2;`
	_, err := r.db.Pool.Exec(ctx, query, classID, studentProfileID)
	return err
}

func (r *AcademicRepository) GetAvailableStudentsForClass(ctx context.Context, classID string) ([]models.ClassStudent, error) {
	var gradeLevel int
	err := r.db.Pool.QueryRow(ctx, `SELECT grade_level FROM classes WHERE id = $1;`, classID).Scan(&gradeLevel)
	if err != nil {
		return nil, errors.New("kelas rombel tidak ditemukan")
	}

	query := `
		SELECT 
			sp.id, $1, sp.id, 'active', datetime('now'), '',
			u.full_name, COALESCE(sp.student_number, ''), COALESCE(sp.gender, '-'), sp.current_grade_level
		FROM student_profiles sp
		JOIN users u ON sp.user_id = u.id
		WHERE sp.current_grade_level = $2 
		  AND u.status = 'active'
		  AND sp.id NOT IN (
		      SELECT cs.student_id 
		      FROM class_students cs 
		      JOIN classes c ON cs.class_id = c.id 
		      WHERE c.semester_id = (SELECT semester_id FROM classes WHERE id = $1)
		  )
		ORDER BY u.full_name ASC;
	`
	rows, err := r.db.Pool.Query(ctx, query, classID, gradeLevel)
	if err != nil {
		return nil, fmt.Errorf("gagal memuat daftar siswa tersedia: %w", err)
	}
	defer rows.Close()

	var students = make([]models.ClassStudent, 0)
	for rows.Next() {
		var s models.ClassStudent
		var enrolledAtStr string
		if err := rows.Scan(
			&s.ID, &s.ClassID, &s.StudentID, &s.AcademicStatus, &enrolledAtStr, &s.Notes,
			&s.StudentName, &s.StudentNISN, &s.Gender, &s.GradeLevel,
		); err != nil {
			return nil, err
		}
		if t, err := time.Parse("2006-01-02 15:04:05", enrolledAtStr); err == nil {
			s.EnrolledAt = t
		} else if t, err := time.Parse(time.RFC3339, enrolledAtStr); err == nil {
			s.EnrolledAt = t
		} else {
			s.EnrolledAt = time.Now()
		}
		students = append(students, s)
	}
	return students, nil
}

// ============================================================================
// 3. MATA PELAJARAN (SUBJECTS)
// ============================================================================

func (r *AcademicRepository) GetSubjects(ctx context.Context) ([]models.Subject, error) {
	query := `
		SELECT id, code, name, grade_level, created_at, updated_at
		FROM subjects
		ORDER BY code ASC;
	`
	rows, err := r.db.Pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil mata pelajaran: %w", err)
	}
	defer rows.Close()

	var subjects []models.Subject
	for rows.Next() {
		var s models.Subject
		if err := rows.Scan(&s.ID, &s.Code, &s.Name, &s.GradeLevel, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		subjects = append(subjects, s)
	}
	return subjects, nil
}

func (r *AcademicRepository) CreateSubject(ctx context.Context, req *models.CreateSubjectRequest) (*models.Subject, error) {
	newID := uuid.New().String()
	query := `
		INSERT INTO subjects (id, code, name)
		VALUES ($1, $2, $3)
		RETURNING id, code, name, created_at, created_at;
	`
	var s models.Subject
	if err := r.db.Pool.QueryRow(ctx, query, newID, strings.ToUpper(strings.TrimSpace(req.Code)), strings.TrimSpace(req.Name)).
		Scan(&s.ID, &s.Code, &s.Name, &s.CreatedAt, &s.UpdatedAt); err != nil {
		return nil, fmt.Errorf("gagal menambahkan mata pelajaran: %w", err)
	}
	return &s, nil
}

func (r *AcademicRepository) GetSubjectByID(ctx context.Context, id string) (*models.Subject, error) {
	query := `
		SELECT id, code, name, grade_level, created_at, updated_at
		FROM subjects
		WHERE id = $1;
	`
	var s models.Subject
	if err := r.db.Pool.QueryRow(ctx, query, id).Scan(&s.ID, &s.Code, &s.Name, &s.GradeLevel, &s.CreatedAt, &s.UpdatedAt); err != nil {
		if errors.Is(err, database.ErrNoRows) {
			return nil, errors.New("mata pelajaran tidak ditemukan")
		}
		return nil, err
	}
	return &s, nil
}

func (r *AcademicRepository) UpdateSubject(ctx context.Context, id string, req *models.UpdateSubjectRequest) (*models.Subject, error) {
	query := `
		UPDATE subjects
		SET code = $1, name = $2
		WHERE id = $3
		RETURNING id, code, name, created_at, created_at;
	`
	var s models.Subject
	if err := r.db.Pool.QueryRow(ctx, query, strings.ToUpper(strings.TrimSpace(req.Code)), strings.TrimSpace(req.Name), id).
		Scan(&s.ID, &s.Code, &s.Name, &s.CreatedAt, &s.UpdatedAt); err != nil {
		if errors.Is(err, database.ErrNoRows) {
			return nil, errors.New("mata pelajaran tidak ditemukan")
		}
		return nil, fmt.Errorf("gagal memperbarui mata pelajaran: %w", err)
	}
	return &s, nil
}

func (r *AcademicRepository) DeleteSubject(ctx context.Context, id string) error {
	var bankCount int
	err := r.db.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM question_banks WHERE subject_id = $1`, id).Scan(&bankCount)
	if err == nil && bankCount > 0 {
		return fmt.Errorf("mata pelajaran tidak dapat dihapus karena sedang digunakan dalam %d bank soal ujian", bankCount)
	}

	res, err := r.db.Pool.Exec(ctx, `DELETE FROM subjects WHERE id = $1;`, id)
	if err != nil {
		return err
	}
	if res.RowsAffected() == 0 {
		return errors.New("mata pelajaran tidak ditemukan")
	}
	return nil
}

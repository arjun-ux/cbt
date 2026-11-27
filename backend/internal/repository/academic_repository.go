package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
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
		SELECT id, name, start_date::text, end_date::text, is_active, created_at, updated_at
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
		SELECT id, academic_year_id, name, start_date::text, end_date::text, is_active, created_at, updated_at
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
		_, _ = tx.Exec(ctx, `UPDATE academic_years SET is_active = false;`)
		_, _ = tx.Exec(ctx, `UPDATE semesters SET is_active = false;`)
	}

	var newYear models.AcademicYear
	insertYearSQL := `
		INSERT INTO academic_years (name, start_date, end_date, is_active)
		VALUES ($1, $2, $3, $4)
		RETURNING id, name, start_date::text, end_date::text, is_active, created_at, updated_at;
	`
	if err := tx.QueryRow(ctx, insertYearSQL, req.Name, req.StartDate, req.EndDate, req.IsActive).
		Scan(&newYear.ID, &newYear.Name, &newYear.StartDate, &newYear.EndDate, &newYear.IsActive, &newYear.CreatedAt, &newYear.UpdatedAt); err != nil {
		return nil, fmt.Errorf("gagal menambahkan tahun ajaran: %w", err)
	}

	// Buat otomatis 2 semester standar SMP (Ganjil & Genap)
	insertSemSQL := `
		INSERT INTO semesters (academic_year_id, name, start_date, end_date, is_active)
		VALUES 
			($1, 'Ganjil', $2, $3, $4),
			($1, 'Genap', $5, $6, false)
		RETURNING id, academic_year_id, name, start_date::text, end_date::text, is_active, created_at, updated_at;
	`
	// Perkiraan tanggal tengah semester
	startDate, _ := time.Parse("2006-01-02", req.StartDate)
	midDate := startDate.AddDate(0, 5, 0)
	midDatePlus1 := midDate.AddDate(0, 0, 1)

	semRows, err := tx.Query(ctx, insertSemSQL,
		newYear.ID,
		req.StartDate, midDate.Format("2006-01-02"), req.IsActive,
		midDatePlus1.Format("2006-01-02"), req.EndDate,
	)
	if err == nil {
		defer semRows.Close()
		for semRows.Next() {
			var s models.Semester
			if err := semRows.Scan(&s.ID, &s.AcademicYearID, &s.Name, &s.StartDate, &s.EndDate, &s.IsActive, &s.CreatedAt, &s.UpdatedAt); err == nil {
				newYear.Semesters = append(newYear.Semesters, s)
			}
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &newYear, nil
}

func (r *AcademicRepository) SetActiveAcademicYear(ctx context.Context, yearID string) error {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, _ = tx.Exec(ctx, `UPDATE academic_years SET is_active = false;`)
	res, err := tx.Exec(ctx, `UPDATE academic_years SET is_active = true WHERE id = $1;`, yearID)
	if err != nil {
		return err
	}
	if res.RowsAffected() == 0 {
		return errors.New("tahun ajaran tidak ditemukan")
	}

	// Otomatis aktifkan semester Ganjil dari tahun ajaran ini
	_, _ = tx.Exec(ctx, `UPDATE semesters SET is_active = false;`)
	_, _ = tx.Exec(ctx, `
		UPDATE semesters SET is_active = true 
		WHERE id = (SELECT id FROM semesters WHERE academic_year_id = $1 ORDER BY start_date ASC LIMIT 1);
	`, yearID)

	return tx.Commit(ctx)
}

func (r *AcademicRepository) SetActiveSemester(ctx context.Context, semesterID string) error {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, _ = tx.Exec(ctx, `UPDATE semesters SET is_active = false;`)
	res, err := tx.Exec(ctx, `UPDATE semesters SET is_active = true WHERE id = $1;`, semesterID)
	if err != nil {
		return err
	}
	if res.RowsAffected() == 0 {
		return errors.New("semester tidak ditemukan")
	}

	// Sinkronkan tahun ajaran terkait menjadi aktif
	_, _ = tx.Exec(ctx, `
		UPDATE academic_years SET is_active = true 
		WHERE id = (SELECT academic_year_id FROM semesters WHERE id = $1);
	`, semesterID)

	return tx.Commit(ctx)
}

// ============================================================================
// 2. PROGRAM SEKOLAH / DEPARTEMEN
// ============================================================================

func (r *AcademicRepository) GetDepartments(ctx context.Context) ([]models.Department, error) {
	query := `
		SELECT 
			d.id, d.code, d.name, d.head_teacher_id::text,
			COALESCE(u.full_name, '') as head_teacher_name,
			COALESCE(tp.employee_number, '') as head_teacher_nip,
			d.created_at, d.updated_at,
			COUNT(DISTINCT c.id) FILTER (WHERE c.deleted_at IS NULL) as active_classes_count,
			COUNT(DISTINCT cs.student_id) FILTER (WHERE cs.academic_status = 'active') as total_students_count
		FROM departments d
		LEFT JOIN teacher_profiles tp ON d.head_teacher_id = tp.id
		LEFT JOIN users u ON tp.user_id = u.id
		LEFT JOIN classes c ON d.id = c.department_id AND c.deleted_at IS NULL
		LEFT JOIN class_students cs ON c.id = cs.class_id AND cs.academic_status = 'active'
		GROUP BY d.id, d.code, d.name, d.head_teacher_id, u.full_name, tp.employee_number, d.created_at, d.updated_at
		ORDER BY d.code ASC;
	`
	rows, err := r.db.Pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil program sekolah: %w", err)
	}
	defer rows.Close()

	var deps []models.Department
	for rows.Next() {
		var d models.Department
		var headTeacherID *string
		if err := rows.Scan(
			&d.ID, &d.Code, &d.Name, &headTeacherID,
			&d.HeadTeacherName, &d.HeadTeacherNIP,
			&d.CreatedAt, &d.UpdatedAt,
			&d.ActiveClassesCount, &d.TotalStudentsCount,
		); err != nil {
			return nil, err
		}
		d.HeadTeacherID = headTeacherID
		deps = append(deps, d)
	}
	return deps, nil
}

func (r *AcademicRepository) CreateDepartment(ctx context.Context, req *models.CreateDepartmentRequest) (*models.Department, error) {
	query := `
		INSERT INTO departments (code, name)
		VALUES ($1, $2)
		RETURNING id, code, name, created_at, updated_at;
	`
	var d models.Department
	if err := r.db.Pool.QueryRow(ctx, query, strings.ToUpper(strings.TrimSpace(req.Code)), strings.TrimSpace(req.Name)).
		Scan(&d.ID, &d.Code, &d.Name, &d.CreatedAt, &d.UpdatedAt); err != nil {
		return nil, fmt.Errorf("gagal menambahkan program: %w", err)
	}
	return &d, nil
}

func (r *AcademicRepository) UpdateDepartment(ctx context.Context, id string, req *models.UpdateDepartmentRequest) (*models.Department, error) {
	var teacherProfileID *string
	if req.HeadTeacherID != nil && strings.TrimSpace(*req.HeadTeacherID) != "" {
		teacherProfileID = r.resolveTeacherProfileID(ctx, req.HeadTeacherID)
	}

	query := `
		UPDATE departments
		SET name = COALESCE(NULLIF($1, ''), name),
			head_teacher_id = $2,
			updated_at = NOW()
		WHERE id = $3
		RETURNING id;
	`
	var deptID string
	if err := r.db.Pool.QueryRow(ctx, query, strings.TrimSpace(req.Name), teacherProfileID, id).Scan(&deptID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("program sekolah tidak ditemukan")
		}
		return nil, fmt.Errorf("gagal memperbarui program sekolah: %w", err)
	}

	deps, err := r.GetDepartments(ctx)
	if err != nil {
		return nil, err
	}
	for _, d := range deps {
		if d.ID == deptID {
			return &d, nil
		}
	}
	return nil, errors.New("program sekolah tidak ditemukan")
}

// ============================================================================
// 3. ROMBONGAN BELAJAR (CLASSES)
// ============================================================================

func (r *AcademicRepository) GetClasses(ctx context.Context, semesterID, departmentID string, gradeLevel int) ([]models.Class, error) {
	query := `
		SELECT 
			c.id, c.semester_id, c.department_id, c.homeroom_teacher_id, c.grade_level, c.name,
			c.created_at, c.updated_at, c.deleted_at,
			d.code as department_code, d.name as department_name,
			s.name as semester_name, ay.name as academic_year_name,
			COALESCE(u.full_name, '') as homeroom_teacher_name,
			COALESCE(tp.employee_number, '') as homeroom_teacher_nip,
			COUNT(DISTINCT cs.id) as student_count
		FROM classes c
		JOIN departments d ON c.department_id = d.id
		JOIN semesters s ON c.semester_id = s.id
		JOIN academic_years ay ON s.academic_year_id = ay.id
		LEFT JOIN teacher_profiles tp ON c.homeroom_teacher_id = tp.id
		LEFT JOIN users u ON tp.user_id = u.id
		LEFT JOIN class_students cs ON c.id = cs.class_id AND cs.academic_status = 'active'
		WHERE c.deleted_at IS NULL
	`
	var args []interface{}
	idx := 1

	if semesterID != "" {
		query += fmt.Sprintf(" AND c.semester_id = $%d", idx)
		args = append(args, semesterID)
		idx++
	}
	if departmentID != "" {
		query += fmt.Sprintf(" AND c.department_id = $%d", idx)
		args = append(args, departmentID)
		idx++
	}
	if gradeLevel > 0 {
		query += fmt.Sprintf(" AND c.grade_level = $%d", idx)
		args = append(args, gradeLevel)
		idx++
	}

	query += `
		GROUP BY c.id, c.semester_id, c.department_id, c.homeroom_teacher_id, c.grade_level, c.name,
		         c.created_at, c.updated_at, c.deleted_at, d.code, d.name, s.name, ay.name, u.full_name, tp.employee_number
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
			&c.ID, &c.SemesterID, &c.DepartmentID, &c.HomeroomTeacherID, &c.GradeLevel, &c.Name,
			&c.CreatedAt, &c.UpdatedAt, &c.DeletedAt,
			&c.DepartmentCode, &c.DepartmentName,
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
			c.id, c.semester_id, c.department_id, c.homeroom_teacher_id, c.grade_level, c.name,
			c.created_at, c.updated_at, c.deleted_at,
			d.code as department_code, d.name as department_name,
			s.name as semester_name, ay.name as academic_year_name,
			COALESCE(u.full_name, '') as homeroom_teacher_name,
			COALESCE(tp.employee_number, '') as homeroom_teacher_nip,
			COUNT(DISTINCT cs.id) as student_count
		FROM classes c
		JOIN departments d ON c.department_id = d.id
		JOIN semesters s ON c.semester_id = s.id
		JOIN academic_years ay ON s.academic_year_id = ay.id
		LEFT JOIN teacher_profiles tp ON c.homeroom_teacher_id = tp.id
		LEFT JOIN users u ON tp.user_id = u.id
		LEFT JOIN class_students cs ON c.id = cs.class_id AND cs.academic_status = 'active'
		WHERE c.id = $1 AND c.deleted_at IS NULL
		GROUP BY c.id, c.semester_id, c.department_id, c.homeroom_teacher_id, c.grade_level, c.name,
		         c.created_at, c.updated_at, c.deleted_at, d.code, d.name, s.name, ay.name, u.full_name, tp.employee_number;
	`
	var c models.Class
	if err := r.db.Pool.QueryRow(ctx, query, id).Scan(
		&c.ID, &c.SemesterID, &c.DepartmentID, &c.HomeroomTeacherID, &c.GradeLevel, &c.Name,
		&c.CreatedAt, &c.UpdatedAt, &c.DeletedAt,
		&c.DepartmentCode, &c.DepartmentName,
		&c.SemesterName, &c.AcademicYearName,
		&c.HomeroomTeacherName, &c.HomeroomTeacherNIP,
		&c.StudentCount,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("kelas rombel tidak ditemukan")
		}
		return nil, err
	}
	return &c, nil
}

func (r *AcademicRepository) resolveTeacherProfileID(ctx context.Context, inputID *string) *string {
	if inputID == nil || strings.TrimSpace(*inputID) == "" {
		return nil
	}
	cleanID := strings.TrimSpace(*inputID)
	var resolvedID string
	query := `SELECT id::text FROM teacher_profiles WHERE id::text = $1 OR user_id::text = $1 LIMIT 1;`
	if err := r.db.Pool.QueryRow(ctx, query, cleanID).Scan(&resolvedID); err == nil {
		return &resolvedID
	}

	// Jika inputID adalah users.id dengan role teacher namun profilnya belum dibuat
	var userRole string
	roleCheckQuery := `
		SELECT r.name 
		FROM users u 
		JOIN user_roles ur ON u.id = ur.user_id 
		JOIN roles r ON ur.role_id = r.id 
		WHERE u.id::text = $1 AND r.name = 'teacher' 
		LIMIT 1;
	`
	if err := r.db.Pool.QueryRow(ctx, roleCheckQuery, cleanID).Scan(&userRole); err == nil {
		insertProfileQuery := `
			INSERT INTO teacher_profiles (user_id, specialization) 
			VALUES ($1::uuid, 'Guru') 
			ON CONFLICT (user_id) DO UPDATE SET updated_at = CURRENT_TIMESTAMP
			RETURNING id::text;
		`
		if err := r.db.Pool.QueryRow(ctx, insertProfileQuery, cleanID).Scan(&resolvedID); err == nil {
			return &resolvedID
		}
	}

	return nil
}

func (r *AcademicRepository) GetTeachers(ctx context.Context) ([]models.TeacherOption, error) {
	// Pastikan semua user berstatus aktif dengan role 'teacher' memiliki profil di teacher_profiles
	_, _ = r.db.Pool.Exec(ctx, `
		INSERT INTO teacher_profiles (user_id, specialization)
		SELECT u.id, 'Guru'
		FROM users u
		JOIN user_roles ur ON u.id = ur.user_id
		JOIN roles r ON ur.role_id = r.id AND r.name = 'teacher'
		WHERE u.deleted_at IS NULL AND u.status = 'active'
		ON CONFLICT (user_id) DO NOTHING;
	`)

	query := `
		SELECT tp.id::text, tp.user_id::text, u.full_name, COALESCE(tp.employee_number, ''), COALESCE(tp.specialization, 'Guru')
		FROM teacher_profiles tp
		JOIN users u ON tp.user_id = u.id
		WHERE u.deleted_at IS NULL AND u.status = 'active'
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

func (r *AcademicRepository) CreateClass(ctx context.Context, req *models.CreateClassRequest) (*models.Class, error) {
	resolvedTeacherID := r.resolveTeacherProfileID(ctx, req.HomeroomTeacherID)
	query := `
		INSERT INTO classes (semester_id, department_id, homeroom_teacher_id, grade_level, name)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id;
	`
	var classID string
	if err := r.db.Pool.QueryRow(ctx, query, req.SemesterID, req.DepartmentID, resolvedTeacherID, req.GradeLevel, strings.TrimSpace(req.Name)).
		Scan(&classID); err != nil {
		return nil, fmt.Errorf("gagal membuat rombel kelas: %w", err)
	}

	return r.GetClassByID(ctx, classID)
}

func (r *AcademicRepository) UpdateClass(ctx context.Context, id string, req *models.UpdateClassRequest) (*models.Class, error) {
	var query string
	var args []interface{}

	if req.HomeroomTeacherID != nil {
		resolvedTeacherID := r.resolveTeacherProfileID(ctx, req.HomeroomTeacherID)
		query = `
			UPDATE classes
			SET homeroom_teacher_id = $1,
			    name = COALESCE($2, name),
			    updated_at = NOW()
			WHERE id = $3 AND deleted_at IS NULL
			RETURNING id;
		`
		args = []interface{}{resolvedTeacherID, req.Name, id}
	} else {
		query = `
			UPDATE classes
			SET name = COALESCE($1, name),
			    updated_at = NOW()
			WHERE id = $2 AND deleted_at IS NULL
			RETURNING id;
		`
		args = []interface{}{req.Name, id}
	}

	var classID string
	if err := r.db.Pool.QueryRow(ctx, query, args...).Scan(&classID); err != nil {
		return nil, fmt.Errorf("gagal memperbarui rombel kelas: %w", err)
	}
	return r.GetClassByID(ctx, classID)
}

func (r *AcademicRepository) DeleteClass(ctx context.Context, id string) error {
	var className string
	err := r.db.Pool.QueryRow(ctx, "SELECT name FROM classes WHERE id = $1", id).Scan(&className)
	if err != nil {
		return errors.New("kelas rombel tidak ditemukan")
	}

	// 1. Cek apakah masih ada siswa aktif di rombel ini
	var activeStudents int
	_ = r.db.Pool.QueryRow(ctx, `
		SELECT COUNT(*) 
		FROM class_students 
		WHERE class_id = $1 AND academic_status = 'active'
	`, id).Scan(&activeStudents)
	if activeStudents > 0 {
		return fmt.Errorf("rombel %s tidak dapat dihapus karena masih menampung %d siswa aktif. Silakan pindahkan siswa terlebih dahulu melalui menu Pengguna", className, activeStudents)
	}

	// 2. Cek apakah terhubung dengan kursus / modul pembelajaran
	var courseCount int
	_ = r.db.Pool.QueryRow(ctx, `
		SELECT COUNT(*) 
		FROM courses 
		WHERE class_id = $1
	`, id).Scan(&courseCount)
	if courseCount > 0 {
		return fmt.Errorf("rombel %s tidak dapat dihapus karena masih terhubung dengan %d kursus/mata pelajaran pembelajaran. Silakan hapus atau alihkan kursus terkait terlebih dahulu", className, courseCount)
	}

	// 3. Cek apakah ada rekam jejak audit promosi / kelulusan resmi
	var promoCount int
	_ = r.db.Pool.QueryRow(ctx, `
		SELECT COUNT(*) 
		FROM student_promotions 
		WHERE from_class_id = $1 OR to_class_id = $1
	`, id).Scan(&promoCount)
	if promoCount > 0 {
		return fmt.Errorf("rombel %s tidak dapat dihapus karena tercatat dalam %d rekam jejak audit kenaikan kelas / kelulusan dewan guru. Demi integritas jejak rapor, rombel ini disarankan tetap disimpan sebagai arsip akademik atau digunakan kembali pada tahun ajaran berikutnya", className, promoCount)
	}

	// 4. Eksekusi penghapusan rombel (akan meng-cascade class_students yang non-aktif jika ada)
	query := `DELETE FROM classes WHERE id = $1;`
	res, err := r.db.Pool.Exec(ctx, query, id)
	if err != nil {
		if strings.Contains(err.Error(), "violates foreign key constraint") || strings.Contains(err.Error(), "23503") || strings.Contains(err.Error(), "23001") {
			return fmt.Errorf("rombel %s tidak dapat dihapus karena masih memiliki keterkaitan data akademik lain di dalam sistem", className)
		}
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
			cs.id, cs.class_id, cs.student_id, cs.academic_status, cs.enrolled_at, cs.promoted_at, COALESCE(cs.notes, ''),
			u.full_name, COALESCE(sp.student_number, ''), COALESCE(sp.gender, '-'), sp.current_grade_level
		FROM class_students cs
		JOIN student_profiles sp ON cs.student_id = sp.id
		JOIN users u ON sp.user_id = u.id
		WHERE cs.class_id = $1 AND u.deleted_at IS NULL
		ORDER BY u.full_name ASC;
	`
	rows, err := r.db.Pool.Query(ctx, query, classID)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil daftar siswa rombel: %w", err)
	}
	defer rows.Close()

	var students []models.ClassStudent
	for rows.Next() {
		var s models.ClassStudent
		if err := rows.Scan(
			&s.ID, &s.ClassID, &s.StudentID, &s.AcademicStatus, &s.EnrolledAt, &s.PromotedAt, &s.Notes,
			&s.StudentName, &s.StudentNISN, &s.Gender, &s.GradeLevel,
		); err != nil {
			return nil, err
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
		INSERT INTO class_students (class_id, student_id, academic_status, enrolled_at)
		VALUES ($1, $2, 'active', NOW())
		ON CONFLICT (class_id, student_id) DO UPDATE SET academic_status = 'active';
	`
	count := 0
	for _, sid := range studentProfileIDs {
		if strings.TrimSpace(sid) == "" {
			continue
		}
		if _, err := tx.Exec(ctx, query, classID, sid); err == nil {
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
	err := r.db.Pool.QueryRow(ctx, `SELECT grade_level FROM classes WHERE id = $1 AND deleted_at IS NULL;`, classID).Scan(&gradeLevel)
	if err != nil {
		return nil, errors.New("kelas rombel tidak ditemukan")
	}

	query := `
		SELECT 
			sp.id::text, $1::text, sp.id::text, 'active', NOW(), NULL, '',
			u.full_name, COALESCE(sp.student_number, ''), COALESCE(sp.gender, '-'), sp.current_grade_level
		FROM student_profiles sp
		JOIN users u ON sp.user_id = u.id
		WHERE sp.current_grade_level = $2 
		  AND u.deleted_at IS NULL
		  AND u.status = 'active'
		  AND sp.id NOT IN (
		      SELECT student_id FROM class_students WHERE class_id = $1::uuid
		  )
		ORDER BY u.full_name ASC;
	`
	rows, err := r.db.Pool.Query(ctx, query, classID, gradeLevel)
	if err != nil {
		return nil, fmt.Errorf("gagal memuat daftar siswa tersedia: %w", err)
	}
	defer rows.Close()

	var students []models.ClassStudent
	for rows.Next() {
		var s models.ClassStudent
		if err := rows.Scan(
			&s.ID, &s.ClassID, &s.StudentID, &s.AcademicStatus, &s.EnrolledAt, &s.PromotedAt, &s.Notes,
			&s.StudentName, &s.StudentNISN, &s.Gender, &s.GradeLevel,
		); err != nil {
			return nil, err
		}
		students = append(students, s)
	}
	return students, nil
}

// ============================================================================
// 4. MATA PELAJARAN (SUBJECTS)
// ============================================================================

func (r *AcademicRepository) GetSubjects(ctx context.Context) ([]models.Subject, error) {
	query := `
		SELECT id, code, name, created_at, updated_at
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
		if err := rows.Scan(&s.ID, &s.Code, &s.Name, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		subjects = append(subjects, s)
	}
	return subjects, nil
}

func (r *AcademicRepository) CreateSubject(ctx context.Context, req *models.CreateSubjectRequest) (*models.Subject, error) {
	query := `
		INSERT INTO subjects (code, name)
		VALUES ($1, $2)
		RETURNING id, code, name, created_at, updated_at;
	`
	var s models.Subject
	if err := r.db.Pool.QueryRow(ctx, query, strings.ToUpper(strings.TrimSpace(req.Code)), strings.TrimSpace(req.Name)).
		Scan(&s.ID, &s.Code, &s.Name, &s.CreatedAt, &s.UpdatedAt); err != nil {
		return nil, fmt.Errorf("gagal menambahkan mata pelajaran: %w", err)
	}
	return &s, nil
}

func (r *AcademicRepository) GetSubjectByID(ctx context.Context, id string) (*models.Subject, error) {
	query := `
		SELECT id, code, name, created_at, updated_at
		FROM subjects
		WHERE id = $1;
	`
	var s models.Subject
	if err := r.db.Pool.QueryRow(ctx, query, id).Scan(&s.ID, &s.Code, &s.Name, &s.CreatedAt, &s.UpdatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("mata pelajaran tidak ditemukan")
		}
		return nil, err
	}
	return &s, nil
}

func (r *AcademicRepository) UpdateSubject(ctx context.Context, id string, req *models.UpdateSubjectRequest) (*models.Subject, error) {
	query := `
		UPDATE subjects
		SET code = $1, name = $2, updated_at = NOW()
		WHERE id = $3
		RETURNING id, code, name, created_at, updated_at;
	`
	var s models.Subject
	if err := r.db.Pool.QueryRow(ctx, query, strings.ToUpper(strings.TrimSpace(req.Code)), strings.TrimSpace(req.Name), id).
		Scan(&s.ID, &s.Code, &s.Name, &s.CreatedAt, &s.UpdatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("mata pelajaran tidak ditemukan")
		}
		return nil, fmt.Errorf("gagal memperbarui mata pelajaran: %w", err)
	}
	return &s, nil
}

func (r *AcademicRepository) DeleteSubject(ctx context.Context, id string) error {
	var courseCount int
	err := r.db.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM courses WHERE subject_id = $1`, id).Scan(&courseCount)
	if err == nil && courseCount > 0 {
		return fmt.Errorf("mata pelajaran tidak dapat dihapus karena sedang digunakan dalam %d ruang belajar kursus", courseCount)
	}

	query := `DELETE FROM subjects WHERE id = $1;`
	res, err := r.db.Pool.Exec(ctx, query, id)
	if err != nil {
		return err
	}
	if res.RowsAffected() == 0 {
		return errors.New("mata pelajaran tidak ditemukan")
	}
	return nil
}

// ============================================================================
// 5. MESIN KENAIKAN KELAS & KELULUSAN SMP (PROMOTION ENGINE)
// ============================================================================

func (r *AcademicRepository) GetPromotionCandidates(ctx context.Context, classID string) ([]models.PromotionCandidate, error) {
	query := `
		SELECT 
			sp.id as student_id, u.id as user_id, u.full_name, 
			COALESCE(sp.student_number, '') as student_number, 
			COALESCE(sp.gender, '-') as gender, 
			sp.current_grade_level, 
			cs.academic_status, cs.enrolled_at, cs.promoted_at
		FROM class_students cs
		JOIN student_profiles sp ON cs.student_id = sp.id
		JOIN users u ON sp.user_id = u.id
		WHERE cs.class_id = $1 AND cs.academic_status = 'active' AND u.deleted_at IS NULL
		ORDER BY u.full_name ASC;
	`
	rows, err := r.db.Pool.Query(ctx, query, classID)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil kandidat kenaikan kelas: %w", err)
	}
	defer rows.Close()

	var candidates []models.PromotionCandidate
	for rows.Next() {
		var c models.PromotionCandidate
		if err := rows.Scan(
			&c.StudentID, &c.UserID, &c.FullName, &c.StudentNumber, &c.Gender,
			&c.CurrentGradeLevel, &c.AcademicStatus, &c.EnrolledAt, &c.PromotedAt,
		); err != nil {
			return nil, err
		}
		candidates = append(candidates, c)
	}
	return candidates, nil
}

func (r *AcademicRepository) ExecutePromotion(ctx context.Context, req *models.ExecutePromotionRequest, processedByUserID string) (*models.PromotionExecutionResult, error) {
	if len(req.StudentIDs) == 0 {
		return nil, errors.New("tidak ada siswa yang dipilih untuk diproses")
	}

	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	// Validasi from_class
	var fromClassName string
	var fromGradeLevel int
	err = tx.QueryRow(ctx, `SELECT name, grade_level FROM classes WHERE id = $1;`, req.FromClassID).
		Scan(&fromClassName, &fromGradeLevel)
	if err != nil {
		return nil, errors.New("rombel kelas asal tidak valid")
	}

	var toClassName string
	if req.ToClassID != nil && *req.ToClassID != "" {
		_ = tx.QueryRow(ctx, `SELECT name FROM classes WHERE id = $1;`, *req.ToClassID).Scan(&toClassName)
	}

	decisionDate := req.DecisionDate
	if decisionDate == "" {
		decisionDate = time.Now().Format("2006-01-02")
	}

	result := &models.PromotionExecutionResult{
		TotalProcessed: len(req.StudentIDs),
		ActionType:     req.ActionType,
		FromClassName:  fromClassName,
		ToClassName:    toClassName,
		SuccessCount:   0,
		FailedCount:    0,
	}

	// Tentukan status untuk class_students
	classAcademicStatus := "promoted"
	if req.ActionType == "retain" {
		classAcademicStatus = "retained"
	} else if req.ActionType == "graduate" {
		classAcademicStatus = "graduated"
	}

	insertPromotionLogSQL := `
		INSERT INTO student_promotions (student_id, academic_year_id, from_class_id, to_class_id, action_type, decision_date, processed_by, notes)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8);
	`

	updateClassStudentSQL := `
		UPDATE class_students
		SET academic_status = $1, promoted_at = NOW(), notes = $2
		WHERE class_id = $3 AND student_id = $4;
	`

	insertNewClassStudentSQL := `
		INSERT INTO class_students (class_id, student_id, academic_status, enrolled_at)
		VALUES ($1, $2, 'active', NOW())
		ON CONFLICT (class_id, student_id) DO UPDATE SET academic_status = 'active';
	`

	for _, studentProfileID := range req.StudentIDs {
		// 1. Simpan catatan audit jejak ke student_promotions
		var toClassParam interface{} = nil
		if req.ToClassID != nil && *req.ToClassID != "" {
			toClassParam = *req.ToClassID
		}

		var processedByParam interface{} = nil
		if processedByUserID != "" {
			if _, pErr := uuid.Parse(processedByUserID); pErr == nil {
				processedByParam = processedByUserID
			}
		}

		_, pErr := tx.Exec(ctx, insertPromotionLogSQL,
			studentProfileID, req.AcademicYearID, req.FromClassID, toClassParam,
			req.ActionType, decisionDate, processedByParam, req.Notes,
		)
		if pErr != nil {
			result.FailedCount++
			result.Errors = append(result.Errors, fmt.Sprintf("Siswa %s gagal dicatat audit: %v", studentProfileID, pErr))
			continue
		}

		// 2. Perbarui status rombel sebelumnya di class_students
		_, _ = tx.Exec(ctx, updateClassStudentSQL, classAcademicStatus, req.Notes, req.FromClassID, studentProfileID)

		// 3. Tangani logika sesuai tipe aksi
		switch req.ActionType {
		case "promote":
			// Jika kelas baru ditentukan, daftarkan siswa ke kelas baru
			if req.ToClassID != nil && *req.ToClassID != "" {
				_, _ = tx.Exec(ctx, insertNewClassStudentSQL, *req.ToClassID, studentProfileID)
			}
			// Naikkan tingkat kelas profil (maksimal kelas 9 SMP)
			_, _ = tx.Exec(ctx, `
				UPDATE student_profiles 
				SET current_grade_level = LEAST(current_grade_level + 1, 9),
				    updated_at = NOW()
				WHERE id = $1;
			`, studentProfileID)

		case "retain":
			// Jika rombel baru ditentukan (mengulang di rombel tahun ajaran baru)
			if req.ToClassID != nil && *req.ToClassID != "" {
				_, _ = tx.Exec(ctx, insertNewClassStudentSQL, *req.ToClassID, studentProfileID)
			}
			// Tingkat kelas profil tidak berubah

		case "graduate":
			// Tandai lulus di profil siswa
			_, _ = tx.Exec(ctx, `
				UPDATE student_profiles 
				SET enrollment_status = 'graduated',
				    graduation_date = $1,
				    updated_at = NOW()
				WHERE id = $2;
			`, decisionDate, studentProfileID)
		}

		result.SuccessCount++
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("gagal mengeksekusi kenaikan kelas: %w", err)
	}

	return result, nil
}

func (r *AcademicRepository) GetPromotionHistory(ctx context.Context, academicYearID, fromClassID string, limit int) ([]models.StudentPromotion, error) {
	if limit <= 0 || limit > 1000 {
		limit = 500
	}

	query := `
		SELECT 
			sp.id, sp.student_id, sp.academic_year_id, sp.from_class_id, sp.to_class_id,
			sp.action_type, sp.decision_date::text, sp.processed_by::text, COALESCE(sp.notes, ''), sp.created_at,
			u.full_name as student_name, COALESCE(stu.student_number, '') as student_nisn,
			ay.name as academic_year_name,
			cf.name as from_class_name,
			COALESCE(ct.name, '') as to_class_name,
			COALESCE(pu.full_name, 'Sistem') as processed_by_name
		FROM student_promotions sp
		JOIN student_profiles stu ON sp.student_id = stu.id
		JOIN users u ON stu.user_id = u.id
		JOIN academic_years ay ON sp.academic_year_id = ay.id
		JOIN classes cf ON sp.from_class_id = cf.id
		LEFT JOIN classes ct ON sp.to_class_id = ct.id
		LEFT JOIN users pu ON sp.processed_by = pu.id
		WHERE 1=1
	`
	var args []interface{}
	idx := 1

	if academicYearID != "" {
		query += fmt.Sprintf(" AND sp.academic_year_id = $%d", idx)
		args = append(args, academicYearID)
		idx++
	}
	if fromClassID != "" {
		query += fmt.Sprintf(" AND sp.from_class_id = $%d", idx)
		args = append(args, fromClassID)
		idx++
	}

	query += fmt.Sprintf(" ORDER BY sp.created_at DESC LIMIT $%d;", idx)
	args = append(args, limit)

	rows, err := r.db.Pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil riwayat promosi: %w", err)
	}
	defer rows.Close()

	var list []models.StudentPromotion
	for rows.Next() {
		var item models.StudentPromotion
		var toClass *string
		var processedBy *string
		if err := rows.Scan(
			&item.ID, &item.StudentID, &item.AcademicYearID, &item.FromClassID, &toClass,
			&item.ActionType, &item.DecisionDate, &processedBy, &item.Notes, &item.CreatedAt,
			&item.StudentName, &item.StudentNISN,
			&item.AcademicYearName,
			&item.FromClassName, &item.ToClassName,
			&item.ProcessedByName,
		); err != nil {
			return nil, err
		}
		item.ToClassID = toClass
		item.ProcessedBy = processedBy
		list = append(list, item)
	}
	return list, nil
}

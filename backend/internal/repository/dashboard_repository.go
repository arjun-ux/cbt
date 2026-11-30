package repository

import (
	"context"
	"fmt"
	"strings"

	"cbt-backend/internal/database"
	"cbt-backend/internal/models"
)

type DashboardRepository struct {
	db *database.DB
}

func NewDashboardRepository(db *database.DB) *DashboardRepository {
	return &DashboardRepository{db: db}
}

func (r *DashboardRepository) GetAdminStats(ctx context.Context) (*models.AdminDashboardStats, error) {
	stats := &models.AdminDashboardStats{
		StudentsByGrade: make(map[int]int64),
		Classes:         make([]models.DashboardClassItem, 0),
		SystemStatus: models.DashboardSystemStatus{
			Database:     "SQLite 3 WAL (Dual-Pool Engine)",
			Backend:      "Go Chi v5",
			ServerStatus: "Optimal 100%",
			JWTStatus:    "Aktif (HMAC-SHA256)",
		},
	}

	// 1. Total active students
	studentCountQuery := `SELECT COUNT(*) FROM student_profiles sp JOIN users u ON sp.user_id = u.id WHERE u.status = 'active';`
	if err := r.db.Pool.QueryRow(ctx, studentCountQuery).Scan(&stats.TotalStudents); err != nil {
		return nil, fmt.Errorf("gagal menghitung total siswa: %w", err)
	}

	// 2. Students count grouped by grade
	gradeQuery := `
		SELECT sp.current_grade_level, COUNT(*) 
		FROM student_profiles sp
		JOIN users u ON sp.user_id = u.id
		WHERE u.status = 'active'
		GROUP BY sp.current_grade_level 
		ORDER BY sp.current_grade_level;
	`
	gradeRows, err := r.db.Pool.Query(ctx, gradeQuery)
	if err == nil {
		var gradeSummaries []string
		for gradeRows.Next() {
			var grade int
			var count int64
			if err := gradeRows.Scan(&grade, &count); err == nil {
				stats.StudentsByGrade[grade] = count
				gradeSummaries = append(gradeSummaries, fmt.Sprintf("Kelas %d: %d Siswa", grade, count))
			}
		}
		gradeRows.Close()
		if len(gradeSummaries) > 0 {
			stats.StudentsSummary = strings.Join(gradeSummaries, ", ")
		} else {
			stats.StudentsSummary = "Siswa Aktif Terdaftar"
		}
	} else {
		stats.StudentsSummary = "Siswa Aktif Terdaftar"
	}

	// 3. Total teachers
	teacherCountQuery := `SELECT COUNT(*) FROM teacher_profiles tp JOIN users u ON tp.user_id = u.id WHERE u.status = 'active';`
	if err := r.db.Pool.QueryRow(ctx, teacherCountQuery).Scan(&stats.TotalTeachers); err != nil {
		stats.TotalTeachers = 0
	}
	stats.TeachersSummary = fmt.Sprintf("%d Guru & Pengawas", stats.TotalTeachers)

	// 4. Total subjects
	subjectCountQuery := `SELECT COUNT(*) FROM subjects;`
	_ = r.db.Pool.QueryRow(ctx, subjectCountQuery).Scan(&stats.TotalSubjects)

	// 5. Total Question Banks (replaces departments count)
	qbCountQuery := `SELECT COUNT(*) FROM question_banks;`
	_ = r.db.Pool.QueryRow(ctx, qbCountQuery).Scan(&stats.TotalDepartments)

	// 6. Active academic year and semester
	yearQuery := `
		SELECT 
			ay.id, ay.name, 
			COALESCE(s.id, ''), COALESCE(s.name, ''), COALESCE(s.is_active, 0)
		FROM academic_years ay
		LEFT JOIN semesters s ON ay.id = s.academic_year_id AND s.is_active = 1
		WHERE ay.is_active = 1
		LIMIT 1;
	`
	var yearID, yearName, semID, semName string
	var semActiveInt int
	if err := r.db.Pool.QueryRow(ctx, yearQuery).Scan(&yearID, &yearName, &semID, &semName, &semActiveInt); err == nil {
		stats.ActiveAcademicYear = &models.ActiveYearInfo{
			ID:   yearID,
			Name: yearName,
		}
		if semID != "" {
			stats.ActiveSemester = &models.ActiveSemesterInfo{
				ID:       semID,
				Name:     semName,
				IsActive: semActiveInt == 1,
			}
		}
	}

	// 7. Active classes list
	classQuery := `
		SELECT 
			c.id, c.name, c.grade_level,
			COALESCE(u.full_name, 'Belum Ditentukan') as homeroom_teacher,
			COUNT(cs.student_id) as student_count
		FROM classes c
		LEFT JOIN teacher_profiles tp ON c.homeroom_teacher_id = tp.id
		LEFT JOIN users u ON tp.user_id = u.id
		LEFT JOIN class_students cs ON c.id = cs.class_id AND cs.academic_status = 'active'
		GROUP BY c.id, c.name, c.grade_level, u.full_name
		ORDER BY c.grade_level ASC, c.name ASC;
	`
	classRows, err := r.db.Pool.Query(ctx, classQuery)
	if err == nil {
		var classNames []string
		for classRows.Next() {
			var item models.DashboardClassItem
			if err := classRows.Scan(
				&item.ID, &item.Name, &item.GradeLevel,
				&item.HomeroomTeacher, &item.StudentCount,
			); err == nil {
				item.Code = item.Name
				item.Capacity = 36
				stats.Classes = append(stats.Classes, item)
				classNames = append(classNames, item.Name)
			}
		}
		classRows.Close()
		stats.TotalClasses = int64(len(stats.Classes))
		if len(classNames) > 0 {
			stats.ClassesSummary = strings.Join(classNames, ", ")
		} else {
			stats.ClassesSummary = "Belum ada rombel aktif"
		}
	}

	return stats, nil
}

func (r *DashboardRepository) GetTeacherStats(ctx context.Context, userID string) (*models.TeacherDashboardStats, error) {
	stats := &models.TeacherDashboardStats{
		Classes: make([]models.DashboardClassItem, 0),
	}

	// 1. Info tahun ajaran dan semester aktif
	yearQuery := `
		SELECT 
			ay.id, ay.name, 
			COALESCE(s.id, ''), COALESCE(s.name, ''), COALESCE(s.is_active, 0)
		FROM academic_years ay
		LEFT JOIN semesters s ON ay.id = s.academic_year_id AND s.is_active = 1
		WHERE ay.is_active = 1
		LIMIT 1;
	`
	var yearID, yearName, semID, semName string
	var semActiveInt int
	if err := r.db.Pool.QueryRow(ctx, yearQuery).Scan(&yearID, &yearName, &semID, &semName, &semActiveInt); err == nil {
		stats.ActiveAcademicYear = &models.ActiveYearInfo{
			ID:   yearID,
			Name: yearName,
		}
		if semID != "" {
			stats.ActiveSemester = &models.ActiveSemesterInfo{
				ID:       semID,
				Name:     semName,
				IsActive: semActiveInt == 1,
			}
		}
	}

	// 2. Profil pendidik
	infoQuery := `
		SELECT tp.id, u.full_name, COALESCE(tp.employee_number, ''), COALESCE(tp.specialization, 'Guru & Pengawas')
		FROM teacher_profiles tp
		JOIN users u ON tp.user_id = u.id
		WHERE u.id = $1 OR tp.id = $1
		LIMIT 1;
	`
	var teacherProfileID string
	err := r.db.Pool.QueryRow(ctx, infoQuery, userID).Scan(
		&teacherProfileID, &stats.TeacherName, &stats.NIP, &stats.Specialization,
	)
	if err != nil {
		var fullName string
		_ = r.db.Pool.QueryRow(ctx, `SELECT full_name FROM users WHERE id = $1`, userID).Scan(&fullName)
		if fullName != "" {
			stats.TeacherName = fullName
		} else {
			stats.TeacherName = "Bapak/Ibu Guru"
		}
		stats.Specialization = "Guru & Pengawas Ujian"
	}

	// 3. Rombel binaan
	if teacherProfileID != "" {
		classQuery := `
			SELECT 
				c.id, c.name, c.grade_level,
				COALESCE(u.full_name, 'Belum Ditentukan') as homeroom_teacher,
				COUNT(DISTINCT CASE WHEN cs.academic_status = 'active' THEN cs.student_id END) as student_count
			FROM classes c
			LEFT JOIN teacher_profiles ht ON c.homeroom_teacher_id = ht.id
			LEFT JOIN users u ON ht.user_id = u.id
			LEFT JOIN class_students cs ON c.id = cs.class_id
			WHERE c.homeroom_teacher_id = $1
			GROUP BY c.id, c.name, c.grade_level, u.full_name
			ORDER BY c.grade_level ASC, c.name ASC;
		`
		rows, err := r.db.Pool.Query(ctx, classQuery, teacherProfileID)
		if err == nil {
			for rows.Next() {
				var item models.DashboardClassItem
				if err := rows.Scan(
					&item.ID, &item.Name, &item.GradeLevel,
					&item.HomeroomTeacher, &item.StudentCount,
				); err == nil {
					item.Code = item.Name
					item.Capacity = 36
					stats.Classes = append(stats.Classes, item)
					stats.TotalStudentsCount += item.StudentCount
					if stats.HomeroomClass == nil {
						stats.HomeroomClass = &item
					}
				}
			}
			rows.Close()
			stats.ClassesCount = len(stats.Classes)
		}
	} else {
		fallbackClassQuery := `
			SELECT 
				c.id, c.name, c.grade_level,
				COALESCE(u.full_name, 'Belum Ditentukan') as homeroom_teacher,
				COUNT(DISTINCT CASE WHEN cs.academic_status = 'active' THEN cs.student_id END) as student_count
			FROM classes c
			LEFT JOIN teacher_profiles ht ON c.homeroom_teacher_id = ht.id
			LEFT JOIN users u ON ht.user_id = u.id
			LEFT JOIN class_students cs ON c.id = cs.class_id
			GROUP BY c.id, c.name, c.grade_level, u.full_name
			ORDER BY c.grade_level ASC, c.name ASC;
		`
		rows, err := r.db.Pool.Query(ctx, fallbackClassQuery)
		if err == nil {
			for rows.Next() {
				var item models.DashboardClassItem
				if err := rows.Scan(
					&item.ID, &item.Name, &item.GradeLevel,
					&item.HomeroomTeacher, &item.StudentCount,
				); err == nil {
					item.Code = item.Name
					item.Capacity = 36
					stats.Classes = append(stats.Classes, item)
					stats.TotalStudentsCount += item.StudentCount
				}
			}
			rows.Close()
			stats.ClassesCount = len(stats.Classes)
		}
	}

	return stats, nil
}

func (r *DashboardRepository) GetStudentStats(ctx context.Context, userID string) (*models.StudentDashboardStats, error) {
	stats := &models.StudentDashboardStats{
		ClassName:       "Belum Ditentukan",
		HomeroomTeacher: "Belum Ditentukan",
	}

	query := `
		SELECT 
			u.full_name,
			COALESCE(sp.student_number, ''),
			COALESCE(c.name, 'Belum Ditentukan'),
			COALESCE(sp.current_grade_level, 7),
			COALESCE(ht_user.full_name, 'Belum Ditentukan'),
			COALESCE((SELECT COUNT(*) FROM class_students WHERE class_id = c.id AND academic_status = 'active'), 0) as total_classmates
		FROM student_profiles sp
		JOIN users u ON sp.user_id = u.id
		LEFT JOIN class_students cs ON sp.id = cs.student_id AND cs.academic_status = 'active'
		LEFT JOIN classes c ON cs.class_id = c.id
		LEFT JOIN teacher_profiles ht_tp ON c.homeroom_teacher_id = ht_tp.id
		LEFT JOIN users ht_user ON ht_tp.user_id = ht_user.id
		WHERE u.id = $1 OR sp.id = $1
		LIMIT 1;
	`
	_ = r.db.Pool.QueryRow(ctx, query, userID).Scan(
		&stats.StudentName,
		&stats.NISN,
		&stats.ClassName,
		&stats.GradeLevel,
		&stats.HomeroomTeacher,
		&stats.TotalClassmates,
	)

	return stats, nil
}

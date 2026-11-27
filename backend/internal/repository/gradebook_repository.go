package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"

	"lms-backend/internal/database"
	"lms-backend/internal/models"
)

// GradebookRepository handles database interactions for Gradebook
type GradebookRepository struct {
	db *database.DB
}

// NewGradebookRepository creates a new instance of GradebookRepository
func NewGradebookRepository(db *database.DB) *GradebookRepository {
	return &GradebookRepository{db: db}
}

// GetGradebookSelectorCourses returns list of courses accessible for gradebook filtering
func (r *GradebookRepository) GetGradebookSelectorCourses(ctx context.Context, userID string, role string, academicYearID string) ([]models.GradebookCourseSelectorItem, error) {
	query := `
		SELECT 
			c.id AS course_id,
			s.id AS subject_id,
			s.name AS subject_name,
			s.code AS subject_code,
			cl.id AS class_id,
			cl.name AS class_name,
			cl.grade_level,
			ay.id AS academic_year_id,
			ay.name AS academic_year_name,
			COALESCE(sem.name, 'Ganjil') AS semester_name,
			tp.id AS teacher_id,
			tu.full_name AS teacher_name,
			(SELECT COUNT(*) FROM grade_items gi WHERE gi.course_id = c.id) AS item_count,
			(SELECT COUNT(*) FROM class_students cs WHERE cs.class_id = cl.id AND cs.academic_status = 'active') AS student_count,
			COALESCE(cgs.is_locked, false) AS is_locked
		FROM courses c
		JOIN subjects s ON c.subject_id = s.id
		JOIN classes cl ON c.class_id = cl.id
		JOIN semesters sem ON cl.semester_id = sem.id
		JOIN academic_years ay ON sem.academic_year_id = ay.id
		LEFT JOIN teacher_profiles tp ON c.teacher_id = tp.id
		LEFT JOIN users tu ON tp.user_id = tu.id
		LEFT JOIN course_grade_settings cgs ON cgs.course_id = c.id
		WHERE c.deleted_at IS NULL
	`

	args := []interface{}{}
	argIdx := 1

	if role == "teacher" {
		query += fmt.Sprintf(" AND tp.user_id = $%d", argIdx)
		args = append(args, userID)
		argIdx++
	}

	if academicYearID != "" && academicYearID != "all" {
		query += fmt.Sprintf(" AND ay.id = $%d", argIdx)
		args = append(args, academicYearID)
		argIdx++
	}

	query += ` ORDER BY cl.grade_level ASC, cl.name ASC, s.name ASC`

	rows, err := r.db.Pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query selector courses: %w", err)
	}
	defer rows.Close()

	items := []models.GradebookCourseSelectorItem{}
	for rows.Next() {
		var item models.GradebookCourseSelectorItem
		err := rows.Scan(
			&item.CourseID,
			&item.SubjectID,
			&item.SubjectName,
			&item.SubjectCode,
			&item.ClassID,
			&item.ClassName,
			&item.GradeLevel,
			&item.AcademicYearID,
			&item.AcademicYearName,
			&item.SemesterName,
			&item.TeacherID,
			&item.TeacherName,
			&item.ItemCount,
			&item.StudentCount,
			&item.IsLocked,
		)
		if err != nil {
			return nil, fmt.Errorf("scan selector course row: %w", err)
		}
		items = append(items, item)
	}

	return items, nil
}

// GetGradebookOverview retrieves complete gradebook ledger data for a course
func (r *GradebookRepository) GetGradebookOverview(ctx context.Context, courseID string) (*models.GradebookOverviewResponse, error) {
	// 1. Fetch Course details
	courseQuery := `
		SELECT 
			c.id, s.id, s.name, s.code,
			cl.id, cl.name, cl.grade_level,
			ay.id, ay.name, COALESCE(sem.name, 'Ganjil'),
			tp.id, tu.full_name
		FROM courses c
		JOIN subjects s ON c.subject_id = s.id
		JOIN classes cl ON c.class_id = cl.id
		JOIN semesters sem ON cl.semester_id = sem.id
		JOIN academic_years ay ON sem.academic_year_id = ay.id
		LEFT JOIN teacher_profiles tp ON c.teacher_id = tp.id
		LEFT JOIN users tu ON tp.user_id = tu.id
		WHERE c.id = $1 AND c.deleted_at IS NULL
	`

	var resp models.GradebookOverviewResponse
	err := r.db.Pool.QueryRow(ctx, courseQuery, courseID).Scan(
		&resp.CourseID,
		&resp.SubjectID,
		&resp.SubjectName,
		&resp.SubjectCode,
		&resp.ClassID,
		&resp.ClassName,
		&resp.GradeLevel,
		&resp.AcademicYearID,
		&resp.AcademicYearName,
		&resp.SemesterName,
		&resp.TeacherID,
		&resp.TeacherName,
	)
	if err != nil {
		return nil, fmt.Errorf("fetch course overview: %w", err)
	}

	// 2. Fetch or initialize settings
	settingsQuery := `
		SELECT id, course_id, kkm, formative_weight, summative_weight, calculation_mode, is_locked, locked_at, locked_by, created_at, updated_at
		FROM course_grade_settings
		WHERE course_id = $1
	`
	var s models.CourseGradeSettings
	err = r.db.Pool.QueryRow(ctx, settingsQuery, courseID).Scan(
		&s.ID, &s.CourseID, &s.KKM, &s.FormativeWeight, &s.SummativeWeight,
		&s.CalculationMode, &s.IsLocked, &s.LockedAt, &s.LockedBy,
		&s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) || err.Error() == "no rows in result set" {
			// Auto create default settings
			initQuery := `
				INSERT INTO course_grade_settings (course_id, kkm, formative_weight, summative_weight, calculation_mode)
				VALUES ($1, 75.00, 40.00, 60.00, 'weighted')
				RETURNING id, course_id, kkm, formative_weight, summative_weight, calculation_mode, is_locked, locked_at, locked_by, created_at, updated_at
			`
			err = r.db.Pool.QueryRow(ctx, initQuery, courseID).Scan(
				&s.ID, &s.CourseID, &s.KKM, &s.FormativeWeight, &s.SummativeWeight,
				&s.CalculationMode, &s.IsLocked, &s.LockedAt, &s.LockedBy,
				&s.CreatedAt, &s.UpdatedAt,
			)
			if err != nil {
				return nil, fmt.Errorf("create default grade settings: %w", err)
			}
		} else {
			return nil, fmt.Errorf("query grade settings: %w", err)
		}
	}
	resp.Settings = s

	// 3. Fetch Grade Items
	itemsQuery := `
		SELECT id, course_id, name, weight, max_score, item_type, source_id, category, kkm, order_index, metadata, created_at, updated_at
		FROM grade_items
		WHERE course_id = $1
		ORDER BY 
			CASE WHEN category = 'formative' THEN 1 ELSE 2 END ASC,
			order_index ASC,
			created_at ASC
	`
	itemRows, err := r.db.Pool.Query(ctx, itemsQuery, courseID)
	if err != nil {
		return nil, fmt.Errorf("query grade items: %w", err)
	}
	defer itemRows.Close()

	items := []models.GradeItem{}
	for itemRows.Next() {
		var it models.GradeItem
		err := itemRows.Scan(
			&it.ID, &it.CourseID, &it.Name, &it.Weight, &it.MaxScore,
			&it.ItemType, &it.SourceID, &it.Category, &it.KKM,
			&it.OrderIndex, &it.Metadata, &it.CreatedAt, &it.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan grade item: %w", err)
		}
		items = append(items, it)
	}
	resp.Items = items

	// 4. Fetch Students in Class
	studentsQuery := `
		SELECT 
			sp.id AS student_id,
			COALESCE(sp.student_number, '-') AS student_number,
			u.full_name,
			COALESCE(sp.gender, 'L') AS gender
		FROM class_students cs
		JOIN student_profiles sp ON cs.student_id = sp.id
		JOIN users u ON sp.user_id = u.id
		WHERE cs.class_id = $1 AND cs.academic_status = 'active'
		ORDER BY u.full_name ASC
	`
	studRows, err := r.db.Pool.Query(ctx, studentsQuery, resp.ClassID)
	if err != nil {
		return nil, fmt.Errorf("query class students: %w", err)
	}
	defer studRows.Close()

	studentsMap := make(map[string]*models.GradebookLedgerRow)
	orderedStudentIDs := []string{}

	for studRows.Next() {
		var st models.GradebookLedgerRow
		st.Grades = make(map[string]models.GradeCell)
		err := studRows.Scan(&st.StudentID, &st.StudentNumber, &st.FullName, &st.Gender)
		if err != nil {
			return nil, fmt.Errorf("scan student row: %w", err)
		}
		studentsMap[st.StudentID] = &st
		orderedStudentIDs = append(orderedStudentIDs, st.StudentID)
	}

	// 5. Fetch all grades for this course
	if len(items) > 0 && len(orderedStudentIDs) > 0 {
		gradesQuery := `
			SELECT g.grade_item_id, g.student_id, g.score, g.raw_score, g.is_curved, g.notes
			FROM grades g
			JOIN grade_items gi ON g.grade_item_id = gi.id
			WHERE gi.course_id = $1
		`
		gradeRows, err := r.db.Pool.Query(ctx, gradesQuery, courseID)
		if err != nil {
			return nil, fmt.Errorf("query grades: %w", err)
		}
		defer gradeRows.Close()

		for gradeRows.Next() {
			var itemID, studentID string
			var cell models.GradeCell
			err := gradeRows.Scan(&itemID, &studentID, &cell.Score, &cell.RawScore, &cell.IsCurved, &cell.Notes)
			if err != nil {
				return nil, fmt.Errorf("scan grade cell: %w", err)
			}
			cell.GradeItemID = itemID
			if st, exists := studentsMap[studentID]; exists {
				st.Grades[itemID] = cell
			}
		}
	}

	// 6. Compute Formative Avg, Summative Avg, Final Score, Predicate, and Stats
	kkm := resp.Settings.KKM
	formativeWeightTotal := 0.0
	summativeWeightTotal := 0.0
	formativeCount := 0
	summativeCount := 0

	for _, it := range items {
		if it.Category == "formative" {
			formativeWeightTotal += it.Weight
			formativeCount++
		} else {
			summativeWeightTotal += it.Weight
			summativeCount++
		}
	}

	var stats models.GradebookStats
	stats.TotalStudents = len(orderedStudentIDs)
	stats.LowestScore = 100.0
	stats.HighestScore = 0.0
	finalScoreSum := 0.0

	studentsList := []models.GradebookLedgerRow{}

	for _, sID := range orderedStudentIDs {
		st := studentsMap[sID]

		// Formative computation
		formativeScoreSum := 0.0
		for _, it := range items {
			if it.Category == "formative" {
				score := 0.0
				if g, ok := st.Grades[it.ID]; ok {
					score = g.Score
				}
				if resp.Settings.CalculationMode == "weighted" && formativeWeightTotal > 0 {
					formativeScoreSum += score * (it.Weight / formativeWeightTotal)
				} else {
					formativeScoreSum += score
				}
			}
		}
		if resp.Settings.CalculationMode == "weighted" {
			st.FormativeAvg = roundToTwoDecimals(formativeScoreSum)
		} else if formativeCount > 0 {
			st.FormativeAvg = roundToTwoDecimals(formativeScoreSum / float64(formativeCount))
		}

		// Summative computation
		summativeScoreSum := 0.0
		for _, it := range items {
			if it.Category == "summative" {
				score := 0.0
				if g, ok := st.Grades[it.ID]; ok {
					score = g.Score
				}
				if resp.Settings.CalculationMode == "weighted" && summativeWeightTotal > 0 {
					summativeScoreSum += score * (it.Weight / summativeWeightTotal)
				} else {
					summativeScoreSum += score
				}
			}
		}
		if resp.Settings.CalculationMode == "weighted" {
			st.SummativeAvg = roundToTwoDecimals(summativeScoreSum)
		} else if summativeCount > 0 {
			st.SummativeAvg = roundToTwoDecimals(summativeScoreSum / float64(summativeCount))
		}

		// Final score computation
		if len(items) == 0 {
			st.FinalScore = 0.0
		} else if formativeCount > 0 && summativeCount > 0 {
			totalWeights := resp.Settings.FormativeWeight + resp.Settings.SummativeWeight
			if totalWeights > 0 {
				st.FinalScore = roundToTwoDecimals((st.FormativeAvg*resp.Settings.FormativeWeight + st.SummativeAvg*resp.Settings.SummativeWeight) / totalWeights)
			} else {
				st.FinalScore = roundToTwoDecimals((st.FormativeAvg + st.SummativeAvg) / 2.0)
			}
		} else if formativeCount > 0 {
			st.FinalScore = st.FormativeAvg
		} else if summativeCount > 0 {
			st.FinalScore = st.SummativeAvg
		}

		// Predicate
		if st.FinalScore >= 90.0 {
			st.Predicate = "A"
		} else if st.FinalScore >= 80.0 {
			st.Predicate = "B"
		} else if st.FinalScore >= kkm {
			st.Predicate = "C"
		} else {
			st.Predicate = "D"
		}

		st.IsPassed = st.FinalScore >= kkm

		// Aggregations
		if st.IsPassed {
			stats.PassedCount++
		} else {
			stats.RemedialCount++
		}

		if st.FinalScore > stats.HighestScore {
			stats.HighestScore = st.FinalScore
		}
		if st.FinalScore < stats.LowestScore {
			stats.LowestScore = st.FinalScore
		}
		finalScoreSum += st.FinalScore

		studentsList = append(studentsList, *st)
	}

	if stats.TotalStudents > 0 {
		stats.AverageScore = roundToTwoDecimals(finalScoreSum / float64(stats.TotalStudents))
		stats.PassingRate = roundToTwoDecimals((float64(stats.PassedCount) / float64(stats.TotalStudents)) * 100.0)
	} else {
		stats.LowestScore = 0.0
	}

	resp.Students = studentsList
	resp.Stats = stats

	return &resp, nil
}

// UpdateGradeSettings updates KKM, weights, and lock state
func (r *GradebookRepository) UpdateGradeSettings(ctx context.Context, courseID string, req *models.UpdateGradeSettingsRequest, userID string) error {
	query := `
		INSERT INTO course_grade_settings (course_id, kkm, formative_weight, summative_weight, calculation_mode, is_locked, locked_at, locked_by, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, 
			CASE WHEN $6 = true THEN CURRENT_TIMESTAMP ELSE NULL END,
			CASE WHEN $6 = true THEN $7::uuid ELSE NULL END,
			CURRENT_TIMESTAMP
		)
		ON CONFLICT (course_id) DO UPDATE SET
			kkm = EXCLUDED.kkm,
			formative_weight = EXCLUDED.formative_weight,
			summative_weight = EXCLUDED.summative_weight,
			calculation_mode = EXCLUDED.calculation_mode,
			is_locked = EXCLUDED.is_locked,
			locked_at = CASE WHEN EXCLUDED.is_locked = true THEN CURRENT_TIMESTAMP ELSE NULL END,
			locked_by = CASE WHEN EXCLUDED.is_locked = true THEN $7::uuid ELSE NULL END,
			updated_at = CURRENT_TIMESTAMP
	`
	_, err := r.db.Pool.Exec(ctx, query, courseID, req.KKM, req.FormativeWeight, req.SummativeWeight, req.CalculationMode, req.IsLocked, userID)
	if err != nil {
		return fmt.Errorf("update grade settings: %w", err)
	}
	return nil
}

// CreateGradeItem adds a new grading column
func (r *GradebookRepository) CreateGradeItem(ctx context.Context, req *models.CreateGradeItemRequest) (*models.GradeItem, error) {
	query := `
		INSERT INTO grade_items (course_id, name, item_type, source_id, category, weight, max_score, kkm, order_index)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, course_id, name, weight, max_score, item_type, source_id, category, kkm, order_index, metadata, created_at, updated_at
	`
	var it models.GradeItem
	err := r.db.Pool.QueryRow(ctx, query,
		req.CourseID, req.Name, req.ItemType, req.SourceID,
		req.Category, req.Weight, req.MaxScore, req.KKM, req.OrderIndex,
	).Scan(
		&it.ID, &it.CourseID, &it.Name, &it.Weight, &it.MaxScore,
		&it.ItemType, &it.SourceID, &it.Category, &it.KKM,
		&it.OrderIndex, &it.Metadata, &it.CreatedAt, &it.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("create grade item: %w", err)
	}
	return &it, nil
}

// UpdateGradeItem updates an existing grading item
func (r *GradebookRepository) UpdateGradeItem(ctx context.Context, itemID string, req *models.UpdateGradeItemRequest) error {
	query := `
		UPDATE grade_items
		SET name = $1, category = $2, weight = $3, max_score = $4, kkm = $5, order_index = $6, updated_at = CURRENT_TIMESTAMP
		WHERE id = $7
	`
	res, err := r.db.Pool.Exec(ctx, query, req.Name, req.Category, req.Weight, req.MaxScore, req.KKM, req.OrderIndex, itemID)
	if err != nil {
		return fmt.Errorf("update grade item: %w", err)
	}
	if res.RowsAffected() == 0 {
		return errors.New("grade item not found")
	}
	return nil
}

// DeleteGradeItem deletes a grade item and cascades to grades
func (r *GradebookRepository) DeleteGradeItem(ctx context.Context, itemID string) error {
	query := `DELETE FROM grade_items WHERE id = $1`
	res, err := r.db.Pool.Exec(ctx, query, itemID)
	if err != nil {
		return fmt.Errorf("delete grade item: %w", err)
	}
	if res.RowsAffected() == 0 {
		return errors.New("grade item not found")
	}
	return nil
}

// BatchSaveGrades saves or updates multiple student grades
func (r *GradebookRepository) BatchSaveGrades(ctx context.Context, req *models.BatchSaveGradesRequest, userID string) error {
	if len(req.Grades) == 0 {
		return nil
	}

	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	upsertQuery := `
		INSERT INTO grades (grade_item_id, student_id, score, raw_score, notes, graded_by, graded_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6::uuid, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		ON CONFLICT (grade_item_id, student_id) DO UPDATE SET
			score = EXCLUDED.score,
			raw_score = CASE 
				WHEN EXCLUDED.raw_score IS NOT NULL AND EXCLUDED.raw_score > 0 THEN EXCLUDED.raw_score 
				WHEN grades.raw_score > 0 THEN grades.raw_score 
				ELSE EXCLUDED.score 
			END,
			notes = EXCLUDED.notes,
			graded_by = EXCLUDED.graded_by,
			graded_at = CURRENT_TIMESTAMP,
			updated_at = CURRENT_TIMESTAMP
	`

	for _, entry := range req.Grades {
		rawScore := entry.Score
		if entry.RawScore != nil && *entry.RawScore > 0 {
			rawScore = *entry.RawScore
		}
		_, err := tx.Exec(ctx, upsertQuery, entry.GradeItemID, entry.StudentID, entry.Score, rawScore, entry.Notes, userID)
		if err != nil {
			return fmt.Errorf("upsert grade for student %s: %w", entry.StudentID, err)
		}
	}

	return tx.Commit(ctx)
}

// GetAvailableCBTExams finds finished or recapitulated exams that can be pulled into gradebook
func (r *GradebookRepository) GetAvailableCBTExams(ctx context.Context, courseID string) ([]models.AvailableCBTExamItem, error) {
	query := `
		SELECT 
			es.id AS schedule_id,
			ee.id AS event_id,
			ee.title AS event_title,
			ee.exam_type AS event_type,
			s.id AS subject_id,
			s.name AS subject_name,
			es.exam_date::text AS exam_date,
			es.passing_grade,
			(SELECT COUNT(*) FROM student_exam_attempts sea WHERE sea.schedule_id = es.id AND sea.attempt_status = 'submitted') AS participant_qty,
			COALESCE((SELECT AVG(sea.final_score) FROM student_exam_attempts sea WHERE sea.schedule_id = es.id AND sea.attempt_status = 'submitted'), 0.0) AS average_score,
			EXISTS (SELECT 1 FROM grade_items gi WHERE gi.course_id = c.id AND gi.source_id = es.id) AS is_already_synced,
			COALESCE(es.is_grades_recapitulated, false) AS is_grades_recapitulated
		FROM courses c
		JOIN exam_schedule_classes esc ON esc.class_id = c.class_id
		JOIN exam_schedules es ON esc.schedule_id = es.id AND es.subject_id = c.subject_id
		JOIN exam_events ee ON es.event_id = ee.id
		JOIN subjects s ON es.subject_id = s.id
		WHERE c.id = $1 AND c.deleted_at IS NULL
		ORDER BY es.exam_date DESC, ee.title ASC
	`

	rows, err := r.db.Pool.Query(ctx, query, courseID)
	if err != nil {
		return nil, fmt.Errorf("query available cbt exams: %w", err)
	}
	defer rows.Close()

	items := []models.AvailableCBTExamItem{}
	for rows.Next() {
		var it models.AvailableCBTExamItem
		err := rows.Scan(
			&it.ScheduleID,
			&it.EventID,
			&it.EventTitle,
			&it.EventType,
			&it.SubjectID,
			&it.SubjectName,
			&it.ExamDate,
			&it.PassingGrade,
			&it.ParticipantQty,
			&it.AverageScore,
			&it.IsAlreadySynced,
			&it.IsGradesRecapitulated,
		)
		if err != nil {
			return nil, fmt.Errorf("scan available cbt exam: %w", err)
		}
		it.AverageScore = roundToTwoDecimals(it.AverageScore)
		items = append(items, it)
	}

	return items, nil
}

// SyncCBTExamToGradebook creates a grade_item and imports student exam scores
func (r *GradebookRepository) SyncCBTExamToGradebook(ctx context.Context, courseID string, req *models.SyncCBTExamRequest, userID string) (*models.GradeItem, error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// 1. Get Exam Schedule metadata
	metaQuery := `
		SELECT ee.title, s.name, es.passing_grade
		FROM exam_schedules es
		JOIN exam_events ee ON es.event_id = ee.id
		JOIN subjects s ON es.subject_id = s.id
		WHERE es.id = $1
	`
	var eventTitle, subjectName string
	var passingGrade float64
	err = tx.QueryRow(ctx, metaQuery, req.ScheduleID).Scan(&eventTitle, &subjectName, &passingGrade)
	if err != nil {
		return nil, fmt.Errorf("get exam schedule: %w", err)
	}

	itemName := fmt.Sprintf("%s (%s)", eventTitle, subjectName)
	if req.ItemName != nil && *req.ItemName != "" {
		itemName = *req.ItemName
	}

	category := req.Category
	if category == "" {
		category = "summative"
	}
	weight := req.Weight
	if weight <= 0 {
		weight = 25.00
	}

	// 2. Check if item already exists or create new
	var gradeItemID string
	checkItemQuery := `SELECT id FROM grade_items WHERE course_id = $1 AND source_id = $2 LIMIT 1`
	err = tx.QueryRow(ctx, checkItemQuery, courseID, req.ScheduleID).Scan(&gradeItemID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) || err.Error() == "no rows in result set" {
			insertItemQuery := `
				INSERT INTO grade_items (course_id, name, item_type, source_id, category, weight, max_score, kkm, order_index)
				VALUES ($1, $2, 'cbt_exam', $3, $4, $5, 100.00, $6, 
					COALESCE((SELECT MAX(order_index) + 1 FROM grade_items WHERE course_id = $1), 1)
				)
				RETURNING id
			`
			err = tx.QueryRow(ctx, insertItemQuery, courseID, itemName, req.ScheduleID, category, weight, passingGrade).Scan(&gradeItemID)
			if err != nil {
				return nil, fmt.Errorf("create cbt grade item: %w", err)
			}
		} else {
			return nil, fmt.Errorf("check existing item: %w", err)
		}
	}

	// 3. Query all submitted attempts for this schedule
	attemptsQuery := `
		SELECT sea.student_id, COALESCE(sea.final_score, 0.0), COALESCE(sea.raw_score, sea.final_score, 0.0)
		FROM student_exam_attempts sea
		JOIN class_students cs ON cs.student_id = sea.student_id
		JOIN courses c ON c.class_id = cs.class_id
		WHERE sea.schedule_id = $1 AND c.id = $2 AND sea.attempt_status = 'submitted'
	`
	rows, err := tx.Query(ctx, attemptsQuery, req.ScheduleID, courseID)
	if err != nil {
		return nil, fmt.Errorf("query attempts for sync: %w", err)
	}
	defer rows.Close()

	upsertGradeQuery := `
		INSERT INTO grades (grade_item_id, student_id, score, raw_score, is_curved, graded_by, graded_at, updated_at)
		VALUES ($1, $2, $3, $4, false, NULLIF($5, '')::uuid, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		ON CONFLICT (grade_item_id, student_id) DO UPDATE SET
			score = EXCLUDED.score,
			raw_score = EXCLUDED.raw_score,
			is_curved = false,
			graded_by = EXCLUDED.graded_by,
			graded_at = CURRENT_TIMESTAMP,
			updated_at = CURRENT_TIMESTAMP
	`

	type syncAttemptItem struct {
		studentID  string
		finalScore float64
		rawScore   float64
	}
	var syncAttempts []syncAttemptItem

	for rows.Next() {
		var it syncAttemptItem
		if err := rows.Scan(&it.studentID, &it.finalScore, &it.rawScore); err != nil {
			return nil, fmt.Errorf("scan attempt: %w", err)
		}
		if it.rawScore == 0 && it.finalScore > 0 {
			it.rawScore = it.finalScore
		}
		syncAttempts = append(syncAttempts, it)
	}
	rows.Close()

	for _, it := range syncAttempts {
		_, err := tx.Exec(ctx, upsertGradeQuery, gradeItemID, it.studentID, it.finalScore, it.rawScore, userID)
		if err != nil {
			return nil, fmt.Errorf("upsert cbt grade: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit cbt sync: %w", err)
	}

	// 4. Return created/updated grade item
	var it models.GradeItem
	err = r.db.Pool.QueryRow(ctx, `
		SELECT id, course_id, name, weight, max_score, item_type, source_id, category, kkm, order_index, metadata, created_at, updated_at
		FROM grade_items WHERE id = $1
	`, gradeItemID).Scan(
		&it.ID, &it.CourseID, &it.Name, &it.Weight, &it.MaxScore,
		&it.ItemType, &it.SourceID, &it.Category, &it.KKM,
		&it.OrderIndex, &it.Metadata, &it.CreatedAt, &it.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("fetch created grade item: %w", err)
	}

	return &it, nil
}

// GetAvailableAssignments finds assignments of course that can be pulled into gradebook
func (r *GradebookRepository) GetAvailableAssignments(ctx context.Context, courseID string) ([]models.AvailableAssignmentItem, error) {
	query := `
		SELECT 
			a.id AS assignment_id,
			a.title,
			a.max_score,
			a.due_date,
			(SELECT COUNT(*) FROM assignment_submissions sub WHERE sub.assignment_id = a.id AND sub.score IS NOT NULL) AS submission_count,
			EXISTS (SELECT 1 FROM grade_items gi WHERE gi.course_id = a.course_id AND gi.source_id = a.id) AS is_already_synced
		FROM assignments a
		WHERE a.course_id = $1
		ORDER BY a.due_date DESC
	`

	rows, err := r.db.Pool.Query(ctx, query, courseID)
	if err != nil {
		return nil, fmt.Errorf("query available assignments: %w", err)
	}
	defer rows.Close()

	items := []models.AvailableAssignmentItem{}
	for rows.Next() {
		var it models.AvailableAssignmentItem
		err := rows.Scan(
			&it.AssignmentID,
			&it.Title,
			&it.MaxScore,
			&it.DueDate,
			&it.SubmissionCount,
			&it.IsAlreadySynced,
		)
		if err != nil {
			return nil, fmt.Errorf("scan assignment item: %w", err)
		}
		items = append(items, it)
	}

	return items, nil
}

// SyncAssignmentToGradebook creates a grade_item and imports graded assignments
func (r *GradebookRepository) SyncAssignmentToGradebook(ctx context.Context, courseID string, req *models.SyncAssignmentRequest, userID string) (*models.GradeItem, error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// 1. Fetch Assignment details
	var title string
	var maxScore float64
	err = tx.QueryRow(ctx, `SELECT title, max_score FROM assignments WHERE id = $1`, req.AssignmentID).Scan(&title, &maxScore)
	if err != nil {
		return nil, fmt.Errorf("fetch assignment: %w", err)
	}

	itemName := title
	if req.ItemName != nil && *req.ItemName != "" {
		itemName = *req.ItemName
	}
	category := req.Category
	if category == "" {
		category = "formative"
	}
	weight := req.Weight
	if weight <= 0 {
		weight = 10.00
	}

	// 2. Check if item exists or create new
	var gradeItemID string
	checkQuery := `SELECT id FROM grade_items WHERE course_id = $1 AND source_id = $2 LIMIT 1`
	err = tx.QueryRow(ctx, checkQuery, courseID, req.AssignmentID).Scan(&gradeItemID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) || err.Error() == "no rows in result set" {
			insertQuery := `
				INSERT INTO grade_items (course_id, name, item_type, source_id, category, weight, max_score, kkm, order_index)
				VALUES ($1, $2, 'assignment', $3, $4, $5, $6, 75.00,
					COALESCE((SELECT MAX(order_index) + 1 FROM grade_items WHERE course_id = $1), 1)
				)
				RETURNING id
			`
			err = tx.QueryRow(ctx, insertQuery, courseID, itemName, req.AssignmentID, category, weight, maxScore).Scan(&gradeItemID)
			if err != nil {
				return nil, fmt.Errorf("create assignment grade item: %w", err)
			}
		} else {
			return nil, fmt.Errorf("check assignment grade item: %w", err)
		}
	}

	// 3. Query all submissions
	subsQuery := `
		SELECT sub.student_id, sub.score
		FROM assignment_submissions sub
		WHERE sub.assignment_id = $1 AND sub.score IS NOT NULL
	`
	rows, err := tx.Query(ctx, subsQuery, req.AssignmentID)
	if err != nil {
		return nil, fmt.Errorf("query submissions: %w", err)
	}
	defer rows.Close()

	upsertQuery := `
		INSERT INTO grades (grade_item_id, student_id, score, raw_score, is_curved, graded_by, graded_at, updated_at)
		VALUES ($1, $2, $3, $3, false, NULLIF($4, '')::uuid, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		ON CONFLICT (grade_item_id, student_id) DO UPDATE SET
			score = EXCLUDED.score,
			raw_score = EXCLUDED.raw_score,
			is_curved = false,
			graded_by = EXCLUDED.graded_by,
			graded_at = CURRENT_TIMESTAMP,
			updated_at = CURRENT_TIMESTAMP
	`
	type syncSubItem struct {
		studentID string
		score     float64
	}
	var syncSubs []syncSubItem

	for rows.Next() {
		var it syncSubItem
		if err := rows.Scan(&it.studentID, &it.score); err != nil {
			return nil, fmt.Errorf("scan submission score: %w", err)
		}
		syncSubs = append(syncSubs, it)
	}
	rows.Close()

	for _, it := range syncSubs {
		_, err := tx.Exec(ctx, upsertQuery, gradeItemID, it.studentID, it.score, userID)
		if err != nil {
			return nil, fmt.Errorf("upsert submission grade: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit assignment sync: %w", err)
	}

	var it models.GradeItem
	err = r.db.Pool.QueryRow(ctx, `
		SELECT id, course_id, name, weight, max_score, item_type, source_id, category, kkm, order_index, metadata, created_at, updated_at
		FROM grade_items WHERE id = $1
	`, gradeItemID).Scan(
		&it.ID, &it.CourseID, &it.Name, &it.Weight, &it.MaxScore,
		&it.ItemType, &it.SourceID, &it.Category, &it.KKM,
		&it.OrderIndex, &it.Metadata, &it.CreatedAt, &it.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("fetch assignment grade item: %w", err)
	}

	return &it, nil
}

// CurveGrades performs Score Curve Normalization on a grade item
func (r *GradebookRepository) CurveGrades(ctx context.Context, req *models.CurveGradesRequest, userID string) error {
	switch req.Method {
	case "reset_raw":
		query := `
			UPDATE grades 
			SET score = raw_score, is_curved = false, graded_by = $2::uuid, updated_at = CURRENT_TIMESTAMP
			WHERE grade_item_id = $1
		`
		_, err := r.db.Pool.Exec(ctx, query, req.GradeItemID, userID)
		if err != nil {
			return fmt.Errorf("reset to raw score: %w", err)
		}
		return nil

	case "flat_addition":
		bonus := 5.00
		if req.BonusPoints != nil {
			bonus = *req.BonusPoints
		}
		query := `
			UPDATE grades 
			SET score = LEAST(100.00, ROUND(raw_score + $2, 2)), 
			    is_curved = true, 
			    graded_by = $3::uuid, 
			    updated_at = CURRENT_TIMESTAMP
			WHERE grade_item_id = $1
		`
		_, err := r.db.Pool.Exec(ctx, query, req.GradeItemID, bonus, userID)
		if err != nil {
			return fmt.Errorf("flat addition curve: %w", err)
		}
		return nil

	case "remedial_cap":
		capVal := 75.00
		if req.RemedialCap != nil {
			capVal = *req.RemedialCap
		}
		query := `
			UPDATE grades 
			SET score = CASE WHEN raw_score < $2 THEN $2 ELSE raw_score END, 
			    is_curved = CASE WHEN raw_score < $2 THEN true ELSE is_curved END, 
			    graded_by = $3::uuid, 
			    updated_at = CURRENT_TIMESTAMP
			WHERE grade_item_id = $1
		`
		_, err := r.db.Pool.Exec(ctx, query, req.GradeItemID, capVal, userID)
		if err != nil {
			return fmt.Errorf("remedial cap curve: %w", err)
		}
		return nil

	case "linear_kkm":
		kkmVal := 75.00
		if req.TargetKKM != nil {
			kkmVal = *req.TargetKKM
		}

		// Find minimum and maximum raw score for this item
		var minScore, maxScore float64
		err := r.db.Pool.QueryRow(ctx, `
			SELECT COALESCE(MIN(raw_score), 0.0), COALESCE(MAX(raw_score), 100.0)
			FROM grades WHERE grade_item_id = $1
		`, req.GradeItemID).Scan(&minScore, &maxScore)
		if err != nil {
			return fmt.Errorf("get min/max scores: %w", err)
		}

		// If scores already pass KKM or cannot curve linearly
		if maxScore <= minScore || minScore >= kkmVal {
			// fallback: remedial cap
			query := `
				UPDATE grades 
				SET score = CASE WHEN raw_score < $2 THEN $2 ELSE raw_score END, 
				    is_curved = true, 
				    graded_by = $3::uuid, 
				    updated_at = CURRENT_TIMESTAMP
				WHERE grade_item_id = $1
			`
			_, err := r.db.Pool.Exec(ctx, query, req.GradeItemID, kkmVal, userID)
			return err
		}

		// Linear transformation formula:
		// new_score = kkmVal + ((raw_score - minScore) / (maxScore - minScore)) * (100.0 - kkmVal)
		query := `
			UPDATE grades
			SET score = LEAST(100.00, ROUND($2 + ((raw_score - $3) / ($4 - $3)) * (100.00 - $2), 2)),
			    is_curved = true,
			    graded_by = $5::uuid,
			    updated_at = CURRENT_TIMESTAMP
			WHERE grade_item_id = $1
		`
		_, err = r.db.Pool.Exec(ctx, query, req.GradeItemID, kkmVal, minScore, maxScore, userID)
		if err != nil {
			return fmt.Errorf("linear kkm curve: %w", err)
		}
		return nil

	default:
		return fmt.Errorf("unknown curve method: %s", req.Method)
	}
}

// Helper function to round float to two decimal places
func roundToTwoDecimals(val float64) float64 {
	return math.Round(val*100) / 100
}

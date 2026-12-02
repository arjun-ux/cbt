package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"

	"cbt-backend/internal/database"
	"cbt-backend/internal/models"
)

var assessmentMediaRegex = regexp.MustCompile(`/uploads/(questions|audio|lessons)/([a-zA-Z0-9_\-\.]+)`)

type mediaTarget struct {
	category string
	filename string
}

func extractAssessmentMedia(content string) []mediaTarget {
	if content == "" {
		return nil
	}
	matches := assessmentMediaRegex.FindAllStringSubmatch(content, -1)
	if len(matches) == 0 {
		return nil
	}
	var result []mediaTarget
	seen := make(map[string]bool)
	for _, m := range matches {
		if len(m) > 2 {
			cat := m[1]
			fn := filepath.Base(m[2])
			key := cat + "/" + fn
			if !seen[key] {
				seen[key] = true
				result = append(result, mediaTarget{
					category: cat,
					filename: fn,
				})
			}
		}
	}
	return result
}

type AssessmentRepository struct {
	db        *database.DB
	uploadDir string
}

func (r *AssessmentRepository) UploadDir() string {
	return r.uploadDir
}

func NewAssessmentRepository(db *database.DB, uploadDir string) *AssessmentRepository {
	return &AssessmentRepository{
		db:        db,
		uploadDir: uploadDir,
	}
}

func (r *AssessmentRepository) cleanupOrphanMedia(ctx context.Context, items []mediaTarget) {
	if len(items) == 0 || r.uploadDir == "" {
		return
	}

	seen := make(map[string]bool)
	for _, item := range items {
		key := item.category + "/" + item.filename
		if seen[key] {
			continue
		}
		seen[key] = true

		var qCount int
		queryQ := `
			SELECT COUNT(*) 
			FROM questions 
			WHERE COALESCE(media_url, '') LIKE '%' || $1 || '%' 
			   OR CAST(COALESCE(options, '') AS TEXT) LIKE '%' || $1 || '%' 
			   OR COALESCE(prompt, '') LIKE '%' || $1 || '%' 
			   OR COALESCE(explanation, '') LIKE '%' || $1 || '%'
		`
		err := r.db.Pool.QueryRow(ctx, queryQ, item.filename).Scan(&qCount)
		if err != nil || qCount > 0 {
			continue
		}

		filePath := filepath.Join(r.uploadDir, item.category, item.filename)
		if err := os.Remove(filePath); err == nil {
			log.Printf("[CLEANUP] Berkas media bank soal berhasil dihapus permanen: %s", filePath)
		} else if !os.IsNotExist(err) {
			log.Printf("[WARNING] Gagal menghapus berkas media (%s): %v", filePath, err)
		}
	}
}

// ============================================================================
// 1. BANK SOAL (QUESTION BANKS)
// ============================================================================

func (r *AssessmentRepository) GetQuestionBanks(ctx context.Context, subjectID string, search string, status string, teacherID string) ([]models.QuestionBankListItem, error) {
	query := `
		SELECT 
			qb.id, qb.subject_id, s.name, s.code,
			qb.class_id, c.name, COALESCE(qb.grade_level, c.grade_level),
			qb.teacher_id, u_t.full_name,
			qb.created_by_user_id, u_c.full_name,
			qb.title, qb.description,
			COALESCE(qb.mc_weight, 100.0) AS mc_weight,
			COALESCE(qb.essay_weight, 0.0) AS essay_weight,
			(SELECT COUNT(*) FROM questions q WHERE q.bank_id = qb.id) AS question_count,
			(SELECT COUNT(*) FROM questions q WHERE q.bank_id = qb.id AND q.type = 'multiple_choice') AS mc_count,
			(SELECT COUNT(*) FROM questions q WHERE q.bank_id = qb.id AND q.type = 'essay') AS essay_count,
			qb.status,
			EXISTS (
				SELECT 1 FROM exam_schedules es 
				WHERE es.bank_soal_id = qb.id 
				  AND es.status IN ('ready', 'ongoing', 'completed')
			) AS is_locked,
			(
				SELECT COUNT(*) FROM exam_schedules es 
				WHERE es.bank_soal_id = qb.id 
				  AND es.status IN ('ready', 'ongoing', 'completed')
			) AS linked_schedules_count,
			qb.created_at, qb.updated_at
		FROM question_banks qb
		JOIN subjects s ON s.id = qb.subject_id
		LEFT JOIN classes c ON c.id = qb.class_id
		LEFT JOIN teacher_profiles tp ON tp.id = qb.teacher_id
		LEFT JOIN users u_t ON u_t.id = tp.user_id
		LEFT JOIN users u_c ON u_c.id = qb.created_by_user_id
		WHERE 1=1
	`
	args := []interface{}{}
	argIdx := 1

	if subjectID != "" {
		query += fmt.Sprintf(" AND qb.subject_id = $%d", argIdx)
		args = append(args, subjectID)
		argIdx++
	}

	if status != "" && status != "all" {
		query += fmt.Sprintf(" AND qb.status = $%d", argIdx)
		args = append(args, status)
		argIdx++
	}

	if search != "" {
		searchPattern := "%" + strings.ToLower(search) + "%"
		query += fmt.Sprintf(" AND (LOWER(qb.title) LIKE $%d OR LOWER(COALESCE(qb.description, '')) LIKE $%d OR LOWER(s.name) LIKE $%d OR LOWER(COALESCE(c.name, '')) LIKE $%d)", argIdx, argIdx, argIdx, argIdx)
		args = append(args, searchPattern)
		argIdx++
	}

	if teacherID != "" {
		query += fmt.Sprintf(" AND (qb.teacher_id = $%d OR tp.user_id = $%d OR qb.created_by_user_id = $%d)", argIdx, argIdx, argIdx)
		args = append(args, teacherID)
		argIdx++
	}

	query += " ORDER BY qb.created_at DESC"

	rows, err := r.db.Pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("gagal query question_banks: %w", err)
	}
	defer rows.Close()

	list := make([]models.QuestionBankListItem, 0)
	for rows.Next() {
		var item models.QuestionBankListItem
		if err := rows.Scan(
			&item.ID, &item.SubjectID, &item.SubjectName, &item.SubjectCode,
			&item.ClassID, &item.ClassName, &item.GradeLevel,
			&item.TeacherID, &item.TeacherName,
			&item.CreatedByUserID, &item.CreatedByName,
			&item.Title, &item.Description,
			&item.MCWeight, &item.EssayWeight,
			&item.QuestionCount,
			&item.MCCount,
			&item.EssayCount,
			&item.Status,
			&item.IsLocked,
			&item.LinkedSchedulesCount,
			&item.CreatedAt, &item.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan question_banks row: %w", err)
		}
		item.TotalQuestions = item.QuestionCount
		list = append(list, item)
	}

	return list, nil
}

func (r *AssessmentRepository) GetQuestionBankByID(ctx context.Context, id string) (*models.QuestionBankDetail, error) {
	query := `
		SELECT 
			qb.id, qb.subject_id, s.name, s.code,
			qb.class_id, c.name, COALESCE(qb.grade_level, c.grade_level),
			qb.teacher_id, u_t.full_name,
			qb.created_by_user_id, u_c.full_name,
			qb.title, qb.description,
			COALESCE(qb.mc_weight, 100.0) AS mc_weight,
			COALESCE(qb.essay_weight, 0.0) AS essay_weight,
			(SELECT COUNT(*) FROM questions q WHERE q.bank_id = qb.id) AS question_count,
			qb.status,
			EXISTS (
				SELECT 1 FROM exam_schedules es 
				WHERE es.bank_soal_id = qb.id 
				  AND es.status IN ('ready', 'ongoing', 'completed')
			) AS is_locked,
			(
				SELECT COUNT(*) FROM exam_schedules es 
				WHERE es.bank_soal_id = qb.id 
				  AND es.status IN ('ready', 'ongoing', 'completed')
			) AS linked_schedules_count,
			qb.created_at, qb.updated_at
		FROM question_banks qb
		JOIN subjects s ON s.id = qb.subject_id
		LEFT JOIN classes c ON c.id = qb.class_id
		LEFT JOIN teacher_profiles tp ON tp.id = qb.teacher_id
		LEFT JOIN users u_t ON u_t.id = tp.user_id
		LEFT JOIN users u_c ON u_c.id = qb.created_by_user_id
		WHERE qb.id = $1
	`
	var detail models.QuestionBankDetail
	err := r.db.Pool.QueryRow(ctx, query, id).Scan(
		&detail.ID, &detail.SubjectID, &detail.SubjectName, &detail.SubjectCode,
		&detail.ClassID, &detail.ClassName, &detail.GradeLevel,
		&detail.TeacherID, &detail.TeacherName,
		&detail.CreatedByUserID, &detail.CreatedByName,
		&detail.Title, &detail.Description,
		&detail.MCWeight, &detail.EssayWeight,
		&detail.QuestionCount,
		&detail.Status,
		&detail.IsLocked,
		&detail.LinkedSchedulesCount,
		&detail.CreatedAt, &detail.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, database.ErrNoRows) {
			return nil, errors.New("bank soal tidak ditemukan")
		}
		return nil, fmt.Errorf("query question_bank detail: %w", err)
	}
	detail.TotalQuestions = detail.QuestionCount

	questions, err := r.GetQuestionsByBankID(ctx, id)
	if err != nil {
		return nil, err
	}
	detail.Questions = questions

	return &detail, nil
}

func (r *AssessmentRepository) CreateQuestionBank(ctx context.Context, req *models.CreateQuestionBankRequest, createdByUserID string) (*models.QuestionBankDetail, error) {
	var classIDParam *string = req.ClassID
	if classIDParam != nil && *classIDParam == "" {
		classIDParam = nil
	}

	var teacherIDParam *string = req.TeacherID
	if teacherIDParam != nil && *teacherIDParam == "" {
		teacherIDParam = nil
	}

	var createdByParam *string
	if createdByUserID != "" {
		createdByParam = &createdByUserID
	}

	if teacherIDParam == nil && createdByUserID != "" {
		var tpID string
		_ = r.db.Pool.QueryRow(ctx, "SELECT id FROM teacher_profiles WHERE user_id = $1", createdByUserID).Scan(&tpID)
		if tpID != "" {
			teacherIDParam = &tpID
		}
	}

	var gradeLevel *int = req.GradeLevel
	if gradeLevel == nil || *gradeLevel <= 0 {
		var subGrade *int
		_ = r.db.Pool.QueryRow(ctx, "SELECT grade_level FROM subjects WHERE id = $1", req.SubjectID).Scan(&subGrade)
		if subGrade != nil && *subGrade > 0 {
			gradeLevel = subGrade
		}
	}

	mcWeight := 100.0
	essayWeight := 0.0
	if req.MCWeight != nil {
		mcWeight = *req.MCWeight
	}
	if req.EssayWeight != nil {
		essayWeight = *req.EssayWeight
	}

	newID := uuid.New().String()
	query := `
		INSERT INTO question_banks (id, subject_id, grade_level, class_id, teacher_id, created_by_user_id, title, description, mc_weight, essay_weight)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id
	`
	var id string
	err := r.db.Pool.QueryRow(ctx, query, newID, req.SubjectID, gradeLevel, classIDParam, teacherIDParam, createdByParam, req.Title, req.Description, mcWeight, essayWeight).Scan(&id)
	if err != nil {
		return nil, fmt.Errorf("insert question_bank: %w", err)
	}

	return r.GetQuestionBankByID(ctx, id)
}

func (r *AssessmentRepository) IsBankLocked(ctx context.Context, bankID string) (bool, error) {
	query := `
		SELECT EXISTS (
			SELECT 1 FROM exam_schedules 
			WHERE bank_soal_id = $1 
			  AND status IN ('ready', 'ongoing', 'completed')
		)
	`
	var locked bool
	err := r.db.Pool.QueryRow(ctx, query, bankID).Scan(&locked)
	return locked, err
}

func (r *AssessmentRepository) IsQuestionLocked(ctx context.Context, questionID string) (bool, error) {
	query := `
		SELECT EXISTS (
			SELECT 1 FROM exam_schedules es 
			JOIN questions q ON es.bank_soal_id = q.bank_id
			WHERE q.id = $1 
			  AND es.status IN ('ready', 'ongoing', 'completed')
		)
	`
	var locked bool
	err := r.db.Pool.QueryRow(ctx, query, questionID).Scan(&locked)
	return locked, err
}

func (r *AssessmentRepository) UpdateQuestionBankStatus(ctx context.Context, id string, newStatus string) (*models.QuestionBankDetail, error) {
	newStatus = strings.ToLower(strings.TrimSpace(newStatus))
	if newStatus != "draft" && newStatus != "rilis" {
		return nil, errors.New("status bank soal tidak valid, pilih 'draft' atau 'rilis'")
	}

	if newStatus == "draft" {
		locked, err := r.IsBankLocked(ctx, id)
		if err == nil && locked {
			return nil, errors.New("bank soal tidak dapat dikembalikan ke draft karena sedang digunakan pada jadwal ujian aktif atau selesai")
		}
	}

	query := `
		UPDATE question_banks
		SET status = $1, updated_at = CURRENT_TIMESTAMP
		WHERE id = $2
	`
	cmd, err := r.db.Pool.Exec(ctx, query, newStatus, id)
	if err != nil {
		return nil, fmt.Errorf("update question bank status: %w", err)
	}
	if cmd.RowsAffected() == 0 {
		return nil, errors.New("bank soal tidak ditemukan")
	}

	return r.GetQuestionBankByID(ctx, id)
}

func (r *AssessmentRepository) UpdateQuestionBank(ctx context.Context, id string, req *models.UpdateQuestionBankRequest, keepTeacherID bool) (*models.QuestionBankDetail, error) {
	locked, err := r.IsBankLocked(ctx, id)
	if err == nil && locked {
		if req.Status != nil && *req.Status == "draft" {
			return nil, errors.New("bank soal tidak dapat dikembalikan ke draft karena sedang digunakan pada jadwal ujian aktif atau selesai")
		}
	}

	var classIDParam *string = req.ClassID
	if classIDParam != nil && *classIDParam == "" {
		classIDParam = nil
	}

	var gradeLevel *int = req.GradeLevel
	if gradeLevel == nil || *gradeLevel <= 0 {
		var subGrade *int
		_ = r.db.Pool.QueryRow(ctx, "SELECT grade_level FROM subjects WHERE id = $1", req.SubjectID).Scan(&subGrade)
		if subGrade != nil && *subGrade > 0 {
			gradeLevel = subGrade
		}
	}

	var mcWeightVal *float64 = req.MCWeight
	var essayWeightVal *float64 = req.EssayWeight

	var query string
	var args []interface{}
	if keepTeacherID {
		query = `
			UPDATE question_banks
			SET subject_id = $1, grade_level = $2, class_id = $3, title = $4, description = $5,
			    mc_weight = COALESCE($6, mc_weight), essay_weight = COALESCE($7, essay_weight),
			    status = COALESCE($8, status), updated_at = CURRENT_TIMESTAMP
			WHERE id = $9
		`
		args = []interface{}{req.SubjectID, gradeLevel, classIDParam, req.Title, req.Description, mcWeightVal, essayWeightVal, req.Status, id}
	} else {
		var teacherIDParam *string = req.TeacherID
		if teacherIDParam != nil && *teacherIDParam == "" {
			teacherIDParam = nil
		}

		query = `
			UPDATE question_banks
			SET subject_id = $1, grade_level = $2, class_id = $3, teacher_id = $4, title = $5, description = $6,
			    mc_weight = COALESCE($7, mc_weight), essay_weight = COALESCE($8, essay_weight),
			    status = COALESCE($9, status), updated_at = CURRENT_TIMESTAMP
			WHERE id = $10
		`
		args = []interface{}{req.SubjectID, gradeLevel, classIDParam, teacherIDParam, req.Title, req.Description, mcWeightVal, essayWeightVal, req.Status, id}
	}

	cmd, err := r.db.Pool.Exec(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("update question_bank: %w", err)
	}
	if cmd.RowsAffected() == 0 {
		return nil, errors.New("bank soal tidak ditemukan")
	}

	// Sinkronisasi kalkulasi ulang final_score siswa pada jadwal ujian yang menautkan bank soal ini
	recalcQuery := `
		UPDATE student_exam_attempts
		SET final_score = ROUND(MIN(100.0, (mc_score * (SELECT mc_weight FROM question_banks WHERE id = $1) / 100.0) + (essay_score * (SELECT essay_weight FROM question_banks WHERE id = $1) / 100.0)), 2),
		    is_passed = (ROUND(MIN(100.0, (mc_score * (SELECT mc_weight FROM question_banks WHERE id = $1) / 100.0) + (essay_score * (SELECT essay_weight FROM question_banks WHERE id = $1) / 100.0)), 2) >= (SELECT passing_grade FROM exam_schedules WHERE id = student_exam_attempts.schedule_id)),
		    updated_at = CURRENT_TIMESTAMP
		WHERE attempt_status = 'submitted'
		  AND schedule_id IN (
		      SELECT id FROM exam_schedules WHERE bank_soal_id = $1 AND COALESCE(is_grades_recapitulated, false) = false
		  )
	`
	_, _ = r.db.Pool.Exec(ctx, recalcQuery, id)

	return r.GetQuestionBankByID(ctx, id)
}

func (r *AssessmentRepository) DeleteQuestionBank(ctx context.Context, id string) error {
	locked, err := r.IsBankLocked(ctx, id)
	if err == nil && locked {
		return errors.New("bank soal tidak dapat dihapus karena sedang digunakan pada jadwal ujian aktif atau selesai")
	}

	queryCollect := `
		SELECT COALESCE(media_url, ''), COALESCE(options, ''), prompt, COALESCE(explanation, '')
		FROM questions
		WHERE bank_id = $1
	`
	rows, err := r.db.Pool.Query(ctx, queryCollect, id)
	var toCleanup []mediaTarget
	if err == nil {
		for rows.Next() {
			var mediaURL, optionsText, prompt, explanation string
			if scanErr := rows.Scan(&mediaURL, &optionsText, &prompt, &explanation); scanErr == nil {
				toCleanup = append(toCleanup, extractAssessmentMedia(mediaURL)...)
				toCleanup = append(toCleanup, extractAssessmentMedia(optionsText)...)
				toCleanup = append(toCleanup, extractAssessmentMedia(prompt)...)
				toCleanup = append(toCleanup, extractAssessmentMedia(explanation)...)
			}
		}
		rows.Close()
	}

	cmd, err := r.db.Pool.Exec(ctx, "DELETE FROM question_banks WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("delete question_bank: %w", err)
	}
	if cmd.RowsAffected() == 0 {
		return errors.New("bank soal tidak ditemukan")
	}

	if len(toCleanup) > 0 {
		r.cleanupOrphanMedia(context.Background(), toCleanup)
	}

	return nil
}

// ============================================================================
// 2. BUTIR PERTANYAAN (QUESTIONS)
// ============================================================================

func (r *AssessmentRepository) GetQuestionsByBankID(ctx context.Context, bankID string) ([]models.QuestionDetail, error) {
	query := `
		SELECT id, bank_id, type, prompt, media_type, media_url, media_settings, options, explanation, created_at, updated_at
		FROM questions
		WHERE bank_id = $1
		ORDER BY created_at ASC, id ASC
	`
	rows, err := r.db.Pool.Query(ctx, query, bankID)
	if err != nil {
		return nil, fmt.Errorf("query questions: %w", err)
	}
	defer rows.Close()

	list := make([]models.QuestionDetail, 0)
	for rows.Next() {
		var q models.QuestionDetail
		var optionsJSON []byte
		var mediaSettingsJSON []byte

		if err := rows.Scan(
			&q.ID, &q.BankID, &q.Type, &q.Prompt,
			&q.MediaType, &q.MediaURL, &mediaSettingsJSON,
			&optionsJSON, &q.Explanation,
			&q.CreatedAt, &q.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan question row: %w", err)
		}

		if len(optionsJSON) > 0 {
			_ = json.Unmarshal(optionsJSON, &q.Options)
		} else {
			q.Options = []models.QuestionOption{}
		}

		if len(mediaSettingsJSON) > 0 {
			q.MediaSettings = mediaSettingsJSON
		} else {
			q.MediaSettings = json.RawMessage("{}")
		}

		list = append(list, q)
	}

	return list, nil
}

func (r *AssessmentRepository) GetQuestionByID(ctx context.Context, id string) (*models.QuestionDetail, error) {
	query := `
		SELECT id, bank_id, type, prompt, media_type, media_url, media_settings, options, explanation, created_at, updated_at
		FROM questions
		WHERE id = $1
	`
	var q models.QuestionDetail
	var optionsJSON []byte
	var mediaSettingsJSON []byte

	err := r.db.Pool.QueryRow(ctx, query, id).Scan(
		&q.ID, &q.BankID, &q.Type, &q.Prompt,
		&q.MediaType, &q.MediaURL, &mediaSettingsJSON,
		&optionsJSON, &q.Explanation,
		&q.CreatedAt, &q.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, database.ErrNoRows) {
			return nil, errors.New("butir soal tidak ditemukan")
		}
		return nil, fmt.Errorf("query question by id: %w", err)
	}

	if len(optionsJSON) > 0 {
		_ = json.Unmarshal(optionsJSON, &q.Options)
	} else {
		q.Options = []models.QuestionOption{}
	}

	if len(mediaSettingsJSON) > 0 {
		q.MediaSettings = mediaSettingsJSON
	} else {
		q.MediaSettings = json.RawMessage("{}")
	}

	return &q, nil
}

func (r *AssessmentRepository) CreateQuestion(ctx context.Context, bankID string, req *models.CreateQuestionRequest) (*models.QuestionDetail, error) {
	locked, err := r.IsBankLocked(ctx, bankID)
	if err == nil && locked {
		return nil, errors.New("tidak dapat menambah butir soal karena bank soal sedang digunakan pada jadwal ujian aktif atau selesai")
	}

	var cleanOpts []models.QuestionOption
	for _, opt := range req.Options {
		if strings.TrimSpace(opt.Text) != "" || strings.TrimSpace(opt.ImageURL) != "" {
			cleanOpts = append(cleanOpts, opt)
		}
	}
	if len(cleanOpts) == 0 && len(req.Options) > 0 {
		cleanOpts = req.Options
	}

	optionsJSON, err := json.Marshal(cleanOpts)
	if err != nil {
		return nil, fmt.Errorf("marshal options: %w", err)
	}

	mediaSettingsJSON := req.MediaSettings
	if len(mediaSettingsJSON) == 0 {
		mediaSettingsJSON = json.RawMessage("{}")
	}

	mediaType := req.MediaType
	if mediaType == "" {
		mediaType = "none"
	}

	newID := uuid.New().String()
	query := `
		INSERT INTO questions (id, bank_id, type, prompt, media_type, media_url, media_settings, options, explanation)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id
	`
	var id string
	err = r.db.Pool.QueryRow(ctx, query,
		newID, bankID, req.Type, req.Prompt, mediaType, req.MediaURL, string(mediaSettingsJSON), string(optionsJSON), req.Explanation,
	).Scan(&id)
	if err != nil {
		return nil, fmt.Errorf("insert question: %w", err)
	}

	return r.GetQuestionByID(ctx, id)
}

func (r *AssessmentRepository) CreateQuestionsBatch(ctx context.Context, bankID string, questions []models.CreateQuestionRequest, replaceExisting bool) (int, error) {
	if len(questions) == 0 {
		return 0, nil
	}

	locked, err := r.IsBankLocked(ctx, bankID)
	if err == nil && locked {
		return 0, errors.New("tidak dapat mengimpor/menambah butir soal karena bank soal sedang digunakan pada jadwal ujian aktif atau selesai")
	}

	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("memulai transaksi batch soal: %w", err)
	}
	defer tx.Rollback(ctx)

	var oldMedia []mediaTarget
	if replaceExisting {
		queryCollect := `
			SELECT COALESCE(media_url, ''), COALESCE(options, ''), prompt, COALESCE(explanation, '')
			FROM questions
			WHERE bank_id = $1
		`
		rows, err := tx.Query(ctx, queryCollect, bankID)
		if err == nil {
			for rows.Next() {
				var mURL, optTxt, pmt, exp string
				if err := rows.Scan(&mURL, &optTxt, &pmt, &exp); err == nil {
					oldMedia = append(oldMedia, extractAssessmentMedia(mURL)...)
					oldMedia = append(oldMedia, extractAssessmentMedia(optTxt)...)
					oldMedia = append(oldMedia, extractAssessmentMedia(pmt)...)
					oldMedia = append(oldMedia, extractAssessmentMedia(exp)...)
				}
			}
			rows.Close()
		}

		_, err = tx.Exec(ctx, "DELETE FROM questions WHERE bank_id = $1", bankID)
		if err != nil {
			return 0, fmt.Errorf("hapus butir soal lama sebelum timpa: %w", err)
		}
	}

	insertQuery := `
		INSERT INTO questions (id, bank_id, type, prompt, media_type, media_url, media_settings, options, explanation, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`

	baseTime := time.Now()
	inserted := 0
	for idx, q := range questions {
		var cleanOpts []models.QuestionOption
		for _, opt := range q.Options {
			if strings.TrimSpace(opt.Text) != "" || strings.TrimSpace(opt.ImageURL) != "" {
				cleanOpts = append(cleanOpts, opt)
			}
		}
		if len(cleanOpts) == 0 && len(q.Options) > 0 {
			cleanOpts = q.Options
		}

		optionsJSON, err := json.Marshal(cleanOpts)
		if err != nil {
			return inserted, fmt.Errorf("marshal opsi butir soal %d: %w", inserted+1, err)
		}

		mediaSettingsJSON := q.MediaSettings
		if len(mediaSettingsJSON) == 0 {
			mediaSettingsJSON = json.RawMessage("{}")
		}

		mediaType := q.MediaType
		if mediaType == "" {
			mediaType = "none"
		}

		newQID := uuid.New().String()
		qTime := baseTime.Add(time.Duration(idx) * time.Millisecond)
		_, err = tx.Exec(ctx, insertQuery, newQID, bankID, q.Type, q.Prompt, mediaType, q.MediaURL, string(mediaSettingsJSON), string(optionsJSON), q.Explanation, qTime, qTime)
		if err != nil {
			return inserted, fmt.Errorf("eksekusi simpan butir soal %d: %w", inserted+1, err)
		}
		inserted++
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("commit transaksi batch butir soal: %w", err)
	}

	if replaceExisting && len(oldMedia) > 0 {
		go r.cleanupOrphanMedia(context.Background(), oldMedia)
	}

	return inserted, nil
}

func (r *AssessmentRepository) UpdateQuestion(ctx context.Context, id string, req *models.UpdateQuestionRequest) (*models.QuestionDetail, error) {
	locked, err := r.IsQuestionLocked(ctx, id)
	if err == nil && locked {
		return nil, errors.New("butir soal tidak dapat diubah karena bank soal sedang digunakan pada jadwal ujian aktif atau selesai")
	}

	var oldMediaURL, oldOptionsText, oldPrompt, oldExplanation string
	queryCollect := `
		SELECT COALESCE(media_url, ''), COALESCE(options, ''), prompt, COALESCE(explanation, '')
		FROM questions
		WHERE id = $1
	`
	var oldMedia []mediaTarget
	if err := r.db.Pool.QueryRow(ctx, queryCollect, id).Scan(&oldMediaURL, &oldOptionsText, &oldPrompt, &oldExplanation); err == nil {
		oldMedia = append(oldMedia, extractAssessmentMedia(oldMediaURL)...)
		oldMedia = append(oldMedia, extractAssessmentMedia(oldOptionsText)...)
		oldMedia = append(oldMedia, extractAssessmentMedia(oldPrompt)...)
		oldMedia = append(oldMedia, extractAssessmentMedia(oldExplanation)...)
	}

	var cleanOpts []models.QuestionOption
	for _, opt := range req.Options {
		if strings.TrimSpace(opt.Text) != "" || strings.TrimSpace(opt.ImageURL) != "" {
			cleanOpts = append(cleanOpts, opt)
		}
	}
	if len(cleanOpts) == 0 && len(req.Options) > 0 {
		cleanOpts = req.Options
	}

	optionsJSON, err := json.Marshal(cleanOpts)
	if err != nil {
		return nil, fmt.Errorf("marshal options: %w", err)
	}

	mediaSettingsJSON := req.MediaSettings
	if len(mediaSettingsJSON) == 0 {
		mediaSettingsJSON = json.RawMessage("{}")
	}

	mediaType := req.MediaType
	if mediaType == "" {
		mediaType = "none"
	}

	query := `
		UPDATE questions
		SET type = $1, prompt = $2, media_type = $3, media_url = $4, media_settings = $5, options = $6, explanation = $7, updated_at = CURRENT_TIMESTAMP
		WHERE id = $8
	`
	cmd, err := r.db.Pool.Exec(ctx, query,
		req.Type, req.Prompt, mediaType, req.MediaURL, string(mediaSettingsJSON), string(optionsJSON), req.Explanation, id,
	)
	if err != nil {
		return nil, fmt.Errorf("update question: %w", err)
	}
	if cmd.RowsAffected() == 0 {
		return nil, errors.New("butir soal tidak ditemukan")
	}

	if len(oldMedia) > 0 {
		r.cleanupOrphanMedia(context.Background(), oldMedia)
	}

	return r.GetQuestionByID(ctx, id)
}

func (r *AssessmentRepository) DeleteQuestion(ctx context.Context, id string) error {
	locked, err := r.IsQuestionLocked(ctx, id)
	if err == nil && locked {
		return errors.New("butir soal tidak dapat dihapus karena bank soal sedang digunakan pada jadwal ujian aktif atau selesai")
	}

	var mediaURL, optionsText, prompt, explanation string
	queryCollect := `
		SELECT COALESCE(media_url, ''), COALESCE(options, ''), prompt, COALESCE(explanation, '')
		FROM questions
		WHERE id = $1
	`
	var toCleanup []mediaTarget
	if err := r.db.Pool.QueryRow(ctx, queryCollect, id).Scan(&mediaURL, &optionsText, &prompt, &explanation); err == nil {
		toCleanup = append(toCleanup, extractAssessmentMedia(mediaURL)...)
		toCleanup = append(toCleanup, extractAssessmentMedia(optionsText)...)
		toCleanup = append(toCleanup, extractAssessmentMedia(prompt)...)
		toCleanup = append(toCleanup, extractAssessmentMedia(explanation)...)
	}

	cmd, err := r.db.Pool.Exec(ctx, "DELETE FROM questions WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("delete question: %w", err)
	}
	if cmd.RowsAffected() == 0 {
		return errors.New("butir soal tidak ditemukan")
	}

	if len(toCleanup) > 0 {
		r.cleanupOrphanMedia(context.Background(), toCleanup)
	}

	return nil
}

// CanTeacherAccessBank mengecek apakah seorang guru berwenang mengakses/mengisi bank soal (ditugaskan oleh admin)
func (r *AssessmentRepository) CanTeacherAccessBank(ctx context.Context, bankID string, userID string) (bool, error) {
	query := `
		SELECT EXISTS (
			SELECT 1 FROM question_banks qb
			LEFT JOIN teacher_profiles tp ON tp.id = qb.teacher_id
			WHERE qb.id = $1 AND (tp.user_id = $2 OR qb.created_by_user_id = $2)
		)
	`
	var allowed bool
	err := r.db.Pool.QueryRow(ctx, query, bankID, userID).Scan(&allowed)
	return allowed, err
}

// CanTeacherAccessQuestion mengecek apakah butir soal berada di bank soal yang ditugaskan kepada guru
func (r *AssessmentRepository) CanTeacherAccessQuestion(ctx context.Context, questionID string, userID string) (bool, error) {
	query := `
		SELECT EXISTS (
			SELECT 1 FROM questions q
			JOIN question_banks qb ON qb.id = q.bank_id
			LEFT JOIN teacher_profiles tp ON tp.id = qb.teacher_id
			WHERE q.id = $1 AND (tp.user_id = $2 OR qb.created_by_user_id = $2)
		)
	`
	var allowed bool
	err := r.db.Pool.QueryRow(ctx, query, questionID, userID).Scan(&allowed)
	return allowed, err
}

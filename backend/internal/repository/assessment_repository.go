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

	"github.com/jackc/pgx/v5"
	"lms-backend/internal/database"
	"lms-backend/internal/models"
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
			WHERE media_url LIKE '%' || $1 || '%' 
			   OR options::text LIKE '%' || $1 || '%' 
			   OR prompt LIKE '%' || $1 || '%' 
			   OR explanation LIKE '%' || $1 || '%'
		`
		err := r.db.Pool.QueryRow(ctx, queryQ, item.filename).Scan(&qCount)
		if err != nil || qCount > 0 {
			continue
		}

		var lCount int
		queryL := `SELECT COUNT(*) FROM lessons WHERE content LIKE '%' || $1 || '%'`
		errL := r.db.Pool.QueryRow(ctx, queryL, item.filename).Scan(&lCount)
		if errL != nil || lCount > 0 {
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
			qb.class_id, c.name, c.grade_level,
			qb.teacher_id, u_t.full_name,
			qb.created_by_user_id, u_c.full_name,
			qb.title, qb.description,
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
		query += fmt.Sprintf(" AND (qb.teacher_id::text = $%d OR tp.user_id::text = $%d OR qb.created_by_user_id::text = $%d)", argIdx, argIdx, argIdx)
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
			qb.class_id, c.name, c.grade_level,
			qb.teacher_id, u_t.full_name,
			qb.created_by_user_id, u_c.full_name,
			qb.title, qb.description,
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
		&detail.QuestionCount,
		&detail.Status,
		&detail.IsLocked,
		&detail.LinkedSchedulesCount,
		&detail.CreatedAt, &detail.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("bank soal tidak ditemukan")
		}
		return nil, fmt.Errorf("query question_bank detail: %w", err)
	}
	detail.TotalQuestions = detail.QuestionCount

	// Ambil daftar butir pertanyaan di dalam bank soal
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
		_ = r.db.Pool.QueryRow(ctx, "SELECT id::text FROM teacher_profiles WHERE user_id = $1::uuid", createdByUserID).Scan(&tpID)
		if tpID != "" {
			teacherIDParam = &tpID
		}
	}

	query := `
		INSERT INTO question_banks (subject_id, class_id, teacher_id, created_by_user_id, title, description)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`
	var id string
	err := r.db.Pool.QueryRow(ctx, query, req.SubjectID, classIDParam, teacherIDParam, createdByParam, req.Title, req.Description).Scan(&id)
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

func (r *AssessmentRepository) UpdateQuestionBank(ctx context.Context, id string, req *models.UpdateQuestionBankRequest) (*models.QuestionBankDetail, error) {
	locked, err := r.IsBankLocked(ctx, id)
	if err == nil && locked {
		return nil, errors.New("bank soal tidak dapat diubah karena sedang digunakan pada jadwal ujian aktif atau selesai")
	}

	var classIDParam *string = req.ClassID
	if classIDParam != nil && *classIDParam == "" {
		classIDParam = nil
	}

	var teacherIDParam *string = req.TeacherID
	if teacherIDParam != nil && *teacherIDParam == "" {
		teacherIDParam = nil
	}

	query := `
		UPDATE question_banks
		SET subject_id = $1, class_id = $2, teacher_id = $3, title = $4, description = $5, updated_at = CURRENT_TIMESTAMP
		WHERE id = $6
	`
	cmd, err := r.db.Pool.Exec(ctx, query, req.SubjectID, classIDParam, teacherIDParam, req.Title, req.Description, id)
	if err != nil {
		return nil, fmt.Errorf("update question_bank: %w", err)
	}
	if cmd.RowsAffected() == 0 {
		return nil, errors.New("bank soal tidak ditemukan")
	}

	return r.GetQuestionBankByID(ctx, id)
}

func (r *AssessmentRepository) DeleteQuestionBank(ctx context.Context, id string) error {
	locked, err := r.IsBankLocked(ctx, id)
	if err == nil && locked {
		return errors.New("bank soal tidak dapat dihapus karena sedang digunakan pada jadwal ujian aktif atau selesai")
	}

	// 1. Kumpulkan seluruh rujukan media dari butir soal di dalam bank soal ini sebelum dihapus
	queryCollect := `
		SELECT COALESCE(media_url, ''), COALESCE(options::text, ''), prompt, COALESCE(explanation, '')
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

	// 2. Hapus bank soal dari database (cascade akan menghapus butir soal)
	cmd, err := r.db.Pool.Exec(ctx, "DELETE FROM question_banks WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("delete question_bank: %w", err)
	}
	if cmd.RowsAffected() == 0 {
		return errors.New("bank soal tidak ditemukan")
	}

	// 3. Bersihkan berkas fisik yang menjadi orphan
	if len(toCleanup) > 0 {
		go r.cleanupOrphanMedia(context.Background(), toCleanup)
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
		if errors.Is(err, pgx.ErrNoRows) {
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

	query := `
		INSERT INTO questions (bank_id, type, prompt, media_type, media_url, media_settings, options, explanation)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id
	`
	var id string
	err = r.db.Pool.QueryRow(ctx, query,
		bankID, req.Type, req.Prompt, mediaType, req.MediaURL, mediaSettingsJSON, optionsJSON, req.Explanation,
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
		// Kumpulkan seluruh rujukan berkas media lama di bank soal ini
		queryCollect := `
			SELECT COALESCE(media_url, ''), COALESCE(options::text, ''), prompt, COALESCE(explanation, '')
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

		// Hapus butir soal lama di bank soal bersangkutan
		_, err = tx.Exec(ctx, "DELETE FROM questions WHERE bank_id = $1", bankID)
		if err != nil {
			return 0, fmt.Errorf("hapus butir soal lama sebelum timpa: %w", err)
		}
	}

	insertQuery := `
		INSERT INTO questions (bank_id, type, prompt, media_type, media_url, media_settings, options, explanation, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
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

		qTime := baseTime.Add(time.Duration(idx) * time.Millisecond)
		_, err = tx.Exec(ctx, insertQuery, bankID, q.Type, q.Prompt, mediaType, q.MediaURL, mediaSettingsJSON, optionsJSON, q.Explanation, qTime, qTime)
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

	// Kumpulkan media lama sebelum pembaruan
	var oldMediaURL, oldOptionsText, oldPrompt, oldExplanation string
	queryCollect := `
		SELECT COALESCE(media_url, ''), COALESCE(options::text, ''), prompt, COALESCE(explanation, '')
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
		req.Type, req.Prompt, mediaType, req.MediaURL, mediaSettingsJSON, optionsJSON, req.Explanation, id,
	)
	if err != nil {
		return nil, fmt.Errorf("update question: %w", err)
	}
	if cmd.RowsAffected() == 0 {
		return nil, errors.New("butir soal tidak ditemukan")
	}

	if len(oldMedia) > 0 {
		go r.cleanupOrphanMedia(context.Background(), oldMedia)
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
		SELECT COALESCE(media_url, ''), COALESCE(options::text, ''), prompt, COALESCE(explanation, '')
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
		go r.cleanupOrphanMedia(context.Background(), toCleanup)
	}

	return nil
}

// ============================================================================
// 3. TUGAS (ASSIGNMENTS) & PENGUMPULAN (SUBMISSIONS)
// ============================================================================

func (r *AssessmentRepository) GetAssignmentsByCourse(ctx context.Context, courseID string) ([]models.AssignmentListItem, error) {
	query := `
		SELECT 
			a.id, a.course_id, a.section_id, a.title, a.instructions, a.max_score, a.due_date,
			(SELECT COUNT(*) FROM assignment_submissions WHERE assignment_id = a.id),
			(SELECT COUNT(*) FROM enrollments WHERE course_id = a.course_id),
			a.created_at, a.updated_at
		FROM assignments a
		WHERE a.course_id = $1
		ORDER BY a.created_at ASC
	`
	rows, err := r.db.Pool.Query(ctx, query, courseID)
	if err != nil {
		return nil, fmt.Errorf("query assignments by course: %w", err)
	}
	defer rows.Close()

	list := make([]models.AssignmentListItem, 0)
	for rows.Next() {
		var item models.AssignmentListItem
		if err := rows.Scan(
			&item.ID, &item.CourseID, &item.SectionID, &item.Title, &item.Instructions, &item.MaxScore, &item.DueDate,
			&item.SubmissionsCount, &item.TotalStudents, &item.CreatedAt, &item.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan assignment row: %w", err)
		}
		list = append(list, item)
	}
	return list, nil
}

func (r *AssessmentRepository) GetAssignmentByID(ctx context.Context, id string) (*models.AssignmentListItem, error) {
	query := `
		SELECT 
			a.id, a.course_id, a.section_id, a.title, a.instructions, a.max_score, a.due_date,
			(SELECT COUNT(*) FROM assignment_submissions WHERE assignment_id = a.id),
			(SELECT COUNT(*) FROM enrollments WHERE course_id = a.course_id),
			a.created_at, a.updated_at
		FROM assignments a
		WHERE a.id = $1
	`
	var item models.AssignmentListItem
	err := r.db.Pool.QueryRow(ctx, query, id).Scan(
		&item.ID, &item.CourseID, &item.SectionID, &item.Title, &item.Instructions, &item.MaxScore, &item.DueDate,
		&item.SubmissionsCount, &item.TotalStudents, &item.CreatedAt, &item.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("tugas tidak ditemukan")
		}
		return nil, fmt.Errorf("query assignment by id: %w", err)
	}
	return &item, nil
}

func (r *AssessmentRepository) CreateAssignment(ctx context.Context, req *models.CreateAssignmentRequest) (*models.AssignmentListItem, error) {
	var sectionIDParam *string = req.SectionID
	if sectionIDParam != nil && *sectionIDParam == "" {
		sectionIDParam = nil
	}

	maxScore := req.MaxScore
	if maxScore <= 0 {
		maxScore = 100.00
	}

	query := `
		INSERT INTO assignments (course_id, section_id, title, instructions, max_score, due_date)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`
	var id string
	err := r.db.Pool.QueryRow(ctx, query,
		req.CourseID, sectionIDParam, req.Title, req.Instructions, maxScore, req.DueDate,
	).Scan(&id)
	if err != nil {
		return nil, fmt.Errorf("insert assignment: %w", err)
	}

	return r.GetAssignmentByID(ctx, id)
}

func (r *AssessmentRepository) UpdateAssignment(ctx context.Context, id string, req *models.UpdateAssignmentRequest) (*models.AssignmentListItem, error) {
	var sectionIDParam *string = req.SectionID
	if sectionIDParam != nil && *sectionIDParam == "" {
		sectionIDParam = nil
	}

	maxScore := req.MaxScore
	if maxScore <= 0 {
		maxScore = 100.00
	}

	query := `
		UPDATE assignments
		SET section_id = $1, title = $2, instructions = $3, max_score = $4, due_date = $5, updated_at = CURRENT_TIMESTAMP
		WHERE id = $6
	`
	cmd, err := r.db.Pool.Exec(ctx, query,
		sectionIDParam, req.Title, req.Instructions, maxScore, req.DueDate, id,
	)
	if err != nil {
		return nil, fmt.Errorf("update assignment: %w", err)
	}
	if cmd.RowsAffected() == 0 {
		return nil, errors.New("tugas tidak ditemukan")
	}

	return r.GetAssignmentByID(ctx, id)
}

func (r *AssessmentRepository) DeleteAssignment(ctx context.Context, id string) error {
	cmd, err := r.db.Pool.Exec(ctx, "DELETE FROM assignments WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("delete assignment: %w", err)
	}
	if cmd.RowsAffected() == 0 {
		return errors.New("tugas tidak ditemukan")
	}
	return nil
}

func (r *AssessmentRepository) GetSubmissions(ctx context.Context, assignmentID string) ([]models.AssignmentSubmissionListItem, error) {
	// Ambil semua siswa terdaftar di kursus dan status pengumpulan mereka
	query := `
		SELECT 
			COALESCE(sub.id, '00000000-0000-0000-0000-000000000000'::uuid) AS submission_id,
			a.id AS assignment_id,
			sp.id AS student_id,
			u.full_name AS student_name,
			sp.student_number AS student_nisn,
			sub.submission_text,
			sub.file_url,
			sub.submitted_at,
			sub.score,
			sub.feedback,
			sub.graded_at,
			CASE 
				WHEN sub.id IS NULL THEN 'not_submitted'
				WHEN sub.score IS NOT NULL THEN 'graded'
				ELSE 'submitted'
			END AS status
		FROM assignments a
		JOIN enrollments e ON e.course_id = a.course_id
		JOIN student_profiles sp ON sp.id = e.student_id
		JOIN users u ON u.id = sp.user_id
		LEFT JOIN assignment_submissions sub ON sub.assignment_id = a.id AND sub.student_id = sp.id
		WHERE a.id = $1
		ORDER BY u.full_name ASC
	`
	rows, err := r.db.Pool.Query(ctx, query, assignmentID)
	if err != nil {
		return nil, fmt.Errorf("query submissions: %w", err)
	}
	defer rows.Close()

	list := make([]models.AssignmentSubmissionListItem, 0)
	for rows.Next() {
		var item models.AssignmentSubmissionListItem
		if err := rows.Scan(
			&item.ID, &item.AssignmentID, &item.StudentID, &item.StudentName, &item.StudentNISN,
			&item.SubmissionText, &item.FileURL, &item.SubmittedAt, &item.Score, &item.Feedback, &item.GradedAt,
			&item.Status,
		); err != nil {
			return nil, fmt.Errorf("scan submission row: %w", err)
		}
		list = append(list, item)
	}
	return list, nil
}

func (r *AssessmentRepository) GradeSubmission(ctx context.Context, submissionID string, req *models.GradeSubmissionRequest) error {
	query := `
		UPDATE assignment_submissions
		SET score = $1, feedback = $2, graded_at = CURRENT_TIMESTAMP
		WHERE id = $3
	`
	cmd, err := r.db.Pool.Exec(ctx, query, req.Score, req.Feedback, submissionID)
	if err != nil {
		return fmt.Errorf("grade submission: %w", err)
	}
	if cmd.RowsAffected() == 0 {
		return errors.New("pengumpulan tugas tidak ditemukan")
	}
	return nil
}

// ============================================================================
// 4. KUIS (QUIZZES) & PERTANYAAN KUIS (QUIZ QUESTIONS)
// ============================================================================

func (r *AssessmentRepository) GetQuizzesByCourse(ctx context.Context, courseID string) ([]models.QuizListItem, error) {
	query := `
		SELECT 
			q.id, q.course_id, q.section_id, q.title, q.description, q.duration_minutes, q.start_time, q.end_time, q.shuffle_questions,
			(SELECT COUNT(*) FROM quiz_questions WHERE quiz_id = q.id) AS question_count,
			COALESCE((SELECT SUM(points) FROM quiz_questions WHERE quiz_id = q.id), 0) AS total_points,
			(SELECT COUNT(*) FROM quiz_attempts WHERE quiz_id = q.id) AS attempts_count,
			q.created_at, q.updated_at
		FROM quizzes q
		WHERE q.course_id = $1
		ORDER BY q.created_at ASC
	`
	rows, err := r.db.Pool.Query(ctx, query, courseID)
	if err != nil {
		return nil, fmt.Errorf("query quizzes by course: %w", err)
	}
	defer rows.Close()

	list := make([]models.QuizListItem, 0)
	for rows.Next() {
		var item models.QuizListItem
		if err := rows.Scan(
			&item.ID, &item.CourseID, &item.SectionID, &item.Title, &item.Description,
			&item.DurationMinutes, &item.StartTime, &item.EndTime, &item.ShuffleQuestions,
			&item.QuestionCount, &item.TotalPoints, &item.AttemptsCount,
			&item.CreatedAt, &item.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan quiz row: %w", err)
		}
		list = append(list, item)
	}
	return list, nil
}

func (r *AssessmentRepository) GetQuizByID(ctx context.Context, id string) (*models.QuizDetail, error) {
	query := `
		SELECT 
			q.id, q.course_id, q.section_id, q.title, q.description, q.duration_minutes, q.start_time, q.end_time, q.shuffle_questions,
			(SELECT COUNT(*) FROM quiz_questions WHERE quiz_id = q.id) AS question_count,
			COALESCE((SELECT SUM(points) FROM quiz_questions WHERE quiz_id = q.id), 0) AS total_points,
			(SELECT COUNT(*) FROM quiz_attempts WHERE quiz_id = q.id) AS attempts_count,
			q.created_at, q.updated_at
		FROM quizzes q
		WHERE q.id = $1
	`
	var detail models.QuizDetail
	err := r.db.Pool.QueryRow(ctx, query, id).Scan(
		&detail.ID, &detail.CourseID, &detail.SectionID, &detail.Title, &detail.Description,
		&detail.DurationMinutes, &detail.StartTime, &detail.EndTime, &detail.ShuffleQuestions,
		&detail.QuestionCount, &detail.TotalPoints, &detail.AttemptsCount,
		&detail.CreatedAt, &detail.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("kuis tidak ditemukan")
		}
		return nil, fmt.Errorf("query quiz by id: %w", err)
	}

	// Ambil butir pertanyaan yang ditautkan ke kuis
	qQuery := `
		SELECT 
			qq.quiz_id, qq.question_id, qq.points, qq.order_index,
			q.bank_id, q.type, q.prompt, q.media_type, q.media_url, q.media_settings, q.options, q.explanation, q.created_at, q.updated_at
		FROM quiz_questions qq
		JOIN questions q ON q.id = qq.question_id
		WHERE qq.quiz_id = $1
		ORDER BY qq.order_index ASC, qq.question_id ASC
	`
	qRows, err := r.db.Pool.Query(ctx, qQuery, id)
	if err != nil {
		return nil, fmt.Errorf("query quiz questions: %w", err)
	}
	defer qRows.Close()

	detail.Questions = make([]models.QuizQuestionDetail, 0)
	for qRows.Next() {
		var qq models.QuizQuestionDetail
		var optionsJSON []byte
		var mediaSettingsJSON []byte

		if err := qRows.Scan(
			&qq.QuizID, &qq.QuestionID, &qq.Points, &qq.OrderIndex,
			&qq.Question.BankID, &qq.Question.Type, &qq.Question.Prompt,
			&qq.Question.MediaType, &qq.Question.MediaURL, &mediaSettingsJSON,
			&optionsJSON, &qq.Question.Explanation, &qq.Question.CreatedAt, &qq.Question.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan quiz question row: %w", err)
		}
		qq.Question.ID = qq.QuestionID

		if len(optionsJSON) > 0 {
			_ = json.Unmarshal(optionsJSON, &qq.Question.Options)
		} else {
			qq.Question.Options = []models.QuestionOption{}
		}

		if len(mediaSettingsJSON) > 0 {
			qq.Question.MediaSettings = mediaSettingsJSON
		} else {
			qq.Question.MediaSettings = json.RawMessage("{}")
		}

		detail.Questions = append(detail.Questions, qq)
	}

	return &detail, nil
}

func (r *AssessmentRepository) CreateQuiz(ctx context.Context, req *models.CreateQuizRequest) (*models.QuizListItem, error) {
	var sectionIDParam *string = req.SectionID
	if sectionIDParam != nil && *sectionIDParam == "" {
		sectionIDParam = nil
	}

	duration := req.DurationMinutes
	if duration <= 0 {
		duration = 60
	}

	query := `
		INSERT INTO quizzes (course_id, section_id, title, description, duration_minutes, start_time, end_time, shuffle_questions)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id
	`
	var id string
	err := r.db.Pool.QueryRow(ctx, query,
		req.CourseID, sectionIDParam, req.Title, req.Description, duration, req.StartTime, req.EndTime, req.ShuffleQuestions,
	).Scan(&id)
	if err != nil {
		return nil, fmt.Errorf("insert quiz: %w", err)
	}

	detail, err := r.GetQuizByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &detail.QuizListItem, nil
}

func (r *AssessmentRepository) UpdateQuiz(ctx context.Context, id string, req *models.UpdateQuizRequest) (*models.QuizListItem, error) {
	var sectionIDParam *string = req.SectionID
	if sectionIDParam != nil && *sectionIDParam == "" {
		sectionIDParam = nil
	}

	duration := req.DurationMinutes
	if duration <= 0 {
		duration = 60
	}

	query := `
		UPDATE quizzes
		SET section_id = $1, title = $2, description = $3, duration_minutes = $4, start_time = $5, end_time = $6, shuffle_questions = $7, updated_at = CURRENT_TIMESTAMP
		WHERE id = $8
	`
	cmd, err := r.db.Pool.Exec(ctx, query,
		sectionIDParam, req.Title, req.Description, duration, req.StartTime, req.EndTime, req.ShuffleQuestions, id,
	)
	if err != nil {
		return nil, fmt.Errorf("update quiz: %w", err)
	}
	if cmd.RowsAffected() == 0 {
		return nil, errors.New("kuis tidak ditemukan")
	}

	detail, err := r.GetQuizByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &detail.QuizListItem, nil
}

func (r *AssessmentRepository) DeleteQuiz(ctx context.Context, id string) error {
	cmd, err := r.db.Pool.Exec(ctx, "DELETE FROM quizzes WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("delete quiz: %w", err)
	}
	if cmd.RowsAffected() == 0 {
		return errors.New("kuis tidak ditemukan")
	}
	return nil
}

func (r *AssessmentRepository) AddQuestionToQuiz(ctx context.Context, quizID string, req *models.AddQuizQuestionRequest) error {
	points := req.Points
	if points <= 0 {
		points = 10.00
	}
	orderIndex := req.OrderIndex
	if orderIndex <= 0 {
		// Dapatkan index tertinggi saat ini
		var maxOrder int
		_ = r.db.Pool.QueryRow(ctx, "SELECT COALESCE(MAX(order_index), 0) FROM quiz_questions WHERE quiz_id = $1", quizID).Scan(&maxOrder)
		orderIndex = maxOrder + 1
	}

	query := `
		INSERT INTO quiz_questions (quiz_id, question_id, points, order_index)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (quiz_id, question_id) 
		DO UPDATE SET points = EXCLUDED.points, order_index = EXCLUDED.order_index
	`
	_, err := r.db.Pool.Exec(ctx, query, quizID, req.QuestionID, points, orderIndex)
	if err != nil {
		return fmt.Errorf("add question to quiz: %w", err)
	}
	return nil
}

func (r *AssessmentRepository) RemoveQuestionFromQuiz(ctx context.Context, quizID string, questionID string) error {
	cmd, err := r.db.Pool.Exec(ctx, "DELETE FROM quiz_questions WHERE quiz_id = $1 AND question_id = $2", quizID, questionID)
	if err != nil {
		return fmt.Errorf("remove question from quiz: %w", err)
	}
	if cmd.RowsAffected() == 0 {
		return errors.New("pertanyaan kuis tidak ditemukan")
	}
	return nil
}

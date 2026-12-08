package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"math"
	"math/rand"
	"strings"
	"time"

	"cbt-backend/internal/database"
	"cbt-backend/internal/models"

	"github.com/google/uuid"
)

type ExamCenterRepository struct {
	db *database.DB
}

func NewExamCenterRepository(db *database.DB) *ExamCenterRepository {
	return &ExamCenterRepository{db: db}
}

// ============================================================================
// 1. MASTER RUANG UJIAN (EXAM ROOMS)
// ============================================================================

func (r *ExamCenterRepository) ListRooms(ctx context.Context) ([]models.ExamRoom, error) {
	query := `
		SELECT id, name, room_code, capacity, location, description, is_active, created_at, updated_at
		FROM exam_rooms
		ORDER BY room_code ASC
	`
	rows, err := r.db.Pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list rooms: %w", err)
	}
	defer rows.Close()

	var rooms []models.ExamRoom
	for rows.Next() {
		var rm models.ExamRoom
		if err := rows.Scan(
			&rm.ID, &rm.Name, &rm.RoomCode, &rm.Capacity, &rm.Location,
			&rm.Description, &rm.IsActive, &rm.CreatedAt, &rm.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan room: %w", err)
		}
		rooms = append(rooms, rm)
	}
	return rooms, nil
}

func (r *ExamCenterRepository) GetRoomByID(ctx context.Context, id string) (*models.ExamRoom, error) {
	query := `
		SELECT id, name, room_code, capacity, location, description, is_active, created_at, updated_at
		FROM exam_rooms WHERE id = $1
	`
	var rm models.ExamRoom
	err := r.db.Pool.QueryRow(ctx, query, id).Scan(
		&rm.ID, &rm.Name, &rm.RoomCode, &rm.Capacity, &rm.Location,
		&rm.Description, &rm.IsActive, &rm.CreatedAt, &rm.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, database.ErrNoRows) {
			return nil, errors.New("ruang ujian tidak ditemukan")
		}
		return nil, fmt.Errorf("get room: %w", err)
	}
	return &rm, nil
}

func (r *ExamCenterRepository) CreateRoom(ctx context.Context, req *models.CreateExamRoomRequest) (*models.ExamRoom, error) {
	newID := uuid.New().String()
	query := `
		INSERT INTO exam_rooms (id, name, room_code, capacity, location, description, is_active)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, name, room_code, capacity, location, description, is_active, created_at, updated_at
	`
	var rm models.ExamRoom
	err := r.db.Pool.QueryRow(ctx, query,
		newID, req.Name, strings.ToUpper(strings.TrimSpace(req.RoomCode)), req.Capacity,
		req.Location, req.Description, req.IsActive,
	).Scan(
		&rm.ID, &rm.Name, &rm.RoomCode, &rm.Capacity, &rm.Location,
		&rm.Description, &rm.IsActive, &rm.CreatedAt, &rm.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("create room: %w", err)
	}
	return &rm, nil
}

func (r *ExamCenterRepository) UpdateRoom(ctx context.Context, id string, req *models.UpdateExamRoomRequest) (*models.ExamRoom, error) {
	query := `
		UPDATE exam_rooms
		SET name = $1, room_code = $2, capacity = $3, location = $4,
		    description = $5, is_active = $6, updated_at = CURRENT_TIMESTAMP
		WHERE id = $7
		RETURNING id, name, room_code, capacity, location, description, is_active, created_at, updated_at
	`
	var rm models.ExamRoom
	err := r.db.Pool.QueryRow(ctx, query,
		req.Name, strings.ToUpper(strings.TrimSpace(req.RoomCode)), req.Capacity,
		req.Location, req.Description, req.IsActive, id,
	).Scan(
		&rm.ID, &rm.Name, &rm.RoomCode, &rm.Capacity, &rm.Location,
		&rm.Description, &rm.IsActive, &rm.CreatedAt, &rm.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("update room: %w", err)
	}
	return &rm, nil
}

func (r *ExamCenterRepository) DeleteRoom(ctx context.Context, id string) error {
	cmd, err := r.db.Pool.Exec(ctx, "DELETE FROM exam_rooms WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("delete room: %w", err)
	}
	if cmd.RowsAffected() == 0 {
		return errors.New("ruang ujian tidak ditemukan")
	}
	return nil
}

// ============================================================================
// 2. MASTER SESI WAKTU (EXAM SESSIONS)
// ============================================================================

func (r *ExamCenterRepository) ListSessions(ctx context.Context) ([]models.ExamSession, error) {
	query := `
		SELECT id, name, session_code, start_time, end_time, description, created_at, updated_at
		FROM exam_sessions
		ORDER BY start_time ASC
	`
	rows, err := r.db.Pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list sessions: %w", err)
	}
	defer rows.Close()

	var sessions []models.ExamSession
	for rows.Next() {
		var s models.ExamSession
		if err := rows.Scan(
			&s.ID, &s.Name, &s.SessionCode, &s.StartTime, &s.EndTime,
			&s.Description, &s.CreatedAt, &s.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan session: %w", err)
		}
		sessions = append(sessions, s)
	}
	return sessions, nil
}

func (r *ExamCenterRepository) GetSessionByID(ctx context.Context, id string) (*models.ExamSession, error) {
	query := `
		SELECT id, name, session_code, start_time, end_time, description, created_at, updated_at
		FROM exam_sessions WHERE id = $1
	`
	var s models.ExamSession
	err := r.db.Pool.QueryRow(ctx, query, id).Scan(
		&s.ID, &s.Name, &s.SessionCode, &s.StartTime, &s.EndTime,
		&s.Description, &s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, database.ErrNoRows) {
			return nil, errors.New("sesi ujian tidak ditemukan")
		}
		return nil, fmt.Errorf("get session: %w", err)
	}
	return &s, nil
}

func (r *ExamCenterRepository) CreateSession(ctx context.Context, req *models.CreateExamSessionRequest) (*models.ExamSession, error) {
	newID := uuid.New().String()
	query := `
		INSERT INTO exam_sessions (id, name, session_code, start_time, end_time, description)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, name, session_code, start_time, end_time, description, created_at, updated_at
	`
	var s models.ExamSession
	err := r.db.Pool.QueryRow(ctx, query,
		newID, req.Name, strings.ToUpper(strings.TrimSpace(req.SessionCode)),
		req.StartTime, req.EndTime, req.Description,
	).Scan(
		&s.ID, &s.Name, &s.SessionCode, &s.StartTime, &s.EndTime,
		&s.Description, &s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("create session: %w", err)
	}
	return &s, nil
}

func (r *ExamCenterRepository) UpdateSession(ctx context.Context, id string, req *models.UpdateExamSessionRequest) (*models.ExamSession, error) {
	query := `
		UPDATE exam_sessions
		SET name = $1, session_code = $2, start_time = $3, end_time = $4,
		    description = $5, updated_at = CURRENT_TIMESTAMP
		WHERE id = $6
		RETURNING id, name, session_code, start_time, end_time, description, created_at, updated_at
	`
	var s models.ExamSession
	err := r.db.Pool.QueryRow(ctx, query,
		req.Name, strings.ToUpper(strings.TrimSpace(req.SessionCode)),
		req.StartTime, req.EndTime, req.Description, id,
	).Scan(
		&s.ID, &s.Name, &s.SessionCode, &s.StartTime, &s.EndTime,
		&s.Description, &s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("update session: %w", err)
	}
	return &s, nil
}

func (r *ExamCenterRepository) DeleteSession(ctx context.Context, id string) error {
	cmd, err := r.db.Pool.Exec(ctx, "DELETE FROM exam_sessions WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	if cmd.RowsAffected() == 0 {
		return errors.New("sesi ujian tidak ditemukan")
	}
	return nil
}

// ============================================================================
// 3. INDUK EVENT UJIAN (EXAM EVENTS)
// ============================================================================

func (r *ExamCenterRepository) ListEvents(ctx context.Context, academicYearID, semesterID, status string) ([]models.ExamEventListItem, error) {
	_ = r.AutoCloseExpiredSchedulesAndRooms(ctx)

	var conditions []string
	var args []any
	argIdx := 1

	if academicYearID != "" {
		conditions = append(conditions, fmt.Sprintf("ee.academic_year_id = $%d", argIdx))
		args = append(args, academicYearID)
		argIdx++
	}
	if semesterID != "" {
		conditions = append(conditions, fmt.Sprintf("ee.semester_id = $%d", argIdx))
		args = append(args, semesterID)
		argIdx++
	}
	if status != "" && status != "all" {
		conditions = append(conditions, fmt.Sprintf("ee.status = $%d", argIdx))
		args = append(args, status)
		argIdx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	query := fmt.Sprintf(`
		SELECT ee.id, ee.academic_year_id, ay.name AS academic_year_name,
		       ee.semester_id, sem.name AS semester_name, ee.title, ee.exam_type,
		       ee.start_date, ee.end_date, ee.status,
		       ee.description,
		       (SELECT COUNT(*) FROM exam_event_classes WHERE event_id = ee.id) AS classes_count,
		       (SELECT COUNT(*) FROM exam_event_allocations WHERE event_id = ee.id) AS allocations_count,
		       (SELECT COUNT(*) FROM exam_schedules WHERE event_id = ee.id) AS schedules_count,
		       COALESCE(GROUP_CONCAT(DISTINCT c.name), '') AS target_class_names,
		       COALESCE(GROUP_CONCAT(DISTINCT c.id), '') AS target_class_ids,
		       ee.created_at, ee.updated_at
		FROM exam_events ee
		JOIN academic_years ay ON ee.academic_year_id = ay.id
		JOIN semesters sem ON ee.semester_id = sem.id
		LEFT JOIN exam_event_classes eec ON ee.id = eec.event_id
		LEFT JOIN classes c ON eec.class_id = c.id
		%s
		GROUP BY ee.id, ay.name, sem.name
		ORDER BY ee.start_date DESC, ee.created_at DESC
	`, whereClause)

	rows, err := r.db.Pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list events: %w", err)
	}
	defer rows.Close()

	var events []models.ExamEventListItem
	for rows.Next() {
		var item models.ExamEventListItem
		var classNamesStr, classIDsStr string
		if err := rows.Scan(
			&item.ID, &item.AcademicYearID, &item.AcademicYearName,
			&item.SemesterID, &item.SemesterName, &item.Title, &item.ExamType,
			&item.StartDate, &item.EndDate, &item.Status,
			&item.Description, &item.ClassesCount, &item.AllocationsCount, &item.SchedulesCount,
			&classNamesStr, &classIDsStr, &item.CreatedAt, &item.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan event item: %w", err)
		}
		if classNamesStr != "" {
			item.TargetClassNames = strings.Split(classNamesStr, ",")
		} else {
			item.TargetClassNames = []string{}
		}
		if classIDsStr != "" {
			item.TargetClassIDs = strings.Split(classIDsStr, ",")
		} else {
			item.TargetClassIDs = []string{}
		}
		events = append(events, item)
	}
	return events, nil
}

func (r *ExamCenterRepository) GetEventDetail(ctx context.Context, id string) (*models.ExamEventDetail, error) {
	query := `
		SELECT ee.id, ee.academic_year_id, ay.name AS academic_year_name,
		       ee.semester_id, sem.name AS semester_name, ee.title, ee.exam_type,
		       ee.start_date, ee.end_date, ee.status,
		       ee.description,
		       (SELECT COUNT(*) FROM exam_event_allocations WHERE event_id = ee.id) AS total_allocated,
		       (SELECT COUNT(*) FROM exam_schedules WHERE event_id = ee.id) AS total_schedules,
		       ee.created_at, ee.updated_at
		FROM exam_events ee
		JOIN academic_years ay ON ee.academic_year_id = ay.id
		JOIN semesters sem ON ee.semester_id = sem.id
		WHERE ee.id = $1
	`
	var d models.ExamEventDetail
	err := r.db.Pool.QueryRow(ctx, query, id).Scan(
		&d.ID, &d.AcademicYearID, &d.AcademicYearName,
		&d.SemesterID, &d.SemesterName, &d.Title, &d.ExamType,
		&d.StartDate, &d.EndDate, &d.Status,
		&d.Description, &d.TotalAllocated, &d.TotalSchedules,
		&d.CreatedAt, &d.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, database.ErrNoRows) {
			return nil, errors.New("event ujian tidak ditemukan")
		}
		return nil, fmt.Errorf("get event detail: %w", err)
	}

	// Ambil kelas peserta
	classQuery := `
		SELECT c.id, c.name, c.grade_level,
		       (SELECT COUNT(*) FROM class_students cs JOIN student_profiles sp ON cs.student_id = sp.id JOIN users u ON sp.user_id = u.id WHERE cs.class_id = c.id AND cs.academic_status = 'active' AND u.status = 'active') AS student_count
		FROM exam_event_classes eec
		JOIN classes c ON eec.class_id = c.id
		WHERE eec.event_id = $1
		ORDER BY c.grade_level ASC, c.name ASC
	`
	cRows, err := r.db.Pool.Query(ctx, classQuery, id)
	if err == nil {
		defer cRows.Close()
		var classes []models.EventTargetClass
		for cRows.Next() {
			var ci models.EventTargetClass
			if err := cRows.Scan(&ci.ID, &ci.Name, &ci.GradeLevel, &ci.StudentCount); err == nil {
				classes = append(classes, ci)
			}
		}
		d.TargetClasses = classes
	}

	return &d, nil
}

func (r *ExamCenterRepository) CreateEvent(ctx context.Context, req *models.CreateExamEventRequest) (*models.ExamEventDetail, error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx create event: %w", err)
	}
	defer tx.Rollback(ctx)

	newEventID := uuid.New().String()
	eventStatus := "draft"
	if strings.TrimSpace(req.Status) != "" {
		eventStatus = strings.TrimSpace(req.Status)
	}
	insertEvent := `
		INSERT INTO exam_events (
			id, academic_year_id, semester_id, title, exam_type,
			start_date, end_date, status, description
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id
	`
	var eventID string
	err = tx.QueryRow(ctx, insertEvent,
		newEventID, req.AcademicYearID, req.SemesterID, req.Title, req.ExamType,
		req.StartDate, req.EndDate, eventStatus, req.Description,
	).Scan(&eventID)
	if err != nil {
		return nil, fmt.Errorf("insert event: %w", err)
	}

	targetClasses := req.ClassIDs
	if len(targetClasses) == 0 {
		cRows, err := tx.Query(ctx, "SELECT c.id FROM classes c WHERE c.semester_id = $1", req.SemesterID)
		if err == nil {
			for cRows.Next() {
				var cid string
				if err := cRows.Scan(&cid); err == nil {
					targetClasses = append(targetClasses, cid)
				}
			}
			cRows.Close()
		}
	}

	// Hubungkan kelas
	for _, classID := range targetClasses {
		_, err := tx.Exec(ctx, "INSERT INTO exam_event_classes (event_id, class_id) VALUES ($1, $2) ON CONFLICT DO NOTHING", eventID, classID)
		if err != nil {
			return nil, fmt.Errorf("insert event class: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit tx create event: %w", err)
	}

	return r.GetEventDetail(ctx, eventID)
}

func (r *ExamCenterRepository) UpdateEvent(ctx context.Context, id string, req *models.UpdateExamEventRequest) (*models.ExamEventDetail, error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx update event: %w", err)
	}
	defer tx.Rollback(ctx)

	updateEvent := `
		UPDATE exam_events
		SET title = $1, exam_type = $2,
		    start_date = $3, end_date = $4, status = $5, description = $6,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = $7
	`
	cmd, err := tx.Exec(ctx, updateEvent,
		req.Title, req.ExamType,
		req.StartDate, req.EndDate, req.Status, req.Description, id,
	)
	if err != nil {
		return nil, fmt.Errorf("update event: %w", err)
	}
	if cmd.RowsAffected() == 0 {
		return nil, errors.New("event ujian tidak ditemukan")
	}

	// Update classes
	if req.ClassIDs != nil {
		_, _ = tx.Exec(ctx, "DELETE FROM exam_event_classes WHERE event_id = $1", id)
		for _, classID := range req.ClassIDs {
			_, err := tx.Exec(ctx, "INSERT INTO exam_event_classes (event_id, class_id) VALUES ($1, $2) ON CONFLICT DO NOTHING", id, classID)
			if err != nil {
				return nil, fmt.Errorf("insert event class: %w", err)
			}
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit tx update event: %w", err)
	}

	return r.GetEventDetail(ctx, id)
}

func (r *ExamCenterRepository) DeleteEvent(ctx context.Context, id string) error {
	cmd, err := r.db.Pool.Exec(ctx, "DELETE FROM exam_events WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("delete event: %w", err)
	}
	if cmd.RowsAffected() == 0 {
		return errors.New("event ujian tidak ditemukan")
	}
	return nil
}

// ============================================================================
// 4. ALOKASI & PLOTTING KURSI PESERTA EVENT (SILANG ROMBEL FLEKSIBEL)
// ============================================================================

func (r *ExamCenterRepository) ListEventAllocations(ctx context.Context, eventID, roomID, sessionID, classID string) ([]models.ExamEventAllocationItem, error) {
	var conditions []string
	conditions = append(conditions, "eea.event_id = $1")
	args := []any{eventID}
	argIdx := 2

	if roomID != "" && roomID != "all" {
		conditions = append(conditions, fmt.Sprintf("eea.room_id = $%d", argIdx))
		args = append(args, roomID)
		argIdx++
	}
	if sessionID != "" && sessionID != "all" {
		conditions = append(conditions, fmt.Sprintf("eea.session_id = $%d", argIdx))
		args = append(args, sessionID)
		argIdx++
	}
	if classID != "" && classID != "all" {
		conditions = append(conditions, fmt.Sprintf("cs.class_id = $%d", argIdx))
		args = append(args, classID)
		argIdx++
	}

	query := fmt.Sprintf(`
		SELECT eea.id, eea.event_id, eea.student_id, u.full_name AS student_name,
		       sp.student_number AS student_nisn, COALESCE(c.name, '-') AS student_class, COALESCE(cs.class_id, '') AS student_class_id,
		       u.username AS student_username,
		       eea.room_id, r.name AS room_name, r.room_code,
		       eea.session_id, s.name AS session_name, s.session_code,
		       s.start_time, s.end_time, eea.seat_number, eea.notes, eea.created_at
		FROM exam_event_allocations eea
		JOIN student_profiles sp ON eea.student_id = sp.id
		JOIN users u ON sp.user_id = u.id
		LEFT JOIN class_students cs ON sp.id = cs.student_id AND cs.academic_status = 'active'
		LEFT JOIN classes c ON cs.class_id = c.id
		JOIN exam_rooms r ON eea.room_id = r.id
		JOIN exam_sessions s ON eea.session_id = s.id
		WHERE %s
		ORDER BY r.room_code ASC, s.start_time ASC, eea.seat_number ASC
	`, strings.Join(conditions, " AND "))

	rows, err := r.db.Pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list event allocations: %w", err)
	}
	defer rows.Close()

	var list []models.ExamEventAllocationItem
	for rows.Next() {
		var item models.ExamEventAllocationItem
		if err := rows.Scan(
			&item.ID, &item.EventID, &item.StudentID, &item.StudentName,
			&item.StudentNISN, &item.StudentClass, &item.StudentClassID,
			&item.StudentUsername, &item.RoomID, &item.RoomName, &item.RoomCode,
			&item.SessionID, &item.SessionName, &item.SessionCode,
			&item.StartTime, &item.EndTime, &item.SeatNumber, &item.Notes, &item.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan event allocation: %w", err)
		}
		list = append(list, item)
	}
	return list, nil
}

func (r *ExamCenterRepository) ClearEventAllocations(ctx context.Context, eventID string) error {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("clear allocations begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	// 1. Cek apakah ada ujian yang sedang berlangsung atau sudah selesai
	var ongoingCount int
	err = tx.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM student_exam_attempts sea
		JOIN exam_schedules es ON sea.schedule_id = es.id
		WHERE es.event_id = $1 AND sea.attempt_status NOT IN ('not_started')
	`, eventID).Scan(&ongoingCount)
	if err == nil && ongoingCount > 0 {
		return errors.New("tidak dapat mereset alokasi karena sebagian siswa telah memulai atau menyelesaikan ujian")
	}

	// 2. Hapus entri lembar ujian siswa yang belum dimulai
	_, _ = tx.Exec(ctx, `
		DELETE FROM student_exam_attempts
		WHERE schedule_id IN (SELECT id FROM exam_schedules WHERE event_id = $1)
		  AND attempt_status = 'not_started'
	`, eventID)

	// 3. Hapus seluruh jadwal ruangan pengawas yang masih standby (karena ruangan sudah tidak memuat siswa)
	_, _ = tx.Exec(ctx, `
		DELETE FROM exam_schedule_rooms
		WHERE schedule_id IN (SELECT id FROM exam_schedules WHERE event_id = $1)
		  AND room_status = 'standby'
	`, eventID)

	// 4. Hapus alokasi kursi siswa
	_, err = tx.Exec(ctx, "DELETE FROM exam_event_allocations WHERE event_id = $1", eventID)
	if err != nil {
		return fmt.Errorf("clear allocations: %w", err)
	}

	return tx.Commit(ctx)
}

func (r *ExamCenterRepository) GetUnallocatedStudents(ctx context.Context, eventID, classID string) ([]models.UnallocatedStudentItem, error) {
	var classCondition string
	args := []any{eventID}
	if classID != "" && classID != "all" {
		classCondition = "AND cs.class_id = $2"
		args = append(args, classID)
	}

	query := fmt.Sprintf(`
		SELECT
			sp.id AS student_id,
			u.full_name AS student_name,
			sp.student_number AS student_nisn,
			c.id AS class_id,
			c.name AS class_name,
			c.grade_level,
			u.username AS student_username
		FROM classes c
		JOIN class_students cs ON cs.class_id = c.id AND cs.academic_status = 'active'
		JOIN student_profiles sp ON cs.student_id = sp.id
		JOIN users u ON sp.user_id = u.id AND u.status = 'active'
		WHERE (
		    EXISTS (
		        SELECT 1 FROM exam_event_classes eec
		        WHERE eec.event_id = $1 AND eec.class_id = c.id
		    )
		    OR EXISTS (
		        SELECT 1
		        FROM exam_schedule_classes esc
		        JOIN exam_schedules es ON es.id = esc.schedule_id
		        WHERE es.event_id = $1 AND esc.class_id = c.id
		    )
		  )
		  AND sp.id NOT IN (SELECT student_id FROM exam_event_allocations WHERE event_id = $1)
		  %s
		GROUP BY sp.id
		ORDER BY c.grade_level ASC, c.name ASC, u.full_name ASC
	`, classCondition)

	rows, err := r.db.Pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("get unallocated students: %w", err)
	}
	defer rows.Close()

	var list []models.UnallocatedStudentItem
	for rows.Next() {
		var item models.UnallocatedStudentItem
		if err := rows.Scan(
			&item.StudentID, &item.StudentName, &item.StudentNISN,
			&item.ClassID, &item.ClassName, &item.GradeLevel, &item.StudentUsername,
		); err != nil {
			return nil, fmt.Errorf("scan unallocated student: %w", err)
		}
		list = append(list, item)
	}
	return list, nil
}

func (r *ExamCenterRepository) ManualAllocateStudents(ctx context.Context, eventID string, req *models.ManualAllocateEventRequest) error {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx manual allocate: %w", err)
	}
	defer tx.Rollback(ctx)

	// 1. Cek ruangan dan kapasitas
	var roomCapacity int
	err = tx.QueryRow(ctx, "SELECT capacity FROM exam_rooms WHERE id = $1 AND is_active = true", req.RoomID).Scan(&roomCapacity)
	if err != nil {
		return errors.New("ruangan ujian tidak ditemukan atau sedang nonaktif")
	}

	// 2. Cek sesi
	var sessionExists bool
	err = tx.QueryRow(ctx, "SELECT true FROM exam_sessions WHERE id = $1", req.SessionID).Scan(&sessionExists)
	if err != nil || !sessionExists {
		return errors.New("sesi waktu ujian tidak ditemukan")
	}

	// 3. Susun daftar siswa
	studentPairs := req.Students
	if len(studentPairs) == 0 && len(req.StudentIDs) > 0 {
		for _, sID := range req.StudentIDs {
			studentPairs = append(studentPairs, models.ManualStudentSeatPair{
				StudentID:  sID,
				SeatNumber: 0,
			})
		}
	}
	if len(studentPairs) == 0 {
		return errors.New("tidak ada siswa yang dipilih untuk dialokasikan")
	}

	// 4. Ambil nomor kursi yang sudah terisi di ruangan & sesi ini
	rows, err := tx.Query(ctx, `
		SELECT seat_number, student_id
		FROM exam_event_allocations
		WHERE event_id = $1 AND room_id = $2 AND session_id = $3
	`, eventID, req.RoomID, req.SessionID)
	if err != nil {
		return fmt.Errorf("get occupied seats: %w", err)
	}
	defer rows.Close()

	occupiedSeats := make(map[int]string)
	for rows.Next() {
		var sn int
		var sid string
		if err := rows.Scan(&sn, &sid); err == nil {
			occupiedSeats[sn] = sid
		}
	}
	rows.Close()

	// Jika siswa yang dialokasikan sudah punya kursi di ruangan & sesi ini, bebaskan kursi lamanya agar bisa di-reassign
	for _, sp := range studentPairs {
		for sn, sid := range occupiedSeats {
			if sid == sp.StudentID {
				delete(occupiedSeats, sn)
			}
		}
	}

	// 5. Cek ketersediaan kapasitas
	availableSlots := roomCapacity - len(occupiedSeats)
	if len(studentPairs) > availableSlots {
		return fmt.Errorf("kapasitas ruangan tidak mencukupi (tersedia %d kursi kosong dari kapasitas %d)", availableSlots, roomCapacity)
	}

	// 6. Alokasikan kursi
	insertAllocQuery := `
		INSERT INTO exam_event_allocations (id, event_id, student_id, room_id, session_id, seat_number, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, CURRENT_TIMESTAMP)
		ON CONFLICT (event_id, student_id) DO UPDATE
		SET room_id = EXCLUDED.room_id,
		    session_id = EXCLUDED.session_id,
		    seat_number = EXCLUDED.seat_number,
		    updated_at = CURRENT_TIMESTAMP
	`

	seatPointer := 1
	if req.StartSeat > 1 {
		seatPointer = req.StartSeat
	}

	for _, pair := range studentPairs {
		assignedSeat := pair.SeatNumber
		if assignedSeat > 0 {
			if assignedSeat > roomCapacity {
				return fmt.Errorf("nomor kursi %d melebihi kapasitas ruangan (%d)", assignedSeat, roomCapacity)
			}
			if occupiedBy, exists := occupiedSeats[assignedSeat]; exists && occupiedBy != pair.StudentID {
				return fmt.Errorf("nomor kursi %d sudah ditempati oleh siswa lain", assignedSeat)
			}
		} else {
			// Otomatis cari kursi kosong berikutnya
			found := false
			for s := seatPointer; s <= roomCapacity; s++ {
				if _, exists := occupiedSeats[s]; !exists {
					assignedSeat = s
					seatPointer = s + 1
					found = true
					break
				}
			}
			if !found {
				// Coba cari dari kursi 1
				for s := 1; s < seatPointer; s++ {
					if _, exists := occupiedSeats[s]; !exists {
						assignedSeat = s
						seatPointer = s + 1
						found = true
						break
					}
				}
			}
			if !found {
				return errors.New("tidak ada kursi kosong yang tersedia di ruangan ini")
			}
		}

		occupiedSeats[assignedSeat] = pair.StudentID

		newAllocID := uuid.New().String()
		_, err := tx.Exec(ctx, insertAllocQuery, newAllocID, eventID, pair.StudentID, req.RoomID, req.SessionID, assignedSeat)
		if err != nil {
			return fmt.Errorf("simpan alokasi siswa %s: %w", pair.StudentID, err)
		}
	}

	// 7. Update status event menjadi ready jika masih draft
	_, _ = tx.Exec(ctx, "UPDATE exam_events SET status = 'ready', updated_at = CURRENT_TIMESTAMP WHERE id = $1 AND status = 'draft'", eventID)

	// 8. Sinkronisasi jadwal ruangan & pengerjaan siswa
	syncExistingRoomsQuery := `
		INSERT INTO exam_schedule_rooms (id, schedule_id, room_id, session_id, room_token)
		SELECT lower(hex(randomblob(16))), es.id, eea.room_id, eea.session_id, upper(substr(hex(randomblob(4)), 1, 6))
		FROM exam_schedules es
		JOIN exam_event_allocations eea ON es.event_id = eea.event_id
		JOIN class_students cs ON eea.student_id = cs.student_id AND cs.academic_status = 'active'
		JOIN exam_schedule_classes esc ON es.id = esc.schedule_id AND cs.class_id = esc.class_id
		WHERE es.event_id = $1
		ON CONFLICT (schedule_id, room_id, session_id) DO NOTHING
	`
	if _, err := tx.Exec(ctx, syncExistingRoomsQuery, eventID); err != nil {
		return fmt.Errorf("sync existing schedule rooms: %w", err)
	}

	syncExistingAttemptsQuery := `
		INSERT INTO student_exam_attempts (
			id, schedule_id, student_id, room_id, session_id,
			attendance_status, attempt_status, remaining_seconds, total_questions
		)
		SELECT lower(hex(randomblob(16))), es.id, eea.student_id, eea.room_id, eea.session_id,
		       'pending', 'not_started', es.duration_minutes * 60,
		       COALESCE((SELECT COUNT(*) FROM questions q WHERE q.bank_id = es.bank_soal_id), 0)
		FROM exam_schedules es
		JOIN exam_event_allocations eea ON es.event_id = eea.event_id
		JOIN class_students cs ON eea.student_id = cs.student_id AND cs.academic_status = 'active'
		JOIN exam_schedule_classes esc ON es.id = esc.schedule_id AND cs.class_id = esc.class_id
		WHERE es.event_id = $1
		ON CONFLICT (schedule_id, student_id) DO UPDATE
		SET room_id = EXCLUDED.room_id, session_id = EXCLUDED.session_id
		WHERE student_exam_attempts.attempt_status = 'not_started'
	`
	if _, err := tx.Exec(ctx, syncExistingAttemptsQuery, eventID); err != nil {
		return fmt.Errorf("sync existing student attempts: %w", err)
	}

	// Bersihkan jadwal ruangan yang sudah tidak memiliki siswa & pengawas (orphan rooms)
	cleanupOrphansQuery := `
		DELETE FROM exam_schedule_rooms
		WHERE schedule_id IN (SELECT id FROM exam_schedules WHERE event_id = $1)
		  AND room_status = 'standby'
		  AND is_token_released = false
		  AND proctor_teacher_id IS NULL
		  AND NOT EXISTS (
		      SELECT 1 FROM student_exam_attempts sea
		      WHERE sea.schedule_id = exam_schedule_rooms.schedule_id
		        AND sea.room_id = exam_schedule_rooms.room_id
		        AND sea.session_id = exam_schedule_rooms.session_id
		  )
		  AND NOT EXISTS (
		      SELECT 1 FROM exam_event_allocations eea
		      JOIN class_students cs ON eea.student_id = cs.student_id AND cs.academic_status = 'active'
		      JOIN exam_schedule_classes esc ON esc.schedule_id = exam_schedule_rooms.schedule_id AND cs.class_id = esc.class_id
		      WHERE eea.event_id = $1
		        AND eea.room_id = exam_schedule_rooms.room_id
		        AND eea.session_id = exam_schedule_rooms.session_id
		  )
	`
	_, _ = tx.Exec(ctx, cleanupOrphansQuery, eventID)

	return tx.Commit(ctx)
}

func (r *ExamCenterRepository) UpdateStudentAllocation(ctx context.Context, eventID, allocationID string, req *models.UpdateStudentAllocationRequest) error {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx update allocation: %w", err)
	}
	defer tx.Rollback(ctx)

	// Cek alokasi lama
	var studentID string
	err = tx.QueryRow(ctx, "SELECT student_id FROM exam_event_allocations WHERE id = $1 AND event_id = $2", allocationID, eventID).Scan(&studentID)
	if err != nil {
		return errors.New("data alokasi siswa tidak ditemukan")
	}

	// Cek kapasitas ruangan
	var roomCap int
	err = tx.QueryRow(ctx, "SELECT capacity FROM exam_rooms WHERE id = $1 AND is_active = true", req.RoomID).Scan(&roomCap)
	if err != nil {
		return errors.New("ruangan ujian tidak ditemukan atau nonaktif")
	}

	// Cek sesi
	var sessionExists bool
	err = tx.QueryRow(ctx, "SELECT true FROM exam_sessions WHERE id = $1", req.SessionID).Scan(&sessionExists)
	if err != nil || !sessionExists {
		return errors.New("sesi waktu ujian tidak ditemukan")
	}

	if req.SeatNumber < 1 || req.SeatNumber > roomCap {
		return fmt.Errorf("nomor kursi harus antara 1 sampai %d", roomCap)
	}

	// Cek apakah nomor kursi sudah dipakai siswa lain
	var conflictID string
	err = tx.QueryRow(ctx, `
		SELECT id FROM exam_event_allocations
		WHERE event_id = $1 AND room_id = $2 AND session_id = $3 AND seat_number = $4 AND id != $5
	`, eventID, req.RoomID, req.SessionID, req.SeatNumber, allocationID).Scan(&conflictID)
	if err == nil && conflictID != "" {
		return fmt.Errorf("nomor meja %d sudah terisi oleh siswa lain di ruangan dan sesi ini", req.SeatNumber)
	}

	// Update alokasi
	_, err = tx.Exec(ctx, `
		UPDATE exam_event_allocations
		SET room_id = $1, session_id = $2, seat_number = $3, updated_at = CURRENT_TIMESTAMP
		WHERE id = $4
	`, req.RoomID, req.SessionID, req.SeatNumber, allocationID)
	if err != nil {
		return fmt.Errorf("update allocation: %w", err)
	}

	// Sinkronisasi attempt siswa
	syncAttempts := `
		UPDATE student_exam_attempts
		SET room_id = $1, session_id = $2, updated_at = CURRENT_TIMESTAMP
		WHERE schedule_id IN (SELECT id FROM exam_schedules WHERE event_id = $3)
		  AND student_id = $4
		  AND attempt_status = 'not_started'
	`
	if _, err := tx.Exec(ctx, syncAttempts, req.RoomID, req.SessionID, eventID, studentID); err != nil {
		return fmt.Errorf("sync attempts on update: %w", err)
	}

	// Pastikan jadwal ruangan terhubung
	syncRoom := `
		INSERT INTO exam_schedule_rooms (id, schedule_id, room_id, session_id, room_token)
		SELECT lower(hex(randomblob(16))), es.id, $1, $2, upper(substr(hex(randomblob(4)), 1, 6))
		FROM exam_schedules es
		JOIN exam_schedule_classes esc ON es.id = esc.schedule_id
		JOIN class_students cs ON esc.class_id = cs.class_id AND cs.academic_status = 'active'
		WHERE es.event_id = $3 AND cs.student_id = $4
		ON CONFLICT (schedule_id, room_id, session_id) DO NOTHING
	`
	_, _ = tx.Exec(ctx, syncRoom, req.RoomID, req.SessionID, eventID, studentID)

	// Bersihkan jadwal ruangan yang sudah tidak memiliki siswa & pengawas (orphan rooms)
	cleanupOrphansQuery := `
		DELETE FROM exam_schedule_rooms
		WHERE schedule_id IN (SELECT id FROM exam_schedules WHERE event_id = $1)
		  AND room_status = 'standby'
		  AND is_token_released = false
		  AND proctor_teacher_id IS NULL
		  AND NOT EXISTS (
		      SELECT 1 FROM student_exam_attempts sea
		      WHERE sea.schedule_id = exam_schedule_rooms.schedule_id
		        AND sea.room_id = exam_schedule_rooms.room_id
		        AND sea.session_id = exam_schedule_rooms.session_id
		  )
		  AND NOT EXISTS (
		      SELECT 1 FROM exam_event_allocations eea
		      JOIN class_students cs ON eea.student_id = cs.student_id AND cs.academic_status = 'active'
		      JOIN exam_schedule_classes esc ON esc.schedule_id = exam_schedule_rooms.schedule_id AND cs.class_id = esc.class_id
		      WHERE eea.event_id = $1
		        AND eea.room_id = exam_schedule_rooms.room_id
		        AND eea.session_id = exam_schedule_rooms.session_id
		  )
	`
	_, _ = tx.Exec(ctx, cleanupOrphansQuery, eventID)

	return tx.Commit(ctx)
}

func (r *ExamCenterRepository) DeleteStudentAllocation(ctx context.Context, eventID, allocationID string) error {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx delete allocation: %w", err)
	}
	defer tx.Rollback(ctx)

	var studentID string
	err = tx.QueryRow(ctx, "SELECT student_id FROM exam_event_allocations WHERE id = $1 AND event_id = $2", allocationID, eventID).Scan(&studentID)
	if err != nil {
		return errors.New("data alokasi siswa tidak ditemukan")
	}

	// Cek jika siswa telah memulai ujian
	var activeAttemptCount int
	err = tx.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM student_exam_attempts sea
		JOIN exam_schedules es ON sea.schedule_id = es.id
		WHERE es.event_id = $1 AND sea.student_id = $2 AND sea.attempt_status NOT IN ('not_started')
	`, eventID, studentID).Scan(&activeAttemptCount)
	if err == nil && activeAttemptCount > 0 {
		return errors.New("alokasi meja tidak dapat dilepas karena siswa telah memulai atau menyelesaikan ujian")
	}

	// Hapus entri attempt siswa yang belum dimulai
	_, _ = tx.Exec(ctx, `
		DELETE FROM student_exam_attempts
		WHERE student_id = $1
		  AND schedule_id IN (SELECT id FROM exam_schedules WHERE event_id = $2)
		  AND attempt_status = 'not_started'
	`, studentID, eventID)

	// Hapus alokasi
	cmd, err := tx.Exec(ctx, "DELETE FROM exam_event_allocations WHERE id = $1 AND event_id = $2", allocationID, eventID)
	if err != nil {
		return fmt.Errorf("delete allocation: %w", err)
	}
	if cmd.RowsAffected() == 0 {
		return errors.New("alokasi siswa tidak ditemukan")
	}

	// Bersihkan jadwal ruangan pengawas yang sudah tidak memiliki siswa sama sekali
	_, _ = tx.Exec(ctx, `
		DELETE FROM exam_schedule_rooms
		WHERE schedule_id IN (SELECT id FROM exam_schedules WHERE event_id = $1)
		  AND room_status = 'standby'
		  AND is_token_released = false
		  AND proctor_teacher_id IS NULL
		  AND NOT EXISTS (
		      SELECT 1 FROM student_exam_attempts sea
		      WHERE sea.schedule_id = exam_schedule_rooms.schedule_id
		        AND sea.room_id = exam_schedule_rooms.room_id
		        AND sea.session_id = exam_schedule_rooms.session_id
		  )
		  AND NOT EXISTS (
		      SELECT 1 FROM exam_event_allocations eea
		      JOIN class_students cs ON eea.student_id = cs.student_id AND cs.academic_status = 'active'
		      JOIN exam_schedule_classes esc ON esc.schedule_id = exam_schedule_rooms.schedule_id AND cs.class_id = esc.class_id
		      WHERE eea.event_id = $1
		        AND eea.room_id = exam_schedule_rooms.room_id
		        AND eea.session_id = exam_schedule_rooms.session_id
		  )
	`, eventID)

	return tx.Commit(ctx)
}

// ============================================================================
// 5. JADWAL MATA PELAJARAN (EXAM SCHEDULES)
// ============================================================================

func (r *ExamCenterRepository) ListSchedules(ctx context.Context, eventID string) ([]models.ExamScheduleItem, error) {
	_ = r.AutoCloseExpiredSchedulesAndRooms(ctx)

	query := `
		SELECT es.id, es.event_id, ee.title AS event_title,
		       es.subject_id, sub.name AS subject_name, sub.code AS subject_code,
		       es.bank_soal_id, qb.title AS bank_soal_title,
		       qb.teacher_id AS bank_soal_teacher_id, u_t.full_name AS bank_soal_teacher_name,
		       tp.user_id AS bank_soal_teacher_user_id, qb.created_by_user_id AS bank_soal_created_by_user_id,
		       COALESCE((SELECT COUNT(*) FROM questions q WHERE q.bank_id = qb.id), 0) AS bank_soal_total_questions,
		       COALESCE((SELECT COUNT(*) FROM questions q WHERE q.bank_id = qb.id AND q.type = 'essay'), 0) AS bank_soal_essay_questions,
		       es.exam_date, COALESCE(es.order_index, 1) AS order_index, es.duration_minutes, es.min_duration_minutes,
		       es.passing_grade, COALESCE(qb.mc_weight, es.mc_weight, 100.0) AS mc_weight, COALESCE(qb.essay_weight, es.essay_weight, 0.0) AS essay_weight,
		       es.randomize_questions, es.randomize_options, es.allow_student_review,
		       es.status, es.instructions,
		       (SELECT COUNT(*) FROM exam_schedule_rooms WHERE schedule_id = es.id) AS rooms_assigned_count,
		       COALESCE((SELECT COUNT(*) FROM student_exam_attempts sea WHERE sea.schedule_id = es.id AND (sea.started_at IS NOT NULL OR sea.attempt_status IN ('submitted', 'graded'))), 0) AS started_students_count,
		       COALESCE(GROUP_CONCAT(DISTINCT c.name), '') AS target_class_names,
		       COALESCE(GROUP_CONCAT(DISTINCT c.id), '') AS target_class_ids,
		       COALESCE(es.is_grades_recapitulated, false), es.grades_recapitulated_at, u_recap.full_name AS recapitulated_by_user_name,
		       es.created_at, es.updated_at
		FROM exam_schedules es
		JOIN exam_events ee ON es.event_id = ee.id
		JOIN subjects sub ON es.subject_id = sub.id
		LEFT JOIN question_banks qb ON es.bank_soal_id = qb.id
		LEFT JOIN teacher_profiles tp ON qb.teacher_id = tp.id
		LEFT JOIN users u_t ON tp.user_id = u_t.id
		LEFT JOIN exam_schedule_classes esc ON es.id = esc.schedule_id
		LEFT JOIN classes c ON esc.class_id = c.id
		LEFT JOIN users u_recap ON es.recapitulated_by_user_id = u_recap.id
		WHERE ($1 = '' OR es.event_id = $1)
		GROUP BY es.id, ee.title, sub.name, sub.code, qb.title, qb.id, qb.teacher_id, u_t.full_name, tp.user_id, qb.created_by_user_id, u_recap.full_name
		ORDER BY es.exam_date ASC, es.order_index ASC, es.created_at ASC
	`
	rows, err := r.db.Pool.Query(ctx, query, eventID)
	if err != nil {
		return nil, fmt.Errorf("list schedules: %w", err)
	}
	defer rows.Close()

	var list []models.ExamScheduleItem
	for rows.Next() {
		var item models.ExamScheduleItem
		var classNamesStr, classIDsStr string
		if err := rows.Scan(
			&item.ID, &item.EventID, &item.EventTitle,
			&item.SubjectID, &item.SubjectName, &item.SubjectCode,
			&item.BankSoalID, &item.BankSoalTitle,
			&item.BankSoalTeacherID, &item.BankSoalTeacherName,
			&item.BankSoalTeacherUserID, &item.BankSoalCreatedByUserID,
			&item.BankSoalTotalQuestions, &item.BankSoalEssayQuestions,
			&item.ExamDate, &item.OrderIndex, &item.DurationMinutes, &item.MinDurationMinutes,
			&item.PassingGrade, &item.MCWeight, &item.EssayWeight,
			&item.RandomizeQuestions, &item.RandomizeOptions, &item.AllowStudentReview,
			&item.Status, &item.Instructions, &item.RoomsAssignedCount,
			&item.StartedStudentsCount,
			&classNamesStr,
			&classIDsStr,
			&item.IsGradesRecapitulated, &item.GradesRecapitulatedAt, &item.RecapitulatedByUserName,
			&item.CreatedAt, &item.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan schedule item: %w", err)
		}
		if classNamesStr != "" {
			item.TargetClassNames = strings.Split(classNamesStr, ",")
		} else {
			item.TargetClassNames = []string{}
		}
		if classIDsStr != "" {
			item.TargetClassIDs = strings.Split(classIDsStr, ",")
		} else {
			item.TargetClassIDs = []string{}
		}
		list = append(list, item)
	}

	if len(list) > 0 {
		sesQuery := `
			SELECT 
				esr.schedule_id,
				ses.id AS session_id,
				ses.name AS session_name,
				ses.session_code,
				ses.start_time,
				ses.end_time,
				esr.id AS schedule_room_id,
				COALESCE(r.id, ''),
				COALESCE(r.name, '-'),
				COALESCE(r.room_code, '-'),
				COALESCE(esr.room_token, ''),
				COALESCE(esr.is_token_released, 0),
				COALESCE(esr.proctor_teacher_id, ''),
				COALESCE(u.full_name, '-'),
				COALESCE(esr.room_status, 'standby'),
				(SELECT COUNT(*) FROM student_exam_attempts sea WHERE sea.schedule_id = esr.schedule_id AND sea.session_id = esr.session_id AND sea.room_id = esr.room_id) AS allocated_count,
				(SELECT COUNT(*) FROM student_exam_attempts sea WHERE sea.schedule_id = esr.schedule_id AND sea.session_id = esr.session_id AND sea.room_id = esr.room_id AND sea.attempt_status = 'in_progress') AS in_progress_count,
				(SELECT COUNT(*) FROM student_exam_attempts sea WHERE sea.schedule_id = esr.schedule_id AND sea.session_id = esr.session_id AND sea.room_id = esr.room_id AND sea.attempt_status = 'submitted') AS submitted_count,
				(SELECT COUNT(*) FROM student_exam_attempts sea WHERE sea.schedule_id = esr.schedule_id AND sea.session_id = esr.session_id AND sea.room_id = esr.room_id AND sea.attempt_status = 'not_started') AS not_started_count
			FROM exam_schedule_rooms esr
			JOIN exam_schedules es ON esr.schedule_id = es.id
			JOIN exam_sessions ses ON esr.session_id = ses.id
			LEFT JOIN exam_rooms r ON esr.room_id = r.id
			LEFT JOIN teacher_profiles tp ON esr.proctor_teacher_id = tp.id
			LEFT JOIN users u ON tp.user_id = u.id
			WHERE es.event_id = $1
			ORDER BY esr.schedule_id, ses.start_time, r.name;
		`
		sRows, err := r.db.Pool.Query(ctx, sesQuery, eventID)
		if err == nil {
			defer sRows.Close()

			type sessionKey struct {
				scheduleID string
				sessionID  string
			}
			sessionOrder := make([]sessionKey, 0)
			sessionsData := make(map[sessionKey]*models.ScheduleSessionSummary)

			for sRows.Next() {
				var schID, sesID, sesName, sesCode, sStart, sEnd string
				var schRoomID, rID, rName, rCode, rToken, pTeacherID, pTeacherName, rStatus string
				var isTokRelInt int
				var allocC, inProgC, subC, notStartC int

				if scanErr := sRows.Scan(
					&schID, &sesID, &sesName, &sesCode, &sStart, &sEnd,
					&schRoomID, &rID, &rName, &rCode, &rToken, &isTokRelInt, &pTeacherID, &pTeacherName, &rStatus,
					&allocC, &inProgC, &subC, &notStartC,
				); scanErr == nil {
					key := sessionKey{scheduleID: schID, sessionID: sesID}
					sSummary, exists := sessionsData[key]
					if !exists {
						sSummary = &models.ScheduleSessionSummary{
							SessionID:       sesID,
							SessionName:     sesName,
							SessionCode:     sesCode,
							StartTime:       sStart,
							EndTime:         sEnd,
							RoomNames:       make([]string, 0),
							RoomTokens:      make([]string, 0),
							Rooms:           make([]models.SessionRoomTokenInfo, 0),
							IsTokenReleased: false,
						}
						sessionsData[key] = sSummary
						sessionOrder = append(sessionOrder, key)
					}

					var tID *string
					if pTeacherID != "" {
						tID = &pTeacherID
					}
					var tName *string
					if pTeacherName != "" {
						tName = &pTeacherName
					}

					sSummary.Rooms = append(sSummary.Rooms, models.SessionRoomTokenInfo{
						ScheduleRoomID:  schRoomID,
						RoomID:          rID,
						RoomName:        rName,
						RoomCode:        rCode,
						RoomToken:       rToken,
						IsTokenReleased: isTokRelInt == 1,
						TeacherID:       tID,
						TeacherName:     tName,
						RoomStatus:      rStatus,
						AllocatedCount:  allocC,
						InProgressCount: inProgC,
						SubmittedCount:  subC,
						NotStartedCount: notStartC,
					})

					if rName != "" && rName != "-" {
						sSummary.RoomNames = append(sSummary.RoomNames, rName)
					}
					if rToken != "" {
						sSummary.RoomTokens = append(sSummary.RoomTokens, rToken)
					}
					if isTokRelInt == 1 {
						sSummary.IsTokenReleased = true
					}
					sSummary.AllocatedCount += allocC
					sSummary.InProgressCount += inProgC
					sSummary.SubmittedCount += subC
					sSummary.NotStartedCount += notStartC
				}
			}

			sessionsMap := make(map[string][]models.ScheduleSessionSummary)
			for _, key := range sessionOrder {
				sSummary := sessionsData[key]
				if sSummary.AllocatedCount > 0 && sSummary.SubmittedCount >= sSummary.AllocatedCount {
					sSummary.SessionStatus = "completed"
				} else if sSummary.InProgressCount > 0 {
					sSummary.SessionStatus = "in_progress"
				} else {
					sSummary.SessionStatus = "ready"
				}
				sessionsMap[key.scheduleID] = append(sessionsMap[key.scheduleID], *sSummary)
			}

			for i := range list {
				if sList, ok := sessionsMap[list[i].ID]; ok {
					list[i].Sessions = sList
				} else {
					list[i].Sessions = []models.ScheduleSessionSummary{}
				}
			}
		}
	}

	return list, nil
}

func (r *ExamCenterRepository) CreateSchedule(ctx context.Context, eventID string, req *models.CreateExamScheduleRequest) (*models.ExamScheduleItem, error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx create schedule: %w", err)
	}
	defer tx.Rollback(ctx)

	var bankSoalID *string
	initialStatus := "draft"
	mcWeight := req.MCWeight
	essayWeight := req.EssayWeight
	if mcWeight == 0 && essayWeight == 0 {
		mcWeight = 100.0
		essayWeight = 0.0
	}

	if req.BankSoalID != nil && strings.TrimSpace(*req.BankSoalID) != "" {
		val := strings.TrimSpace(*req.BankSoalID)
		var bStatus string
		var bMCWeight, bEssayWeight float64
		err := tx.QueryRow(ctx, "SELECT status, COALESCE(mc_weight, 100.0), COALESCE(essay_weight, 0.0) FROM question_banks WHERE id = $1", val).Scan(&bStatus, &bMCWeight, &bEssayWeight)
		if err != nil {
			return nil, errors.New("bank soal tidak ditemukan")
		}
		if bStatus != "rilis" {
			return nil, errors.New("hanya bank soal yang berstatus 'rilis' yang dapat ditautkan ke jadwal ujian")
		}
		bankSoalID = &val
		initialStatus = "ready"
		mcWeight = bMCWeight
		essayWeight = bEssayWeight
	}

	newSchedID := uuid.New().String()
	insertSched := `
		INSERT INTO exam_schedules (
			id, event_id, subject_id, bank_soal_id, exam_date, order_index,
			duration_minutes, min_duration_minutes, passing_grade, mc_weight, essay_weight,
			randomize_questions, randomize_options, allow_student_review,
			status, instructions
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
		RETURNING id
	`
	orderIndex := req.OrderIndex
	if orderIndex <= 0 {
		orderIndex = 1
	}

	minDuration := req.MinDurationMinutes
	if minDuration <= 0 {
		minDuration = 35
	}

	passingGrade := req.PassingGrade
	if passingGrade <= 0 {
		passingGrade = 75.0
	}

	var schedID string
	err = tx.QueryRow(ctx, insertSched,
		newSchedID, eventID, req.SubjectID, bankSoalID, req.ExamDate, orderIndex,
		req.DurationMinutes, minDuration, passingGrade, mcWeight, essayWeight,
		req.RandomizeQuestions, req.RandomizeOptions, req.AllowStudentReview,
		initialStatus, req.Instructions,
	).Scan(&schedID)
	if err != nil {
		return nil, fmt.Errorf("insert schedule: %w", err)
	}

	// Hubungkan rombel sasaran
	targetClasses := req.ClassIDs
	if len(targetClasses) == 0 {
		var gradeLevel *int
		if bankSoalID != nil {
			_ = tx.QueryRow(ctx, "SELECT grade_level FROM question_banks WHERE id = $1", *bankSoalID).Scan(&gradeLevel)
		}
		if gradeLevel == nil || *gradeLevel <= 0 {
			_ = tx.QueryRow(ctx, "SELECT grade_level FROM subjects WHERE id = $1", req.SubjectID).Scan(&gradeLevel)
		}

		if gradeLevel != nil && *gradeLevel > 0 {
			cRows, err := tx.Query(ctx, `
				SELECT eec.class_id 
				FROM exam_event_classes eec
				JOIN classes c ON eec.class_id = c.id
				WHERE eec.event_id = $1 AND c.grade_level = $2
			`, eventID, *gradeLevel)
			if err == nil {
				for cRows.Next() {
					var cid string
					if err := cRows.Scan(&cid); err == nil {
						targetClasses = append(targetClasses, cid)
					}
				}
				cRows.Close()
			}
		}

		// Fallback jika belum terisi
		if len(targetClasses) == 0 {
			cRows, err := tx.Query(ctx, "SELECT class_id FROM exam_event_classes WHERE event_id = $1", eventID)
			if err == nil {
				for cRows.Next() {
					var cid string
					if err := cRows.Scan(&cid); err == nil {
						targetClasses = append(targetClasses, cid)
					}
				}
				cRows.Close()
			}
		}
	}

	for _, cid := range targetClasses {
		_, err := tx.Exec(ctx, "INSERT INTO exam_schedule_classes (schedule_id, class_id) VALUES ($1, $2) ON CONFLICT DO NOTHING", schedID, cid)
		if err != nil {
			return nil, fmt.Errorf("insert schedule class: %w", err)
		}
	}

	// Otomatis buat entri exam_schedule_rooms HANYA untuk ruangan dan sesi yang memuat siswa dari rombel jadwal ini
	syncRoomsQuery := `
		INSERT INTO exam_schedule_rooms (id, schedule_id, room_id, session_id, room_token)
		SELECT lower(hex(randomblob(16))), $1, eea.room_id, eea.session_id, upper(substr(hex(randomblob(4)), 1, 6))
		FROM exam_event_allocations eea
		JOIN class_students cs ON eea.student_id = cs.student_id AND cs.academic_status = 'active'
		WHERE eea.event_id = $2
		  AND cs.class_id IN (SELECT class_id FROM exam_schedule_classes WHERE schedule_id = $1)
		GROUP BY eea.room_id, eea.session_id
		ON CONFLICT (schedule_id, room_id, session_id) DO NOTHING
	`
	if _, err := tx.Exec(ctx, syncRoomsQuery, schedID, eventID); err != nil {
		return nil, fmt.Errorf("sync schedule rooms: %w", err)
	}

	// Inisialisasi entri student_exam_attempts khusus untuk siswa dari rombel yang dipilih
	totalQuestions := 0
	if bankSoalID != nil {
		_ = tx.QueryRow(ctx, "SELECT COUNT(*) FROM questions WHERE bank_id = $1", *bankSoalID).Scan(&totalQuestions)
	}
	remSeconds := req.DurationMinutes * 60
	syncAttemptsQuery := `
		INSERT INTO student_exam_attempts (
			id, schedule_id, student_id, room_id, session_id,
			attendance_status, attempt_status, remaining_seconds, total_questions
		)
		SELECT lower(hex(randomblob(16))), $1, eea.student_id, eea.room_id, eea.session_id,
		       'pending', 'not_started', $2, $3
		FROM exam_event_allocations eea
		JOIN class_students cs ON eea.student_id = cs.student_id AND cs.academic_status = 'active'
		WHERE eea.event_id = $4
		  AND cs.class_id IN (SELECT class_id FROM exam_schedule_classes WHERE schedule_id = $1)
		ON CONFLICT (schedule_id, student_id) DO NOTHING
	`
	if _, err := tx.Exec(ctx, syncAttemptsQuery, schedID, remSeconds, totalQuestions, eventID); err != nil {
		return nil, fmt.Errorf("sync student attempts: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit tx create schedule: %w", err)
	}

	schedules, err := r.ListSchedules(ctx, eventID)
	if err != nil {
		return nil, fmt.Errorf("gagal memuat jadwal yang baru dibuat: %w", err)
	}
	if len(schedules) == 0 {
		return nil, errors.New("jadwal tidak ditemukan setelah dibuat")
	}
	for _, sc := range schedules {
		if sc.ID == schedID {
			return &sc, nil
		}
	}
	return &schedules[0], nil
}

func (r *ExamCenterRepository) UpdateSchedule(ctx context.Context, scheduleID string, req *models.UpdateExamScheduleRequest) (*models.ExamScheduleItem, error) {
	var currentStatus string
	err := r.db.Pool.QueryRow(ctx, "SELECT status FROM exam_schedules WHERE id = $1", scheduleID).Scan(&currentStatus)
	if err != nil {
		if errors.Is(err, database.ErrNoRows) {
			return nil, errors.New("jadwal ujian tidak ditemukan")
		}
		return nil, fmt.Errorf("cek jadwal: %w", err)
	}
	if currentStatus == "completed" {
		return nil, errors.New("jadwal ujian ini telah selesai (Read-Only) dan tidak dapat diubah")
	}

	var bankSoalID *string
	if req.BankSoalID != nil && strings.TrimSpace(*req.BankSoalID) != "" {
		val := strings.TrimSpace(*req.BankSoalID)
		bankSoalID = &val
	}

	mcWeight := req.MCWeight
	essayWeight := req.EssayWeight

	status := strings.TrimSpace(req.Status)
	if bankSoalID != nil {
		var bStatus string
		var bMCWeight, bEssayWeight float64
		err := r.db.Pool.QueryRow(ctx, "SELECT status, COALESCE(mc_weight, 100.0), COALESCE(essay_weight, 0.0) FROM question_banks WHERE id = $1", *bankSoalID).Scan(&bStatus, &bMCWeight, &bEssayWeight)
		if err != nil {
			return nil, errors.New("bank soal tidak ditemukan")
		}
		if bStatus != "rilis" {
			return nil, errors.New("hanya bank soal yang berstatus 'rilis' yang dapat ditautkan ke jadwal ujian")
		}
		if status == "draft" || status == "scheduled" || status == "" {
			status = "ready"
		}
		mcWeight = bMCWeight
		essayWeight = bEssayWeight
	} else {
		if status != "ongoing" && status != "completed" {
			status = "draft"
		}
	}

	minDuration := req.MinDurationMinutes
	if minDuration <= 0 {
		minDuration = 35
	}

	passingGrade := req.PassingGrade
	if passingGrade <= 0 {
		passingGrade = 75.0
	}

	orderIndex := req.OrderIndex
	if orderIndex <= 0 {
		orderIndex = 1
	}

	query := `
		UPDATE exam_schedules
		SET subject_id = $1, bank_soal_id = $2, exam_date = $3,
		    order_index = CASE WHEN $4 > 0 THEN $4 ELSE order_index END,
		    duration_minutes = $5, min_duration_minutes = $6,
		    passing_grade = $7, mc_weight = $8, essay_weight = $9,
		    randomize_questions = $10, randomize_options = $11, allow_student_review = $12,
		    status = COALESCE(NULLIF($13, ''), status),
		    instructions = $14, updated_at = CURRENT_TIMESTAMP
		WHERE id = $15
		RETURNING event_id
	`
	var eventID string
	err = r.db.Pool.QueryRow(ctx, query,
		req.SubjectID, bankSoalID, req.ExamDate, orderIndex,
		req.DurationMinutes, minDuration, passingGrade, mcWeight, essayWeight,
		req.RandomizeQuestions, req.RandomizeOptions, req.AllowStudentReview,
		status, req.Instructions, scheduleID,
	).Scan(&eventID)
	if err != nil {
		return nil, fmt.Errorf("update schedule: %w", err)
	}

	if req.ClassIDs != nil {
		targetClasses := req.ClassIDs
		if len(targetClasses) == 0 {
			var gradeLevel *int
			if bankSoalID != nil {
				_ = r.db.Pool.QueryRow(ctx, "SELECT grade_level FROM question_banks WHERE id = $1", *bankSoalID).Scan(&gradeLevel)
			}
			if gradeLevel == nil || *gradeLevel <= 0 {
				_ = r.db.Pool.QueryRow(ctx, "SELECT grade_level FROM subjects WHERE id = $1", req.SubjectID).Scan(&gradeLevel)
			}

			if gradeLevel != nil && *gradeLevel > 0 {
				cRows, err := r.db.Pool.Query(ctx, `
					SELECT eec.class_id 
					FROM exam_event_classes eec
					JOIN classes c ON eec.class_id = c.id
					WHERE eec.event_id = $1 AND c.grade_level = $2
				`, eventID, *gradeLevel)
				if err == nil {
					for cRows.Next() {
						var cid string
						if err := cRows.Scan(&cid); err == nil {
							targetClasses = append(targetClasses, cid)
						}
					}
					cRows.Close()
				}
			}
		}

		_, _ = r.db.Pool.Exec(ctx, "DELETE FROM exam_schedule_classes WHERE schedule_id = $1", scheduleID)
		for _, cid := range targetClasses {
			_, _ = r.db.Pool.Exec(ctx, "INSERT INTO exam_schedule_classes (schedule_id, class_id) VALUES ($1, $2) ON CONFLICT DO NOTHING", scheduleID, cid)
		}

		// Hapus attempt siswa yang rombelnya sudah tidak termasuk di jadwal ini (hanya jika belum mulai)
		_, _ = r.db.Pool.Exec(ctx, `
			DELETE FROM student_exam_attempts
			WHERE schedule_id = $1 
			  AND attempt_status = 'not_started'
			  AND student_id NOT IN (
				SELECT cs.student_id 
				FROM class_students cs
				JOIN exam_schedule_classes esc ON cs.class_id = esc.class_id
				WHERE esc.schedule_id = $1 AND cs.academic_status = 'active'
			  )
		`, scheduleID)

		// Sinkronisasi ulang ruangan & pengerjaan siswa untuk jadwal ini
		syncRoomsQuery := `
			INSERT INTO exam_schedule_rooms (id, schedule_id, room_id, session_id, room_token)
			SELECT lower(hex(randomblob(16))), $1, eea.room_id, eea.session_id, upper(substr(hex(randomblob(4)), 1, 6))
			FROM exam_event_allocations eea
			JOIN class_students cs ON eea.student_id = cs.student_id AND cs.academic_status = 'active'
			WHERE eea.event_id = $2
			  AND cs.class_id IN (SELECT class_id FROM exam_schedule_classes WHERE schedule_id = $1)
			GROUP BY eea.room_id, eea.session_id
			ON CONFLICT (schedule_id, room_id, session_id) DO NOTHING
		`
		_, _ = r.db.Pool.Exec(ctx, syncRoomsQuery, scheduleID, eventID)

		totalQ := 0
		if bankSoalID != nil {
			_ = r.db.Pool.QueryRow(ctx, "SELECT COUNT(*) FROM questions WHERE bank_id = $1", *bankSoalID).Scan(&totalQ)
		}
		syncAttemptsQuery := `
			INSERT INTO student_exam_attempts (
				id, schedule_id, student_id, room_id, session_id,
				attendance_status, attempt_status, remaining_seconds, total_questions
			)
			SELECT lower(hex(randomblob(16))), $1, eea.student_id, eea.room_id, eea.session_id,
			       'pending', 'not_started', $2, $3
			FROM exam_event_allocations eea
			JOIN class_students cs ON eea.student_id = cs.student_id AND cs.academic_status = 'active'
			WHERE eea.event_id = $4
			  AND cs.class_id IN (SELECT class_id FROM exam_schedule_classes WHERE schedule_id = $1)
			ON CONFLICT (schedule_id, student_id) DO UPDATE
			SET total_questions = EXCLUDED.total_questions,
			    room_id = CASE WHEN student_exam_attempts.attempt_status = 'not_started' THEN EXCLUDED.room_id ELSE student_exam_attempts.room_id END,
			    session_id = CASE WHEN student_exam_attempts.attempt_status = 'not_started' THEN EXCLUDED.session_id ELSE student_exam_attempts.session_id END
		`
		_, _ = r.db.Pool.Exec(ctx, syncAttemptsQuery, scheduleID, req.DurationMinutes*60, totalQ, eventID)

		// Hapus ruangan standby kosong yang tidak lagi memiliki peserta untuk jadwal ini
		_, _ = r.db.Pool.Exec(ctx, `
			DELETE FROM exam_schedule_rooms
			WHERE schedule_id = $1
			  AND room_status = 'standby'
			  AND is_token_released = false
			  AND proctor_teacher_id IS NULL
			  AND (room_id, session_id) NOT IN (
				SELECT DISTINCT room_id, session_id
				FROM student_exam_attempts
				WHERE schedule_id = $1
			  )
			  AND (room_id, session_id) NOT IN (
				SELECT DISTINCT eea.room_id, eea.session_id
				FROM exam_event_allocations eea
				JOIN class_students cs ON eea.student_id = cs.student_id AND cs.academic_status = 'active'
				JOIN exam_schedule_classes esc ON cs.class_id = esc.class_id
				WHERE esc.schedule_id = $1
			  )
		`, scheduleID)
	}

	// Sinkronisasi total_questions pada seluruh entri attempt jadwal ini
	totalQuestionsAll := 0
	if bankSoalID != nil {
		_ = r.db.Pool.QueryRow(ctx, "SELECT COUNT(*) FROM questions WHERE bank_id = $1", *bankSoalID).Scan(&totalQuestionsAll)
	}
	_, _ = r.db.Pool.Exec(ctx, "UPDATE student_exam_attempts SET total_questions = $1 WHERE schedule_id = $2", totalQuestionsAll, scheduleID)

	// Hitung ulang nilai akhir & status kelulusan untuk siswa yang sudah mengumpulkan ujian
	// agar pembaruan bobot PG/Esai atau KKM langsung ter-update secara akurat
	recalcQuery := `
		UPDATE student_exam_attempts
		SET final_score = ROUND(MIN(100.0, (mc_score * $1 / 100.0) + (essay_score * $2 / 100.0)), 2),
		    is_passed = (ROUND(MIN(100.0, (mc_score * $1 / 100.0) + (essay_score * $2 / 100.0)), 2) >= $3),
		    updated_at = CURRENT_TIMESTAMP
		WHERE schedule_id = $4 AND attempt_status = 'submitted'
		  AND (SELECT COALESCE(is_grades_recapitulated, false) FROM exam_schedules WHERE id = $4) = false
	`
	_, _ = r.db.Pool.Exec(ctx, recalcQuery, mcWeight, essayWeight, passingGrade, scheduleID)

	if status == "completed" {
		_, _ = r.db.Pool.Exec(ctx, `
			UPDATE exam_schedule_rooms
			SET room_status = 'completed', updated_at = CURRENT_TIMESTAMP
			WHERE schedule_id = $1 AND room_status != 'completed'
		`, scheduleID)
	}

	schedules, _ := r.ListSchedules(ctx, eventID)
	for _, sc := range schedules {
		if sc.ID == scheduleID {
			return &sc, nil
		}
	}
	return nil, errors.New("jadwal tidak ditemukan")
}

func (r *ExamCenterRepository) CompleteSchedule(ctx context.Context, scheduleID string) (*models.ExamScheduleItem, error) {
	query := `
		UPDATE exam_schedules
		SET status = 'completed', updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
		RETURNING event_id
	`
	var eventID string
	err := r.db.Pool.QueryRow(ctx, query, scheduleID).Scan(&eventID)
	if err != nil {
		return nil, fmt.Errorf("complete schedule: %w", err)
	}

	// Finalisasi seluruh attempt yang masih aktif dan hitung auto-scoring PG secara lengkap
	rows, errAttempts := r.db.Pool.Query(ctx, `
		SELECT id FROM student_exam_attempts
		WHERE schedule_id = $1 AND attempt_status IN ('in_progress', 'locked_disconnect')
	`, scheduleID)
	if errAttempts == nil {
		var attemptIDs []string
		for rows.Next() {
			var attID string
			if err := rows.Scan(&attID); err == nil {
				attemptIDs = append(attemptIDs, attID)
			}
		}
		rows.Close()
		for _, attID := range attemptIDs {
			_ = r.ProctorResetAction(ctx, attID, "force_submit", nil)
		}
	}

	// Finalisasi status seluruh ruangan untuk jadwal ini menjadi 'completed'
	_, _ = r.db.Pool.Exec(ctx, `
		UPDATE exam_schedule_rooms
		SET room_status = 'completed', updated_at = CURRENT_TIMESTAMP
		WHERE schedule_id = $1 AND room_status != 'completed'
	`, scheduleID)

	// Cek apakah seluruh jadwal dalam event telah selesai DAN tanggal periode event telah berakhir
	var eventEndDate string
	_ = r.db.Pool.QueryRow(ctx, "SELECT end_date FROM exam_events WHERE id = $1", eventID).Scan(&eventEndDate)
	curDate := time.Now().Format("2006-01-02")
	if eventEndDate != "" && curDate > eventEndDate {
		var totalSchedules, totalCompletedSchedules int
		_ = r.db.Pool.QueryRow(ctx, `
			SELECT COUNT(*), COUNT(CASE WHEN status = 'completed' THEN 1 END)
			FROM exam_schedules
			WHERE event_id = $1
		`, eventID).Scan(&totalSchedules, &totalCompletedSchedules)
		if totalSchedules > 0 && totalCompletedSchedules >= totalSchedules {
			_, _ = r.db.Pool.Exec(ctx, `
				UPDATE exam_events 
				SET status = 'completed', updated_at = CURRENT_TIMESTAMP 
				WHERE id = $1 AND status != 'completed'
			`, eventID)
		}
	}

	schedules, _ := r.ListSchedules(ctx, eventID)
	for _, sc := range schedules {
		if sc.ID == scheduleID {
			return &sc, nil
		}
	}
	return nil, nil
}

func (r *ExamCenterRepository) AutoCloseExpiredSchedulesAndRooms(ctx context.Context) error {
	now := time.Now()
	curDate := now.Format("2006-01-02")
	curTime := now.Format("15:04")

	// 0. Ruangan dari jadwal yang telah berstatus 'completed' (diselesaikan oleh admin/sistem) otomatis diselesaikan
	_, _ = r.db.Pool.Exec(ctx, `
		UPDATE exam_schedule_rooms
		SET room_status = 'completed', updated_at = CURRENT_TIMESTAMP
		WHERE schedule_id IN (SELECT id FROM exam_schedules WHERE status = 'completed')
		  AND room_status != 'completed'
	`)

	// Force submit attempts pada jadwal yang telah berstatus 'completed'
	compAttRows, errComp := r.db.Pool.Query(ctx, `
		SELECT sea.id 
		FROM student_exam_attempts sea
		JOIN exam_schedules es ON sea.schedule_id = es.id
		WHERE es.status = 'completed' AND sea.attempt_status IN ('in_progress', 'locked_disconnect')
	`)
	if errComp == nil {
		var compAttIDs []string
		for compAttRows.Next() {
			var attID string
			if err := compAttRows.Scan(&attID); err == nil {
				compAttIDs = append(compAttIDs, attID)
			}
		}
		compAttRows.Close()
		for _, attID := range compAttIDs {
			_ = r.ProctorResetAction(ctx, attID, "force_submit", nil)
		}
	}

	// 1. Cari seluruh ruangan ujian yang waktu sesinya telah berakhir namun room_status != 'completed'
	queryExpiredRooms := `
		SELECT esr.id, esr.schedule_id, esr.room_id, esr.session_id
		FROM exam_schedule_rooms esr
		JOIN exam_schedules es ON esr.schedule_id = es.id
		JOIN exam_sessions s ON esr.session_id = s.id
		WHERE esr.room_status != 'completed'
		  AND (
		      es.exam_date < $1
		      OR (
		          es.exam_date = $1 
		          AND (CASE WHEN length(s.end_time) = 4 THEN '0' || s.end_time ELSE substr(s.end_time, 1, 5) END) <= $2
		      )
		  )
	`
	rows, err := r.db.Pool.Query(ctx, queryExpiredRooms, curDate, curTime)
	if err != nil {
		return fmt.Errorf("query expired rooms: %w", err)
	}

	type expiredRoom struct {
		scheduleRoomID string
		scheduleID     string
		roomID         string
		sessionID      string
	}
	var expiredRooms []expiredRoom
	for rows.Next() {
		var er expiredRoom
		if err := rows.Scan(&er.scheduleRoomID, &er.scheduleID, &er.roomID, &er.sessionID); err == nil {
			expiredRooms = append(expiredRooms, er)
		}
	}
	rows.Close()

	for _, er := range expiredRooms {
		// Force submit seluruh attempt yang masih aktif/terkunci di ruangan & sesi ini
		attRows, errAtt := r.db.Pool.Query(ctx, `
			SELECT id FROM student_exam_attempts
			WHERE schedule_id = $1 AND room_id = $2 AND session_id = $3
			  AND attempt_status IN ('in_progress', 'locked_disconnect')
		`, er.scheduleID, er.roomID, er.sessionID)
		if errAtt == nil {
			var attIDs []string
			for attRows.Next() {
				var attID string
				if err := attRows.Scan(&attID); err == nil {
					attIDs = append(attIDs, attID)
				}
			}
			attRows.Close()

			for _, attID := range attIDs {
				_ = r.ProctorResetAction(ctx, attID, "force_submit", nil)
			}
		}

		// Update room_status menjadi 'completed'
		_, _ = r.db.Pool.Exec(ctx, `
			UPDATE exam_schedule_rooms
			SET room_status = 'completed', updated_at = CURRENT_TIMESTAMP
			WHERE id = $1 AND room_status != 'completed'
		`, er.scheduleRoomID)
	}

	// 2. Evaluasi status exam_schedules:
	// Jadwal berstatus selain 'completed' berubah menjadi 'completed' jika:
	// a. Memiliki alokasi ruangan dan SELURUH ruangannya telah berstatus 'completed'
	// b. ATAU tanggal ujian jadwal tersebut sudah lewat (es.exam_date < curDate)
	queryCheckScheds := `
		SELECT es.id, es.event_id
		FROM exam_schedules es
		WHERE es.status != 'completed'
		  AND (
		      es.exam_date < $1
		      OR (
		          EXISTS (SELECT 1 FROM exam_schedule_rooms WHERE schedule_id = es.id)
		          AND NOT EXISTS (
		              SELECT 1 FROM exam_schedule_rooms WHERE schedule_id = es.id AND room_status != 'completed'
		          )
		      )
		  )
	`
	sRows, err := r.db.Pool.Query(ctx, queryCheckScheds, curDate)
	if err == nil {
		type schedItem struct {
			scheduleID string
			eventID    string
		}
		var closedScheds []schedItem
		for sRows.Next() {
			var si schedItem
			if err := sRows.Scan(&si.scheduleID, &si.eventID); err == nil {
				closedScheds = append(closedScheds, si)
			}
		}
		sRows.Close()

		affectedEvents := make(map[string]struct{})
		for _, si := range closedScheds {
			// Selesaikan sisa attempt jika ada
			attRows, errAtt := r.db.Pool.Query(ctx, `
				SELECT id FROM student_exam_attempts
				WHERE schedule_id = $1 AND attempt_status IN ('in_progress', 'locked_disconnect')
			`, si.scheduleID)
			if errAtt == nil {
				var attIDs []string
				for attRows.Next() {
					var attID string
					if err := attRows.Scan(&attID); err == nil {
						attIDs = append(attIDs, attID)
					}
				}
				attRows.Close()
				for _, attID := range attIDs {
					_ = r.ProctorResetAction(ctx, attID, "force_submit", nil)
				}
			}

			// Update exam_schedules status = 'completed'
			_, _ = r.db.Pool.Exec(ctx, `
				UPDATE exam_schedules
				SET status = 'completed', updated_at = CURRENT_TIMESTAMP
				WHERE id = $1 AND status != 'completed'
			`, si.scheduleID)

			// Pastikan seluruh ruangan pada jadwal ini juga 'completed'
			_, _ = r.db.Pool.Exec(ctx, `
				UPDATE exam_schedule_rooms
				SET room_status = 'completed', updated_at = CURRENT_TIMESTAMP
				WHERE schedule_id = $1 AND room_status != 'completed'
			`, si.scheduleID)

			affectedEvents[si.eventID] = struct{}{}
		}

		// 3. Evaluasi status event:
		// A. Jika ada event yang sebelumnya berstatus 'completed' padahal tanggal periode akhirnya belum lewat (end_date >= curDate),
		// pulihkan statusnya menjadi 'active' karena periode kegiatan ujian masih aktif berjalan.
		_, _ = r.db.Pool.Exec(ctx, `
			UPDATE exam_events
			SET status = 'active', updated_at = CURRENT_TIMESTAMP
			WHERE status = 'completed' AND end_date >= $1
		`, curDate)

		// B. Sebuah event HANYA boleh diselesaikan otomatis jika tanggal periode event tersebut telah berakhir (curDate > end_date)
		// dan seluruh jadwal di dalamnya telah berstatus 'completed'.
		for evID := range affectedEvents {
			var eventEndDate string
			_ = r.db.Pool.QueryRow(ctx, "SELECT end_date FROM exam_events WHERE id = $1", evID).Scan(&eventEndDate)
			if eventEndDate != "" && curDate > eventEndDate {
				var totalSchedules, totalCompleted int
				_ = r.db.Pool.QueryRow(ctx, `
					SELECT COUNT(*), COUNT(CASE WHEN status = 'completed' THEN 1 END)
					FROM exam_schedules
					WHERE event_id = $1
				`, evID).Scan(&totalSchedules, &totalCompleted)

				if totalSchedules > 0 && totalCompleted >= totalSchedules {
					_, _ = r.db.Pool.Exec(ctx, `
						UPDATE exam_events
						SET status = 'completed', updated_at = CURRENT_TIMESTAMP
						WHERE id = $1 AND status != 'completed'
					`, evID)
				}
			}
		}
	}

	return nil
}

func (r *ExamCenterRepository) DeleteSchedule(ctx context.Context, scheduleID string) error {
	// 1. Cek keberadaan jadwal dan statusnya
	var (
		status                string
		subjectName           string
		isGradesRecapitulated bool
	)
	queryCheck := `
		SELECT es.status, sub.name, COALESCE(es.is_grades_recapitulated, false)
		FROM exam_schedules es
		JOIN subjects sub ON es.subject_id = sub.id
		WHERE es.id = $1
	`
	err := r.db.Pool.QueryRow(ctx, queryCheck, scheduleID).Scan(&status, &subjectName, &isGradesRecapitulated)
	if err != nil {
		if errors.Is(err, database.ErrNoRows) {
			return errors.New("jadwal ujian tidak ditemukan")
		}
		return fmt.Errorf("cek jadwal: %w", err)
	}

	// 2. Proteksi Ujian Sedang Berlangsung
	var activeStudentsCount int
	_ = r.db.Pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM student_exam_attempts
		WHERE schedule_id = $1 AND attempt_status IN ('in_progress', 'locked_disconnect')
	`, scheduleID).Scan(&activeStudentsCount)

	var activeRoomsCount int
	_ = r.db.Pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM exam_schedule_rooms
		WHERE schedule_id = $1 AND room_status = 'in_progress'
	`, scheduleID).Scan(&activeRoomsCount)

	if status == "ongoing" || status == "active" || status == "in_progress" || activeStudentsCount > 0 || activeRoomsCount > 0 {
		return fmt.Errorf("jadwal ujian %s sedang berlangsung. Jadwal tidak boleh dihapus selama sesi ujian masih aktif", subjectName)
	}

	// 3. Proteksi Riwayat Pengerjaan Siswa
	// Cek apakah ada siswa yang PERNAH memulai pengerjaan atau sudah mengumpulkan ujian ini
	var startedOrSubmittedCount int
	_ = r.db.Pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM student_exam_attempts
		WHERE schedule_id = $1 AND (started_at IS NOT NULL OR attempt_status IN ('submitted', 'graded'))
	`, scheduleID).Scan(&startedOrSubmittedCount)

	// Jika SUDAH ada siswa yang pernah login/mengerjakan:
	if startedOrSubmittedCount > 0 {
		if !isGradesRecapitulated {
			return fmt.Errorf("jadwal ujian %s tidak dapat dihapus karena sudah memiliki riwayat pengerjaan dari %d siswa dan nilai belum direkapitulasi. Harap lakukan rekap nilai terlebih dahulu di menu Penilaian", subjectName, startedOrSubmittedCount)
		}
		return fmt.Errorf("jadwal ujian %s tidak dapat dihapus karena telah memiliki riwayat pengerjaan dari %d siswa demi integritas data dan riwayat nilai CBT", subjectName, startedOrSubmittedCount)
	}

	// 4. Lolos proteksi: Belum ada siswa yang mengerjakan sama sekali (0 siswa aktif).
	// Jadwal aman dihapus beserta relasi ruangan, kelas, dan attempt kosongnya secara atomik.
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx delete schedule: %w", err)
	}
	defer tx.Rollback(ctx)

	_, _ = tx.Exec(ctx, "DELETE FROM student_exam_attempts WHERE schedule_id = $1", scheduleID)
	_, _ = tx.Exec(ctx, "DELETE FROM exam_schedule_rooms WHERE schedule_id = $1", scheduleID)
	_, _ = tx.Exec(ctx, "DELETE FROM exam_schedule_classes WHERE schedule_id = $1", scheduleID)
	cmd, err := tx.Exec(ctx, "DELETE FROM exam_schedules WHERE id = $1", scheduleID)
	if err != nil {
		return fmt.Errorf("delete schedule: %w", err)
	}
	if cmd.RowsAffected() == 0 {
		return errors.New("jadwal tidak ditemukan")
	}
	return tx.Commit(ctx)
}

func (r *ExamCenterRepository) RecapScheduleGrades(ctx context.Context, scheduleID, userID string) (*models.ExamScheduleItem, error) {
	var (
		eventID               string
		status                string
		subjectName           string
		bankSoalID            *string
		isGradesRecapitulated bool
	)
	err := r.db.Pool.QueryRow(ctx, `
		SELECT es.event_id, es.status, sub.name, es.bank_soal_id, es.is_grades_recapitulated
		FROM exam_schedules es
		JOIN subjects sub ON es.subject_id = sub.id
		WHERE es.id = $1
	`, scheduleID).Scan(&eventID, &status, &subjectName, &bankSoalID, &isGradesRecapitulated)
	if err != nil {
		return nil, fmt.Errorf("jadwal ujian tidak ditemukan: %w", err)
	}

	// 1. Validasi: jangan sahkan jika sudah pernah disahkan
	if isGradesRecapitulated {
		return nil, fmt.Errorf("rekap nilai untuk jadwal ujian %s sudah pernah disahkan sebelumnya", subjectName)
	}

	// 2. Validasi status ujian: pastikan bukan draf
	if status == "draft" {
		return nil, fmt.Errorf("rekap nilai hanya dapat disahkan jika jadwal ujian telah aktif atau selesai (bukan draf)")
	}

	// 3. Validasi minimal ada siswa yang telah mengumpulkan lembar ujian (submitted/graded)
	var submittedCount int
	_ = r.db.Pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM student_exam_attempts
		WHERE schedule_id = $1 AND attempt_status IN ('submitted', 'graded')
	`, scheduleID).Scan(&submittedCount)
	if submittedCount == 0 {
		return nil, fmt.Errorf("belum ada siswa yang mengumpulkan pengerjaan ujian. Rekap nilai hanya dapat disahkan jika minimal terdapat 1 siswa yang telah selesai")
	}

	// 4. Validasi koreksi esai jika ada soal esai
	if bankSoalID != nil {
		var essayCount int
		_ = r.db.Pool.QueryRow(ctx, "SELECT COUNT(*) FROM questions WHERE bank_id = $1 AND type = 'essay'", *bankSoalID).Scan(&essayCount)
		if essayCount > 0 {
			gradingRes, errGrading := r.GetGradingStudents(ctx, scheduleID, nil)
			if errGrading == nil && gradingRes != nil && gradingRes.Summary.NeedsGradingCount > 0 {
				return nil, fmt.Errorf("masih terdapat %d siswa yang jawaban esainya belum selesai dikoreksi. Harap selesaikan koreksi esai sebelum mengesahkan rekap nilai", gradingRes.Summary.NeedsGradingCount)
			}
		}
	}

	var recapUserID *uuid.UUID
	cleanUID := strings.TrimSpace(userID)
	if cleanUID != "" {
		if parsed, errUID := uuid.Parse(cleanUID); errUID == nil {
			recapUserID = &parsed
		}
	}

	query := `
		UPDATE exam_schedules
		SET is_grades_recapitulated = true,
		    status = 'completed',
		    grades_recapitulated_at = CURRENT_TIMESTAMP,
		    recapitulated_by_user_id = $1,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = $2
	`
	_, err = r.db.Pool.Exec(ctx, query, recapUserID, scheduleID)
	if err != nil {
		return nil, fmt.Errorf("gagal mengesahkan rekap nilai: %w", err)
	}

	// Pastikan seluruh ruangan pada jadwal ini juga berstatus 'completed'
	_, _ = r.db.Pool.Exec(ctx, `
		UPDATE exam_schedule_rooms
		SET room_status = 'completed', updated_at = CURRENT_TIMESTAMP
		WHERE schedule_id = $1 AND room_status != 'completed'
	`, scheduleID)

	schedules, _ := r.ListSchedules(ctx, eventID)
	for _, sc := range schedules {
		if sc.ID == scheduleID {
			return &sc, nil
		}
	}
	return nil, nil
}

// ============================================================================
// 6. KONTROL RUANGAN, PENGAWAS & TOKEN (EXAM SCHEDULE ROOMS)
// ============================================================================

func (r *ExamCenterRepository) ListScheduleRooms(ctx context.Context, scheduleID string) ([]models.ExamScheduleRoomItem, error) {
	_ = r.AutoCloseExpiredSchedulesAndRooms(ctx)

	query := `
		SELECT esr.id, esr.schedule_id, es.exam_date, sub.name AS subject_name,
		       esr.room_id, r.name AS room_name, r.room_code,
		       esr.session_id, s.name AS session_name, s.session_code,
		       s.start_time, s.end_time,
		       esr.proctor_teacher_id, u.full_name AS proctor_name, COALESCE(tp.employee_number, '-'),
		       esr.room_token, esr.is_token_released, esr.token_released_at,
		       CASE WHEN es.status = 'completed' THEN 'completed' ELSE esr.room_status END AS room_status,
		       esr.bap_notes, esr.bap_signed_at,
		       es.status AS schedule_status,
		       (SELECT COUNT(*) FROM student_exam_attempts WHERE schedule_id = esr.schedule_id AND room_id = esr.room_id AND session_id = esr.session_id) AS total_allocated,
		       (SELECT COUNT(*) FROM student_exam_attempts WHERE schedule_id = esr.schedule_id AND room_id = esr.room_id AND session_id = esr.session_id AND attendance_status = 'present') AS present_count,
		       (SELECT COUNT(*) FROM student_exam_attempts WHERE schedule_id = esr.schedule_id AND room_id = esr.room_id AND session_id = esr.session_id AND attendance_status = 'absent') AS absent_count,
		       (SELECT COUNT(*) FROM student_exam_attempts WHERE schedule_id = esr.schedule_id AND room_id = esr.room_id AND session_id = esr.session_id AND attempt_status = 'in_progress') AS in_progress_count,
		       (SELECT COUNT(*) FROM student_exam_attempts WHERE schedule_id = esr.schedule_id AND room_id = esr.room_id AND session_id = esr.session_id AND attempt_status = 'submitted') AS submitted_count
		FROM exam_schedule_rooms esr
		JOIN exam_schedules es ON esr.schedule_id = es.id
		JOIN subjects sub ON es.subject_id = sub.id
		JOIN exam_rooms r ON esr.room_id = r.id
		JOIN exam_sessions s ON esr.session_id = s.id
		LEFT JOIN teacher_profiles tp ON esr.proctor_teacher_id = tp.id
		LEFT JOIN users u ON tp.user_id = u.id
		WHERE esr.schedule_id = $1
		  AND (
		      esr.room_status != 'standby'
		      OR esr.is_token_released = true
		      OR esr.proctor_teacher_id IS NOT NULL
		      OR (SELECT COUNT(*) FROM student_exam_attempts sea_chk WHERE sea_chk.schedule_id = esr.schedule_id AND sea_chk.room_id = esr.room_id AND sea_chk.session_id = esr.session_id) > 0
		      OR EXISTS (
		          SELECT 1 FROM exam_event_allocations eea
		          JOIN exam_schedules es_chk ON es_chk.id = esr.schedule_id AND eea.event_id = es_chk.event_id
		          JOIN class_students cs ON eea.student_id = cs.student_id AND cs.academic_status = 'active'
		          JOIN exam_schedule_classes esc ON esc.schedule_id = esr.schedule_id AND cs.class_id = esc.class_id
		          WHERE eea.room_id = esr.room_id
		            AND eea.session_id = esr.session_id
		      )
		  )
		ORDER BY r.room_code ASC, s.start_time ASC
	`
	rows, err := r.db.Pool.Query(ctx, query, scheduleID)
	if err != nil {
		return nil, fmt.Errorf("list schedule rooms: %w", err)
	}
	defer rows.Close()

	var list []models.ExamScheduleRoomItem
	for rows.Next() {
		var item models.ExamScheduleRoomItem
		var procID, procName, procNIP *string
		if err := rows.Scan(
			&item.ID, &item.ScheduleID, &item.ScheduleDate, &item.SubjectName,
			&item.RoomID, &item.RoomName, &item.RoomCode,
			&item.SessionID, &item.SessionName, &item.SessionCode,
			&item.StartTime, &item.EndTime,
			&procID, &procName, &procNIP,
			&item.RoomToken, &item.IsTokenReleased, &item.TokenReleasedAt,
			&item.RoomStatus, &item.BAPNotes, &item.BAPSignedAt,
			&item.ScheduleStatus,
			&item.TotalAllocated, &item.PresentCount, &item.AbsentCount,
			&item.InProgressCount, &item.SubmittedCount,
		); err != nil {
			return nil, fmt.Errorf("scan schedule room: %w", err)
		}
		item.ProctorTeacherID = procID
		item.ProctorName = procName
		item.ProctorNIP = procNIP
		list = append(list, item)
	}
	return list, nil
}

func (r *ExamCenterRepository) ListEventScheduleRooms(ctx context.Context, eventID string) ([]models.ExamScheduleRoomItem, error) {
	_ = r.AutoCloseExpiredSchedulesAndRooms(ctx)

	query := `
		SELECT esr.id, esr.schedule_id, es.exam_date, COALESCE(es.order_index, 1), sub.name AS subject_name,
		       COALESCE(sub.code, '') AS subject_code,
		       COALESCE((SELECT group_concat(c.name, ', ') FROM exam_schedule_classes esc JOIN classes c ON esc.class_id = c.id WHERE esc.schedule_id = es.id), '') AS target_classes,
		       esr.room_id, r.name AS room_name, r.room_code,
		       esr.session_id, s.name AS session_name, s.session_code,
		       s.start_time, s.end_time,
		       esr.proctor_teacher_id, u.full_name AS proctor_name, COALESCE(tp.employee_number, '-'),
		       esr.room_token, esr.is_token_released, esr.token_released_at,
		       CASE WHEN es.status = 'completed' THEN 'completed' ELSE esr.room_status END AS room_status,
		       esr.bap_notes, esr.bap_signed_at,
		       es.status AS schedule_status,
		       (SELECT COUNT(*) FROM student_exam_attempts WHERE schedule_id = esr.schedule_id AND room_id = esr.room_id AND session_id = esr.session_id) AS total_allocated,
		       (SELECT COUNT(*) FROM student_exam_attempts WHERE schedule_id = esr.schedule_id AND room_id = esr.room_id AND session_id = esr.session_id AND attendance_status = 'present') AS present_count,
		       (SELECT COUNT(*) FROM student_exam_attempts WHERE schedule_id = esr.schedule_id AND room_id = esr.room_id AND session_id = esr.session_id AND attendance_status = 'absent') AS absent_count,
		       (SELECT COUNT(*) FROM student_exam_attempts WHERE schedule_id = esr.schedule_id AND room_id = esr.room_id AND session_id = esr.session_id AND attempt_status = 'in_progress') AS in_progress_count,
		       (SELECT COUNT(*) FROM student_exam_attempts WHERE schedule_id = esr.schedule_id AND room_id = esr.room_id AND session_id = esr.session_id AND attempt_status = 'submitted') AS submitted_count
		FROM exam_schedule_rooms esr
		JOIN exam_schedules es ON esr.schedule_id = es.id
		JOIN subjects sub ON es.subject_id = sub.id
		JOIN exam_rooms r ON esr.room_id = r.id
		JOIN exam_sessions s ON esr.session_id = s.id
		LEFT JOIN teacher_profiles tp ON esr.proctor_teacher_id = tp.id
		LEFT JOIN users u ON tp.user_id = u.id
		WHERE es.event_id = $1
		  AND (
		      SELECT COUNT(*) FROM student_exam_attempts 
		      WHERE schedule_id = esr.schedule_id AND room_id = esr.room_id AND session_id = esr.session_id
		  ) > 0
		ORDER BY es.exam_date ASC, s.start_time ASC, r.room_code ASC, COALESCE(es.order_index, 1) ASC
	`
	rows, err := r.db.Pool.Query(ctx, query, eventID)
	if err != nil {
		return nil, fmt.Errorf("list event schedule rooms: %w", err)
	}
	defer rows.Close()

	var list []models.ExamScheduleRoomItem
	for rows.Next() {
		var item models.ExamScheduleRoomItem
		var procID, procName, procNIP *string
		if err := rows.Scan(
			&item.ID, &item.ScheduleID, &item.ScheduleDate, &item.OrderIndex, &item.SubjectName,
			&item.SubjectCode, &item.TargetClasses,
			&item.RoomID, &item.RoomName, &item.RoomCode,
			&item.SessionID, &item.SessionName, &item.SessionCode,
			&item.StartTime, &item.EndTime,
			&procID, &procName, &procNIP,
			&item.RoomToken, &item.IsTokenReleased, &item.TokenReleasedAt,
			&item.RoomStatus, &item.BAPNotes, &item.BAPSignedAt,
			&item.ScheduleStatus,
			&item.TotalAllocated, &item.PresentCount, &item.AbsentCount,
			&item.InProgressCount, &item.SubmittedCount,
		); err != nil {
			return nil, fmt.Errorf("scan event schedule room: %w", err)
		}
		item.ProctorTeacherID = procID
		item.ProctorName = procName
		item.ProctorNIP = procNIP
		list = append(list, item)
	}
	return list, nil
}

func (r *ExamCenterRepository) AssignProctor(ctx context.Context, scheduleID string, req *models.AssignScheduleProctorRequest) error {
	var teacherID *string
	if strings.TrimSpace(req.TeacherID) != "" {
		tid := strings.TrimSpace(req.TeacherID)
		teacherID = &tid
	}

	query := `
		UPDATE exam_schedule_rooms
		SET proctor_teacher_id = $1, updated_at = CURRENT_TIMESTAMP
		WHERE schedule_id = $2 AND room_id = $3 AND session_id = $4
	`
	cmd, err := r.db.Pool.Exec(ctx, query, teacherID, scheduleID, req.RoomID, req.SessionID)
	if err != nil {
		return fmt.Errorf("assign proctor: %w", err)
	}
	if cmd.RowsAffected() == 0 {
		return errors.New("ruang jadwal ujian tidak ditemukan")
	}
	return nil
}

func (r *ExamCenterRepository) UpdateScheduleRoomProctor(ctx context.Context, scheduleRoomID string, teacherID *string) error {
	query := `
		UPDATE exam_schedule_rooms
		SET proctor_teacher_id = $1, updated_at = CURRENT_TIMESTAMP
		WHERE id = $2
	`
	cmd, err := r.db.Pool.Exec(ctx, query, teacherID, scheduleRoomID)
	if err != nil {
		return fmt.Errorf("update schedule room proctor: %w", err)
	}
	if cmd.RowsAffected() == 0 {
		return errors.New("ruang jadwal tidak ditemukan")
	}
	return nil
}

func (r *ExamCenterRepository) BatchAssignProctors(ctx context.Context, scheduleRoomIDs []string, teacherID *string) error {
	if len(scheduleRoomIDs) == 0 {
		return nil
	}
	var placeholders []string
	args := []interface{}{teacherID}
	for i, id := range scheduleRoomIDs {
		placeholders = append(placeholders, fmt.Sprintf("$%d", i+2))
		args = append(args, id)
	}
	query := fmt.Sprintf(`
		UPDATE exam_schedule_rooms
		SET proctor_teacher_id = $1, updated_at = CURRENT_TIMESTAMP
		WHERE id IN (%s)
	`, strings.Join(placeholders, ", "))
	_, err := r.db.Pool.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("batch assign proctors: %w", err)
	}
	return nil
}

func (r *ExamCenterRepository) ReleaseRoomToken(ctx context.Context, scheduleRoomID string) (string, error) {
	// Validasi status ruangan dan jadwal: jika telah completed, tolak rilis token (Read-Only)
	var roomStatus, schedStatus string
	checkErr := r.db.Pool.QueryRow(ctx, `
		SELECT COALESCE(esr.room_status, 'standby'), es.status
		FROM exam_schedule_rooms esr
		JOIN exam_schedules es ON esr.schedule_id = es.id
		WHERE esr.id = $1
	`, scheduleRoomID).Scan(&roomStatus, &schedStatus)
	if checkErr != nil {
		return "", errors.New("ruangan ujian tidak ditemukan")
	}
	if roomStatus == "completed" || schedStatus == "completed" {
		return "", errors.New("sesi ujian pada ruangan/jadwal ini telah selesai (Read-Only). Rilis token tidak diizinkan")
	}

	newToken := strings.ToUpper(strings.TrimSpace(fmt.Sprintf("%06X", time.Now().UnixNano()%0xFFFFFF)))
	query := `
		UPDATE exam_schedule_rooms
		SET room_token = $1, is_token_released = true, token_released_at = CURRENT_TIMESTAMP,
		    room_status = 'in_progress', updated_at = CURRENT_TIMESTAMP
		WHERE id = $2
		RETURNING room_token, schedule_id
	`
	var token, scheduleID string
	err := r.db.Pool.QueryRow(ctx, query, newToken, scheduleRoomID).Scan(&token, &scheduleID)
	if err != nil {
		return "", fmt.Errorf("release room token: %w", err)
	}

	// Otomatis ubah status jadwal menjadi 'ongoing' jika masih 'ready' atau 'scheduled'
	_, _ = r.db.Pool.Exec(ctx, `
		UPDATE exam_schedules 
		SET status = 'ongoing', updated_at = CURRENT_TIMESTAMP 
		WHERE id = $1 AND status IN ('ready', 'scheduled')
	`, scheduleID)

	// Otomatis ubah status event menjadi 'ongoing' jika masih 'ready'
	_, _ = r.db.Pool.Exec(ctx, `
		UPDATE exam_events 
		SET status = 'ongoing', updated_at = CURRENT_TIMESTAMP 
		WHERE id = (SELECT event_id FROM exam_schedules WHERE id = $1) AND status = 'ready'
	`, scheduleID)

	return token, nil
}

// ============================================================================
// 7. MONITORING RUANG PENGAWAS & RESET (PROCTOR CONSOLE)
// ============================================================================

func (r *ExamCenterRepository) ListTeacherProctorAssignments(ctx context.Context, teacherID string, dateFilter string) ([]models.ExamScheduleRoomItem, error) {
	_ = r.AutoCloseExpiredSchedulesAndRooms(ctx)

	whereClause := "WHERE esr.proctor_teacher_id = $1"
	args := []interface{}{teacherID}

	if dateFilter == "today" {
		whereClause += " AND es.exam_date = CURRENT_DATE"
	} else if dateFilter != "" {
		whereClause += " AND es.exam_date = $2"
		args = append(args, dateFilter)
	}

	query := fmt.Sprintf(`
		SELECT esr.id, esr.schedule_id, es.exam_date, sub.name AS subject_name,
		       esr.room_id, r.name AS room_name, r.room_code,
		       esr.session_id, s.name AS session_name, s.session_code,
		       s.start_time, s.end_time,
		       esr.proctor_teacher_id, u.full_name AS proctor_name, COALESCE(tp.employee_number, '-'),
		       esr.room_token, esr.is_token_released, esr.token_released_at,
		       CASE WHEN es.status = 'completed' THEN 'completed' ELSE esr.room_status END AS room_status,
		       esr.bap_notes, esr.bap_signed_at,
		       COALESCE(ee.title, 'Ujian Sekolah') AS event_title,
		       es.status AS schedule_status,
		       (SELECT COUNT(*) FROM student_exam_attempts WHERE schedule_id = esr.schedule_id AND room_id = esr.room_id AND session_id = esr.session_id) AS total_allocated,
		       (SELECT COUNT(*) FROM student_exam_attempts WHERE schedule_id = esr.schedule_id AND room_id = esr.room_id AND session_id = esr.session_id AND attendance_status = 'present') AS present_count,
		       (SELECT COUNT(*) FROM student_exam_attempts WHERE schedule_id = esr.schedule_id AND room_id = esr.room_id AND session_id = esr.session_id AND attendance_status = 'absent') AS absent_count,
		       (SELECT COUNT(*) FROM student_exam_attempts WHERE schedule_id = esr.schedule_id AND room_id = esr.room_id AND session_id = esr.session_id AND attempt_status = 'in_progress') AS in_progress_count,
		       (SELECT COUNT(*) FROM student_exam_attempts WHERE schedule_id = esr.schedule_id AND room_id = esr.room_id AND session_id = esr.session_id AND attempt_status = 'submitted') AS submitted_count
		FROM exam_schedule_rooms esr
		JOIN exam_schedules es ON esr.schedule_id = es.id
		JOIN exam_events ee ON es.event_id = ee.id
		JOIN subjects sub ON es.subject_id = sub.id
		JOIN exam_rooms r ON esr.room_id = r.id
		JOIN exam_sessions s ON esr.session_id = s.id
		JOIN teacher_profiles tp ON esr.proctor_teacher_id = tp.id
		JOIN users u ON tp.user_id = u.id
		%s
		ORDER BY es.exam_date DESC, s.start_time ASC
	`, whereClause)
	rows, err := r.db.Pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list proctor assignments: %w", err)
	}
	defer rows.Close()

	var list []models.ExamScheduleRoomItem
	for rows.Next() {
		var item models.ExamScheduleRoomItem
		var procID, procName, procNIP *string
		if err := rows.Scan(
			&item.ID, &item.ScheduleID, &item.ScheduleDate, &item.SubjectName,
			&item.RoomID, &item.RoomName, &item.RoomCode,
			&item.SessionID, &item.SessionName, &item.SessionCode,
			&item.StartTime, &item.EndTime,
			&procID, &procName, &procNIP,
			&item.RoomToken, &item.IsTokenReleased, &item.TokenReleasedAt,
			&item.RoomStatus, &item.BAPNotes, &item.BAPSignedAt,
			&item.EventTitle,
			&item.ScheduleStatus,
			&item.TotalAllocated, &item.PresentCount, &item.AbsentCount,
			&item.InProgressCount, &item.SubmittedCount,
		); err != nil {
			return nil, fmt.Errorf("scan assignment item: %w", err)
		}
		item.ScheduleRoomID = item.ID
		item.ExamDate = item.ScheduleDate
		item.ProctorTeacherID = procID
		item.ProctorName = procName
		item.ProctorNIP = procNIP
		list = append(list, item)
	}
	return list, nil
}

func (r *ExamCenterRepository) GetProctorConsoleData(ctx context.Context, scheduleRoomID string) (*models.ProctorConsoleData, error) {
	// 1. Ambil detail schedule room
	roomQuery := `
		SELECT esr.id, esr.schedule_id, es.exam_date, sub.name AS subject_name,
		       esr.room_id, r.name AS room_name, r.room_code,
		       esr.session_id, s.name AS session_name, s.session_code,
		       s.start_time, s.end_time,
		       esr.proctor_teacher_id, u.full_name AS proctor_name, COALESCE(tp.employee_number, '-'),
		       esr.room_token, esr.is_token_released, esr.token_released_at,
		       CASE WHEN es.status = 'completed' THEN 'completed' ELSE esr.room_status END AS room_status,
		       esr.bap_notes, esr.bap_signed_at,
		       COALESCE(ee.title, 'Ujian Sekolah') AS event_title,
		       es.status AS schedule_status
		FROM exam_schedule_rooms esr
		JOIN exam_schedules es ON esr.schedule_id = es.id
		JOIN exam_events ee ON es.event_id = ee.id
		JOIN subjects sub ON es.subject_id = sub.id
		JOIN exam_rooms r ON esr.room_id = r.id
		JOIN exam_sessions s ON esr.session_id = s.id
		LEFT JOIN teacher_profiles tp ON esr.proctor_teacher_id = tp.id
		LEFT JOIN users u ON tp.user_id = u.id
		WHERE esr.id = $1
	`
	var rm models.ExamScheduleRoomItem
	var procID, procName, procNIP *string
	err := r.db.Pool.QueryRow(ctx, roomQuery, scheduleRoomID).Scan(
		&rm.ID, &rm.ScheduleID, &rm.ScheduleDate, &rm.SubjectName,
		&rm.RoomID, &rm.RoomName, &rm.RoomCode,
		&rm.SessionID, &rm.SessionName, &rm.SessionCode,
		&rm.StartTime, &rm.EndTime,
		&procID, &procName, &procNIP,
		&rm.RoomToken, &rm.IsTokenReleased, &rm.TokenReleasedAt,
		&rm.RoomStatus, &rm.BAPNotes, &rm.BAPSignedAt,
		&rm.EventTitle,
		&rm.ScheduleStatus,
	)
	if err != nil {
		return nil, fmt.Errorf("get schedule room: %w", err)
	}
	rm.ScheduleRoomID = rm.ID
	rm.ExamDate = rm.ScheduleDate
	rm.ProctorTeacherID = procID
	rm.ProctorName = procName
	rm.ProctorNIP = procNIP

	// 2. Ambil siswa di ruangan dan sesi ini beserta nomor meja alokasinya
	studentsQuery := `
		SELECT sea.id, sea.student_id, u.full_name AS student_name,
		       sp.student_number AS student_nisn, COALESCE(c.name, '-') AS student_class, u.username AS student_username,
		       COALESCE(eea.seat_number, 0) AS seat_number,
		       sea.attendance_status, sea.attempt_status,
		       sea.started_at, sea.finished_at, sea.remaining_seconds,
		       sea.total_answered, sea.total_questions,
		       sea.mc_correct_count, sea.mc_score, sea.essay_score,
		       sea.raw_score, sea.final_score, sea.is_passed,
		       sea.ip_address, sea.notes,
		       CAST(COALESCE(json_extract(sea.student_answers, '$.violation_count'), 0) AS INTEGER) AS violation_count
		FROM student_exam_attempts sea
		JOIN student_profiles sp ON sea.student_id = sp.id
		JOIN users u ON sp.user_id = u.id
		LEFT JOIN class_students cs ON sp.id = cs.student_id AND cs.academic_status = 'active'
		LEFT JOIN classes c ON cs.class_id = c.id
		JOIN exam_schedules es ON sea.schedule_id = es.id
		LEFT JOIN exam_event_allocations eea ON es.event_id = eea.event_id AND sea.student_id = eea.student_id
		WHERE sea.schedule_id = $1 AND sea.room_id = $2 AND sea.session_id = $3
		ORDER BY COALESCE(eea.seat_number, 0) ASC, u.full_name ASC
	`
	rows, err := r.db.Pool.Query(ctx, studentsQuery, rm.ScheduleID, rm.RoomID, rm.SessionID)
	if err != nil {
		return nil, fmt.Errorf("get proctor students: %w", err)
	}
	defer rows.Close()

	var students []models.StudentProctorMonitorItem
	presentCount := 0
	absentCount := 0
	inProgressCount := 0
	submittedCount := 0

	for rows.Next() {
		var st models.StudentProctorMonitorItem
		if err := rows.Scan(
			&st.AttemptID, &st.StudentID, &st.StudentName,
			&st.StudentNISN, &st.StudentClass, &st.StudentUsername,
			&st.SeatNumber, &st.AttendanceStatus, &st.AttemptStatus,
			&st.StartedAt, &st.FinishedAt, &st.RemainingSeconds,
			&st.TotalAnswered, &st.TotalQuestions,
			&st.MCCorrectCount, &st.MCScore, &st.EssayScore,
			&st.RawScore, &st.FinalScore, &st.IsPassed,
			&st.IPAddress, &st.Notes, &st.ViolationCount,
		); err != nil {
			return nil, fmt.Errorf("scan proctor student item: %w", err)
		}

		if st.AttendanceStatus == "present" {
			presentCount++
		} else if st.AttendanceStatus == "absent" {
			absentCount++
		}
		if st.AttemptStatus == "in_progress" {
			inProgressCount++
		} else if st.AttemptStatus == "submitted" {
			submittedCount++
		}

		students = append(students, st)
	}

	rm.TotalAllocated = len(students)
	rm.PresentCount = presentCount
	rm.AbsentCount = absentCount
	rm.InProgressCount = inProgressCount
	rm.SubmittedCount = submittedCount

	return &models.ProctorConsoleData{
		RoomDetail: rm,
		Students:   students,
	}, nil
}

func (r *ExamCenterRepository) UpdateStudentAttendance(ctx context.Context, attemptID string, status string, notes *string) error {
	query := `
		UPDATE student_exam_attempts
		SET attendance_status = $1, notes = $2, updated_at = CURRENT_TIMESTAMP
		WHERE id = $3
	`
	cmd, err := r.db.Pool.Exec(ctx, query, status, notes, attemptID)
	if err != nil {
		return fmt.Errorf("update student attendance: %w", err)
	}
	if cmd.RowsAffected() == 0 {
		return errors.New("data ujian siswa tidak ditemukan")
	}
	return nil
}

func (r *ExamCenterRepository) ProctorResetAction(ctx context.Context, attemptID, action string, notes *string) error {
	// Proteksi Read-Only: Jangan izinkan mutasi aktif jika sesi ujian / jadwal telah selesai
	if action != "force_submit" {
		var schedStatus, roomStatus, attStatus string
		checkErr := r.db.Pool.QueryRow(ctx, `
			SELECT es.status, COALESCE(esr.room_status, 'standby'), sea.attempt_status
			FROM student_exam_attempts sea
			JOIN exam_schedules es ON sea.schedule_id = es.id
			LEFT JOIN exam_schedule_rooms esr ON sea.schedule_id = esr.schedule_id AND sea.room_id = esr.room_id AND sea.session_id = esr.session_id
			WHERE sea.id = $1
		`, attemptID).Scan(&schedStatus, &roomStatus, &attStatus)
		if checkErr == nil {
			if schedStatus == "completed" || roomStatus == "completed" {
				return errors.New("sesi ujian pada ruangan/jadwal ini telah selesai (Read-Only). Aksi panitia/pengawas tidak diizinkan")
			}
			if attStatus == "submitted" && action != "reset_exam" {
				return errors.New("siswa telah menyelesaikan ujian (submitted). Aksi intervensi pengerjaan tidak diizinkan")
			}
		}
	}

	var query string
	switch action {
	case "unlock_exam":
		// Buka kunci: status kembali in_progress, perangkat di-clear sehingga bisa melanjutkan
		query = `
			UPDATE student_exam_attempts
			SET attempt_status = 'in_progress', device_fingerprint = NULL, ip_address = NULL,
			    attendance_status = 'present',
			    notes = CASE WHEN $1 IS NOT NULL AND $1 <> '' THEN CASE WHEN notes IS NULL OR notes = '' THEN $1 ELSE notes || '; ' || $1 END ELSE notes END,
			    updated_at = CURRENT_TIMESTAMP
			WHERE id = $2
		`
	case "reset_login":
		// Reset login: status kembali in_progress, perangkat di-clear sehingga bisa login lagi
		query = `
			UPDATE student_exam_attempts
			SET attempt_status = 'in_progress', device_fingerprint = NULL, ip_address = NULL,
			    attendance_status = 'present',
			    notes = CASE WHEN $1 IS NOT NULL AND $1 <> '' THEN CASE WHEN notes IS NULL OR notes = '' THEN $1 ELSE notes || '; ' || $1 END ELSE notes END,
			    updated_at = CURRENT_TIMESTAMP
			WHERE id = $2
		`
	case "lock_exam":
		// Kunci sesi ujian siswa secara manual oleh pengawas karena pelanggaran disiplin
		query = `
			UPDATE student_exam_attempts
			SET attempt_status = 'locked_disconnect',
			    notes = CASE WHEN $1 IS NOT NULL AND $1 <> '' THEN CASE WHEN notes IS NULL OR notes = '' THEN $1 ELSE notes || '; ' || $1 END ELSE notes END,
			    updated_at = CURRENT_TIMESTAMP
			WHERE id = $2
		`
	case "reset_exam":
		// Reset total: mulai dari awal
		query = `
			UPDATE student_exam_attempts
			SET attempt_status = 'not_started', started_at = NULL, finished_at = NULL,
			    total_answered = 0, device_fingerprint = NULL, ip_address = NULL,
			    notes = COALESCE($1, notes), updated_at = CURRENT_TIMESTAMP
			WHERE id = $2
		`
	case "disqualify":
		// Hentikan paksa / diskualifikasi
		query = `
			UPDATE student_exam_attempts
			SET attempt_status = 'disqualified', finished_at = CURRENT_TIMESTAMP,
			    notes = COALESCE($1, notes), updated_at = CURRENT_TIMESTAMP
			WHERE id = $2
		`
	case "force_submit":
		// Query data attempt & jadwal untuk auto-grading dan finalisasi
		var scheduleID string
		var rawAnswers []byte
		var totalQuestions int
		var passingGrade, mcWeight, essayWeight float64
		var bankSoalID *string
		var randomizeOptions bool

		fetchQuery := `
			SELECT sea.schedule_id, sea.student_answers, sea.total_questions,
			       es.passing_grade,
			       COALESCE(qb.mc_weight, es.mc_weight, 100.0) AS mc_weight,
			       COALESCE(qb.essay_weight, es.essay_weight, 0.0) AS essay_weight,
			       es.bank_soal_id,
			       es.randomize_options
			FROM student_exam_attempts sea
			JOIN exam_schedules es ON sea.schedule_id = es.id
			LEFT JOIN question_banks qb ON es.bank_soal_id = qb.id
			WHERE sea.id = $1
		`
		errFetch := r.db.Pool.QueryRow(ctx, fetchQuery, attemptID).Scan(
			&scheduleID, &rawAnswers, &totalQuestions,
			&passingGrade, &mcWeight, &essayWeight, &bankSoalID,
			&randomizeOptions,
		)
		if errFetch != nil {
			return errors.New("data pengerjaan siswa tidak ditemukan")
		}

		type proctorAnswerStore struct {
			Answers              []models.StudentAnswerEntry `json:"answers"`
			LastSyncedAt         string                      `json:"last_synced_at"`
			CurrentQuestionIndex int                         `json:"current_question_index"`
			ViolationCount       int                         `json:"violation_count"`
			RemainingSeconds     int                         `json:"remaining_seconds"`
		}
		var store proctorAnswerStore
		if len(rawAnswers) > 0 {
			_ = json.Unmarshal(rawAnswers, &store)
		}
		answerMap := make(map[string]models.StudentAnswerEntry)
		totalAnsweredCount := 0
		for _, ans := range store.Answers {
			if strings.TrimSpace(ans.SelectedKey) != "" || strings.TrimSpace(ans.StudentAnswer) != "" {
				totalAnsweredCount++
			}
			answerMap[ans.QuestionID] = ans
		}

		var totalMC, mcCorrect, mcIncorrect, mcUnanswered int
		totalQuestionsCount := 0

		if bankSoalID != nil && *bankSoalID != "" {
			rows, err := r.db.Pool.Query(ctx, "SELECT id, type, options FROM questions WHERE bank_id = $1", *bankSoalID)
			if err == nil {
				for rows.Next() {
					var qID, qType string
					var optJSON []byte
					if err := rows.Scan(&qID, &qType, &optJSON); err == nil {
						totalQuestionsCount++
						if qType == "multiple_choice" {
							totalMC++
							var opts []models.QuestionOption
							_ = json.Unmarshal(optJSON, &opts)
							var correctKey string
							if randomizeOptions {
								_, correctKey = shuffleOptionsDeterministically(attemptID, qID, opts)
							} else {
								_, correctKey = getStandardOptions(opts)
							}

							ans, exists := answerMap[qID]
							if exists && strings.TrimSpace(ans.SelectedKey) != "" {
								if strings.EqualFold(strings.TrimSpace(ans.SelectedKey), strings.TrimSpace(correctKey)) {
									mcCorrect++
								} else {
									mcIncorrect++
								}
							} else {
								mcUnanswered++
							}
						}
					}
				}
				rows.Close()
			}
		}

		if totalQuestionsCount > 0 && totalQuestions == 0 {
			totalQuestions = totalQuestionsCount
		}
		if totalQuestions > 0 && totalAnsweredCount > totalQuestions {
			totalAnsweredCount = totalQuestions
		}

		var mcScore float64
		if totalMC > 0 {
			mcScore = (float64(mcCorrect) / float64(totalMC)) * 100.0
			mcScore = math.Round(mcScore*100) / 100
		}

		var finalScore float64
		if essayWeight == 0 || (mcWeight == 0 && essayWeight == 0) {
			finalScore = mcScore
		} else {
			finalScore = (mcScore * mcWeight / 100.0)
			finalScore = math.Round(finalScore*100) / 100
		}
		isPassed := finalScore >= passingGrade

		store.RemainingSeconds = 0
		newJSONBytes, _ := json.Marshal(store)

		forceQuery := `
			UPDATE student_exam_attempts
			SET attempt_status = 'submitted',
			    started_at = COALESCE(started_at, CURRENT_TIMESTAMP),
			    submitted_at = COALESCE(submitted_at, CURRENT_TIMESTAMP),
			    finished_at = CURRENT_TIMESTAMP,
			    remaining_seconds = 0,
			    attendance_status = 'present',
			    total_answered = $1,
			    mc_correct_count = $2,
			    mc_incorrect_count = $3,
			    mc_unanswered_count = $4,
			    mc_score = $5,
			    raw_score = $5,
			    final_score = $6,
			    is_passed = $7,
			    student_answers = $8,
			    notes = COALESCE($9, notes),
			    updated_at = CURRENT_TIMESTAMP
			WHERE id = $10
		`
		cmd, err := r.db.Pool.Exec(ctx, forceQuery,
			totalAnsweredCount, mcCorrect, mcIncorrect, mcUnanswered,
			mcScore, finalScore, isPassed, newJSONBytes, notes, attemptID,
		)
		if err != nil {
			return fmt.Errorf("proctor force submit: %w", err)
		}
		if cmd.RowsAffected() == 0 {
			return errors.New("data pengerjaan siswa tidak ditemukan")
		}

		// Cek apakah seluruh siswa dalam jadwal ini telah selesai mengerjakan
		if scheduleID != "" {
			var totalAllocated, totalFinished int
			_ = r.db.Pool.QueryRow(ctx, `
				SELECT COUNT(*), COUNT(CASE WHEN attempt_status = 'submitted' THEN 1 END)
				FROM student_exam_attempts
				WHERE schedule_id = $1
			`, scheduleID).Scan(&totalAllocated, &totalFinished)
			if totalAllocated > 0 && totalFinished >= totalAllocated {
				_, _ = r.db.Pool.Exec(ctx, "UPDATE exam_schedules SET status = 'completed', updated_at = CURRENT_TIMESTAMP WHERE id = $1 AND status != 'completed'", scheduleID)
			}
		}

		return nil
	default:
		return errors.New("aksi reset tidak valid")
	}

	cmd, err := r.db.Pool.Exec(ctx, query, notes, attemptID)
	if err != nil {
		return fmt.Errorf("proctor reset: %w", err)
	}
	if cmd.RowsAffected() == 0 {
		return errors.New("data pengerjaan siswa tidak ditemukan")
	}

	return nil
}

func (r *ExamCenterRepository) SubmitBAP(ctx context.Context, scheduleRoomID string, bapNotes string) error {
	query := `
		UPDATE exam_schedule_rooms
		SET bap_notes = $1, bap_signed_at = CURRENT_TIMESTAMP,
		    room_status = 'completed', updated_at = CURRENT_TIMESTAMP
		WHERE id = $2
	`
	cmd, err := r.db.Pool.Exec(ctx, query, bapNotes, scheduleRoomID)
	if err != nil {
		return fmt.Errorf("submit bap: %w", err)
	}
	if cmd.RowsAffected() == 0 {
		return errors.New("ruang jadwal ujian tidak ditemukan")
	}
	return nil
}

// ============================================================================
// 8. DASHBOARD SISWA & VALIDASI MASUK (STUDENT EXAM ENTRANCE)
// ============================================================================

func (r *ExamCenterRepository) GetStudentActiveExams(ctx context.Context, studentID string) ([]models.StudentActiveExamCard, error) {
	_ = r.AutoCloseExpiredSchedulesAndRooms(ctx)

	// Ambil seluruh jadwal ujian siswa (hari ini maupun riwayat) pada event yang aktif
	today := time.Now().Format("2006-01-02")
	query := `
		SELECT sea.id AS attempt_id, es.id AS schedule_id, ee.id AS event_id, ee.title AS event_title,
		       sub.name AS subject_name, es.exam_date,
		       s.start_time, s.end_time,
		       es.duration_minutes, r.name AS room_name, r.room_code,
		       s.name AS session_name, eea.seat_number,
		       COALESCE(sea.attempt_status, 'not_started') AS attempt_status,
		       COALESCE((SELECT COUNT(*) FROM questions q WHERE q.bank_id = qb.id), 0) AS total_questions,
		       COALESCE(esr.is_token_released, false) AS is_token_released,
		       es.status AS schedule_status,
		       COALESCE(esr.room_status, 'standby') AS room_status,
		       sea.final_score AS score,
		       sea.submitted_at
		FROM exam_event_allocations eea
		JOIN exam_events ee ON eea.event_id = ee.id
		JOIN exam_schedules es ON ee.id = es.event_id
		JOIN subjects sub ON es.subject_id = sub.id
		JOIN exam_rooms r ON eea.room_id = r.id
		JOIN exam_sessions s ON eea.session_id = s.id
		JOIN class_students cs ON eea.student_id = cs.student_id AND cs.academic_status = 'active'
		JOIN exam_schedule_classes esc ON es.id = esc.schedule_id AND cs.class_id = esc.class_id
		LEFT JOIN question_banks qb ON es.bank_soal_id = qb.id
		LEFT JOIN exam_schedule_rooms esr ON es.id = esr.schedule_id AND eea.room_id = esr.room_id AND eea.session_id = esr.session_id
		LEFT JOIN student_exam_attempts sea ON es.id = sea.schedule_id AND sea.student_id = eea.student_id
		WHERE eea.student_id = $1 
		  AND ee.status IN ('ongoing', 'active', 'ready')
		  AND es.status IN ('ready', 'ongoing', 'completed')
		ORDER BY es.exam_date DESC, s.start_time ASC, es.order_index ASC
	`
	rows, err := r.db.Pool.Query(ctx, query, studentID)
	if err != nil {
		return nil, fmt.Errorf("get student active exams: %w", err)
	}
	defer rows.Close()

	var cards []models.StudentActiveExamCard
	currentTime := time.Now().Format("15:04")

	for rows.Next() {
		var c models.StudentActiveExamCard
		var isTokenReleased bool
		if err := rows.Scan(
			&c.AttemptID, &c.ScheduleID, &c.EventID, &c.EventTitle,
			&c.SubjectName, &c.ExamDate, &c.StartTime, &c.EndTime,
			&c.DurationMinutes, &c.RoomName, &c.RoomCode,
			&c.SessionName, &c.SeatNumber,
			&c.AttemptStatus, &c.TotalQuestions,
			&isTokenReleased,
			&c.ScheduleStatus, &c.RoomStatus,
			&c.Score, &c.SubmittedAt,
		); err != nil {
			return nil, fmt.Errorf("scan active exam card: %w", err)
		}

		normStartTime := normalizeSessionClockHHMM(c.StartTime)
		normEndTime := normalizeSessionClockHHMM(c.EndTime)

		// Validasi kelayakan waktu berbasis status sesi ruangan, jadwal, dan rilis token
		if c.AttemptStatus == "submitted" {
			c.IsEligibleNow = false
			c.EligibilityReason = "Anda telah menyelesaikan ujian ini"
		} else if c.AttemptStatus == "disqualified" {
			c.IsEligibleNow = false
			c.EligibilityReason = "Ujian Anda telah dihentikan karena diskualifikasi"
		} else if c.AttemptStatus == "terminated" {
			c.IsEligibleNow = false
			c.EligibilityReason = "Sesi ujian Anda telah dihentikan oleh pengawas"
		} else if c.AttemptStatus == "locked_disconnect" {
			c.IsEligibleNow = false
			c.EligibilityReason = "Sesi ujian Anda terkunci karena pelanggaran/keluar halaman. Hubungi pengawas untuk membuka kunci"
		} else if c.ScheduleStatus == "completed" || c.RoomStatus == "completed" {
			c.IsEligibleNow = false
			c.EligibilityReason = "Sesi ujian telah selesai dan resmi ditutup oleh pengawas/admin"
		} else if c.AttemptStatus == "in_progress" {
			// Siswa sedang aktif pengerjaan (bisa melanjutkan)
			if normEndTime != "" && currentTime > normEndTime {
				c.IsEligibleNow = false
				c.EligibilityReason = fmt.Sprintf("Waktu sesi telah berakhir (%s WIB)", c.EndTime)
			} else {
				c.IsEligibleNow = true
				c.EligibilityReason = "Sesi ujian sedang berlangsung, lanjutkan pengerjaan"
			}
		} else if c.ExamDate > today {
			c.IsEligibleNow = false
			c.EligibilityReason = fmt.Sprintf("Belum dimulai (Terjadwal %s pukul %s WIB)", c.ExamDate, c.StartTime)
		} else if c.ExamDate < today && c.AttemptStatus == "not_started" {
			c.IsEligibleNow = false
			c.EligibilityReason = "Jadwal pelaksanaan ujian telah terlewat"
		} else if normStartTime != "" && currentTime < normStartTime {
			c.IsEligibleNow = false
			c.EligibilityReason = fmt.Sprintf("Sesi belum dimulai hari ini (Jadwal Sesi: %s WIB)", c.StartTime)
		} else if normEndTime != "" && currentTime > normEndTime && c.AttemptStatus == "not_started" {
			c.IsEligibleNow = false
			c.EligibilityReason = fmt.Sprintf("Waktu sesi telah berakhir (%s WIB)", c.EndTime)
		} else if !isTokenReleased {
			c.IsEligibleNow = false
			c.EligibilityReason = "Menunggu token dirilis oleh pengawas ruangan"
		} else {
			c.IsEligibleNow = true
			c.EligibilityReason = "Ujian sedang berlangsung, silakan masukkan token pengawas"
		}

		cards = append(cards, c)
	}
	return cards, nil
}

// normalizeSessionClockHHMM normalizes "8:00" or "08:00:00" to 5-char "HH:MM" for safe lexicographic comparison.
func normalizeSessionClockHHMM(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	if len(trimmed) >= 4 && trimmed[1] == ':' {
		trimmed = "0" + trimmed
	}
	if len(trimmed) > 5 {
		trimmed = trimmed[:5]
	}
	return trimmed
}

func (r *ExamCenterRepository) VerifyStudentEntranceToken(ctx context.Context, studentID, scheduleID, roomToken string) (*models.StudentStartExamResponse, error) {
	// Pastikan room_id & session_id pada attempt yang belum mulai selalu sinkron dengan alokasi terbaru siswa
	_, _ = r.db.Pool.Exec(ctx, `
		INSERT INTO exam_schedule_rooms (id, schedule_id, room_id, session_id, room_token)
		SELECT lower(hex(randomblob(16))), es.id, eea.room_id, eea.session_id, upper(substr(hex(randomblob(4)), 1, 6))
		FROM exam_event_allocations eea
		JOIN exam_schedules es ON eea.event_id = es.event_id
		JOIN class_students cs ON eea.student_id = cs.student_id AND cs.academic_status = 'active'
		JOIN exam_schedule_classes esc ON es.id = esc.schedule_id AND cs.class_id = esc.class_id
		WHERE es.id = $1 AND eea.student_id = $2
		ON CONFLICT (schedule_id, room_id, session_id) DO NOTHING
	`, scheduleID, studentID)

	_, _ = r.db.Pool.Exec(ctx, `
		UPDATE student_exam_attempts
		SET room_id = (
		        SELECT eea.room_id FROM exam_event_allocations eea
		        JOIN exam_schedules es ON es.event_id = eea.event_id
		        WHERE es.id = $1 AND eea.student_id = $2
		    ),
		    session_id = (
		        SELECT eea.session_id FROM exam_event_allocations eea
		        JOIN exam_schedules es ON es.event_id = eea.event_id
		        WHERE es.id = $1 AND eea.student_id = $2
		    ),
		    updated_at = CURRENT_TIMESTAMP
		WHERE schedule_id = $1
		  AND student_id = $2
		  AND attempt_status = 'not_started'
		  AND EXISTS (
		      SELECT 1 FROM exam_event_allocations eea
		      JOIN exam_schedules es ON es.event_id = eea.event_id
		      WHERE es.id = $1 AND eea.student_id = $2
		        AND (eea.room_id != student_exam_attempts.room_id OR eea.session_id != student_exam_attempts.session_id)
		  )
	`, scheduleID, studentID)

	// 1. Ambil alokasi ruangan dan sesi siswa untuk ujian ini beserta jam sesi dan durasi jadwal
	query := `
		SELECT sea.id, sea.remaining_seconds, sea.total_questions,
		       esr.room_token, esr.is_token_released, esr.room_status,
		       sea.attempt_status, s.end_time, es.exam_date, es.duration_minutes,
		       es.status
		FROM student_exam_attempts sea
		JOIN exam_schedules es ON sea.schedule_id = es.id
		JOIN exam_sessions s ON sea.session_id = s.id
		JOIN exam_schedule_rooms esr ON sea.schedule_id = esr.schedule_id AND sea.room_id = esr.room_id AND sea.session_id = esr.session_id
		WHERE sea.schedule_id = $1 AND sea.student_id = $2
	`
	var attemptID string
	var remSec, totalQ, durationMinutes int
	var expectedToken, roomStatus, attemptStatus, sessionEndTime, examDateStr, schedStatus string
	var isReleasedBool bool

	err := r.db.Pool.QueryRow(ctx, query, scheduleID, studentID).Scan(
		&attemptID, &remSec, &totalQ,
		&expectedToken, &isReleasedBool, &roomStatus,
		&attemptStatus, &sessionEndTime, &examDateStr, &durationMinutes,
		&schedStatus,
	)
	if err != nil {
		if errors.Is(err, database.ErrNoRows) {
			// Lazy initialization: coba inisialisasi jika siswa terdaftar di alokasi dan rombel sasaran
			initQuery := `
				INSERT INTO student_exam_attempts (
					id, schedule_id, student_id, room_id, session_id,
					attendance_status, attempt_status, remaining_seconds, total_questions
				)
				SELECT lower(hex(randomblob(16))), es.id, eea.student_id, eea.room_id, eea.session_id,
				       'pending', 'not_started', es.duration_minutes * 60,
				       COALESCE((SELECT COUNT(*) FROM questions q WHERE q.bank_id = es.bank_soal_id), 0)
				FROM exam_event_allocations eea
				JOIN exam_schedules es ON eea.event_id = es.event_id
				JOIN class_students cs ON eea.student_id = cs.student_id AND cs.academic_status = 'active'
				JOIN exam_schedule_classes esc ON es.id = esc.schedule_id AND cs.class_id = esc.class_id
				WHERE es.id = $1 AND eea.student_id = $2
				RETURNING id, remaining_seconds, total_questions
			`
			var newAttID string
			var newRemSec, newTotalQ int
			initErr := r.db.Pool.QueryRow(ctx, initQuery, scheduleID, studentID).Scan(&newAttID, &newRemSec, &newTotalQ)
			if initErr != nil {
				return nil, errors.New("Anda tidak terdaftar sebagai peserta pada jadwal ujian ini")
			}
			attemptID = newAttID
			remSec = newRemSec
			totalQ = newTotalQ
			attemptStatus = "not_started"

			// Ambil token ruangan dan info sesi terkait
			tokenQuery := `
				SELECT esr.room_token, esr.is_token_released, esr.room_status,
				       s.end_time, es.exam_date, es.duration_minutes
				FROM exam_schedule_rooms esr
				JOIN exam_event_allocations eea ON esr.room_id = eea.room_id AND esr.session_id = eea.session_id
				JOIN exam_sessions s ON eea.session_id = s.id
				JOIN exam_schedules es ON esr.schedule_id = es.id AND eea.event_id = es.event_id
				WHERE esr.schedule_id = $1 AND eea.student_id = $2
			`
			if tErr := r.db.Pool.QueryRow(ctx, tokenQuery, scheduleID, studentID).Scan(
				&expectedToken, &isReleasedBool, &roomStatus,
				&sessionEndTime, &examDateStr, &durationMinutes,
			); tErr != nil {
				return nil, errors.New("Ruangan jadwal belum dikonfigurasi oleh panitia ujian")
			}
		} else {
			return nil, fmt.Errorf("check entrance token: %w", err)
		}
	}

	if attemptStatus == "submitted" {
		return nil, errors.New("Anda sudah menyelesaikan ujian ini")
	}
	if attemptStatus == "disqualified" || attemptStatus == "terminated" {
		return nil, errors.New("Akses pengerjaan Anda ditutup oleh pengawas")
	}
	if attemptStatus == "locked_disconnect" {
		return nil, errors.New("Sesi ujian Anda sedang terkunci karena pelanggaran/keluar halaman. Hubungi pengawas ruangan untuk membuka kunci")
	}

	if schedStatus == "completed" || roomStatus == "completed" {
		return nil, errors.New("Sesi ujian ini telah selesai dan resmi ditutup oleh pengawas/admin")
	}

	if !isReleasedBool {
		return nil, errors.New("Pengawas ruangan belum merilis token untuk ruangan Anda")
	}

	if strings.ToUpper(strings.TrimSpace(roomToken)) != expectedToken {
		return nil, errors.New("Token ruangan yang Anda masukkan salah. Tanyakan token pada pengawas di ruangan Anda")
	}

	// OPSI A: Batas Keras Sesi (Hard Ceiling).
	// Jika siswa terlambat masuk, sisa durasi dibatasi maksimal oleh jam berakhirnya sesi ruangan.
	now := time.Now()
	sEnd := strings.TrimSpace(sessionEndTime)
	if len(sEnd) == 5 {
		sEnd += ":00"
	}
	sessionEndTarget, errParse := time.ParseInLocation("2006-01-02 15:04:05", examDateStr+" "+sEnd, time.Local)
	if errParse == nil {
		secondsUntilSessionEnd := int(sessionEndTarget.Sub(now).Seconds())
		if secondsUntilSessionEnd <= 0 {
			return nil, fmt.Errorf("Waktu sesi ujian telah berakhir (%s WIB)", sessionEndTime)
		}
		if attemptStatus == "not_started" {
			maxDurationSec := durationMinutes * 60
			if secondsUntilSessionEnd < maxDurationSec {
				remSec = secondsUntilSessionEnd
			} else {
				remSec = maxDurationSec
			}
		} else {
			// Jika siswa melanjutkan ujian setelah terputus/refresh, pastikan sisa waktu tidak melewati jam tutup sesi
			if remSec > secondsUntilSessionEnd {
				remSec = secondsUntilSessionEnd
			}
		}
	}

	// Update status menjadi in_progress & present, dan simpan sisa durasi riil
	updateQuery := `
		UPDATE student_exam_attempts
		SET attendance_status = 'present',
		    attempt_status = 'in_progress',
		    remaining_seconds = $2,
		    started_at = COALESCE(started_at, CURRENT_TIMESTAMP),
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
	`
	_, _ = r.db.Pool.Exec(ctx, updateQuery, attemptID, remSec)

	return &models.StudentStartExamResponse{
		AttemptID:        attemptID,
		ScheduleID:       scheduleID,
		RemainingSeconds: remSec,
		TotalQuestions:   totalQ,
	}, nil
}

// ============================================================================
// 9. DOKUMEN CETAK RESMI (PRINT STUDIO)
// ============================================================================

func (r *ExamCenterRepository) GetPrintCards(ctx context.Context, eventID string) ([]models.ExamCardPrintItem, error) {
	// 1. Ambil seluruh jadwal mapel di event ini
	type eventSchedule struct {
		SubjectName string
		ExamDate    string
	}
	schedulesQuery := `
		SELECT sub.name, es.exam_date
		FROM exam_schedules es
		JOIN subjects sub ON es.subject_id = sub.id
		WHERE es.event_id = $1
		ORDER BY es.exam_date ASC, es.created_at ASC
	`
	sRows, err := r.db.Pool.Query(ctx, schedulesQuery, eventID)
	var eventSchedules []eventSchedule
	if err == nil {
		defer sRows.Close()
		for sRows.Next() {
			var es eventSchedule
			if err := sRows.Scan(&es.SubjectName, &es.ExamDate); err == nil {
				eventSchedules = append(eventSchedules, es)
			}
		}
	}

	// 2. Ambil seluruh peserta yang dialokasikan di event ini beserta waktu sesi spesifik mereka
	cardsQuery := `
		SELECT eea.student_id, u.full_name, sp.student_number, u.username, COALESCE(c.name, '-'),
		       ee.title, ay.name, sem.name,
		       r.name, r.room_code, s.name, eea.seat_number,
		       s.start_time, s.end_time
		FROM exam_event_allocations eea
		JOIN exam_events ee ON eea.event_id = ee.id
		JOIN academic_years ay ON ee.academic_year_id = ay.id
		JOIN semesters sem ON ee.semester_id = sem.id
		JOIN student_profiles sp ON eea.student_id = sp.id
		JOIN users u ON sp.user_id = u.id
		LEFT JOIN class_students cs ON sp.id = cs.student_id AND cs.academic_status = 'active'
		LEFT JOIN classes c ON cs.class_id = c.id
		JOIN exam_rooms r ON eea.room_id = r.id
		JOIN exam_sessions s ON eea.session_id = s.id
		WHERE eea.event_id = $1
		ORDER BY r.room_code ASC, s.start_time ASC, eea.seat_number ASC
	`
	rows, err := r.db.Pool.Query(ctx, cardsQuery, eventID)
	if err != nil {
		return nil, fmt.Errorf("get print cards: %w", err)
	}
	defer rows.Close()

	var cards []models.ExamCardPrintItem
	for rows.Next() {
		var card models.ExamCardPrintItem
		var sStart, sEnd string
		if err := rows.Scan(
			&card.StudentID, &card.StudentName, &card.StudentNISN, &card.StudentUsername,
			&card.ClassName, &card.EventTitle, &card.AcademicYear, &card.Semester,
			&card.RoomName, &card.RoomCode, &card.SessionName, &card.SeatNumber,
			&sStart, &sEnd,
		); err != nil {
			return nil, fmt.Errorf("scan print card: %w", err)
		}
		var studentScheds []models.PrintCardScheduleEntry
		sessionTimeStr := fmt.Sprintf("%s - %s WIB", sStart, sEnd)
		for _, es := range eventSchedules {
			studentScheds = append(studentScheds, models.PrintCardScheduleEntry{
				SubjectName: es.SubjectName,
				ExamDate:    es.ExamDate,
				SessionTime: sessionTimeStr,
			})
		}
		card.Schedules = studentScheds
		cards = append(cards, card)
	}
	return cards, nil
}

func (r *ExamCenterRepository) GetPrintLabels(ctx context.Context, eventID, roomID, sessionID string) ([]models.ExamLabelPrintItem, error) {
	var conditions []string
	conditions = append(conditions, "eea.event_id = $1")
	args := []any{eventID}
	argIdx := 2

	if roomID != "" && roomID != "all" {
		conditions = append(conditions, fmt.Sprintf("eea.room_id = $%d", argIdx))
		args = append(args, roomID)
		argIdx++
	}
	if sessionID != "" && sessionID != "all" {
		conditions = append(conditions, fmt.Sprintf("eea.session_id = $%d", argIdx))
		args = append(args, sessionID)
		argIdx++
	}

	query := fmt.Sprintf(`
		SELECT eea.seat_number, u.full_name, sp.student_number, u.username, COALESCE(c.name, '-'),
		       r.name, r.room_code, s.name, s.session_code
		FROM exam_event_allocations eea
		JOIN student_profiles sp ON eea.student_id = sp.id
		JOIN users u ON sp.user_id = u.id
		LEFT JOIN class_students cs ON sp.id = cs.student_id AND cs.academic_status = 'active'
		LEFT JOIN classes c ON cs.class_id = c.id
		JOIN exam_rooms r ON eea.room_id = r.id
		JOIN exam_sessions s ON eea.session_id = s.id
		WHERE %s
		ORDER BY r.room_code ASC, s.start_time ASC, eea.seat_number ASC
	`, strings.Join(conditions, " AND "))

	rows, err := r.db.Pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("get print labels: %w", err)
	}
	defer rows.Close()

	var labels []models.ExamLabelPrintItem
	for rows.Next() {
		var l models.ExamLabelPrintItem
		if err := rows.Scan(
			&l.SeatNumber, &l.StudentName, &l.StudentNISN, &l.StudentUsername,
			&l.ClassName, &l.RoomName, &l.RoomCode, &l.SessionName, &l.SessionCode,
		); err != nil {
			return nil, fmt.Errorf("scan print label: %w", err)
		}
		labels = append(labels, l)
	}
	return labels, nil
}

func (r *ExamCenterRepository) GetPrintAttendance(ctx context.Context, scheduleID, roomID, sessionID string) ([]models.ExamAttendancePrintItem, error) {
	// Ambil schedule rooms yang sesuai
	var conditions []string
	conditions = append(conditions, "esr.schedule_id = $1")
	args := []any{scheduleID}
	argIdx := 2

	if roomID != "" && roomID != "all" {
		conditions = append(conditions, fmt.Sprintf("esr.room_id = $%d", argIdx))
		args = append(args, roomID)
		argIdx++
	}
	if sessionID != "" && sessionID != "all" {
		conditions = append(conditions, fmt.Sprintf("esr.session_id = $%d", argIdx))
		args = append(args, sessionID)
		argIdx++
	}

	query := fmt.Sprintf(`
		SELECT esr.id, ee.title AS event_title, sub.name AS subject_name,
		       es.exam_date, ay.name AS academic_year, sem.name AS semester,
		       r.id AS room_id, r.name AS room_name, r.room_code,
		       s.id AS session_id, s.name AS session_name, (s.start_time || ' - ' || s.end_time) AS session_time,
		       COALESCE(u.full_name, 'Pengawas Ruang Laboratorium'), COALESCE(tp.employee_number, '-'),
		       esr.bap_notes, date(esr.bap_signed_at) AS bap_signed_at
		FROM exam_schedule_rooms esr
		JOIN exam_schedules es ON esr.schedule_id = es.id
		JOIN exam_events ee ON es.event_id = ee.id
		JOIN academic_years ay ON ee.academic_year_id = ay.id
		JOIN semesters sem ON ee.semester_id = sem.id
		JOIN subjects sub ON es.subject_id = sub.id
		JOIN exam_rooms r ON esr.room_id = r.id
		JOIN exam_sessions s ON esr.session_id = s.id
		LEFT JOIN teacher_profiles tp ON esr.proctor_teacher_id = tp.id
		LEFT JOIN users u ON tp.user_id = u.id
		WHERE %s
		ORDER BY r.room_code ASC, s.start_time ASC
	`, strings.Join(conditions, " AND "))

	rows, err := r.db.Pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("get attendance headers: %w", err)
	}
	defer rows.Close()

	type metaHeader struct {
		esrID       string
		eventTitle  string
		subjectName string
		examDate    string
		ayName      string
		semName     string
		roomID      string
		roomName    string
		roomCode    string
		sessionID   string
		sessionName string
		sessionTime string
		proctorName string
		proctorNIP  string
		bapNotes    *string
		bapSignedAt *string
	}
	var headers []metaHeader
	for rows.Next() {
		var h metaHeader
		if err := rows.Scan(
			&h.esrID, &h.eventTitle, &h.subjectName, &h.examDate,
			&h.ayName, &h.semName, &h.roomID, &h.roomName, &h.roomCode,
			&h.sessionID, &h.sessionName, &h.sessionTime,
			&h.proctorName, &h.proctorNIP,
			&h.bapNotes, &h.bapSignedAt,
		); err == nil {
			headers = append(headers, h)
		}
	}
	rows.Close()

	var sheets []models.ExamAttendancePrintItem
	for _, h := range headers {
		stuQuery := `
			SELECT COALESCE(eea.seat_number, 0), u.full_name, sp.student_number, COALESCE(c.name, '-'), sea.attendance_status
			FROM student_exam_attempts sea
			JOIN student_profiles sp ON sea.student_id = sp.id
			JOIN users u ON sp.user_id = u.id
			LEFT JOIN class_students cs ON sp.id = cs.student_id AND cs.academic_status = 'active'
			LEFT JOIN classes c ON cs.class_id = c.id
			JOIN exam_schedules es ON sea.schedule_id = es.id
			LEFT JOIN exam_event_allocations eea ON es.event_id = eea.event_id AND sea.student_id = eea.student_id
			WHERE sea.schedule_id = $1 AND sea.room_id = $2 AND sea.session_id = $3
			ORDER BY COALESCE(eea.seat_number, 0) ASC, u.full_name ASC
		`
		sRows, err := r.db.Pool.Query(ctx, stuQuery, scheduleID, h.roomID, h.sessionID)
		var studentEntries []models.ExamAttendanceStudentEntry
		if err == nil {
			for sRows.Next() {
				var se models.ExamAttendanceStudentEntry
				if err := sRows.Scan(&se.SeatNumber, &se.StudentName, &se.StudentNISN, &se.ClassName, &se.AttendanceStatus); err == nil {
					se.SignaturePlaceholder = fmt.Sprintf("%d. .................", se.SeatNumber)
					studentEntries = append(studentEntries, se)
				}
			}
			sRows.Close()
		}

		sheets = append(sheets, models.ExamAttendancePrintItem{
			EventTitle:       h.eventTitle,
			SubjectName:      h.subjectName,
			ExamDate:         h.examDate,
			AcademicYearName: h.ayName,
			SemesterName:     h.semName,
			RoomName:         h.roomName,
			RoomCode:         h.roomCode,
			SessionName:      h.sessionName,
			SessionTime:      h.sessionTime,
			ProctorName:      h.proctorName,
			ProctorNIP:       h.proctorNIP,
			BAPNotes:         h.bapNotes,
			BAPSignedAt:      h.bapSignedAt,
			Students:         studentEntries,
		})
	}

	return sheets, nil
}

func (r *ExamCenterRepository) GetPrintBAP(ctx context.Context, scheduleID, roomID, sessionID string) ([]models.ExamBAPPrintItem, error) {
	sheets, err := r.GetPrintAttendance(ctx, scheduleID, roomID, sessionID)
	if err != nil {
		return nil, err
	}

	var bapList []models.ExamBAPPrintItem
	for _, sheet := range sheets {
		totalReg := len(sheet.Students)
		totalPresent := 0
		totalAbsent := 0
		var absentNames []string

		for _, st := range sheet.Students {
			if st.AttendanceStatus == "present" {
				totalPresent++
			} else if st.AttendanceStatus == "absent" || st.AttendanceStatus == "sick" || st.AttendanceStatus == "permit" {
				totalAbsent++
				absentNames = append(absentNames, fmt.Sprintf("%s (%s - %s)", st.StudentName, st.ClassName, st.AttendanceStatus))
			}
		}

		finalBAPNotes := "Ujian berlangsung dengan tertib, lancar, dan aman sesuai tata tertib pengawasan."
		if sheet.BAPNotes != nil && strings.TrimSpace(*sheet.BAPNotes) != "" {
			finalBAPNotes = strings.TrimSpace(*sheet.BAPNotes)
		}

		bapList = append(bapList, models.ExamBAPPrintItem{
			EventTitle:       sheet.EventTitle,
			SubjectName:      sheet.SubjectName,
			ExamDate:         sheet.ExamDate,
			AcademicYearName: sheet.AcademicYearName,
			SemesterName:     sheet.SemesterName,
			RoomName:         sheet.RoomName,
			RoomCode:         sheet.RoomCode,
			SessionName:      sheet.SessionName,
			SessionTime:      sheet.SessionTime,
			TotalRegistered:  totalReg,
			TotalPresent:     totalPresent,
			TotalAbsent:      totalAbsent,
			AbsentNames:      absentNames,
			ProctorName:      sheet.ProctorName,
			ProctorNIP:       sheet.ProctorNIP,
			BAPNotes:         finalBAPNotes,
			BAPSignedAt:      sheet.BAPSignedAt,
		})
	}

	return bapList, nil
}

func (r *ExamCenterRepository) GetTeacherProfileIDByUserID(ctx context.Context, userID string) (string, error) {
	var id string
	err := r.db.Pool.QueryRow(ctx, "SELECT id FROM teacher_profiles WHERE user_id = $1", userID).Scan(&id)
	if err != nil {
		return "", errors.New("profil guru tidak ditemukan")
	}
	return id, nil
}

func (r *ExamCenterRepository) GetStudentProfileIDByUserID(ctx context.Context, userID string) (string, error) {
	var id string
	err := r.db.Pool.QueryRow(ctx, "SELECT id FROM student_profiles WHERE user_id = $1", userID).Scan(&id)
	if err != nil {
		return "", errors.New("profil siswa tidak ditemukan")
	}
	return id, nil
}

func (r *ExamCenterRepository) IsTeacherAssignedProctor(ctx context.Context, scheduleRoomID string, teacherProfileID string) (bool, error) {
	query := `
		SELECT 1
		FROM exam_schedule_rooms
		WHERE id = $1 AND proctor_teacher_id = $2
		LIMIT 1;
	`
	var exists int
	err := r.db.Pool.QueryRow(ctx, query, scheduleRoomID, teacherProfileID).Scan(&exists)
	if err != nil {
		if errors.Is(err, database.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (r *ExamCenterRepository) IsTeacherAssignedProctorForAttempt(ctx context.Context, attemptID string, teacherProfileID string) (bool, error) {
	query := `
		SELECT 1
		FROM student_exam_attempts sea
		JOIN exam_schedule_rooms esr ON sea.schedule_id = esr.schedule_id AND sea.room_id = esr.room_id AND sea.session_id = esr.session_id
		WHERE sea.id = $1 AND esr.proctor_teacher_id = $2
		LIMIT 1;
	`
	var exists int
	err := r.db.Pool.QueryRow(ctx, query, attemptID, teacherProfileID).Scan(&exists)
	if err != nil {
		if errors.Is(err, database.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (r *ExamCenterRepository) IsTeacherScheduleOwner(ctx context.Context, scheduleID string, teacherProfileID string, userID string) (bool, error) {
	query := `
		SELECT 1
		FROM exam_schedules es
		JOIN question_banks qb ON es.bank_soal_id = qb.id
		WHERE es.id = $1
		  AND (qb.teacher_id = $2 OR qb.created_by_user_id = $3)
		LIMIT 1;
	`
	var exists int
	err := r.db.Pool.QueryRow(ctx, query, scheduleID, teacherProfileID, userID).Scan(&exists)
	if err != nil {
		if errors.Is(err, database.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (r *ExamCenterRepository) IsTeacherAttemptScheduleOwner(ctx context.Context, attemptID string, teacherProfileID string, userID string) (bool, error) {
	query := `
		SELECT 1
		FROM student_exam_attempts sea
		JOIN exam_schedules es ON sea.schedule_id = es.id
		JOIN question_banks qb ON es.bank_soal_id = qb.id
		WHERE sea.id = $1
		  AND (qb.teacher_id = $2 OR qb.created_by_user_id = $3)
		LIMIT 1;
	`
	var exists int
	err := r.db.Pool.QueryRow(ctx, query, attemptID, teacherProfileID, userID).Scan(&exists)
	if err != nil {
		if errors.Is(err, database.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// ============================================================================
// 10. PENILAIAN & KOREKSI UJIAN (EXAM GRADING & ESSAY CORRECTION)
// ============================================================================

func extractEssayAnswer(rawJSON []byte, questionID string) (answer string, score float64, feedback string, exists bool) {
	if len(rawJSON) == 0 {
		return "", 0, "", false
	}
	var data map[string]interface{}
	if err := json.Unmarshal(rawJSON, &data); err != nil {
		return "", 0, "", false
	}

	if answersRaw, ok := data["answers"].([]interface{}); ok {
		for _, a := range answersRaw {
			if aMap, ok := a.(map[string]interface{}); ok {
				qID, _ := aMap["question_id"].(string)
				if qID == questionID {
					ans, _ := aMap["student_answer"].(string)
					if ans == "" {
						ans, _ = aMap["answer"].(string)
					}
					sc, _ := aMap["score"].(float64)
					fb, _ := aMap["feedback"].(string)
					return ans, sc, fb, true
				}
			}
		}
	}

	if qObj, ok := data[questionID].(map[string]interface{}); ok {
		ans, _ := qObj["student_answer"].(string)
		if ans == "" {
			ans, _ = qObj["answer"].(string)
		}
		sc, _ := qObj["score"].(float64)
		fb, _ := qObj["feedback"].(string)
		return ans, sc, fb, true
	}

	return "", 0, "", false
}

// extractMCAnswers mengambil jawaban PG dari envelope "answers" maupun format lama per-butir.
func extractMCAnswers(rawJSON []byte) map[string]models.StudentAnswerEntry {
	result := make(map[string]models.StudentAnswerEntry)
	if len(rawJSON) == 0 {
		return result
	}

	var envelope struct {
		Answers []models.StudentAnswerEntry `json:"answers"`
	}
	if err := json.Unmarshal(rawJSON, &envelope); err == nil {
		for _, ans := range envelope.Answers {
			if ans.QuestionID != "" {
				result[ans.QuestionID] = ans
			}
		}
	}

	// Kompatibilitas dengan data lama: { "q1": { "selected_key": "B", ... } }.
	skipKeys := map[string]bool{
		"answers": true, "essay_graded": true, "essay_graded_at": true, "essay_graded_by": true,
		"last_synced_at": true, "current_question_index": true, "violation_count": true, "remaining_seconds": true,
	}
	var legacy map[string]json.RawMessage
	if err := json.Unmarshal(rawJSON, &legacy); err == nil {
		for qID, raw := range legacy {
			if skipKeys[qID] {
				continue
			}
			var alt struct {
				SelectedKey string `json:"selected_key"`
				Answer      string `json:"answer"`
				AnsweredAt  string `json:"answered_at"`
			}
			if json.Unmarshal(raw, &alt) != nil {
				continue
			}
			key := alt.SelectedKey
			if key == "" {
				key = alt.Answer
			}
			if key == "" {
				continue
			}
			result[qID] = models.StudentAnswerEntry{
				QuestionID: qID, SelectedKey: key, AnsweredAt: alt.AnsweredAt,
			}
		}
	}
	return result
}

// buildStudentMCQuestions menyusun butir PG untuk lembar jawaban guru.
// Urutan butir dan huruf opsi (A/B/C/...) selalu dipetakan ke bank soal agar konsisten
// saat guru membandingkan dengan bank soal, meskipun opsi diacak di layar siswa.
func (r *ExamCenterRepository) buildStudentMCQuestions(
	ctx context.Context, bankID, attemptID string, rawAnswers []byte,
	randomizeOptions bool,
) ([]models.StudentMCQuestionItem, error) {
	items := []models.StudentMCQuestionItem{}
	if bankID == "" {
		return items, nil
	}

	rows, err := r.db.Pool.Query(ctx, `
		SELECT id, prompt, options
		FROM questions
		WHERE bank_id = $1 AND type != 'essay'
		ORDER BY created_at ASC, id ASC
	`, bankID)
	if err != nil {
		return nil, fmt.Errorf("gagal memuat butir soal PG: %w", err)
	}
	defer rows.Close()

	type rawQ struct {
		ID      string
		Prompt  string
		Options []byte
	}
	var mcRows []rawQ
	for rows.Next() {
		var rq rawQ
		if err := rows.Scan(&rq.ID, &rq.Prompt, &rq.Options); err != nil {
			return nil, fmt.Errorf("scan butir soal PG: %w", err)
		}
		mcRows = append(mcRows, rq)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("baca butir soal PG: %w", err)
	}

	answers := extractMCAnswers(rawAnswers)
	for i, rq := range mcRows {
		var opts []models.QuestionOption
		if len(rq.Options) > 0 {
			_ = json.Unmarshal(rq.Options, &opts)
		}

		_, bankCorrectKey := getStandardOptions(opts)
		studentToBank := mapShuffledOptionsToBankKeys(attemptID, rq.ID, opts, randomizeOptions)

		item := models.StudentMCQuestionItem{
			Number:     i + 1,
			QuestionID: rq.ID,
			Prompt:     rq.Prompt,
			CorrectKey: bankCorrectKey,
		}
		if ans, ok := answers[rq.ID]; ok {
			selected := strings.ToUpper(strings.TrimSpace(ans.SelectedKey))
			if selected != "" {
				if mappedKey, okMap := studentToBank[selected]; okMap {
					selected = mappedKey
				}
			}
			item.SelectedKey = selected
			item.AnsweredAt = ans.AnsweredAt
			item.IsCorrect = bankCorrectKey != "" &&
				strings.EqualFold(selected, strings.TrimSpace(bankCorrectKey))
		}
		items = append(items, item)
	}
	return items, nil
}

func updateEssayAnswers(rawJSON []byte, scores []models.StudentEssayScoreInput, graderName string) ([]byte, error) {
	var data map[string]interface{}
	if len(rawJSON) > 0 {
		_ = json.Unmarshal(rawJSON, &data)
	}
	if data == nil {
		data = make(map[string]interface{})
	}

	scoreMap := make(map[string]models.StudentEssayScoreInput)
	for _, sc := range scores {
		scoreMap[sc.QuestionID] = sc
	}

	var updatedAnswers []map[string]interface{}
	foundIDs := make(map[string]bool)

	if answersRaw, ok := data["answers"].([]interface{}); ok {
		for _, a := range answersRaw {
			if aMap, ok := a.(map[string]interface{}); ok {
				qID, _ := aMap["question_id"].(string)
				if sc, exists := scoreMap[qID]; exists {
					aMap["score"] = sc.Score
					aMap["feedback"] = sc.Feedback
					foundIDs[qID] = true
				}
				updatedAnswers = append(updatedAnswers, aMap)
			}
		}
	}

	for qID, sc := range scoreMap {
		if !foundIDs[qID] {
			updatedAnswers = append(updatedAnswers, map[string]interface{}{
				"question_id":    qID,
				"question_type":  "essay",
				"student_answer": "",
				"score":          sc.Score,
				"feedback":       sc.Feedback,
			})
		}
	}

	data["answers"] = updatedAnswers
	data["essay_graded"] = true
	data["essay_graded_at"] = time.Now().Format(time.RFC3339)
	data["essay_graded_by"] = graderName

	return json.Marshal(data)
}

func (r *ExamCenterRepository) GetGradingStudents(ctx context.Context, scheduleID string, classID *string) (*models.ExamScheduleGradingResponse, error) {
	schedQuery := `
		SELECT es.id, es.event_id, ee.title, es.subject_id, sub.name, sub.code,
		       es.bank_soal_id, qb.title,
		       COALESCE((SELECT COUNT(*) FROM questions WHERE bank_id = es.bank_soal_id), 0),
		       es.exam_date, COALESCE(es.order_index, 1),
		       es.duration_minutes, es.min_duration_minutes,
		       es.passing_grade, COALESCE(qb.mc_weight, es.mc_weight, 100.0), COALESCE(qb.essay_weight, es.essay_weight, 0.0),
		       es.randomize_questions, es.randomize_options, es.allow_student_review,
		       es.status, es.instructions,
		       COALESCE(es.is_grades_recapitulated, false), es.grades_recapitulated_at,
		       COALESCE(u_recap.full_name, '')
		FROM exam_schedules es
		JOIN exam_events ee ON es.event_id = ee.id
		JOIN subjects sub ON es.subject_id = sub.id
		LEFT JOIN question_banks qb ON es.bank_soal_id = qb.id
		LEFT JOIN users u_recap ON es.recapitulated_by_user_id = u_recap.id
		WHERE es.id = $1
	`
	var sch models.ExamScheduleItem
	err := r.db.Pool.QueryRow(ctx, schedQuery, scheduleID).Scan(
		&sch.ID, &sch.EventID, &sch.EventTitle, &sch.SubjectID, &sch.SubjectName, &sch.SubjectCode,
		&sch.BankSoalID, &sch.BankSoalTitle, &sch.BankSoalTotalQuestions,
		&sch.ExamDate, &sch.OrderIndex,
		&sch.DurationMinutes, &sch.MinDurationMinutes,
		&sch.PassingGrade, &sch.MCWeight, &sch.EssayWeight,
		&sch.RandomizeQuestions, &sch.RandomizeOptions, &sch.AllowStudentReview,
		&sch.Status, &sch.Instructions,
		&sch.IsGradesRecapitulated, &sch.GradesRecapitulatedAt,
		&sch.RecapitulatedByUserName,
	)
	if err != nil {
		return nil, fmt.Errorf("jadwal ujian tidak ditemukan: %w", err)
	}

	var essayQuestionsCount int
	if sch.BankSoalID != nil {
		_ = r.db.Pool.QueryRow(ctx, "SELECT COUNT(*) FROM questions WHERE bank_id = $1 AND type = 'essay'", *sch.BankSoalID).Scan(&essayQuestionsCount)
	}
	sch.BankSoalEssayQuestions = essayQuestionsCount

	studentsQuery := `
		SELECT sea.id, sea.student_id, u.full_name, sp.student_number, u.username,
		       c.id, c.name, COALESCE(eea.seat_number, 0),
		       sea.attendance_status, sea.attempt_status,
		       sea.started_at, sea.finished_at,
		       sea.total_questions, sea.total_answered,
		       sea.mc_correct_count, sea.mc_score, sea.essay_score, sea.final_score,
		       sea.is_passed, sea.notes, sea.student_answers
		FROM student_exam_attempts sea
		JOIN student_profiles sp ON sea.student_id = sp.id
		JOIN users u ON sp.user_id = u.id
		JOIN class_students cs ON sp.id = cs.student_id AND cs.academic_status = 'active'
		JOIN classes c ON cs.class_id = c.id
		JOIN exam_schedules es ON sea.schedule_id = es.id
		LEFT JOIN exam_event_allocations eea ON es.event_id = eea.event_id AND sea.student_id = eea.student_id
		WHERE sea.schedule_id = $1
		  AND ($2 IS NULL OR $2 = '' OR c.id = $2)
		ORDER BY c.name ASC, COALESCE(eea.seat_number, 0) ASC, u.full_name ASC
	`
	rows, err := r.db.Pool.Query(ctx, studentsQuery, scheduleID, classID)
	if err != nil {
		return nil, fmt.Errorf("gagal memuat data siswa penilaian: %w", err)
	}
	defer rows.Close()

	var students []models.ExamScheduleGradingStudentItem
	summary := models.ExamGradingSummary{}
	var sumScore float64
	var gradedSubmittedCount int
	firstScore := true

	for rows.Next() {
		var item models.ExamScheduleGradingStudentItem
		var rawAnswers []byte
		if err := rows.Scan(
			&item.AttemptID, &item.StudentID, &item.StudentName, &item.StudentNISN, &item.StudentUsername,
			&item.ClassID, &item.ClassName, &item.SeatNumber,
			&item.AttendanceStatus, &item.AttemptStatus,
			&item.StartedAt, &item.FinishedAt,
			&item.TotalQuestions, &item.TotalAnswered,
			&item.MCCorrectCount, &item.MCScore, &item.EssayScore, &item.FinalScore,
			&item.IsPassed, &item.Notes, &rawAnswers,
		); err != nil {
			return nil, fmt.Errorf("scan data siswa penilaian: %w", err)
		}

		if essayQuestionsCount == 0 || sch.EssayWeight == 0 {
			item.EssayStatus = "no_essay"
		} else {
			isGraded := false
			if len(rawAnswers) > 0 {
				var ansMap map[string]interface{}
				if err := json.Unmarshal(rawAnswers, &ansMap); err == nil {
					if eg, ok := ansMap["essay_graded"].(bool); ok && eg {
						isGraded = true
					}
				}
			}
			if isGraded || item.EssayScore > 0 {
				item.EssayStatus = "graded"
			} else if item.AttemptStatus == "submitted" || item.AttemptStatus == "in_progress" {
				item.EssayStatus = "needs_grading"
			} else {
				item.EssayStatus = "not_submitted"
			}
		}

		summary.TotalStudents++
		switch item.AttemptStatus {
		case "submitted":
			summary.SubmittedCount++
			if item.IsPassed {
				summary.PassedCount++
			} else {
				summary.FailedCount++
			}
			sumScore += item.FinalScore
			gradedSubmittedCount++
			if firstScore || item.FinalScore > summary.HighestScore {
				summary.HighestScore = item.FinalScore
			}
			if firstScore || item.FinalScore < summary.LowestScore {
				summary.LowestScore = item.FinalScore
			}
			firstScore = false
		case "in_progress":
			summary.InProgressCount++
		default:
			summary.NotStartedCount++
		}

		if item.EssayStatus == "needs_grading" {
			summary.NeedsGradingCount++
		} else if item.EssayStatus == "graded" {
			summary.GradedCount++
		}

		students = append(students, item)
	}

	if gradedSubmittedCount > 0 {
		summary.AverageScore = math.Round((sumScore/float64(gradedSubmittedCount))*100) / 100
	}

	return &models.ExamScheduleGradingResponse{
		Schedule: sch,
		Summary:  summary,
		Students: students,
	}, nil
}

func (r *ExamCenterRepository) GetStudentEssayDetail(ctx context.Context, attemptID string) (*models.StudentEssayDetailResponse, error) {
	attemptQuery := `
		SELECT sea.id, sea.student_id, u.full_name, sp.student_number, c.name,
		       es.id, sub.name, qb.title, es.bank_soal_id,
		       COALESCE(es.randomize_questions, false), COALESCE(es.randomize_options, false),
		       es.passing_grade, COALESCE(qb.mc_weight, es.mc_weight, 100.0), COALESCE(qb.essay_weight, es.essay_weight, 0.0),
		       sea.mc_score, sea.essay_score, sea.final_score, sea.is_passed,
		       sea.attempt_status, sea.notes, sea.student_answers,
		       COALESCE(es.is_grades_recapitulated, false)
		FROM student_exam_attempts sea
		JOIN student_profiles sp ON sea.student_id = sp.id
		JOIN users u ON sp.user_id = u.id
		JOIN class_students cs ON sp.id = cs.student_id AND cs.academic_status = 'active'
		JOIN classes c ON cs.class_id = c.id
		JOIN exam_schedules es ON sea.schedule_id = es.id
		JOIN subjects sub ON es.subject_id = sub.id
		LEFT JOIN question_banks qb ON es.bank_soal_id = qb.id
		WHERE sea.id = $1
	`
	var res models.StudentEssayDetailResponse
	var bankSoalID *string
	var randomizeQuestions, randomizeOptions bool
	var rawAnswers []byte
	err := r.db.Pool.QueryRow(ctx, attemptQuery, attemptID).Scan(
		&res.AttemptID, &res.StudentID, &res.StudentName, &res.StudentNISN, &res.ClassName,
		&res.ScheduleID, &res.SubjectName, &res.BankSoalTitle, &bankSoalID,
		&randomizeQuestions, &randomizeOptions,
		&res.PassingGrade, &res.MCWeight, &res.EssayWeight,
		&res.MCScore, &res.EssayScore, &res.FinalScore, &res.IsPassed,
		&res.AttemptStatus, &res.Notes, &rawAnswers,
		&res.IsGradesRecapitulated,
	)
	if err != nil {
		return nil, fmt.Errorf("data pengerjaan siswa tidak ditemukan: %w", err)
	}

	if bankSoalID == nil || strings.TrimSpace(*bankSoalID) == "" {
		res.EssayStatus = "no_essay"
		res.Questions = []models.StudentEssayQuestionItem{}
		res.MCQuestions = []models.StudentMCQuestionItem{}
		return &res, nil
	}

	qQuery := `
		SELECT id, prompt, media_type, media_url, explanation
		FROM questions
		WHERE bank_id = $1 AND type = 'essay'
		ORDER BY created_at ASC, id ASC
	`
	qRows, err := r.db.Pool.Query(ctx, qQuery, *bankSoalID)
	if err != nil {
		return nil, fmt.Errorf("gagal memuat butir soal esai: %w", err)
	}
	defer qRows.Close()

	var questions []models.StudentEssayQuestionItem
	for qRows.Next() {
		var q models.StudentEssayQuestionItem
		if err := qRows.Scan(&q.QuestionID, &q.Prompt, &q.MediaType, &q.MediaURL, &q.Explanation); err != nil {
			return nil, fmt.Errorf("scan soal esai: %w", err)
		}
		q.MaxScore = 100.0

		ans, sc, fb, exists := extractEssayAnswer(rawAnswers, q.QuestionID)
		if exists {
			q.StudentAnswer = ans
			q.Score = sc
			q.Feedback = fb
		}
		questions = append(questions, q)
	}

	res.Questions = questions
	if len(questions) == 0 || res.EssayWeight == 0 {
		res.EssayStatus = "no_essay"
	} else {
		isGraded := false
		if len(rawAnswers) > 0 {
			var ansMap map[string]interface{}
			if err := json.Unmarshal(rawAnswers, &ansMap); err == nil {
				if eg, ok := ansMap["essay_graded"].(bool); ok && eg {
					isGraded = true
				}
				if tStr, ok := ansMap["essay_graded_at"].(string); ok {
					if tParsed, err := time.Parse(time.RFC3339, tStr); err == nil {
						res.EssayGradedAt = &tParsed
					}
				}
				if by, ok := ansMap["essay_graded_by"].(string); ok {
					res.EssayGradedBy = &by
				}
			}
		}
		if isGraded || res.EssayScore > 0 {
			res.EssayStatus = "graded"
		} else if res.AttemptStatus == "submitted" || res.AttemptStatus == "in_progress" {
			res.EssayStatus = "needs_grading"
		} else {
			res.EssayStatus = "not_submitted"
		}
	}

	res.MCQuestions, err = r.buildStudentMCQuestions(ctx, *bankSoalID, attemptID, rawAnswers, randomizeOptions)
	if err != nil {
		return nil, err
	}

	return &res, nil
}

func (r *ExamCenterRepository) SaveStudentEssayGrade(ctx context.Context, attemptID string, req models.SaveStudentEssayGradeRequest, graderName string) (*models.StudentEssayDetailResponse, error) {
	attemptQuery := `
		SELECT sea.mc_score, es.passing_grade,
		       COALESCE(qb.mc_weight, es.mc_weight, 100.0),
		       COALESCE(qb.essay_weight, es.essay_weight, 0.0),
		       sea.student_answers,
		       COALESCE(es.is_grades_recapitulated, false)
		FROM student_exam_attempts sea
		JOIN exam_schedules es ON sea.schedule_id = es.id
		LEFT JOIN question_banks qb ON es.bank_soal_id = qb.id
		WHERE sea.id = $1
	`
	var mcScore, passingGrade, mcWeight, essayWeight float64
	var rawAnswers []byte
	var isRecapitulated bool
	err := r.db.Pool.QueryRow(ctx, attemptQuery, attemptID).Scan(
		&mcScore, &passingGrade, &mcWeight, &essayWeight, &rawAnswers, &isRecapitulated,
	)
	if err != nil {
		return nil, fmt.Errorf("pengerjaan siswa tidak ditemukan: %w", err)
	}

	if isRecapitulated {
		return nil, fmt.Errorf("rekapitulasi nilai jadwal ujian ini telah resmi disahkan, nilai siswa tidak dapat diubah lagi")
	}

	var finalEssayScore float64
	if req.ManualEssayScore != nil {
		finalEssayScore = *req.ManualEssayScore
	} else if len(req.Scores) > 0 {
		var totalScore float64
		for _, sc := range req.Scores {
			totalScore += sc.Score
		}
		finalEssayScore = totalScore / float64(len(req.Scores))
	}
	if finalEssayScore < 0 {
		finalEssayScore = 0
	} else if finalEssayScore > 100 {
		finalEssayScore = 100
	}
	finalEssayScore = math.Round(finalEssayScore*100) / 100

	var calculatedFinalScore float64
	if mcWeight == 0 && essayWeight == 0 {
		calculatedFinalScore = mcScore
	} else {
		calculatedFinalScore = (mcScore * mcWeight / 100.0) + (finalEssayScore * essayWeight / 100.0)
	}
	if calculatedFinalScore > 100.0 {
		calculatedFinalScore = 100.0
	}
	calculatedFinalScore = math.Round(calculatedFinalScore*100) / 100
	isPassed := calculatedFinalScore >= passingGrade

	updatedJSON, err := updateEssayAnswers(rawAnswers, req.Scores, graderName)
	if err != nil {
		return nil, fmt.Errorf("gagal memproses payload jawaban siswa: %w", err)
	}

	updateQuery := `
		UPDATE student_exam_attempts
		SET essay_score = $1,
		    final_score = $2,
		    is_passed = $3,
		    student_answers = $4,
		    notes = COALESCE($5, notes),
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = $6
	`
	if _, err := r.db.Pool.Exec(ctx, updateQuery, finalEssayScore, calculatedFinalScore, isPassed, updatedJSON, req.Notes, attemptID); err != nil {
		return nil, fmt.Errorf("gagal menyimpan nilai koreksi esai: %w", err)
	}

	return r.GetStudentEssayDetail(ctx, attemptID)
}

// ============================================================================
// 11. MONITORING UJIAN ADMIN (COMMAND CENTER)
// ============================================================================

func (r *ExamCenterRepository) GetScheduleMonitoring(ctx context.Context, scheduleID, roomID, sessionID, status, search string) (*models.ExamScheduleMonitoringResponse, error) {
	_ = r.AutoCloseExpiredSchedulesAndRooms(ctx)

	// 1. Ambil detail jadwal
	schedQuery := `
		SELECT es.id, es.event_id, ee.title, es.subject_id, sub.name, sub.code,
		       es.bank_soal_id, qb.title,
		       COALESCE((SELECT COUNT(*) FROM questions WHERE bank_id = es.bank_soal_id), 0),
		       es.exam_date, COALESCE(es.order_index, 1),
		       es.duration_minutes, es.min_duration_minutes,
		       es.passing_grade, COALESCE(qb.mc_weight, es.mc_weight, 100.0), COALESCE(qb.essay_weight, es.essay_weight, 0.0),
		       es.randomize_questions, es.randomize_options, es.allow_student_review,
		       es.status, es.instructions,
		       COALESCE(es.is_grades_recapitulated, false), es.grades_recapitulated_at,
		       COALESCE(u_recap.full_name, '')
		FROM exam_schedules es
		JOIN exam_events ee ON es.event_id = ee.id
		JOIN subjects sub ON es.subject_id = sub.id
		LEFT JOIN question_banks qb ON es.bank_soal_id = qb.id
		LEFT JOIN users u_recap ON es.recapitulated_by_user_id = u_recap.id
		WHERE es.id = $1
	`
	var sch models.ExamScheduleItem
	err := r.db.Pool.QueryRow(ctx, schedQuery, scheduleID).Scan(
		&sch.ID, &sch.EventID, &sch.EventTitle, &sch.SubjectID, &sch.SubjectName, &sch.SubjectCode,
		&sch.BankSoalID, &sch.BankSoalTitle, &sch.BankSoalTotalQuestions,
		&sch.ExamDate, &sch.OrderIndex,
		&sch.DurationMinutes, &sch.MinDurationMinutes,
		&sch.PassingGrade, &sch.MCWeight, &sch.EssayWeight,
		&sch.RandomizeQuestions, &sch.RandomizeOptions, &sch.AllowStudentReview,
		&sch.Status, &sch.Instructions,
		&sch.IsGradesRecapitulated, &sch.GradesRecapitulatedAt,
		&sch.RecapitulatedByUserName,
	)
	if err != nil {
		return nil, fmt.Errorf("jadwal ujian tidak ditemukan: %w", err)
	}

	// 2. Ambil seluruh ruangan untuk jadwal ini
	rooms, err := r.ListScheduleRooms(ctx, scheduleID)
	if err != nil {
		return nil, fmt.Errorf("gagal memuat ruangan jadwal ujian: %w", err)
	}

	// 3. Query peserta pengerjaan realtime (student_exam_attempts)
	baseQuery := `
		SELECT sea.id, sea.student_id, u.full_name AS student_name,
		       sp.student_number AS student_nisn, COALESCE(c.name, '-') AS student_class, u.username AS student_username,
		       sea.room_id, COALESCE(rm.name, '-'), COALESCE(rm.room_code, '-'),
		       sea.session_id, COALESCE(ses.name, '-'), COALESCE(ses.session_code, '-'),
		       COALESCE(eea.seat_number, 0) AS seat_number,
		       sea.attendance_status, sea.attempt_status,
		       sea.started_at, sea.finished_at, sea.remaining_seconds,
		       sea.total_answered, sea.total_questions,
		       sea.mc_correct_count, sea.mc_score, sea.essay_score,
		       sea.raw_score, sea.final_score, sea.is_passed,
		       sea.ip_address, sea.notes,
		       CAST(COALESCE(json_extract(sea.student_answers, '$.violation_count'), 0) AS INTEGER) AS violation_count
		FROM student_exam_attempts sea
		JOIN student_profiles sp ON sea.student_id = sp.id
		JOIN users u ON sp.user_id = u.id
		LEFT JOIN class_students cs ON sp.id = cs.student_id AND cs.academic_status = 'active'
		LEFT JOIN classes c ON cs.class_id = c.id
		JOIN exam_schedules es ON sea.schedule_id = es.id
		LEFT JOIN exam_event_allocations eea ON es.event_id = eea.event_id AND sea.student_id = eea.student_id
		LEFT JOIN exam_rooms rm ON sea.room_id = rm.id
		LEFT JOIN exam_sessions ses ON sea.session_id = ses.id
		WHERE sea.schedule_id = $1
	`

	var args []interface{}
	args = append(args, scheduleID)
	argIdx := 2

	if strings.TrimSpace(roomID) != "" {
		baseQuery += fmt.Sprintf(" AND sea.room_id = $%d", argIdx)
		args = append(args, strings.TrimSpace(roomID))
		argIdx++
	}

	if strings.TrimSpace(sessionID) != "" {
		baseQuery += fmt.Sprintf(" AND sea.session_id = $%d", argIdx)
		args = append(args, strings.TrimSpace(sessionID))
		argIdx++
	}

	if strings.TrimSpace(status) != "" && status != "all" {
		baseQuery += fmt.Sprintf(" AND sea.attempt_status = $%d", argIdx)
		args = append(args, strings.TrimSpace(status))
		argIdx++
	}

	if strings.TrimSpace(search) != "" {
		searchPattern := "%" + strings.TrimSpace(search) + "%"
		baseQuery += fmt.Sprintf(" AND (u.full_name LIKE $%d OR u.username LIKE $%d OR sp.student_number LIKE $%d OR c.name LIKE $%d)", argIdx, argIdx, argIdx, argIdx)
		args = append(args, searchPattern)
		argIdx++
	}

	baseQuery += " ORDER BY COALESCE(rm.room_code, ''), COALESCE(eea.seat_number, 0) ASC, u.full_name ASC"

	rows, err := r.db.Pool.Query(ctx, baseQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("gagal memuat data peserta monitoring: %w", err)
	}
	defer rows.Close()

	var students []models.StudentProctorMonitorItem
	for rows.Next() {
		var st models.StudentProctorMonitorItem
		var rID, sID *string
		if err := rows.Scan(
			&st.AttemptID, &st.StudentID, &st.StudentName,
			&st.StudentNISN, &st.StudentClass, &st.StudentUsername,
			&rID, &st.RoomName, &st.RoomCode,
			&sID, &st.SessionName, &st.SessionCode,
			&st.SeatNumber,
			&st.AttendanceStatus, &st.AttemptStatus,
			&st.StartedAt, &st.FinishedAt, &st.RemainingSeconds,
			&st.TotalAnswered, &st.TotalQuestions,
			&st.MCCorrectCount, &st.MCScore, &st.EssayScore,
			&st.RawScore, &st.FinalScore, &st.IsPassed,
			&st.IPAddress, &st.Notes, &st.ViolationCount,
		); err != nil {
			return nil, fmt.Errorf("scan student monitoring item: %w", err)
		}
		st.RoomID = rID
		st.SessionID = sID
		students = append(students, st)
	}

	// 4. Hitung ringkasan statistik agregat dari seluruh ruangan jadwal ini
	summary := models.ExamMonitoringSummary{
		TotalRooms: len(rooms),
	}

	for _, rm := range rooms {
		summary.TotalAllocated += rm.TotalAllocated
		summary.PresentCount += rm.PresentCount
		summary.AbsentCount += rm.AbsentCount
		summary.InProgressCount += rm.InProgressCount
		summary.SubmittedCount += rm.SubmittedCount
	}
	summary.NotStartedCount = summary.TotalAllocated - (summary.InProgressCount + summary.SubmittedCount)
	if summary.NotStartedCount < 0 {
		summary.NotStartedCount = 0
	}

	for _, st := range students {
		if st.AttemptStatus == "locked_disconnect" {
			summary.DisconnectCount++
		}
	}

	return &models.ExamScheduleMonitoringResponse{
		Schedule: sch,
		Rooms:    rooms,
		Summary:  summary,
		Students: students,
	}, nil
}

func (r *ExamCenterRepository) ReleaseAllScheduleTokens(ctx context.Context, scheduleID string) ([]models.ExamScheduleRoomItem, error) {
	// Proteksi Read-Only: Jangan izinkan rilis token massal jika jadwal telah selesai
	var schedStatus string
	if err := r.db.Pool.QueryRow(ctx, "SELECT status FROM exam_schedules WHERE id = $1", scheduleID).Scan(&schedStatus); err != nil {
		return nil, errors.New("jadwal ujian tidak ditemukan")
	}
	if schedStatus == "completed" {
		return nil, errors.New("jadwal ujian ini telah selesai (Read-Only). Rilis token tidak diizinkan")
	}

	query := `
		UPDATE exam_schedule_rooms
		SET room_token = upper(substr(hex(randomblob(4)), 1, 6)),
		    is_token_released = true,
		    token_released_at = CURRENT_TIMESTAMP,
		    room_status = 'in_progress',
		    updated_at = CURRENT_TIMESTAMP
		WHERE schedule_id = $1 AND room_status != 'completed'
	`
	if _, err := r.db.Pool.Exec(ctx, query, scheduleID); err != nil {
		return nil, fmt.Errorf("release all schedule tokens: %w", err)
	}

	// Update status jadwal & event menjadi ongoing
	_, _ = r.db.Pool.Exec(ctx, "UPDATE exam_schedules SET status = 'ongoing', updated_at = CURRENT_TIMESTAMP WHERE id = $1 AND status IN ('ready', 'scheduled')", scheduleID)
	_, _ = r.db.Pool.Exec(ctx, "UPDATE exam_events SET status = 'ongoing', updated_at = CURRENT_TIMESTAMP WHERE id = (SELECT event_id FROM exam_schedules WHERE id = $1) AND status = 'ready'", scheduleID)

	return r.ListScheduleRooms(ctx, scheduleID)
}

func (r *ExamCenterRepository) ReleaseAllEventTokens(ctx context.Context, eventID string) ([]models.ExamScheduleRoomItem, error) {
	query := `
		UPDATE exam_schedule_rooms
		SET room_token = upper(substr(hex(randomblob(4)), 1, 6)),
		    is_token_released = true,
		    token_released_at = CURRENT_TIMESTAMP,
		    room_status = 'in_progress',
		    updated_at = CURRENT_TIMESTAMP
		WHERE schedule_id IN (SELECT id FROM exam_schedules WHERE event_id = $1)
	`
	if _, err := r.db.Pool.Exec(ctx, query, eventID); err != nil {
		return nil, fmt.Errorf("release all event tokens: %w", err)
	}

	// Update seluruh jadwal event ini & event itu sendiri menjadi ongoing
	_, _ = r.db.Pool.Exec(ctx, "UPDATE exam_schedules SET status = 'ongoing', updated_at = CURRENT_TIMESTAMP WHERE event_id = $1 AND status IN ('ready', 'scheduled')", eventID)
	_, _ = r.db.Pool.Exec(ctx, "UPDATE exam_events SET status = 'ongoing', updated_at = CURRENT_TIMESTAMP WHERE id = $1 AND status = 'ready'", eventID)

	return r.ListEventScheduleRooms(ctx, eventID)
}

func (r *ExamCenterRepository) GetEventMonitoring(ctx context.Context, eventID, roomID, sessionID, status, search string) (*models.ExamScheduleMonitoringResponse, error) {
	_ = r.AutoCloseExpiredSchedulesAndRooms(ctx)

	// 1. Ambil detail event
	var eventTitle string
	err := r.db.Pool.QueryRow(ctx, "SELECT title FROM exam_events WHERE id = $1", eventID).Scan(&eventTitle)
	if err != nil {
		return nil, fmt.Errorf("event ujian tidak ditemukan: %w", err)
	}

	// 2. Ambil seluruh ruangan untuk event ini (melintasi seluruh jadwal di event ini)
	roomsQuery := `
		SELECT esr.id, esr.schedule_id, es.exam_date, sub.name AS subject_name,
		       esr.room_id, r.name AS room_name, r.room_code,
		       esr.session_id, s.name AS session_name, s.session_code,
		       s.start_time, s.end_time,
		       esr.proctor_teacher_id, u.full_name AS proctor_name, COALESCE(tp.employee_number, '-'),
		       esr.room_token, esr.is_token_released, esr.token_released_at,
		       CASE WHEN es.status = 'completed' THEN 'completed' ELSE esr.room_status END AS room_status,
		       esr.bap_notes, esr.bap_signed_at,
		       es.status AS schedule_status,
		       (SELECT COUNT(*) FROM student_exam_attempts WHERE schedule_id = esr.schedule_id AND room_id = esr.room_id AND session_id = esr.session_id) AS total_allocated,
		       (SELECT COUNT(*) FROM student_exam_attempts WHERE schedule_id = esr.schedule_id AND room_id = esr.room_id AND session_id = esr.session_id AND attendance_status = 'present') AS present_count,
		       (SELECT COUNT(*) FROM student_exam_attempts WHERE schedule_id = esr.schedule_id AND room_id = esr.room_id AND session_id = esr.session_id AND attendance_status = 'absent') AS absent_count,
		       (SELECT COUNT(*) FROM student_exam_attempts WHERE schedule_id = esr.schedule_id AND room_id = esr.room_id AND session_id = esr.session_id AND attempt_status = 'in_progress') AS in_progress_count,
		       (SELECT COUNT(*) FROM student_exam_attempts WHERE schedule_id = esr.schedule_id AND room_id = esr.room_id AND session_id = esr.session_id AND attempt_status = 'submitted') AS submitted_count
		FROM exam_schedule_rooms esr
		JOIN exam_schedules es ON esr.schedule_id = es.id
		JOIN subjects sub ON es.subject_id = sub.id
		JOIN exam_rooms r ON esr.room_id = r.id
		JOIN exam_sessions s ON esr.session_id = s.id
		LEFT JOIN teacher_profiles tp ON esr.proctor_teacher_id = tp.id
		LEFT JOIN users u ON tp.user_id = u.id
		WHERE es.event_id = $1
		  AND (
		      esr.room_status != 'standby'
		      OR esr.is_token_released = true
		      OR esr.proctor_teacher_id IS NOT NULL
		      OR (SELECT COUNT(*) FROM student_exam_attempts sea_chk WHERE sea_chk.schedule_id = esr.schedule_id AND sea_chk.room_id = esr.room_id AND sea_chk.session_id = esr.session_id) > 0
		      OR EXISTS (
		          SELECT 1 FROM exam_event_allocations eea
		          JOIN class_students cs ON eea.student_id = cs.student_id AND cs.academic_status = 'active'
		          JOIN exam_schedule_classes esc ON esc.schedule_id = esr.schedule_id AND cs.class_id = esc.class_id
		          WHERE eea.event_id = es.event_id
		            AND eea.room_id = esr.room_id
		            AND eea.session_id = esr.session_id
		      )
		  )
		ORDER BY r.room_code ASC, s.start_time ASC
	`
	roomRows, err := r.db.Pool.Query(ctx, roomsQuery, eventID)
	if err != nil {
		return nil, fmt.Errorf("gagal memuat ruangan event ujian: %w", err)
	}
	defer roomRows.Close()

	var rooms []models.ExamScheduleRoomItem
	for roomRows.Next() {
		var item models.ExamScheduleRoomItem
		var procID, procName, procNIP *string
		if err := roomRows.Scan(
			&item.ID, &item.ScheduleID, &item.ScheduleDate, &item.SubjectName,
			&item.RoomID, &item.RoomName, &item.RoomCode,
			&item.SessionID, &item.SessionName, &item.SessionCode,
			&item.StartTime, &item.EndTime,
			&procID, &procName, &procNIP,
			&item.RoomToken, &item.IsTokenReleased, &item.TokenReleasedAt,
			&item.RoomStatus, &item.BAPNotes, &item.BAPSignedAt,
			&item.ScheduleStatus,
			&item.TotalAllocated, &item.PresentCount, &item.AbsentCount,
			&item.InProgressCount, &item.SubmittedCount,
		); err != nil {
			return nil, fmt.Errorf("scan event room: %w", err)
		}
		item.ProctorTeacherID = procID
		item.ProctorName = procName
		item.ProctorNIP = procNIP
		rooms = append(rooms, item)
	}

	// 3. Query peserta pengerjaan realtime (student_exam_attempts) melintasi seluruh jadwal event ini
	baseQuery := `
		SELECT sea.id, sea.student_id, u.full_name AS student_name,
		       sp.student_number AS student_nisn, COALESCE(c.name, '-') AS student_class, u.username AS student_username,
		       sea.room_id, COALESCE(rm.name, '-'), COALESCE(rm.room_code, '-'),
		       sea.session_id, COALESCE(ses.name, '-'), COALESCE(ses.session_code, '-'),
		       COALESCE(eea.seat_number, 0) AS seat_number,
		       sea.attendance_status, sea.attempt_status,
		       sea.started_at, sea.finished_at, sea.remaining_seconds,
		       sea.total_answered, sea.total_questions,
		       sea.mc_correct_count, sea.mc_score, sea.essay_score,
		       sea.raw_score, sea.final_score, sea.is_passed,
		       sea.ip_address, sea.notes
		FROM student_exam_attempts sea
		JOIN student_profiles sp ON sea.student_id = sp.id
		JOIN users u ON sp.user_id = u.id
		LEFT JOIN class_students cs ON sp.id = cs.student_id AND cs.academic_status = 'active'
		LEFT JOIN classes c ON cs.class_id = c.id
		JOIN exam_schedules es ON sea.schedule_id = es.id
		LEFT JOIN exam_event_allocations eea ON es.event_id = eea.event_id AND sea.student_id = eea.student_id
		LEFT JOIN exam_rooms rm ON sea.room_id = rm.id
		LEFT JOIN exam_sessions ses ON sea.session_id = ses.id
		WHERE es.event_id = $1
	`
	var args []interface{}
	args = append(args, eventID)
	argIdx := 2

	if strings.TrimSpace(roomID) != "" {
		baseQuery += fmt.Sprintf(" AND sea.room_id = $%d", argIdx)
		args = append(args, strings.TrimSpace(roomID))
		argIdx++
	}

	if strings.TrimSpace(sessionID) != "" {
		baseQuery += fmt.Sprintf(" AND sea.session_id = $%d", argIdx)
		args = append(args, strings.TrimSpace(sessionID))
		argIdx++
	}

	if strings.TrimSpace(status) != "" && status != "all" {
		baseQuery += fmt.Sprintf(" AND sea.attempt_status = $%d", argIdx)
		args = append(args, strings.TrimSpace(status))
		argIdx++
	}

	if strings.TrimSpace(search) != "" {
		searchPattern := "%" + strings.TrimSpace(search) + "%"
		baseQuery += fmt.Sprintf(" AND (u.full_name LIKE $%d OR u.username LIKE $%d OR sp.student_number LIKE $%d OR c.name LIKE $%d)", argIdx, argIdx, argIdx, argIdx)
		args = append(args, searchPattern)
		argIdx++
	}

	baseQuery += " ORDER BY COALESCE(rm.room_code, ''), COALESCE(eea.seat_number, 0) ASC, u.full_name ASC"

	rows, err := r.db.Pool.Query(ctx, baseQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("gagal memuat data peserta monitoring event: %w", err)
	}
	defer rows.Close()

	var students []models.StudentProctorMonitorItem
	for rows.Next() {
		var st models.StudentProctorMonitorItem
		var rID, sID *string
		if err := rows.Scan(
			&st.AttemptID, &st.StudentID, &st.StudentName,
			&st.StudentNISN, &st.StudentClass, &st.StudentUsername,
			&rID, &st.RoomName, &st.RoomCode,
			&sID, &st.SessionName, &st.SessionCode,
			&st.SeatNumber,
			&st.AttendanceStatus, &st.AttemptStatus,
			&st.StartedAt, &st.FinishedAt, &st.RemainingSeconds,
			&st.TotalAnswered, &st.TotalQuestions,
			&st.MCCorrectCount, &st.MCScore, &st.EssayScore,
			&st.RawScore, &st.FinalScore, &st.IsPassed,
			&st.IPAddress, &st.Notes,
		); err != nil {
			return nil, fmt.Errorf("scan event student monitoring item: %w", err)
		}
		st.RoomID = rID
		st.SessionID = sID
		students = append(students, st)
	}

	summary := models.ExamMonitoringSummary{
		TotalRooms: len(rooms),
	}

	for _, rm := range rooms {
		summary.TotalAllocated += rm.TotalAllocated
		summary.PresentCount += rm.PresentCount
		summary.AbsentCount += rm.AbsentCount
		summary.InProgressCount += rm.InProgressCount
		summary.SubmittedCount += rm.SubmittedCount
	}
	summary.NotStartedCount = summary.TotalAllocated - (summary.InProgressCount + summary.SubmittedCount)
	if summary.NotStartedCount < 0 {
		summary.NotStartedCount = 0
	}

	for _, st := range students {
		if st.AttemptStatus == "locked_disconnect" {
			summary.DisconnectCount++
		}
	}

	return &models.ExamScheduleMonitoringResponse{
		Schedule: models.ExamScheduleItem{
			EventID:    eventID,
			EventTitle: eventTitle,
		},
		Rooms:    rooms,
		Summary:  summary,
		Students: students,
	}, nil
}

var standardOptionKeys = []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J"}

type indexedQuestionOption struct {
	bankKey string
	opt     models.QuestionOption
}

func filterValidOptions(opts []models.QuestionOption) []models.QuestionOption {
	var cleanOpts []models.QuestionOption
	for _, o := range opts {
		if strings.TrimSpace(o.Text) != "" || strings.TrimSpace(o.ImageURL) != "" {
			cleanOpts = append(cleanOpts, o)
		}
	}
	if len(cleanOpts) == 0 {
		return opts
	}
	return cleanOpts
}

func optionKeyForIndex(idx int, fallback string) string {
	if idx < len(standardOptionKeys) {
		return standardOptionKeys[idx]
	}
	return fallback
}

func shuffleIndexedOptions(attemptID, questionID string, opts []models.QuestionOption) []indexedQuestionOption {
	cleanOpts := filterValidOptions(opts)
	indexed := make([]indexedQuestionOption, len(cleanOpts))
	for i, o := range cleanOpts {
		indexed[i] = indexedQuestionOption{
			bankKey: optionKeyForIndex(i, o.Key),
			opt:     o,
		}
	}
	if len(indexed) <= 1 {
		return indexed
	}

	seed := crc32.ChecksumIEEE([]byte(attemptID + ":" + questionID))
	rnd := rand.New(rand.NewSource(int64(seed)))
	rnd.Shuffle(len(indexed), func(i, j int) {
		indexed[i], indexed[j] = indexed[j], indexed[i]
	})
	return indexed
}

// mapShuffledOptionsToBankKeys maps student-facing option keys (A/B/C/...) back to Bank Soal's original option letters.
func mapShuffledOptionsToBankKeys(attemptID, questionID string, opts []models.QuestionOption, randomizeOptions bool) map[string]string {
	mapping := make(map[string]string)
	if !randomizeOptions {
		cleanOpts := filterValidOptions(opts)
		for k, o := range cleanOpts {
			key := optionKeyForIndex(k, o.Key)
			mapping[strings.ToUpper(strings.TrimSpace(key))] = key
		}
		return mapping
	}

	shuffled := shuffleIndexedOptions(attemptID, questionID, opts)
	for k, entry := range shuffled {
		studentKey := optionKeyForIndex(k, entry.opt.Key)
		mapping[strings.ToUpper(strings.TrimSpace(studentKey))] = entry.bankKey
	}
	return mapping
}

func shuffleOptionsDeterministically(attemptID, questionID string, opts []models.QuestionOption) ([]models.StudentExamOptionItem, string) {
	shuffled := shuffleIndexedOptions(attemptID, questionID, opts)

	var result []models.StudentExamOptionItem
	var correctKey string
	for k, entry := range shuffled {
		assignedKey := optionKeyForIndex(k, entry.opt.Key)
		result = append(result, models.StudentExamOptionItem{
			Key:      assignedKey,
			Text:     strings.TrimSpace(entry.opt.Text),
			ImageURL: entry.opt.ImageURL,
		})
		if entry.opt.IsCorrect && correctKey == "" {
			correctKey = assignedKey
		}
	}

	return result, correctKey
}

func getStandardOptions(opts []models.QuestionOption) ([]models.StudentExamOptionItem, string) {
	cleanOpts := filterValidOptions(opts)

	var result []models.StudentExamOptionItem
	var correctKey string
	for k, o := range cleanOpts {
		assignedKey := optionKeyForIndex(k, o.Key)
		result = append(result, models.StudentExamOptionItem{
			Key:      assignedKey,
			Text:     strings.TrimSpace(o.Text),
			ImageURL: o.ImageURL,
		})
		if o.IsCorrect && correctKey == "" {
			correctKey = assignedKey
		}
	}
	return result, correctKey
}

// ============================================================================
// 12. LEMBAR PENGERJAAN UJIAN SISWA (STUDENT CBT EXAM WORKSPACE)
// ============================================================================

func parseSQLiteTime(s *string) *time.Time {
	if s == nil || strings.TrimSpace(*s) == "" {
		return nil
	}
	val := strings.TrimSpace(*s)
	formats := []string{
		"2006-01-02 15:04:05",
		time.RFC3339,
		"2006-01-02T15:04:05Z",
		"2006-01-02T15:04:05",
		"2006-01-02",
	}
	for _, f := range formats {
		if t, err := time.ParseInLocation(f, val, time.Local); err == nil {
			return &t
		}
	}
	return nil
}

func (r *ExamCenterRepository) GetStudentExamSheet(ctx context.Context, attemptID, studentID string) (*models.StudentExamSheetResponse, error) {
	baseQuery := `
		SELECT sea.id, sea.schedule_id, ee.title AS event_title, sub.name AS subject_name,
		       COALESCE(c.name, '-') AS class_name, u.full_name AS student_name,
		       sp.student_number AS student_nisn, COALESCE(eea.seat_number, 0) AS seat_number,
		       COALESCE(rm.name, '-') AS room_name, COALESCE(s.name, '-') AS session_name,
		       es.duration_minutes, es.min_duration_minutes,
		       sea.started_at, s.end_time, es.exam_date,
		       es.instructions, es.randomize_questions, es.randomize_options,
		       es.bank_soal_id, sea.attempt_status, sea.student_answers, sea.sync_version
		FROM student_exam_attempts sea
		JOIN exam_schedules es ON sea.schedule_id = es.id
		JOIN exam_events ee ON es.event_id = ee.id
		JOIN subjects sub ON es.subject_id = sub.id
		JOIN student_profiles sp ON sea.student_id = sp.id
		JOIN users u ON sp.user_id = u.id
		LEFT JOIN exam_rooms rm ON sea.room_id = rm.id
		LEFT JOIN exam_sessions s ON sea.session_id = s.id
		LEFT JOIN exam_event_allocations eea ON eea.event_id = es.event_id AND eea.student_id = sea.student_id
		LEFT JOIN class_students cs ON sp.id = cs.student_id AND cs.academic_status = 'active'
		LEFT JOIN classes c ON cs.class_id = c.id
		WHERE sea.id = $1
	`
	var args []interface{}
	args = append(args, attemptID)
	if studentID != "" {
		baseQuery += " AND sea.student_id = $2"
		args = append(args, studentID)
	}

	var resp models.StudentExamSheetResponse
	var startedAtStr *string
	var sessionEndTime, examDateStr, attemptStatus string
	var instructions *string
	var randomizeQuestions, randomizeOptions bool
	var bankSoalID *string
	var rawAnswers []byte

	err := r.db.Pool.QueryRow(ctx, baseQuery, args...).Scan(
		&resp.AttemptID, &resp.ScheduleID, &resp.EventTitle, &resp.SubjectName,
		&resp.ClassName, &resp.StudentName, &resp.StudentNISN, &resp.SeatNumber,
		&resp.RoomName, &resp.SessionName, &resp.DurationMinutes, &resp.MinDurationMinutes,
		&startedAtStr, &sessionEndTime, &examDateStr,
		&instructions, &randomizeQuestions, &randomizeOptions,
		&bankSoalID, &attemptStatus, &rawAnswers, &resp.SyncVersion,
	)
	if err != nil {
		if errors.Is(err, database.ErrNoRows) {
			return nil, errors.New("sesi pengerjaan ujian tidak ditemukan atau bukan milik Anda")
		}
		return nil, fmt.Errorf("ambil lembar ujian: %w", err)
	}

	startedAtTime := parseSQLiteTime(startedAtStr)

	if attemptStatus == "submitted" {
		return nil, errors.New("ujian ini sudah diselesaikan dan dikirimkan")
	}
	if attemptStatus == "disqualified" {
		return nil, errors.New("akses ujian Anda telah didiskualifikasi oleh pengawas")
	}
	if attemptStatus == "terminated" {
		return nil, errors.New("sesi ujian Anda telah ditutup oleh pengawas")
	}

	now := time.Now()
	if startedAtTime == nil {
		startedAtTime = &now
		_, _ = r.db.Pool.Exec(ctx, `
			UPDATE student_exam_attempts
			SET started_at = CURRENT_TIMESTAMP,
			    attempt_status = 'in_progress',
			    attendance_status = 'present',
			    updated_at = CURRENT_TIMESTAMP
			WHERE id = $1
		`, attemptID)
	}
	formattedStartedAt := startedAtTime.Format(time.RFC3339)
	resp.StartedAt = &formattedStartedAt
	resp.AttemptStatus = attemptStatus
	resp.Instructions = instructions

	// Opsi A: Batas Keras Sesi (Hard Ceiling)
	nominalDeadline := startedAtTime.Add(time.Duration(resp.DurationMinutes) * time.Minute)
	effectiveDeadline := nominalDeadline

	sEnd := strings.TrimSpace(sessionEndTime)
	if len(sEnd) == 5 {
		sEnd += ":00"
	}
	sessionEndTarget, errParse := time.ParseInLocation("2006-01-02 15:04:05", examDateStr+" "+sEnd, time.Local)
	if errParse == nil && sessionEndTarget.Before(nominalDeadline) {
		effectiveDeadline = sessionEndTarget
	}

	resp.DeadlineAt = effectiveDeadline.Format(time.RFC3339)
	remSec := int(effectiveDeadline.Sub(now).Seconds())
	if remSec < 0 {
		remSec = 0
	}
	resp.RemainingSeconds = remSec

	_, _ = r.db.Pool.Exec(ctx, "UPDATE student_exam_attempts SET remaining_seconds = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2", remSec, attemptID)

	// Muat butir-butir soal
	resp.Questions = []models.StudentExamQuestionItem{}
	if bankSoalID != nil && *bankSoalID != "" {
		qQuery := `
			SELECT id, type, prompt, media_type, media_url, options
			FROM questions
			WHERE bank_id = $1
			ORDER BY created_at ASC, id ASC
		`
		qRows, err := r.db.Pool.Query(ctx, qQuery, *bankSoalID)
		if err != nil {
			return nil, fmt.Errorf("gagal memuat soal ujian: %w", err)
		}
		defer qRows.Close()

		type rawQ struct {
			ID        string
			Type      string
			Prompt    string
			MediaType string
			MediaURL  *string
			Options   []byte
		}
		var mcQuestions []rawQ
		var essayQuestions []rawQ

		for qRows.Next() {
			var rq rawQ
			if err := qRows.Scan(&rq.ID, &rq.Type, &rq.Prompt, &rq.MediaType, &rq.MediaURL, &rq.Options); err != nil {
				return nil, fmt.Errorf("scan butir soal: %w", err)
			}
			if rq.Type == "essay" {
				essayQuestions = append(essayQuestions, rq)
			} else {
				mcQuestions = append(mcQuestions, rq)
			}
		}

		if randomizeQuestions {
			if len(mcQuestions) > 1 {
				mcSeed := crc32.ChecksumIEEE([]byte(attemptID + ":mc"))
				mcRnd := rand.New(rand.NewSource(int64(mcSeed)))
				mcRnd.Shuffle(len(mcQuestions), func(i, j int) {
					mcQuestions[i], mcQuestions[j] = mcQuestions[j], mcQuestions[i]
				})
			}
			if len(essayQuestions) > 1 {
				essaySeed := crc32.ChecksumIEEE([]byte(attemptID + ":essay"))
				essayRnd := rand.New(rand.NewSource(int64(essaySeed)))
				essayRnd.Shuffle(len(essayQuestions), func(i, j int) {
					essayQuestions[i], essayQuestions[j] = essayQuestions[j], essayQuestions[i]
				})
			}
		}

		orderedQuestions := append(mcQuestions, essayQuestions...)

		for i, rq := range orderedQuestions {
			qItem := models.StudentExamQuestionItem{
				ID:        rq.ID,
				Number:    i + 1,
				Type:      rq.Type,
				Prompt:    rq.Prompt,
				MediaType: rq.MediaType,
				MediaURL:  rq.MediaURL,
				Options:   []models.StudentExamOptionItem{},
			}

			if len(rq.Options) > 0 {
				var dbOptions []models.QuestionOption
				if err := json.Unmarshal(rq.Options, &dbOptions); err == nil {
					if randomizeOptions && rq.Type == "multiple_choice" {
						shuffledOpts, _ := shuffleOptionsDeterministically(attemptID, rq.ID, dbOptions)
						qItem.Options = shuffledOpts
					} else {
						stdOpts, _ := getStandardOptions(dbOptions)
						qItem.Options = stdOpts
					}
				}
			}

			resp.Questions = append(resp.Questions, qItem)
		}
	}

	// Restore jawaban tersimpan dan hitungan pelanggaran sebelumnya jika ada
	resp.SavedAnswers = []models.StudentAnswerEntry{}
	if len(rawAnswers) > 0 {
		var rawMap map[string]interface{}
		if err := json.Unmarshal(rawAnswers, &rawMap); err == nil {
			if ansRaw, ok := rawMap["answers"]; ok {
				ansBytes, _ := json.Marshal(ansRaw)
				_ = json.Unmarshal(ansBytes, &resp.SavedAnswers)
			}
			if vc, ok := rawMap["violation_count"].(float64); ok && vc > 0 {
				resp.ViolationCount = int(vc)
			}
		}
	}
	if resp.SavedAnswers == nil {
		resp.SavedAnswers = []models.StudentAnswerEntry{}
	}

	return &resp, nil
}

func (r *ExamCenterRepository) SyncStudentAnswersBatch(ctx context.Context, attemptID, studentID string, req models.SyncStudentAnswersRequest) (*models.SyncStudentAnswersResponse, error) {
	checkQuery := `
		SELECT sea.attempt_status, sea.remaining_seconds, sea.student_answers,
		       sea.total_questions, sea.sync_version, es.bank_soal_id, es.status,
		       COALESCE(esr.room_status, 'standby')
		FROM student_exam_attempts sea
		JOIN exam_schedules es ON sea.schedule_id = es.id
		LEFT JOIN exam_schedule_rooms esr ON sea.schedule_id = esr.schedule_id AND sea.room_id = esr.room_id AND sea.session_id = esr.session_id
		WHERE sea.id = $1
	`
	var args []interface{}
	args = append(args, attemptID)
	if studentID != "" {
		checkQuery += " AND sea.student_id = $2"
		args = append(args, studentID)
	}

	var attemptStatus, schedStatus, roomStatus string
	var currentRemSec, totalQuestions, currentVersion int
	var rawAnswers []byte
	var bankSoalID *string
	err := r.db.Pool.QueryRow(ctx, checkQuery, args...).Scan(&attemptStatus, &currentRemSec, &rawAnswers, &totalQuestions, &currentVersion, &bankSoalID, &schedStatus, &roomStatus)
	if err != nil {
		if errors.Is(err, database.ErrNoRows) {
			return nil, errors.New("sesi pengerjaan tidak ditemukan atau bukan milik Anda")
		}
		return nil, fmt.Errorf("periksa sesi pengerjaan: %w", err)
	}

	if attemptStatus == "submitted" {
		return &models.SyncStudentAnswersResponse{
			Success:       true,
			SyncedCount:   0,
			ServerTime:    time.Now().Format(time.RFC3339),
			SyncVersion:   currentVersion,
			ProctorAction: "submitted",
		}, nil
	}

	// Ruangan/jadwal ditutup pengawas lebih awal: finalisasi di server dengan
	// seluruh jawaban yang dikirim klien, jangan sekadar memberi sinyal "submitted"
	// yang membuat klien menghapus cache lokal sebelum jawaban sempat disimpan.
	if schedStatus == "completed" || roomStatus == "completed" {
		if _, err := r.FinishStudentExam(ctx, attemptID, studentID, models.FinishStudentExamRequest{
			Answers:        req.Answers,
			ViolationCount: req.ViolationCount,
			ForceSubmit:    true,
		}); err != nil {
			return nil, fmt.Errorf("finalisasi sesi yang ditutup pengawas: %w", err)
		}
		return &models.SyncStudentAnswersResponse{
			Success:       true,
			SyncedCount:   len(req.Answers),
			ServerTime:    time.Now().Format(time.RFC3339),
			SyncVersion:   currentVersion + 1,
			ProctorAction: "submitted",
		}, nil
	}

	proctorAction := "active"
	if attemptStatus == "disqualified" {
		proctorAction = "disqualified"
		return &models.SyncStudentAnswersResponse{
			Success:       false,
			SyncedCount:   0,
			ServerTime:    time.Now().Format(time.RFC3339),
			SyncVersion:   currentVersion,
			ProctorAction: proctorAction,
		}, nil
	}

	// Optimistic locking: klien yang membawa versi lawas harus me-rebase dulu.
	if req.ExpectedSyncVersion > 0 && req.ExpectedSyncVersion != currentVersion {
		return nil, &models.SyncConflict{
			CurrentVersion:   currentVersion,
			SavedAnswers:     decodeAnswerEntries(rawAnswers),
			RemainingSeconds: currentRemSec,
		}
	}

	if req.TriggerLock && attemptStatus == "in_progress" {
		attemptStatus = "locked_disconnect"
		vReason := "Terdeteksi pelanggaran disiplin ujian (berpindah tab / aplikasi)"
		if strings.TrimSpace(req.ViolationReason) != "" {
			vReason = req.ViolationReason
		}
		_, _ = r.db.Pool.Exec(ctx, `
			UPDATE student_exam_attempts
			SET attempt_status = 'locked_disconnect',
			    notes = CASE WHEN notes IS NULL OR notes = '' THEN $1 ELSE notes || '; ' || $1 END,
			    updated_at = CURRENT_TIMESTAMP
			WHERE id = $2
		`, vReason, attemptID)
	}

	if attemptStatus == "locked_disconnect" {
		proctorAction = "reset_required"
	}

	// Filter valid question IDs dari bank soal jadwal
	validQuestionsMap := make(map[string]bool)
	if bankSoalID != nil && *bankSoalID != "" {
		rows, err := r.db.Pool.Query(ctx, "SELECT id FROM questions WHERE bank_id = $1", *bankSoalID)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var qID string
				if err := rows.Scan(&qID); err == nil {
					validQuestionsMap[qID] = true
				}
			}
		}
	}

	// Merge jawaban tersimpan dengan payload batch baru
	answerMap := make(map[string]models.StudentAnswerEntry)
	type answerStore struct {
		Answers              []models.StudentAnswerEntry `json:"answers"`
		LastSyncedAt         string                      `json:"last_synced_at"`
		CurrentQuestionIndex int                         `json:"current_question_index"`
		ViolationCount       int                         `json:"violation_count"`
		RemainingSeconds     int                         `json:"remaining_seconds"`
	}
	var store answerStore

	if len(rawAnswers) > 0 {
		_ = json.Unmarshal(rawAnswers, &store)
		for _, ans := range store.Answers {
			if ans.QuestionID != "" {
				if len(validQuestionsMap) == 0 || validQuestionsMap[ans.QuestionID] {
					answerMap[ans.QuestionID] = ans
				}
			}
		}
	}

	for _, incoming := range req.Answers {
		if incoming.QuestionID != "" {
			if len(validQuestionsMap) == 0 || validQuestionsMap[incoming.QuestionID] {
				answerMap[incoming.QuestionID] = incoming
			}
		}
	}

	var mergedAnswers []models.StudentAnswerEntry
	totalAnsweredCount := 0
	for _, ans := range answerMap {
		if len(validQuestionsMap) > 0 && !validQuestionsMap[ans.QuestionID] {
			continue
		}
		mergedAnswers = append(mergedAnswers, ans)
		if strings.TrimSpace(ans.SelectedKey) != "" || strings.TrimSpace(ans.StudentAnswer) != "" {
			totalAnsweredCount++
		}
	}
	if mergedAnswers == nil {
		mergedAnswers = []models.StudentAnswerEntry{}
	}

	if totalQuestions > 0 && totalAnsweredCount > totalQuestions {
		totalAnsweredCount = totalQuestions
	}

	store.Answers = mergedAnswers
	store.LastSyncedAt = time.Now().Format(time.RFC3339)
	store.CurrentQuestionIndex = req.CurrentQuestionIndex
	if req.ViolationCount > store.ViolationCount {
		store.ViolationCount = req.ViolationCount
	}
	store.RemainingSeconds = req.RemainingSeconds

	newJSONBytes, err := json.Marshal(store)
	if err != nil {
		return nil, fmt.Errorf("marshal jawaban: %w", err)
	}

	// Polling status (answers kosong) tidak boleh menggeser versi, jika tidak
	// klien akan terus menerima konflik padahal tidak ada jawaban baru.
	syncVersionSQL := "sync_version"
	if len(req.Answers) > 0 || req.TriggerLock {
		syncVersionSQL = "sync_version + 1"
	}
	updateQuery := `
		UPDATE student_exam_attempts
		SET student_answers = $1,
		    total_answered = $2,
		    remaining_seconds = $3,
		    sync_version = ` + syncVersionSQL + `,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = $4
		  AND attempt_status NOT IN ('submitted', 'terminated', 'disqualified')
	`
	updateArgs := []interface{}{newJSONBytes, totalAnsweredCount, req.RemainingSeconds, attemptID}
	if req.ExpectedSyncVersion > 0 {
		updateQuery += " AND sync_version = $5"
		updateArgs = append(updateArgs, req.ExpectedSyncVersion)
	}
	updateQuery += " RETURNING sync_version"

	var newVersion int
	if err := r.db.Write.QueryRowContext(ctx, updateQuery, updateArgs...).Scan(&newVersion); err != nil {
		if req.ExpectedSyncVersion > 0 && errors.Is(err, database.ErrNoRows) {
			// Writer lain menang di antara check dan UPDATE → kembalikan snapshot terbaru.
			return nil, r.buildSyncConflict(ctx, attemptID, studentID)
		}
		return nil, fmt.Errorf("simpan sinkronisasi jawaban: %w", err)
	}

	return &models.SyncStudentAnswersResponse{
		Success:       true,
		SyncedCount:   len(req.Answers),
		ServerTime:    time.Now().Format(time.RFC3339),
		SyncVersion:   newVersion,
		ProctorAction: proctorAction,
	}, nil
}

func decodeAnswerEntries(raw []byte) []models.StudentAnswerEntry {
	if len(raw) == 0 {
		return []models.StudentAnswerEntry{}
	}
	var store struct {
		Answers []models.StudentAnswerEntry `json:"answers"`
	}
	if err := json.Unmarshal(raw, &store); err != nil || store.Answers == nil {
		return []models.StudentAnswerEntry{}
	}
	return store.Answers
}

func (r *ExamCenterRepository) buildSyncConflict(ctx context.Context, attemptID, studentID string) error {
	query := `
		SELECT sync_version, student_answers, remaining_seconds
		FROM student_exam_attempts
		WHERE id = $1
	`
	args := []interface{}{attemptID}
	if studentID != "" {
		query += " AND student_id = $2"
		args = append(args, studentID)
	}

	var version, remaining int
	var raw []byte
	if err := r.db.Pool.QueryRow(ctx, query, args...).Scan(&version, &raw, &remaining); err != nil {
		return fmt.Errorf("baca snapshot konflik sinkronisasi: %w", err)
	}
	return &models.SyncConflict{
		CurrentVersion:   version,
		SavedAnswers:     decodeAnswerEntries(raw),
		RemainingSeconds: remaining,
	}
}

// submittedAttemptResponse mengembalikan nilai tersimpan saat klien mengulang submit
// (misalnya karena WiFi putus setelah server sudah menyimpan nilai).
func (r *ExamCenterRepository) submittedAttemptResponse(ctx context.Context, tx *database.Tx, attemptID, studentID string) (*models.FinishStudentExamResponse, error) {
	query := `
		SELECT attempt_status, schedule_id, total_questions, total_answered,
		       mc_correct_count, mc_score, submitted_at
		FROM student_exam_attempts
		WHERE id = $1
	`
	args := []interface{}{attemptID}
	if studentID != "" {
		query += " AND student_id = $2"
		args = append(args, studentID)
	}

	var status, scheduleID string
	var totalQuestions, totalAnswered, mcCorrect int
	var mcScore float64
	var submittedAtStr *string
	if err := tx.QueryRow(ctx, query, args...).Scan(
		&status, &scheduleID, &totalQuestions, &totalAnswered,
		&mcCorrect, &mcScore, &submittedAtStr,
	); err != nil {
		if errors.Is(err, database.ErrNoRows) {
			return nil, errors.New("sesi pengerjaan tidak ditemukan atau bukan milik Anda")
		}
		return nil, fmt.Errorf("periksa status pengumpulan ujian: %w", err)
	}

	submittedAt := time.Now()
	if parsed := parseSQLiteTime(submittedAtStr); parsed != nil {
		submittedAt = *parsed
	}

	switch status {
	case "submitted":
		return &models.FinishStudentExamResponse{
			AttemptID:      attemptID,
			ScheduleID:     scheduleID,
			AttemptStatus:  "submitted",
			TotalQuestions: totalQuestions,
			TotalAnswered:  totalAnswered,
			MCCorrectCount: mcCorrect,
			MCScore:        mcScore,
			SubmittedAt:    submittedAt.Format(time.RFC3339),
			Message:        "Ujian sudah diserahkan sebelumnya; nilai tersimpan dikembalikan",
		}, nil
	case "disqualified":
		return nil, errors.New("akses ujian Anda telah didiskualifikasi oleh pengawas")
	case "locked_disconnect":
		return nil, errors.New("sesi ujian Anda sedang terkunci karena pelanggaran disiplin. Hubungi pengawas ruangan untuk membuka kunci.")
	case "terminated":
		return nil, errors.New("akses ujian Anda telah dihentikan oleh pengawas")
	default:
		return nil, errors.New("submit ujian gagal diproses; silakan coba lagi")
	}
}

func (r *ExamCenterRepository) FinishStudentExam(ctx context.Context, attemptID, studentID string, req models.FinishStudentExamRequest) (*models.FinishStudentExamResponse, error) {
	// Write pool memakai MaxOpenConns(1), sehingga seluruh submit otomatis terserial
	// di satu koneksi. Semua baca/tulis di sini memakai transaksi yang sama.
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("mulai transaksi submit ujian: %w", err)
	}
	defer tx.Rollback()

	// Klaim atomik: UPDATE bersyarat + RETURNING menggantikan pola SELECT lalu UPDATE.
	// Baris yang sudah submitted/terminated/disqualified tidak akan lolos.
	claimQuery := `
		UPDATE student_exam_attempts
		SET attempt_status = 'submitted',
		    submitted_at = CURRENT_TIMESTAMP,
		    finished_at = CURRENT_TIMESTAMP,
		    remaining_seconds = 0,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
	`
	args := []interface{}{attemptID}
	if studentID != "" {
		claimQuery += " AND student_id = $2"
		args = append(args, studentID)
	}
	claimQuery += `
		AND attempt_status IN ('not_started', 'in_progress')
		RETURNING schedule_id, room_id, session_id, started_at, student_answers, total_questions
	`

	var scheduleID, roomID, sessionID string
	var startedAtStr *string
	var rawAnswers []byte
	var totalQuestions int
	if err := tx.QueryRow(ctx, claimQuery, args...).Scan(
		&scheduleID, &roomID, &sessionID, &startedAtStr, &rawAnswers, &totalQuestions,
	); err != nil {
		if errors.Is(err, database.ErrNoRows) {
			// Retry submit: kembalikan nilai tersimpan, bukan error 400.
			return r.submittedAttemptResponse(ctx, tx, attemptID, studentID)
		}
		return nil, fmt.Errorf("klaim submit ujian: %w", err)
	}

	now := time.Now()

	configQuery := `
		SELECT es.min_duration_minutes, es.passing_grade,
		       COALESCE(qb.mc_weight, es.mc_weight, 100.0),
		       COALESCE(qb.essay_weight, es.essay_weight, 0.0),
		       es.bank_soal_id, s.end_time, es.exam_date, es.randomize_options,
		       es.status, COALESCE(esr.room_status, 'standby')
		FROM exam_schedules es
		LEFT JOIN question_banks qb ON es.bank_soal_id = qb.id
		JOIN exam_sessions s ON s.id = $2
		LEFT JOIN exam_schedule_rooms esr
		       ON esr.schedule_id = es.id AND esr.room_id = $3 AND esr.session_id = $2
		WHERE es.id = $1
	`
	var minDurationMinutes int
	var passingGrade, mcWeight, essayWeight float64
	var bankSoalID *string
	var sessionEndTime, examDateStr, scheduleStatus, roomStatus string
	var randomizeOptions bool
	if err := tx.QueryRow(ctx, configQuery, scheduleID, sessionID, roomID).Scan(
		&minDurationMinutes, &passingGrade, &mcWeight, &essayWeight,
		&bankSoalID, &sessionEndTime, &examDateStr, &randomizeOptions,
		&scheduleStatus, &roomStatus,
	); err != nil {
		return nil, fmt.Errorf("baca konfigurasi ujian: %w", err)
	}

	// ForceSubmit hanya berlaku jika pengawas memang sudah menutup jadwal/ruangan.
	// Ini mencegah klien menyiasati durasi minimal dengan mengirim flag sembarangan.
	scheduleClosed := scheduleStatus == "completed" || roomStatus == "completed"

	// Validasi durasi minimal. Jika gagal, defer Rollback() membatalkan klaim submit.
	startedAt := parseSQLiteTime(startedAtStr)
	if startedAt != nil && !(scheduleClosed && req.ForceSubmit) {
		elapsedMin := int(now.Sub(*startedAt).Minutes())
		sEnd := strings.TrimSpace(sessionEndTime)
		if len(sEnd) == 5 {
			sEnd += ":00"
		}
		sessionEndTarget, errParse := time.ParseInLocation("2006-01-02 15:04:05", examDateStr+" "+sEnd, time.Local)
		sessionHasEnded := errParse == nil && now.After(sessionEndTarget)

		if elapsedMin < minDurationMinutes && !sessionHasEnded {
			remainingWait := minDurationMinutes - elapsedMin
			return nil, fmt.Errorf("Ujian belum dapat diselesaikan. Durasi minimal pengerjaan adalah %d menit (kurang %d menit lagi)", minDurationMinutes, remainingWait)
		}
	}

	// Merge jawaban final dari request ke jawaban yang sudah tersimpan.
	answerMap := make(map[string]models.StudentAnswerEntry)
	type answerStore struct {
		Answers              []models.StudentAnswerEntry `json:"answers"`
		LastSyncedAt         string                      `json:"last_synced_at"`
		CurrentQuestionIndex int                         `json:"current_question_index"`
		ViolationCount       int                         `json:"violation_count"`
		RemainingSeconds     int                         `json:"remaining_seconds"`
	}
	var store answerStore

	if len(rawAnswers) > 0 {
		_ = json.Unmarshal(rawAnswers, &store)
		for _, ans := range store.Answers {
			if ans.QuestionID != "" {
				answerMap[ans.QuestionID] = ans
			}
		}
	}
	for _, incoming := range req.Answers {
		if incoming.QuestionID != "" {
			answerMap[incoming.QuestionID] = incoming
		}
	}

	var mergedAnswers []models.StudentAnswerEntry
	totalAnsweredCount := 0
	for _, ans := range answerMap {
		mergedAnswers = append(mergedAnswers, ans)
		if strings.TrimSpace(ans.SelectedKey) != "" || strings.TrimSpace(ans.StudentAnswer) != "" {
			totalAnsweredCount++
		}
	}
	if mergedAnswers == nil {
		mergedAnswers = []models.StudentAnswerEntry{}
	}

	store.Answers = mergedAnswers
	store.LastSyncedAt = now.Format(time.RFC3339)
	if req.ViolationCount > store.ViolationCount {
		store.ViolationCount = req.ViolationCount
	}
	store.RemainingSeconds = 0

	// Koreksi otomatis pilihan ganda di dalam transaksi yang sama.
	var totalMC, mcCorrect, mcIncorrect, mcUnanswered int
	totalQuestionsCount := 0
	if bankSoalID != nil && *bankSoalID != "" {
		rows, err := tx.Query(ctx, "SELECT id, type, options FROM questions WHERE bank_id = $1", *bankSoalID)
		if err != nil {
			return nil, fmt.Errorf("baca soal untuk penilaian: %w", err)
		}
		for rows.Next() {
			var qID, qType string
			var optJSON []byte
			if err := rows.Scan(&qID, &qType, &optJSON); err != nil {
				rows.Close()
				return nil, fmt.Errorf("baca butir soal: %w", err)
			}
			totalQuestionsCount++
			if qType != "multiple_choice" {
				continue
			}
			totalMC++
			var opts []models.QuestionOption
			_ = json.Unmarshal(optJSON, &opts)
			var correctKey string
			if randomizeOptions {
				_, correctKey = shuffleOptionsDeterministically(attemptID, qID, opts)
			} else {
				_, correctKey = getStandardOptions(opts)
			}

			ans, exists := answerMap[qID]
			if exists && strings.TrimSpace(ans.SelectedKey) != "" {
				if strings.EqualFold(strings.TrimSpace(ans.SelectedKey), strings.TrimSpace(correctKey)) {
					mcCorrect++
				} else {
					mcIncorrect++
				}
			} else {
				mcUnanswered++
			}
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return nil, fmt.Errorf("baca soal untuk penilaian: %w", err)
		}
		rows.Close()
	}

	if totalQuestionsCount > 0 {
		totalQuestions = totalQuestionsCount
	}
	if totalQuestions > 0 && totalAnsweredCount > totalQuestions {
		totalAnsweredCount = totalQuestions
	}

	var mcScore float64
	if totalMC > 0 {
		mcScore = (float64(mcCorrect) / float64(totalMC)) * 100.0
		mcScore = math.Round(mcScore*100) / 100
	}

	var finalScore float64
	if essayWeight == 0 || (mcWeight == 0 && essayWeight == 0) {
		finalScore = mcScore
	} else {
		finalScore = mcScore * mcWeight / 100.0
		finalScore = math.Round(finalScore*100) / 100
	}
	isPassed := finalScore >= passingGrade

	newJSONBytes, err := json.Marshal(store)
	if err != nil {
		return nil, fmt.Errorf("marshal jawaban akhir: %w", err)
	}

	finalUpdate := `
		UPDATE student_exam_attempts
		SET total_answered = $1,
		    mc_correct_count = $2,
		    mc_incorrect_count = $3,
		    mc_unanswered_count = $4,
		    mc_score = $5,
		    raw_score = $5,
		    final_score = $6,
		    is_passed = $7,
		    student_answers = $8,
		    sync_version = sync_version + 1,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = $9 AND attempt_status = 'submitted'
	`
	res, err := tx.Exec(ctx, finalUpdate,
		totalAnsweredCount, mcCorrect, mcIncorrect, mcUnanswered,
		mcScore, finalScore, isPassed, newJSONBytes, attemptID,
	)
	if err != nil {
		return nil, fmt.Errorf("simpan nilai submit ujian: %w", err)
	}
	if res.RowsAffected() != 1 {
		return nil, errors.New("submit ujian gagal disimpan; silakan coba lagi")
	}

	// Penyelesaian jadwal & event ikut diverifikasi di transaksi yang sama, sehingga
	// submit terakhir yang commit melihat seluruh attempt lain secara konsisten.
	var totalAllocated, totalFinished int
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(*),
		       COUNT(CASE WHEN attempt_status IN ('submitted', 'disqualified')
		                    OR attendance_status IN ('absent', 'sick', 'permit') THEN 1 END)
		FROM student_exam_attempts
		WHERE schedule_id = $1
	`, scheduleID).Scan(&totalAllocated, &totalFinished); err != nil {
		return nil, fmt.Errorf("periksa penyelesaian jadwal: %w", err)
	}
	if totalAllocated > 0 && totalFinished >= totalAllocated {
		if _, err := tx.Exec(ctx, "UPDATE exam_schedules SET status = 'completed', updated_at = CURRENT_TIMESTAMP WHERE id = $1 AND status != 'completed'", scheduleID); err != nil {
			return nil, fmt.Errorf("tutup jadwal ujian: %w", err)
		}

		var eventEndDate string
		if err := tx.QueryRow(ctx, `
			SELECT ee.end_date
			FROM exam_events ee
			JOIN exam_schedules es ON ee.id = es.event_id
			WHERE es.id = $1
		`, scheduleID).Scan(&eventEndDate); err == nil && eventEndDate != "" && now.Format("2006-01-02") > eventEndDate {
			var totalSchedules, totalCompletedSchedules int
			if err := tx.QueryRow(ctx, `
				SELECT COUNT(*), COUNT(CASE WHEN status = 'completed' THEN 1 END)
				FROM exam_schedules
				WHERE event_id = (SELECT event_id FROM exam_schedules WHERE id = $1)
			`, scheduleID).Scan(&totalSchedules, &totalCompletedSchedules); err != nil {
				return nil, fmt.Errorf("periksa penyelesaian event: %w", err)
			}
			if totalSchedules > 0 && totalCompletedSchedules >= totalSchedules {
				if _, err := tx.Exec(ctx, `
					UPDATE exam_events
					SET status = 'completed', updated_at = CURRENT_TIMESTAMP
					WHERE id = (SELECT event_id FROM exam_schedules WHERE id = $1) AND status != 'completed'
				`, scheduleID); err != nil {
					return nil, fmt.Errorf("tutup event ujian: %w", err)
				}
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit submit ujian: %w", err)
	}

	return &models.FinishStudentExamResponse{
		AttemptID:      attemptID,
		ScheduleID:     scheduleID,
		AttemptStatus:  "submitted",
		TotalQuestions: totalQuestions,
		TotalAnswered:  totalAnsweredCount,
		MCCorrectCount: mcCorrect,
		MCScore:        mcScore,
		SubmittedAt:    now.Format(time.RFC3339),
		Message:        "Ujian berhasil diselesaikan dan dikirimkan",
	}, nil
}

func (r *ExamCenterRepository) ReportStudentViolationLock(ctx context.Context, attemptID, studentID string, req models.StudentViolationLockRequest) (*models.SyncStudentAnswersResponse, error) {
	vReason := req.Reason
	if strings.TrimSpace(vReason) == "" {
		vReason = "Terdeteksi pelanggaran disiplin ujian (berpindah tab / aplikasi)"
	}
	vCount := req.ViolationCount
	if vCount < 1 {
		vCount = 1
	}
	query := `
		UPDATE student_exam_attempts
		SET attempt_status = 'locked_disconnect',
		    student_answers = json_set(
		        CASE WHEN json_valid(student_answers) AND json_type(student_answers) = 'object' THEN student_answers ELSE '{}' END,
		        '$.violation_count',
		        MAX(CAST(COALESCE(json_extract(student_answers, '$.violation_count'), 0) AS INTEGER), $3)
		    ),
		    notes = CASE WHEN notes IS NULL OR notes = '' THEN $1 ELSE notes || '; ' || $1 END,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = $2
	`
	args := []interface{}{vReason, attemptID, vCount}
	if studentID != "" {
		query += " AND student_id = $4"
		args = append(args, studentID)
	}
	res, err := r.db.Pool.Exec(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("laporkan pelanggaran: %w", err)
	}
	if res.RowsAffected() == 0 {
		return nil, errors.New("sesi pengerjaan tidak ditemukan atau tidak aktif")
	}
	return &models.SyncStudentAnswersResponse{
		Success:       true,
		SyncedCount:   0,
		ServerTime:    time.Now().Format(time.RFC3339),
		ProctorAction: "reset_required",
	}, nil
}

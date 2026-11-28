package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"lms-backend/internal/database"
	"lms-backend/internal/models"
)

type UserRepository struct {
	db *database.DB
}

func NewUserRepository(db *database.DB) *UserRepository {
	return &UserRepository{db: db}
}

type scannable interface {
	Scan(dest ...interface{}) error
}

func scanUserRow(row scannable) (*models.User, error) {
	var u models.User
	var emailVerifiedStr, lastLoginStr, deletedAtStr *string
	var createdAtStr, updatedAtStr string

	err := row.Scan(
		&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.FullName, &u.Phone,
		&u.AvatarURL, &u.Status, &emailVerifiedStr, &lastLoginStr,
		&createdAtStr, &updatedAtStr, &deletedAtStr,
	)
	if err != nil {
		if errors.Is(err, database.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	u.EmailVerifiedAt = parseSQLiteTime(emailVerifiedStr)
	u.LastLoginAt = parseSQLiteTime(lastLoginStr)
	u.DeletedAt = parseSQLiteTime(deletedAtStr)
	if t := parseSQLiteTime(&createdAtStr); t != nil {
		u.CreatedAt = *t
	}
	if t := parseSQLiteTime(&updatedAtStr); t != nil {
		u.UpdatedAt = *t
	}

	return &u, nil
}

func (r *UserRepository) FindByEmailOrUsername(ctx context.Context, identifier string) (*models.User, error) {
	cleanIdentifier := strings.ToLower(strings.TrimSpace(identifier))
	query := `
		SELECT u.id, u.username, u.email, u.password_hash, u.full_name, u.phone, u.avatar_url, 
		       u.status, u.email_verified_at, u.last_login_at, u.created_at, u.updated_at, u.deleted_at
		FROM users u
		LEFT JOIN teacher_profiles tp ON u.id = tp.user_id
		LEFT JOIN student_profiles sp ON u.id = sp.user_id
		WHERE (LOWER(COALESCE(u.email, '')) = $1 
		   OR LOWER(u.username) = $1 
		   OR LOWER(COALESCE(tp.employee_number, '')) = $1 
		   OR LOWER(COALESCE(sp.student_number, '')) = $1)
		  AND u.deleted_at IS NULL
		LIMIT 1;
	`
	return scanUserRow(r.db.Pool.QueryRow(ctx, query, cleanIdentifier))
}

func (r *UserRepository) FindByUsername(ctx context.Context, username string) (*models.User, error) {
	clean := strings.ToLower(strings.TrimSpace(username))
	query := `
		SELECT id, username, email, password_hash, full_name, phone, avatar_url, 
		       status, email_verified_at, last_login_at, created_at, updated_at, deleted_at
		FROM users
		WHERE LOWER(username) = $1 AND deleted_at IS NULL
		LIMIT 1;
	`
	return scanUserRow(r.db.Pool.QueryRow(ctx, query, clean))
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	clean := strings.ToLower(strings.TrimSpace(email))
	query := `
		SELECT id, username, email, password_hash, full_name, phone, avatar_url, 
		       status, email_verified_at, last_login_at, created_at, updated_at, deleted_at
		FROM users
		WHERE LOWER(email) = $1 AND deleted_at IS NULL
		LIMIT 1;
	`
	return scanUserRow(r.db.Pool.QueryRow(ctx, query, clean))
}

func (r *UserRepository) FindByStudentNumber(ctx context.Context, studentNumber string) (*models.User, error) {
	clean := strings.TrimSpace(studentNumber)
	query := `
		SELECT u.id, u.username, u.email, u.password_hash, u.full_name, u.phone, u.avatar_url, 
		       u.status, u.email_verified_at, u.last_login_at, u.created_at, u.updated_at, u.deleted_at
		FROM users u
		JOIN student_profiles sp ON u.id = sp.user_id
		WHERE sp.student_number = $1 AND u.deleted_at IS NULL
		LIMIT 1;
	`
	return scanUserRow(r.db.Pool.QueryRow(ctx, query, clean))
}

func (r *UserRepository) FindByEmployeeNumber(ctx context.Context, employeeNumber string) (*models.User, error) {
	clean := strings.TrimSpace(employeeNumber)
	query := `
		SELECT u.id, u.username, u.email, u.password_hash, u.full_name, u.phone, u.avatar_url, 
		       u.status, u.email_verified_at, u.last_login_at, u.created_at, u.updated_at, u.deleted_at
		FROM users u
		JOIN teacher_profiles tp ON u.id = tp.user_id
		WHERE tp.employee_number = $1 AND u.deleted_at IS NULL
		LIMIT 1;
	`
	return scanUserRow(r.db.Pool.QueryRow(ctx, query, clean))
}

func (r *UserRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	query := `
		SELECT id, username, email, password_hash, full_name, phone, avatar_url, 
		       status, email_verified_at, last_login_at, created_at, updated_at, deleted_at
		FROM users
		WHERE id = $1 AND deleted_at IS NULL
		LIMIT 1;
	`
	return scanUserRow(r.db.Pool.QueryRow(ctx, query, id))
}

func (r *UserRepository) FindUserRoles(ctx context.Context, userID uuid.UUID) ([]string, error) {
	query := `
		SELECT r.name
		FROM roles r
		JOIN user_roles ur ON r.id = ur.role_id
		WHERE ur.user_id = $1
		ORDER BY r.name;
	`

	rows, err := r.db.Pool.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var roles []string
	for rows.Next() {
		var roleName string
		if err := rows.Scan(&roleName); err != nil {
			return nil, err
		}
		roles = append(roles, roleName)
	}

	return roles, nil
}

func (r *UserRepository) FindUserPermissions(ctx context.Context, userID uuid.UUID) ([]string, error) {
	roles, err := r.FindUserRoles(ctx, userID)
	if err != nil {
		return nil, err
	}

	permMap := make(map[string]bool)
	for _, role := range roles {
		switch role {
		case "super_admin":
			for _, p := range []string{
				"users.view", "users.create", "users.edit", "users.delete",
				"academic.view", "academic.manage",
				"question_banks.view", "question_banks.manage",
				"cbt.view", "cbt.manage", "cbt.proctor",
			} {
				permMap[p] = true
			}
		case "academic_admin":
			for _, p := range []string{
				"users.view", "users.create", "users.edit",
				"academic.view", "academic.manage",
				"question_banks.view", "question_banks.manage",
				"cbt.view", "cbt.manage", "cbt.proctor",
			} {
				permMap[p] = true
			}
		case "teacher":
			for _, p := range []string{
				"academic.view",
				"question_banks.view", "question_banks.manage",
				"cbt.view", "cbt.manage", "cbt.proctor",
			} {
				permMap[p] = true
			}
		case "proctor":
			for _, p := range []string{
				"cbt.view", "cbt.proctor",
			} {
				permMap[p] = true
			}
		case "student":
			for _, p := range []string{
				"cbt.take",
			} {
				permMap[p] = true
			}
		}
	}

	var perms []string
	for p := range permMap {
		perms = append(perms, p)
	}
	return perms, nil
}

func (r *UserRepository) UpdateLastLogin(ctx context.Context, userID uuid.UUID) error {
	query := `UPDATE users SET last_login_at = CURRENT_TIMESTAMP WHERE id = $1;`
	_, err := r.db.Pool.Exec(ctx, query, userID)
	return err
}

func (r *UserRepository) UpdatePassword(ctx context.Context, userID uuid.UUID, newPasswordHash string) error {
	query := `UPDATE users SET password_hash = $1 WHERE id = $2;`
	_, err := r.db.Pool.Exec(ctx, query, newPasswordHash, userID)
	return err
}

func (r *UserRepository) ListUsers(ctx context.Context, q models.UserListQuery) ([]models.UserListItem, int64, error) {
	whereClauses := []string{"u.deleted_at IS NULL"}
	args := []interface{}{}
	argIndex := 1

	if q.Search != "" {
		searchTerm := "%" + strings.ToLower(strings.TrimSpace(q.Search)) + "%"
		whereClauses = append(whereClauses, fmt.Sprintf(
			`(LOWER(u.full_name) LIKE $%d
			OR LOWER(COALESCE(u.email, '')) LIKE $%d
			OR LOWER(u.username) LIKE $%d
			OR LOWER(COALESCE(u.phone, '')) LIKE $%d
			OR LOWER(COALESCE(tp.employee_number, '')) LIKE $%d
			OR LOWER(COALESCE(sp.student_number, '')) LIKE $%d
			OR LOWER(COALESCE(tp.specialization, '')) LIKE $%d
			OR CAST(COALESCE(sp.current_grade_level, 0) AS TEXT) LIKE $%d
			OR ('kelas ' || CAST(COALESCE(sp.current_grade_level, 0) AS TEXT)) LIKE $%d
			OR ('tingkat ' || CAST(COALESCE(sp.current_grade_level, 0) AS TEXT)) LIKE $%d
			OR EXISTS (
				SELECT 1 FROM class_students cs_s 
				JOIN classes c_s ON cs_s.class_id = c_s.id 
				WHERE cs_s.student_id = sp.id AND LOWER(c_s.name) LIKE $%d
			)
			OR LOWER(u.status) LIKE $%d
			OR (u.status = 'active' AND 'aktif' LIKE $%d)
			OR EXISTS (
				SELECT 1 FROM user_roles ur_s
				JOIN roles r_s ON ur_s.role_id = r_s.id
				WHERE ur_s.user_id = u.id AND (
					LOWER(r_s.name) LIKE $%d
					OR LOWER(r_s.display_name) LIKE $%d
					OR (r_s.name = 'teacher' AND 'guru' LIKE $%d)
					OR (r_s.name = 'student' AND 'siswa' LIKE $%d)
					OR (r_s.name IN ('admin', 'super_admin') AND 'admin' LIKE $%d)
				)
			))`,
			argIndex, argIndex, argIndex, argIndex, argIndex,
			argIndex, argIndex, argIndex, argIndex, argIndex,
			argIndex, argIndex, argIndex, argIndex, argIndex,
			argIndex, argIndex, argIndex,
		))
		args = append(args, searchTerm)
		argIndex++
	}

	if q.Role != "" {
		whereClauses = append(whereClauses, fmt.Sprintf("EXISTS (SELECT 1 FROM user_roles ur2 JOIN roles r2 ON ur2.role_id = r2.id WHERE ur2.user_id = u.id AND r2.name = $%d)", argIndex))
		args = append(args, q.Role)
		argIndex++
	}

	if q.Status != "" {
		whereClauses = append(whereClauses, fmt.Sprintf("u.status = $%d", argIndex))
		args = append(args, q.Status)
		argIndex++
	}

	whereSQL := strings.Join(whereClauses, " AND ")

	countQuery := fmt.Sprintf(`
		SELECT COUNT(DISTINCT u.id)
		FROM users u
		LEFT JOIN teacher_profiles tp ON u.id = tp.user_id
		LEFT JOIN student_profiles sp ON u.id = sp.user_id
		WHERE %s;
	`, whereSQL)

	var totalItems int64
	err := r.db.Pool.QueryRow(ctx, countQuery, args...).Scan(&totalItems)
	if err != nil {
		return nil, 0, err
	}

	offset := (q.Page - 1) * q.Limit
	args = append(args, q.Limit, offset)

	dataQuery := fmt.Sprintf(`
		SELECT 
			u.id, u.username, u.email, u.full_name, u.phone, u.status,
			COALESCE(tp.employee_number, sp.student_number) AS identifier_number,
			tp.specialization,
			sp.current_grade_level,
			(
				SELECT c.name 
				FROM class_students cs 
				JOIN classes c ON cs.class_id = c.id 
				WHERE cs.student_id = sp.id AND cs.academic_status = 'active' 
				LIMIT 1
			) AS class_name,
			u.last_login_at, u.created_at,
			COALESCE(
				(SELECT GROUP_CONCAT(r.name) 
				 FROM roles r 
				 JOIN user_roles ur ON r.id = ur.role_id 
				 WHERE ur.user_id = u.id),
				''
			) AS roles
		FROM users u
		LEFT JOIN teacher_profiles tp ON u.id = tp.user_id
		LEFT JOIN student_profiles sp ON u.id = sp.user_id
		WHERE %s
		ORDER BY u.created_at DESC
		LIMIT $%d OFFSET $%d;
	`, whereSQL, argIndex, argIndex+1)

	rows, err := r.db.Pool.Query(ctx, dataQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]models.UserListItem, 0)
	for rows.Next() {
		var item models.UserListItem
		var rolesStr string
		var lastLoginStr *string
		var createdAtStr string
		err := rows.Scan(
			&item.ID, &item.Username, &item.Email, &item.FullName, &item.Phone, &item.Status,
			&item.IdentifierNumber, &item.Specialization, &item.CurrentGradeLevel, &item.ClassName,
			&lastLoginStr, &createdAtStr, &rolesStr,
		)
		if err != nil {
			return nil, 0, err
		}
		item.LastLoginAt = parseSQLiteTime(lastLoginStr)
		if t := parseSQLiteTime(&createdAtStr); t != nil {
			item.CreatedAt = *t
		}
		if rolesStr != "" {
			item.Roles = strings.Split(rolesStr, ",")
		} else {
			item.Roles = []string{}
		}
		items = append(items, item)
	}

	return items, totalItems, nil
}

func (r *UserRepository) GetUserDetail(ctx context.Context, id uuid.UUID) (*models.UserDetail, error) {
	u, err := r.FindByID(ctx, id)
	if err != nil || u == nil {
		return nil, err
	}

	roles, err := r.FindUserRoles(ctx, id)
	if err != nil {
		return nil, err
	}

	detail := &models.UserDetail{
		User:  *u,
		Roles: roles,
	}

	// Cek Teacher Profile
	var tp models.TeacherProfile
	var tpCreatedStr, tpUpdatedStr string
	tpQuery := `
		SELECT id, user_id, employee_number, specialization, bio, created_at, updated_at
		FROM teacher_profiles WHERE user_id = $1 LIMIT 1;
	`
	err = r.db.Pool.QueryRow(ctx, tpQuery, id).Scan(
		&tp.ID, &tp.UserID, &tp.EmployeeNumber, &tp.Specialization, &tp.Bio, &tpCreatedStr, &tpUpdatedStr,
	)
	if err == nil {
		if t := parseSQLiteTime(&tpCreatedStr); t != nil {
			tp.CreatedAt = *t
		}
		if t := parseSQLiteTime(&tpUpdatedStr); t != nil {
			tp.UpdatedAt = *t
		}
		detail.TeacherProfile = &tp
	}

	// Cek Student Profile
	var sp models.StudentProfile
	var spCreatedStr, spUpdatedStr string
	spQuery := `
		SELECT 
			sp.id, sp.user_id, sp.student_number, sp.gender, sp.birth_date, sp.address, sp.current_grade_level,
			(
				SELECT c.name 
				FROM class_students cs 
				JOIN classes c ON cs.class_id = c.id 
				WHERE cs.student_id = sp.id AND cs.academic_status = 'active' 
				LIMIT 1
			) AS class_name,
			sp.created_at, sp.updated_at
		FROM student_profiles sp WHERE sp.user_id = $1 LIMIT 1;
	`
	err = r.db.Pool.QueryRow(ctx, spQuery, id).Scan(
		&sp.ID, &sp.UserID, &sp.StudentNumber, &sp.Gender, &sp.BirthDate, &sp.Address,
		&sp.CurrentGradeLevel, &sp.ClassName, &spCreatedStr, &spUpdatedStr,
	)
	if err == nil {
		if t := parseSQLiteTime(&spCreatedStr); t != nil {
			sp.CreatedAt = *t
		}
		if t := parseSQLiteTime(&spUpdatedStr); t != nil {
			sp.UpdatedAt = *t
		}
		detail.StudentProfile = &sp
	}

	return detail, nil
}

func (r *UserRepository) CreateUser(ctx context.Context, req *models.CreateUserRequest, passwordHash string) (*models.UserDetail, error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var cleanEmail *string
	if req.Email != nil && strings.TrimSpace(*req.Email) != "" {
		ce := strings.ToLower(strings.TrimSpace(*req.Email))
		cleanEmail = &ce
	}

	// 1. Simpan ke tabel users
	newUserID := uuid.New()
	insertUserSQL := `
		INSERT INTO users (id, username, email, password_hash, full_name, phone, status)
		VALUES ($1, $2, $3, $4, $5, $6, 'active')
		RETURNING id;
	`
	var userID uuid.UUID
	err = tx.QueryRow(ctx, insertUserSQL,
		newUserID.String(),
		strings.ToLower(strings.TrimSpace(req.Username)),
		cleanEmail,
		passwordHash,
		strings.TrimSpace(req.FullName),
		req.Phone,
	).Scan(&userID)
	if err != nil {
		return nil, err
	}

	// 2. Hubungkan ke roles
	var roleID uuid.UUID
	roleQuery := `SELECT id FROM roles WHERE name = $1 LIMIT 1;`
	err = tx.QueryRow(ctx, roleQuery, req.Role).Scan(&roleID)
	if err != nil {
		return nil, fmt.Errorf("peran '%s' tidak valid atau tidak terdaftar", req.Role)
	}

	assignRoleSQL := `INSERT INTO user_roles (user_id, role_id) VALUES ($1, $2);`
	if _, err := tx.Exec(ctx, assignRoleSQL, userID, roleID); err != nil {
		return nil, err
	}

	// 3. Simpan profil spesifik jika ada
	if req.Role == "teacher" {
		teacherProfileID := uuid.New().String()
		tpSQL := `
			INSERT INTO teacher_profiles (id, user_id, employee_number, specialization, bio)
			VALUES ($1, $2, $3, $4, $5);
		`
		if _, err := tx.Exec(ctx, tpSQL, teacherProfileID, userID, req.EmployeeNumber, req.Specialization, req.Bio); err != nil {
			return nil, err
		}
	} else if req.Role == "student" {
		grade := req.CurrentGradeLevel
		if grade == 0 {
			grade = 7 // Default kelas 7 SMP
		}
		var birthDate *string
		if req.BirthDate != nil && strings.TrimSpace(*req.BirthDate) != "" {
			cleanBD := strings.TrimSpace(*req.BirthDate)
			birthDate = &cleanBD
		}

		studentProfileID := uuid.New().String()
		spSQL := `
			INSERT INTO student_profiles (id, user_id, student_number, gender, birth_date, address, current_grade_level)
			VALUES ($1, $2, $3, $4, $5, $6, $7);
		`
		if _, err := tx.Exec(ctx, spSQL, studentProfileID, userID, req.StudentNumber, req.Gender, birthDate, req.Address, grade); err != nil {
			return nil, err
		}

		// Auto-enroll siswa ke rombel kelas yang sesuai
		var targetClassID *string
		if req.ClassName != nil && strings.TrimSpace(*req.ClassName) != "" {
			var cid string
			if err := tx.QueryRow(ctx, `SELECT id FROM classes WHERE LOWER(name) = LOWER($1) LIMIT 1;`, strings.TrimSpace(*req.ClassName)).Scan(&cid); err == nil {
				targetClassID = &cid
			}
		}
		if targetClassID == nil && grade > 0 {
			var cid string
			findClassQuery := `
				SELECT c.id 
				FROM classes c
				JOIN semesters s ON c.semester_id = s.id
				WHERE c.grade_level = $1
				ORDER BY s.is_active DESC, c.name ASC 
				LIMIT 1;
			`
			if err := tx.QueryRow(ctx, findClassQuery, grade).Scan(&cid); err == nil {
				targetClassID = &cid
			}
		}
		if targetClassID != nil {
			newCSID := uuid.New().String()
			enrollQuery := `
				INSERT INTO class_students (id, class_id, student_id, academic_status, enrolled_at)
				VALUES ($1, $2, $3, 'active', datetime('now'))
				ON CONFLICT (class_id, student_id) DO NOTHING;
			`
			_, _ = tx.Exec(ctx, enrollQuery, newCSID, *targetClassID, studentProfileID)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return r.GetUserDetail(ctx, userID)
}

func (r *UserRepository) UpdateUser(ctx context.Context, id uuid.UUID, req *models.UpdateUserRequest, newPasswordHash *string) (*models.UserDetail, error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var cleanEmail *string
	if req.Email != nil && strings.TrimSpace(*req.Email) != "" {
		ce := strings.ToLower(strings.TrimSpace(*req.Email))
		cleanEmail = &ce
	}

	status := req.Status
	if status == "" {
		status = "active"
	}

	// 1. Update users
	if newPasswordHash != nil {
		updateUserSQL := `
			UPDATE users 
			SET full_name = $1, email = $2, phone = $3, status = $4, password_hash = $5, updated_at = CURRENT_TIMESTAMP
			WHERE id = $6 AND deleted_at IS NULL;
		`
		res, err := tx.Exec(ctx, updateUserSQL, req.FullName, cleanEmail, req.Phone, status, *newPasswordHash, id)
		if err != nil {
			return nil, err
		}
		if res.RowsAffected() == 0 {
			return nil, errors.New("pengguna tidak ditemukan")
		}
	} else {
		updateUserSQL := `
			UPDATE users 
			SET full_name = $1, email = $2, phone = $3, status = $4, updated_at = CURRENT_TIMESTAMP
			WHERE id = $5 AND deleted_at IS NULL;
		`
		res, err := tx.Exec(ctx, updateUserSQL, req.FullName, cleanEmail, req.Phone, status, id)
		if err != nil {
			return nil, err
		}
		if res.RowsAffected() == 0 {
			return nil, errors.New("pengguna tidak ditemukan")
		}
	}

	// 2. Update profil guru jika ada
	if req.EmployeeNumber != nil || req.Specialization != nil || req.Bio != nil {
		updateTeacherSQL := `
			UPDATE teacher_profiles
			SET employee_number = COALESCE($1, employee_number),
			    specialization = COALESCE($2, specialization),
			    bio = COALESCE($3, bio),
			    updated_at = CURRENT_TIMESTAMP
			WHERE user_id = $4;
		`
		_, _ = tx.Exec(ctx, updateTeacherSQL, req.EmployeeNumber, req.Specialization, req.Bio, id)
	}

	// 3. Update profil siswa jika ada
	if req.StudentNumber != nil || req.Gender != nil || req.Address != nil || req.CurrentGradeLevel != nil || req.BirthDate != nil {
		var birthDate *string
		if req.BirthDate != nil && strings.TrimSpace(*req.BirthDate) != "" {
			cleanBD := strings.TrimSpace(*req.BirthDate)
			birthDate = &cleanBD
		}

		updateStudentSQL := `
			UPDATE student_profiles
			SET student_number = COALESCE($1, student_number),
			    gender = COALESCE($2, gender),
			    birth_date = COALESCE($3, birth_date),
			    address = COALESCE($4, address),
			    current_grade_level = COALESCE($5, current_grade_level),
			    updated_at = CURRENT_TIMESTAMP
			WHERE user_id = $6;
		`
		_, _ = tx.Exec(ctx, updateStudentSQL, req.StudentNumber, req.Gender, birthDate, req.Address, req.CurrentGradeLevel, id)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return r.GetUserDetail(ctx, id)
}

func (r *UserRepository) DeleteUser(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM users WHERE id = $1;`
	res, err := r.db.Pool.Exec(ctx, query, id)
	if err != nil {
		// Jika terjadi foreign key constraint (misal: terdapat riwayat ujian/asesmen), lakukan soft delete
		softQuery := `UPDATE users SET status = 'inactive', deleted_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP WHERE id = $1 AND deleted_at IS NULL;`
		resSoft, errSoft := r.db.Pool.Exec(ctx, softQuery, id)
		if errSoft != nil {
			return err
		}
		if resSoft.RowsAffected() == 0 {
			return errors.New("pengguna tidak ditemukan")
		}
		return nil
	}
	if res.RowsAffected() == 0 {
		return errors.New("pengguna tidak ditemukan")
	}
	return nil
}

func buildUserPlaceholders(start, count int) string {
	if count <= 0 {
		return ""
	}
	var b strings.Builder
	for i := 0; i < count; i++ {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(fmt.Sprintf("$%d", start+i))
	}
	return b.String()
}

func (r *UserRepository) BatchDeleteUsers(ctx context.Context, ids []uuid.UUID) (int64, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	placeholders := buildUserPlaceholders(1, len(ids))
	query := fmt.Sprintf("DELETE FROM users WHERE id IN (%s);", placeholders)
	args := make([]interface{}, len(ids))
	for i, id := range ids {
		args[i] = id.String()
	}
	res, err := r.db.Pool.Exec(ctx, query, args...)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected(), nil
}

func (r *UserRepository) BatchUpdateUserStatus(ctx context.Context, ids []uuid.UUID, status string) (int64, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	placeholders := buildUserPlaceholders(2, len(ids))
	query := fmt.Sprintf(`
		UPDATE users 
		SET status = $1, updated_at = CURRENT_TIMESTAMP 
		WHERE id IN (%s) AND deleted_at IS NULL;
	`, placeholders)
	args := make([]interface{}, 1+len(ids))
	args[0] = status
	for i, id := range ids {
		args[1+i] = id.String()
	}
	res, err := r.db.Pool.Exec(ctx, query, args...)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected(), nil
}

func (r *UserRepository) FindExistingUsernames(ctx context.Context, usernames []string) (map[string]bool, error) {
	result := make(map[string]bool)
	if len(usernames) == 0 {
		return result, nil
	}

	lowerUsernames := make([]string, len(usernames))
	args := make([]interface{}, len(usernames))
	for i, u := range usernames {
		lowerUsernames[i] = strings.ToLower(strings.TrimSpace(u))
		args[i] = lowerUsernames[i]
	}

	placeholders := buildUserPlaceholders(1, len(usernames))
	query := fmt.Sprintf(`
		SELECT LOWER(username) 
		FROM users 
		WHERE LOWER(username) IN (%s) AND deleted_at IS NULL;
	`, placeholders)
	rows, err := r.db.Pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err == nil {
			result[name] = true
		}
	}
	return result, nil
}

func (r *UserRepository) FindExistingEmails(ctx context.Context, emails []string) (map[string]bool, error) {
	result := make(map[string]bool)
	if len(emails) == 0 {
		return result, nil
	}

	var validEmails []interface{}
	for _, e := range emails {
		clean := strings.ToLower(strings.TrimSpace(e))
		if clean != "" {
			validEmails = append(validEmails, clean)
		}
	}
	if len(validEmails) == 0 {
		return result, nil
	}

	placeholders := buildUserPlaceholders(1, len(validEmails))
	query := fmt.Sprintf(`
		SELECT LOWER(email) 
		FROM users 
		WHERE LOWER(email) IN (%s) AND deleted_at IS NULL;
	`, placeholders)
	rows, err := r.db.Pool.Query(ctx, query, validEmails...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var email string
		if err := rows.Scan(&email); err == nil {
			result[email] = true
		}
	}
	return result, nil
}

func (r *UserRepository) FindExistingStudentNumbers(ctx context.Context, nisns []string) (map[string]bool, error) {
	result := make(map[string]bool)
	if len(nisns) == 0 {
		return result, nil
	}

	var validNISNs []interface{}
	for _, n := range nisns {
		clean := strings.TrimSpace(n)
		if clean != "" {
			validNISNs = append(validNISNs, clean)
		}
	}
	if len(validNISNs) == 0 {
		return result, nil
	}

	placeholders := buildUserPlaceholders(1, len(validNISNs))
	query := fmt.Sprintf(`
		SELECT sp.student_number 
		FROM student_profiles sp
		JOIN users u ON sp.user_id = u.id
		WHERE sp.student_number IN (%s) AND u.deleted_at IS NULL;
	`, placeholders)
	rows, err := r.db.Pool.Query(ctx, query, validNISNs...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var nisn string
		if err := rows.Scan(&nisn); err == nil {
			result[nisn] = true
		}
	}
	return result, nil
}

func (r *UserRepository) FindExistingEmployeeNumbers(ctx context.Context, nips []string) (map[string]bool, error) {
	result := make(map[string]bool)
	if len(nips) == 0 {
		return result, nil
	}

	var validNIPs []interface{}
	for _, n := range nips {
		clean := strings.TrimSpace(n)
		if clean != "" {
			validNIPs = append(validNIPs, clean)
		}
	}
	if len(validNIPs) == 0 {
		return result, nil
	}

	placeholders := buildUserPlaceholders(1, len(validNIPs))
	query := fmt.Sprintf(`
		SELECT tp.employee_number 
		FROM teacher_profiles tp
		JOIN users u ON tp.user_id = u.id
		WHERE tp.employee_number IN (%s) AND u.deleted_at IS NULL;
	`, placeholders)
	rows, err := r.db.Pool.Query(ctx, query, validNIPs...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var nip string
		if err := rows.Scan(&nip); err == nil {
			result[nip] = true
		}
	}
	return result, nil
}

func (r *UserRepository) AutoEnrollUnassignedStudents(ctx context.Context) (int64, error) {
	query := `
		INSERT INTO class_students (id, class_id, student_id, academic_status, enrolled_at)
		SELECT lower(hex(randomblob(16))), (
			SELECT c2.id 
			FROM classes c2 
			JOIN semesters s ON c2.semester_id = s.id
			WHERE c2.grade_level = sp.current_grade_level 
			ORDER BY s.is_active DESC, c2.name ASC 
			LIMIT 1
		) AS class_id, sp.id, 'active', datetime('now')
		FROM student_profiles sp
		JOIN users u ON sp.user_id = u.id AND u.deleted_at IS NULL
		WHERE u.status = 'active'
		  AND NOT EXISTS (
			SELECT 1 FROM class_students cs WHERE cs.student_id = sp.id AND cs.academic_status = 'active'
		  )
		  AND (
			SELECT c2.id 
			FROM classes c2 
			WHERE c2.grade_level = sp.current_grade_level 
			LIMIT 1
		  ) IS NOT NULL
		ON CONFLICT (class_id, student_id) DO NOTHING;
	`
	res, err := r.db.Pool.Exec(ctx, query)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected(), nil
}

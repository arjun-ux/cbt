package service

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"cbt-backend/internal/config"
	"cbt-backend/internal/models"
	"cbt-backend/internal/repository"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	userRepo *repository.UserRepository
	cfg      *config.Config
}

func NewUserService(userRepo *repository.UserRepository, cfg *config.Config) *UserService {
	return &UserService{userRepo: userRepo, cfg: cfg}
}

func (s *UserService) passwordCost() int {
	return s.cfg.PasswordCost()
}

func (s *UserService) ListUsers(ctx context.Context, q models.UserListQuery) (*models.PaginatedData, error) {
	if q.Page <= 0 {
		q.Page = 1
	}
	if q.Limit <= 0 {
		q.Limit = 10
	}
	if q.Limit > 1000 {
		q.Limit = 1000
	}

	items, totalItems, err := s.userRepo.ListUsers(ctx, q)
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(totalItems) / float64(q.Limit)))
	if totalPages == 0 {
		totalPages = 1
	}

	return &models.PaginatedData{
		Items: items,
		Meta: models.PaginationMeta{
			CurrentPage: q.Page,
			PerPage:     q.Limit,
			TotalItems:  totalItems,
			TotalPages:  totalPages,
		},
	}, nil
}

func (s *UserService) GetUserByID(ctx context.Context, id uuid.UUID) (*models.UserDetail, error) {
	detail, err := s.userRepo.GetUserDetail(ctx, id)
	if err != nil {
		return nil, err
	}
	if detail == nil {
		return nil, errors.New("pengguna tidak ditemukan")
	}
	return detail, nil
}

func (s *UserService) CreateUser(ctx context.Context, req *models.CreateUserRequest) (*models.UserDetail, error) {
	return s.createUserInternal(ctx, req, "")
}

func (s *UserService) CreateUserWithHash(ctx context.Context, req *models.CreateUserRequest, precomputedHash string) (*models.UserDetail, error) {
	return s.createUserInternal(ctx, req, precomputedHash)
}

func (s *UserService) createUserInternal(ctx context.Context, req *models.CreateUserRequest, precomputedHash string) (*models.UserDetail, error) {
	req.Username = strings.ToLower(strings.TrimSpace(req.Username))
	req.FullName = strings.TrimSpace(req.FullName)

	if req.Username == "" || req.FullName == "" {
		return nil, errors.New("nama lengkap dan username wajib diisi")
	}

	if precomputedHash == "" {
		if req.Password == "" {
			return nil, errors.New("kata sandi wajib diisi")
		}
		if len(req.Password) < 6 {
			return nil, errors.New("kata sandi minimal terdiri dari 6 karakter")
		}
	}

	validRoles := map[string]bool{"super_admin": true, "admin": true, "teacher": true, "student": true}
	if !validRoles[req.Role] {
		return nil, errors.New("peran pengguna tidak valid (pilih: admin, teacher, student)")
	}

	// Cek duplikasi username murni pada kolom username
	existingUser, err := s.userRepo.FindByUsername(ctx, req.Username)
	if err != nil {
		return nil, err
	}
	if existingUser != nil {
		return nil, errors.New("username sudah digunakan, silakan pilih username lain")
	}

	// Cek duplikasi email jika diisi
	if req.Email != nil && strings.TrimSpace(*req.Email) != "" {
		trimmedEmail := strings.ToLower(strings.TrimSpace(*req.Email))
		req.Email = &trimmedEmail

		existingEmail, err := s.userRepo.FindByEmail(ctx, *req.Email)
		if err != nil {
			return nil, err
		}
		if existingEmail != nil {
			return nil, errors.New("email sudah terdaftar di sistem")
		}
	} else {
		req.Email = nil
	}

	// Cek duplikasi nomor induk
	if req.Role == "student" && req.StudentNumber != nil && strings.TrimSpace(*req.StudentNumber) != "" {
		existingStudent, err := s.userRepo.FindByStudentNumber(ctx, *req.StudentNumber)
		if err != nil {
			return nil, err
		}
		if existingStudent != nil {
			return nil, errors.New("NISN sudah terdaftar di sistem")
		}
	}
	if req.Role == "teacher" && req.EmployeeNumber != nil && strings.TrimSpace(*req.EmployeeNumber) != "" {
		existingTeacher, err := s.userRepo.FindByEmployeeNumber(ctx, *req.EmployeeNumber)
		if err != nil {
			return nil, err
		}
		if existingTeacher != nil {
			return nil, errors.New("NIP sudah terdaftar di sistem")
		}
	}

	var passwordHash string
	if precomputedHash != "" {
		passwordHash = precomputedHash
	} else {
		// Hash password menggunakan bcrypt cost dari konfigurasi
		hashedBytes, err := bcrypt.GenerateFromPassword([]byte(req.Password), s.passwordCost())
		if err != nil {
			return nil, errors.New("gagal memproses enkripsi kata sandi")
		}
		passwordHash = string(hashedBytes)
	}

	return s.userRepo.CreateUser(ctx, req, passwordHash)
}

func (s *UserService) UpdateUser(ctx context.Context, id uuid.UUID, req *models.UpdateUserRequest) (*models.UserDetail, error) {
	req.FullName = strings.TrimSpace(req.FullName)

	if req.FullName == "" {
		return nil, errors.New("nama lengkap wajib diisi")
	}

	if req.Email != nil && strings.TrimSpace(*req.Email) != "" {
		trimmedEmail := strings.ToLower(strings.TrimSpace(*req.Email))
		req.Email = &trimmedEmail

		existingEmail, err := s.userRepo.FindByEmail(ctx, *req.Email)
		if err != nil {
			return nil, err
		}
		if existingEmail != nil && existingEmail.ID != id {
			return nil, errors.New("email sudah digunakan oleh akun lain")
		}
	} else {
		req.Email = nil
	}

	if req.EmployeeNumber != nil && strings.TrimSpace(*req.EmployeeNumber) != "" {
		cleanNIP := strings.TrimSpace(*req.EmployeeNumber)
		req.EmployeeNumber = &cleanNIP
		existingTeacher, err := s.userRepo.FindByEmployeeNumber(ctx, cleanNIP)
		if err != nil {
			return nil, err
		}
		if existingTeacher != nil && existingTeacher.ID != id {
			return nil, errors.New("NIP sudah digunakan oleh guru lain")
		}
	}

	if req.StudentNumber != nil && strings.TrimSpace(*req.StudentNumber) != "" {
		cleanNISN := strings.TrimSpace(*req.StudentNumber)
		req.StudentNumber = &cleanNISN
		existingStudent, err := s.userRepo.FindByStudentNumber(ctx, cleanNISN)
		if err != nil {
			return nil, err
		}
		if existingStudent != nil && existingStudent.ID != id {
			return nil, errors.New("NISN sudah digunakan oleh siswa lain")
		}
	}

	var newHash *string
	if req.Password != nil && strings.TrimSpace(*req.Password) != "" {
		if len(*req.Password) < 6 {
			return nil, errors.New("kata sandi baru minimal 6 karakter")
		}
		bytes, err := bcrypt.GenerateFromPassword([]byte(*req.Password), s.passwordCost())
		if err != nil {
			return nil, errors.New("gagal mengenkripsi kata sandi baru")
		}
		h := string(bytes)
		newHash = &h
	}

	return s.userRepo.UpdateUser(ctx, id, req, newHash)
}

func (s *UserService) DeleteUser(ctx context.Context, id uuid.UUID) error {
	return s.userRepo.DeleteUser(ctx, id)
}

func (s *UserService) BatchDeleteUsers(ctx context.Context, ids []uuid.UUID, authUserID uuid.UUID) (int64, error) {
	if len(ids) == 0 {
		return 0, errors.New("tidak ada pengguna yang dipilih")
	}

	var filteredIDs []uuid.UUID
	for _, id := range ids {
		if id != authUserID {
			filteredIDs = append(filteredIDs, id)
		}
	}

	if len(filteredIDs) == 0 {
		return 0, errors.New("tidak dapat menghapus akun Anda sendiri yang sedang aktif")
	}

	return s.userRepo.BatchDeleteUsers(ctx, filteredIDs)
}

func (s *UserService) BatchUpdateUserStatus(ctx context.Context, ids []uuid.UUID, status string, authUserID uuid.UUID) (int64, error) {
	if len(ids) == 0 {
		return 0, errors.New("tidak ada pengguna yang dipilih")
	}

	if status != "active" && status != "inactive" && status != "suspended" {
		return 0, errors.New("status tidak valid (harus active, inactive, atau suspended)")
	}

	var filteredIDs []uuid.UUID
	for _, id := range ids {
		if status != "active" && id == authUserID {
			// Cegah menonaktifkan akun sendiri
			continue
		}
		filteredIDs = append(filteredIDs, id)
	}

	if len(filteredIDs) == 0 {
		return 0, errors.New("tidak dapat menonaktifkan atau menangguhkan akun Anda sendiri yang sedang aktif")
	}

	return s.userRepo.BatchUpdateUserStatus(ctx, filteredIDs, status)
}

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

func (s *UserService) ParseAndValidateImportCSV(ctx context.Context, file io.Reader, role string) (*models.ValidateImportResponse, error) {
	if role != "student" && role != "teacher" {
		return nil, errors.New("peran impor harus 'student' atau 'teacher'")
	}

	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true

	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("gagal membaca format berkas CSV: %v", err)
	}

	if len(records) < 2 {
		return nil, errors.New("berkas CSV kosong atau tidak memiliki baris data setelah header")
	}

	rawHeaders := records[0]
	headerMap := make(map[string]int)
	for idx, h := range rawHeaders {
		clean := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(h, "\uFEFF")))
		headerMap[clean] = idx
	}

	getColVal := func(row []string, keys ...string) string {
		for _, k := range keys {
			if idx, ok := headerMap[k]; ok && idx < len(row) {
				return strings.TrimSpace(row[idx])
			}
		}
		return ""
	}

	var parsedRows []models.ImportUserRow
	var candidateUsernames []string
	var candidateEmails []string
	var candidateNISNs []string
	var candidateNIPs []string

	seenUsernamesInFile := make(map[string]int)
	seenEmailsInFile := make(map[string]int)
	seenNISNInFile := make(map[string]int)
	seenNIPInFile := make(map[string]int)

	for i := 1; i < len(records); i++ {
		row := records[i]
		allEmpty := true
		for _, col := range row {
			if strings.TrimSpace(col) != "" {
				allEmpty = false
				break
			}
		}
		if allEmpty {
			continue
		}

		fullName := getColVal(row, "nama_lengkap", "nama", "full_name")
		username := getColVal(row, "username", "user_name")
		email := getColVal(row, "email")
		password := getColVal(row, "kata_sandi", "password")
		phone := getColVal(row, "nomor_telepon", "telepon", "phone")

		item := models.ImportUserRow{
			RowNumber: i + 1,
			FullName:  fullName,
			Role:      role,
			IsValid:   true,
		}

		if email != "" {
			item.Email = &email
			candidateEmails = append(candidateEmails, email)
			seenEmailsInFile[strings.ToLower(email)]++
		}
		if phone != "" {
			item.Phone = &phone
		}

		if role == "student" {
			nisn := getColVal(row, "nisn", "nomor_induk_siswa", "student_number")
			if nisn != "" {
				item.StudentNumber = &nisn
				candidateNISNs = append(candidateNISNs, nisn)
				seenNISNInFile[nisn]++
			}

			if username == "" && nisn != "" {
				username = fmt.Sprintf("siswa.%s", nisn)
			}
			item.Username = username
			if username != "" {
				candidateUsernames = append(candidateUsernames, username)
				seenUsernamesInFile[strings.ToLower(username)]++
			}

			if password == "" {
				if nisn != "" {
					password = "Siswa@" + nisn
				} else {
					password = "Siswa@" + time.Now().Format("2006")
				}
			}
			item.Password = password

			gradeStr := getColVal(row, "tingkat_kelas", "kelas", "grade_level")
			grade, err := strconv.Atoi(gradeStr)
			if err != nil || grade < 1 || grade > 13 {
				if gradeStr != "" {
					item.ValidationErrors = append(item.ValidationErrors, "Tingkat kelas harus berada dalam rentang 1 s/d 13 (disesuaikan ke Kelas 7)")
				}
				grade = 7
			}
			item.CurrentGradeLevel = grade

			gender := strings.ToUpper(getColVal(row, "jenis_kelamin", "gender", "jk"))
			if gender != "L" && gender != "P" {
				gender = "L"
			}
			item.Gender = &gender

			bDate := getColVal(row, "tanggal_lahir", "birth_date")
			if bDate != "" {
				item.BirthDate = &bDate
			}

			address := getColVal(row, "alamat", "address")
			if address != "" {
				item.Address = &address
			}

			className := getColVal(row, "rombel", "kelas", "nama_kelas", "class_name")
			if className != "" {
				item.ClassName = &className
			}

		} else { // teacher
			nip := getColVal(row, "nip", "nomor_induk_pegawai", "employee_number")
			if nip != "" {
				item.EmployeeNumber = &nip
				candidateNIPs = append(candidateNIPs, nip)
				seenNIPInFile[nip]++
			}

			spec := getColVal(row, "spesialisasi", "mapel", "bidang", "mata_pelajaran")
			if spec != "" {
				item.Specialization = &spec
			}

			if username == "" && nip != "" {
				cleanNip := strings.ReplaceAll(nip, " ", "")
				username = fmt.Sprintf("guru.%s", cleanNip)
			}
			item.Username = username
			if username != "" {
				candidateUsernames = append(candidateUsernames, username)
				seenUsernamesInFile[strings.ToLower(username)]++
			}

			if password == "" {
				if nip != "" {
					password = "Guru@" + nip
				} else {
					password = "Guru@" + time.Now().Format("2006")
				}
			}
			item.Password = password
		}

		parsedRows = append(parsedRows, item)
	}

	if len(parsedRows) == 0 {
		return nil, errors.New("tidak ada data baris yang dapat diproses dari berkas CSV")
	}

	existingUsernames, err := s.userRepo.FindExistingUsernames(ctx, candidateUsernames)
	if err != nil {
		return nil, fmt.Errorf("gagal memvalidasi keunikan username: %v", err)
	}

	existingEmails, err := s.userRepo.FindExistingEmails(ctx, candidateEmails)
	if err != nil {
		return nil, fmt.Errorf("gagal memvalidasi keunikan email: %v", err)
	}

	var existingNISNs map[string]bool
	if role == "student" {
		existingNISNs, err = s.userRepo.FindExistingStudentNumbers(ctx, candidateNISNs)
		if err != nil {
			return nil, fmt.Errorf("gagal memvalidasi keunikan NISN: %v", err)
		}
	}

	var existingNIPs map[string]bool
	if role == "teacher" {
		existingNIPs, err = s.userRepo.FindExistingEmployeeNumbers(ctx, candidateNIPs)
		if err != nil {
			return nil, fmt.Errorf("gagal memvalidasi keunikan NIP: %v", err)
		}
	}

	validCount := 0
	invalidCount := 0

	for i := range parsedRows {
		r := &parsedRows[i]

		if strings.TrimSpace(r.FullName) == "" {
			r.ValidationErrors = append(r.ValidationErrors, "Nama lengkap wajib diisi")
		} else if len(r.FullName) < 3 {
			r.ValidationErrors = append(r.ValidationErrors, "Nama lengkap minimal 3 karakter")
		}

		if strings.TrimSpace(r.Username) == "" {
			r.ValidationErrors = append(r.ValidationErrors, "Username wajib diisi")
		} else {
			lowUser := strings.ToLower(r.Username)
			if seenUsernamesInFile[lowUser] > 1 {
				r.ValidationErrors = append(r.ValidationErrors, "Username duplikat di dalam berkas CSV")
			}
			if existingUsernames[lowUser] {
				r.ValidationErrors = append(r.ValidationErrors, "Username sudah digunakan di sistem")
			}
		}

		if r.Email != nil && *r.Email != "" {
			lowEmail := strings.ToLower(*r.Email)
			if !emailRegex.MatchString(lowEmail) {
				r.ValidationErrors = append(r.ValidationErrors, "Format email tidak valid")
			} else {
				if seenEmailsInFile[lowEmail] > 1 {
					r.ValidationErrors = append(r.ValidationErrors, "Email duplikat di dalam berkas CSV")
				}
				if existingEmails[lowEmail] {
					r.ValidationErrors = append(r.ValidationErrors, "Email sudah terdaftar di sistem")
				}
			}
		}

		if role == "student" {
			if r.StudentNumber == nil || *r.StudentNumber == "" {
				r.ValidationErrors = append(r.ValidationErrors, "NISN siswa wajib diisi")
			} else {
				nisn := *r.StudentNumber
				if len(nisn) < 6 || len(nisn) > 18 {
					r.ValidationErrors = append(r.ValidationErrors, "NISN harus berupa 6 s/d 18 digit angka")
				}
				if seenNISNInFile[nisn] > 1 {
					r.ValidationErrors = append(r.ValidationErrors, "NISN duplikat di dalam berkas CSV")
				}
				if existingNISNs[nisn] {
					r.ValidationErrors = append(r.ValidationErrors, "NISN sudah terdaftar di sistem")
				}
			}

			if r.BirthDate != nil && *r.BirthDate != "" {
				if _, err := time.Parse("2006-01-02", *r.BirthDate); err != nil {
					r.ValidationErrors = append(r.ValidationErrors, "Format tanggal lahir harus YYYY-MM-DD")
				}
			}
		}

		if role == "teacher" {
			if r.Specialization == nil || strings.TrimSpace(*r.Specialization) == "" {
				r.ValidationErrors = append(r.ValidationErrors, "Spesialisasi mapel guru wajib diisi")
			}

			if r.EmployeeNumber != nil && *r.EmployeeNumber != "" {
				nip := *r.EmployeeNumber
				if seenNIPInFile[nip] > 1 {
					r.ValidationErrors = append(r.ValidationErrors, "NIP duplikat di dalam berkas CSV")
				}
				if existingNIPs[nip] {
					r.ValidationErrors = append(r.ValidationErrors, "NIP sudah terdaftar di sistem")
				}
			}
		}

		if len(r.ValidationErrors) > 0 {
			r.IsValid = false
			invalidCount++
		} else {
			validCount++
		}
	}

	return &models.ValidateImportResponse{
		TotalRows:   len(parsedRows),
		ValidRows:   validCount,
		InvalidRows: invalidCount,
		Role:        role,
		Rows:        parsedRows,
	}, nil
}

func (s *UserService) ExecuteImport(ctx context.Context, req *models.ExecuteImportRequest) (*models.ExecuteImportResponse, error) {
	if req.Role != "student" && req.Role != "teacher" {
		return nil, errors.New("peran impor tidak valid")
	}

	// 1. Optimasi Pra-Komputasi Bcrypt Hash untuk Baris Valid
	// Menggunakan memoization cache dan worker pool concurrency
	uniquePasswords := make(map[string]bool)
	for _, row := range req.Rows {
		if row.IsValid || req.SkipErrors {
			if strings.TrimSpace(row.Password) != "" {
				uniquePasswords[row.Password] = true
			}
		}
	}

	type hashResult struct {
		password string
		hash     string
		err      error
	}

	passwordHashMap := make(map[string]string)
	if len(uniquePasswords) > 0 {
		numWorkers := runtime.NumCPU()
		if numWorkers < 2 {
			numWorkers = 2
		}
		if numWorkers > 8 {
			numWorkers = 8
		}
		if numWorkers > len(uniquePasswords) {
			numWorkers = len(uniquePasswords)
		}

		taskChan := make(chan string, len(uniquePasswords))
		resultChan := make(chan hashResult, len(uniquePasswords))
		var wg sync.WaitGroup

		for w := 0; w < numWorkers; w++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for pw := range taskChan {
					h, err := bcrypt.GenerateFromPassword([]byte(pw), s.passwordCost())
					if err != nil {
						resultChan <- hashResult{password: pw, err: err}
					} else {
						resultChan <- hashResult{password: pw, hash: string(h)}
					}
				}
			}()
		}

		for pw := range uniquePasswords {
			taskChan <- pw
		}
		close(taskChan)

		wg.Wait()
		close(resultChan)

		for res := range resultChan {
			if res.err == nil {
				passwordHashMap[res.password] = res.hash
			}
		}
	}

	importedCount := 0
	skippedCount := 0
	failedCount := 0
	var errorMessages []string

	for _, row := range req.Rows {
		if !row.IsValid {
			if req.SkipErrors {
				skippedCount++
				continue
			} else {
				return nil, fmt.Errorf("impor dibatalkan karena terdapat baris bergalat pada baris ke-%d: %s", row.RowNumber, strings.Join(row.ValidationErrors, ", "))
			}
		}

		precomputedHash := passwordHashMap[row.Password]

		createReq := models.CreateUserRequest{
			Username:          row.Username,
			Email:             row.Email,
			Password:          row.Password,
			FullName:          row.FullName,
			Phone:             row.Phone,
			Role:              row.Role,
			EmployeeNumber:    row.EmployeeNumber,
			Specialization:    row.Specialization,
			StudentNumber:     row.StudentNumber,
			Gender:            row.Gender,
			BirthDate:         row.BirthDate,
			Address:           row.Address,
			CurrentGradeLevel: row.CurrentGradeLevel,
			ClassName:         row.ClassName,
		}

		_, err := s.CreateUserWithHash(ctx, &createReq, precomputedHash)
		if err != nil {
			failedCount++
			errorMessages = append(errorMessages, fmt.Sprintf("Baris %d (%s): %v", row.RowNumber, row.FullName, err))
		} else {
			importedCount++
		}
	}

	// Sinkronisasi otomatis siswa yang belum masuk rombel kelas
	if req.Role == "student" {
		_, _ = s.userRepo.AutoEnrollUnassignedStudents(ctx)
	}

	return &models.ExecuteImportResponse{
		ImportedCount: importedCount,
		SkippedCount:  skippedCount,
		FailedCount:   failedCount,
		Errors:        errorMessages,
	}, nil
}

func (s *UserService) GenerateCSVTemplate(role string) ([]byte, string) {
	if role == "teacher" {
		content := "\uFEFFnama_lengkap,nip,username,email,spesialisasi,nomor_telepon,kata_sandi\r\n" +
			"\"Drs. Bambang Sudiro, M.Pd\",198005122005011003,bambang.sudiro,bambang@smp.sch.id,Ilmu Pengetahuan Alam (IPA),081398765432,Guru2026!\r\n" +
			"\"Siti Nurhaliza, S.Pd\",198509202010012004,siti.nurhaliza,siti@smp.sch.id,Matematika SMP,081234567890,Guru2026!\r\n"
		return []byte(content), "template-import-guru-smp.csv"
	}

	content := "\uFEFFnama_lengkap,nisn,username,tingkat_kelas,rombel,jenis_kelamin,tanggal_lahir,email,nomor_telepon,kata_sandi\r\n" +
		"Ahmad Dahlan,0091234567,ahmad.dahlan,7,VII-A,L,2013-04-12,ahmad@siswa.sch.id,081234567890,Siswa2026!\r\n" +
		"Aisyah Putri,0097654321,aisyah.putri,7,VII-A,P,2013-08-25,,081987654321,Siswa2026!\r\n"
	return []byte(content), "template-import-siswa-smp.csv"
}

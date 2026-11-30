package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"cbt-backend/internal/config"
	"cbt-backend/internal/models"
	"cbt-backend/internal/repository"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("email/username atau kata sandi tidak valid")
	ErrUserSuspended      = errors.New("akun Anda sedang dinonaktifkan atau ditangguhkan")
	ErrUserNotFound       = errors.New("pengguna tidak ditemukan")
	ErrIncorrectPassword  = errors.New("kata sandi lama Anda tidak sesuai")
)

type AuthService struct {
	userRepo *repository.UserRepository
	cfg      *config.Config

	// bcryptGate membatasi jumlah verifikasi bcrypt yang berjalan bersamaan.
	// Tanpa ini, login serentak satu lab memenuhi semua core CPU dan justru
	// memperlambat seluruh percobaan login.
	bcryptGate chan struct{}
}

func NewAuthService(userRepo *repository.UserRepository, cfg *config.Config) *AuthService {
	concurrency := 4
	if cfg != nil && cfg.LoginBcryptConcurrency > 0 {
		concurrency = cfg.LoginBcryptConcurrency
	}
	return &AuthService{
		userRepo:   userRepo,
		cfg:        cfg,
		bcryptGate: make(chan struct{}, concurrency),
	}
}

func (s *AuthService) passwordCost() int {
	return s.cfg.PasswordCost()
}

// comparePassword membatasi konkurensi verifikasi bcrypt tanpa mem-blok
// query database yang bisa berjalan paralel.
func (s *AuthService) comparePassword(hash, password string) error {
	if s.bcryptGate == nil {
		return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	}
	s.bcryptGate <- struct{}{}
	defer func() { <-s.bcryptGate }()
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}

// generatePassword memakai gate yang sama agar rehash otomatis saat login
// tidak menambah lonjakan CPU di luar batas konkurensi verifikasi.
func (s *AuthService) generatePassword(password string) ([]byte, error) {
	if s.bcryptGate == nil {
		return bcrypt.GenerateFromPassword([]byte(password), s.passwordCost())
	}
	s.bcryptGate <- struct{}{}
	defer func() { <-s.bcryptGate }()
	return bcrypt.GenerateFromPassword([]byte(password), s.passwordCost())
}

// passwordNeedsRehash menandai hash lama yang cost-nya lebih tinggi dari
// target. Hash tersebut ditukar saat login berhasil, ketika plaintext masih
// tersedia, agar tidak perlu migrasi massal di luar jam ujian.
func passwordNeedsRehash(hash string, targetCost int) bool {
	cost, err := bcrypt.Cost([]byte(hash))
	return err == nil && cost > targetCost
}

func (s *AuthService) Login(ctx context.Context, req models.LoginRequest) (*models.LoginResponse, error) {
	if req.Identifier == "" || req.Password == "" {
		return nil, ErrInvalidCredentials
	}

	user, err := s.userRepo.FindByEmailOrUsername(ctx, req.Identifier)
	if err != nil {
		return nil, fmt.Errorf("kesalahan sistem saat mencari akun: %w", err)
	}

	if user == nil {
		return nil, ErrInvalidCredentials
	}

	if user.Status != "active" {
		return nil, ErrUserSuspended
	}

	// Verifikasi kata sandi bcrypt dengan konkurensi terkendali
	if err := s.comparePassword(user.PasswordHash, req.Password); err != nil {
		return nil, ErrInvalidCredentials
	}

	// Akun yang dibuat sebelum cost diturunkan masih memakai hash cost 12.
	// Tukar ke cost aktif sekarang, saat plaintext kata sandi tersedia.
	if passwordNeedsRehash(user.PasswordHash, s.passwordCost()) {
		if upgraded, err := s.generatePassword(req.Password); err == nil {
			_ = s.userRepo.UpdatePassword(ctx, user.ID, string(upgraded))
		}
	}

	// Dapatkan peran dan hak akses pengguna
	roles, err := s.userRepo.FindUserRoles(ctx, user.ID)
	if err != nil {
		return nil, fmt.Errorf("gagal memuat peran pengguna: %w", err)
	}

	perms, err := s.userRepo.FindUserPermissions(ctx, user.ID)
	if err != nil {
		return nil, fmt.Errorf("gagal memuat izin pengguna: %w", err)
	}

	// Perbarui riwayat login terakhir
	_ = s.userRepo.UpdateLastLogin(ctx, user.ID)

	// Buat token JWT (berlaku 24 jam)
	tokenDuration := 24 * time.Hour
	expiresAt := time.Now().Add(tokenDuration)

	emailStr := ""
	if user.Email != nil {
		emailStr = *user.Email
	}

	claims := models.JWTClaims{
		UserID:      user.ID,
		Username:    user.Username,
		Email:       emailStr,
		FullName:    user.FullName,
		Roles:       roles,
		Permissions: perms,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "cbt-platform",
			Subject:   user.ID.String(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(s.cfg.AppSecret))
	if err != nil {
		return nil, fmt.Errorf("gagal membuat token autentikasi: %w", err)
	}

	detail, _ := s.userRepo.GetUserDetail(ctx, user.ID)
	var tp *models.TeacherProfile
	var sp *models.StudentProfile
	if detail != nil {
		tp = detail.TeacherProfile
		sp = detail.StudentProfile
	}

	profile := &models.UserProfileResponse{
		ID:             user.ID,
		Username:       user.Username,
		Email:          user.Email,
		FullName:       user.FullName,
		Phone:          user.Phone,
		AvatarURL:      user.AvatarURL,
		Status:         user.Status,
		Roles:          roles,
		Permissions:    perms,
		TeacherProfile: tp,
		StudentProfile: sp,
		LastLoginAt:    user.LastLoginAt,
	}

	return &models.LoginResponse{
		Token:     tokenString,
		TokenType: "Bearer",
		ExpiresIn: int64(tokenDuration.Seconds()),
		User:      profile,
	}, nil
}

func (s *AuthService) GetProfile(ctx context.Context, userID uuid.UUID) (*models.UserProfileResponse, error) {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}

	roles, err := s.userRepo.FindUserRoles(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	perms, err := s.userRepo.FindUserPermissions(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	detail, _ := s.userRepo.GetUserDetail(ctx, user.ID)
	var tp *models.TeacherProfile
	var sp *models.StudentProfile
	if detail != nil {
		tp = detail.TeacherProfile
		sp = detail.StudentProfile
	}

	return &models.UserProfileResponse{
		ID:             user.ID,
		Username:       user.Username,
		Email:          user.Email,
		FullName:       user.FullName,
		Phone:          user.Phone,
		AvatarURL:      user.AvatarURL,
		Status:         user.Status,
		Roles:          roles,
		Permissions:    perms,
		TeacherProfile: tp,
		StudentProfile: sp,
		LastLoginAt:    user.LastLoginAt,
	}, nil
}

func (s *AuthService) ChangePassword(ctx context.Context, userID uuid.UUID, req models.UpdatePasswordRequest) error {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return err
	}
	if user == nil {
		return ErrUserNotFound
	}

	if err := s.comparePassword(user.PasswordHash, req.OldPassword); err != nil {
		return ErrIncorrectPassword
	}

	newHash, err := s.generatePassword(req.NewPassword)
	if err != nil {
		return fmt.Errorf("gagal mengenkripsi kata sandi baru: %w", err)
	}

	return s.userRepo.UpdatePassword(ctx, userID, string(newHash))
}

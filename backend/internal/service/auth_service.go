package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"lms-backend/internal/config"
	"lms-backend/internal/models"
	"lms-backend/internal/repository"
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
}

func NewAuthService(userRepo *repository.UserRepository, cfg *config.Config) *AuthService {
	return &AuthService{
		userRepo: userRepo,
		cfg:      cfg,
	}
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

	// Verifikasi kata sandi bcrypt
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, ErrInvalidCredentials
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
			Issuer:    "lms-platform",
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

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.OldPassword)); err != nil {
		return ErrIncorrectPassword
	}

	newHash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), 12)
	if err != nil {
		return fmt.Errorf("gagal mengenkripsi kata sandi baru: %w", err)
	}

	return s.userRepo.UpdatePassword(ctx, userID, string(newHash))
}

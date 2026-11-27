package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"lms-backend/internal/config"
	"lms-backend/internal/models"
)

type contextKey string

const (
	UserContextKey contextKey = "authUser"
)

func AuthMiddleware(cfg *config.Config) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				models.RespondError(w, http.StatusUnauthorized, "Token otentikasi tidak ditemukan", nil)
				return
			}

			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
				models.RespondError(w, http.StatusUnauthorized, "Format token Authorization harus 'Bearer <token>'", nil)
				return
			}

			tokenString := parts[1]
			claims := &models.JWTClaims{}

			token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (interface{}, error) {
				if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, fmt.Errorf("metode signing token tidak valid: %v", t.Header["alg"])
				}
				return []byte(cfg.AppSecret), nil
			})

			if err != nil || !token.Valid {
				models.RespondError(w, http.StatusUnauthorized, "Token otentikasi telah kadaluarsa atau tidak valid", nil)
				return
			}

			// Simpan data klaim ke context request
			ctx := context.WithValue(r.Context(), UserContextKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireRole membatasi rute hanya untuk peran tertentu (misal: 'super_admin', 'teacher')
func RequireRole(allowedRoles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := r.Context().Value(UserContextKey).(*models.JWTClaims)
			if !ok || claims == nil {
				models.RespondError(w, http.StatusUnauthorized, "Akses ditolak: pengguna belum diautentikasi", nil)
				return
			}

			// Super Admin selalu memiliki akses bypass
			for _, userRole := range claims.Roles {
				if userRole == "super_admin" {
					next.ServeHTTP(w, r)
					return
				}
				for _, allowed := range allowedRoles {
					if userRole == allowed {
						next.ServeHTTP(w, r)
						return
					}
				}
			}

			models.RespondError(w, http.StatusForbidden, "Akses ditolak: peran Anda tidak memiliki hak untuk mengakses endpoint ini", nil)
		})
	}
}

// RequirePermission membatasi rute berdasarkan permission granular (misal: 'users.create')
func RequirePermission(requiredPerm string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := r.Context().Value(UserContextKey).(*models.JWTClaims)
			if !ok || claims == nil {
				models.RespondError(w, http.StatusUnauthorized, "Akses ditolak: pengguna belum diautentikasi", nil)
				return
			}

			for _, p := range claims.Permissions {
				if p == requiredPerm {
					next.ServeHTTP(w, r)
					return
				}
			}

			for _, role := range claims.Roles {
				if role == "super_admin" {
					next.ServeHTTP(w, r)
					return
				}
				// Guru selalu diizinkan untuk melihat struktur akademik dan kursus
				if role == "teacher" && (requiredPerm == "academic.view" || requiredPerm == "courses.view") {
					next.ServeHTTP(w, r)
					return
				}
			}

			models.RespondError(w, http.StatusForbidden, fmt.Sprintf("Akses ditolak: Anda tidak memiliki izin '%s'", requiredPerm), nil)
		})
	}
}

func GetAuthUser(r *http.Request) *models.JWTClaims {
	claims, ok := r.Context().Value(UserContextKey).(*models.JWTClaims)
	if !ok {
		return nil
	}
	return claims
}

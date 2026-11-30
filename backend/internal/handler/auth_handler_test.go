package handler

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"cbt-backend/internal/middleware"
)

func TestLoginMengembalikan429DanRetryAfter(t *testing.T) {
	limiter := middleware.NewLoginLimiter(10, 1, time.Minute)
	limiter.RecordFailure("10.0.0.1", "siswa.a")

	handler := NewAuthHandler(nil, limiter)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login",
		strings.NewReader(`{"identifier":"siswa.a","password":"salah"}`))
	req.RemoteAddr = "10.0.0.1:12345"
	rec := httptest.NewRecorder()

	// service sengaja nil: bila limiter bekerja, service tidak boleh dipanggil.
	handler.Login(rec, req)

	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, ingin 429; body = %s", rec.Code, rec.Body.String())
	}
	seconds, err := strconv.Atoi(rec.Header().Get("Retry-After"))
	if err != nil || seconds < 1 {
		t.Fatalf("Retry-After = %q, ingin bilangan bulat positif", rec.Header().Get("Retry-After"))
	}
	if !strings.Contains(rec.Body.String(), "Terlalu banyak percobaan") {
		t.Fatalf("pesan tidak informatif: %s", rec.Body.String())
	}
}

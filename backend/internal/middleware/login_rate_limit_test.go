package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestLoginLimiterPerUserAndPerIP(t *testing.T) {
	limiter := NewLoginLimiter(3, 2, time.Minute)

	for i := 0; i < 2; i++ {
		limiter.RecordFailure("10.0.0.1", "siswa.a")
	}

	if retryAfter, allowed := limiter.Allow("10.0.0.1", "siswa.a"); allowed {
		t.Fatal("akun dengan 2 kegagalan seharusnya diblokir (batas per akun = 2)")
	} else if retryAfter <= 0 {
		t.Fatalf("Retry-After harus positif, dapat %v", retryAfter)
	}

	// Akun lain dari IP yang sama masih boleh selama total kegagalan IP < 3.
	if _, allowed := limiter.Allow("10.0.0.1", "siswa.b"); !allowed {
		t.Fatal("akun lain dari IP yang sama masih harus diizinkan")
	}

	limiter.RecordFailure("10.0.0.1", "siswa.b")
	if _, allowed := limiter.Allow("10.0.0.1", "siswa.c"); allowed {
		t.Fatal("IP dengan 3 kegagalan seharusnya diblokir (batas per IP = 3)")
	}

	if _, allowed := limiter.Allow("10.0.0.2", "siswa.d"); !allowed {
		t.Fatal("IP lain tidak boleh terkena limit dari IP sebelumnya")
	}
}

func TestLoginLimiterBerhasilTidakMenghitung(t *testing.T) {
	limiter := NewLoginLimiter(2, 5, time.Minute)

	// Meniru 20 login sukses dari satu IP lab: Allow saja, tanpa RecordFailure.
	for i := 0; i < 20; i++ {
		if _, allowed := limiter.Allow("192.168.1.10", "siswa.a"); !allowed {
			t.Fatalf("login sukses ke-%d ikut terkena limit", i+1)
		}
	}
}

func TestLoginLimiterWindowReset(t *testing.T) {
	limiter := NewLoginLimiter(5, 1, 40*time.Millisecond)
	limiter.RecordFailure("1.2.3.4", "siswa.a")

	if _, allowed := limiter.Allow("1.2.3.4", "siswa.a"); allowed {
		t.Fatal("akun harus diblokir sebelum jendela waktu berakhir")
	}

	time.Sleep(70 * time.Millisecond)

	if _, allowed := limiter.Allow("1.2.3.4", "siswa.a"); !allowed {
		t.Fatal("akun harus diizinkan kembali setelah jendela waktu berakhir")
	}
}

func TestClientIP(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/auth/login", nil)
	req.RemoteAddr = "192.168.1.5:41234"

	if got := ClientIP(req); got != "192.168.1.5" {
		t.Fatalf("RemoteAddr = %q, ingin 192.168.1.5", got)
	}

	req.Header.Set("X-Forwarded-For", "203.0.113.9, 10.0.0.1")
	if got := ClientIP(req); got != "203.0.113.9" {
		t.Fatalf("X-Forwarded-For = %q, ingin 203.0.113.9", got)
	}

	req.Header.Del("X-Forwarded-For")
	req.Header.Set("X-Real-IP", "198.51.100.7")
	if got := ClientIP(req); got != "198.51.100.7" {
		t.Fatalf("X-Real-IP = %q, ingin 198.51.100.7", got)
	}
}

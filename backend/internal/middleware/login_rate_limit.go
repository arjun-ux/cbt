package middleware

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// LoginLimiter membatasi percobaan login yang GAGAL per alamat IP dan per akun.
// Hanya kegagalan yang dihitung agar puluhan siswa yang login sukses dari satu
// IP lab tidak ikut terkena limit. Dipakai untuk mencegah brute force sekaligus
// memberi sinyal Retry-After ketika batas tercapai.
type LoginLimiter struct {
	mu         sync.Mutex
	buckets    map[string]*loginBucket
	maxPerIP   int
	maxPerUser int
	window     time.Duration
}

type loginBucket struct {
	count   int
	resetAt time.Time
}

func NewLoginLimiter(maxPerIP, maxPerUser int, window time.Duration) *LoginLimiter {
	if maxPerIP <= 0 {
		maxPerIP = 30
	}
	if maxPerUser <= 0 {
		maxPerUser = 5
	}
	if window <= 0 {
		window = time.Minute
	}
	return &LoginLimiter{
		buckets:    make(map[string]*loginBucket),
		maxPerIP:   maxPerIP,
		maxPerUser: maxPerUser,
		window:     window,
	}
}

// Allow memeriksa apakah percobaan login masih dibolehkan. Bila tidak,
// dikembalikan sisa waktu tunggu untuk header Retry-After.
func (l *LoginLimiter) Allow(ip, identifier string) (time.Duration, bool) {
	now := time.Now()

	l.mu.Lock()
	defer l.mu.Unlock()

	l.pruneExpired(now)

	var retryAfter time.Duration
	for _, entry := range l.loginKeys(ip, identifier) {
		bucket, ok := l.buckets[entry.key]
		if ok && bucket.count >= entry.max && bucket.resetAt.After(now) {
			if remaining := bucket.resetAt.Sub(now); remaining > retryAfter {
				retryAfter = remaining
			}
		}
	}
	return retryAfter, retryAfter <= 0
}

// RecordFailure mencatat satu kegagalan login untuk IP dan akun yang bersangkutan.
func (l *LoginLimiter) RecordFailure(ip, identifier string) {
	now := time.Now()

	l.mu.Lock()
	defer l.mu.Unlock()

	l.pruneExpired(now)

	for _, entry := range l.loginKeys(ip, identifier) {
		bucket, ok := l.buckets[entry.key]
		if !ok || !bucket.resetAt.After(now) {
			bucket = &loginBucket{resetAt: now.Add(l.window)}
			l.buckets[entry.key] = bucket
		}
		bucket.count++
	}
}

type loginLimitKey struct {
	key string
	max int
}

func (l *LoginLimiter) loginKeys(ip, identifier string) []loginLimitKey {
	return []loginLimitKey{
		{key: "ip:" + ip, max: l.maxPerIP},
		{key: "user:" + strings.ToLower(strings.TrimSpace(identifier)), max: l.maxPerUser},
	}
}

func (l *LoginLimiter) pruneExpired(now time.Time) {
	for key, bucket := range l.buckets {
		if !bucket.resetAt.After(now) {
			delete(l.buckets, key)
		}
	}
}

// ClientIP mengambil alamat klien dari proxied header bila ada, jika tidak
// dari RemoteAddr. Gunakan hanya di belakang reverse proxy yang menimpa
// X-Forwarded-For dengan alamat klien yang sebenarnya (nginx: $remote_addr),
// karena header ini dapat dipalsukan bila diterima langsung dari internet.
func ClientIP(r *http.Request) string {
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		if first := strings.TrimSpace(strings.Split(forwarded, ",")[0]); first != "" {
			return first
		}
	}
	if realIP := strings.TrimSpace(r.Header.Get("X-Real-IP")); realIP != "" {
		return realIP
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return strings.TrimSpace(r.RemoteAddr)
	}
	return host
}

package service

import (
	"sync"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestPasswordNeedsRehash(t *testing.T) {
	hashLama, err := bcrypt.GenerateFromPassword([]byte("rahasia"), 5)
	if err != nil {
		t.Fatalf("buat hash lama: %v", err)
	}
	hashBaru, err := bcrypt.GenerateFromPassword([]byte("rahasia"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("buat hash baru: %v", err)
	}

	if !passwordNeedsRehash(string(hashLama), bcrypt.MinCost) {
		t.Fatal("hash dengan cost lebih tinggi harus ditandai perlu ditukar")
	}
	if passwordNeedsRehash(string(hashBaru), bcrypt.MinCost) {
		t.Fatal("hash dengan cost sama tidak boleh ditukar ulang")
	}
	if passwordNeedsRehash("bukan-hash-bcrypt", bcrypt.MinCost) {
		t.Fatal("hash rusak tidak boleh ditandai perlu ditukar")
	}
}

func TestComparePasswordDenganGate(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("rahasia"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("buat hash: %v", err)
	}
	svc := &AuthService{bcryptGate: make(chan struct{}, 2)}

	var wg sync.WaitGroup
	errs := make(chan error, 16)
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs <- svc.comparePassword(string(hash), "rahasia")
		}()
	}
	wg.Wait()
	close(errs)

	for err := range errs {
		if err != nil {
			t.Fatalf("verifikasi paralel gagal: %v", err)
		}
	}
	if err := svc.comparePassword(string(hash), "salah"); err == nil {
		t.Fatal("kata sandi salah harus ditolak")
	}
}

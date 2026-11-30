package config

import "testing"

func TestPasswordCost(t *testing.T) {
	cases := []struct {
		name string
		cfg  *Config
		want int
	}{
		{"nil config", nil, 10},
		{"zero value", &Config{}, 10},
		{"valid custom", &Config{BCryptCost: 11}, 11},
		{"terlalu rendah", &Config{BCryptCost: 1}, 10},
		{"terlalu tinggi", &Config{BCryptCost: 99}, 10},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.cfg.PasswordCost(); got != tc.want {
				t.Fatalf("PasswordCost() = %d, ingin %d", got, tc.want)
			}
		})
	}
}

func TestParseAllowedOrigins(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want []string
	}{
		{"kosong", "", []string{}},
		{"satu origin", "https://cbt.example.sch.id", []string{"https://cbt.example.sch.id"}},
		{"beberapa origin", "https://a.sch.id, https://b.sch.id", []string{"https://a.sch.id", "https://b.sch.id"}},
		{"koma trailing dan spasi", " https://a.sch.id , , https://b.sch.id,", []string{"https://a.sch.id", "https://b.sch.id"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := parseAllowedOrigins(tc.raw)
			if len(got) != len(tc.want) {
				t.Fatalf("parseAllowedOrigins(%q) = %v, ingin %v", tc.raw, got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Fatalf("parseAllowedOrigins(%q)[%d] = %q, ingin %q", tc.raw, i, got[i], tc.want[i])
				}
			}
		})
	}
}

func TestLoadConfigCORSOrigins(t *testing.T) {
	t.Setenv("APP_SECRET", "rahasia-untuk-test")
	t.Setenv("CORS_ALLOWED_ORIGINS", " https://cbt.example.sch.id , https://guru.example.sch.id ")

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig gagal: %v", err)
	}
	if len(cfg.CORSAllowedOrigins) != 2 {
		t.Fatalf("CORSAllowedOrigins = %v, ingin 2 origin", cfg.CORSAllowedOrigins)
	}
	if cfg.CORSAllowedOrigins[0] != "https://cbt.example.sch.id" {
		t.Fatalf("origin pertama = %q", cfg.CORSAllowedOrigins[0])
	}
}

func TestGetEnvInt(t *testing.T) {
	t.Setenv("CBT_TEST_INT", "7")
	if got := getEnvInt("CBT_TEST_INT", 4); got != 7 {
		t.Fatalf("getEnvInt = %d, ingin 7", got)
	}

	t.Setenv("CBT_TEST_INT", "0")
	if got := getEnvInt("CBT_TEST_INT", 4); got != 4 {
		t.Fatalf("nilai 0 harus memakai default, dapat %d", got)
	}

	t.Setenv("CBT_TEST_INT", "bukan-angka")
	if got := getEnvInt("CBT_TEST_INT", 4); got != 4 {
		t.Fatalf("nilai invalid harus memakai default, dapat %d", got)
	}
}

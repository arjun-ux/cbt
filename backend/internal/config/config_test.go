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

package config

import "testing"

func TestLoadFromEnvDefaultsAndValidation(t *testing.T) {
	t.Setenv("ADDR", "")
	t.Setenv("PORT", "")
	t.Setenv("DATABASE_URL", "postgres://user:password@localhost:5432/db?sslmode=disable")

	cfg, err := LoadFromEnv()
	if err != nil {
		t.Fatalf("LoadFromEnv returned an error: %v", err)
	}
	if cfg.Addr != DefaultAddr || cfg.Port != DefaultPort {
		t.Fatalf("got %s:%s, want %s:%s", cfg.Addr, cfg.Port, DefaultAddr, DefaultPort)
	}
}

func TestLoadFromEnvRejectsInvalidPortAndURL(t *testing.T) {
	for name, values := range map[string]struct {
		port string
		url  string
	}{
		"port": {port: "70000", url: "postgres://user:password@localhost:5432/db"},
		"url":  {port: DefaultPort, url: "not-a-database-url"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("ADDR", DefaultAddr)
			t.Setenv("PORT", values.port)
			t.Setenv("DATABASE_URL", values.url)
			if _, err := LoadFromEnv(); err == nil {
				t.Fatal("LoadFromEnv unexpectedly succeeded")
			}
		})
	}
}
